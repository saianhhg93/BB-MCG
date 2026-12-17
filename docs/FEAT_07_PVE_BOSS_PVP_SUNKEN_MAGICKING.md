# FEAT_07 — Phase 5: Phụ Bản, Boss, PvP, Sunken City & Magic King (85 RPC)

- **Ngày hoàn thành:** 2026-12-16
- **Phạm vi:** Phase 5 trong [Master Plan 6 Phase](plans/2026-12-16_02_FULL_FEATURES_IMPLEMENTATION_PLAN.md)
- **Tổng số RPC chuyển sang logic thật:** **85 RPC** (`80` từ `onlinecompat/{combat_boss_instance,magicking_pvp}.go` + `5` từ `stub/handler.go`)
- **Migration DB mới:** [`supabase/migrations/20261216164650_feat_07_pve_boss_pvp_sunken_magicking.sql`](../supabase/migrations/20261216164650_feat_07_pve_boss_pvp_sunken_magicking.sql)
- **Log kiểm thử, build & audit:** [`logs/build_test_phase5_20261216.log`](../logs/build_test_phase5_20261216.log)
- **Memory notes liên quan:** [`docs/memory/pve-boss-pvp-sunken-magicking.md`](memory/pve-boss-pvp-sunken-magicking.md), [`docs/memory/online-rpc-compat.md`](memory/online-rpc-compat.md)

---

## 1. Tóm Tắt Thực Hiện

Phase 5 chuyển toàn bộ **85 RPC** thuộc 6 cụm **Combat / BloodBag / Buff / Stub (11)**, **World Boss (6)**, **Bloody Battle (4)**, **Phụ bản Dota / Trials / Cửu Tầng / HMT / Watch / DXD (15)**, **PVP Room / Cross PK / Cross Contention (36)** và **Sunken City / Magic King (13)** sang logic server-side có lưu bền vững PostgreSQL qua `8` bảng mới & `18` hàm Postgres (`SET search_path TO ''`, có `player.list_pvp_rankings_safe` chống SQLi), đồng thời nối nguồn cấp **F02 currencies** (`threePvpPnt`, `cbM`, `act`, `mcbeans`), đồng bộ trường `ep` túi máu khi đăng nhập (`auth/login_payload.go`), và xóa hẳn `onlinecompat/{combat_boss_instance,magicking_pvp}.go` cùng 5 stub trong `stub/handler.go`.

Tình trạng gói compat & stub sau Phase 5 (đếm thực tế):
- `internal/presentation/rtmp/handlers/onlinecompat/`: còn **186 RPC** trên 3 file (`maze_sth_task.go` `44`, `minigames.go` `52`, `events_lottery.go` `90`).
- `internal/presentation/rtmp/handlers/stub/handler.go`: còn **3 RPC** (`product`, `getDailyOnlineAct`, `getActivityInfo`).

---

## 2. Danh Sách 85 RPC Đã Chuyển Sang Logic Thật

### 2.1. Combat, Blood Bag, Buff & 5 Stub (`11` RPC)

| RPC | Package / Handler | Hành vi chính |
|---|---|---|
| `battleRoundReady` | `handlers/combat/phase5_combat.go` | Tiếp nhận tín hiệu sẵn sàng hiệp mới từ H5 client và ghi nhận chu kỳ round trên `battleService` |
| `battleEscaped` | `handlers/combat/phase5_combat.go` | Đánh dấu thoát trận (`SetPlayerFled`, xóa watcher, `ClearBattle`, đẩy `onSetCharState(1)`) |
| `autoBattleByRandom` | `handlers/combat/phase5_combat.go` | Quét người chơi rảnh cùng map/kênh trên `sceneManager` và khởi tạo trận `StartPVPBattle` + deadline |
| `bloodBagInfo` | `handlers/combat/phase5_combat.go` | Trả cấu hình H5 bắt buộc `{prices: {"3": 30, "7": 60, "30": 200}, maxDays: 365}` |
| `buyBloodBag` | `handlers/combat/phase5_combat.go` | Hỗ trợ đồng thời **H5 `{bt, days}`** (mốc expiry ms `>= 1e11` tối đa 365 ngày) và **AS3 `{bt, bn}`** (tích điểm), lưu `FeatureBloodBag`, cập nhật `UseBloodBag` & `"ep"` tại `chooseCharactor` |
| `coverLongBuff` | `handlers/buff/cover_long_buff.go` + `application/buff/cover.go` | Thay thế long buff trùng `CodeName`/`Kind`, đẩy `delBuff` + `onAddLongBuff` + làm mới chỉ số |
| `inInstanceMap` | `handlers/combat/phase5_stub_misc.go` *(stub)* | Trả `bool` kiểm tra map guild (`49`) hoặc `TBL_MAP.copyFlag == 3` |
| `ex`, `gg`, `gtg`, `uc` | `handlers/combat/phase5_stub_misc.go` *(stub)* | `gg` đổi điểm tài khoản (`account.Gold -> char.Gold` tỉ lệ `1:10`), `gtg` nhận quà `pendingGift`, `uc` đổi giftcode chống nhận trùng qua `player.redeem_gift_code` |

