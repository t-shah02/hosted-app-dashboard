# hosted-app-dashboard

A small Go web app that serves a **server-rendered** dashboard backed by your [Coolify](https://coolify.io/) instance. It shows Coolify health, lists applications (name, status, source repo or container image, FQDN, build pack, and related fields), and surfaces unique application “types” as distinct build packs.

The server parses `assets/dashboard.html` as a `html/template` at startup, renders it on each `GET /` with data from the Coolify API, loads configuration from a `.env` file (optional in containers), and uses a shared `http.Client` for outbound requests to Coolify.

## Prerequisites

- [Go](https://go.dev/dl/) **1.26.1** or newer (see `go.mod`).
- A Coolify instance and an [API token](https://coolify.io/docs/api-reference/authorization) with permission to read applications.

## Setup

1. **Clone** this repository and `cd` into it.

2. **Environment file**

   ```bash
   cp .env.example .env
   ```

   Edit `.env` and set at least:

   | Variable | Description |
   |----------|-------------|
   | `SERVER_PORT` | Listen address, e.g. `:6950`. |
   | `COOLIFY_API_URL` | Base API URL including `/api`, e.g. `https://your-host.tld/api`. |
   | `COOLIFY_API_TOKEN` | Bearer token from Coolify (Keys & Tokens). |
   | `CACHE_CONTROL_TIME_SECONDS` | Optional but recommended: sets `Cache-Control: private, max-age=N` on HTML responses. |
   | `DASHBOARD_HTML_PATH` | Optional: absolute or relative path to the dashboard HTML. Default is `assets/dashboard.html` relative to the **process working directory**. |

3. **Working directory**

   Run the binary from the **repository root** so the default path `assets/dashboard.html` resolves correctly, unless you set `DASHBOARD_HTML_PATH` to an absolute path.

4. **Build and run**

   ```bash
   make build
   make run
   ```

   Or:

   ```bash
   go build -o bin/hosted-app-dashboard ./src
   ./bin/hosted-app-dashboard
   ```

5. **Open** `http://localhost:<port>/` (port from `SERVER_PORT`). The dashboard HTML is rendered on the server for each request.

## Docker

Build a static Linux binary in the builder stage and run it on [distroless](https://github.com/GoogleContainerTools/distroless) with `assets/` copied into the image (`WORKDIR` is `/app`, so the default `assets/dashboard.html` path works).

```bash
docker build -t hosted-app-dashboard .
docker run --rm -p 6950:6950 \
  -e COOLIFY_API_URL=https://your-instance.coolify.io/api \
  -e COOLIFY_API_TOKEN=your-token \
  -e CACHE_CONTROL_TIME_SECONDS=300 \
  hosted-app-dashboard
```

A `.env` file is optional in the container: set variables with `-e` / `--env-file` instead. If you omit `SERVER_PORT`, the image default is `:6950`.

## Project layout (high level)

- `src/` — Go `main` package: HTTP routes, Coolify client, models, config.
- `assets/dashboard.html` — Dashboard UI (edit this file to change the page).
- `bin/` — Build output (ignored by git).

## Resources

Official Coolify API documentation (useful when extending or debugging):

- [Authorization (API base URL, Bearer tokens, permissions)](https://coolify.io/docs/api-reference/authorization)
- [List applications (`GET` applications)](https://coolify.io/docs/api-reference/api/operations/list-applications)
- [Healthcheck (`GET` health)](https://coolify.io/docs/api-reference/api/operations/healthcheck)
- [Coolify docs home](https://coolify.io/docs/)
