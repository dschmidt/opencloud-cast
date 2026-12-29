# OpenCloud Cast

Play the media of your [OpenCloud](https://opencloud.eu) on the devices around you: the speakers in the kitchen, the television, several rooms at once.

OpenCloud Cast is one service and one web app for all apps of OpenCloud Web. An app that plays music, shows photos or plays videos renders one button and gets a remote control back. It never learns whether a Chromecast, an [OwnTone](https://owntone.github.io/owntone-server/) with its AirPlay speakers or an [MPD](https://www.musicpd.org/) plays.

![The menu of the cast button: a device of the server with its rooms](docs/site/screenshot.png)

> [!NOTE]
> This is an early version. Music plays on the speakers of an OwnTone or an MPD, and on the Chromecasts that the browser finds. Pictures and videos, a queue that plays on while no app is open and rights per device are not there yet. [Architecture](docs/site/architecture.md) says what comes and why.

## What is in here

| | |
|---|---|
| `backend/` | The Go service `opencloud-cast`. It talks to the devices that a browser cannot reach, and it checks who may use them. |
| `frontend/` | The web app `cast` for OpenCloud Web. It brings the button with the menu of devices, and the providers: the speakers of the service and Google Cast in the browser. |
| `frontend/packages/cast-pkg/` | The contract: the types and the two extension points that apps and providers share. |
| `deployments/opencloud-compose/` | The module for [opencloud-compose](https://github.com/opencloud-eu/opencloud-compose). |
| `docs/site/` | The documentation. |

## Quick start

With [opencloud-compose](https://github.com/opencloud-eu/opencloud-compose): copy `deployments/opencloud-compose/cast.yml` and `traefik/cast.yml` into its `custom/` folder, append both to `COMPOSE_FILE`, set `CAST_GROUP_ID` to the ID of the group whose members may use the devices, and name your speakers with `CAST_OWNTONE_URL` or `CAST_MPD_ADDR`. [Install](docs/site/configuration/install.md) has the details.

## Development

```bash
make docker-up      # OpenCloud with the service, the web app and a silent MPD on https://cloud.localhost:9500
make e2e-install    # once
make e2e
```

`make backend-test`, `make backend-lint`, `make frontend-test-unit`, `make frontend-lint` and `make frontend-typecheck` check the parts on their own. [AGENTS.md](AGENTS.md) describes the internals and the workflow.

## License

[AGPL-3.0](LICENSE). The backend builds on OpenCloud, which is under Apache-2.0.
