# `FIX_28` — Đợt 2 (P1): Nâng Cấp `21` Hoạt Động & Hệ Thống Độc Lập (`ACTIVITIES_AUDIT.md`)

> **Ngày hoàn tất:** 2026-12-18  
> **Phạm vi:** Toàn bộ `21` mục P1 trong [`ACTIVITIES_AUDIT.md`](reports/ACTIVITIES_AUDIT.md) (`5` panel key/field mismatch + `10` nâng cấp hiển thị/gameplay + `6` hệ thống độc lập `#4, #5, #8, #9, #11, #12`).  
> **Build & Test Log:** [`logs/build_test_fix28_20261218.log`](../logs/build_test_fix28_20261218.log)  
> **SQL Seed Idempotent (`[~]` chờ capture migration CLI):** [`supabase/seeds/zzz_fix28_p1_activities.sql`](../supabase/seeds/zzz_fix28_p1_activities.sql)  
> **Rà soát `PRODUCTION_DESIGN.md`:** File `docs/PRODUCTION_DESIGN.md` không tồn tại trong repository; đã đối chiếu với `FEAT_10_PERFORMANCE_AND_STORAGE_OPTIMIZATION.md` và [`cache-write-behind.md`](memory/cache-write-behind.md):
> - `LoopBossSummon` (`Độc lập #12`) sử dụng `CharacterFeatureState` qua `statFeatureRepo` hiện có (JSON nhỏ gọn per-character), không tạo thêm bảng nóng mới.
> - `player.guild_war_ranks` chỉ truy vấn top `50` khi người chơi mở bảng xếp hạng Bang Hội Chiến qua SQL function `security invoker` `SET search_path TO ''`.
> - Scheduler `DXD` (`19:30/20:00` ICT) gắn trực tiếp vào `events.LifecycleScheduler` chu kỳ `30s` sẵn có, không sinh goroutine nền mới.
> - `PPVE` replay cache giới hạn cứng `ppveMaxCachedReplays = 500` FIFO có mutex an toàn chống rò RAM.

---

## 1. Hiện tượng

Qua đối chiếu [`ACTIVITIES_AUDIT.md`](reports/ACTIVITIES_AUDIT.md) với Flash client (`docs/client/*.as`) và H5 client (`frontend/h5/assets/main/index.*.js`), nhóm P1 ghi nhận `3` nhóm lỗi chính:

1. **P1.1 — Sai lệch key/field ở các panel sự kiện (`ID 42, 50, 53, 62, 69`):**
   - `ID 42` (`ReturnReward`): Thiếu đồng nhất state `"return"`, không ghi nhận `prevLastActive` lúc đăng nhập để xác định người chơi cũ offline `>= 7` ngày, thiếu đẩy `initReturnRewardConf` + `onGetReturnRewardInfo`.
   - `ID 50` (`WaWa`): `d1..d4["tid"]` dùng nhầm item type thay vì item template ID `4921..4924`, thiếu `UnixMilli()`, thiếu `tt: 2`, `InitPlayerWaWaData` đẩy sai callback `onUpdateWaWaData` 7 tham số.
   - `ID 53` (`ManJiuJian`): Đọc/ghi lệch key khỏi `st["manjiujian"]`; `BuyManJiuJianItem` bỏ qua coupon `cpStr` khiến giảm giá không hoạt động.
   - `ID 62` (`HappyFrontLine`): `InitHappyFrontLineData` đẩy thừa `onHappyFrontLineFresh(score)`, thiếu đủ `6` mode chơi, thiếu phát thưởng hoàn thành 5 hàng + 5 cột Bingo và giải đặc biệt `lltItem`.
   - `ID 69` (`MoJin`): `conf.luckybox` sai cấu trúc giá điểm `[100, 200, 300]`, thiếu trừ `interNum` ở `GetMoJinLuckyBox` và chưa cộng `RecordGoldSpend`.
