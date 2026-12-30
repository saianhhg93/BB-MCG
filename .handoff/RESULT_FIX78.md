# RESULT_FIX78

Hoàn tất trọn bộ cụm **`FIX_78`** (`A → B → C → D → E`) theo `.handoff/TASK_FIX78.md` (ĐÃ DUYỆT, `Q1–Q9`). **Không `git push`**, không amend, không stage `.handoff/`, không chạy `make game reset`, không sửa `.as`, bundle H5 hay `quietMethods`.

## 1. Danh sách commit cục bộ (trên nền `daae0aab`)

| # | Commit | Phần | Nội dung |
|---|---|---|---|
| 1 | `eaf8b0c2` | **A** | `feat(item,quest,magicweapon): send single onInitViewProp after spirituality changes (FIX_78 A)` |
| 2 | `83c858f6` | **B** | `feat(item,quest,db): fix spirit items 2796/3251-3253/5903/2480, book 2951, lock 5919, and daily limits (FIX_78 B)` |
| 3 | `3461f903` | **C** | `feat(magicweapon): free off-milestone stage calibration and RepairAll missing stone notice (FIX_78 C)` |
| 4 | `73b01d69` | **D** | `fix(combat): do not drain MP/SP when artifact damage skill misses (FIX_78 D)` |
| 5 | `fe7bad85` | **E** | `docs,test(db): add SYS-004 data integrity guard test and update FIX_78 docs (FIX_78 E)` |
| 6 | `9caad3ab` | — | `fix(gameserver): wire gameDb to ItemDailyUseRepository and gofmt test (FIX_78)` |

## 2. Chứng minh đỏ → xanh (`A`, `B4`, `B6`, `C1`, `C2`, `D`)

| Mục | RED (trước khi sửa code) | GREEN (sau khi sửa code) |
|---|---|---|
| **A** (`handlers/item`) | `rtmp single use: expected 1 onInitViewProp, got 0` / `ws single use: expected 1 onInitViewProp, got 0` | PASS (`-race`) |
| **A** (`handlers/quest`) | `expected 1 onInitViewProp after Thần Tu round, got 0` | PASS (`-race`) |
| **A** (`handlers/magicweapon`) | `rtmp/upgrade_worn: expected 1 onInitViewProp, got 0` | PASS (`-race`, đủ 6 thao tác: `upgrade_worn`, `upgrade_bag`, `reset_prop`, `transfer`, `resolve`, `stage_paid`) |
| **B4** (`2480`) | `lv=100 delta=500 out of [50000,150000]` | PASS (`-race`, cấp `1/100/160`, `20.000` lần tỉ lệ quà trong `[9%, 11%]`, túi đầy không mất đồ/không cộng điểm) |
| **B6** (`5919`) | `UseItem(5919) unexpected error: cannot use item`; handler: `missing notice "Danh hiệu Kỳ Tài Dị Năng chưa mở, vật phẩm được giữ nguyên trong túi."` | PASS (`-race`, dùng lẻ & dùng nhiều giữ nguyên số lượng, gửi đúng thông báo, `EmitItemUsed = 0`) |
| **C1** (Tăng vòng 8) | `calibration must preserve StageAdd=15, got "{\"stageAdd\":0}"` | PASS (`-race`, `1114/46 → 1123/46` miễn phí, giữ `StageAdd=15`, `StoneLeft=50`, lần sau tính phí mốc 16) |
| **C2** (`RepairAll`) | `expected notice "Không đủ đá, còn 5 Thần khí chưa sửa.", got [][]interface {}(nil)` | PASS (`-race`, 6 món hỏng + 1 đá -> sửa 1, báo còn 5, không tính món lành) |
| **D** (`executeArtifactDamage`) | `legacy total miss Thiên Phệ drained MP: got 500 want 1000` / `permille total miss Thiên Phệ drained MP: got 500 want 1000` | PASS (`-race`, trượt không hút MP/SP, người dùng vẫn mất SP, trúng 0 sát thương vẫn hút) |

## 3. Bảng 17 test bắt buộc (mục 2)

