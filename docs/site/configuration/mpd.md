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
CAST_MPD_ADDRS=192.168.0.10:6600
```

`CAST_MPD_ADDRS` is a list of entries, separated by commas. An entry is:

```text
[<name>=][<password>@]<host>:<port>
```

| Entry                          | What it means                                    |
| ------------------------------ | ------------------------------------------------ |
| `192.168.0.10:6600`            | an MPD, which users see as "MPD"                 |
| `Home=192.168.0.10:6600`       | the same one, which users see as "Home"          |
| `Home=secret@192.168.0.10:6600` | an MPD that asks for the password `secret`       |

Several MPDs need a name each, and every one is a device of its own in the menu:

```bash
CAST_MPD_ADDRS=Home=192.168.0.10:6600,Garage=secret@192.168.0.11:6600
```

- The name ends at the first `=` and the password at the last `@`, so a name
  holds no `=`. A password that holds a `=` needs a name in front of it.
- Neither holds a comma.
- The name also makes the ID of the device in the API: `Home` is `mpd-home`.
  Two names that only differ in case or punctuation are one name.

In a YAML configuration the same entries are the list `mpd.addrs`.

When MPD does not reach the address of OpenCloud, name one that it does:

```bash
CAST_DEVICE_URL=http://192.168.0.5:9112
```

:::warning[Whoever reaches MPD controls it]

An MPD without a password takes commands from everyone who reaches its port, and
the group of `CAST_GROUP_ID` cannot change that. Keep the port inside your network.

:::
