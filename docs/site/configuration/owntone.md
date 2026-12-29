---
sidebar_position: 0.2
slug: /owntone
title: Speakers with OwnTone
---

# Speakers with OwnTone

[OwnTone](https://owntone.github.io/owntone-server/) is a media server that plays
on AirPlay speakers, Chromecasts and the sound card of its host, on several of
them at once. OpenCloud Cast uses it as its way to those speakers: it tells
OwnTone what to play and where.

## Run OwnTone

OwnTone finds speakers by listening in the local network, so it has to run in the
network of the speakers, with the network of its host:

```yaml
services:
  owntone:
    image: docker.io/owntone/owntone:latest
    network_mode: host
    volumes:
      - ./owntone/etc:/etc/owntone
      - ./owntone/cache:/var/cache/owntone
    restart: always
```

It needs no library of its own. Speakers show up by themselves after a moment,
check with:

```bash
curl http://localhost:3689/api/outputs
```

A Raspberry Pi with [moOde](https://moodeaudio.org/) becomes a speaker by turning
on its AirPlay renderer.

## Point the service to it

```bash
CAST_OWNTONE_URLS=http://192.168.0.10:3689
```

`CAST_OWNTONE_URLS` is a list of entries, separated by commas. An entry is:

```text
[<name>=]<address>
```

| Entry                            | What it means                                           |
| -------------------------------- | ------------------------------------------------------- |
| `http://192.168.0.10:3689`       | an OwnTone, which users see by the name of its library  |
| `Home=http://192.168.0.10:3689`  | the same one, which users see as "Home"                 |

Several servers need a name each, and every one is a device of its own in the menu:

```bash
CAST_OWNTONE_URLS=Home=http://192.168.0.10:3689,Office=http://192.168.0.20:3689
```

- The address is a `http` or `https` URL without credentials, query or fragment.
- A name holds no `=` and no comma.
- The name also makes the ID of the device in the API: `Home` is `owntone-home`.
  Two names that only differ in case or punctuation are one name.

In a YAML configuration the same entries are the list `owntone.urls`.

OwnTone fetches what it plays from the service. When it does not reach the address
of OpenCloud, name one that it does:

```bash
CAST_DEVICE_URL=http://192.168.0.5:9112
```

Use an address that the container of the service reaches: the address of the host
in your network, not `localhost`.

:::warning[OwnTone has no passwords]

Whoever reaches port 3689 controls the speakers, and the group of
`CAST_GROUP_ID` cannot change that. Keep the port inside your network.

:::

## What to know

- **AirPlay speakers play in sync**, and so does the sound card of the host.
  Chromecasts get the same sound, but OwnTone does not keep them in time: they
  can be a moment off, and drift.
- **The offset of a room** moves it against the others, up to two seconds each
  way. OwnTone keeps it, and applies a new one when the room starts to play again.
- **A speaker that asks for a PIN** has to be paired in the web interface of
  OwnTone once. Until then it is not offered.
- **One OwnTone plays one thing.** All its rooms hear the same queue.
