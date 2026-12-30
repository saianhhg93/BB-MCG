# RESULT_FIX77

Thực thi trọn bộ `.handoff/TASK_FIX77.md` (ĐÃ DUYỆT, `C1–C7`, `C7 = a`, `T1–T6`). **Không `git push`**, không đưa `.handoff/` vào commit, không sửa `.as`, bundle H5 hay `quietMethods`.

## 1. Danh sách 7 commit cục bộ (đúng thứ tự mục 10)

| # | Commit | Nội dung |
|---|---|---|
| 1 | `cfdb37cc` | `feat(db,currency): add expBattle currency, FIX_77 DB functions, and medal/spirituality seed (FIX_77)` |
| 2 | `20ac10c5` | `feat(quest): implement loop rewards, daily reset, 200-round fee, and milestone table (FIX_77 A)` |
| 3 | `abab12b0` | `feat(quest): persist callboard state, add bounty rewards, daily retake, and lm limits (FIX_77 B)` |
| 4 | `1d7336e3` | `feat(quest): award Tri An expBattle and enable rt=10 expBattle accept fees (FIX_77 C3-C4)` |
| 5 | `fe391975` | `feat(activity,item): stop normal monster daily act farming, classify quests by type, and enable vitality items (FIX_77 D3-D2-D4)` |
| 6 | `569e1f0e` | `feat(activity,quest): enable rt=13 daily vitality quest fees with atomic spend and refund (FIX_77 D1)` |
| 7 | `30d7f4ad` | `docs: document FIX_77 loop rewards, callboard, expBattle, and daily act changes` |

*(Lưu ý lịch sử repo: giữa `4e867b57` và `cfdb37cc` có commit `17233594` của `FIX_76` đã có sẵn trên `main`; diff của riêng `FIX_77` là `17233594..30d7f4ad`.)*

## 2. DB Migration & Seed

- **Migration:** `supabase/migrations/20261226164012_fix77_daily_act_spend_and_quest_count.sql` (sinh bằng `supabase db diff`).
  - Gồm 3 hàm mới trong `player.*`: `player.spend_character_daily_act`, `player.refund_character_daily_act`, `player.count_quest_completions_since`.
  - **Lưu ý drift có sẵn:** `supabase db diff` đồng thời xuất lại 4 hàm `public.*` đã tồn tại sẵn trong DB compose từ các seed trước (`account_exists_by_username`, `get_account_by_username`, `list_gift_boxes`, `verify_account_password`). Giữ nguyên output của `supabase db diff` theo quy trình trong `CLAUDE.md`.
  - **Smoke test SQL trong transaction rollback:** `spend_40=(t,60)`, `spend_70_fail=(f,60)`, `spend_neg_fail=(f,0)`, `refund_20=80`, `refund_clamp=100`, `task_counts={"2":3,"spent":0}`.
- **Seed:** `supabase/seeds/zzz_fix77_medals_spirituality_awards.sql` (đã thêm vào `supabase/seeds/auto_apply_seeds.txt` theo `T5`).
  - `C7 = a` (`type 35, award_id = 241`): `2336 = 400000`, `2795 = 20000`, `2992 = 20000`, `2993 = 50000`, `2994 = 100000`.
  - Huy Chương (`type 35, award_id = 242`): `1084 = 10`, `1083 = 50`, `1085 = 100`, `1453 = 500`, `1086 = 1000`.
  - Khảo Quan: `1673 -> 1453`, `1674 -> 1086`.
  - Đã thử áp **2 lần liên tiếp (idempotent)** trên DB tạm riêng `fix77_seed_test` (đã xoá sau khi kiểm), và áp vào DB compose cục bộ (chỉ bảng dữ liệu tĩnh `data.*`, không chạy `make game reset`, không sửa dữ liệu người chơi thật).

## 3. Lỗi sản xuất phát hiện & đã sửa

- **`CachedQuestRepository.Update`:** `NewPlayerCache` luôn khởi tạo `ColdLoader != nil`; khi `redisClient == nil`, `ColdLoader.GetQuests` đọc từ DB nhưng `SaveQuests` là no-op, khiến `CachedQuestRepository.Update` bỏ qua `r.delegate.Update` khi `data != nil` và để lại dòng cũ trong DB. Đã sửa bằng cách gọi `data.CancelDeletedQuest(progress.ID)` ở cả `Save`/`Update` và đẩy xuống `r.delegate.Update` khi `r.cache.coldLoader != nil && r.cache.coldLoader.redisClient == nil`.

## 4. Ánh xạ 22 test bắt buộc (mục 8)

