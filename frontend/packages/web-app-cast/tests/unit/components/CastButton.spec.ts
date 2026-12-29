import type {
  CastKind,
  CastProvider,
  CastProviderExtension,
  CastSession,
  CastTarget
} from '@opencloud-eu/cast-pkg'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref, shallowRef } from 'vue'
import CastButton from '../../../src/components/CastButton.vue'

const registered = shallowRef<CastProviderExtension[]>([])
const showErrorMessage = vi.fn()
vi.mock('@opencloud-eu/web-pkg', () => ({
  useExtensionRegistry: () => ({ requestExtensions: () => registered.value }),
  useMessages: () => ({ showErrorMessage })
}))

function provide(name: string, targets: CastTarget[]) {
  const session = shallowRef<CastSession | null>(null)
  const provider: CastProvider = {
    name,
    state: ref('available'),
    targets: ref(targets),
    session,
    connect: vi.fn(async (target: CastTarget) => {
      session.value = {
        target,
        closed: ref(null),
        end: vi.fn(async () => void (session.value = null))
      }
      return session.value
    })
  }
  registered.value = [...registered.value, { id: name, type: 'castProvider', provider }]
  return provider
}

const kitchen: CastTarget = { id: 'kitchen', name: 'Kitchen', kinds: ['audio'] }
const tv: CastTarget = { id: 'tv', name: 'Television', kinds: ['audio', 'video', 'image'] }

const mountButton = (kind: CastKind = 'audio', localLabel?: string) =>
  mount(CastButton, {
    props: { kind, localLabel },
    global: {
      directives: { OcTooltip: {} },
      stubs: {
        OcButton: { template: '<button><slot /></button>' },
        OcDrop: { template: '<div><slot /></div>' },
        OcIcon: true
      }
    }
  })

const targets = (wrapper: ReturnType<typeof mountButton>) => wrapper.findAll('.cast-menu-target')
const names = (wrapper: ReturnType<typeof mountButton>) =>
  targets(wrapper).map((entry) => entry.find('.cast-menu-name').text())
const current = (wrapper: ReturnType<typeof mountButton>) =>
  targets(wrapper)
    .filter((button) => button.attributes('aria-pressed') === 'true')
    .map((button) => button.find('.cast-menu-name').text())

enableAutoUnmount(afterEach)

