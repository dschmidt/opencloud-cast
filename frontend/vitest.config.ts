import { defineConfig } from 'vitest/config'

export default defineConfig({
  test: { projects: ['packages/web-app-cast', 'packages/web-app-cast-server', 'packages/demo-app'] }
})