2. **P1.2 — Hoạt động đang bật thiếu logic/hiển thị hoặc lệch route (`ID 0, 9, 15, 16, 17, 22, 25, 32, 34, 38, 41, 44, 55, 63, 75`):**
   - `ID 0` (`DailyAct`): `EventBus` ánh xạ nhầm task ID (`OnQuestFinished` ghi vào `3/5/6` thay vì phân loại `1..8, 17, 19, 20` từ `data_tbl_diary`), thiếu hook cho BossDaily (`37`), PPVE (`48`), Trials/NineFloor (`38`), Dota/DXD (`43`), PetArena (`46`), Maze (`36`), Minigame (`26`), Astrology (`9`), và `GetDailyPanelAwardState` trả cứng thay vì badge thật.
   - `ID 9` (`NewServerAct`): `GetStartingActList` trả Array thay vì Map `{"0": true..}`; `GetActAwardInfo` thiếu `fieldList` & rank thật từ Postgres + ngày mở server `server_open_date`.
   - `ID 15` (`WorldBoss`): `EndEvent`/`BattleCheck` chưa phát rương top 1/2/3/class, thiếu tuỳ chọn `worldboss_strict_window` trong `game_tuning`.
   - `ID 16` (`Answer`): `canQuest` đụng khi `len(args)==1 && questID==characterID`.
   - `ID 17` (`Đông Huyền`): Thiếu scheduler vòng đấu `19:30–20:30` ICT và `data_tbl_activity.id=17` chưa để `type=3, flag=1`.
   - `ID 22` (`3v3 Matchmaker`): `ReadyOrStartPVP` giả thắng thay vì ghép 2 phòng `Queued` vào trận `Combat` thật và kết toán điểm 3v3.
   - `ID 32` (`TeamCrossPK`): `ClaimTeamAward` cho nhận dù chưa đăng ký/thi đấu; thiếu bet/award RPC và mời đồng đội `onTeamCrossPKAskMember`.
   - `ID 34` (`CrossContention`): Thiếu chiến đấu thực & log trận ở `FightContentionPoint`, thiếu `getCrossContentionServerState` / `getCrossContentionMyState`.
   - `ID 38` (`STH`): `CanEnterTreasureHunt` không đẩy `onSTHShowPanel`.
   - `ID 41 & 55` (`Hula` & `TripleTown`): Thiếu `tripleTownNpcBattle`, `tripleTownNpcSwap`, `hulaAskBattle`, `hulaChangeColor`, `hulaNpcAward`.
   - `ID 44` (`Dota`): `dotaGetPanelData`/`dotaGetRankAward` còn kẹt ở `bloodybattle` thay vì `instance/handler.go` và chưa phát thưởng win/loss/rank.
   - `ID 63` (`ASI`): `ASISignIn` / `ASIReSignIn` chưa đối chiếu `dayIdx` với `asiDateList` ICT.
   - `ID 75` (`Pet PVE`): `ChallengeNextFloor` không sinh trận đánh từng hiệp & cache cho `replayPetPVEFight` (và không cộng `MaxHP`/`Attack` cho pet thiếu `CreatureData`).
   - `ID 16, 22, 25, 32, 34, 38, 41, 44, 55, 79` bị ẩn (`type != 0` hoặc `flag=0`) trong `data_tbl_activity`.
