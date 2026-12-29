---
sidebar_position: 3
slug: /api
title: API of the service
---

# API of the service

The provider for the speakers of the server talks to this API. An app never does:
it uses the [button](button.md).

Everything is under `/api/cast` and answers with JSON.

:::warning[Experimental]

This API is not stable yet. Before 1.0 a release may change it without keeping the old way
working. Name the version you build against, and read the notes of a release
before you update.

:::

## Sign in

Every request carries the credentials of an OpenCloud user:

| Header | Value |
|---|---|
| `Authorization: Bearer …` | an access token of OpenCloud |
| `Authorization: Basic …` | a username with an app token |

The user has to be a member of the group that may use the devices, see
[Install](../configuration/install.md).

## Devices and rooms

| Request | Body | What it does |
|---|---|---|
| `GET /targets` | | Lists the devices with their rooms. |
| `PATCH /targets/{target}/rooms/{room}` | `selected`, `volume`, `offsetMs` | Changes a room. Every field is optional, unknown fields are refused. |

A target is one device from the configuration, like an OwnTone server. Its rooms
are the speakers it plays on together.

```json
{
  "targets": [
    {
      "id": "owntone",
      "name": "Home",
      "type": "owntone",
      "kinds": ["audio"],
      "available": true,
      "rooms": [
        { "id": "12", "name": "Kitchen", "type": "airplay", "selected": true, "volume": 0.4, "offsetMs": 0, "inSync": true }
      ]
    }
  ]
}
```

| Field | Meaning |
|---|---|
| `available` | `false` while the device does not answer. It stays in the list, so that the others stay usable. |
| `selected` | Whether the room plays. |
| `volume` | From 0 to 1. |
| `offsetMs` | From -2000 to 2000, moves the room against the others. |
| `inSync` | Whether the device keeps the room in time with the others. OwnTone does that for AirPlay speakers and its own sound card, not for Chromecasts. For those the offset is the only help, and OwnTone only applies a new offset when the room starts to play again. |

## Playback

All of these start with `/targets/{target}/playback`.

| Request | Body | What it does |
|---|---|---|
| `GET` | | Answers with the state of the device. |
| `PUT` | `entries`, `positionMs`, `autoplay` | Plays the first entry, the second one follows by itself. One or two entries. |
| `PUT /upcoming` | `entries` | Sets the entry that follows the current one, or none. |
| `POST /play` | | |
| `POST /pause` | | |
| `POST /stop` | | Lets go of the entries. |
| `PUT /position` | `positionMs` | Seeks. |
| `PUT /volume` | `volume` | Sets the volume of the device, from 0 to 1. |
| `GET /events` | | The state as server-sent events, whenever something changes. |

An entry is `{ "id": "…", "url": "…" }`. The `id` is yours and comes back in the
state. The `url` is a signed address of a file in this OpenCloud, or the address
of a stream in the internet, see
[Addresses from clients](architecture.md#addresses-from-clients).

The service holds the current entry and the next one. An app hands over the next
one when the device moved on, so the playlist stays in the app.

### The state

```json
{
  "entryId": "track-7",
  "status": "playing",
  "positionMs": 41250,
  "durationMs": 215000,
  "volume": 0.4,
  "upcoming": ["track-8"],
  "seq": 118,
  "run": "f3a9"
}
```

| Field | Meaning |
|---|---|
| `entryId` | The entry the device is on, or the one it ended with. |
| `status` | `idle`, `loading`, `playing`, `paused`, `ended` or `failed`. `ended` comes once, after the last entry, then `idle`. |
| `upcoming` | The entries that follow by themselves. |
| `seq`, `run` | `seq` counts the states of one run of the service, which `run` names. A client that gets states on two ways keeps the one with the higher number. |

### Events

| Event | Data |
|---|---|
| `playback` | The state. |
| `rooms` | The rooms of the device. |
| `available` | `false` when the device stopped answering, `true` when it is back. |

The service ends a stream of events after ten minutes. The client opens it again,
with credentials that are still valid.

## Tickets

| Request | What it does |
|---|---|
| `GET /tickets/{ticket}` | What a device fetches. Needs no credentials: the ticket is the secret. |

## Errors

An error is `{"error": "…"}` with one of these codes:

| Code | When |
|---|---|
| 400 | The body is not what the endpoint takes, or an address is not allowed. |
| 401 | No valid credentials. |
| 403 | The user may not use the devices. |
| 404 | No such device, room, ticket or endpoint. |
| 502 | The device or OpenCloud did not answer as expected. |
