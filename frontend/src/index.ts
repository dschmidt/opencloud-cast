import '@opencloud-eu/extension-sdk/tailwind.css'
import { castButtonExtensionPoint, castProviderExtensionPoint } from '@opencloud-eu/cast-pkg'
import {
  defineWebApplication,
  type ClassicApplicationScript,
  type CustomComponentExtension,
  type Extension,
  type ExtensionPoint
} from '@opencloud-eu/web-pkg'
import { computed, markRaw } from 'vue'
import { useGettext } from 'vue3-gettext'
import translations from '../l10n/translations.json'
import { appId } from './appId'
import CastButton from './components/CastButton.vue'

function setup(): ClassicApplicationScript {
  const { $gettext } = useGettext()

  const button: CustomComponentExtension = {
    id: `app.${appId}.button`,
    extensionPointIds: [castButtonExtensionPoint.id],
    type: 'customComponent',
    content: markRaw(CastButton)
  }

  return {
    appInfo: { name: $gettext('Cast'), id: appId },
    translations,
    extensionPoints: computed<ExtensionPoint<Extension>[]>(() => [
      castProviderExtensionPoint,
      castButtonExtensionPoint
    ]),
    extensions: computed<Extension[]>(() => [button])
  }
}

export default defineWebApplication({ setup })
