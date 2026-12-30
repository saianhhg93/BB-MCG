# RESULT `FIX_103` R1: 8 test giữ luật Thiên Sứ Hạ Phàm

**Nhánh:** `sandbox/fix85` tại `D:\MCG\MCG-Copy`  
**Nền:** `86e7be65` (`FIX_103` code đã duyệt trong `.handoff/REVIEW_FIX103.md`)  
**Commit cục bộ:** `c2eafd25` — `test(fix103): R1 add 8 rule-guard tests and mutation-verify each`  
**Phạm vi:** chỉ thêm 3 file test và 1 dòng `docs/CHANGELOG_FIXES.md`; **không** sửa code chạy thật (`git diff` trên 4 file sản xuất rỗng sau khi hoàn nguyên từng đột biến), không sửa test cũ, không `git push`, không stage `.handoff/`.

## 1. File test mới (file-level comment only, dưới 400 dòng)

| File | Số dòng | Mục R1 |
|---|---|---|
| `internal/application/angel/angel_fix103_r1_test.go` | 151 | 2, 7, 8 |
| `internal/application/quest/angel_r1_fix103_test.go` | 193 | 1 (bộ đếm giả **không** có `GetDailyUse`), 3, 4 |
| `internal/presentation/rtmp/handlers/angel/angel_fix103_r1_test.go` | 121 | 5, 6 |

## 2. Kết quả kiểm tra đột biến (10/10 bắt đỏ, đã hoàn nguyên)

| Mục | Đột biến tạm thời | Câu báo lỗi thật (RED) | Trạng thái sau hoàn nguyên |
|---|---|---|---|
| **1a** | `angel/service.go`: `if !allowed {` → `if false && !allowed {` | `angel_r1_fix103_test.go:106: accept MUST be rejected when ConsumeDailyUse returns false` | PASS |
| **1b** | `angel/service.go`: bỏ dòng ghi nhớ `s.usedByChar[charID] = dailyUsageEntry{dayKey: dayKey, used: DailyLimit}` | `angel_r1_fix103_test.go:120: next wild victory on same day must NOT create an offer after DailyLimit was cached` | PASS |
| **2** | `angel/service.go`: `if now.Before(existing.ExpiresAt) {` → `if false && now.Before(existing.ExpiresAt) {` | `angel_fix103_r1_test.go:58: valid offer must stay 9012 even when next roll would pick another quest, got {CharID:1 QuestID:9000 ExpiresAt:2026-12-30 12:11:00 +0700 ICT} (true)` | PASS |
| **3** | `quest/angel_quest.go`: bỏ `if active != nil { return nil, ... }` | `angel_r1_fix103_test.go:152: accepting 9000 while type-12 quest 9013 is active must be rejected` | PASS |
| **4** | `angel/service.go`: bỏ `s.restoreOfferIfAbsent(charID, offer, now)` khi `ConsumeDailyUse` lỗi | `angel_r1_fix103_test.go:180: DB error in ConsumeDailyUse must preserve offer 9013, got {CharID:0 QuestID:0 ExpiresAt:0001-01-01 00:00:00 +0000 UTC} (false)` | PASS |
| **5** | `handlers/angel/handler.go`: bỏ nhánh `if h.inBattle(charID, ctx.Connection) { ... return true }` trong `Script` | `angel_fix103_r1_test.go:80: accepting during active battle must NOT succeed` | PASS |
| **6** | `angel/service.go`: `if err != nil || hasActive {` → `if false && (err != nil || hasActive) {` trong `TakePendingOffer` | `angel_fix103_r1_test.go:119: menu must NOT be sent when player already has an active type-12 quest, got [{method:onList args:[104 Thiên Sứ Eva Ta là Thiên Sứ Eva! [map[func:angel_accept_9012 label:Nhận lời chúc phúc] map[func:angel_decline label:Để lúc khác]]]}]` | PASS |
| **7a** | `angel/service.go`: `s.roll(EncounterRateDenom) >= rate` → `> rate` | `angel_fix103_r1_test.go:86: default 2% rate must NOT trigger when roll returns 2` | PASS |
| **7b** | `angel/service.go`: `if !now.Before(offer.ExpiresAt)` → `if now.After(offer.ExpiresAt)` | `angel_fix103_r1_test.go:110: offer must expire at exactly 10m00s` | PASS |
| **8** | `angel/pool.go`: `int(tpl.Type) != predef.QuestTypeAngel` → `(false && int(tpl.Type) != predef.QuestTypeAngel)` | `angel_fix103_r1_test.go:139: non-type-12 quests with sub_type 12-1 must never enter pool, got 7777` | PASS |

Ghi chú: không phát hiện lỗi thật nào trong code chạy thật — cả 8 test đều xanh ngay trên code gốc `86e7be65`. Kiểm tra `git diff -- internal/application/angel/service.go internal/application/angel/pool.go internal/application/quest/angel_quest.go internal/presentation/rtmp/handlers/angel/handler.go` trả rỗng (`DIFF_EXIT=0`).

## 3. Output kiểm tra thật (`GOARCH=amd64`)

- `gofmt -l internal/application/angel/angel_fix103_r1_test.go internal/application/quest/angel_r1_fix103_test.go internal/presentation/rtmp/handlers/angel/angel_fix103_r1_test.go`: rỗng (0 file lệch định dạng).
- `go vet ./...`: `VET_EXIT=0`
- `go test ./...`: `TEST_ALL_EXIT=0`
- `CGO_ENABLED=1 go test -race`:
  ```text
  ok  mcgame-server/internal/application/angel 1.518s
  ok  mcgame-server/internal/application/quest 2.000s
  ok  mcgame-server/internal/presentation/rtmp/handlers/angel 1.311s
  RACE_EXIT=0
  ```
- `git status --short`:
  ```text
  ?? .handoff/
  ```
