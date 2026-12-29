import { defineConfig } from '@opencloud-eu/extension-sdk'

export default defineConfig({
  name: 'cast-server',
  test: { setupFiles: ['../../tests/unit/setup.ts'] }
})
