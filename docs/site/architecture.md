---
sidebar_position: 2
slug: /architecture
title: Architecture
---

# Architecture

## The parts

```
 Music app   Photos app   another app          they only know the contract
     \           |           /
      castButtonExtensionPoint                 the button with the menu of devices
                 |
           web app "cast"
                 |
      castProviderExtensionPoint
        /                  \
 Google Cast            speakers               providers
 (in the browser)           |
                     /api/cast  (service)      checks who may use the devices
                        /        \
                    OwnTone      MPD           drivers
```

- **The contract** (`frontend/packages/cast-pkg`) is the only thing an app and a
  provider share: types and two extension points.
- **The web app** brings the button and the providers. It has no page of its own.
- **The service** is for devices that a browser cannot reach. It is stateless
  towards OpenCloud: it holds no credentials of its own, and asks OpenCloud with
  the access token of each request who the user is.
- **A device fetches its media itself.** Files of OpenCloud do not pass through
  the service. Streams of other hosts do, see [Streams](#streams).

No app knows the words OwnTone, MPD or room. Even the label of the button comes
from the session.

## What is there, and what comes

| | |
|---|---|
| Service with the access check | there |
| Web app with the button, the contract | there |
| Driver for [OwnTone](https://owntone.github.io/owntone-server/): its rooms, which of them play, their volume and offset | there |
| Driver for [MPD](https://www.musicpd.org/): its outputs as rooms, with one volume for all of them | there |
| Playing on the devices of the service, with the provider in the web app | there |
| Google Cast in the browser, without the Cast SDK | there |
| A queue on the device that plays on while no app is open | later |
| Pictures and videos on devices of the service | later |
| Rights per device | later |

## The API

Everything is under `/api/cast`, takes the access token of OpenCloud as
`Authorization: Bearer` or a name with an app token as `Authorization: Basic`,
and answers with JSON. An error is `{"error": "…"}`.

| | |
|---|---|
| `GET /targets` | The devices with their rooms. A device that does not answer is listed with `available: false`, so that the others stay usable. |
| `PATCH /targets/{target}/rooms/{room}` | Changes a room: `selected` switches it on or off, `volume` goes from 0 to 1, `offsetMs` from -2000 to 2000 moves it against the other rooms. Unknown fields are refused. |

| `PUT /targets/{target}/playback` | Plays entries: `entries` with an `id` and a `url` each, at most two, `positionMs`, `autoplay`. |
| `PUT /targets/{target}/playback/upcoming` | Sets the entry that follows the current one, or none. |
| `POST /targets/{target}/playback/play`, `/pause`, `/stop` | |
| `PUT /targets/{target}/playback/position`, `/volume` | `positionMs`, and `volume` from 0 to 1. |
| `GET /targets/{target}/playback` | What the device does: the entry it is on, `status`, `positionMs` with the time it was taken, the volume. |
| `GET /targets/{target}/playback/events` | The same as server-sent events, `playback` and `rooms`, whenever something changes. `available` tells with `false` that the device stopped answering, and with `true` that it is back. |
| `GET /tickets/{ticket}` | What a device fetches. Needs no token: the ticket is the secret. |

The service holds the current entry and the next one. An app hands over the next
one when the device moved on, so the playlist stays in the app.

A target is one device from the configuration, like an OwnTone server. Its rooms
are the speakers it plays on together. A room says with `inSync` whether the
device keeps it in time with the others: OwnTone does that for AirPlay speakers
and its own sound card, not for Chromecasts. For those the offset is the only
help, and OwnTone only applies a new offset when the room starts to play again.

## Who may use the devices

Whoever plays on a device decides what everybody in the room hears, so the devices
are not for every user. `CAST_GROUP_ID` names a group of OpenCloud, and its members
may use all devices.

- The check fails closed. Without a configured group nobody gets through, and
  nobody does while OpenCloud does not answer.
- Admins are not allowed on their own.
- The service asks OpenCloud on every request (`/graph/v1.0/me?$expand=memberOf`),
  which also checks the access token. Nothing is cached yet, so leaving the group
  takes effect at once.
- The group only protects the way through OpenCloud. OwnTone and MPD know no
  users: everybody in the network of a device can control it directly.

## Request forgery

A device fetches what it is told to. A service that tells devices what to fetch can
be turned into a tool to send requests into the network of the devices, or to
whatever the server reaches. These rules keep that from happening:

### Addresses from clients

The service cannot sign an address of OpenCloud, it has no secret. So the client
signs the address of a file and hands it over with an ID. The service accepts two
kinds of addresses and nothing else:

- a signed address of a file of the configured OpenCloud (`/dav/spaces/…` with
  `OC-Signature`),
- a stream over `http` or `https`, without a password in it.

A device never gets such an address. It gets a ticket: an address of the service
with a random name, which lives as long as the service holds the entry. Whoever
reads a ticket in the network of the devices can fetch what it leads to, for a
file until its signature expires.

### Redirects

A ticket of a file redirects to its signed address. That redirect only ever goes to
the configured OpenCloud.

### Streams

A radio station is a foreign address by nature, and a user picks it. The service
fetches a stream itself and passes it on to the device. It only connects to
addresses in the internet: it checks the address after the name was resolved and
on every redirect, because the answer of a name server can change. Addresses
that only look like the internet are refused too, like an IPv4 address inside an
IPv6 one.

What remains: a member of the group can make the service send a `GET` to any
address in the internet, from the address of the server. Something that trusts
that address, or a port that the own router forwards, gets such a request.

Whatever names the host of OpenCloud is no stream, with any port or scheme: for
that host the service takes a signed address of a file and nothing else.

### Devices

The addresses of OwnTone and MPD are settings of the admin. No request names a
device by address, only by the ID from the list.

### Forged requests from other sites

The service only accepts credentials in the `Authorization` header and never asks a
browser for them. It reads no
cookies and allows no credentials across origins, so another site cannot make the
browser of a user act for them. Every answer forbids being rendered as a page.

## Open questions

- How a queue on the device gets fresh signed addresses while its user is away.
- Whether a user sees what another user plays on a shared device. The device knows
  it, so it will be a setting of the admin.
- Two OwnTone instances in one network see the same speakers. They should show up
  as one set of rooms, with the instances as interchangeable players.