3. **P1.3 — 6 Hệ thống độc lập P1 (`#4, #5, #8, #9, #11, #12`):**
   - `#4` (`JXHD`): `GetJXHDList` không lọc theo `enable=true`; `GetJXHDAward` thiếu cặp `"i"` / `"ii"` cho Flash & H5.
   - `#5` (`Feast`): `IsFeastActiveAt` chỉ đọc ngày dương cố định năm cũ, gãy khi sang 2026+ và thiếu lịch âm Việt Nam UTC+7.
   - `#8` (`Guild War`): `GetGuildWarRank` trả mock Map thay vì Array `[]map[string]interface{}` (H5 gọi `B.map` văng lỗi!).
   - `#9` (`Marriage`): `GetCoupleRank` thiếu `maleName`/`femaleName`; thiếu `changeRing` đồng thuận 2 vợ chồng & menu NPC `852` (Nguyệt Lão), `1281` (Quản Lý Lễ Đường), `1282` (Dịch Chuyển).
   - `#11` (`Achievement`): `progression.go` đảo sai `req.Type` (`OnLogin`/`OnLevelUp` đụng `2034`/`6070`/`1017..1022`, `OnBattleEnded` dùng `12`/`17` thay vì `20,25,26,42`, thiếu `OnItemUsed` `type=9`), `rewards.go` thiếu `case 5` thưởng EXP, và `data_tbl_achievement` còn sót dòng `is_award IN (1,2)` chưa backfill `reward_type`.
   - `#12` (`Quest Loop`): `LoopBossSummon` chỉ giữ trên RAM và bị xóa khi disconnect ở `cmd/gameserver/main.go`.

---

## 2. Nguyên nhân gốc rễ

1. **Key state & payload cũ phân mảnh giữa starter stub và domain mới:** Nhiều panel Phase 6 lưu/đọc khác nhánh trong JSON state (`FeatureEventsPhase6C`) hoặc gửi nhầm callback push trong RPC Responder.
2. **Thiếu chuẩn hóa giao thức Flash/H5 khi tổng hợp dữ liệu:** Như `getGuildWarRank` trả object map thay vì mảng cho H5 `B.map()`, `GetStartingActList` trả slice thay vì map, `GetJXHDAward` thiếu một trong hai key `"i"`/`"ii"`.
3. **Domain rules & persistence chưa khép kín:** Lịch âm/lịch sự kiện hardcode năm; thành tựu viết `req.Type` không đối chiếu `data_tbl_achievement_require.sql`; `LoopBossSummon` thiếu persist ở `statfeature` và bị dọn sai lúc disconnect; NPC lễ đường/hôn nhân chưa gắn `npc_click`/`npc_script`; PPVE simulator gặp `CreatureData == nil` làm `RecalculateStats()` tính ra `Attack=0, MaxHP=20`.

---

## 3. Giải pháp đã triển khai

### Nhóm P1.1 — Sửa Key/Field Mismatch (`ID 42, 50, 53, 62, 69`)
- **ID 42 (`Return Reward`):** Hợp nhất `st["return"]` (`returner`/`inviter`), lưu `prevLastActive` lúc login (`>= 7d` đánh dấu `isReturner`), đẩy `initReturnRewardConf` + 2 payload `onGetReturnRewardInfo` và kiểm tra ngưỡng nhận quà.
- **ID 50 (`WaWa`):** Chuẩn hóa `d1..d4["tid"]` (`4921..4924`), `t = UnixMilli()`, `tt: 2`, trừ lượt miễn phí `fr` trước vàng, bỏ push thừa `onUpdateWaWaData` trong `InitPlayerWaWaData`.
- **ID 53 (`ManJiuJian`):** Hợp nhất `st["manjiujian"]`, triển khai áp/trừ coupon `cpStr` tối đa `min(p_k, sum(cp*qty))*10` trong `BuyManJiuJianItem`, giữ `ft > 0` ở quay thưởng.
- **ID 62 (`HappyFrontLine`):** Tách sang `internal/application/phase6events/happy_frontline.go`, hợp nhất `st["happyFrontLine"]`, hỗ trợ đủ `6` mode (ngẫu nhiên, trúng chính xác, lẻ, chẵn, làm mới bảng `CZHappyFrontLineNum`, đổi giải đặc biệt `onHappyFrontLineFresh`), phát thưởng 5 hàng + 5 cột Bingo + giải 25 ô `lltItem`.
- **ID 69 (`MoJin`):** Hợp nhất `st["mojin"]`, chuẩn hóa `conf.luckybox` `[100, 200, 300]`, trừ `interNum` khi mở rương `GetMoJinLuckyBox`, cộng Gold thật khi đổi chip và bổ sung `RecordGoldSpend`.

