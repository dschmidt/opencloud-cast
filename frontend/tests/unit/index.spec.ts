import { castButtonExtensionPoint, castProviderExtensionPoint } from '@opencloud-eu/cast-pkg'
import { describe, expect, it, vi } from 'vitest'
import { createApp, unref } from 'vue'
import translations from '../../l10n/translations.json'
import app from '../../src/index'
import { gettext } from './fixtures/gettext'

vi.mock('@opencloud-eu/web-pkg', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useClientService: () => ({ httpAuthenticated: { get: () => Promise.reject(new Error()) } }),
  useAuthStore: () => ({ userContextReady: false, accessToken: '' }),
  useConfigStore: () => ({ serverUrl: 'https://cloud.example/' })
}))

const setup = () =>
  createApp({})
    .use(gettext)
    .runWithContext(() => app.setup({ applicationConfig: {} }))

describe('the app', () => {
  it('offers the extension points of the contract, the button and two providers', () => {
    const { extensionPoints, extensions } = setup()

    expect(unref(extensionPoints)).toEqual([castProviderExtensionPoint, castButtonExtensionPoint])
    expect(unref(extensions)).toEqual([
      expect.objectContaining({
        id: 'app.cast.button',
        type: 'customComponent',
        extensionPointIds: ['opencloud-cast.button']
      }),
      expect.objectContaining({
        id: 'app.cast.provider.speakers',
        type: 'castProvider',
        extensionPointIds: ['opencloud-cast.provider']
      }),
      expect.objectContaining({
        id: 'app.cast.provider.google-cast',
        type: 'castProvider',
        extensionPointIds: ['opencloud-cast.provider']
      })
    ])
  })

  it('has no page and no entry in the app menu', () => {
    const { routes, extensions } = setup()

    expect(routes).toBeUndefined()
    expect(unref(extensions).map(({ type }) => type)).not.toContain('appMenuItem')
  })

  it('brings its translations and names itself in the language of the user', () => {
    expect(setup().translations).toEqual(translations)
    expect(setup().appInfo.name).toBe('Cast')
    gettext.current = 'de'
    expect(setup().appInfo.name).toBe('Übertragen')
  })
})
