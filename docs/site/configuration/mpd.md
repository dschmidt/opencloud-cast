---
sidebar_position: 0.3
slug: /mpd
title: Speakers with MPD
---

# Speakers with MPD

The [Music Player Daemon](https://www.musicpd.org/) plays on the sound card of its
host and on what else its outputs lead to. OpenCloud Cast tells it what to play.
It is the simple way to one speaker, like a Raspberry Pi with
[moOde](https://moodeaudio.org/), which runs an MPD already. For several speakers
in time with each other, use [OwnTone](./owntone.md).

## What MPD needs

MPD fetches what it plays from the service, so it needs its input plugin for
addresses, which most builds have:

```
input {
  plugin "curl"
}
```

Every `audio_output` of its configuration shows up as a room that users switch on
and off. MPD has one volume for all of them.

## Point the service to it

```bash
CAST_MPD_ADDR=192.168.0.10:6600
```

`CAST_MPD_NAME` sets the name that users see, `CAST_MPD_PASSWORD` the password of
an MPD that asks for one. When MPD does not reach the address of OpenCloud, name
one that it does:

```bash
CAST_DEVICE_URL=http://192.168.0.5:9112
```

:::warning[Whoever reaches MPD controls it]

An MPD without a password takes commands from everyone who reaches its port, and
the group of `CAST_GROUP_ID` cannot change that. Keep the port inside your network.

:::
