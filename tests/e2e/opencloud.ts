import { pbkdf2Sync } from 'node:crypto'
import { expect, type APIRequestContext, type Browser, type Page } from '@playwright/test'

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

/** silence as a WAV file, small enough to upload in a test and long enough to watch it play */
export function silence(seconds: number) {
  const rate = 8000
  const size = seconds * rate * 2
  const header = Buffer.alloc(44)
  header.write('RIFF', 0)
  header.writeUInt32LE(36 + size, 4)
  header.write('WAVEfmt ', 8)
  header.writeUInt32LE(16, 16)
  header.writeUInt16LE(1, 20)
  header.writeUInt16LE(1, 22)
  header.writeUInt32LE(rate, 24)
  header.writeUInt32LE(rate * 2, 28)
  header.writeUInt16LE(2, 32)
  header.writeUInt16LE(16, 34)
  header.write('data', 36)
  header.writeUInt32LE(size, 40)
  return Buffer.concat([header, Buffer.alloc(size)])
}

/**
 * Uploads a file into the personal space of a user and answers with its signed address, as
 * OpenCloud Web makes one for a player that sends no access token.
 */
export async function signedFile(
  api: APIRequestContext,
  baseURL: string,
  authorization: string,
  name: string,
  content: Buffer
) {
  const headers = { authorization }
  const me = await (await api.get('/graph/v1.0/me', { headers })).json()
  const drives = await (await api.get("/graph/v1.0/me/drives?$filter=driveType eq 'personal'", { headers })).json()
  const path = `/dav/spaces/${encodeURIComponent(drives.value[0].id)}/${name}`
  expect((await api.put(path, { headers, data: content })).ok()).toBe(true)

  const key = (await (await api.get('/ocs/v1.php/cloud/user/signing-key?format=json', { headers })).json()).ocs.data[
    'signing-key'
  ]
  const url = new URL(path, baseURL)
  url.searchParams.set('OC-Credential', me.onPremisesSamAccountName)
  url.searchParams.set('OC-Date', new Date().toISOString())
  url.searchParams.set('OC-Expires', '1200')
  url.searchParams.set('OC-Verb', 'GET')
  const signature = pbkdf2Sync(url.toString(), key, 10000, 32, 'sha512').toString('hex')
  url.searchParams.set('OC-Algo', 'PBKDF2/10000-SHA512')
  url.searchParams.set('OC-Signature', signature)
  return url.toString()
}
