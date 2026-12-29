import type { CastSession } from '@opencloud-eu/cast-pkg'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { unref, watch } from 'vue'
import { createGoogleCastProvider } from '../../../src/googleCast/googleCast'

interface Sent {
  type: string
  message: Record<string, any>
  sequenceNumber: number
  clientId: string
}

/** the browser's side of the Presentation API, with a device that answers */
function browser({
  available = true,
  joinable = false,
  receivers = undefined as { id: string; name: string; model?: string }[] | undefined,
  deviceUrl = undefined as ((url: string) => string) | undefined,
  capabilities = undefined as string[] | undefined
} = {}) {
  const sent: Sent[] = []
  const connection = {
    onmessage: null as ((event: MessageEvent<string>) => void) | null,
    onclose: null as (() => void) | null,
    onterminate: null as (() => void) | null,
    send: (data: string) => sent.push(JSON.parse(data)),
    close: vi.fn(),
    terminate: vi.fn()
  }
  const tell = (envelope: Record<string, unknown>) =>
    connection.onmessage?.({ data: JSON.stringify(envelope) } as MessageEvent<string>)
  const newSession = (volume = { level: 0.4, muted: false }) =>
    tell({
      type: 'new_session',
      message: {
        sessionId: 'session-1',
        receiver: { friendlyName: 'Kitchen', capabilities, volume }
      }
    })
  const mediaStatus = (status: Record<string, unknown>, sequenceNumber?: number) =>
    tell({
      type: 'v2_message',
      sequenceNumber,
      message: { type: 'MEDIA_STATUS', status: [{ mediaSessionId: 7, ...status }] }
    })
  const urls: string[] = []
  const list = { value: receivers ?? [], onchange: null as (() => void) | null }
  const start = vi.fn((receiver?: string) => {
    void receiver
    setTimeout(() => newSession())
    return Promise.resolve(connection)
  })
  class Request {
    constructor(url: string) {
      urls.push(url)
    }
    start = start
    reconnect = () => {
      if (!joinable) {
        return Promise.reject(new Error('nothing to join'))
      }
      setTimeout(() => newSession())
      return Promise.resolve(connection)
    }
    getAvailability = () => Promise.resolve({ value: available, onchange: null })
    getReceivers = receivers ? () => Promise.resolve(list) : undefined
  }
  const provider = createGoogleCastProvider({
    name: () => 'In this network',
    pickLabel: () => 'Chromecast…',
    applicationId: 'APP',
    deviceUrl,
    presentationRequest: Request as unknown as new (url: string) => PresentationRequest
  })
  return { provider, sent, connection, tell, mediaStatus, urls, start, list }
}

const song = { url: 'https://cloud.example/dav/spaces/s1?OC-Signature=a', mimeType: 'audio/mpeg' }
const flush = () => new Promise((resolve) => setTimeout(resolve))

async function playing() {
  const device = browser()
  await flush()
  const session = await device.provider.connect(unref(device.provider.targets)[0])
  const shown = session.show?.({ ...song, title: 'Song', duration: 200 }, { position: 12 })
  const load = device.sent.at(-1) as Sent
  device.mediaStatus(
    { playerState: 'PLAYING', currentTime: 12, media: { contentId: song.url } },
    load.sequenceNumber
  )
  await shown
  return { ...device, session: session as CastSession, load }
}

