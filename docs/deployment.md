# Deployment

Clays Spellen Planeet (Skip-Bo and Rummikub) is one self-contained process: the Go server embeds the built frontend, serves the WebSocket endpoint and keeps every room **in memory**. Run **one instance** per site (rooms are not shared between instances, and a restart ends running games).

The platform was renamed, but deployments need no change: the image is still `ghcr.io/claystation/skipbo`, the variables are still `SKIPBO_*` and the metrics are still `skipbo_*`.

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

Every option is a command-line flag; `PORT`, `SKIPBO_ALLOWED_ORIGINS`, `SKIPBO_LOG_LEVEL`, `SKIPBO_METRICS_ADDR` and `SKIPBO_CARD_BACKS_DIR` also have an environment variable that sets the flag's default (an explicit flag wins). Pass flags after the image name: `docker run ... ghcr.io/claystation/skipbo:latest -max-rooms 200`.

| Variable / flag                         | Default                     | Meaning                                                                                                                             |
| --------------------------------------- | --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| `PORT` / `-addr`                        | `:8080`                     | Listen address. `PORT=9000` means `:9000`; in Docker also change the `-p` mapping (the image only exposes 8080).                    |
| `SKIPBO_ALLOWED_ORIGINS` / `-origins`   | none                        | Comma-separated extra origin hosts allowed to open WebSockets (`play.example.com,*.example.org`). The site's own host always works. |
| `SKIPBO_LOG_LEVEL` / `-log-level`       | `info`                      | Log level: `debug`, `info`, `warn` or `error`. `debug` adds per-connection lines such as failed pings.                              |
| `SKIPBO_METRICS_ADDR` / `-metrics-addr` | off                         | Serve `/metrics` on this separate address, e.g. `127.0.0.1:9090`. Never on the public port; bind to loopback or a private network.  |
| `SKIPBO_CARD_BACKS_DIR` / `-card-backs` | none (image: `/card-backs`) | Directory of your own card-back images; see [Custom card backs](#custom-card-backs).                                                |
| `-grace`                                | `1m`                        | How long a disconnected player keeps their seat before the server plays their turns.                                                |
| `-idle`                                 | `10m`                       | How long a room with nobody present is kept (a connected player counts only while the server is not playing for them).             |
| `-max-rooms`                            | `1000`                      | Cap on open rooms (`0` = unlimited).                                                                                                |
| `-max-conns`                            | `2000`                      | Cap on open WebSockets (`0` = unlimited).                                                                                           |

### Custom card backs

Skip-Bo card backs can be replaced; Rummikub tiles cannot. Put your own images (`.png`, `.jpg`, `.webp`, `.gif`, `.avif` or `.svg`, portrait, ideally 5:7 like a playing card) in a directory outside the repo and mount it at `/card-backs`:

```sh
docker run -p 8080:8080 -v /srv/skipbo/card-backs:/card-backs:ro ghcr.io/claystation/skipbo:latest
```

or in Compose: `volumes: ["./card-backs:/card-backs:ro"]`. With one image, every face-down card uses it. With several, a random one is picked each time a card back appears (not once per game). With none, the built-in design is used. The directory is rescanned every couple of seconds, so adding or removing images needs no restart, only a browser reload. Files must be readable by the non-root container user (`chmod a+r`). Without Docker, use `-card-backs ./my-backs` or `SKIPBO_CARD_BACKS_DIR`. Only files directly in the directory are served (a symlink is followed only if its target is inside the directory), at `/card-backs/<name>`; the file names are visible to anyone who opens the site.

Logs are JSON on stdout. `/metrics` is off by default; set `-metrics-addr` (or `SKIPBO_METRICS_ADDR`) to serve Prometheus-format gauges and counters on a separate listener:

- `skipbo_connections_active`, `skipbo_rooms_active`: no labels.
- `skipbo_games_active`, `skipbo_games_started_total`, `skipbo_games_finished_total`: label `game`, `skipbo` or `rummikub`, each listed also at 0.

### Testing flags

These exist for tests only. They are flags, not environment variables, so a stray env file cannot enable them. **Never pass them in production.** The server logs a warning at startup if any of them is set.

| Flag             | Meaning                                                  |
| ---------------- | -------------------------------------------------------- |
| `-seed`          | Fixed shuffle seed for every game.                       |
| `-stock-size`    | Skip-Bo stock pile size.                                 |
| `-rummikub-rack` | Rummikub tiles per rack at the deal.                     |
| `-rummikub-meld` | Rummikub opening meld points.                            |
| `-turn-timeout`  | Turn length in rooms with the turn timer on.             |

## Behind a reverse proxy (TLS and WebSockets)

Terminate TLS at a reverse proxy and forward to port 8080. The proxy **must pass WebSocket upgrades** on `/ws` and keep them open longer than its default idle timeout (the server pings every 20 s, so any timeout above ~60 s is safe).

If the proxy rewrites the `Host` header, either keep the original (`proxy_set_header Host $http_host`, below; plain `$host` drops a non-standard port and breaks the origin check) or list the public host in `SKIPBO_ALLOWED_ORIGINS`; otherwise the browser's origin check fails and the WebSocket is refused.

### Caddy

Caddy upgrades WebSockets automatically and obtains certificates for you:

```caddyfile
play.example.com {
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

`/healthz` is unauthenticated. `/metrics` is not served on the public port at all; it exists only when `-metrics-addr` is set. Bind it to loopback (`127.0.0.1:9090`) or a private interface. In Docker a loopback bind inside the container is unreachable through a published port, so use `-metrics-addr :9090` together with `-p 127.0.0.1:9090:9090`, which keeps it off the public interfaces. Upgrading from a version that served `/metrics` on the public port: point your scraper at the new listener; the public port now answers 404.

## Releases

Releases are cut by [release-please](https://github.com/googleapis/release-please): merging its release PR on `main` tags the version, creates the GitHub release and publishes the image (workflow `.github/workflows/release.yml`). See [CONTRIBUTING.md](../CONTRIBUTING.md).

To check a release, run `docker pull ghcr.io/claystation/skipbo:latest`, start it as above and check `curl localhost:8080/healthz`. If the package is private, make it public under the repository's Packages settings.
