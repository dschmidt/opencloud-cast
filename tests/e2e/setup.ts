import { expect, request, type FullConfig } from '@playwright/test'

export default async function setup(config: FullConfig) {
  const { baseURL } = config.projects[0].use
  const anonymous = await request.newContext({ baseURL, ignoreHTTPSErrors: true })
  for (const [path, answer] of [
    ['/status.php', 'productversion'],
    ['/api/cast/targets', 'access token']
  ]) {
    await expect
      .poll(() => anonymous.get(path).then((r) => r.text(), String), {
        message: `${path} answers`,
        timeout: 120_000
      })
      .toContain(answer)
  }
  await anonymous.dispose()
}
