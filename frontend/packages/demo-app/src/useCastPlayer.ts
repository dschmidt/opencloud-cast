import {
  castProviderExtensionPoint,
  type CastMedia,
  type CastSession
} from '@opencloud-eu/cast-pkg'
import { useExtensionRegistry } from '@opencloud-eu/web-pkg'
import { computed, onBeforeUnmount, ref, shallowRef, unref, watch } from 'vue'

export type PlayerStatus = 'idle' | 'loading' | 'playing' | 'paused' | 'failed'

/**
 * Plays one stream: in this browser, or on the device of a cast session while there is one. It
 * is the whole of what an app does with the contract, see "Add the button to your app".
 */
export function useCastPlayer(audio: HTMLAudioElement = new Audio()) {
  const extensionRegistry = useExtensionRegistry()
  const sessions = computed(() =>
    extensionRegistry
      .requestExtensions(castProviderExtensionPoint)
      .map(({ provider }) => unref(provider.session))
      .filter((session): session is CastSession => !!session)
  )

  const session = shallowRef<CastSession | null>(null)
  const media = shallowRef<CastMedia | null>(null)
  const wanted = ref(false)
  const localStatus = ref<PlayerStatus>('idle')
  const failed = ref(false)

  audio.addEventListener('waiting', () => (localStatus.value = 'loading'))
  audio.addEventListener('playing', () => (localStatus.value = 'playing'))
  audio.addEventListener('pause', () => (localStatus.value = 'paused'))
  audio.addEventListener('error', () => (localStatus.value = 'failed'))

  const playHere = async () => {
    const current = unref(media)
    if (!current) {
      return
    }
    if (audio.src !== current.url) {
      audio.src = current.url
    }
    localStatus.value = 'loading'
    await audio.play().catch(() => (localStatus.value = 'failed'))
  }

  const show = async (on: CastSession) => {
    const current = unref(media)
    if (!current) {
      return
    }
    failed.value = false
    await on.show?.(current, { autoplay: unref(wanted) }).catch(() => (failed.value = true))
  }

  watch(sessions, (now, before = []) => {
    // while the user moves from one device to another, both sessions are there for a moment
    const next = now.find((one) => !before.includes(one)) ?? now.at(-1) ?? null
    if (next === unref(session)) {
      return
    }
    session.value = next
    if (next) {
      audio.pause()
      void show(next)
    } else if (unref(wanted)) {
      void playHere()
    }
  })

  const deviceState = computed(() => unref(unref(session)?.playback?.state) ?? null)

  const status = computed<PlayerStatus>(() => {
    if (!unref(media)) {
      return 'idle'
    }
    if (!unref(session)) {
      return unref(localStatus) === 'idle' ? 'paused' : unref(localStatus)
    }
    if (unref(failed)) {
      return 'failed'
    }
    const state = unref(deviceState)
    if (!state || state.media.url !== unref(media)?.url) {
      return unref(wanted) ? 'loading' : 'paused'
    }
    return state.status === 'ended' ? 'paused' : state.status
  })

  const play = async (url: string) => {
    media.value = { url, mimeType: 'audio/mpeg', title: new URL(url).host }
    wanted.value = true
    const on = unref(session)
    await (on ? show(on) : playHere())
  }

  const toggle = async () => {
    wanted.value = unref(status) !== 'playing' && unref(status) !== 'loading'
    const playback = unref(session)?.playback
    if (!unref(session)) {
      return unref(wanted) ? playHere() : audio.pause()
    }
    if (!unref(deviceState)) {
      return show(unref(session)!)
    }
    await (unref(wanted) ? playback?.play() : playback?.pause())?.catch(() => (failed.value = true))
  }

  onBeforeUnmount(() => audio.pause())

  return {
    /** the device that plays, undefined while this browser does */
    device: computed(() => unref(session)?.target.name),
    media,
    status,
    play,
    toggle
  }
}
