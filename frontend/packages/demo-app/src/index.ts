import '@opencloud-eu/extension-sdk/tailwind.css'
import { defineWebApplication } from '@opencloud-eu/web-pkg'
import DemoApp from './DemoApp.vue'

export default defineWebApplication({
  setup: () => ({
    appInfo: { name: 'Cast demo', id: 'cast-demo' },
    routes: [
      {
        path: '/',
        name: 'cast-demo',
        component: DemoApp,
        meta: { authContext: 'user', title: 'Cast demo' }
      }
    ]
  })
})
