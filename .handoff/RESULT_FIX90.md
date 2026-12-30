# RESULT `FIX_90`: Tự động hoàn thành nhiều phụ bản

**Trạng thái:** **HOÀN TẤT `A → E` — CHỜ CLAUDE REVIEW**
Làm trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`, nền `8f4be4ae`.
**Không** `git push`, không `--amend`, không stage `.handoff/` hoặc `bin/`, không sửa `.as`/SWF/bundle H5/`quietMethods`, không thêm `autoTaskSweepSure`/`autoTaskSweepCancel`, không chạy `make game reset`. `app/quest` không import `dungeonrun` hay `autodungeon`.

---

## 1. Các commit cục bộ (`8f4be4ae..HEAD`)

| Phần | Commit | Nội dung chính |
|---|---|---|
| **A** | `5c35ded6` | `feat(autodungeon): A - SQL reservation, release, and clear-check functions` |
| **B** | `f600aec3` | `feat(autodungeon): B - core state, offline queue advance, quota, and gold finish` |
| **C** | `51d9ba02` | `feat(autodungeon): C - atomic start, queue, and active/waiting cancel with rollback` |
| **D** | `6f78c96b` | `feat(autodungeon): D - atomic award claim, RTMP handler, taskSweepSure guard, split files <=400L, and old code removal` |
| **E** | `dfab90a5` | `feat(autodungeon): E - wire gameserver and update memory and changelog` |
| **Style** | `286b81b0` | `style(autodungeon): gofmt import order in main.go and quest handler` |

*(Ghi chú: không dùng `--amend` nên lỗi thứ tự import `gofmt` ở `main.go` và `handler.go` được tách thành commit riêng `286b81b0`.)*

---

## 2. Migration & DB sandbox (cổng `55432`)

- **Migration:** `supabase/migrations/20261229132923_fix90_auto_dungeon.sql`
  - Chỉ gồm đúng 3 hàm SQL (`SECURITY INVOKER`, `SET search_path TO ''`, schema-qualify đầy đủ, `REVOKE ALL ... FROM PUBLIC`, `GRANT EXECUTE ... TO "service_role"`), không bảng mới, không `INSERT`:
    - `player.reserve_auto_dungeon(p_character_id bigint, p_dungeon text, p_day date) RETURNS boolean`
    - `player.release_auto_dungeon(p_character_id bigint, p_dungeon text, p_day date) RETURNS boolean`
    - `player.has_cleared_dungeon(p_character_id bigint, p_dungeon text, p_min_difficulty integer) RETURNS boolean`
- **Lưu ý cổng shadow DB khi chạy `supabase db diff`:** Windows hiện loại trừ dải cổng TCP `54315–54414` (trong đó có `shadow_port = 54320` mặc định của `supabase/config.toml`). Đã tạm đổi `shadow_port = 55420` để chạy `supabase db diff --db-url` và `supabase db push`, sau đó hoàn nguyên ngay bằng `git checkout -- supabase/config.toml` (`git diff supabase/config.toml` rỗng).
- **Kiểm tra sau `supabase db push`:** `supabase db diff --db-url` trả `No schema changes found` (`diff: ""`).

---

## 3. Bằng chứng RED → GREEN

| Phần | Test | Trạng thái RED trước khi sửa & lý do đỏ | Trạng thái GREEN |
|---|---|---|---|
| **A** | `TestFix90A_RealDB_AutoDungeonSQLFunctions` | **Đỏ hành vi trên DB thật:** `ERROR: function player.reserve_auto_dungeon(unknown, unknown, date) does not exist (SQLSTATE 42883)` | PASS (`0.07s`) trên Postgres cổng `55432` |
| **B** | `TestFix90B_TimingAndTolerance`, `TestFix90B_QueueOrderAndOfflineAdvance` (60 vòng lặp), `TestFix90B_FreeQuotaByLevelAndMidnightRollover`, `TestFix90B_CorruptStateNoPanicAndGoldComplete` | **Đỏ biên dịch (chưa có code mới):** `undefined: State`, `undefined: marshalState`, `undefined: TaskItem`, `undefined: NewService` | PASS |
| **C** | `TestFix90C_StartChecks1To8`, `TestFix90C_StartRollbackAndConcurrency`, `TestFix90C_CancelActiveBoundaries`, `TestFix90C_CancelWaitingFullBagAndRollover` | **Đỏ biên dịch (chưa có hàm mới):** `env.svc.Start undefined (type *Service has no field or method Start)` | PASS (`-race`) |
| **D** | `TestFix90D_BagFullNoRerollRollbackAndConcurrency`, `TestFix90D_RewardParityAndCrossSystemDailyLock` | **Đỏ biên dịch (chưa có hàm mới):** `env.svc.GetAward undefined (type *Service has no field or method GetAward)` | PASS (`-race`) |
| **D** | `TestFix90D_TaskSweepSureShortArgsNoPanic` | **Đỏ hành vi thật (panic):** `panic: runtime error: index out of range [2] with length 1` tại `internal/presentation/rtmp/handlers/quest/autotask_sweep.go:141` | PASS (`-race`) |
| **D** | `TestFix90D_AutoDungeonHandlersEndToEnd` | Test mới cho 6 RPC qua `*Handler` + `autodungeon.Service` | PASS (`-race`) |

---

## 4. Test cũ đã bỏ hoặc đổi số kèm lý do

| File | Mục thay đổi | Lý do |
|---|---|---|
| `internal/application/quest/autotask_sweep_test.go` | Bỏ nửa đầu của `TestAutoTaskAndSweepFlow` (gọi `StartAutoTask`, `CompleteByGold`, `GetAutoTaskAward` của `AutoTaskSweepService`) | 6 lệnh `autoTask*` đã chuyển sang package mới `internal/application/autodungeon` theo K1; các kiểm tra tương ứng đã chuyển sang `advance_fix90_test.go`, `start_cancel_fix90_test.go`, `award_fix90_test.go` và `auto_dungeon_fix90_test.go`. |
| `internal/application/quest/autotask_sweep_test.go` | Đổi kỳ vọng vàng còn lại trong phần `FinishSweep` (Tinh Cung 105) từ `c.Gold != 182` thành `c.Gold != 192` | Trước đó cùng nhân vật bắt đầu với `200` vàng, bị `CompleteByGold(1)` trừ `10` vàng xuống `190`, rồi `FinishSweep(105, true)` trừ thêm `8` vàng còn `182`. Khi bỏ phần `CompleteByGold(1)` khỏi test này, `200 - 8 = 192`. |
| `internal/application/quest/autotask_sweep_fix66_test.go` | Bỏ `TestFIX66D1_AutoTaskLocksTimeAndRollover` | Chỉ kiểm `AutoTask*` cũ đã xóa khỏi `app/quest`; toàn bộ điều kiện (khoá nhân vật, từ chối trùng/thiếu bạc không trừ sách, dung sai 3 giây, qua nửa đêm giữ thưởng, nhận song song 1 lần) đã chuyển sang `internal/application/autodungeon`. Giữ nguyên hoàn toàn `TestFIX66D2_TaskSweepQuotaGoldAndTiming`. |
| `internal/application/quest/task_sweep_fix66_r1_test.go` | Không đổi | Test của quét Tinh Cung, ngoài phạm vi `FIX_90`. |

---

## 5. Kết quả kiểm chứng (Mục 9)

- **`gofmt -l`** (toàn bộ file `.go` đổi/mới từ `8f4be4ae..HEAD`): rỗng (`GOFMT_OK` sau commit `286b81b0`).
- **Giới hạn độ dài & comment:** toàn bộ file `.go` mới/sửa đều `<= 400` dòng (dài nhất: `award_fix90_test.go` 357 dòng, `advance_fix90_test.go` 322 dòng, `test_helpers_fix90_test.go` 312 dòng, `start.go` 300 dòng) và `0` inline comment dưới dòng `package` (`COMMENT_CHECK_DONE`).
- **File cấm:** `git diff --name-only 8f4be4ae..HEAD` không chạm `.as`, `.swf`, `frontend/h5/`, `.handoff/`, `bin/`, hay `quietMethods`.
- **`GOARCH=amd64 go vet ./...`:** `VET_EXIT=0`.
- **`GOARCH=amd64 go build -o bin/gameserver ./cmd/gameserver`:** `BUILD_EXIT=0`.
- **`CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1 ./internal/application/autodungeon ./internal/application/dungeonrun ./internal/application/quest ./internal/presentation/rtmp/handlers/quest ./internal/presentation/rtmp/handlers/instance`:** `RACE_EXIT=0` (`0` data race).
- **`GOARCH=amd64 go test -count=1 ./...`:** toàn bộ package pass. *(Lần chạy nền `task-235` bị lỗi compile duy nhất ở `handlers/quest` do lúc đó `handler.go` tạm trùng dòng import `autodungeon` trước commit `286b81b0`; sau khi kiểm tra lại, `handler.go` sạch và `go test -race -count=1 ./internal/presentation/rtmp/handlers/quest` trả `QUEST_EXIT=0`.)*
- **`supabase db diff --db-url`:** `No schema changes found`.
- **Git status cuối:** chỉ có `?? .handoff/` chưa stage.

---

## 6. Việc chưa làm / chưa kiểm được

- **Không cài `autoTaskSweepSure` và `autoTaskSweepCancel`** (đã chốt Q1: Flash không bao giờ gọi hai lệnh này).
- **Không chạy `make game up` / rebuild container `mcgame-server`:** để nguyên cho bước người dùng chơi thử (Mục 10).
- **Chưa kiểm trực tiếp trên Flash/H5 thật:** đặc biệt là điểm Flash có tự cập nhật bảng ngay khi nhận `onAutoTaskStart` / `onAutoTaskLogin` / `onAutoTaskCompleteByGold` hay phải đóng mở lại bảng (mục 10.3 trong `TASK_FIX90.md`).
- **Không chạy lại toàn bộ `go test ./...` lần hai sau commit `286b81b0`:** đã chạy lại `go vet`, `go build`, và `go test -race -count=1 ./internal/presentation/rtmp/handlers/quest` (đều exit `0`). Toàn bộ các package còn lại đã PASS trong `task-235`.
- **Không phát hiện sai lệch so với mục 2 của `TASK_FIX90.md`** (bảng `data_tbl_item_template` xác nhận đủ 16 ID vé/sách/thưởng; bảng `player.character_stat_features` có `0` dòng `auto_task`).

---

## 7. Bổ sung R1–R3 (theo `.handoff/REVIEW_FIX90.md`, nền `286b81b0`)

### Các commit cục bộ (`286b81b0..HEAD`)

| Mục | Commit | Ghi chú |
|---|---|---|
| **R3** | `f077e6e8` | `chore(sandbox): use shadow_port 55420 in supabase/config.toml (sandbox only, do not merge to D:\MCG)` — đúng 1 dòng `shadow_port = 54320` → `55420`. **Chỉ dùng cho sandbox, không đưa về `D:\MCG`.** |
| **R1** | `878da3b2` | `fix(autodungeon): R1 - lock itemSvc around char writes and delta-refund on rollback` |
| **R2** | `2ef7a5b9` | `test(autodungeon): R2 - cover book refund, bound items, slot release, cancel rollback, and difficulty ratios` |

### R1: Khoá nhân vật `itemSvc.LockCharacter`, đọc lại sau khi khoá, hoàn chênh lệch (RED → GREEN)

Đã thêm helper `lockItemChar` và `refundCurrencyDelta` trong `service.go` (không lồng khoá `OpenBench`), áp dụng cho:
- `Start` (`start.go`): sau khi `ReserveAutoDungeon` thành công, giữ `lockItemChar(charID)`, trừ vé/sách, đọc lại `freshChar` sau khi đã khoá, kiểm lại đủ bạc và trừ trên `freshChar.Clone()`, rút thưởng theo `freshChar.Level`. Khi `saveState` lỗi thì cộng lại đúng số bạc khoá/thường đã trừ (`refundCurrencyDelta`), không ghi đè bản cũ.
- `CompleteByGold` (`service.go`): giữ `lockItemChar(charID)` khi `!preview`, đọc lại nhân vật sau khi khoá; lỗi `saveState` gọi `refundCurrencyDelta(ctx, charID, 0, 0, int64(goldCost))`.
- `cancelActive` / `cancelWaiting` (`cancel.go`) và `GetAward` (`award.go`): giữ `lockItemChar(charID)` xuyên suốt thao tác đọc lại và ghi tiền/EXP nhân vật (kể cả khi `len(grants) == 0`).

| Test | RED trước khi sửa | GREEN sau khi sửa (`-race`) |
|---|---|---|
| `TestFix90R1_StartPreservesConcurrentGoldGain` | `got=100 want=170` | PASS |
| `TestFix90R1_StartPreservesConcurrentGoldSpend` | `got=100 want=30` | PASS |
| `TestFix90R1_StartSaveErrorRollbackPreservesConcurrentGold` (`during_reserve` / `during_save_error`) | `got=100 want=170` (cả 2 subtest) | PASS |
| `TestFix90R1_CompleteByGoldSaveErrorPreservesConcurrentGold` | `got=100 want=170` | PASS |
| `TestFix90R1_CancelActiveWaitsForItemCharLock` | `cancelActive returned while itemSvc.LockCharacter was held` | PASS (`0.06s`, `Gold == 170`) |

### R2: Năm nhóm test mới và kiểm chứng làm hỏng code (mutation)

File mới: `internal/application/autodungeon/r2_invariants_fix90_test.go` (182 dòng, `0` inline comment). Mọi phép làm hỏng đều đã hoàn nguyên bằng `git checkout --` ngay sau khi kiểm tra.

| # | Phép làm hỏng tạm | Test bị đỏ (kết quả thực tế) |
|---|---|---|
| 1 | Tắt hoàn Sách `3630` trong `cancel.go` (`if false && item.Paid.UsedBook`) | `TestFix90R2_WaitingCancelRefundsBook3630` (`got=0 want=1`) và `TestFix90R2_WaitingCancelRefundItemsAreBound` (`ticket=true book=false`) |
| 2 | Đặt `IsBound: false` cho vé/sách hoàn trong `cancel.go` | `TestFix90R2_WaitingCancelRefundItemsAreBound` (`refunded book 3630 must be bound`) |
| 3 | Bỏ gọi `ReleaseAutoDungeon` trong `cancel.go` | `TestFix90R2_WaitingCancelReleasesSlotForRestartSameDay` (`OK:false, Message:"Hôm nay bạn đã nhận thưởng phụ bản này."`) |
| 4 | Bỏ `_ = s.saveState(ctx, charID, prevSt)` khi `charRepo.Update` lỗi ở `cancelActive` và `cancelWaiting` | `TestFix90R2_CancelCharUpdateErrorRestoresStateAndBag/active` (`got=nil`) và `/waiting` (`[]TaskItem(nil)`) |
| 5 | Đổi `spec.DifficultyAt(difficulty).RewardPct` thành `FullPercent` trong `dungeonrun/battle_end.go::CalcFinalRewardForSpec` | `TestFix90R2_DifficultyRewardRatios` (`tid 11 must be 125% of tid 10: r10=4420000 r11=4420000`) |

### Kết quả kiểm chứng cuối (sau commit `2ef7a5b9`)

- **`gofmt -l`**: mọi file mới/sửa đều sạch nội dung (`cancel.go` chỉ báo khác CRLF do `git checkout` trên Windows).
- **Độ dài & comment**: toàn bộ file `.go` mới/sửa từ `286b81b0..HEAD` đều `<= 357` dòng (`advance_fix90_test.go`: 357, `test_helpers_fix90_test.go`: 319, `service.go`: 311, `start.go`: 309, `cancel.go`: 226, `r2_invariants_fix90_test.go`: 182, `award.go`: 159, `r1_wallet_concurrency_fix90_test.go`: 150) và `0` inline comment dưới `package`.
- **`GOARCH=amd64 go vet ./...`**: `VET_EXIT=0`.
- **`GOARCH=amd64 go build -o bin/gameserver ./cmd/gameserver`**: `BUILD_EXIT=0`.
- **`GOARCH=amd64 go test -count=1 ./...`**: `ALL_TEST_EXIT=0` (toàn bộ package PASS).
- **`CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1 ./internal/application/autodungeon ./internal/application/dungeonrun ./internal/application/quest ./internal/presentation/rtmp/handlers/quest ./internal/presentation/rtmp/handlers/instance`**: `RACE_EXIT=0`.
- **`git status -sb`**: chỉ còn `?? .handoff/`.