### 2.2. World Boss (`6` RPC) & Bloody Battle (`4` RPC)

| Nhóm | Package / File | RPC & Hợp đồng nổi bật |
|---|---|---|
| World Boss | `application/worldboss` + `handlers/worldboss` | `wbAutoBattle`, `wbBattleCheck` (`onBossHpChanged` + `onUpdateWbRank`), `wbLeaveMap` (về map `9`), `wbReliveNow` (`10` Gold), `wbStrongBattle` (`1`=2 Gold 100%, `2`=250k Silver theo tỷ lệ 100/85/65/45/25%, cấp buff `2435..2439`, cap 5), `takeWbAward` |
| Bloody Battle | `application/bloodybattle` + `handlers/bloodybattle` | `getBloodyBattleInfo` (`{state, rank, lastTime, curHp, lastCreNum}`), **`getBBPersonalScore`** (trả số scalar `float64` chuẩn AS3/H5), `bbLeaveScene`, `bbTransToSafe` (`2724, 2222`) |

### 2.3. Dota, Trials, Nine Floor, HMT/Adv, Watch & DXD (`15` RPC)

- **Dota (2):** `dotaGotoMap` (lv `>= 80`, map `78`, `onGetDotaData` + `onDataGetPanelData`), `dotaPlayerVSNPC`.
- **Trials (5 — đều trả `_result` cho H5 `net.call`):** `trialsStart`, `trialsOut`, `trialsAwardTake`, `trialsFirstKillAwardTake`, `trialsTimerAward` (`{num, life}`).
- **Nine Floor (2):** `attachThisFloorBoss` (lv `>= 130`), `getNineBossAward` (nhận nhanh `20` Gold hoặc miễn phí hằng ngày).
- **HMT/Adv (4):** `endHMTXLRoom`, `getHMTAward` (**lược bỏ hoàn toàn key `awd`** khỏi `onHMTXLSData` sau khi nhận để tắt nút), `enterAdvRoom` (trừ `level*2` Chiến tích), `onResetHMTProgress`.
- **Watch & DXD (2):** `startWatch` (ủy quyền `combatHandler.WatchBattle`), `dxdRegister` (nhận `accept=false` không trừ tiền, `accept=true` trừ `300,000` bạc).

### 2.4. PVP Room, Cross PK & Cross Contention (`36` RPC + F02 Currencies)

