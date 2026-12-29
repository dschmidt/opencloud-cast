---
sidebar_position: 0.1
slug: /install
title: Install
---

# Install

With [opencloud-compose](https://github.com/opencloud-eu/opencloud-compose) you add
two files to your setup.

:::info[Tested with OpenCloud 9.3.0 and its daily build]

Older versions may work, but nobody checks them.

:::

## 1. Add the module

Copy `deployments/opencloud-compose/cast.yml` and
`deployments/opencloud-compose/traefik/cast.yml` of this repository into the
`custom/` folder of your opencloud-compose, as `custom/cast.yml` and
`custom/traefik/cast.yml`. Behind your own reverse proxy, another Traefik
included, you only need `cast.yml`.

Git ignores the `custom` folder, so updates of opencloud-compose leave it alone.

## 2. Enable it

Append both files to `COMPOSE_FILE` in your `.env`, and keep everything that is
already there:

```bash
COMPOSE_FILE=docker-compose.yml:traefik/opencloud.yml:custom/cast.yml:custom/traefik/cast.yml
```

## 3. Say who may use the devices

Whoever plays on a device decides what everybody in the room hears. So nobody may
use the devices until you name a group:

```bash
CAST_GROUP_ID=<the ID of the group>
```

You find the ID of a group in the address of its page in the admin settings of
OpenCloud, or with the Graph API (`/graph/v1.0/groups`). Members of the group may
use all devices. Admins are not allowed on their own: add them to the group.

A user who leaves the group loses access with the next request.

:::warning[The group only protects the way through OpenCloud]

OwnTone and MPD know no users. Everybody in the network of a device can still
control it directly.

:::

## 4. Add your speakers

The service plays on the speakers of an
[OwnTone](https://owntone.github.io/owntone-server/) server: AirPlay speakers,
Chromecasts and the sound card of its host, several at once. See
[Speakers with OwnTone](owntone.md) for how to set one up. Then name its address:

```bash
CAST_OWNTONE_URL=http://192.168.0.10:3689
```

For one speaker an [MPD](https://www.musicpd.org/) is enough, see
[Speakers with MPD](mpd.md):

```bash
CAST_MPD_ADDR=192.168.0.10:6600
```

## 5. Start

```bash
docker compose up -d
```

`cast-web-install` copies the web apps into the apps folder of OpenCloud, and
OpenCloud restarts once to find them.

## Only Chromecasts, without the service

The module installs two web apps: `cast`, the button with the Chromecasts in the
network of a browser, and `cast-server`, the speakers of the service. If the
Chromecasts are all you want, you need neither the module nor a group. Every
[release](https://github.com/dschmidt/opencloud-cast/releases) has `cast` as a
file. Unpack it in the apps folder of OpenCloud and restart OpenCloud:

```bash
VERSION=1.0.0  # the release you want
curl -fsSLO https://github.com/dschmidt/opencloud-cast/releases/download/v$VERSION/cast-$VERSION.zip
unzip cast-$VERSION.zip -d config/opencloud/apps
```

## Behind your own reverse proxy

Send `/api/cast/` on the domain of OpenCloud to port `9112` of the service `cast`.
It has to be the same domain: the web app sends the access token of the user, and
browsers treat another domain as another site.

## Check it

Without an access token the service turns you away, which shows that the route
works:

```bash
curl -i https://<your OpenCloud>/api/cast/targets
```

answers with `401` and a JSON error. `docker compose exec cast opencloud-cast health`
asks the service itself.
