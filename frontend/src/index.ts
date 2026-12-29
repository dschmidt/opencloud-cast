import '@opencloud-eu/extension-sdk/tailwind.css'
import { castButtonExtensionPoint, castProviderExtensionPoint } from '@opencloud-eu/cast-pkg'
import type { CastProviderExtension } from '@opencloud-eu/cast-pkg'
import {
  defineWebApplication,
  useAuthStore,
  useClientService,
  useConfigStore,
  type AppConfigObject,
  type ClassicApplicationScript,
  type CustomComponentExtension,
  type Extension,
  type ExtensionPoint
} from '@opencloud-eu/web-pkg'
import { computed, markRaw, watch } from 'vue'
import { useGettext } from 'vue3-gettext'
import translations from '../l10n/translations.json'
import { appId } from './appId'
import iconUrl from './assets/icon.svg'
import CastButton from './components/CastButton.vue'
import { createGoogleCastProvider } from './googleCast/googleCast'
import { createOpenEvents } from './speakers/events'
import { createSpeakersProvider } from './speakers/speakers'

const DEFAULT_MEDIA_RECEIVER_APPLICATION_ID = 'CC1AD845'

function setup({
  applicationConfig
}: {
  applicationConfig?: AppConfigObject
}): ClassicApplicationScript {
  const { $gettext } = useGettext()

  const button: CustomComponentExtension = {
    id: `app.${appId}.button`,
    extensionPointIds: [castButtonExtensionPoint.id],
    type: 'customComponent',
    content: markRaw(CastButton)
  }

  const { httpAuthenticated } = useClientService()
  const authStore = useAuthStore()
  const configStore = useConfigStore()
  const speakers = createSpeakersProvider(
    () => $gettext('Provided by the server'),
    httpAuthenticated,
    createOpenEvents(
      () => configStore.serverUrl,
      () => authStore.accessToken
    )
  )
  watch(
    () => authStore.userContextReady,
    (ready) => ready && speakers.refresh(),
    { immediate: true }
  )
  const speakersExtension: CastProviderExtension = {
    id: `app.${appId}.provider.speakers`,
    extensionPointIds: [castProviderExtensionPoint.id],
    type: 'castProvider',
    provider: speakers
  }

  // a dev server is out of reach for a cast device, a proxy in its network stands in
  const devMediaOrigin = import.meta.env.DEV ? import.meta.env.VITE_CAST_MEDIA_ORIGIN : undefined
  const fromDevProxy = (url: string) =>
    url.startsWith(configStore.serverUrl)
      ? new URL(url.slice(configStore.serverUrl.length), `${devMediaOrigin}/`).href
      : url
  const googleCast: CastProviderExtension = {
    id: `app.${appId}.provider.google-cast`,
    extensionPointIds: [castProviderExtensionPoint.id],
    type: 'castProvider',
    provider: createGoogleCastProvider({
      name: () => $gettext('In this network'),
      pickLabel: () => $gettext('Chromecast…'),
      applicationId:
        applicationConfig?.receiverApplicationId || DEFAULT_MEDIA_RECEIVER_APPLICATION_ID,
      deviceUrl: devMediaOrigin ? fromDevProxy : undefined
    })
  }

  return {
    appInfo: { name: $gettext('Cast'), id: appId, icon: { src: iconUrl } },
    translations,
    extensionPoints: computed<ExtensionPoint<Extension>[]>(() => [
      castProviderExtensionPoint,
      castButtonExtensionPoint
    ]),
    extensions: computed<Extension[]>(() => [button, speakersExtension, googleCast])
  }
}

export default defineWebApplication({ setup })
