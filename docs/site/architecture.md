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
- **A device fetches its media itself.** Nothing streams through the service.

No app knows the words OwnTone, MPD or room. Even the label of the button comes
from the session.

## What is there, and what comes

| | |
|---|---|
| Service with the access check, `GET /api/cast/targets` (always empty) | there |
| Web app with the button, the contract | there |
| Driver for [OwnTone](https://owntone.github.io/owntone-server/): AirPlay, Chromecast and local speakers, several rooms in sync | next |
| Queue in the service, remote control for apps | next |
| Driver for [MPD](https://www.musicpd.org/) | later |
| Google Cast in the browser, moved here from web-extensions | later |
| Rights per device | later |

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

### No URLs from clients

The API takes **references**: the ID of a file in OpenCloud, the ID of a radio
station. It never takes a URL, not for the media, and not for the cover. The
service builds every URL itself, and each one points to the configured OpenCloud.

The same holds for what the service fetches itself: nothing whose address a
request names.

### Radio stations

A station is a foreign address by nature. The service only plays stations from a
list that it reads itself on the server, only over `https`, and only when the name
resolves to a public address. It checks that again whenever it hands the address to
a device, because the answer of a name server can change.

### Redirects

A queue lives longer than a signed URL of OpenCloud. So a device gets an address of
the service that redirects to a fresh one. That redirect only ever goes to the
configured OpenCloud.

### Devices

The addresses of OwnTone and MPD are settings of the admin. No request names a
device by address, only by the ID from the list.

### Forged requests from other sites

The service only accepts an access token in the `Authorization` header. It reads no
cookies and allows no credentials across origins, so another site cannot make the
browser of a user act for them. Every answer forbids being rendered as a page.

## Open questions

- How an app gets the session that the button opened: as an event of the button, or
  from a composable of the contract.
- How the service gets a fresh signed URL for a queue while its user is away.
- Whether a user sees what another user plays on a shared device. The device knows
  it, so it will be a setting of the admin.
- Two OwnTone instances in one network see the same speakers. They should show up
  as one set of rooms, with the instances as interchangeable players.
