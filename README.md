# Shortcut: a URL shortener

[![CI/CD](https://github.com/Paraboy16/shorten-url-fiber-redis/actions/workflows/ci.yml/badge.svg)](https://github.com/Paraboy16/shorten-url-fiber-redis/actions/workflows/ci.yml)

Turns long URLs into short links with an optional custom alias, an expiry and a click count.

**Stack:** Go and Fiber, Redis, React with TypeScript and Vite, nginx, Docker Compose, GitHub Actions.

## Run it

You need Docker.

```
docker compose up --build
```

Then open http://localhost:8000. To change the rate limit, edit `API_QUOTA` in `docker-compose.yml`. To change the port, edit both `ports` and `BASE_URL` there.

## How it works

```
browser ──> web (nginx) ──┬─ /, /assets/…   the React app
                          ├─ /api/…    ──┐
                          └─ /<short>  ──┴─> api (Go) ──> db (Redis)
```

- Only `web` is reachable from outside. The API and Redis stay on Docker's private network.
- Each link is a Redis hash (`link:<short>`) that Redis deletes when it expires.
- Creating a link, counting a click and checking the rate limit are Lua scripts, so each one is atomic.
- Redirects use status 302. Browsers cache a 301 permanently, which would hide repeat clicks and keep expired links alive.
- Redis data is saved in a Docker volume (`redis-data`), so links survive a restart.

| Folder | Contents |
| --- | --- |
| `api/` | Go API: `config`, `database`, `helpers`, `routes` |
| `web/` | React app and nginx config |
| `db/` | Redis image |
| `scripts/` | Smoke test for a running stack |

## API

### `POST /api/v1`

```json
{ "url": "https://example.com/long/path", "short": "my-link", "expiry": 24 }
```

`short` (3 to 32 letters, numbers, `-` or `_`) and `expiry` (hours, 1 to 8760, default 24) are optional. Returns `201`:

```json
{
  "url": "https://example.com/long/path",
  "short": "my-link",
  "short_url": "http://localhost:8000/my-link",
  "expiry": 24,
  "expires_at": "2026-01-02T10:00:00Z",
  "rate_limit": 9,
  "rate_limit_reset": 30
}
```

`rate_limit` is how many more links you can create, and `rate_limit_reset` is the minutes until that resets.

Errors look like `{ "error": "…" }`: `400` for bad input, `409` for a taken alias, `429` when over the rate limit.

### Other endpoints

| Request | Result |
| --- | --- |
| `GET /<short>` | Redirects and counts a click, or `404` |
| `GET /api/v1/<short>` | Destination, clicks, created and expiry times |
| `GET /health` | `200` if the API can reach Redis, otherwise `503` |

Stats are public: anyone who knows a short code can see its destination and click count.

## Develop without rebuilding containers

Start Redis:

```
docker run --rm -p 6379:6379 redis:8-alpine
```

Start the API on port 3000. Its settings are listed in `api/.env.example`:

```
cd api
go run .
```

Start the frontend with live reload:

```
cd web
npm install
npm run dev
```

## Tests

The Go tests use an in-memory Redis, so they need nothing running:

```
cd api
go test ./...
```

With the stack running, check it end to end:

```
bash scripts/smoke-test.sh
```

## CI/CD

`.github/workflows/ci.yml` runs on every pull request and every push to `main`:

1. Checks formatting, vets and tests the API with the race detector.
2. Type-checks and builds the frontend.
3. Starts the full stack and runs the smoke test.
4. On pushes only, once all of that passes, publishes the three images to GitHub Container Registry. `main` is tagged `latest`, and a git tag like `v1.2.0` is tagged `1.2.0`.

`.github/workflows/security.yml` checks the Go and npm packages for known vulnerabilities every Monday, and fails if one needs updating. To run it at any time, open **Actions > Security scan > Run workflow** on GitHub.

To run the published images on a server, copy `docker-compose.yml` there, set `BASE_URL` in it to your public address, then:

```
docker compose pull
docker compose up --no-build --detach
```

New packages on GitHub are private by default, so either make them public or run `docker login ghcr.io` on the server first. If you put another proxy or load balancer in front, set nginx's `real_ip` options in `web/nginx.conf`. Otherwise all visitors share one rate limit.