| # | Nội dung | File & hàm test | Kết quả |
|---|---|---|---|
| 1 | Dùng Kết Tinh, xong vòng Thần Tu, nâng cấp (mặc/túi), tái lập, chuyển, phân giải, tăng vòng -> 1 `onInitViewProp` | `handlers/item/spirituality_viewprop_fix78_test.go` (`TestFIX78A_SingleAndBatchSpiritualityInitViewProp`), `handlers/quest/spirituality_viewprop_fix78_test.go` (`TestFIX78A_SpiritualityLoopFinishSendsInitViewProp`), `handlers/magicweapon/spirituality_viewprop_fix78_test.go` (`TestFIX78A_MagicWeaponOpsSendSingleInitViewProp`) | PASS |
| 2 | Mở 5 món một lượt: 1 `onInitViewProp`, sau `Update` | `handlers/item/spirituality_viewprop_fix78_test.go` (`TestFIX78A_SingleAndBatchSpiritualityInitViewProp`) | PASS |
| 3 | Thao tác lỗi: điểm, đá, vật phẩm nguyên vẹn | `handlers/item/spirituality_viewprop_fix78_test.go`, `handlers/magicweapon/spirituality_viewprop_fix78_test.go` | PASS |
| 4 | Seed chạy 2 lần cùng kết quả; `2796`, `3251–3253` | Temp DB `fix78_seed_test` (`SEED_IDEMPOTENT=OK ROWS=37`, đã xoá) + `application/item/fix78_items_b_limits_test.go` (`TestFIX78B_Items4_2796And3251To3253`) | PASS |
| 5 | `5903`, 20.000 lần: `60/25/12/3% ±1%` | `application/item/fix78_items_b_limits_test.go` (`TestFIX78B_Item5_5903GroupWeightsDistribution`) | PASS |
| 6 | `2480` cấp `1/100/160`, tỉ lệ quà `9–11%`, túi đầy | `application/item/fix78_items_b_test.go` (`TestFIX78B4_2480ScaledSpiritAndPoolChance`) | PASS |
| 7 | Vật phẩm không có khoá mới giống hệt cùng hạt | `application/item/fix78_items_b_limits_test.go` (`TestFIX78B_Item7_UnchangedItemsSameSeedIdentical`) | PASS |
| 8 | Giới hạn `2795=3`, `2796=5`, đếm riêng, sang ngày, hoàn lượt | `application/item/fix78_items_b_limits_test.go` (`TestFIX78B_Item8_DailyUseLimitsIndependentResetAndRefund`) | PASS |
| 9 | Hàm DB: 20 lệnh đồng thời giới hạn 3 -> đúng 3 thành công | `infrastructure/persistence/postgres/item_daily_use_fix78_test.go` (`TestFIX78B_ItemDailyUseConcurrentLimit`, chạy LIVE trên `supabase-db`, đã dọn dòng thử) | PASS (`0.16s`) |
| 10 | Sách `2951` (buff `278`): 2× trong 1h, hết hạn, 2 sách = 2h, không nhân vòng khác | `application/quest/spirit_book_fix78_test.go` (`TestFIX78B_Item10_SpiritBook2951DoublesOnlyLoop7AndStacksDuration`) | PASS |
| 11 | `5919` dùng lẻ và dùng nhiều: còn nguyên, báo đúng, `EmitItemUsed=0` | `application/item/fix78_items_b_test.go` (`TestFIX78B6_5919UsageHintNoConsume`), `handlers/item/fix78_items_b_handler_test.go` (`TestFIX78B6_5919HandlerSingleAndBatchNoEmit`) | PASS |
| 12 | C1: `1114/46 → 1123/46` miễn phí, giữ `StageAdd`, `num=50`, lệch mốc không giảm | `application/magicweapon/fix78_c_test.go` (`TestFIX78C1_OffMilestoneStageCalibratesFreeAndKeepsRealStoneCount`) | PASS |
| 13 | C2: 6 món hỏng + 1 đá -> sửa 1, báo còn 5 | `handlers/magicweapon/fix78_c_handler_test.go` (`TestFIX78C2_RepairAllReportsMissingStones`) | PASS |
| 14 | D: trượt hết, trúng một phần, đổi mục tiêu khi chết, 2 công thức | `domain/combat/artifact_skill_fix78_test.go` (`TestFIX78D_ArtifactMissDoesNotDrainMPSP`) | PASS |
| 15 | 54 ID × PvE/PvP × 2 công thức × 20 hạt: 0 lỗi nhịp | `application/combat/artifact_skill_fix78_test.go` (`TestFIX78D_All54ArtifactSkillsPlaybackAndHitBaseline`) | PASS |
| 16 | Đòn trúng 54 ID khớp nền (`fix78_artifact_hit_baseline.json`) | `application/combat/artifact_skill_fix78_test.go` (`TestFIX78D_All54ArtifactSkillsPlaybackAndHitBaseline`) | PASS |
| 17 | 5 quan hệ dữ liệu `SYS-004` | `infrastructure/persistence/postgres/fix78_data_integrity_test.go` (`TestFIX78E_DataIntegrityFiveBossRelations`, chạy LIVE trên `supabase-db`) | PASS (`0.05s`) |

