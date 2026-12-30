# RESULT `FIX_103`: Thiên Sứ Hạ Phàm (nhiệm vụ kỳ ngộ)

**Nhánh:** `sandbox/fix85` tại `D:\MCG\MCG-Copy`  
**Nền:** `6461751b` (`FIX_102` R2 đã duyệt trong `.handoff/REVIEW_FIX102_R2.md`)  
**Trạng thái:** Hoàn tất 4 phần A, B, C, D cục bộ. Chưa `git push`, chưa `make game up`, chưa chơi thử.

## 1. Mã commit từng phần

| Phần | Commit | Nội dung |
|---|---|---|
| A | `59b7d5c7` | `feat(fix103): part A angel blessing encounter, Eva menu and shared accept callbacks` |
| B | `a71773be` | `feat(fix103): part B angel quest offer gate, daily limit and repeatability` |
| C | `2e678f06` | `feat(fix103): part C angel quest dynamic rewards, moneyBind and full rollback` |
| D | `86e7be65` | `docs(fix103): angel blessing memory doc, knowledge base link and changelog` |

## 2. Kết quả test 🔴 trước khi sửa

### Phần A (compile-red vì package/API mới chưa tồn tại)
- `internal/application/angel`:
  - `undefined: NewPool`, `undefined: SubTypeNormal`, `undefined: SubTypeMedium`, `undefined: SubTypeHigh`, `undefined: PickTier`, `undefined: NewService`, `undefined: Deps`
- `internal/application/combat`:
  - Lần đầu gặp vòng lặp import trong file test (`combat -> postgres -> asura -> combat`), đã đổi sang mock cục bộ `noopBattleRepo`/`noopBattleLogRepo`.
- `internal/presentation/rtmp/handlers/angel`:
  - `mcgame-server/internal/application/angel: no non-test Go files`
- Sau khi triển khai: `TestFIX103A_LevelBracketsAndTierBoundaries`, `TestFIX103A_EncounterRateAndTestEnvValidation`, `TestFIX103A_PartyRollsIndependentlyAndKeepsValidOffer`, `TestFIX103A_ActiveQuestAndDailyLimitSkipRoll`, `TestFIX103A_RollAngelOnlyOnWildVictory`, `TestFIX103A_MenuOnlyAfterBattleClearsAndDeclineKeepsTurn` đều xanh.

### Phần B (compile-red trước khi thêm `SetAngelQuestGate`)
- `internal/application/quest`:
  - `angel_accept_fix103_test.go:240:6: svc.SetAngelQuestGate undefined`
- `internal/presentation/rtmp/handlers/quest`:
  - `angel_gate_fix103_test.go:89:11: questSvc.SetAngelQuestGate undefined`
- Sau khi triển khai (và chỉnh lại kỳ vọng mã quest ở test theo `Roll=0` ra bậc `12-1` tức `9012`/`9013` thay vì `9000` thuộc `12-3`): `TestFIX103B_OfferGateRejectsNoOfferMismatchAndExpired`, `TestFIX103B_ConcurrentAcceptDailyLimitRollbackAndAbandon`, `TestFIX103B_RepeatableType12QuestStartsFromZero`, `TestFIX103B_TakeQuestAndTakeBuildQuestBlockType12WithoutOffer` đều xanh.

### Phần C (assertion-red thật trên code cũ)
- `TestFIX103C_TierRewardsLevelsAndMoneyBindOverride`: `lv=20 qid=9012 exp: got -1, want 57375`
- `TestFIX103C_LevelUpBetweenAcceptAndCompleteAndRegularRegression`: `level-up turn-in must pay lv120 EXP=994500, got -1`
- `TestFIX103C_BagFullAndSaveErrorRollbackPreserveStonesAndPet`: `full bag must reject with MsgBagFull, got <nil>`
- `TestFIX103C_ConcurrentCompletePaysOnce`: `concurrent CompleteQuest must pay once: ok=1 moneyBind=0 want=21350`
- Sau khi triển khai: toàn bộ `TestFIX103C_*` trong `internal/application/quest` và `internal/presentation/rtmp/handlers/npc` (kể cả `TestFIX103C_FourRequirementTypesEndToEnd` đi trọn 4 kiểu yêu cầu và `TestFIX103C_NPC272_280_304_TurnInDialogsAndShopFallback`) đều xanh.