- **PVP Room (`13` RPC — `application/pk/{room_service,room_ranks}.go` + `handlers/pk/room.go`):** `initPVPRoom`, `createPVPRoom`, `leavePVPRoom`, `leftPVPGroup`, `addPVPGroup` (hỗ trợ pass int/string), `PVPKickByLeader`, `readyOrStartPVP` (**cấp `CurrencyThreePvpPoint` `threePvpPnt`**), `quickEnterRoom`, `updatePVPGroupLimit`, `updatePVPGroupPass`, `getLastPVPRank`, `getCrossBattleRank` (**truy vấn qua `player.list_pvp_rankings_safe` chống SQLi** + nguồn `CurrencyAchillesMedal` `cbM`), `applyReplayInfoByBid`.
- **Cross PK & Team Cross PK (`9` RPC — `application/crosspk/service.go` + `handlers/crosspk/handler.go`):** `crossPKLookReplay`, `crossPKMobai` (`3983`/`10g`/`100g` -> `3980..3982`), `crossPKMobaiGetScore`, `crossPKTransport`, `teamCrossPKEnroll`, `teamCrossPKGetAward` (**vừa trả `{flag}` vừa đẩy `onGetFinalAward`**, cấp `cbM`/`act`), `teamCrossPKGetBetData`, `teamCrossPKMemberAgree`, `teamCrossPKMobai` (`200k`/`10g`/`100g` -> `3980..3982`).
- **Cross Contention (`14` RPC — `application/crosspk/contention.go` + `handlers/crosspk/contention.go`):** `crossContentionFight` (hạn mức PVE `20`/PVP `25`, CD 10 phút, cấp `CurrencyGroupPvpMedal` `act`, **cấu trúc linked-list `members` `{head:{obj,cname,level,iconCode,next},tail:null,len}`**), `crossContentionGet{FirstOccupy,Score,Time}Award` (trả `{flag, data}` trực tiếp trên `_result`), `crossContentionGiveUp`, `crossContentionLookBattleInfo`, `crossContentionOpen{Point,Single}Panel`, `crossContentionShow*Award`, `minusMoneyForCrossContention` (`-1`: 200 Gold mua lượt, `-2`: 10 Gold xóa CD), `getCrossContentionFlag`, `getCrossContentionSingleState`.

### 2.5. Sunken City (`4` RPC) & Magic King (`9` RPC)

- **Sunken City (`application/sunken/service.go` + `handlers/sunken/handler.go`):** `sunkenGetData`, `sunkenEnter` (**trả `{f, e}`**, chuyển map `621`, đẩy `onSunkenState`), `sunkenLeave` (về map `67`, đẩy `onSunkenState(null)`), `sunkenTopAwardTake` (cấp `CurrencyMCBeans` `mcbeans` + vật phẩm `4753`).
- **Magic King (`application/magicking/{service,practice}.go` + `handlers/magicking/handler.go`):** `magicKingGetData` (multi-group H5 snapshot), `magicKingSaveFormation` (**giữ `fightPid` ở `pos=10` khi `swapped=true` hoặc `pos=15` khi `swapped=false`**), `magicKingEnroll`, `magicKingGetAward` (**bắt buộc đẩy `onMagicKingAward({flag:true})`**), `magicKingMobai`, `magicKingPractice` (`onMagicKingPracticeRound` + `onMagicKingPracticeEnd`), `magicKingPracticeQuit`, `magicKingReplay`, `magicKingTransport`.

---

## 3. DB Schema, Kiểm Chứng & Runtime

- **Migration:** `supabase/migrations/20261216164650_feat_07_pve_boss_pvp_sunken_magicking.sql` (`24,739` bytes, `DROP_COUNT=0`), gồm `8` bảng `player.*` (`world_boss_progress`, `bloody_battle_scores`, `pvp_rankings`, `cross_pk_teams`, `cross_contention_points`, `sunken_runs`, `magic_king_entries`, `gift_code_redemptions`) và `18` Postgres functions (`SET search_path TO ''`).
- `go vet ./...`: **PASS** (`VET_EXIT=0`).
- `go build -o bin/gameserver.exe ./cmd/gameserver`: **PASS** (`BUILD_EXIT=0`).
- `go test -p 4 -count=1 ./...` (gồm **9 bộ test Phase 5 mới** + toàn bộ package cũ + `onlinecompat`): **100% PASS** (`TEST_EXIT=0`), `85/85` RPC đã kiểm tra không trùng lặp.
- Kiểm tra quy chuẩn **39 file Go Phase 5**: **PASS** (`AUDIT_FILES=39 AUDIT_FAIL=0` — đều `<= 395` dòng, `0` inline comment sau `package`).
- Docker `mcgame-server`: Rebuild & khởi động sạch (`Up`, nạp `92` bảng / `179,810` bản ghi, RTMP `0.0.0.0:1935`, Admin HTTP `0.0.0.0:8080`, `0` lỗi startup).
