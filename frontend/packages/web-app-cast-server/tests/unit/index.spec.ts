import { describe, expect, it, vi } from 'vitest'
import { createApp, unref } from 'vue'
import translations from '../../../../l10n/translations.json'
import app from '../../src/index'
import { gettext } from '../../../../tests/unit/fixtures/gettext'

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

describe('the app of the server', () => {
  it('offers the provider for the devices of the service and nothing else', () => {
    const { extensionPoints, extensions, routes } = setup()

    expect(extensionPoints).toBeUndefined()
    expect(routes).toBeUndefined()
    expect(unref(extensions)).toEqual([
      expect.objectContaining({
        id: 'com.github.dschmidt.cast-server.provider',
        type: 'castProvider',
        extensionPointIds: ['app.cast.provider']
      })
    ])
  })

  it('brings the translations and names itself in the language of the user', () => {
    expect(setup().translations).toEqual(translations)
    expect(setup().appInfo.name).toBe('Cast: devices of the server')
    gettext.current = 'de'
    expect(setup().appInfo.name).toBe('Cast: Geräte des Servers')
  })
})
