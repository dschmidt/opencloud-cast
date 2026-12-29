import { expect, test } from '@playwright/test'
import { signIn } from './opencloud'

// SCREENSHOT names another file than the picture of the README, WIDTH another width: a pull
// request that changes the menu shows it before and after, see AGENTS.md
const path = process.env.SCREENSHOT ?? '../../docs/site/screenshot.png'
const width = Number(process.env.WIDTH ?? 960)

test.use({
  viewport: { width, height: 540 },
  deviceScaleFactor: 2,
  colorScheme: 'light',
  locale: 'en-US',
  launchOptions: { args: ['--force-prefers-reduced-motion', '--font-render-hinting=none'] }
})

test('screenshot of the menu', async ({ page }) => {
  await signIn(page, 'alan')
  await page.goto('/cast-demo')
  await page.getByTestId('cast-button').click()
  // the MPD of the stack, whose rooms play into nothing
  await page.getByRole('button', { name: /Silent rooms/ }).click()
  await expect(page.getByRole('switch', { name: 'Kitchen' })).toBeVisible()
  // the menu fades in
  await page.waitForTimeout(500)
  await page.screenshot({ path })
  await page.getByRole('button', { name: 'This browser' }).click()
})
