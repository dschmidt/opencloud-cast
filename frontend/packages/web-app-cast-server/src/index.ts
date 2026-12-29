import '@opencloud-eu/extension-sdk/tailwind.css'
import { castProviderExtensionPoint } from '@opencloud-eu/cast-pkg'
import type { CastProviderExtension } from '@opencloud-eu/cast-pkg'
import {
  defineWebApplication,
  useAuthStore,
  useClientService,
  useConfigStore,
  type Extension
} from '@opencloud-eu/web-pkg'
import { computed, watch } from 'vue'
import { useGettext } from 'vue3-gettext'
import translations from '../../../l10n/translations.json'
import iconUrl from './icon.svg'
import { createOpenEvents } from './events'
import { createServerTargetsProvider } from './serverTargets'

const appId = 'cast-server'

export default defineWebApplication({
  setup() {
    const { $gettext } = useGettext()
    const { httpAuthenticated } = useClientService()
    const authStore = useAuthStore()
    const configStore = useConfigStore()

    const serverTargets = createServerTargetsProvider(
      () => $gettext('Provided by the server'),
      httpAuthenticated,
      createOpenEvents(
        () => configStore.serverUrl,
        () => authStore.accessToken
      )
    )
    watch(
      () => authStore.userContextReady,
      (ready) => ready && serverTargets.refresh(),
      { immediate: true }
    )
    const provider: CastProviderExtension = {
      id: `com.github.dschmidt.${appId}.provider`,
      extensionPointIds: [castProviderExtensionPoint.id],
      type: 'castProvider',
      provider: serverTargets
    }

    return {
      appInfo: { name: $gettext('Cast: devices of the server'), id: appId, icon: { src: iconUrl } },
      translations,
      extensions: computed<Extension[]>(() => [provider])
    }
  }
})