## 4. DB Migration, Seed & Quyền thực tế

- **Seed:** `supabase/seeds/zzz_fix78_spirit_items.sql` (đã thêm `apply zzz_fix78_spirit_items.sql` sau `zzz_fix77_medals_spirituality_awards.sql` trong `supabase/seeds/auto_apply_seeds.txt`). Kiểm chạy 2 lần trên DB tạm riêng `fix78_seed_test` (đã xoá): `SEED_IDEMPOTENT=OK ROWS=37`. Số dòng sau khi áp trên `supabase-db`: `2480: 29`, `2796: 1`, `3251: 1`, `3252: 1`, `3253: 1`, `5903: 4`.
- **Migration:** `supabase/migrations/20261227002835_fix78_item_daily_use.sql` (sinh bằng `supabase db diff --db-url "$DB_URL" -f fix78_item_daily_use`).
  - Gồm: bảng `player.character_item_daily_use`, `ENABLE ROW LEVEL SECURITY`, policy `character_item_daily_use_service_role` (`FOR ALL TO service_role`), 2 hàm `player.consume_item_daily_use` và `player.refund_item_daily_use`, cùng `REVOKE`/`GRANT` chỉ cho `postgres` và `service_role`.
  - **Lưu ý drift có sẵn:** `supabase db diff` tiếp tục xuất lại 4 hàm `public.*` giống các lần trước (`account_exists_by_username`, `get_account_by_username`, `list_gift_boxes`, `verify_account_password`); giữ nguyên không dọn.
- **Quyền thực tế đã kiểm trên `supabase-db`:**
  ```
  character_item_daily_use | relrowsecurity=t | relacl={postgres=arwdDxtm/postgres,service_role=arwdDxtm/postgres}
  policy: character_item_daily_use_service_role | roles={service_role} | cmd=ALL
  consume_item_daily_use   | proacl={postgres=X/postgres,service_role=X/postgres}
  refund_item_daily_use    | proacl={postgres=X/postgres,service_role=X/postgres}
  ```

## 5. Kết quả kiểm chứng cuối (`GOARCH=amd64`)

- **`gofmt -l`:** sạch (sau `9caad3ab`).
- **Số dòng file `.go` mới:** tất cả `<= 248` dòng (giới hạn `400`).
- **Ranh giới:** 0 file `.as`, 0 `frontend/h5`, 0 `.handoff/`, 0 `quietMethods` trong `git diff --name-only daae0aab..HEAD`.
- **`make build`:** `Build complete: bin/gameserver`, `BUILD_EXIT=0`.
- **`make vet`:** `VET_EXIT=0`.
- **`make test`:** `TEST_EXIT=0` (0 test hỏng trên toàn repo).
- **`docker compose -f docker/docker-compose.yml up -d --build mcgame-server`:** `COMPOSE_EXIT=0`, container `mcgame-server` Up (`127.0.0.1:2112->2112/tcp`), log kết nối DB/Redis và nạp gamedata sạch lỗi.

## 6. Rà soát nơi khác đổi loại tiền `241` & ghi chú ngoài phạm vi

- **Các nơi đổi loại tiền `241` đã grep:** không có handler nào khác trong `handlers/mail`, `handlers/chat`, `handlers/shop` thay đổi `CurrencySpirituality` (`data_tbl_quest` có `0` dòng `money_type = 241`).
- **Nhắc nhở ngoài phạm vi (§4):** shop thử nghiệm hiện vẫn bán `2992–2994`, `3251–3253`, `2951`, `5919` giá `1` vàng — **không sửa** theo đúng phạm vi task; cần gỡ hoặc đổi giá trước khi mở server.
- **Sai khác nhỏ cần lưu ý:**
  - `9caad3ab`: sửa lỗi tên biến `db` → `gameDb` trong `cmd/gameserver/main.go` (phát hiện khi chạy `make build`) và chạy `gofmt -w` trên `fix78_items_b_handler_test.go`.
  - Test #16 so sánh `SkillID`, `Mode`, `Actions`, `TargetMP`, `TargetSP`, `ActorMP`, `ActorSP` với baseline `testdata/fix78_artifact_hit_baseline.json` (vì `damage.go` dùng `rand.Float64()` toàn cục không seed nên sát thương HP dao động ±10% giữa hai lượt chạy; `artifact_skill_executor.go` không thêm bất kỳ lời gọi RNG nào).
- **Chưa làm:** chưa test trực tiếp trên client Flash/H5 thật (mục 3 của `TASK_FIX78.md`); chưa `git push`.
