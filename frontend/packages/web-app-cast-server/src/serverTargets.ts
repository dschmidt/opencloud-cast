import type {
  CastMedia,
  CastPlayback,
  CastPlaybackState,
  CastProvider,
  CastSession,
  CastSessionClose,
  CastTarget
} from '@opencloud-eu/cast-pkg'
import { computed, markRaw, ref, shallowRef, unref, type Ref } from 'vue'
import TargetRooms from './TargetRooms.vue'

export interface Room {
  id: string
  name: string
  type: 'airplay' | 'chromecast' | 'local'
  selected: boolean
  volume: number
  offsetMs: number
  inSync: boolean
}

export interface RoomChange {
  selected?: boolean
  volume?: number
  offsetMs?: number
}

interface ServiceTarget extends CastTarget {
  type: string
  available: boolean
  rooms: Room[]
}

export interface Http {
  get(url: string): Promise<{ data: unknown }>
  patch(url: string, body: unknown): Promise<unknown>
  put(url: string, body: unknown): Promise<{ data: unknown }>
  post(url: string, body?: unknown): Promise<{ data: unknown }>
}

/** opens the stream of events of the service, and calls back with every one */
export type OpenEvents = (
  path: string,
  onEvent: (name: string, data: unknown) => void
) => () => void

/** what the service tells about a device */
interface ServicePlayback {
  entryId?: string
  status: 'idle' | 'loading' | 'playing' | 'paused' | 'ended' | 'failed'
  positionMs: number
  durationMs: number
  volume: number
  upcoming: string[]
  /** counts the states of one run of the service */
  seq: number
  run: string
}

/** what the panel with the rooms gets, it knows nothing else of the provider */
export interface ServerTargetsSession extends CastSession {
  rooms: Readonly<Ref<Room[]>>
  changeRoom(roomId: string, change: RoomChange): Promise<void>
}

export interface ServerTargetsProvider extends CastProvider {
  refresh(): Promise<void>
}