## 3. Kết quả kiểm tra thật (GOARCH=amd64)

- `gofmt -l` (toàn bộ file tạo/sửa trong FIX_103): rỗng (0 file lệch định dạng).
- `go vet ./...`: `VET_EXIT=0`
- `go test ./...`: `TEST_ALL_EXIT=0`
- `CGO_ENABLED=1 go test -race`:
  ```text
  ok  mcgame-server/internal/application/angel 1.785s
  ok  mcgame-server/internal/application/combat 29.377s
  ok  mcgame-server/internal/application/combat/effectmap 1.402s
  ok  mcgame-server/internal/application/quest 2.344s
  ok  mcgame-server/internal/presentation/rtmp/handlers/angel 1.461s
  ok  mcgame-server/internal/presentation/rtmp/handlers/combat 2.216s
  ok  mcgame-server/internal/presentation/rtmp/handlers/npc 17.306s
  ok  mcgame-server/internal/presentation/rtmp/handlers/quest 1.512s
  RACE_EXIT=0
  ```
- `go build -o bin/gameserver ./cmd/gameserver`: `BUILD_EXIT=0`

## 4. Điểm khác TASK / quyết định kỹ thuật

1. **Đọc lượt ngày không trừ (`ConsumeDailyUse` khoá `-9000`):** `postgres.ItemDailyUseRepository` hiện chỉ có `ConsumeDailyUse` và `RefundDailyUse`, không có hàm Postgres đọc lượt đã dùng (và `TASK_FIX103` cấm migration/SQL nối chuỗi trong Go). Do đó `internal/application/angel/service.go` định nghĩa interface tuỳ chọn `DailyUseReader` (`GetDailyUse`) kết hợp bộ đếm trong bộ nhớ `usedByChar`, và vẫn kiểm nguyên tử bằng `ConsumeDailyUse` lúc bấm nhận. Khi khởi động lại server mà DB chưa hỗ trợ đọc trước, người chơi đã hết 3 lượt vẫn bị chặn chính xác khi bấm nhận (và báo hết lượt).
2. **Tách `internal/application/quest/rule_errors.go`:** di chuyển nguyên vẹn `QuestRuleError`, `QuestRollbackError`, `ExtractRollbackLedger`, `wrapRollbackErr`, `RuleErrorMessage` ra khỏi `accept_fee.go` để giữ `accept_fee.go` ở mức 350 dòng (`<= 400`).
3. **Số dòng file mới/chính:** `balance_m53.go` (82), `pool.go` (139), `angel/service.go` (367), `angel_encounter.go` (52), `handlers/angel/handler.go` (129), `handlers/npc/angel.go` (10), `accept_callbacks.go` (62), `rule_errors.go` (68), `angel_quest.go` (107), `accept_fee.go` (350), `complete_quest.go` (252), `complete_rewards.go` (254), `angel_rewards_fix103_test.go` (340), `fix103_angel_e2e_test.go` (368). Tất cả đều `<= 400` dòng và không có comment trong thân code Go.
4. **Cây làm việc:** `git status --short` chỉ còn `?? .handoff/` (đã giữ nguyên không stage `.handoff/`).

## 5. Điều chưa chắc & chờ chơi thử

- Chưa thử với client Flash và H5 thật:
  - Menu `onList` (NPC `104`, *Thiên Sứ Eva*) có hiện đúng sau khi màn hình trận đóng không.
  - Chân dung NPC `104` trên hộp thoại có hiển thị đẹp không.
  - Treo máy tự đánh có bị menu `onList` làm đứng không.
  - Mục `[Kỳ Ngộ]` trong bảng nhiệm vụ có hiển thị đúng và đầy đủ khi `award_exp_re = -1` trong template không.
- Đã thêm `ANGEL_TEST_RATE=${ANGEL_TEST_RATE:-}` vào `docker/docker-compose.yml`; có thể đặt `ANGEL_TEST_RATE=100` khi chơi thử rồi bỏ trước khi mở thật.
