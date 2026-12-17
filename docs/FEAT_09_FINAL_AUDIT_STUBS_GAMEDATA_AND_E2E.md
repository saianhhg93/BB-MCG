# FEAT_09 — Kiểm Toán Toàn Diện Stub, Bảo Mật, `data_tbl_*`, Asset H5 & E2E `-race` (Giai Đoạn 3–6)

- **Ngày hoàn thành:** 2026-12-17
- **Phạm vi:** Giai đoạn 3, 4, 5, 6 sau hoàn tất lộ trình 6 Phase (`FEAT_03` -> `FEAT_08C` = **415 RPC**)
- **Log kiểm chứng tổng hợp:** [`logs/final_audit_phase5_6_20261216.log`](../logs/final_audit_phase5_6_20261216.log)
- **Seed & Test mới:** [`supabase/seeds/zz_phase6_default_gm_announcements.sql`](../supabase/seeds/zz_phase6_default_gm_announcements.sql), [`supabase/seeds/zz_phase6_default_boss_loot.sql`](../supabase/seeds/zz_phase6_default_boss_loot.sql), [`internal/infrastructure/rtmp/dispatcher_phase6_ratelimit_test.go`](../internal/infrastructure/rtmp/dispatcher_phase6_ratelimit_test.go), [`internal/application/phase6events/audit_e2e_test.go`](../internal/application/phase6events/audit_e2e_test.go)

---

## 1. Giai Đoạn 3 — Rà Soát Stub Hạ Tầng, Rate Limit & Bảo Mật Đầu Vào

- **Trạng thái `onlinecompat` & `stub`:** Đều đạt **`0` RPC còn lại** (`TestOnlineCompatAndStubEmpty` & `TestNoDuplicateRPCRegistrationsAcrossHandlers` PASS).
- **Thông báo DB (`getRepeatSysMsg`, `getHeadline`):**
  - Mở rộng `internal/infrastructure/config/store/{types,store}.go` đọc trực tiếp `repeat_sys_msgs` và `headline` từ `public.gm_settings` (kèm fallback sang `announcement_banner`), seed mặc định tại `supabase/seeds/zz_phase6_default_gm_announcements.sql`.
  - Nối `AnnouncementProvider` vào `handlers/chat/{handler,moderation}.go` (`cmd/gameserver/main.go`) và kiểm thử qua `TestRepeatSysMsgAndHeadlineProvider` PASS.
- **Anti-addiction & Xác minh (`submitAddict`, `verifyAuthentication`):** Xác nhận lưu bền vững xuống `player.gm_reports` (`kind='addict'`, `'captcha'`) qua `handlers/character/phase4_actions.go`.
- **RTMP Rate Limiting (`internal/infrastructure/rtmp/dispatcher.go`):** Bổ sung cooldown chống spam cho **22 RPC nhạy cảm/tần suất cao** thuộc Phase 1–6 (`sendMail`, `takeMailAttachment`, `buyAuction`, `bidAuction`, `sellAuction`, `voiceMsgUpload`, `sendGiftTo`, `proposalToSomeOne`, `flopCard`, `flopDelBoss`, `takeFlopRankAward`, `fLotteryByClient`, `lotteryByClient`, `luckDrawByClient`, `playWaWaGame`, `exchangeWaWaItem`, `playAnniTurnTable`, `playManJiuJianTurnTableAll`, `playMonthWelfareTurnTableAll`, `mazeOpenBoxBatch`, `diabetesMoveBox`, `XCDSMoveBox`); kiểm thử thực tế qua `TestPhase1To6RateLimitsEnforced` PASS.
- **Ownership & Overflow:** Toàn bộ service/handler Phase 1–6 lấy `charID` từ `ctx.Connection.GetCharacterID()` và chặn số âm/vượt trần lượt & số lượng vật phẩm.

---

## 2. Giai Đoạn 4 — Đối Chiếu 3 Chiều `data_tbl_*` & Tài Nguyên Frontend / H5

