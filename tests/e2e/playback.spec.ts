import { expect, test, type APIRequestContext } from '@playwright/test'
import { authorizationOf, signedFile, silence } from './opencloud'

// docker-compose.mpd.yml adds an MPD whose rooms play into nothing

const playback = '/api/cast/targets/mpd/playback'

test.describe.configure({ mode: 'serial' })

let headers: { authorization: string }
let first: string
let second: string

const state = async (api: APIRequestContext) => (await api.get(playback, { headers })).json()

test.beforeAll(async ({ browser, playwright, baseURL }) => {
  headers = { authorization: await authorizationOf(browser, 'alan') }
  const api = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true })
  first = await signedFile(api, baseURL!, headers.authorization, 'first.wav', silence(20))
  second = await signedFile(api, baseURL!, headers.authorization, 'second.wav', silence(20))
  await api.dispose()
})

test.afterAll(async ({ playwright, baseURL }) => {
  const api = await playwright.request.newContext({ baseURL, ignoreHTTPSErrors: true })
  await api.post(`${playback}/stop`, { headers })
  await api.dispose()
})

test('a device plays a file of OpenCloud that it fetches with a ticket', async ({ request }) => {
  const loaded = await request.put(playback, {
    headers,
    data: { entries: [{ id: 'first', url: first }], autoplay: true }
  })

  expect(loaded.status(), await loaded.text()).toBe(200)
  await expect.poll(async () => (await state(request)).positionMs).toBeGreaterThan(500)
  expect(await state(request)).toMatchObject({ entryId: 'first', status: 'playing', durationMs: 20000 })
})

test('it seeks, pauses and plays on', async ({ request }) => {
  const sought = await (await request.put(`${playback}/position`, { headers, data: { positionMs: 10000 } })).json()
  expect(sought.positionMs).toBeGreaterThanOrEqual(10000)

  const paused = await (await request.post(`${playback}/pause`, { headers })).json()
  expect(paused.status).toBe('paused')

  await request.post(`${playback}/play`, { headers })
  await expect.poll(async () => (await state(request)).status).toBe('playing')
})

test('it goes on with the entry that was named to follow', async ({ request }) => {
  const named = await request.put(`${playback}/upcoming`, {
    headers,
    data: { entries: [{ id: 'second', url: second }] }
  })
  expect((await named.json()).upcoming).toEqual(['second'])

  await request.put(`${playback}/position`, { headers, data: { positionMs: 19000 } })

  await expect.poll(async () => (await state(request)).entryId).toBe('second')
  expect(await state(request)).toMatchObject({ status: 'playing', upcoming: [] })
})

test('it tells when it is through', async ({ request }) => {
  await request.put(`${playback}/position`, { headers, data: { positionMs: 19000 } })

  // the device tells once that it is through with an entry, it is on nothing after that
  await expect
    .poll(async () => {
      const { status, entryId } = await state(request)
      return `${status} ${entryId}`
    })
    .toBe('ended second')
  expect((await state(request)).status).toBe('idle')
})

test('it takes no address that is not signed', async ({ request }) => {
  const response = await request.put(playback, {
    headers,
    data: { entries: [{ id: 'first', url: first.replace(/&OC-Signature=.*/, '') }], autoplay: true }
  })

  expect(response.status()).toBe(400)
})