describe('the cast button', () => {
  beforeEach(() => {
    registered.value = []
    showErrorMessage.mockClear()
    vi.spyOn(console, 'error').mockImplementation(() => undefined)
  })

  it('shows nothing without a provider', () => {
    expect(mountButton().html()).toBe('<!--v-if-->')
  })

  it('shows nothing while no device can play what the app plays', () => {
    provide('speakers', [kitchen])
    expect(mountButton('video').html()).toBe('<!--v-if-->')
  })

  it('opens its menu from a button of the app', () => {
    provide('screens', [tv])
    const wrapper = mount(CastButton, {
      props: { kind: 'image' },
      slots: {
        button: `<template #button="{ id, label, session }">
          <button :id="id" class="own" :aria-label="label" :aria-pressed="!!session" />
        </template>`
      },
      global: {
        directives: { OcTooltip: {} },
        stubs: {
          OcButton: { template: '<button><slot /></button>' },
          OcDrop: { props: ['toggle'], template: '<div :data-toggle="toggle"><slot /></div>' },
          OcIcon: true
        }
      }
    })

    const own = wrapper.find('button.own')
    expect(own.attributes('aria-label')).toBe('Show on another device')
    expect(wrapper.find('[data-toggle]').attributes('data-toggle')).toBe(`#${own.attributes('id')}`)
    expect(wrapper.find('[data-testid="cast-button"]').exists()).toBe(false)
  })

  it('speaks of showing for pictures and videos', () => {
    provide('screens', [tv])

    expect(mountButton('audio').find('.cast-menu-title').text()).toBe('Play on')
    const pictures = mountButton('image')
    expect(pictures.find('.cast-menu-title').text()).toBe('Show on')
    expect(pictures.find('button').attributes('aria-label')).toBe('Show on another device')
  })

  it('appears when a provider finds a device later', async () => {
    const provider = provide('speakers', [])
    const wrapper = mountButton()
    ;(provider.targets as { value: CastTarget[] }).value = [kitchen]
    await flushPromises()

    expect(names(wrapper)).toEqual(['This device', 'Kitchen'])
  })

  it('lists this device first, then the devices of all providers that fit', () => {
    provide('speakers', [kitchen])
    provide('screens', [tv])

    expect(names(mountButton('audio', 'This browser'))).toEqual([
      'This browser',
      'Kitchen',
      'Television'
    ])
    expect(names(mountButton('image'))).toEqual(['This device', 'Television'])
  })

  it('connects to the chosen device, and marks it', async () => {
    const provider = provide('speakers', [kitchen])
    const wrapper = mountButton()
    expect(current(wrapper)).toEqual(['This device'])

    await targets(wrapper)[1].trigger('click')
    await flushPromises()

    expect(provider.connect).toHaveBeenCalledWith(kitchen, {
      signal: expect.any(AbortSignal),
      kind: 'audio'
    })
    expect(current(wrapper)).toEqual(['Kitchen'])
  })

  it('asks the providers for their devices when it appears', () => {
    const provider = provide('speakers', [kitchen])
    provider.refresh = vi.fn(() => Promise.resolve())

    mountButton()

    expect(provider.refresh).toHaveBeenCalledTimes(1)
  })

  it('asks again when the user comes back to the page', () => {
    const provider = provide('speakers', [kitchen])
    provider.refresh = vi.fn(() => Promise.resolve())
    const wrapper = mountButton()

    document.dispatchEvent(new Event('visibilitychange'))
    expect(provider.refresh).toHaveBeenCalledTimes(2)

    wrapper.unmount()
    document.dispatchEvent(new Event('visibilitychange'))
    expect(provider.refresh).toHaveBeenCalledTimes(2)
  })

  it('shows that a device is being connected until it is', async () => {
    const provider = provide('speakers', [kitchen])
    let connected: (session: CastSession) => void = () => undefined
    vi.mocked(provider.connect).mockReturnValueOnce(new Promise((resolve) => (connected = resolve)))
    const wrapper = mountButton()

    await targets(wrapper)[1].trigger('click')
    expect(targets(wrapper)[1].attributes('aria-busy')).toBe('true')
    expect(wrapper.find('.cast-menu-radio-busy').exists()).toBe(true)

    connected({ target: kitchen, closed: ref(null), end: vi.fn() })
    await flushPromises()
    expect(targets(wrapper)[1].attributes('aria-busy')).toBe('false')
    expect(wrapper.find('.cast-menu-radio-busy').exists()).toBe(false)
  })

  it('gives up connecting when the user picks another device meanwhile', async () => {
    const speakers = provide('speakers', [kitchen])
    const screens = provide('screens', [tv])
    let signal: AbortSignal | undefined
    vi.mocked(speakers.connect).mockImplementationOnce(
      (_target, options) =>
        new Promise((_resolve, reject) => {
          signal = options?.signal
          signal?.addEventListener('abort', () => reject(signal?.reason))
        })
    )
    const wrapper = mountButton()

    await targets(wrapper)[1].trigger('click')
    await targets(wrapper)[2].trigger('click')
    await flushPromises()

    expect(signal?.aborted).toBe(true)
    expect(current(wrapper)).toEqual(['Television'])
    expect(screens.session.value?.target.id).toBe('tv')
    expect(wrapper.find('.cast-menu-radio-busy').exists()).toBe(false)
    expect(showErrorMessage).not.toHaveBeenCalled()
  })

  it('gives up connecting when the user picks this device meanwhile', async () => {
    const speakers = provide('speakers', [kitchen])
    let signal: AbortSignal | undefined
    vi.mocked(speakers.connect).mockImplementationOnce(
      (_target, options) =>
        new Promise((_resolve, reject) => {
          signal = options?.signal
          signal?.addEventListener('abort', () => reject(signal?.reason))
        })
    )
    const wrapper = mountButton()

    await targets(wrapper)[1].trigger('click')
    await targets(wrapper)[0].trigger('click')
    await flushPromises()

    expect(signal?.aborted).toBe(true)
    expect(current(wrapper)).toEqual(['This device'])
    expect(wrapper.find('.cast-menu-radio-busy').exists()).toBe(false)
  })

  it('ends the session of a provider that connects although the user picked another device', async () => {
    const speakers = provide('speakers', [kitchen])
    const screens = provide('screens', [tv])
    let connected: (session: CastSession) => void = () => undefined
    vi.mocked(speakers.connect).mockReturnValueOnce(new Promise((resolve) => (connected = resolve)))
    const wrapper = mountButton()

    await targets(wrapper)[1].trigger('click')
    await targets(wrapper)[2].trigger('click')
    await flushPromises()
    const late: CastSession = { target: kitchen, closed: ref(null), end: vi.fn() }
    ;(speakers.session as { value: CastSession | null }).value = late
    connected(late)
    await flushPromises()

    expect(late.end).toHaveBeenCalled()
    expect(screens.session.value?.target.id).toBe('tv')
  })

  it('ends the session of another provider before it connects', async () => {
    const speakers = provide('speakers', [kitchen])
    const screens = provide('screens', [tv])
    const wrapper = mountButton()
    await targets(wrapper)[1].trigger('click')
    await flushPromises()
    const { end } = speakers.session.value!

    await targets(wrapper)[2].trigger('click')
    await flushPromises()

    expect(end).toHaveBeenCalled()
    expect(screens.connect).toHaveBeenCalledWith(tv, {
      signal: expect.any(AbortSignal),
      kind: 'audio'
    })
    expect(current(wrapper)).toEqual(['Television'])
  })

  it('comes back to this device by choosing it', async () => {
    provide('speakers', [kitchen])
    const wrapper = mountButton()
    await targets(wrapper)[1].trigger('click')
    await flushPromises()

    await targets(wrapper)[0].trigger('click')
    await flushPromises()

    expect(current(wrapper)).toEqual(['This device'])
  })

  it('opens the picker of a target again while it is connected, and ends nothing before a device got picked', async () => {
    const speakers = provide('speakers', [kitchen])
    const browser = provide('browser', [{ ...tv, picker: true }])
    const wrapper = mountButton()
    await targets(wrapper)[1].trigger('click')
    await flushPromises()
    const { end } = speakers.session.value!

    vi.mocked(browser.connect).mockRejectedValueOnce(
      new DOMException('Dialog closed.', 'NotAllowedError')
    )
    await targets(wrapper)[2].trigger('click')
    await flushPromises()
    expect(end).not.toHaveBeenCalled()
    expect(showErrorMessage).not.toHaveBeenCalled()

    await targets(wrapper)[2].trigger('click')
    await flushPromises()
    expect(end).toHaveBeenCalled()

    await targets(wrapper)[2].trigger('click')
    await flushPromises()
    expect(browser.connect).toHaveBeenCalledTimes(3)
  })

  it('names where the targets of a provider are', () => {
    provide('speakers', [kitchen])
    expect(mountButton().find('.cast-menu-provider').text()).toBe('speakers')
  })

  it('tells the user when a device cannot be reached', async () => {
    const provider = provide('speakers', [kitchen])
    vi.mocked(provider.connect).mockRejectedValue(new Error('no answer'))
    const wrapper = mountButton()

    await targets(wrapper)[1].trigger('click')
    await flushPromises()

    expect(showErrorMessage).toHaveBeenCalledWith(
      expect.objectContaining({ title: '"Kitchen" could not be reached' })
    )
    expect(current(wrapper)).toEqual(['This device'])
  })
})
