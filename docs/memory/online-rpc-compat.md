# Online RPC Compatibility (`onlinecompat`)

- **Package**: `internal/presentation/rtmp/handlers/onlinecompat/`
- **Wired in**: `cmd/gameserver/main.go` (after `stubHandler.RegisterHandlers(dispatcher)`)
- **Audit Report**: [2026-12-16_01_ONLINE_CLIENT_RPC_AUDIT.md](../research/2026-12-16_01_ONLINE_CLIENT_RPC_AUDIT.md)

## Purpose
Provides compatibility shell verification after migrating all active `mch5.beyonderluu.com` (`v0.16.7`) RPCs (`392` compat + `23` stub = `415` total at baseline) into real domain packages across Phases `FEAT_03` -> `FEAT_08C`. After **`FEAT_08C`** (gỡ `90` RPC từ `events_lottery.go` và `3` RPC cuối từ `stub/handler.go`), **`0` RPCs remain in `onlinecompat` and `0` RPCs remain in `stub`**. `handler_test.go` enforces zero leftover registrations and zero duplicate RPC names across the entire `handlers/` tree.

## Structure
- `handler.go`: `Handler`, `RegisterHandlers`, shared compat builders (`registerBoolCompat`, `registerMapCompat`, `emptyFlagFalse`, `emptyListPayload`).
- `psv_pet_wing.go`: *(Đã gỡ bỏ ở `FEAT_05` — chuyển sang logic thật tại `handlers/pet`, `handlers/activity`, `handlers/wing`).*
- `magicking_pvp.go`: *(Đã gỡ bỏ ở `FEAT_07` — `45` RPC chuyển sang logic thật tại `handlers/pk` và `handlers/crosspk`, `handlers/magicking`).*
- `combat_boss_instance.go`: *(Đã gỡ bỏ ở `FEAT_07` — `35` RPC chuyển sang logic thật tại `handlers/{combat,worldboss,bloodybattle,instance,sunken}`).*
- `skill_equip_gem.go`: *(Đã gỡ bỏ hoàn toàn ở `FEAT_05` — `3` RPC Ngọc Kỹ Năng đã chuyển sang `handlers/skillgem`).*
- `mail_auction_bank.go`: *(Đã gỡ bỏ ở `FEAT_03` — chuyển sang logic thật tại `handlers/mail`, `handlers/auction`, `handlers/item`, `handlers/shop`, `handlers/astrology`).*
- `social_voice_wedding.go`: *(Đã gỡ bỏ ở `FEAT_06` — `39` RPC + `9` stub chuyển sang logic thật tại `handlers/{social,marriage,voice,guild,chat,title,character,scene}`).*
- `maze_sth_task.go`: *(Đã gỡ bỏ ở `FEAT_08A` — `44` RPC chuyển sang logic thật tại `handlers/{maze,sth,quest}`).*
- `minigames.go`: *(Đã gỡ bỏ ở `FEAT_08B` — `52` RPC chuyển sang logic thật tại `handlers/minigame`).*
- `events_lottery.go`: *(Đã gỡ bỏ hoàn toàn ở `FEAT_08C` — `90` RPC + `3` stub chuyển sang logic thật tại `handlers/{lotto,floppass,phase6events}`).*

## Rules & Notes
- All `// TODO:` notes live in file-level headers (no inline comments in `.go` files).
- New methods are NOT added to `quietMethods` in `internal/infrastructure/rtmp/dispatcher.go` until confirmed in-game.
- `handler_test.go` enforces zero overlap with all other handler packages under `internal/presentation/rtmp/handlers/`.
- **`FIX_20` Dispatcher & WS Parity Invariants:**
  - `RPCDispatcher.Register()` panics immediately on duplicate RPC names (`duplicate RPC registration: <method>`). `onlinecompat/handler_test.go` scans `handlers/` recursively (`handlersRoot = ".."`, `\bregister\(`) to enforce 0 duplicate RPCs across packages.
  - `internal/presentation/rtmp/handlers/activity/backlog_panels.go` retains only `getStartingActList` and `getWorldCupGoldPoint`; all 43 former backlog stub RPCs live in their real domain handlers (`bloodybattle`, `sth`, `pk`, `sunken`, `floppass`, `lotto`, `maze`, `quest`, `crosspk`, `minigame`, `phase6events`).
  - `UpMedal`/`BreakMedal` (`handlers/medal/actions.go`) return Responder results directly without pushing extra callbacks; the 10 Responder/Dual-mode RPCs (`resetTalentSlot`, `upTalentStone`, `mazeLeave`, `upTeacher`, `proposalToSomeOne`, `buySystemItemMulti`, `getPetGuardData`, `us`, `upMedal`, `buySystemItemClient`) are excluded from `ws_notify_rpcs.go` so H5 WS awaits their `_result`.
- **`FIX_23` WS Notify & Shop/Scene Parity:**
  - `ws_notify_rpcs.go`: Đã rà soát toàn bộ `~440` RPC đối chiếu H5 bundle (`0` Responder/Dual-mode bị chặn nhầm) và gỡ mục `"hp"` chết không còn handler.
  - `onShopTables` chỉ gửi qua `IsWebSocket()` ở `ChooseCharacter` (`auth/login_callbacks.go`) và `GetShopConfig` (`shop/config.go`), không gửi trên Flash RTMP.
  - `DXDGetIn` (`sunken/handler.go`) ủy quyền `SunkenEnter` chuyển map thật + đẩy `onChangeScene`/`onSunkenState`; `DotaGetPanelData` (`bloodybattle/handler.go`) đẩy `onDataGetPanelData` (giữ nguyên typo chuẩn H5); `BossDailyFinishByCard` (`activity/boss_daily.go`) đẩy `onOpenBossDailyPanel` sau khi xong; `clickShop` giữ notify-only vì H5 chờ `onOpenShop`.
- **`FIX_54` WS Notify & Dual-Mode `battlePlayEnd` (2026-12-24):**
  - Added 6 RPCs to `ws_notify_rpcs.go`: `us`, `upMedal`, `mazeLeave`, `preySoul`, `resetTalentSlot`, `upTalentStone` (no `_result` sent on WS; RTMP unaffected).
  - `battlePlayEnd` is intentionally excluded from `ws_notify_rpcs.go` because it is dual-mode: on WS, normal battles and StarInstance losses return `nil`, while StarInstance wins return `{r: 1, s}`.
  - Note: ~~`UpMedal` (`handlers/medal/actions.go`) pushes `pushStatRefresh` and returns `opResultWire(res)` via `_result` rather than `onUpMedal`; flagged as a suspect H5 UI gap.~~ *(Resolved in **`FIX_58`**: both `UpMedal` and `BreakMedal` now push `onUpMedal` / `onBreakMedal` on WebSocket sessions in addition to returning `_result`. `upMedal` stays in `wsNotifyOnlyRPCList`; `breakMedal` remains excluded so H5 receives `"ban"`.)*
