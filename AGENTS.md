# AGENTS.md

Instructions for agents working on this repo.

## Architecture

opencloud-cast plays the media of an OpenCloud on other devices. It is one Go service, two web apps for OpenCloud Web, and a contract that apps and providers share. `docs/site/developers/architecture.md` is the full picture, read it before changing how the parts talk to each other.

- **Apps only know the contract.** An app that plays media renders the button of `castButtonExtensionPoint` and talks to a session. The words OwnTone, MPD and room never appear in an app.
- **A device fetches its media itself.** Nothing streams through the service or the browser.
- **The service holds no credentials.** It asks OpenCloud with the access token of each request who the user is, and OpenCloud checks the token.

## Rules that keep the service safe

These are not style. A change that breaks one of them needs a very good reason in its pull request.

- **A device never gets an address that a client sent.** An entry of the API carries an ID and an address. The device gets a ticket address of the service instead (`/api/cast/tickets/<random>`), which only lives as long as the entry is held.
- **An address of a client is one of two things.** A signed address of a file of the configured OpenCloud (`/dav/spaces/…` with `OC-Signature`): the client signs it, because the service has no secret to sign with. Or a stream over `http` or `https`, like a radio station.
- **A ticket of a file redirects, and only to the configured OpenCloud.**
- **A stream is fetched by the service itself, and only from addresses in the internet.** `streamClient` checks every address it connects to after the name was resolved, and every redirect, so nothing gets into the network of the service.
- **Devices are named by the ID from the list**, their addresses are settings of the admin.
- **Access fails closed.** No configured group, or no answer from OpenCloud, means nobody gets through. Every endpoint under `/api/cast` sits behind `requireMember`.
- **Only the `Authorization` header counts.** No cookies, no credentials across origins.

## Branches and pull requests

- Branches, commits and pull request titles are semantic and name the component, if the change is about one: branch `feat/backend-owntone-driver`, title `feat(backend): play on the speakers of an OwnTone`.
- Components are `backend` (the Go service), `web` (the web apps) and `pkg` (the contract).
- Every pull request gets a `Type:` label, CI requires it, and the `Component:` label of its component.

## Backend dev workflow

