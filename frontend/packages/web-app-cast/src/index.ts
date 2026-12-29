import '@opencloud-eu/extension-sdk/tailwind.css'
import { castButtonExtensionPoint, castProviderExtensionPoint } from '@opencloud-eu/cast-pkg'
import type { CastProviderExtension } from '@opencloud-eu/cast-pkg'
import {
  defineWebApplication,
  useConfigStore,
  type AppConfigObject,
  type ClassicApplicationScript,
  type CustomComponentExtension,
  type Extension,
  type ExtensionPoint
} from '@opencloud-eu/web-pkg'
import { computed, markRaw } from 'vue'
import { useGettext } from 'vue3-gettext'
import translations from '../../../l10n/translations.json'
import { appId } from './appId'
import iconUrl from './assets/icon.svg'
import CastButton from './components/CastButton.vue'
import { createGoogleCastProvider } from './googleCast/googleCast'

const DEFAULT_MEDIA_RECEIVER_APPLICATION_ID = 'CC1AD845'

function setup({
  applicationConfig
}: {
  applicationConfig?: AppConfigObject
}): ClassicApplicationScript {
  const { $gettext } = useGettext()

  const button: CustomComponentExtension = {
    id: `com.github.opencloud-eu.${appId}.button`,
    extensionPointIds: [castButtonExtensionPoint.id],
    type: 'customComponent',
    content: markRaw(CastButton)
  }

  const configStore = useConfigStore()
  const providers: CastProviderExtension[] = []

  // a dev server is out of reach for a cast device, a proxy in its network stands in
  const devMediaOrigin = import.meta.env.DEV ? import.meta.env.VITE_CAST_MEDIA_ORIGIN : undefined
  const fromDevProxy = (url: string) =>
    url.startsWith(configStore.serverUrl)
      ? new URL(url.slice(configStore.serverUrl.length), `${devMediaOrigin}/`).href
      : url
  providers.push({
    id: `com.github.opencloud-eu.${appId}.provider.google-cast`,
    extensionPointIds: [castProviderExtensionPoint.id],
    type: 'castProvider',
    provider: createGoogleCastProvider({
      name: () => $gettext('In this network'),
      pickLabel: () => $gettext('Chromecast…'),
      noScreen: (device) => $gettext('"%{device}" has no screen', { device }),
      applicationId:
        applicationConfig?.receiverApplicationId || DEFAULT_MEDIA_RECEIVER_APPLICATION_ID,
      deviceUrl: devMediaOrigin ? fromDevProxy : undefined
    })
  })

  return {
    appInfo: { name: $gettext('Cast'), id: appId, icon: { src: iconUrl } },
    translations,
    extensionPoints: computed<ExtensionPoint<Extension>[]>(() => [
      castProviderExtensionPoint,
      castButtonExtensionPoint
    ]),
    extensions: computed<Extension[]>(() => [button, ...providers])
  }
}

export default defineWebApplication({ setup })
