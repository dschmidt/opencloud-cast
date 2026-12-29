---
sidebar_position: 1
slug: /
title: Welcome
hide_table_of_contents: true
---

# Welcome to OpenCloud Cast

OpenCloud Cast is a sidecar for the apps of [OpenCloud](https://opencloud.eu) that
play or show something. It brings them the devices around you: the speakers in
the kitchen, the television, several rooms at once.

It is no app of its own. Other apps use it:

- **[OpenCloud Music](https://github.com/dschmidt/opencloud-music)** plays your
  music on your speakers.
- **[OpenCloud Photos](https://github.com/opencloud-eu/web-extensions/pull/529)**
  shows your pictures on the television.

Such an app renders one button, and you pick a device from its menu. Everything
behind the button comes from here, so every app offers the same devices.

:::note[This is an early version]

Music plays on the speakers of an OwnTone or an MPD, and on the Chromecasts that
the browser finds. Pictures and videos, a queue that plays on while no app is
open and rights per device are not there yet.
[Devices](user/devices.md) has the details.

:::

:::warning[Experimental]

Before 1.0 a release may change the contract for apps, the API of the service
and the settings without keeping the old way working.

:::

## Where to go

- **You want to play on a device:** [Play on another device](user/play.md) shows the
  menu and its rooms.
- **You want to know what your speakers can do:** [Devices](user/devices.md).
- **You run an OpenCloud server:** [Install](configuration/install.md) adds the
  service, with two extra files for opencloud-compose, and says who may use the
  devices.
- **You build an app for OpenCloud Web:** [Add the button to your app](developers/button.md).
- **You want to support another kind of device:** [Write a provider](developers/provider.md).
- **You want to know how it fits together:** [Architecture](developers/architecture.md).

All the settings are listed under [Configuration](/configuration/environment-variables).
