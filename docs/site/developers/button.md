---
sidebar_position: 1
slug: /button
title: Add the button to your app
---

# Add the button to your app

Your app plays music, shows photos or plays videos. To let its users do that on
another device, it renders one button. The button, its menu of devices and
everything behind it come from OpenCloud Cast. Your app never learns which kind of
device plays.

:::warning[Experimental]

The contract is not stable yet. Before 1.0 a release may change it without keeping the old way
working. Name the version you build against, and read the notes of a release
before you update.

:::

## The contract

`@opencloud-eu/cast-pkg` holds the types and the two extension points, and no user
interface. It is not on a registry yet: every release of OpenCloud Cast has it as
a file, with the code and its types. Name the version you build against:

```json
{
  "devDependencies": {
    "@opencloud-eu/cast-pkg": "https://github.com/dschmidt/opencloud-cast/releases/download/v<version>/cast-pkg-<version>.tgz"
  }
}
```

From 1.0 on the contract only grows: fields get added, none change their
meaning, and a change that breaks apps gets a new extension point ID.

## Render the button

```vue
<template>
  <custom-component-target
    :extension-point="castButtonExtensionPoint"
    :component-props="{ kind: 'audio', localLabel: $gettext('This browser') }"
  />
</template>

<script setup lang="ts">
import { castButtonExtensionPoint } from '@opencloud-eu/cast-pkg'
import { CustomComponentTarget } from '@opencloud-eu/web-pkg'
</script>
```

`kind` is what your app plays: `audio`, `video` or `image`. Devices that cannot
play it are not offered.

Nothing shows when OpenCloud Cast is not installed, and nothing shows while no
device can play the kind. So you can render the button without checking anything.

:::info[Needs a newer OpenCloud Web]

`CustomComponentTarget` of OpenCloud Web 9.0.0 does not pass `componentProps` on,
its `main` branch does. With the older one the button gets no `kind` and stays
away.

:::

## Play

The button connects, your app plays. It finds the session at the providers:

```ts
const providers = useExtensionRegistry()
  .requestExtensions(castProviderExtensionPoint)
  .map(({ provider }) => provider)
// each one has `session`, a ref: the connection to one device, or null
```

A session offers what its device can do:

- `session.show(media, { position, autoplay })` hands the device one media.
- `session.playback` is the remote control for media that takes time: its `state`
  (what plays, `status`, the position with the time it was taken) and `volume` are
  refs, `play`, `pause`, `seek`, `stop` and `setVolume` are commands. A device with
  `setNext` goes on with the next media by itself.
- `session.closed` tells why it is over: `ended` when someone picked another device,
  `lost` when the device is gone. The state still tells what played at that moment.
- `session.end()` ends it.

Media carries an address that the device fetches by itself, so for a file of
OpenCloud your app signs it. See
[Architecture](architecture.md#addresses-from-clients).
