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

## The contract

`@opencloud-eu/cast-pkg` holds the types and the two extension points, and no user
interface. Until it is published, copy `frontend/packages/cast-pkg/src/index.ts`
into your app. The contract only grows: fields get added, none change their
meaning. A change that breaks apps gets a new extension point ID.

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

A session is the connection to one device. It offers what the device can do:

- `session.player`, a `RemotePlayer`: a queue with play, pause, seek, next,
  previous, repeat, shuffle and volume. The device plays the queue on its own, your
  app is the remote control and may close.
- `session.show(media)`: one picture or video, for devices with a screen.

Media is named **by reference**: the ID of a file in OpenCloud and its type, never
a URL. See [Architecture](../architecture.md#no-urls-from-clients) for why.

How your app gets the session of the button is not settled yet, see
[Architecture](../architecture.md#open-questions).
