---
sidebar_position: 4
slug: /architecture
title: Architecture
---

# Architecture

:::warning[Experimental]

How the parts talk to each other is not settled yet. Before 1.0 a release may change it without keeping the old way
working. Name the version you build against, and read the notes of a release
before you update.

:::

## The parts

```
 OpenCloud Music    OpenCloud Photos    your app
           \               |               /
+------------- web app "cast" -------------+
|               cast button                |
|              /            \              |   +-- web app "cast-server" --+
|  provider: Google Cast     +-----------------|  provider: server devices |
+--------|---------------------------------+   +-------------|-------------+
         |                                             Cast service (/api/cast)
         |                                               /        \
     Chromecast                                      OwnTone      MPD
```

- **The contract** (`frontend/packages/cast-pkg`) is the only thing an app and a
  provider share: types and two extension points.
- **The web app `cast`** brings the button and the provider for Google Cast. It
  has no page of its own and needs no service.
- **The web app `cast-server`** brings the provider for the speakers of the
  service, and nothing else. Only an OpenCloud with the service installs it.
- **The service** is for devices that a browser cannot reach. It is stateless
  towards OpenCloud: it holds no credentials of its own, and asks OpenCloud with
  the access token of each request who the user is.
- **A device fetches its media itself.** Files of OpenCloud do not pass through
  the service. Streams of other hosts do, see [Streams](#streams).

No app knows the words OwnTone, MPD or room. Even the label of the button comes
from the session.

[Devices](../user/devices.md) lists what each kind of device does today, and what is
not there yet.

## The API

The provider for the speakers talks to the service under `/api/cast`.
[API of the service](api.md) lists the requests.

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
- Where the button and the contract live. Every app that plays or shows something
  uses them, with or without this service, so they belong next to the other apps
  of OpenCloud Web, in [web-extensions](https://github.com/opencloud-eu/web-extensions).
  That is not done yet ([#16](https://github.com/dschmidt/opencloud-cast/issues/16)):
  until then a release of this repository has the web app `cast` and the contract
  as files. `cast-server` stays here with the service.
- Two OwnTone instances in one network see the same speakers. They should show up
  as one set of rooms, with the instances as interchangeable players.
