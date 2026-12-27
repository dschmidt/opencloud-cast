import { expect, test } from '@playwright/test'
import { signIn } from './opencloud'

test('OpenCloud Web loads the app, which shows nothing on its own', async ({ page }) => {
  const failed: string[] = []
  page.on('pageerror', (error) => failed.push(error.message))
  const loaded = page.waitForResponse((response) => /\/apps\/cast\/.+\.m?js/.test(response.url()))

  await signIn(page, 'alan')

  expect((await loaded).status()).toBe(200)
  await page.getByRole('button', { name: 'Application Switcher' }).click()
  await expect(page.getByRole('link', { name: 'Cast' })).toHaveCount(0)
  expect(failed).toEqual([])
})