- **Đối chiếu 3 chiều (`docs/database/INDEX.md` vs PostgreSQL `data.*` vs `gamedata.Cache`):**
  - `docs/database/INDEX.md`: `133` bảng Flash gốc.
  - PostgreSQL `data.*`: **`99` bảng** (`96` bảng `data_tbl_*` + `3` bảng phụ `daily_act_award_rewards`, `daily_signin_lucky_tiers`, `daily_signin_rewards`). **`37` bảng** còn lại trong `133` là bảng runtime rỗng phía client được ánh xạ sang schema `player.*` (`mails`, `auctions`, `character_quests`, `character_fairies`, v.v.).
  - `gamedata.Cache`: nạp **`92` bảng** (`179,810` bản ghi); `4` bảng `data_tbl_*` còn lại (`data_tbl_activity`, `data_tbl_boss_loot`, `data_tbl_schedule_boss`, `data_tbl_stat_feature`) được nạp trực tiếp bởi service/repository chuyên biệt (`StartedActivityService`, `bossloot.Service`, `scheduleboss`, `statfeature`).
- **Bổ sung seed `data_tbl_boss_loot`:** Bảng gốc rỗng (`0` dòng) được nạp mặc định `30` dòng (`10` boss `schedule_boss` × `3` vật phẩm xác minh tồn tại trong `data_tbl_item_template`) qua `supabase/seeds/zz_phase6_default_boss_loot.sql` → `mcgame-server` khởi động ghi nhận `boss loot loaded {"entry_count": 30, "boss_count": 10}`.
- **Toàn vẹn tham chiếu SQL (`0` orphan):**
  - `orphan_item_award = 0`, `orphan_shop_item = 0`, `orphan_quest_award_item = 0`, `orphan_feast_item = 0`, `phase56_items_missing = 0` (`16/16` item đặc thù Phase 5–6 đều có trong `data_tbl_item_template`).
- **Tài nguyên Frontend & tương thích H5 (`JSON.parse`):**
  - `frontend/s/res/` chứa `9,673` file asset dạng content-hash MD5; `0` lỗi cấu trúc trả về `{}` / `JSON.parse()` trên các handler Phase 1–6.

---

## 3. Giai Đoạn 5 — E2E, Relogin Persistence, Mock-Clock Reset, `-race` & Dashboard Reload

- **E2E, Relogin Persistence & Mock-Clock Reset (`TestReloginPersistenceMockClockResetsAndE2EChain`):**
  - Xác minh trạng thái qua nhiều phiên dịch vụ (`FeatureEventsPhase6C`, `FeatureFlopPass`, `FeatureMinigame`), dịch chuyển đồng hồ giả lập qua mốc `2026-12-31 23:59` → `2027-01-01 00:01`, kiểm chứng reset đúng lượt ngày (`GetLoginAward`, `TakeFeastGift`, `GetDuiduipengGameInfo`), reset tháng (`GainMonthlyWelfare`), và chuỗi E2E `BuyManagePlan` → `TakeManagePlanAward` → `FlopCard` cập nhật chuẩn `Gold`, `MoneyBind`, `Experience`.
- **Docker Linux `go test -race` (`golang:1.26-alpine`, `CGO_ENABLED=1`):**
  - Chạy qua **17 package trọng yếu** (`mail`, `auction`, `guild`, `wing`, `magicking`, `sunken`, `pk`, `crosspk`, `maze`, `sth`, `minigame`, `floppass`, `phase6events`, `lotto`, `social`, `marriage`, `voice`) → **`RACE_EXIT=0` (`0` data race)**.
- **Hot-Reload & Sandbox:**
  - `POST http://127.0.0.1:3000/api/game-editor/reload`: **`200 OK`** (`tablesLoaded: 92`, `totalRecords: 179810`, `configReloaded: true`).
  - `scripts/rollback_test_mode.ps1`: kiểm tra cú pháp **`0` lỗi** (`ROLLBACK_SYNTAX_ERRS=0`), **giữ nguyên chế độ Test Sandbox** (1 tỷ Vàng + Shop Vàng) phục vụ kiểm thử in-game.
- **Build & Test toàn cục:** `VET_EXIT=0`, `BUILD_EXIT=0`, `TEST_EXIT=0`, `DOCKER_EXIT=0`.
