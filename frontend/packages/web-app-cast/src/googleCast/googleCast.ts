import type {
  CastKind,
  CastMedia,
  CastPlayback,
  CastPlaybackState,
  CastProvider,
  CastSession,
  CastSessionClose,
  CastShowOptions,
  CastTarget
} from '@opencloud-eu/cast-pkg'
import { computed, ref, shallowRef, unref, watch } from 'vue'

const AUTO_JOIN_PRESENTATION_ID = 'auto-join'
const LAUNCH_TIMEOUT = 60000
const SESSION_TIMEOUT = 10000
const LOAD_TIMEOUT = 30000
const COMMAND_TIMEOUT = 10000
const TARGET_ID = 'google-cast'

interface MediaStatus {
  mediaSessionId?: number
  playerState?: 'IDLE' | 'PLAYING' | 'PAUSED' | 'BUFFERING' | 'LOADING'
  idleReason?: 'CANCELLED' | 'INTERRUPTED' | 'FINISHED' | 'ERROR'
  currentTime?: number
  media?: { contentId?: string }
}

interface Envelope {
  type: string
  message?: {
    type?: string
    sessionId?: string
    receiver?: {
      friendlyName?: string
      capabilities?: string[]
      volume?: { level?: number; muted?: boolean }
    }
    status?: MediaStatus[]
  }
  sequenceNumber?: number
}

interface Pending {
  resolve: () => void
  reject: (error: Error) => void
  timeout: ReturnType<typeof setTimeout>
}

/** a device, where the web view lists them instead of opening a picker */
interface Receiver {
  id: string
  name: string
  model?: string
  /** a device without a screen, like a speaker or a group */
  audioOnly?: boolean
}

/**
 * What the shell of the apps adds to the Presentation API, which knows no devices: the browser
 * picks one behind `start`. A web view has no picker, so its request lists them and starts on one.
 */
type CastRequest = Omit<PresentationRequest, 'start'> & {
  start(receiver?: string): Promise<PresentationConnection>
  getReceivers?(): Promise<{ value: Receiver[]; onchange: (() => void) | null }>
}

function streamTypeOf(media: CastMedia) {
  if (media.mimeType.startsWith('image/')) {
    return 'NONE'
  }
  return media.duration ? 'BUFFERED' : 'LIVE'
}

export interface GoogleCastOptions {
  name: () => string
  /** how the entry is called that opens the device picker of the browser */
  pickLabel: () => string
  applicationId: string
  /** what to tell about a device that got picked for pictures and has no screen */
  noScreen?: (device: string) => string
  /** the address a device fetches media by, for one that cannot reach a dev server */
  deviceUrl?: (url: string) => string
  presentationRequest?: new (url: string) => CastRequest
}

/**
 * Cast devices in the network of the browser, without the Cast SDK: the Presentation API opens
 * the device picker of the browser, and the messages are the ones the SDK exchanges with it.
 * Chromium keeps that format to itself (chrome/browser/media/router/providers/cast).
 */