describe('the provider for cast devices in the network of the browser', () => {
  beforeEach(() => vi.useRealTimers())
  afterEach(() => vi.restoreAllMocks())

  it('offers nothing in a browser that cannot cast', () => {
    const provider = createGoogleCastProvider({
      name: () => '',
      pickLabel: () => '',
      applicationId: 'APP',
      presentationRequest: undefined
    })

    expect(unref(provider.targets)).toEqual([])
    expect(unref(provider.state)).toBe('unavailable')
  })

  it('offers one entry for the device picker while the browser finds a device', async () => {
    const { provider, urls } = browser()
    await flush()

    expect(urls[0]).toMatch(/^cast:APP\?/)
    expect(unref(provider.state)).toBe('available')
    expect(unref(provider.targets)).toEqual([
      {
        id: 'google-cast',
        name: 'Chromecast…',
        description: undefined,
        kinds: expect.any(Array),
        picker: true
      }
    ])
  })

  it('offers nothing while the browser finds no device', async () => {
    const { provider } = browser({ available: false })
    await flush()

    expect(unref(provider.targets)).toEqual([])
  })

  it('names the session after the device the user picked, with its volume', async () => {
    const { provider } = browser()
    await flush()
    const session = await provider.connect(unref(provider.targets)[0])

    expect(session.target).toMatchObject({ name: 'Kitchen', description: 'Chromecast' })
    expect(unref(session.playback?.volume)).toBe(0.4)
    expect(unref(provider.state)).toBe('connected')
  })

  it('lets go of a device without a screen that got picked for pictures', async () => {
    const device = browser({ capabilities: ['audio_out'] })
    await flush()
    const [picker] = unref(device.provider.targets)

    await expect(device.provider.connect(picker, { kind: 'image' })).rejects.toThrow(
      'Kitchen has no screen'
    )
    expect(device.connection.terminate).toHaveBeenCalled()
    expect(unref(device.provider.session)).toBeNull()

    await expect(device.provider.connect(picker, { kind: 'audio' })).resolves.toBeTruthy()
  })

  it('loads a picture as media without a stream', async () => {
    const device = browser()
    await flush()
    const session = await device.provider.connect(unref(device.provider.targets)[0])
    const picture = {
      url: 'https://cloud.example/photo.jpg?OC-Signature=a',
      mimeType: 'image/jpeg'
    }
    session.show?.(picture).catch((): void => undefined)

    expect((device.sent.at(-1) as Sent).message).toMatchObject({
      type: 'LOAD',
      media: { contentId: picture.url, contentType: 'image/jpeg', streamType: 'NONE' }
    })
  })

  it('loads media at a position and reports what the device does with it', async () => {
    const { session, load, mediaStatus } = await playing()

    expect(load.message).toMatchObject({
      type: 'LOAD',
      sessionId: 'session-1',
      currentTime: 12,
      autoplay: true,
      media: {
        contentId: song.url,
        contentType: 'audio/mpeg',
        streamType: 'BUFFERED',
        metadata: { title: 'Song' }
      }
    })
    expect(unref(session.playback?.state)).toMatchObject({ status: 'playing', position: 12 })

    // the device names the media only when it changes
    mediaStatus({ playerState: 'PAUSED', currentTime: 30 })
    expect(unref(session.playback?.state)).toMatchObject({ status: 'paused', position: 30 })

    mediaStatus({ playerState: 'IDLE', idleReason: 'FINISHED', currentTime: 200 })
    expect(unref(session.playback?.state)).toMatchObject({ status: 'ended' })
  })

  it('leaves out what the device still tells about the media before', async () => {
    const { session, sent, mediaStatus } = await playing()
    const other = {
      url: 'https://cloud.example/dav/spaces/s2?OC-Signature=b',
      mimeType: 'audio/mpeg'
    }
    const states: unknown[] = []
    const stop = watch(session.playback!.state, (state) => states.push(state?.media.url), {
      flush: 'sync'
    })

    const shown = session.show?.(other)
    mediaStatus({ playerState: 'IDLE', idleReason: 'INTERRUPTED', media: { contentId: song.url } })
    mediaStatus({ mediaSessionId: 8, playerState: 'BUFFERING' })
    mediaStatus(
      { mediaSessionId: 8, playerState: 'PLAYING', media: { contentId: other.url } },
      (sent.at(-1) as Sent).sequenceNumber
    )
    await shown
    stop()

    expect(new Set(states)).toEqual(new Set([other.url]))
    expect(unref(session.playback?.state)).toMatchObject({ status: 'playing', media: other })
  })

  it('steers the media session of the device', async () => {
    const { session, sent } = await playing()

    session.playback?.pause()
    session.playback?.play()
    session.playback?.seek(42)

    expect(sent.slice(-3).map(({ message }) => message)).toEqual([
      { type: 'PAUSE', mediaSessionId: 7, sessionId: 'session-1' },
      { type: 'PLAY', mediaSessionId: 7, sessionId: 'session-1' },
      { type: 'SEEK', mediaSessionId: 7, currentTime: 42, sessionId: 'session-1' }
    ])
  })

  it('sets the volume of the device and follows it', async () => {
    const { session, sent, tell } = await playing()

    const set = session.playback?.setVolume(0.1)
    const asked = sent.at(-1) as Sent
    expect(asked.message).toMatchObject({ type: 'SET_VOLUME', volume: { level: 0.1 } })
    tell({ type: 'v2_message', sequenceNumber: asked.sequenceNumber, message: {} })
    await set

    tell({
      type: 'update_session',
      message: { sessionId: 'session-1', receiver: { volume: { level: 0.3, muted: false } } }
    })
    expect(unref(session.playback?.volume)).toBe(0.3)
  })

  it('has no state for media that someone else put on the device', async () => {
    const { session, mediaStatus } = await playing()

    mediaStatus({ playerState: 'PLAYING', media: { contentId: 'https://elsewhere.example/a' } })

    expect(unref(session.playback?.state)).toBeNull()
  })

  it('reports media the device cannot load as failed', async () => {
    const { provider, sent, tell } = browser()
    await flush()
    const session = await provider.connect(unref(provider.targets)[0])
    const shown = session.show?.(song)
    tell({
      type: 'v2_message',
      sequenceNumber: (sent.at(-1) as Sent).sequenceNumber,
      message: { type: 'LOAD_FAILED' }
    })

    await expect(shown).rejects.toThrow('LOAD_FAILED')
    expect(unref(session.playback?.state)).toMatchObject({ status: 'failed' })
  })

  it('sends a device that cannot reach a dev server to another origin', async () => {
    const { provider, sent } = browser({
      deviceUrl: (url) => url.replace('https://cloud.example', 'http://192.0.2.1:9280')
    })
    await flush()
    const session = await provider.connect(unref(provider.targets)[0])
    session.show?.(song)?.catch((): void => undefined)

    expect((sent.at(-1) as Sent).message.media.contentId).toBe(
      'http://192.0.2.1:9280/dav/spaces/s1?OC-Signature=a'
    )
  })

  it('stops the app on the device and lets go of it', async () => {
    const { provider, session, sent, connection } = await playing()

    // an app reads where playback was the moment the session is gone
    let left: unknown
    const stop = watch(provider.session, () => (left = unref(session.playback?.state)?.status), {
      flush: 'sync'
    })
    await session.end()
    stop()

    expect(left).toBe('playing')
    expect(unref(session.closed)).toBe('ended')
    expect((sent.at(-1) as Sent).message).toMatchObject({ type: 'STOP' })
    expect(unref(provider.session)).toBeNull()
    expect(unref(provider.targets).map(({ name }) => name)).toEqual(['Chromecast…'])
  })

  it('opens the device picker again for another device, and keeps this one if none gets picked', async () => {
    const { provider, session, start, connection, sent } = await playing()

    start.mockRejectedValueOnce(new DOMException('Dialog closed.', 'NotAllowedError'))
    await expect(provider.connect(unref(provider.targets)[0])).rejects.toThrow('Dialog closed.')
    expect(unref(provider.session)).toBe(session)
    expect(unref(session.playback?.state)).toMatchObject({ status: 'playing' })

    const next = {
      onmessage: null as ((event: MessageEvent<string>) => void) | null,
      onclose: null as (() => void) | null,
      onterminate: null as (() => void) | null,
      send: vi.fn(),
      close: vi.fn(),
      terminate: vi.fn()
    }
    start.mockImplementationOnce(() => {
      // the browser ends the connection to the device before, ahead of the new one
      connection.onterminate?.()
      setTimeout(() =>
        next.onmessage?.({
          data: JSON.stringify({
            type: 'new_session',
            message: { sessionId: 'session-2', receiver: { friendlyName: 'Office' } }
          })
        } as MessageEvent<string>)
      )
      return Promise.resolve(next as never)
    })
    const seen: unknown[] = []
    const stop = watch(provider.session, (now) => seen.push(now), { flush: 'sync' })
    const other = await provider.connect(unref(provider.targets)[0])
    stop()
    expect(start).toHaveBeenCalledTimes(3)
    expect(other).not.toBe(session)
    // the session of the device before goes straight over into the new one
    expect(seen).toEqual([other])
    expect(unref(session.closed)).toBe('ended')
    expect(unref(other.closed)).toBeNull()
    expect(unref(other.playback?.state)).toBeNull()

    // what ends the session of the device before reaches neither device, and it keeps its state
    const before = sent.length
    await session.playback?.stop()
    await session.end()
    expect(sent.length).toBe(before)
    expect(next.send).not.toHaveBeenCalled()
    expect(unref(session.playback?.state)).toMatchObject({ status: 'playing' })
    expect(unref(provider.session)).toBe(other)
  })

  it('loses the session when the device before is gone and the picked one does not start', async () => {
    const { provider, session, start, connection } = await playing()
    start.mockImplementationOnce(() => {
      connection.onterminate?.()
      return Promise.reject(new Error('no route'))
    })

    await expect(provider.connect(unref(provider.targets)[0])).rejects.toThrow('no route')

    expect(unref(session.closed)).toBe('lost')
    expect(unref(provider.session)).toBeNull()
  })

  it('lets go when the device ends the connection', async () => {
    const { provider, session, connection } = await playing()
    let left: unknown
    const stop = watch(provider.session, () => (left = unref(session.playback?.state)?.status), {
      flush: 'sync'
    })

    connection.onterminate?.()
    stop()

    expect(unref(session.closed)).toBe('lost')
    expect(left).toBe('playing')
    expect(unref(provider.session)).toBeNull()
    expect(unref(provider.state)).toBe('available')
  })

  it('finds the device again after a reload of the page', async () => {
    const { provider, sent } = browser({ joinable: true })
    await flush()

    expect(unref(provider.session)?.target.name).toBe('Kitchen')
    expect((sent.at(-1) as Sent).message).toMatchObject({ type: 'MEDIA_GET_STATUS' })
  })

  describe('in a web view that lists the devices', () => {
    const receivers = [
      { id: 'a', name: 'Kitchen', model: 'Chromecast Audio', audioOnly: true },
      { id: 'b', name: 'Bath' }
    ]

    it('offers every device as a target of its own', async () => {
      const { provider } = browser({ receivers })
      await flush()

      expect(unref(provider.targets)).toEqual([
        { id: 'a', name: 'Kitchen', description: 'Chromecast Audio', kinds: ['audio'] },
        { id: 'b', name: 'Bath', description: 'Chromecast', kinds: ['audio', 'video', 'image'] }
      ])
      expect(unref(provider.state)).toBe('available')
    })

    it('starts on the device that got picked', async () => {
      const { provider, start } = browser({ receivers })
      await flush()

      const session = await provider.connect(unref(provider.targets)[1])

      expect(start).toHaveBeenCalledWith('b')
      expect(session.target.id).toBe('b')
    })

    it('follows the devices that come and go', async () => {
      const { provider, list } = browser({ receivers })
      await flush()

      list.value = []
      list.onchange?.()

      expect(unref(provider.targets)).toEqual([])
      expect(unref(provider.state)).toBe('unavailable')
    })
  })
})
