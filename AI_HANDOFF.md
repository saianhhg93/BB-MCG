# BB MCG — AI Agent Onboarding & Technical Handoff

> Read this file + [`CLAUDE.md`](CLAUDE.md) first to understand the entire **BB MCG** (Magic Campus / Vua Pháp Thuật Tiếng Việt) server architecture, live feature status, database schemas, H5/Flash clients, Admin Dashboard, and deployment toolchain in one pass.

---

## 1. System Architecture & Runtime Stack

- **Backend Game Server (`mcgame-server`):** Go monolith (`cmd/gameserver/main.go`), clean architecture (`presentation -> application -> domain <- infrastructure`), serving:
  - **Flash RTMPE (TCP/AMF0):** Port `${RTMP_PORT:-1935}` via `mcgame-rtmp-edge` (Nginx Layer-4 TCP passthrough with `proxy_protocol on`) to `mcgame-server:1935`.
  - **HTML5 Client (`mch5` v0.16.7 / Cocos Creator 4.0):** WebSocket AMF0 subprotocol `mcgame.amf0` proxied by Nginx at `/tcn` and `/scene` → `mcgame-server:8080` (`internal/infrastructure/rtmp/ws_conn.go`, `ws_transport.go`).
  - **Admin HTTP + Voice Storage:** `mcgame-server:8080` (internal Docker network), Prometheus metrics on `127.0.0.1:2112`.
- **Database & Auth (`supabase-db`, `supabase-auth`, `supabase-rest`, `supabase-envoy`, `supabase-studio`, `supabase-meta`):** Self-hosted Supabase PostgreSQL 15+ (`127.0.0.1:54322` direct, `8000` API GW, `127.0.0.1:54323` Studio):
  - `public` schema: accounts (`accounts`), runtime settings (`server_settings`, `gm_settings`, `game_tuning`, `gateway_config`).
  - `player` schema: split character tables (`characters`, `character_progression`, `character_wallet`, `character_attributes`, `character_combat_stats`, `character_resources`, `character_life_skills`), `character_items`, `character_pets`, `character_quests`, `character_skills`, `character_stat_features`, `mails`, `auctions`, `brotherhoods`, `wedding_bookings`, `sth_rankings`, `minigame_rankings`, `quiz_tickets`, `flop_pass_states`, etc.
  - `data` schema: 133 static template tables (`data_tbl_*`); **`92` tables (`179,810` records)** loaded in RAM (`gamedata.Manager`) with atomic hot-reload via `POST /api/admin/gamedata/reload`.
- **Cache & Ephemeral State (`mcgame-redis`):** Port `127.0.0.1:6379` (presence, online sessions, rate limiting, transient battle state).
- **Web Edge & Static Assets (`mcgame-rtmp-edge`):** Nginx `1.27-alpine` (`docker/nginx/rtmp.conf`), HTTP port `${WEB_HTTP_PORT:-8888} -> 80`, HTTP/2 cleartext (`h2c`), `gzip_static on`:
  - `/` (`frontend/index.html`) — **BB MCG** Portal
  - `/register` (`frontend/register.html`) — Account Registration & Password Change (`ID/Email` + `/api/register`, `/api/change-password`)
  - `/h5/` (`frontend/h5/`) — **BB MCG** H5 client (configured dynamically via `frontend/h5/local-config.js` using `window.location`)
  - `/s/` (`frontend/s/`) — Flash SWF & game resources
  - `/voice/<32-hex>.mp3` — Proxied to `mcgame-server:8080`
- **Admin Panel (`mcgame-dashboard` — BB MCG Admin):** Next.js 15 App Router + TypeScript (`dashboard/`), port `${DASHBOARD_PORT:-3000} -> 3000`.

---

## 2. Directory Map

