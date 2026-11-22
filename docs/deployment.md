# Deployment

Skip-Bo Online is one self-contained process: the Go server embeds the built frontend, serves the WebSocket endpoint and keeps every room **in memory**. Run **one instance** per site (rooms are not shared between instances, and a restart ends running games).

## Run the image

Release images are published to GitHub Container Registry as `ghcr.io/claystation/skipbo`, tagged `X.Y.Z`, `X.Y` and `latest`:

```bash
docker run -d --name skipbo --restart unless-stopped -p 8080:8080 ghcr.io/claystation/skipbo:latest
```

Then open `http://localhost:8080`. The image is distroless, runs as a non-root user and exposes port 8080. `GET /healthz` returns `{"status":"ok"}` and is suitable for health checks.

Or with Compose (see `docker-compose.yml` in the repository for a build-from-source variant):

```yaml
services:
  skipbo:
    image: ghcr.io/claystation/skipbo:latest
    ports:
      - "8080:8080"
    # Only needed when the proxy rewrites Host (see below):
    # environment:
    #   SKIPBO_ALLOWED_ORIGINS: play.example.com
    restart: unless-stopped
```

## Configuration

Every option is a command-line flag; `PORT` and `SKIPBO_ALLOWED_ORIGINS` also have an environment variable that sets the flag's default (an explicit flag wins). Pass flags after the image name: `docker run ... ghcr.io/claystation/skipbo:latest -max-rooms 200`.

| Variable / flag                       | Default | Meaning                                                                                                                             |
| ------------------------------------- | ------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| `PORT` / `-addr`                      | `:8080` | Listen address. `PORT=9000` means `:9000`; in Docker also change the `-p` mapping (the image only exposes 8080).                    |
| `SKIPBO_ALLOWED_ORIGINS` / `-origins` | none    | Comma-separated extra origin hosts allowed to open WebSockets (`play.example.com,*.example.org`). The site's own host always works. |
| `SKIPBO_LOG_LEVEL` / `-log-level`     | `info`  | Log level: `debug`, `info`, `warn` or `error`. `debug` adds per-connection lines such as failed pings.                              |
| `-grace`                              | `1m`    | How long a disconnected player keeps their seat before the server plays their turns.                                                |
| `-idle`                               | `10m`   | How long a room with nobody connected is kept.                                                                                      |
| `-max-rooms`                          | `1000`  | Cap on open rooms (`0` = unlimited).                                                                                                |
| `-max-conns`                          | `2000`  | Cap on open WebSockets (`0` = unlimited).                                                                                           |

Logs are JSON on stdout. `GET /metrics` serves Prometheus-format gauges and counters (names in the README, including `skipbo_games_active`). The `-seed` / `-stock-size` flags exist for the end-to-end tests only (they are flags, not environment variables, so a stray env file cannot enable them); never pass them in production. The server logs a warning at startup if either is set.

## Behind a reverse proxy (TLS and WebSockets)

Terminate TLS at a reverse proxy and forward to port 8080. The proxy **must pass WebSocket upgrades** on `/ws` and keep them open longer than its default idle timeout (the server pings every 20 s, so any timeout above ~60 s is safe).

If the proxy rewrites the `Host` header, either keep the original (`proxy_set_header Host $http_host`, below; plain `$host` drops a non-standard port and breaks the origin check) or list the public host in `SKIPBO_ALLOWED_ORIGINS`; otherwise the browser's origin check fails and the WebSocket is refused.

### Caddy

Caddy upgrades WebSockets automatically and obtains certificates for you:

```caddyfile
play.example.com {
	# Keep /metrics private.
	@metrics path /metrics
	respond @metrics 404

	reverse_proxy localhost:8080
}
```

### nginx

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      close;
}

server {
    listen 443 ssl;
    server_name play.example.com;
    # ssl_certificate / ssl_certificate_key (for example from certbot)

    # Keep /metrics private.
    location = /metrics { return 404; }

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $http_host;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $connection_upgrade;
        proxy_read_timeout 120s;
    }
}
```

`/metrics` and `/healthz` are unauthenticated. Scrape `/metrics` over a private network (or from the proxy host at `localhost:8080`) and do not expose it publicly.

## Releases

Releases are cut by [release-please](https://github.com/googleapis/release-please): merging its release PR on `main` tags the version, creates the GitHub release and publishes the image (workflow `.github/workflows/release.yml`). See [CONTRIBUTING.md](../CONTRIBUTING.md).

First release (v1.0.0):

1. Merge the open release PR on `main` (its title reads "chore(main): release 1.0.0"). That tags `v1.0.0`, creates the GitHub release and starts the image publish.
2. Verify the image: `docker pull ghcr.io/claystation/skipbo:1.0.0`, run it as above and check `curl localhost:8080/healthz`. If the package is private, make it public under the repository's Packages settings.