- The Go service lives under `backend/` with its own `go.mod`, the module is `github.com/dschmidt/opencloud-cast/backend`. The root `Makefile` delegates to `backend/Makefile` via `backend-*` targets, `make -C backend …` works as well.
- `cmd/cast` is the binary `opencloud-cast` with the commands `server`, `health` and `version`, built like every OpenCloud service (`pkg/command`, `pkg/config`).
- `internal/server/router.go` wires the routes. Every answer is JSON, errors included (`{"error": "…"}`).
- `internal/target/` describes a device as the API sees it: rooms, and the `Driver` interface that every kind of device implements. `internal/server/` only knows this package, never a driver.
- `internal/server/playback.go` holds what a device plays: at most two entries per device, the current one and the next, the tickets for them, and the state that the event stream sends. It follows the device and tells an entry that ended from one that failed and from someone else who took the device over. `internal/server/stream.go` fetches streams for tickets.
- A device fetches its tickets from `CAST_DEVICE_URL`, or from the address of OpenCloud when that is empty.
- `internal/owntone/` is the driver for OwnTone, over its [JSON API](https://owntone.github.io/owntone-server/json-api/). A driver turns every failure of its device into `target.ErrUnavailable`, never follows a redirect of the device, and only puts an ID into an address after it found that ID in a list from the device.
- `internal/mpd/` is the driver for [MPD](https://mpd.readthedocs.io/en/stable/protocol.html), over its text protocol on one connection per call. Its outputs are the rooms, they share the one volume of MPD and play at the same time, so a room takes no offset. MPD keeps `consume` on, like OwnTone: its queue only holds what is still to come.
- A device gets its ID in `pkg/command/server.go`, from the configuration. `CAST_OWNTONE_URLS` and `CAST_MPD_ADDRS` are lists of entries, `[name=]address`, which `pkg/config/devices.go` reads. The ID is the kind and the name, `mpd-home`, or the kind alone for the one entry without a name. An entry can hold a password, so no error quotes one.
- `internal/opencloud/` is the only code that talks to OpenCloud. It reads `/graph/v1.0/me` into its own struct, because `libregraph.User` fails for properties that a newer OpenCloud adds.
- `internal/auth/` only reads the credentials of a request: the access token of OpenCloud Web (`Bearer`), or the name and app token of a player without a browser (`Basic`). Nothing is checked there, the header goes to OpenCloud as it came.
- `internal/debug/` starts the debug server of every OpenCloud service (`/healthz`, `/readyz`, `/metrics`, pprof) on `CAST_DEBUG_ADDR`. The `health` command asks it.
- `backend/go.mod` pins `github.com/opencloud-eu/opencloud` to the commit of a release. Go cannot use the release tags, because the module path lacks the major version, and Renovate leaves the module alone. Raise it by hand: `go get github.com/opencloud-eu/opencloud@<commit of the release>`, then `go mod tidy`.
- Ports: `9112` for HTTP, `9269` for the debug server.

## Frontend dev workflow

- `frontend/` is a pnpm workspace, and its root only holds what the packages share: the tools (lint, format, types, unit tests), the translations and the test fixtures. A package names what its own code imports (`web-pkg`, `vue`, the contract), as the packages of web-extensions do. The packages are named as in web-extensions: `packages/web-app-cast` is the web app `cast`, `packages/web-app-cast-server` the web app `cast-server`, `packages/cast-pkg` the contract. `pnpm build` at the root builds all of them, `pnpm serve` in the package of an app starts its dev server (`make frontend-serve`, `make frontend-serve-server`). Paths below are relative to `frontend/packages`.
- `cast-pkg/src/index.ts` is the contract: types and the two extension points, small helpers at most, **no user interface**. Before 1.0 it is experimental and may change, and the docs say so. From 1.0 on it only grows: add fields, never change the meaning of one, and a change that breaks apps gets a new extension point ID (`app.cast.button.v2`). Apps copy this file until the package is published, so keep it one file without imports of our own.
- IDs follow OpenCloud Web: an extension point is `app.<app>.<place>` (`app.cast.button`, `app.cast.provider`), an extension `com.github.<owner>.<app>.<name>`. What moves to web-extensions is `com.github.opencloud-eu.cast.…`, what stays here `com.github.dschmidt.cast-server.…`.
- `web-app-cast/src/index.ts` registers the two extension points and the button. The app has no route and no entry in the app menu.
- `cast` knows nothing of the service: it brings the button and Google Cast. The speakers of the service are an app of their own, `cast-server`, which only registers a provider. Who has no service installs `cast` alone (`cast-<version>.zip` of a release), the image has both.
- `cast-pkg` builds to `dist` with its types (`pnpm build`), which is what the file of a release holds (`publishConfig`). Inside the workspace the app imports its source.
- The plan is to move the button, Google Cast and the contract to web-extensions, and to keep the service with `cast-server` here ([#16](https://github.com/dschmidt/opencloud-cast/issues/16)). Keep that cut in mind: nothing in the button or in `googleCast/` may need the service.
- `web-app-cast/src/components/CastButton.vue` is the button with the menu of devices. It renders nothing while no provider has a device for the `kind` of the app.
- A provider for devices that the browser reaches itself is an extension of type `castProvider`. Devices of the service get one provider for all drivers.
- `web-app-cast-server/src/` is the provider for the devices of the service: `index.ts` registers it, `serverTargets.ts` talks to `/api/cast`, `events.ts` reads its event stream with the access token, `TargetRooms.vue` is the panel with the rooms.
- `web-app-cast/src/googleCast/` is the provider for Cast devices in the network of the browser. It uses the Presentation API with a `cast:` address and speaks the messages that Chromium hands to the Cast SDK, so it needs no SDK and only works in Chromium. The `presentationRequest` option stands in for the browser in unit tests. Where `PresentationRequest` has `getReceivers`, as in the web views of the apps of OpenCloud Music, the provider lists the devices as targets of their own and connects with `start(id)`: there is no picker then.
- A Cast device fetches media by itself and cannot reach a dev server by its name. `web-app-cast/dev/media-proxy.mjs` serves signed files of the local OpenCloud over plain HTTP in the network, `VITE_CAST_MEDIA_ORIGIN` points the provider to it.
- The classes of Tailwind carry the prefix `ext:`, as in every extension of OpenCloud Web.
- Unit tests live in `tests/unit` of each app, what they share (`setup.ts`, `fixtures/`) in `frontend/tests/unit`. `vitest.config.ts` at the root runs both apps as projects. They test behaviour through the rendered component.

## Local stack

`make docker-up` builds the image and starts it with OpenCloud, Traefik and an MPD whose three rooms play into nothing (`docker-compose.mpd.yml`), so there is a device without a speaker. A line in `.env` adds an OwnTone (`docker-compose.owntone.yml`) that finds the speakers of your network. A file that sets the environment of `cast` comes after the module in `COMPOSE_FILE`, because the module sets every variable, empty ones too. `.env` adds the unchanged modules from `deployments/opencloud-compose` to `docker-compose.yml` through `COMPOSE_FILE`.

- OpenCloud: `https://cloud.localhost:9500`, login `admin` / `admin`, demo users like `alan` / `demo`.
- `.env` sets `CAST_GROUP_ID` to the group `programmers` of the demo users: `alan` is a member, `mary` is not.
- `docker compose down -v` removes the stack and its data.
- `https://cloud.localhost:9500/cast-demo` is an app that plays a stream (`frontend/packages/demo-app`, installed by `docker-compose.demo.yml`), so the stack shows the button and what an app does with a session without another app. `src/useCastPlayer.ts` is all it does with the contract, and the guide for apps points there: keep both in step. It renders the component of the extension itself, because `CustomComponentTarget` of OpenCloud Web 9.0.0 passes no props on.
- `STACK=next` (`make docker-up STACK=next`) runs the daily build of OpenCloud instead of the oldest release we support, with an OpenCloud Web from source: `docker-compose.next.yml` mounts it into the container, `dev/build-web.sh` builds the commit it names into `.cache/web/dist`. Only this stack has what the next release of Web brings, like a `CustomComponentTarget` that passes `componentProps` on, which the button needs.

## E2E tests

`tests/e2e/` holds Playwright tests that run against the local stack: `make e2e-install` once, then `make e2e`. `playback.spec.ts` plays files of OpenCloud on the MPD of the stack: it uploads silence and signs its address as OpenCloud Web does (`signedFile` in `opencloud.ts`). In CI they run against the freshly built image on both stacks, and the image is only pushed when they pass.

## opencloud-compose module

`deployments/opencloud-compose/cast.yml` is the recommended installation, so keep existing variables and defaults working. Traefik labels go into `traefik/`, in a file named after the service, as in opencloud-compose. The modules publish no ports.

`cast-web-install` copies both web apps into the apps folder of OpenCloud on every `up`. The entrypoint has a hashed name and OpenCloud reads the manifests only on startup, so a new image has to restart OpenCloud (`restart: true`), otherwise the app points to a deleted file.

Test changes against a fresh clone of opencloud-compose inside `docker:dind`. Every Traefik on a Docker daemon reads the labels of all its containers, so a test stack on the host daemon breaks the routing of other running stacks.

## Translations

`frontend/l10n/translations.json` holds the translations of both web apps and is the only file of them in git, as in OpenCloud Web. After adding or changing a text:

1. `make l10n-read` collects the texts from the code into `frontend/l10n/locale/<language>/app.po` and fills in the translations from `translations.json`. It needs the gettext tools (`msgmerge`).
2. Translate what is still empty in the `.po` files. German says "Sie", as OpenCloud Web does.
3. `make l10n-write` compiles the `.po` files into `translations.json`. Commit that file.

A text without a translation shows up in English. In the unit tests `frontend/tests/unit/fixtures/gettext.ts` brings the real translations: set `gettext.current` to test another language.

## Releases

On every merge to `main`, [ready-release-go](https://github.com/woodpecker-ci/plugin-ready-release-go) updates a release pull request from `next-release/main`, as in OpenCloud. Its changelog lists the titles of the merged pull requests by their `Type:*` label (`release-config.ts`). Merging it releases: the tag and the GitHub release are created, and CI publishes the image, moves `latest` to it, and attaches two files to the release: `cast-pkg-<version>.tgz`, the contract that apps build against, and `cast-<version>.zip`, the web app for an OpenCloud without the service. `md5sum.txt` and `sha256sum.txt` hold their checksums, as in web-extensions. Every merge to `main` publishes the image `main`.

## Where documentation goes

- `README.md`: the pitch and a quick start, short enough to skim.
- `docs/site/`: the published docs, split by reader. As on docs.opencloud.eu, every page sits in the guide of its reader, and each guide has its entry in the navbar (`site.sections` in `opencloud-service.yml`): `user/` ("User guide") is for who plays on a device, `configuration/` ("Admin guide") for whoever runs the service, `developers/` ("Developer guide") for authors of apps and providers, with the architecture. The pages set a `slug`, so their address does not depend on the folder. The configuration reference is generated from the Go config structs. `make docs` builds the site.
- `AGENTS.md`: internals and dev workflow.

A change to the contract updates `docs/site/developers/`. A change to an endpoint updates `docs/site/developers/api.md`. A change to who may do what, or to which addresses the service or a device fetches, updates `docs/site/developers/architecture.md`.

## Tool usage

- Use `pnpm` (not `npx`, not `npm`) to invoke frontend tools.
- Prefer the Makefile targets over raw `pnpm` / `go` commands when possible.
- Formatting: `make format` runs gofmt and prettier.

## Env var conventions

- Service-specific vars use the bare service name uppercase: `CAST_HTTP_ADDR`, `CAST_GROUP_ID`. This matches every other OpenCloud service (`STORAGE_USERS_*`, `ACTIVITYLOG_*`, …).
- Cross-service shared vars use `OC_`: `OC_URL`, `OC_INSECURE`, `OC_LOG_LEVEL`.
- Never introduce an `OC_CAST_*` prefix: no other OpenCloud service does that.
- Every field with an `env` tag gets a `desc` that says what it does and what happens when it is empty: the configuration reference is generated from it.

## Writing

Punctuate with commas, colons, parentheses or periods, never with an em dash. This holds for everything: code, comments, docs, commit messages, pull requests and issues.

## Commits

- Conventional commits (`feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `test:`).
- No co-author attribution.
- Semantic branch names (`feat/…`, `fix/…`, `docs/…`, `chore/…`).
- All changes go through pull requests. The `All Checks Passed` gate must be green before merge.
- A PR that changes the UI shows at least one screenshot in its description, the one that shows best what the change does. A PR that changes what is already there shows it before and after.
- `make screenshot` takes the picture against the stack from `make docker-up`: the open menu in the demo app. `SCREENSHOT=<file>` writes it elsewhere and `WIDTH=<pixels>` sets the width of the window, 390 for a phone. For the picture before a change, build `main` and take it again. `gh pr edit --attach <file>` uploads a picture to the description.
- **After every change to how the menu looks, run `make screenshot`** without those variables and commit `docs/site/screenshot.png`, the picture in the README.

## Issues

Issues live on GitHub. Labels are the ones of [opencloud-eu/opencloud](https://github.com/opencloud-eu/opencloud/labels): `Type:Bug`, `Type:Enhancement`, `Type:Documentation`, …