export function createGoogleCastProvider({
  name,
  pickLabel,
  applicationId,
  noScreen = (device) => `${device} has no screen`,
  deviceUrl = (url) => url,
  presentationRequest = typeof PresentationRequest === 'undefined'
    ? undefined
    : (PresentationRequest as new (url: string) => CastRequest)
}: GoogleCastOptions): CastProvider {
  const clientId = `${Date.now()}${Math.floor(Math.random() * 100000)}`
  const isAvailable = ref(false)
  const isConnecting = ref(false)
  const receiverName = ref<string>()
  let receiverCapabilities: string[] | undefined
  /** the devices, where the web view lists them */
  const receivers = shallowRef<Receiver[]>()
  let picked: CastTarget | undefined
  const session = shallowRef<CastSession | null>(null)
  let closed = ref<CastSessionClose | null>(null)
  const playbackState = shallowRef<CastPlaybackState | null>(null)
  const volume = ref(1)
  const pending = new Map<number, Pending>()
  /** what this page handed the device, by the address the device knows it by */
  const handed = new Map<string, CastMedia>()

  let request: CastRequest | undefined
  let connection: PresentationConnection | undefined
  let connecting: Promise<void> | undefined
  let sessionId: string | undefined
  let onSession: (() => void) | undefined
  let sequenceNumber = 0
  let mediaSessionId: number | undefined
  let contentId: string | undefined
  let isLoading = false
  /** the media session of the device that a load takes the place of */
  let replacedMediaSessionId: number | undefined

  const kinds: CastTarget['kinds'] = ['audio', 'video', 'image']
  const pickerTarget = computed<CastTarget>(() => ({
    id: TARGET_ID,
    name: unref(receiverName) ?? pickLabel(),
    description: unref(receiverName) ? 'Chromecast' : undefined,
    kinds,
    // the page cannot list the devices itself
    picker: true
  }))
  const listed = computed<CastTarget[] | undefined>(() =>
    unref(receivers)?.map(({ id, name: receiver, model, audioOnly }) => ({
      id,
      name: receiver,
      description: model || 'Chromecast',
      kinds: audioOnly ? ['audio'] : kinds
    }))
  )

  function onMediaStatus(statuses: MediaStatus[]) {
    const status = statuses[0]
    if (!status) {
      if (!isLoading && unref(playbackState)?.status !== 'ended') {
        playbackState.value = null
      }
      return
    }
    // the device still tells about the media before, which a load interrupted
    const isLate =
      isLoading &&
      (status.mediaSessionId === replacedMediaSessionId ||
        (status.media?.contentId !== undefined && status.media.contentId !== contentId))
    if (isLate) {
      return
    }
    if (status.media?.contentId) {
      contentId = status.media.contentId
    }
    mediaSessionId = status.mediaSessionId
    const media = contentId ? handed.get(contentId) : undefined
    if (!media) {
      playbackState.value = null
      return
    }
    const at = { media, position: status.currentTime ?? 0, at: Date.now() }
    switch (status.playerState) {
      case 'PLAYING':
        isLoading = false
        playbackState.value = { ...at, status: 'playing' }
        return
      case 'PAUSED':
        isLoading = false
        playbackState.value = { ...at, status: 'paused' }
        return
      case 'BUFFERING':
      case 'LOADING':
        playbackState.value = { ...at, status: 'loading' }
        return
    }
    switch (status.idleReason) {
      case 'FINISHED':
        playbackState.value = { ...at, status: 'ended' }
        return
      case 'ERROR':
        isLoading = false
        playbackState.value = { ...at, status: 'failed' }
        return
      case 'CANCELLED':
      case 'INTERRUPTED':
        playbackState.value = null
    }
  }

  function onSessionMessage(message: Envelope['message']) {
    const { friendlyName, capabilities, volume: receiverVolume } = message?.receiver ?? {}
    receiverCapabilities = capabilities ?? receiverCapabilities
    if (friendlyName) {
      receiverName.value = friendlyName
    }
    if (receiverVolume?.level !== undefined && receiverVolume.level !== null) {
      volume.value = receiverVolume.muted ? 0 : receiverVolume.level
    }
  }

  function onMessage(event: MessageEvent<string>) {
    let envelope: Envelope
    try {
      envelope = JSON.parse(event.data)
    } catch {
      return
    }
    if (envelope.type === 'new_session') {
      sessionId = envelope.message?.sessionId
      onSessionMessage(envelope.message)
      onSession?.()
      return
    }
    if (envelope.type === 'update_session') {
      onSessionMessage(envelope.message)
      return
    }
    const isMediaStatus =
      envelope.type === 'v2_message' && envelope.message?.type === 'MEDIA_STATUS'
    if (isMediaStatus) {
      onMediaStatus(envelope.message?.status ?? [])
    }
    const asked = pending.get(envelope.sequenceNumber as number)
    if (!asked) {
      return
    }
    pending.delete(envelope.sequenceNumber as number)
    clearTimeout(asked.timeout)
    // the browser answers what it handles by itself, like the volume, with an empty message
    if (envelope.type === 'v2_message' && (isMediaStatus || !envelope.message?.type)) {
      asked.resolve()
      return
    }
    asked.reject(new Error(`The cast device refused: ${envelope.message?.type || envelope.type}`))
  }

  function close(reason: CastSessionClose) {
    if (unref(session)) {
      closed.value = reason
      session.value = null
    }
  }

  /** the connection of the session closed while another device was being connected */
  let isLeftBehind = false

  function detach(gone: PresentationConnection) {
    if (connection !== gone) {
      return
    }
    // the browser ends the connection to a device when another one gets picked: its session stays
    // until the new one is there, so playback moves straight from one device to the other
    if (unref(isConnecting)) {
      isLeftBehind = true
    } else {
      close('lost')
    }
    connection = undefined
    sessionId = undefined
    mediaSessionId = undefined
    contentId = undefined
    isLoading = false
    receiverName.value = undefined
    receiverCapabilities = undefined
    playbackState.value = null
    handed.clear()
    for (const asked of pending.values()) {
      clearTimeout(asked.timeout)
      asked.reject(new Error('The connection to the cast device closed'))
    }
    pending.clear()
  }

  function send(message: Record<string, unknown>, timeoutMillis = COMMAND_TIMEOUT) {
    return new Promise<void>((resolve, reject) => {
      if (!connection || !sessionId) {
        reject(new Error('No cast device is connected'))
        return
      }
      const current = ++sequenceNumber
      const timeout = setTimeout(() => {
        pending.delete(current)
        reject(new Error('The cast device did not answer'))
      }, timeoutMillis)
      pending.set(current, { resolve, reject, timeout })
      connection.send(
        JSON.stringify({
          type: 'v2_message',
          message: { ...message, sessionId },
          sequenceNumber: current,
          timeoutMillis,
          clientId
        })
      )
    })
  }

  const onMedia = (type: string, more: Record<string, unknown> = {}) =>
    mediaSessionId === undefined ? Promise.resolve() : send({ type, mediaSessionId, ...more })

  const playback: CastPlayback = {
    state: playbackState,
    volume,
    play: () => onMedia('PLAY'),
    pause: () => onMedia('PAUSE'),
    seek: (position) => onMedia('SEEK', { currentTime: position }),
    async stop() {
      await onMedia('STOP_MEDIA')
      playbackState.value = null
    },
    async setVolume(level) {
      volume.value = level
      await send({ type: 'SET_VOLUME', volume: { level } })
    }
  }

  async function show(media: CastMedia, { position = 0, autoplay = true }: CastShowOptions = {}) {
    const url = deviceUrl(media.url)
    handed.set(url, media)
    contentId = url
    replacedMediaSessionId = mediaSessionId
    isLoading = true
    playbackState.value = { media, status: 'loading', position, at: Date.now() }
    try {
      await send(
        {
          type: 'LOAD',
          media: {
            contentId: url,
            contentType: media.mimeType,
            streamType: streamTypeOf(media),
            ...(media.duration && { duration: media.duration }),
            metadata: {
              metadataType: 0,
              ...(media.title && { title: media.title }),
              ...(media.caption && { subtitle: media.caption }),
              ...(media.imageUrl && { images: [{ url: deviceUrl(media.imageUrl) }] })
            }
          },
          autoplay,
          currentTime: position
        },
        LOAD_TIMEOUT
      )
    } catch (error) {
      isLoading = false
      if (unref(playbackState)?.media === media) {
        playbackState.value = { media, status: 'failed', position, at: Date.now() }
      }
      throw error
    }
  }

  function end() {
    const ending = connection
    if (!ending) {
      return Promise.resolve()
    }
    // stops the app on the device, an answer is not worth the wait
    send({ type: 'STOP' }).catch((): void => undefined)
    close('ended')
    detach(ending)
    ending.terminate()
    return Promise.resolve()
  }

  function attach(opened: PresentationConnection) {
    connection = opened
    sessionId = undefined
    mediaSessionId = undefined
    contentId = undefined
    isLoading = false
    playbackState.value = null
    handed.clear()
    opened.onmessage = (event) => connection === opened && onMessage(event)
    opened.onclose = () => detach(opened)
    opened.onterminate = () => detach(opened)
  }

  function waitForSession() {
    return new Promise<void>((resolve, reject) => {
      const timeout = setTimeout(() => {
        onSession = undefined
        reject(new Error('The cast device did not start in time'))
      }, SESSION_TIMEOUT)
      onSession = () => {
        clearTimeout(timeout)
        onSession = undefined
        resolve()
      }
    })
  }

  function open() {
    // another device got picked while one was connected: its session ends as the new one begins
    if (unref(session)) {
      closed.value = 'ended'
    }
    closed = ref<CastSessionClose | null>(null)
    // a session belongs to one connection: once another device is connected, it keeps the state it
    // had and its commands reach nobody, so what ends it cannot stop the device that follows
    const own = connection
    const state = shallowRef(unref(playbackState))
    watch(playbackState, (now) => connection === own && (state.value = now), { flush: 'sync' })
    const mine =
      <Args extends unknown[]>(command: (...args: Args) => Promise<void>) =>
      (...args: Args) =>
        connection === own ? command(...args) : Promise.resolve()
    session.value = {
      target: picked ?? unref(pickerTarget),
      closed,
      show: mine(show),
      playback: {
        state,
        volume,
        play: mine(playback.play),
        pause: mine(playback.pause),
        seek: mine(playback.seek),
        stop: mine(playback.stop),
        setVolume: mine(playback.setVolume)
      },
      end: mine(end)
    }
    return unref(session) as CastSession
  }

  async function start(receiver?: string) {
    attach(await (request as CastRequest).start(receiver))
    if (!sessionId) {
      await waitForSession()
    }
  }

  async function connect(
    wanted: CastTarget,
    { signal, kind }: { signal?: AbortSignal; kind?: CastKind } = {}
  ) {
    if (!request) {
      throw new Error('This browser cannot cast')
    }
    // with a device connected the picker is for another one: that one stays if nothing gets picked
    const previous = connection
    isConnecting.value = true
    try {
      const isListed = !!unref(listed)
      connecting ??= start(isListed ? wanted.id : undefined).finally(() => {
        connecting = undefined
      })
      await connecting
      // the browser cannot take a start back, so the device that answers gets ended below
      signal?.throwIfAborted()
      // the picker of the browser lists every device, a speaker for pictures too
      if (kind && kind !== 'audio' && receiverCapabilities?.includes('video_out') === false) {
        throw new Error(noScreen(unref(receiverName) ?? wanted.name))
      }
      picked = isListed ? wanted : undefined
      if (previous && previous !== connection) {
        previous.terminate()
      }
      return open()
    } catch (error) {
      // the picked device did not start: the one before it is gone by then
      isConnecting.value = false
      if (connection && connection !== previous) {
        const broken = connection
        detach(broken)
        broken.terminate()
      } else if (isLeftBehind) {
        close('lost')
      }
      throw error
    } finally {
      isLeftBehind = false
      isConnecting.value = false
    }
  }

  async function watchReceivers() {
    const list = await (request as Required<CastRequest>).getReceivers()
    const update = () => {
      receivers.value = list.value
      isAvailable.value = list.value.length > 0
    }
    list.onchange = update
    update()
  }

  async function watchAvailability() {
    try {
      if (request?.getReceivers) {
        await watchReceivers()
        return
      }
      const availability = await (request as CastRequest).getAvailability()
      isAvailable.value = availability.value
      availability.onchange = () => {
        isAvailable.value = availability.value
      }
    } catch {
      // the browser cannot watch for devices in the background, its device picker still works
      isAvailable.value = true
    }
  }

  /** a page that got reloaded finds the device it was connected to */
  async function rejoin() {
    try {
      attach(await (request as CastRequest).reconnect(AUTO_JOIN_PRESENTATION_ID))
      if (!sessionId) {
        await waitForSession()
      }
      open()
      send({ type: 'MEDIA_GET_STATUS' }).catch((): void => undefined)
    } catch {
      // nothing to come back to
    }
  }

  if (presentationRequest) {
    const params = new URLSearchParams({
      clientId,
      autoJoinPolicy: 'origin_scoped',
      defaultActionPolicy: 'create_session',
      launchTimeout: String(LAUNCH_TIMEOUT),
      supportedAppTypes: 'WEB'
    })
    request = new presentationRequest(`cast:${applicationId}?${params}`)
    watchAvailability()
    rejoin()
  }

  return {
    get name() {
      return name()
    },
    icon: 'wifi',
    state: computed(() =>
      unref(session)
        ? 'connected'
        : unref(isConnecting)
          ? 'connecting'
          : unref(isAvailable)
            ? 'available'
            : 'unavailable'
    ),
    targets: computed(
      () => unref(listed) ?? (unref(isAvailable) || unref(session) ? [unref(pickerTarget)] : [])
    ),
    session,
    connect
  }
}
