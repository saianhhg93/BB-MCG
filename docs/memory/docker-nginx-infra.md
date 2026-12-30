# Docker & Nginx Edge Infrastructure

- **Stack:** 15 services in `docker/docker-compose.yml` (`name: mcgame-copy` in the `MCG-Copy` sandbox, `mcgame` in the original), managed on Windows via `bin\game.exe` (`cmd/game`).
- **Log rotation:** All 15 services inherit `x-logging: &default-logging` (`json-file`, `max-size: "10m"`, `max-file: "3"`). `mcgame-server` logs to `stdout` (`MCGAME_LOGGING_LEVEL=info`, `MCGAME_LOGGING_OUTPUT_PATH=stdout`), and `mcgame-rtmp-edge` (Nginx) routes both `stream {}` and `http {}` logs to `/dev/stdout` and `/dev/stderr`.
- **Port bindings:** `redis` (`127.0.0.1:6379`) and `mcgame-server` metrics (`127.0.0.1:2112`) are bound to localhost; public edge ports are `1935` (RTMPE with `proxy_protocol on`), `8888` (HTTP static/assets), `3000` (Dashboard), `8000` (Supabase Envoy).
- **Nginx caching & CORS (`docker/nginx/rtmp.conf`):** `/s/res/` and `/s/sv/res/` are `1y immutable`; `/s/sv/profile/` is `no-store`; `GameLoaders.swf` and `6a41a5ba5c0006ab4e0c1321a2b05027` are `no-cache, must-revalidate`; all `/s/` and `/crossdomain.xml` routes send `Access-Control-Allow-Origin: *`.
- **Supabase CLI compatibility:** `supabase/config.toml` uses `[local_smtp]` (required by Supabase CLI v3.6.0+).
- **Windows quick-ops scripts:** `scripts/start_server.ps1`, `scripts/stop_server.ps1`, and `scripts/backup_db.ps1` (UTF-8 `pg_dump` to `docker/backups/`, rotating to keep the 7 newest files).
- **Fresh-database check (`docker/utils/game.sh`, `cmd/game/stack.go`):** `psql -tA` prints a boolean as `t`, not `true`. The check casts to `::text`; without the cast every `up` on an existing database re-ran changed seeds and overwrote later fixes.
