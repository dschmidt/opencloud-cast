interface PresentationAvailability extends EventTarget {
  readonly value: boolean
  onchange: ((event: Event) => void) | null
}

interface PresentationConnection extends EventTarget {
  onmessage: ((event: MessageEvent<string>) => void) | null
  onclose: ((event: Event) => void) | null
  onterminate: ((event: Event) => void) | null
  send(message: string): void
}

interface PresentationRequest extends EventTarget {
  start(): Promise<PresentationConnection>
  reconnect(presentationId: string): Promise<PresentationConnection>
  getAvailability(): Promise<PresentationAvailability>
}

declare const PresentationRequest: (new (url: string) => PresentationRequest) | undefined

interface PresentationConnection {
  close(): void
  terminate(): void
}