### Nhóm P1.2 — Hoạt động đang bật (`ID 0, 9, 15, 16, 17, 22, 25, 32, 34, 38, 41, 44, 55, 63, 75`)
- **ID 0 (`DailyAct`):** Sửa ánh xạ `EventBus` trong `daily_act_events.go` (phân loại quest theo `Name`/`FinishNPC`, quái `"30"/"31"`, bỏ `"3"/"5"/"6"` sai), sửa tick `"33"` theo delta 30 phút, gắn `DailyTaskRecorder` nil-safe vào `boss_daily`, `ppve_panel`, `instance`, `petarena`, `maze`, `minigame`, `astrology`; tính badge thật cho `GetDailyPanelAwardState`.
- **ID 9 (`NewServerAct`):** `GetStartingActList` trả Map `{"0": true..}`; `GetActAwardInfo`/`TakeActRankAward`/`TakeSectionAward` đọc `server_open_date`, `RankingProvider`, `DailyActivityProvider`, `UnixMilli()` và cửa sổ `7` ngày.
- **ID 15 (`WorldBoss`):** Thêm `SetStrictWindowProvider` (`game_tuning.worldboss_strict_window`), `SetItemGranter`, `BuildAwardItems` (rương top 1/2/3/class/tham gia), dứt điểm `bossHP=0` trong `BattleCheck` -> `EndEvent` + đẩy `onUpdateWbResult`.
- **ID 16, 17, 38, 41, 55:** Sửa `canQuest` (`handlers/quest/manager.go`); thêm `DXDLifecycle` (`19:30–20:30` ICT) gắn vào `LifecycleScheduler`; `CanEnterTreasureHunt` đẩy `onSTHShowPanel`; hoàn thiện `tripleTownNpcBattle`/`tripleTownNpcSwap`/`hulaAskBattle`/`hulaChangeColor`/`hulaNpcAward` trong `minigame`.
- **ID 22 (`3v3 Matchmaker`):** Nâng `MaxParticipants = 20`, thêm `StartTeamPVPBattle` (`combat/pvp.go`), `room_matchmaker.go` ghép 2 phòng `Queued` và kết toán ELO/tokens qua `OnTeamPVPBattleEnd` + `onUPP`.
- **ID 32 & 34 (`TeamCrossPK` & `CrossContention`):** Thêm `crosspk/team_bet.go`, chặn `ClaimTeamAward` khi chưa thi đấu, nối mời đội `onTeamCrossPKAskMember`; `FightContentionPoint` so sánh lực chiến + ghi `battleLogs`, đăng ký `getCrossContentionServerState` / `getCrossContentionMyState`.
- **ID 44 (`Dota`):** Chuyển `dotaGetPanelData`/`dotaGetRankAward` từ `bloodybattle` về `handlers/instance/dota.go`, thêm `dotaGetWinAward`/`dotaGetLossAward` & sinh thực thể `npcsA/B`, `towersA/B`, `centersA/B`.
- **ID 63 (`ASI`):** Kiểm tra `asiDateList = ["0919".."0924"]` ICT và reset `yearKey` trong `ASISignIn`/`ASIReSignIn`.
- **ID 75 (`Pet PVE`):** Thêm `internal/application/pet/ppve_replay.go` mô phỏng từng hiệp với `BattleSimulator` & cache 500 replay phục vụ `replayPetPVEFight`, bổ sung chỉ số mặc định khi `CreatureData` rỗng và chỉ lên tầng khi `Won == true`.

