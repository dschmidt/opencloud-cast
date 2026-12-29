import { defineConfig } from '@opencloud-eu/extension-sdk'

export default defineConfig({
  name: 'cast',
  test: { setupFiles: ['../../tests/unit/setup.ts'] }
})