| Path | Purpose |
|---|---|
| `cmd/gameserver/` | Main game server binary entrypoint + `rate_adapter.go` |
| `cmd/launcher/` | Windows Flash Projector launcher (`BB MCG`, reads `launcher.json` / `MCGAME_LAUNCHER_URL`) |
| `cmd/bbinstall/`, `cmd/bbupdate/`, `cmd/bbpublish/` | Cross-machine installer, delta updater, and GitHub/Release packager |
| `internal/domain/` | Entities, value objects, currency keys (`currency_keys.go`), stat-feature keys |
| `internal/application/` | Pure domain services (`combat`, `item`, `pet`, `wing`, `monsterheart`, `mount`, `mail`, `auction`, `social`, `marriage`, `voice`, `worldboss`, `instance`, `sunken`, `magicking`, `maze`, `sth`, `minigame`, `floppass`, `phase6events`, `lotto`, etc.) |
| `internal/presentation/rtmp/handlers/` | RPC dispatch handlers (grouped by domain). **Legacy `onlinecompat/` and `stub/` hold `0` remaining RPCs.** |
| `internal/infrastructure/config/store/` | Live PostgreSQL `LISTEN/NOTIFY config_change` store (`types.go`, `store.go`, `rate_tuning.go`) |
| `internal/infrastructure/rtmp/` | RTMP server, WebSocket AMF0 bridge (`ws_conn.go`, `ws_transport.go`, `ws_notify_rpcs.go`), `dispatcher.go` |
| `internal/infrastructure/adminhttp/` | Admin HTTP API (`player_action*.go`, `gamedata_reload.go`, `voice.go`) |
| `internal/deploytool/` | Asset fallback downloader (Google Drive -> MediaFire -> GitHub Releases), Zip Slip guard, repo scanner |
| `internal/gamedata/` | RAM cache loader + atomic hot-reload (`manager.go`, `deferred_*.go`, `phase*_getters.go`) |
| `dashboard/` | Next.js 15 **BB MCG Admin** (`src/app/dashboard/game-editor/` Tabs 1–6, `/api/register`, `/api/game-editor/*`) |
| `frontend/` | Portal HTML (`index.html`, `register.html`), H5 (`frontend/h5/`), Flash assets (`frontend/s/`) |
| `supabase/migrations/` | Captured PostgreSQL schema + functions (`SET search_path TO ''`) |
| `supabase/seeds/` | Static seeds + overrides (`zz_admin_panel_overrides.sql`, `zz_branding_bb_mcg.sql`, `zz_game_tuning_rates_defaults.sql`, `zz_test_gold_shop.sql`) |
| `scripts/` | PowerShell & Bash ops scripts (`set_endpoint.ps1`, `publish_update.ps1`, `install_server.sh`, `update_server.sh`, `start_server.ps1`, `stop_server.ps1`, `backup_db.ps1`, `optimize_cleanup.ps1`, `rollback_test_mode.ps1`) |
| `_output/` | Generated release bundle: `repo/` (light Git mirror), `release/` (`bb-mcg-assets.zip` + `.sha256` + `DEPLOY_GUIDE.md`), `tools/` (Windows EXEs + Linux `.sh`) |
| `docs/` | Master knowledge index (`PROJECT_KNOWLEDGE_BASE.md`), full fix/feature log (`CHANGELOG_FIXES.md`), client AS3 (`docs/client/` read-only), detailed specs (`FIX_*`, `FEAT_*`) |

---

## 3. Feature Completion Status (Current Baseline)

- **RPC Coverage (`415 / 415` online + H5 RPCs implemented):**
  - `FEAT_03`–`FEAT_08C`: Economy (`Mail` COD, `Auction` `FOR UPDATE`, `Bank`/`TempBag`, `LimitShop`), Equipment/MonsterHeart/StatFeatures (`17/17` `bonus_ready=1`), Pet PSV/Wing/Feather/SkillGems, Social/Brotherhood/Teacher/Wedding/Voice, WorldBoss/BloodyBattle/Instances/PVP/CrossPK/Sunken/MagicKing, Maze/STH/AutoTask, Mini-games (52 RPCs), FlopPass/Events/Lottery/Welfare (93 RPCs).
  - `FEAT_09` & `FEAT_10`: Audit, 22 anti-spam cooldowns in `dispatcher.go`, Go `go test -race` clean, AMF0 buffer pooling, `GOMEMLIMIT=768MiB`, DB indexes & 6h TTL cleanup.
  - `FEAT_11`–`FEAT_11F`: Full H5 `mch5` v0.16.7 WebSocket integration (`473` H5 RPCs, static encounter `cb` gated by LongBuff `1203`, `udcw` walk report, `sceneChange` fallback gates, fixed `onRepNotice` / `onSay`, battle monster click + suppressed WS `_result` for `net.notify`).
  - `FEAT_12`: Synchronized branding to **BB MCG** / **BB MCG Admin**, **`ID/Email`** login/register support (both username & email in H5, Web Portal, `/api/register`, `/api/change-password`, `get_account_by_username`, `verify_account_password`), dynamic IP/Port `.env` (`set_endpoint.ps1`), `_output/` packaging & fallback installer/updater tools.
  - `FEAT_13`: **Tab 6 (`6. Tỉ lệ & Xác suất`)** in `/dashboard/game-editor` managing **25 live `public.game_tuning` rates** + **13 `data.data_tbl_*` rate tables** (strictly excluding `data_tbl_box_items` & `data_tbl_item_award` owned by Tab 2), with instant hot-reload and seed persistence.
