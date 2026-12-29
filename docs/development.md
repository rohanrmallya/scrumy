# Developer guide

Scrumy is a Go API with a SvelteKit front end. In production both ship as one binary. In development they run as two servers.

## Set up

You need:

- Go 1.26 or newer
- Node.js 22.12 or newer
- A C compiler, because the SQLite driver uses cgo. On macOS run `xcode-select --install`; on Debian or Ubuntu install `build-essential`.
- The `sqlite3` command line tool, for the demo data

Install the front end's packages and build once:

```bash
(cd web && npm ci)
make build
```

Don't skip the build on a fresh clone. The Go code embeds `web/dist`, so until that folder exists every Go command that touches the server fails with `pattern all:web/dist: no matching files found`.

## Run it

```bash
make dev
```

Open <http://localhost:5173>. That is the Vite server, which reloads as you edit and passes `/api` requests to Go on port 8080. Port 8080 also serves the app, but from your last build.

Log in as `adminboss` with password `secret123`. `make dev` sets those; a server started any other way uses `root` / `root`.

Go code does not reload. Stop `make dev` with Ctrl+C and start it again after changing it.

### With demo data

The seed script needs the `root` account, which `make dev` doesn't create on a new database. Run the two servers yourself, using a separate database:

```bash
# Terminal 1
SCRUMY_DB=demo.db go run ./cmd/server

# Terminal 2, once the server is up
SCRUMY_DB=demo.db ./bootstrap-test-data.sh
cd web && npm run dev
```

| Login | Password | Role |
|---|---|---|
| `root` | `root` | Super admin |
| `alice` | `root` | Super admin, and admin of Phoenix Team |
| `bob` | `root` | Ordinary user, linked to a Phoenix team mate |

> [!CAUTION]
> The seed script deletes all teams and every user except `root` before adding its own. It makes a backup next to the database first, but check `SCRUMY_DB` before you run it. `make clean` deletes `scrumy.db` with no backup.

### Without a real Jira

Set a team's Jira URL to `mock`, with any email and token. Requests then read `jira_mock.json` from the directory you started the server in. The demo's Phoenix Team is set up this way.

The mock ignores JQL and always returns the same three issues, with worklogs from May and June 2026. Pick dates in June 2026 to see hours. It has no user search, so looking up a Jira ID by email finds nobody.

## Where things are

```
cmd/server/main.go        Routes, startup, and serving the web app
internal/
  handlers/               HTTP handlers, one file per area
  calc/                   Capacity formulas and refresh comparisons
  jira/                   Jira client, snapshot and journey fetching, the mock
  scheduler/              Daily snapshot refresh
  db/                     Schema, migrations, super admin account
  models/                 Structs shared by the packages above
web/src/
  routes/                 Pages; folders match the URL
  lib/api.ts              Every API call and its types
  lib/components/         Shared components
  lib/templates/          Slide templates
  app.css                 Colour tokens and shared styles
scripts/screenshots/      Captures the README images
```

A request goes from a page through `lib/api.ts` to a route in `main.go`, then to a handler, which queries SQLite directly. There is no ORM or service layer.

Some things that are easy to miss:

- **Permissions are checked in each handler.** The middleware only identifies the user. A new endpoint that changes data must check `IsTeamAdmin` itself, or anyone can call it.
- **Read endpoints are public**, except user journeys and user management.
- **`/api/plans` is an old name for `/api/teams`.** Both use the same routes. Use `teams` in new code.
- **Snapshot contents are JSON in one column.** The list endpoint leaves that column out, so load a single snapshot when you need its issues or hours.
- **SQLite has one connection.** Close `rows` before running another query in the same handler, or it will wait forever.
- **The scheduler checks for due refreshes every 30 seconds** and stores next run times in UTC.

## Common changes

### Add an API endpoint

1. Write the handler in `internal/handlers`, using `decode`, `respond` and `respondErr` from `helpers.go`.
2. Add the route in `cmd/server/main.go`. Team routes go in `registerTeamRoutes`.
3. Add the call and its types to `web/src/lib/api.ts`.

### Change the database

New tables go in `internal/db/schema.sql`, which runs at every start, so use `CREATE TABLE IF NOT EXISTS`.

That won't alter a table that already exists. To add a column, add it to `schema.sql` for new databases and add a step to `Migrate` in `db.go` for existing ones, guarded with `columnExists`. Create an index on the new column in `Migrate` as well, because `schema.sql` runs first and would fail on an old database.

### Add a slide template

1. Copy a file in `web/src/lib/templates`. It must handle every slide type built by `buildSlides` in the presentation's `view/+page.svelte`.
2. Choose it in `templateComponent` in that same file.
3. Add it to the template list in both `presentations/new/+page.svelte` and `presentations/[presid]/edit/+page.svelte`.

## Before you open a pull request

```bash
go test ./...
(cd web && npm run check)
make build
```

`npm run check` already reports type errors on `main` (49 at the time of writing), so look for new ones rather than a clean result. There are no front end tests; try your change in the browser.

If you changed how a page looks, update the README images:

```bash
make screenshots
```

This starts the app on a temporary database, seeds it, and saves pictures to `docs/images` with Playwright. Your own database isn't touched. The first run downloads Chromium. If port 8097 is taken, set `SCREENSHOT_PORT`.

## Release

`make build` produces `./scrumy`, which runs without any other files.

`build.sh` builds a `linux/amd64` Docker image and **pushes it to Docker Hub** as `rohanmallya/scrumy`, tagged `latest` and with the date. To build an image without publishing it, use `docker build -t scrumy .`.
