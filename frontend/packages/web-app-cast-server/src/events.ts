import type { OpenEvents } from './serverTargets'

const RETRY_MS = 2000

/**
 * Reads the events of the service with `fetch`: an `EventSource` sends no access token. The
 * service ends a stream after a while, and so does a network, so it opens the next one.
 */
export function createOpenEvents(
  getServerUrl: () => string,
  getAccessToken: () => string | undefined
): OpenEvents {
  return (path, onEvent) => {
    const abort = new AbortController()

    async function read() {
      const response = await fetch(new URL(path, getServerUrl()), {
        headers: { Authorization: `Bearer ${getAccessToken()}`, Accept: 'text/event-stream' },
        signal: abort.signal
      })
      if (!response.ok || !response.body) {
        throw new Error(`events: ${response.status}`)
      }
      const reader = response.body.pipeThrough(new TextDecoderStream()).getReader()
      let pending = ''
      for (;;) {
        const { value, done } = await reader.read()
        if (done) {
          return
        }
        const events = (pending + value).split('\n\n')
        pending = events.pop() ?? ''
        for (const event of events) {
          const lines = event.split('\n')
          const field = (name: string) =>
            lines
              .filter((line) => line.startsWith(`${name}:`))
              .map((line) => line.slice(name.length + 1).trim())
              .join('\n')
          const data = field('data')
          if (data) {
            onEvent(field('event') || 'message', JSON.parse(data))
          }
        }
      }
    }

    ;(async () => {
      while (!abort.signal.aborted) {
        const startedAt = Date.now()
        await read().catch(() => {})
        if (!abort.signal.aborted && Date.now() - startedAt < RETRY_MS) {
          await new Promise((resolve) => setTimeout(resolve, RETRY_MS))
        }
      }
    })()

    return () => abort.abort()
  }
}
