<p align="center">
  <img src="docs/site/banner.svg" alt="OpenCloud Cast" width="100%">
</p>

<p align="center">
  <a href="https://github.com/dschmidt/opencloud-cast/actions/workflows/ci.yml"><img src="https://github.com/dschmidt/opencloud-cast/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://dominik-schmidt.de/opencloud-cast/install"><img src="https://img.shields.io/badge/plays%20on-OwnTone%20%C2%B7%20MPD%20%C2%B7%20Chromecast-20434f" alt="Plays on OwnTone, MPD and Chromecasts"></a>
  <a href="https://opencloud.eu"><img src="https://img.shields.io/badge/OpenCloud-9.3%2B-20434f" alt="OpenCloud 9.3 or newer"></a>
  <a href="#license"><img src="https://img.shields.io/badge/license-AGPL--3.0%20%26%20Apache--2.0-20434f" alt="AGPL 3.0 and Apache 2.0"></a>
</p>

<p align="center">
  <b>A sidecar for the apps of <a href="https://opencloud.eu">OpenCloud</a>: it brings them the devices around you.</b><br>
  Used by <a href="https://github.com/dschmidt/opencloud-music">OpenCloud Music</a> and <a href="https://github.com/opencloud-eu/web-extensions/pull/529">OpenCloud Photos</a>, open to every other app.
</p>

<p align="center">
  <a href="https://github.com/dschmidt/opencloud-music">OpenCloud Music</a> ·
  <a href="https://dschmidt.github.io/opencloud-cast/install">Install</a> ·
  <a href="https://dschmidt.github.io/opencloud-cast/play">Play on a device</a> ·
  <a href="https://dschmidt.github.io/opencloud-cast/button">Add the button to your app</a> ·
  <a href="https://dschmidt.github.io/opencloud-cast/">Documentation</a> ·
  <a href="https://github.com/dschmidt/opencloud-cast/issues">Issues</a>
</p>

> [!IMPORTANT]
> OpenCloud Cast is no app of its own. It adds a cast button to the apps that use it, so install one of them first:
>
> - **[OpenCloud Music](https://github.com/dschmidt/opencloud-music)** plays your music on your speakers.
> - **[OpenCloud Photos](https://github.com/opencloud-eu/web-extensions/pull/529)** shows your pictures on the television.
>
> [Your app](docs/site/developers/button.md) can use it too: it renders one button.

## Why you'll like it

- 🔊 **Your speakers, as they are.** AirPlay speakers, Chromecasts and sound cards behind an [OwnTone](https://owntone.github.io/owntone-server/) or an [MPD](https://www.musicpd.org/), and the Chromecasts your browser finds. Nothing to install on a speaker.
- 🏠 **Several rooms at once.** Switch rooms on and off while the music plays, each with its own volume.
- 🧩 **One button, any device.** The player renders one button and gets a remote control back. It never learns which kind of device plays, and another app can render the same button.
- 🔑 **You say who may play.** Only the members of one group reach the speakers of your server.

## Quick start

You have an app that uses it, [OpenCloud Music](https://github.com/dschmidt/opencloud-music#quick-start) for example. With [opencloud-compose](https://github.com/opencloud-eu/opencloud-compose) and OpenCloud 9.3.0 or newer, Cast is two more files and three lines.

**1. Add the module** to your opencloud-compose folder:

```bash
curl -fsSL --create-dirs -o "custom/#1.yml" \
  "https://raw.githubusercontent.com/dschmidt/opencloud-cast/main/deployments/opencloud-compose/{cast,traefik/cast}.yml"
```

**2. Append both files to `COMPOSE_FILE`** in your `.env`:

```bash
COMPOSE_FILE=docker-compose.yml:traefik/opencloud.yml:custom/cast.yml:custom/traefik/cast.yml
```

**3. Say who may play and where**, in the same file:

```bash
CAST_GROUP_ID=<the ID of the group whose members may use the devices>
CAST_OWNTONE_URLS=http://192.168.0.10:3689
```

**4. Run `docker compose up -d`.** The cast button of your apps now offers your speakers:

<p align="center">
  <br>
  <img src="docs/site/screenshot.png" alt="The menu of the cast button: a device of the server with its rooms" width="720">
  <br><br>
</p>

Pick a room. 🔊

**No OwnTone?** [An MPD](docs/site/configuration/mpd.md) is enough for one speaker. [Speakers with OwnTone](docs/site/configuration/owntone.md) says how to set one up.

**No server for speakers at all?** The Chromecasts in the network of your browser show up without one, in a browser that can cast.

> [!WARNING]
> **Experimental.** Before 1.0 anything may change from one release to the next: the contract for apps, the API of the service, the settings. Name the version you build against.

> [!NOTE]
> This is an early version, and it plays music. Pictures and videos, a queue that plays on while no app is open and rights per device are not there yet. [Devices](docs/site/user/devices.md) has the details.

## How it works

```mermaid
flowchart TD
  subgraph web["OpenCloud Web, in your browser"]
    M["🎵 OpenCloud Music"]
    P["🖼️ OpenCloud Photos"]
    subgraph cast["Web app cast"]
      B["Cast button"]
      GC["Provider: Google Cast"]
    end
    subgraph castserver["Web app cast-server"]
      S["Provider: devices of the server"]
    end
  end
  subgraph server["Your server"]
    D["Cast service"]
    G["☁️ OpenCloud"]
  end
  subgraph devices["Your devices"]
    C["📺 Chromecast"]
    E["🔊 OwnTone"]
    F["🔊 MPD"]
  end
  M -- "shows" --> B
  P -- "shows" --> B
  B --> GC
  B --> S
  GC -- "plays on" --> C
  S -- "/api/cast" --> D
  D -- "plays on" --> E
  D -- "plays on" --> F
  C -. "fetches the media" .-> G
  E -. "fetches the media" .-> G
  F -. "fetches the media" .-> G
```

The service never reads your files. A device fetches what it plays from OpenCloud by itself, with an address that the app signed for it.

## For developers

Your app plays or shows something? [Add the button to your app](docs/site/developers/button.md): it builds against the contract, `@opencloud-eu/cast-pkg` in [`frontend/packages/cast-pkg`](frontend/packages/cast-pkg), as OpenCloud Music and OpenCloud Photos do. Another kind of device? [Write a provider](docs/site/developers/provider.md).

## Contributing

`make docker-up` builds and starts a complete local stack: OpenCloud, the service, the web apps and an MPD whose rooms play into nothing. Architecture and dev workflow are in [AGENTS.md](AGENTS.md), written for coding agents and just as useful for humans.

## License

- [AGPL-3.0](LICENSE), like OpenCloud Web, which the web apps build on.
- The service in [`backend/`](backend) is [Apache-2.0](backend/LICENSE).
