import '@opencloud-eu/extension-sdk/tailwind.css'
import { castButtonExtensionPoint, castProviderExtensionPoint } from '@opencloud-eu/cast-pkg'
import type { CastProviderExtension } from '@opencloud-eu/cast-pkg'
import {
  defineWebApplication,
  useAuthStore,
  useClientService,
  useConfigStore,
  type ClassicApplicationScript,
  type CustomComponentExtension,
  type Extension,
  type ExtensionPoint
} from '@opencloud-eu/web-pkg'
import { computed, markRaw, watch } from 'vue'
import { useGettext } from 'vue3-gettext'
import translations from '../l10n/translations.json'
import { appId } from './appId'
import CastButton from './components/CastButton.vue'
import { createOpenEvents } from './speakers/events'
import { createSpeakersProvider } from './speakers/speakers'

function setup(): ClassicApplicationScript {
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

  return {
    appInfo: { name: $gettext('Cast'), id: appId },
    translations,
    extensionPoints: computed<ExtensionPoint<Extension>[]>(() => [
      castProviderExtensionPoint,
      castButtonExtensionPoint
    ]),
    extensions: computed<Extension[]>(() => [button, speakersExtension])
  }
}

export default defineWebApplication({ setup })
