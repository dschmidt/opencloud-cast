# OpenCloud Cast

Play the media of your [OpenCloud](https://opencloud.eu) on the devices around you: the speakers in the kitchen, the television, several rooms at once.

OpenCloud Cast is one service and one web app for all apps of OpenCloud Web. An app that plays music, shows photos or plays videos renders one button and gets a remote control back. It never learns whether a Chromecast, an [OwnTone](https://owntone.github.io/owntone-server/) with its AirPlay speakers or an [MPD](https://www.musicpd.org/) plays.

![The menu of the cast button: a device of the server with its rooms](docs/site/screenshot.png)

> [!NOTE]
> This is the start of the project. What is there: the service with its access check, a driver for the rooms of an OwnTone (which of them play, their volume and offset), the web app with the button, the contract for apps and providers, and the build around them. Nothing plays yet. [Architecture](docs/site/architecture.md) says what comes and why.

## What is in here

| | |
|---|---|
| `backend/` | The Go service `opencloud-cast`. It will talk to the devices that a browser cannot reach, and it checks who may use them. |
| `frontend/` | The web app `cast` for OpenCloud Web. It brings the button with the menu of devices, and will bring the providers. |
| `frontend/packages/cast-pkg/` | The contract: the types and the two extension points that apps and providers share. |
| `deployments/opencloud-compose/` | The module for [opencloud-compose](https://github.com/opencloud-eu/opencloud-compose). |
| `docs/site/` | The documentation. |

## Quick start

With [opencloud-compose](https://github.com/opencloud-eu/opencloud-compose): copy `deployments/opencloud-compose/cast.yml` and `traefik/cast.yml` into its `custom/` folder, append both to `COMPOSE_FILE`, and set `CAST_GROUP_ID` to the ID of the group whose members may use the devices. [Install](docs/site/configuration/install.md) has the details.

## Development

```bash
make docker-up      # OpenCloud with the service and the web app on https://cloud.localhost:9500
make e2e-install    # once
make e2e
```

`make backend-test`, `make backend-lint`, `make frontend-test-unit`, `make frontend-lint` and `make frontend-typecheck` check the parts on their own. [AGENTS.md](AGENTS.md) describes the internals and the workflow.

## License

[AGPL-3.0](LICENSE). The backend builds on OpenCloud, which is under Apache-2.0.
