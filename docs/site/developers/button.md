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
away. Until your app can count on the newer one, it renders the component of the
extension itself, as the demo app does:

```vue
<template>
  <component
    :is="button.content"
    v-for="button in buttons"
    :key="button.id"
    kind="audio"
    local-label="This browser"
  />
</template>

<script setup lang="ts">
import { castButtonExtensionPoint } from '@opencloud-eu/cast-pkg'
import { useExtensionRegistry } from '@opencloud-eu/web-pkg'
import { computed } from 'vue'

const extensionRegistry = useExtensionRegistry()
const buttons = computed(() => extensionRegistry.requestExtensions(castButtonExtensionPoint))
</script>
```

:::

### Bring your own button

The button looks like the buttons of OpenCloud Web. Where that does not fit, a dark
toolbar for example, your app renders the button itself in the slot `button`. The
menu, the devices and the state still come from OpenCloud Cast:

```vue
<custom-component-target
  :extension-point="castButtonExtensionPoint"
  :component-props="{ kind: 'image' }"
>
  <template #button="{ id, label, session }">
    <button :id="id" type="button" :aria-label="label" :aria-pressed="!!session">
      <oc-icon name="cast" :fill-type="session ? 'fill' : 'line'" />
    </button>
  </template>
</custom-component-target>
```

- `id` has to be the `id` of your button: a click on it opens the menu.
- `label` says what the button does, in the language of the user.
- `session` is the connection to the device that plays, or `null`.

`CustomComponentTarget` hands slots on like props: the newer OpenCloud Web does,
9.0.0 does not. With the older one, put the slot into the component you render
yourself.

## Play

The button only connects: the user picks a device in its menu, and a session with
that device appears. Playing is up to your app. It has four things to do.

The demo app of the repository does all of it for one stream, in a single file:
[`useCastPlayer.ts`](https://github.com/dschmidt/opencloud-cast/blob/main/frontend/packages/demo-app/src/useCastPlayer.ts).
The local stack shows it at `/cast-demo`.

### 1. Follow the sessions

Every provider holds the session of its device in `session`, a ref that is null
while it has none. Your app watches the providers and plays on the session that
came last:

```ts
import { castProviderExtensionPoint, type CastSession } from '@opencloud-eu/cast-pkg'
import { useExtensionRegistry } from '@opencloud-eu/web-pkg'
import { computed, shallowRef, unref, watch } from 'vue'

const extensionRegistry = useExtensionRegistry()
const sessions = computed(() =>
  extensionRegistry
    .requestExtensions(castProviderExtensionPoint)
    .map(({ provider }) => unref(provider.session))
    .filter((session): session is CastSession => !!session)
)

const current = shallowRef<CastSession | null>(null)
watch(sessions, (now, before = []) => {
  // while the user moves from one device to another, both sessions are there for a moment
  const next = now.find((session) => !before.includes(session)) ?? now.at(-1) ?? null
  if (next === current.value) {
    return
  }
  current.value = next
  if (next) {
    // a device took over: stop your own player and hand it what plays, see step 3
    audio.pause()
    void next.show?.(media, { position: audio.currentTime, autoplay: wasPlaying })
  } else if (wasPlaying) {
    // the device is given up: your own player goes on
    void audio.play()
  }
})
```

`audio`, `media` and `wasPlaying` stand for your own player here: its audio
element, what it plays and whether the user wants it to play. Without a session
your app plays by itself, as it did before.

### 2. Describe the media

The device fetches the media by itself. It has no cookie and no access token of
your user, so the address has to carry what it needs.

A file of OpenCloud gets a signed address, which is good for 20 minutes:

```ts
import type { CastMedia } from '@opencloud-eu/cast-pkg'
import { urlJoin } from '@opencloud-eu/web-client'
import { useClientService, useConfigStore, useUserStore } from '@opencloud-eu/web-pkg'

const clientService = useClientService()
const configStore = useConfigStore()
const userStore = useUserStore()

async function describe(file: { id: string; name: string; mimeType: string }): Promise<CastMedia> {
  return {
    url: await clientService.ocs.signUrl(
      urlJoin(configStore.serverUrl, 'dav/spaces', encodeURIComponent(file.id)),
      userStore.user.onPremisesSamAccountName
    ),
    mimeType: file.mimeType,
    title: file.name
  }
}
```

A stream of another host, like a radio station, goes as it is. A device plays
it, but your own player in the browser may not: the Content-Security-Policy of
OpenCloud Web only allows media of its own origin.

```ts
const station: CastMedia = {
  url: 'https://radio.example/stream.mp3',
  mimeType: 'audio/mpeg',
  title: 'Radio Example'
}
```

`caption`, `imageUrl` and `duration` are optional, a device shows them where it
can. See [Architecture](architecture.md#addresses-from-clients) for what a
provider accepts as an address.

### 3. Hand it to the device

```ts
await session.show?.(await describe(file), { position: 42, autoplay: true })
```

`position` is where the media starts, in seconds: pass where your own player was,
so playback goes on where the user left. `show` replaces what the device showed
before. For a picture that is all.

`show` rejects when the device cannot take the media, so catch that and tell
your user.

### 4. Steer and follow

Media that takes time has a remote control, `session.playback`. Its commands only
ask, what really happens on the device comes back as the state:

```ts
const playback = session.playback
if (playback) {
  await playback.pause()
  await playback.play()
  await playback.seek(90)
  await playback.setVolume(0.3)

  watch(
    () => unref(playback.state),
    (state) => {
      // null while the device is on nothing that this session handed it
      if (!state) return
      // state.media.url tells which media, state.status what it does:
      // loading, playing, paused, ended or failed
      const seconds =
        state.status === 'playing' ? state.position + (Date.now() - state.at) / 1000 : state.position
    }
  )
}
```

The state also changes when someone else steers the device, so take what your
player shows from it and not from the commands you sent. Compare
`state.media.url` with the address you handed over: until the device reports
your media, it is still loading it.

**What comes next.** A device with `playback.setNext` goes on by itself: call
`setNext(media)` with the media that follows, and the state names it when the
device gets there. A device without it reports `ended`, and your app calls `show`
with the next media.

**When it is over.** `session.closed` turns from null to `ended` when the user
picked another device or this one, and to `lost` when the device is gone. The
state still tells where playback was, so your own player can go on there.
`session.end()` ends the session from your app.
