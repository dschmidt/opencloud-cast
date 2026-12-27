import { expect, type Browser, type Page } from '@playwright/test'

/** signs a demo user in, and returns the header with the access token that OpenCloud Web sends */
export async function signIn(page: Page, username: string, password = 'demo') {
  await page.goto('/')
  await page.getByLabel(/username/i).fill(username)
  await page.getByLabel(/password/i).fill(password)
  const signedIn = page.waitForRequest((request) => request.headers().authorization?.startsWith('Bearer ') ?? false)
  await page.getByRole('button', { name: /log in/i }).click()
  return (await signedIn).headers().authorization
}

/** the access token of a demo user, as the header to send it in */
export async function authorizationOf(browser: Browser, username: string) {
  let authorization: string | undefined
  // Chromium aborts requests while Docker still adds network interfaces.
  await expect(async () => {
    const page = await browser.newPage()
    page.setDefaultTimeout(10_000)
    try {
      authorization = await signIn(page, username)
    } finally {
      await page.close()
    }
  }).toPass({ timeout: 60_000 })
  return authorization!
}
