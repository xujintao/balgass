# Caddy + Fail2ban

This is the VPS entry point. It uses Docker's existing default
bridge and the existing published backend ports. It does not change host
iptables rules or create a Docker network.

## Before starting

1. Point `game.r2f2.com` and `patch.game.r2f2.com` directly to the VPS. Keep
   ports 80 and 443 available for Caddy's certificate challenges and HTTPS.
2. Configure Vercel with the credentials used by Caddy for both game config
   and commands:

   ```text
   GAME_API_URL=https://game.r2f2.com/api/game/command
   GAME_WEBSOCKET_URL=wss://game.r2f2.com/api/game
   GAME_CONFIG_URL=https://game.r2f2.com/config/
   GAME_BASIC_AUTH_USER=nextjs
   GAME_BASIC_AUTH_PASSWORD=<random password>
   ```

3. Run `docker run --rm -it caddy:2-alpine caddy hash-password` and enter the
   **same** password. Copy `.env.example` to `.env`, set `GAME_BASIC_AUTH_USER`
   to the same username configured in Vercel, and put the resulting hash in
   `GAME_BASIC_AUTH_PASSWORD_HASH`. The `.env` file is gitignored.
4. Set `UPDATE_HOST_URL=patch.game.r2f2.com` in
   `~/balgass/docker/server-connect/.env` and restart server-connect.
   Its updater configuration documents HTTP/FTP support, so this Caddy setup
   serves the patch host over HTTP without redirecting it to HTTPS. HTTPS is
   also available for browser access.

## Build and run

From this directory, run `./start.sh`. It builds the image, validates the
Caddyfile, and starts the container. The persistent `data/`, `config/`, and
`logs/` directories are gitignored. Back up `data/` to preserve Caddy's ACME
account and certificates.

The Caddy container uses `host.docker.internal` mapped to Docker's host
gateway to reach the existing published ports 8080, 8081, and 8084. These
ports remain protected by `iptables-docker.sh`. The game config directory is
mounted read-only; only `IGC_MapList.xml` is currently in the `@gameConfigFiles`
path allowlist in `Caddyfile`. When a feature needs another IGCData file, add
its exact `/config/...` path to that matcher. It then uses the same Basic Auth,
read-only mount, and `/config` prefix removal; other files still return 404.
The old items page also used `Skills/IGC_SkillList.xml`,
`Items/IGC_ItemList.xml`, `Items/IGC_ItemSetType.xml`, and
`Items/IGC_ItemSetOption.xml`; add them only when the new site needs them.
The patch files are kept in `patch/`.

Alloy reads Caddy and Fail2ban logs through a read-only mount of `logs/` and
sends them to Grafana Cloud Loki (see `../alloy/README.md`).
No Docker network change is needed.

## Checks on the VPS

1. Check `docker logs caddy-fail2ban` and
   `docker exec caddy-fail2ban fail2ban-client status`.
2. Check `https://game.r2f2.com/config/IGC_MapList.xml` returns 401 without
   credentials and the XML with the configured Basic Auth credentials. Other
   files under `/config/` must return 404.
3. Check that `/api/game/command` returns 401 without credentials or with incorrect
   credentials and succeeds with the configured Basic Auth credentials. Check
   `POST https://game.r2f2.com/api/connect/command` with `{"action":"GetServerList","in":{}}`
   succeeds without credentials and returns the visible online servers. Check
   a browser WebSocket at `wss://game.r2f2.com/api/game`. The game service no
   longer authenticates direct `/api/command` requests; containers on the same
   Docker bridge can bypass Caddy and execute commands.
4. Check `/grafana/` returns 404 and `/pgadmin/` loads its login page.
   Check `http://patch.game.r2f2.com/version.wvd` returns the copied file
   without a redirect.
5. Check Caddy access logs appear in Grafana Cloud Loki. From a disposable
   client IP, trigger five probe requests, confirm `fail2ban-client status caddy-probes`
   reports the ban and that Caddy can no longer be reached from that IP. The
   host's remaining `DOCKER-USER` rules should remain unchanged.

Fail2ban's nftables action runs in this container's network namespace. It
protects traffic reaching Caddy, while `iptables-docker.sh` continues to
protect the other published Docker ports.
