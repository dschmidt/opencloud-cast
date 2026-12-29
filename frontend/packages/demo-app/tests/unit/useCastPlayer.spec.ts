import type { CastMedia, CastPlaybackState, CastSession } from '@opencloud-eu/cast-pkg'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick, ref, shallowRef, unref, type App } from 'vue'
import { useCastPlayer } from '../../src/useCastPlayer'

const provider = { session: shallowRef<CastSession | null>(null) }

vi.mock('@opencloud-eu/web-pkg', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useExtensionRegistry: () => ({ requestExtensions: () => [{ provider }] })
}))

const stream = 'https://radio.example/stream.mp3'

function fakeAudio() {
  const audio = Object.assign(new EventTarget(), {
    src: '',
    play: vi.fn(async () => void audio.dispatchEvent(new Event('playing'))),
    pause: vi.fn(() => void audio.dispatchEvent(new Event('pause')))
  })
  return audio as typeof audio & HTMLAudioElement
}

function fakeSession(name = 'Kitchen') {
  const state = ref<CastPlaybackState | null>(null)
  const report = (media: CastMedia, status: CastPlaybackState['status']) =>
    (state.value = { media, status, position: 0, at: Date.now() })
  const session = {
    target: { id: name, name, kinds: ['audio'] },
    closed: ref(null),
    show: vi.fn(async (media: CastMedia, { autoplay }: { autoplay?: boolean } = {}) => {
      report(media, autoplay === false ? 'paused' : 'playing')
    }),
    playback: {
      state,
      volume: ref(1),
      play: vi.fn(async () => void report(unref(state)!.media, 'playing')),
      pause: vi.fn(async () => void report(unref(state)!.media, 'paused')),
      seek: vi.fn(),
      stop: vi.fn(),
      setVolume: vi.fn()
    },
    end: vi.fn()
  }
  return session as typeof session & CastSession
}

let app: App | undefined
afterEach(() => app?.unmount())

function setup() {
  provider.session.value = null
  const audio = fakeAudio()
  let player!: ReturnType<typeof useCastPlayer>
  app = createApp({
    setup() {
      player = useCastPlayer(audio)
      return (): null => null
    }
  })
  app.mount(document.createElement('div'))
  return { audio, player }
}

describe('the player of the demo app', () => {
  it('plays a stream in this browser while no device is picked', async () => {
    const { audio, player } = setup()

    await player.play(stream)

    expect(audio.src).toBe(stream)
    expect(unref(player.status)).toBe('playing')
    expect(unref(player.device)).toBeUndefined()
    expect(unref(player.media)?.title).toBe('radio.example')
  })

  it('hands what plays to the device that the user picks', async () => {
    const { audio, player } = setup()
    await player.play(stream)

    const session = fakeSession()
    provider.session.value = session
    await nextTick()
    await nextTick()

    expect(audio.pause).toHaveBeenCalled()
    expect(session.show).toHaveBeenCalledWith(expect.objectContaining({ url: stream }), {
      autoplay: true
    })
    expect(unref(player.device)).toBe('Kitchen')
    expect(unref(player.status)).toBe('playing')
  })

  it('pauses and plays on the device', async () => {
    const { player } = setup()
    const session = fakeSession()
    provider.session.value = session
    await nextTick()
    await player.play(stream)

    await player.toggle()
    expect(session.playback.pause).toHaveBeenCalled()
    expect(unref(player.status)).toBe('paused')

    await player.toggle()
    expect(session.playback.play).toHaveBeenCalled()
    expect(unref(player.status)).toBe('playing')
  })

  it('goes on in this browser when the device is given up', async () => {
    const { audio, player } = setup()
    provider.session.value = fakeSession()
    await nextTick()
    await player.play(stream)
    expect(audio.play).not.toHaveBeenCalled()

    provider.session.value = null
    await nextTick()
    await nextTick()

    expect(audio.play).toHaveBeenCalled()
    expect(unref(player.device)).toBeUndefined()
    expect(unref(player.status)).toBe('playing')
  })

  it('tells when the device cannot play the stream', async () => {
    const { player } = setup()
    const session = fakeSession()
    session.show.mockRejectedValueOnce(new Error('no'))
    provider.session.value = session
    await nextTick()
    await nextTick()

    await player.play(stream)

    expect(unref(player.status)).toBe('failed')
  })
})
