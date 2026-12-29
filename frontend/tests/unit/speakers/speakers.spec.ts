import type { CastMedia } from '@opencloud-eu/cast-pkg'
import { describe, expect, it, vi } from 'vitest'
import { unref } from 'vue'
import {
  createSpeakersProvider,
  type Room,
  type SpeakersSession
} from '../../../src/speakers/speakers'

vi.mock('../../../src/speakers/SpeakerRooms.vue', () => ({ default: {} }))

const room = (id: string, selected = true): Room => ({
  id,
  name: id,
  type: 'airplay',
  selected,
  volume: 0.5,
  offsetMs: 0,
  inSync: true
})

const home = {
  id: 'home',
  name: 'Home',
  kinds: ['audio'],
  type: 'owntone',
  available: true,
  rooms: [room('kitchen'), room('bath', false)]
}
const shed = {
  id: 'shed',
  name: 'Shed',
  kinds: ['audio'],
  type: 'mpd',
  available: true,
  rooms: [] as Room[]
}
const cellar = { ...shed, id: 'cellar', name: 'Cellar', available: false }

const song = (name: string): CastMedia => ({
  url: `https://cloud/${name}`,
  mimeType: 'audio/mpeg',
  title: name
})

const playing = (seq: number, entryId: string, more: Record<string, unknown> = {}) => ({
  entryId,
  status: 'playing',
  positionMs: 0,
  durationMs: 60000,
  volume: 0.4,
  upcoming: [] as string[],
  seq,
  run: 'a',
  ...more
})

function setUp(listed: unknown[] = [home, shed, cellar]) {
  const service = { targets: listed }
  let onEvent: (name: string, data: unknown) => void = () => undefined
  const closeEvents = vi.fn()
  const http = {
    get: vi.fn(() => Promise.resolve({ data: structuredClone({ targets: service.targets }) })),
    patch: vi.fn(() => Promise.resolve()),
    put: vi.fn((): Promise<{ data: unknown }> => Promise.resolve({ data: playing(1, '0') })),
    post: vi.fn((): Promise<{ data: unknown }> => Promise.resolve({ data: playing(1, '0') }))
  }
  const openEvents = vi.fn((_path: string, callback: typeof onEvent) => {
    onEvent = callback
    return closeEvents
  })
  const provider = createSpeakersProvider(() => 'Speakers', http, openEvents)
  return {
    provider,
    http,
    openEvents,
    closeEvents,
    service,
    event: (name: string, data: unknown) => onEvent(name, data),
    connect: async (index = 0) => {
      await provider.refresh()
      return (await provider.connect(unref(provider.targets)[index])) as SpeakersSession
    }
  }
}