| Phần | Mục test | Hàm test | Kết quả |
|---|---|---|---|
| A | #1 | `internal/application/quest/loop_rewards_fix77_test.go` — `TestFIX77A_RewardTableNumbers` | PASS |
| A | #2 | `internal/application/quest/expbattle_fix77_test.go` — `TestFIX77C3_TriAnTenRoundsExpBattleAndChests` | PASS |
| A | #3–#7 | `internal/application/quest/loop_rewards_fix77_test.go` — `TestFIX77A_TriAnPetTrainSpiritualityAndRollback` | PASS |
| B | #8–#12 | `internal/application/quest/callboard_fix77_test.go` — `TestFIX77B_CallBoardPersistRefreshColorsAndRewards` | PASS |
| B | #13–#14 | `internal/application/quest/callboard_fix77_test.go` — `TestFIX77B_CachedQuestMidnightRetakeAndLmLimit` | PASS |
| C | #15 | `internal/domain/character/currency_expbattle_fix77_test.go` — `TestFIX77_ExpBattleAndSpiritualityCurrencies` | PASS |
| C | #16, #17 | `internal/application/quest/expbattle_fix77_test.go` — `TestFIX77C4_Rt10FeesNoExploitAnd1102Closed` | PASS |
| C | #18 | `internal/application/instance/service_test.go` (cập nhật sang `ExpBattle`, `Chivalry` không đổi) | PASS |
| D | #19 | `internal/application/activity/daily_act_spend_fix77_test.go` — `TestFIX77D1_SpendVitalityKeepsAwardTierAndOmitsSpent` & `internal/application/quest/vitality_fee_fix77_test.go` — `TestFIX77D1_VitalityFeeMidnightRefundAndMaterialLevels` | PASS |
| D | #20 | `internal/application/activity/daily_act_fix77_test.go` — `TestFIX77D3_NormalMonsterKillGivesZeroAndEventHookWorks` | PASS |
| D | #21 | `internal/application/activity/daily_act_fix77_test.go` — `TestFIX77D2_ClassifyQuestDiaryTaskTable` | PASS |
| D4 | Vật phẩm `214`/`5374` | `internal/application/item/daily_act_items_fix77_test.go` — `TestFIX77D4_VitalityItems214And5374` | PASS |
| C/V2 | #22 | `internal/presentation/rtmp/handlers/item/medals_spirituality_fix77_test.go` — `TestFIX77_MedalsAndSpiritualityUseItem` | PASS |

## 5. Các test cũ đã sửa (không xoá)

1. `internal/application/instance/service_test.go` — `EnterHMTAdvRoom` & `EnterAdvRoom` đổi sang trừ `ExpBattle` thay vì `Chivalry`.
2. `internal/application/quest/loop_milestone_fix22_test.go` — bỏ cộng thưởng `(round-1)%10/10` cũ theo luật A mới.
3. `internal/application/quest/complete_rewards_fix66_test.go` — cập nhật theo bảng thưởng vòng mới.
4. `internal/application/quest/complete_r1_fix66_test.go` — đặt RNG cố định `func(int) int { return 99 }` để tránh vật phẩm rơi ngẫu nhiên Trị An (`41`/`42`) chiếm ô túi vừa giải phóng trong test kiểm chỗ rương mốc.
5. `internal/application/quest/loop_service_test.go` — cập nhật `cooldown_blocks_until_refresh_elapses` sang `daily_reset_and_refresh_cooldown` cho vòng ngày `lid=4`.
6. `internal/application/quest/accept_fee_fix66_test.go` — bổ sung `Update`/`Delete` trên `feeTestQuestRepo`; cập nhật `2465`, `5193` sang trừ `ExpBattle` (`rt=10`) và `2771` sang `rt=13`.
7. `internal/application/activity/daily_act_service_test.go` — cập nhật theo `OnMonsterKilled` trả `nil` và bổ sung stub `SpendActivity`/`RefundActivity`.

## 6. Các quà chưa phát (theo mục A4 & C3)

- Quà "vòng 30" của Bang Hội (vòng hiện chỉ có 15).
- *Thuộc Tính Lông Vũ* ở vòng 50.
- Thần khí chính cao cấp và *Ấn Chương Huy Nguyệt* của Trừ Ma.
- Chiến tích từ PvP, *Bảo Vệ Vô Ưu*, *Xà Thần Hydra* (chưa có nguồn số lượng / cơ chế chống cày).

## 7. Kết quả kiểm chứng thực tế (`GOARCH=amd64`)

- **`gofmt -l`** (toàn bộ file `.go` thay đổi trong `17233594..30d7f4ad`): sạch (0 file lệch).
- **Kích thước file mới:** tất cả `<= 350` dòng (cao nhất `callboard_fix77_test.go`: `350` dòng, `callboard_service.go`: `334` dòng). `internal/application/quest/service.go`: **`1380` dòng** (giảm từ `1692`).
- **Kiểm tra ranh giới:** 0 file `.as`, 0 `frontend/h5`, 0 `.handoff/`, 0 `quietMethods` trong `git diff --name-only 17233594..HEAD`.
- **`go vet ./...`:** `VET_EXIT=0`.
- **`go test -p 4 -count=1 ./...`:** `TEST_EXIT=0` (toàn bộ repo xanh).
- **`CGO_ENABLED=1 go test -race -count=1` (16 gói đã sửa/liên quan):** `RACE_EXIT=0` (0 race).
  - `internal/domain/character` `1.475s`, `internal/domain/dailyact` `[no test files]`, `internal/domain/statfeature` `[no test files]`
  - `internal/application/activity` `1.695s`, `events` `1.343s`, `instance` `1.578s`, `item` `32.913s`, `medal` `1.351s`, `pet` `27.702s`, `quest` `1.658s`
  - `internal/infrastructure/cache` `1.494s`, `internal/infrastructure/persistence/postgres` `1.667s`
  - `internal/presentation/rtmp/handlers/auth` `5.637s`, `instance` `1.336s`, `item` `21.359s`, `quest` `1.553s`
- **`make build`:** `Build complete: bin/gameserver`, `MAKE_BUILD_EXIT=0`.
- **Chưa làm:** chưa thao tác trên client Flash/H5 thật (chờ nghiệm thu và test mục 9 trong game); chưa `git push`.
