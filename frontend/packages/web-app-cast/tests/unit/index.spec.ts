import { castButtonExtensionPoint, castProviderExtensionPoint } from '@opencloud-eu/cast-pkg'
import { describe, expect, it, vi } from 'vitest'
import { createApp, unref } from 'vue'
import translations from '../../../../l10n/translations.json'
import app from '../../src/index'
import { gettext } from '../../../../tests/unit/fixtures/gettext'

vi.mock('@opencloud-eu/web-pkg', async (importOriginal) => ({
  ...(await importOriginal<object>()),
  useConfigStore: () => ({ serverUrl: 'https://cloud.example/' })
}))

const setup = (applicationConfig: Record<string, unknown> = {}) =>
  createApp({})
    .use(gettext)
    .runWithContext(() => app.setup({ applicationConfig }))

describe('the app', () => {
  it('offers the extension points of the contract, the button and Google Cast', () => {
    const { extensionPoints, extensions } = setup()

    expect(unref(extensionPoints)).toEqual([castProviderExtensionPoint, castButtonExtensionPoint])
    expect(unref(extensions)).toEqual([
      expect.objectContaining({
        id: 'com.github.opencloud-eu.cast.button',
        type: 'customComponent',
        extensionPointIds: ['app.cast.button']
      }),
      expect.objectContaining({
        id: 'com.github.opencloud-eu.cast.provider.google-cast',
        type: 'castProvider',
        extensionPointIds: ['app.cast.provider']
      })
    ])
  })

  it('has no page and no entry in the app menu', () => {
    const { routes, extensions } = setup()

    expect(routes).toBeUndefined()
    expect(unref(extensions).map(({ type }) => type)).not.toContain('appMenuItem')
  })

  it('brings its translations and keeps its name in every language', () => {
    expect(setup().translations).toEqual(translations)
    expect(setup().appInfo.name).toBe('Cast')
    gettext.current = 'de'
    expect(setup().appInfo.name).toBe('Cast')
  })
})
