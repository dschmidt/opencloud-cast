---
sidebar_position: 2
slug: /provider
title: Write a provider
---

# Write a provider

:::warning[Experimental]

The contract for providers is not stable yet. Before 1.0 a release may change it without keeping the old way
working. Name the version you build against, and read the notes of a release
before you update.

:::

A provider knows one kind of device. It finds the devices, connects to one and
hands out a session. There are two places for one:

- **In the browser**, when the browser reaches the devices itself, like Google
  Cast. It is an extension of type `castProvider`, registered at
  `castProviderExtensionPoint` of `@opencloud-eu/cast-pkg`.
- **In the service**, when the devices listen in a network that only the server
  reaches, or speak a protocol that browsers cannot, like OwnTone and MPD. That is
  a driver in `backend/`, and one provider in the web app `cast-server` offers the devices of all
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
    connect: (target, { signal } = {}) => connectTo(target, signal)
  }
}
```

`connect` gets a `signal` that aborts when the user picks something else while the
target connects. Then it rejects with an `AbortError` and leaves no session behind,
also when the device answers later.

It also gets the `kind` the app plays. A target that stands for a picker of its
own, like the device dialog of a browser, cannot leave out the devices that do not
fit: it rejects when the user picked one of them.

`targets` and `session` are refs: the button follows them. `state` is `connecting`
from the moment the user picks a target until its session is there. A target is
one device with the kinds it can play, so a speaker is not offered for a video. A
provider that cannot list its devices offers one target with `picker` instead: it
opens a device picker of its own when it gets connected, and again when it is
picked while connected. A provider can bring an `icon` for its group and a
`panel`, a component with the settings of the connected device, like the rooms of
a multiroom system and their volume.

## Where the page cannot reach the devices

A web view has no Presentation API, and a page cannot open the connection that a
Chromecast wants. The app around the web view fills that gap: it installs a
`PresentationRequest` for `cast:` addresses, backed by code of its own that finds
the devices and talks to them. The Google Cast provider needs nothing else. Two
additions to the standard let it list the devices in the menu instead of opening a
picker:

- `getReceivers()` answers `{ value, onchange }`, with `value` a list of
  `{ id, name, model?, audioOnly? }`.
- `start(id)` connects to one of them.

The apps of [OpenCloud Music](https://github.com/dschmidt/opencloud-music) do
that, for Linux and Android.

## Rules for every provider

- A device gets the address of the media and fetches it itself, or the provider
  fetches it for the device. An address works without a cookie or a header.
- A provider has one session. Connecting to another of its targets closes the
  session as `ended`, and the new one is there when `connect` answers. The button
  ends the sessions of other providers after that, so nothing plays in between.
- `setNext` takes the last call. When a call fails, the device keeps what it had.
- The state names media by its `url`.
- A session sets `closed` before it leaves `provider.session`, and its playback
  state still tells what the device did last then. An app goes on from there.
- A provider in the service hands a device a ticket, never the address it got. See
  [Architecture](architecture.md#addresses-from-clients).
- A session of another user is not yours to read: the addresses in a queue are
  signed for whoever started it.
