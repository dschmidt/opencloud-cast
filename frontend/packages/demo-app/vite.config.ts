import { defineConfig } from '@opencloud-eu/extension-sdk'

export default defineConfig({
  name: 'cast-demo',
  test: { setupFiles: ['../../tests/unit/setup.ts'] }
})