### Nhóm P1.3 — 6 Hệ thống độc lập (`#4, #5, #8, #9, #11, #12`) & Wire/Seed
- **`#4` (`JXHD`):** `GetJXHDList` lọc theo `startedActSvc` (`enable=true`), `GetJXHDAward` trả đầy đủ `"i"` và `"ii"` (`"t": 29`).
- **`#5` (`Feast`):** `internal/gamedata/models/feast_lunar.go` (`SolarToLunarICT`) tính lịch âm Việt Nam UTC+7 & ngày thứ trong tuần động (`IDs 2,3,4,6,11,14,15,21..24,26,27,30,32`), vẫn ưu tiên `new|...` nếu GM override.
- **`#8` (`Guild War`):** Tạo `domain/guild/war_rank.go`, `postgres/guild_war_repository.go`, bảng `player.guild_war_ranks` + functions `player.list_guild_war_ranks`/`record_guild_war_result`; `GetGuildWarRank` trả **Array** `[]map[string]interface{}`.
- **`#9` (`Marriage`):** Thêm `maleName`/`femaleName` vào `GetCoupleRank`; tạo `application/marriage/wedding_hall.go` (`UpgradeRingWithCost`, `StartRingCeremony`, `ConfirmChangeRing`), đăng ký `changeRing` phát `onBeginWeddingFly` khi 2 vợ chồng xác nhận, thêm `handlers/npc/marriage.go` xử lý NPC `852`, `1281`, `1282`.
- **`#11` (`Achievement`):** Sửa `progression.go` (`OnLogin` ICT daily counter `type=8`, `OnLevelUp` lọc `{1001..1004}`, `OnQuestFinished` `1/16`, `OnBattleEnded` `20/25/26/42`, thêm `OnItemUsed` `type=9`), thêm `case 5` EXP trong `rewards.go`, backfill đủ `51/51` dòng `is_award IN (1,2)` trong DB.
- **`#12` (`Quest Loop`):** Thêm `FeatureLoopBossSummon`, persist `LoopBossSummon` vào `statfeature` trong `loop_boss.go`, dọn tại `completeLoopChildQuest`/`CancelLoop`, và bỏ lệnh xóa khi disconnect ở `cmd/gameserver/main.go`.
- **WS & Seed:** Cập nhật `11` RPC notify-only vào `ws_notify_rpcs.go`; áp dụng `supabase/seeds/zzz_fix28_p1_activities.sql` idempotent 2 lần không lỗi.

---

## 4. Cách kiểm tra (Flash & H5 + Quality Gate)

| Hạng mục kiểm tra | Lệnh / Phương pháp | Kết quả |
|---|---|---|
| Kiểm tra comment Go | `git diff --unified=0 -- "*.go"` | **0 inline comment mới** |
| `go vet` & Build | `go vet ./...` & `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` | **exit 0** |
| Full Regression Test | `GOARCH=amd64 go test -p 4 -count=1 ./...` (gồm `onlinecompat/handler_test.go`, `ws_notify_rpcs_fix28_test.go`, 7 bộ test mới `*_fix28_test.go`) | **100% PASS** toàn bộ repository |
| Race Detector | `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên toàn bộ `37` package đã chạm (`TestPPVE_ChallengePowerAndDailyCap` PASS `20/20`) | **`0` data race** |
| DB Seed Idempotency | Chạy 2 lần liên tiếp `zzz_fix28_p1_activities.sql` qua `docker exec -i supabase-db psql -v ON_ERROR_STOP=1` + kiểm tra `data_tbl_achievement` `is_award IN (1,2)` | `51/51` dòng có `reward_type > 0`, `0` lỗi |
| Docker Live Container | `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` + `docker logs --tail 60 mcgame-server` | `Up`, `92` bảng / `179,782` bản ghi, `0` panic / duplicate RPC |
| Tương thích Flash vs H5 | Flash nhận `onSceneEnter`, cặp `"i"/"ii"` trong `getJXHDAward`, Map `getStartingActList`; H5 WS giữ `_result` cho toàn bộ Responder RPC và nhận mảng JSON `getGuildWarRank` (`B.map` an toàn) | Xác minh qua unit tests & contract check |
