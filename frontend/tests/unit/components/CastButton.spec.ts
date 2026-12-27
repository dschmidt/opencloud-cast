import type {
  CastKind,
  CastProvider,
  CastProviderExtension,
  CastSession,
  CastTarget
} from '@opencloud-eu/cast-pkg'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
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
      session.value = { target, end: vi.fn(async () => void (session.value = null)) }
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
        OcList: { template: '<ul><slot /></ul>' },
        OcIcon: true
      }
    }
  })

const names = (wrapper: ReturnType<typeof mountButton>) =>
  wrapper.findAll('li').map((entry) => entry.text())
const current = (wrapper: ReturnType<typeof mountButton>) =>
  wrapper
    .findAll('li button')
    .filter((button) => button.attributes('aria-current') === 'true')
    .map((button) => button.text())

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

    await wrapper.findAll('li button')[1].trigger('click')
    await flushPromises()

    expect(provider.connect).toHaveBeenCalledWith(kitchen)
    expect(current(wrapper)).toEqual(['Kitchen'])
  })

  it('ends the session of another provider before it connects', async () => {
    const speakers = provide('speakers', [kitchen])
    const screens = provide('screens', [tv])
    const wrapper = mountButton()
    await wrapper.findAll('li button')[1].trigger('click')
    await flushPromises()
    const { end } = speakers.session.value!

    await wrapper.findAll('li button')[2].trigger('click')
    await flushPromises()

    expect(end).toHaveBeenCalled()
    expect(screens.connect).toHaveBeenCalledWith(tv)
    expect(current(wrapper)).toEqual(['Television'])
  })

  it('comes back to this device by choosing it', async () => {
    provide('speakers', [kitchen])
    const wrapper = mountButton()
    await wrapper.findAll('li button')[1].trigger('click')
    await flushPromises()

    await wrapper.findAll('li button')[0].trigger('click')
    await flushPromises()

    expect(current(wrapper)).toEqual(['This device'])
  })

  it('tells the user when a device cannot be reached', async () => {
    const provider = provide('speakers', [kitchen])
    vi.mocked(provider.connect).mockRejectedValue(new Error('no answer'))
    const wrapper = mountButton()

    await wrapper.findAll('li button')[1].trigger('click')
    await flushPromises()

    expect(showErrorMessage).toHaveBeenCalledWith(
      expect.objectContaining({ title: '"Kitchen" could not be reached' })
    )
    expect(current(wrapper)).toEqual(['This device'])
  })
})