/** the devices of the service, like an OwnTone with the speakers it plays on */
export function createServerTargetsProvider(
  name: () => string,
  http: Http,
  openEvents: OpenEvents
): ServerTargetsProvider {
  const state = ref<'unavailable' | 'available' | 'connecting' | 'connected'>('unavailable')
  const targets = ref<CastTarget[]>([])
  const rooms = ref<Record<string, Room[]>>({})
  const session = shallowRef<CastSession | null>(null)
  let closed = ref<CastSessionClose | null>(null)

  async function refresh() {
    try {
      const { data } = await http.get('/api/cast/targets')
      const available = (data as { targets: ServiceTarget[] }).targets.filter((t) => t.available)
      targets.value = available.map(({ id, name, kinds, type }) => ({
        id,
        name,
        kinds,
        description: { owntone: 'OwnTone', mpd: 'MPD' }[type]
      }))
      rooms.value = Object.fromEntries(available.map((t) => [t.id, t.rooms]))
    } catch {
      // not allowed to use the devices, or no service: there is nothing to offer
      targets.value = []
      rooms.value = {}
    }
    const connected = unref(session)
    if (connected && !unref(targets).some(({ id }) => id === connected.target.id)) {
      closed.value = 'lost'
      session.value = null
    }
    state.value = unref(session) ? 'connected' : unref(targets).length ? 'available' : 'unavailable'
  }

  async function changeRoom(targetId: string, roomId: string, change: RoomChange) {
    const room = unref(rooms)[targetId]?.find(({ id }) => id === roomId)
    if (room) {
      Object.assign(room, change)
    }
    try {
      await http.patch(
        `/api/cast/targets/${encodeURIComponent(targetId)}/rooms/${encodeURIComponent(roomId)}`,
        change
      )
    } finally {
      await refresh()
    }
  }

  return {
    get name() {
      return name()
    },
    state,
    targets,
    session,
    refresh,
    panel: markRaw(TargetRooms),
    connect(target, { signal } = {}) {
      if (signal?.aborted) {
        return Promise.reject(signal.reason)
      }
      const previous = unref(session)
      if (previous?.target.id === target.id) {
        return Promise.resolve(previous)
      }
      previous?.end()
      const path = `/api/cast/targets/${encodeURIComponent(target.id)}/playback`
      const playbackState = shallowRef<CastPlaybackState | null>(null)
      const volume = ref(1)
      /** what the service holds for this session, by the ID it knows it by */
      let entries = new Map<string, CastMedia>()
      let nextId = 0
      /** the last state of the service that was followed */
      let followed = { run: '', seq: -1 }

      const hold = (media: CastMedia) => {
        const id = `${nextId++}`
        entries.set(id, media)
        return { id, url: media.url }
      }

      // a state comes as the answer to a command and as an event, in any order
      function follow(data: unknown) {
        const service = data as ServicePlayback
        if (service.run === followed.run && service.seq <= followed.seq) {
          return
        }
        followed = { run: service.run, seq: service.seq }
        volume.value = service.volume
        if (!service.entryId || service.status === 'idle') {
          playbackState.value = null
          return
        }
        const media = entries.get(service.entryId)
        if (!media) {
          // an entry from before the last command: what the device does with it tells nothing
          return
        }
        const kept = [service.entryId, ...service.upcoming]
        entries = new Map([...entries].filter(([id]) => kept.includes(id)))
        playbackState.value = {
          media,
          status: service.status,
          position: service.positionMs / 1000,
          at: Date.now()
        }
      }

      /**
       * An event that comes while a command is on its way may still tell about what was before,
       * so it waits for the answer: the numbers of the service put both in order then.
       */
      let asking = 0
      let waitingEvent: unknown
      async function ask(command: () => Promise<{ data: unknown }>) {
        asking += 1
        try {
          follow((await command()).data)
        } finally {
          asking -= 1
          if (!asking && waitingEvent) {
            follow(waitingEvent)
            waitingEvent = undefined
          }
        }
      }

      const closeEvents = openEvents(`${path}/events`, (name, data) => {
        if (name === 'playback' && asking) {
          waitingEvent = data
        } else if (name === 'playback') {
          follow(data)
        } else if (name === 'rooms') {
          rooms.value = { ...unref(rooms), [target.id]: data as Room[] }
        } else if (name === 'available' && data === false) {
          // the list of the service says whether the device is gone for good
          refresh()
        }
      })

      const playback: CastPlayback = {
        state: playbackState,
        volume,
        play: () => ask(() => http.post(`${path}/play`)),
        pause: () => ask(() => http.post(`${path}/pause`)),
        seek: (position) =>
          ask(() => http.put(`${path}/position`, { positionMs: Math.round(position * 1000) })),
        stop: () => {
          entries.clear()
          return ask(() => http.post(`${path}/stop`))
        },
        setVolume: (newVolume) => ask(() => http.put(`${path}/volume`, { volume: newVolume })),
        setNext: (media) => {
          const current = unref(playbackState)?.media
          entries = new Map([...entries].filter(([, held]) => held === current))
          return ask(() => http.put(`${path}/upcoming`, { entries: media ? [hold(media)] : [] }))
        }
      }

      closed = ref<CastSessionClose | null>(null)
      const connected: ServerTargetsSession = {
        target,
        closed,
        rooms: computed(() => unref(rooms)[target.id] ?? []),
        changeRoom: (roomId, change) => changeRoom(target.id, roomId, change),
        show(media, { position = 0, autoplay = true } = {}) {
          entries.clear()
          playbackState.value = { media, status: 'loading', position, at: Date.now() }
          return ask(() =>
            http.put(path, {
              entries: [hold(media)],
              positionMs: Math.round(position * 1000),
              autoplay
            })
          )
        },
        playback,
        async end() {
          closeEvents()
          closed.value = 'ended'
          session.value = null
          state.value = 'available'
          if (entries.size) {
            entries.clear()
            await http.post(`${path}/stop`).catch(() => {})
          }
        }
      }
      session.value = connected
      state.value = 'connected'
      return Promise.resolve(connected)
    }
  }
}