describe('the speakers of the server', () => {
  it('lists the devices that answer, and says what they are', async () => {
    const { provider } = setUp()

    await provider.refresh()

    expect(unref(provider.targets)).toEqual([
      { id: 'home', name: 'Home', kinds: ['audio'], description: 'OwnTone' },
      { id: 'shed', name: 'Shed', kinds: ['audio'], description: 'MPD' }
    ])
    expect(unref(provider.state)).toBe('available')
  })

  it('offers nothing when the service refuses', async () => {
    const { provider, http } = setUp()
    http.get.mockRejectedValue(new Error('403'))

    await provider.refresh()

    expect(unref(provider.targets)).toEqual([])
    expect(unref(provider.state)).toBe('unavailable')
  })

  it('answers with its session when the connected device gets connected again', async () => {
    const { provider, connect, openEvents } = setUp()
    const session = await connect()

    expect(await provider.connect(unref(provider.targets)[0])).toBe(session)
    expect(openEvents).toHaveBeenCalledTimes(1)
    expect(openEvents.mock.calls[0][0]).toBe('/api/cast/targets/home/playback/events')
  })

  it('ends its session when another device gets connected', async () => {
    const { provider, connect, closeEvents } = setUp()
    const first = await connect()

    const second = await provider.connect(unref(provider.targets)[1])

    expect(unref(first.closed)).toBe('ended')
    expect(closeEvents).toHaveBeenCalledTimes(1)
    expect(unref(provider.session)).toBe(second)
    expect(unref(second.closed)).toBeNull()
    expect(unref(provider.state)).toBe('connected')
  })

  it('hands a media to the device, and follows what the device does with it', async () => {
    const { connect, http } = setUp()
    const session = await connect()

    const shown = session.show(song('one'), { position: 12.5, autoplay: false })

    expect(unref(session.playback?.state)).toMatchObject({ status: 'loading', position: 12.5 })
    await shown
    expect(http.put).toHaveBeenCalledWith('/api/cast/targets/home/playback', {
      entries: [{ id: '0', url: 'https://cloud/one' }],
      positionMs: 12500,
      autoplay: false
    })
    expect(unref(session.playback?.state)).toMatchObject({ media: song('one'), status: 'playing' })
    expect(unref(session.playback?.volume)).toBe(0.4)
  })

  it('goes by the newest state, whether it comes as an answer or as an event', async () => {
    const { connect, event } = setUp()
    const session = await connect()
    await session.show(song('one'))

    event('playback', playing(3, '0', { status: 'paused', positionMs: 5000 }))
    event('playback', playing(2, '0', { positionMs: 4000 }))

    expect(unref(session.playback?.state)).toMatchObject({ status: 'paused', position: 5 })
  })

  it('keeps an event that comes during a command until the command got its answer', async () => {
    const { connect, event, http } = setUp()
    const session = await connect()
    await session.show(song('one'))
    let answer: (value: { data: unknown }) => void = () => undefined
    http.post.mockReturnValueOnce(new Promise((resolve) => (answer = resolve)))

    const paused = session.playback?.pause()
    event('playback', playing(5, '0', { status: 'paused' }))
    expect(unref(session.playback?.state)?.status).toBe('playing')
    answer({ data: playing(4, '0', { status: 'paused', positionMs: 1000 }) })
    await paused

    expect(unref(session.playback?.state)).toMatchObject({ status: 'paused', position: 0 })
  })

  it('follows a service that started again', async () => {
    const { connect, event } = setUp()
    const session = await connect()
    await session.show(song('one'))

    event('playback', {
      status: 'idle',
      positionMs: 0,
      durationMs: 0,
      volume: 1,
      upcoming: [],
      seq: 0,
      run: 'b'
    })

    expect(unref(session.playback?.state)).toBeNull()
  })

  it('leaves out what a device tells about media from before the last command', async () => {
    const { connect, event } = setUp()
    const session = await connect()
    await session.show(song('one'))

    event('playback', playing(2, 'gone', { status: 'ended' }))

    expect(unref(session.playback?.state)).toMatchObject({ media: song('one'), status: 'playing' })
  })

  it('names the next media, and knows it when the device goes on with it', async () => {
    const { connect, event, http } = setUp()
    const session = await connect()
    await session.show(song('one'))
    http.put.mockResolvedValueOnce({ data: playing(2, '0', { upcoming: ['1'] }) })

    await session.playback?.setNext?.(song('two'))
    expect(http.put).toHaveBeenLastCalledWith('/api/cast/targets/home/playback/upcoming', {
      entries: [{ id: '1', url: 'https://cloud/two' }]
    })
    event('playback', playing(3, '1'))

    expect(unref(session.playback?.state)?.media).toEqual(song('two'))
  })

  it('takes the next media back', async () => {
    const { connect, http } = setUp()
    const session = await connect()
    await session.show(song('one'))

    await session.playback?.setNext?.(null)

    expect(http.put).toHaveBeenLastCalledWith('/api/cast/targets/home/playback/upcoming', {
      entries: []
    })
  })

  it('sends the commands of the player', async () => {
    const { connect, http } = setUp()
    const session = await connect()
    await session.show(song('one'))

    await session.playback?.seek(30.2)
    await session.playback?.setVolume(0.1)
    await session.playback?.play()

    expect(http.put).toHaveBeenCalledWith('/api/cast/targets/home/playback/position', {
      positionMs: 30200
    })
    expect(http.put).toHaveBeenCalledWith('/api/cast/targets/home/playback/volume', { volume: 0.1 })
    expect(http.post).toHaveBeenLastCalledWith('/api/cast/targets/home/playback/play')
  })

  it('shows the rooms of its device, and what others change in them', async () => {
    const { connect, event } = setUp()
    const session = await connect()
    expect(unref(session.rooms).map(({ id }) => id)).toEqual(['kitchen', 'bath'])

    event('rooms', [room('kitchen', false)])

    expect(unref(session.rooms)).toEqual([room('kitchen', false)])
  })

  it('changes a room at once, and asks the service what became of it', async () => {
    const { connect, http } = setUp()
    const session = await connect()

    const changed = session.changeRoom('bath', { selected: true })

    expect(unref(session.rooms)[1].selected).toBe(true)
    await changed
    expect(http.patch).toHaveBeenCalledWith('/api/cast/targets/home/rooms/bath', { selected: true })
    expect(http.get).toHaveBeenCalledTimes(2)
    expect(unref(session.rooms)[1].selected).toBe(false)
  })

  it('closes its session as lost when the device is gone', async () => {
    const { provider, connect, service } = setUp()
    const session = await connect()
    service.targets = [shed]

    await provider.refresh()

    expect(unref(session.closed)).toBe('lost')
    expect(unref(provider.session)).toBeNull()
    expect(unref(provider.state)).toBe('available')
  })

  it('looks at the devices again when the service tells that its device does not answer', async () => {
    const { provider, connect, service, event } = setUp()
    const session = await connect()
    service.targets = [{ ...home, available: false }, shed]

    event('available', false)
    await vi.waitFor(() => expect(unref(session.closed)).toBe('lost'))

    expect(unref(provider.session)).toBeNull()
  })

  it('stops the device when its session ends while it holds media', async () => {
    const { provider, connect, http, closeEvents } = setUp()
    const session = await connect()
    await session.show(song('one'))

    await session.end()

    expect(http.post).toHaveBeenLastCalledWith('/api/cast/targets/home/playback/stop')
    expect(closeEvents).toHaveBeenCalled()
    expect(unref(session.closed)).toBe('ended')
    expect(unref(provider.state)).toBe('available')
  })

  it('leaves a device alone that it gave nothing', async () => {
    const { connect, http } = setUp()
    const session = await connect()

    await session.end()

    expect(http.post).not.toHaveBeenCalled()
  })
})
