---
sidebar_position: 2
slug: /provider
title: Write a provider
---

# Write a provider

A provider knows one kind of device. It finds the devices, connects to one and
hands out a session. There are two places for one:

- **In the browser**, when the browser reaches the devices itself, like Google
  Cast. It is an extension of type `castProvider`, registered at
  `castProviderExtensionPoint` of `@opencloud-eu/cast-pkg`.
- **In the service**, when the devices listen in a network that only the server
  reaches, or speak a protocol that browsers cannot, like OwnTone and MPD. That is
  a driver in `backend/`, and one provider in the web app offers the devices of all
  drivers.

## In the browser

```ts
import { castProviderExtensionPoint, type CastProviderExtension } from '@opencloud-eu/cast-pkg'

const extension: CastProviderExtension = {
  id: 'com.example.cast.provider',
  type: 'castProvider',
  extensionPointIds: [castProviderExtensionPoint.id],
  provider: {
    name: 'Example',
    state, // 'unavailable' | 'available' | 'connecting' | 'connected'
    targets, // the devices, each with the kinds it can play
    session, // the current session, or null
    connect: (target) => connectTo(target)
  }
}
```

`targets` and `session` are refs: the button follows them. `state` is `connecting`
from the moment the user picks a target until its session is there. A target with
`picker` opens a device picker of its own when it gets connected, and again when it
is picked while connected. A provider can bring an `icon` for its group and a
`panel`, a component with the settings of the connected device, like the rooms of
a multiroom system and their volume.

## Rules for every provider

- A device gets the address of the media and fetches it itself.
- A session sets `closed` before it leaves `provider.session`, and its playback
  state still tells what the device did last then. An app goes on from there.
- A provider in the service hands a device a ticket, never the address it got. See
  [Architecture](../architecture.md#addresses-from-clients).
- A session of another user is not yours to read: the addresses in a queue are
  signed for whoever started it.