- **Test Sandbox State (INTENTIONALLY ACTIVE):**
  - New characters receive `1,000,000,000` Gold (`internal/domain/character/character.go`) and Gold Shop sells full non-quest catalog (`zz_test_gold_shop.sql`). Use `scripts/rollback_test_mode.ps1` only when transitioning to production.

---

## 4. Non-Negotiable Rules (from `CLAUDE.md`)

1. **Languages:** Go only for backend/CLI tools; TypeScript + `pnpm` (`corepack pnpm` on Windows) for Dashboard.
2. **Never edit `docs/client/*.as`** (read-only AS3 decompilation reference).
3. **Go File Rules:** Max ~300–400 lines per `.go` file; **0 inline comments below `package ...`** (doc comments ONLY above `package`). Compile binaries only with `-o bin/<name>.exe ./<pkg>`. Always prefix Go commands on Windows with `$env:GOARCH = 'amd64'`.
4. **PostgreSQL & Migrations:** Never put `INSERT` in `supabase/migrations/`. Non-trivial SQL goes in schema-qualified functions with `SET search_path TO ''` applied to `supabase-db`, then captured via `supabase db diff --db-url "$DB_URL" -f <name>`. Static overrides belong in `supabase/seeds/*.sql`.
5. **Currency & Security:** Always mutate currencies via `Character.AddCurrency` / `DeductCurrency` (never raw field arithmetic skipping validation/overflow). All handler client IDs must enforce `charID` ownership.
6. **Git Repo Hygiene:** Never commit `docker/.env`, `frontend/s/res/`, `frontend/s/sv/`, `frontend/h5/{assets,data,cocos-js}/`, `_output/`, `backups/`, `logs/`, `temp/`, `bin/`, or any file `> 50 MB`.

---

## 5. Operations & Deployment Cheat Sheet

```powershell
# 1. Start / Stop server stack
.\scripts\start_server.ps1
.\scripts\stop_server.ps1

# 2. Change Public IP / Ports dynamically (updates docker/.env, gateway_config, launcher.json & restarts containers)
.\scripts\set_endpoint.ps1 -PublicHost 203.0.113.10 -HttpPort 8888 -RtmpPort 1935 -DashboardPort 3000 [-DryRun]

# 3. Go verification (Windows PowerShell)
$env:GOARCH = 'amd64'
go vet ./...
go build -o bin/gameserver.exe ./cmd/gameserver
go test -p 4 -count=1 ./...

# 4. Dashboard static verification
Push-Location dashboard; corepack pnpm typecheck; corepack pnpm lint; Pop-Location

# 5. Package _output/{repo,release,tools} & optionally push to GitHub
.\_output\tools\bb-publish.exe -DryRun
.\scripts\publish_update.ps1 -Message "feat: my update" [-IncludeAssets] [-Push]

# 6. Install on clean server / Delta update existing server
.\_output\tools\bb-install.exe          # Windows fresh install (GDrive -> MediaFire -> GitHub fallback)
.\_output\tools\bb-update.exe           # Windows delta update (-UpdateAssets to refresh zip)
./_output/tools/install_server.sh       # Linux fresh install
./_output/tools/update_server.sh        # Linux delta update (--update-assets to refresh zip)
```

---

## 6. Key Reading Order for Deep Tasks

1. [`CLAUDE.md`](CLAUDE.md) — Rules & workflow constraints.
2. [`docs/PROJECT_KNOWLEDGE_BASE.md`](docs/PROJECT_KNOWLEDGE_BASE.md) — Index of all `docs/memory/*.md` topic notes.
3. [`docs/CHANGELOG_FIXES.md`](docs/CHANGELOG_FIXES.md) — Chronological ledger from `BASE_PLAN` through `FEAT_13`.
4. [`DEPLOY_GUIDE.md`](DEPLOY_GUIDE.md) — Step-by-step release & multi-host deployment instructions.
