# RESULT `FIX_102 R2`: Sào Huyệt Cương Thi

**Nhánh:** `sandbox/fix85`
**Commit cục bộ:** `6461751b` (`fix(fix102): R2 guard nil run on errNoChange, ignore ErrRunNotFound in tick, fix M7 ticket expiry and gofmt`)
**Nền:** `e5d40aa7`. **Chưa** `git push`, **chưa** deploy.

## 1. Bốn việc đã thực hiện

1. **Test chứng minh R2 (`internal/presentation/rtmp/handlers/npc/fix102_r2_test.go`):** chép từ `.handoff/REVIEW_FIX102_R1_proof_test.go.txt`.
   - **Trước khi sửa:** panic tại `internal/application/zombielair/play.go:43`:
     ```
     --- FAIL: TestFix102R2_RunClosedDuringQuietCheckDoesNotPanic (0.01s)
     panic: runtime error: invalid memory address or nil pointer dereference
     mcgame-server/internal/application/zombielair.(*Service).mutate(...)
         D:/MCG/MCG-Copy/internal/application/zombielair/play.go:43 +0xd1
     ```
   - **Sau khi sửa:** `--- PASS: TestFix102R2_RunClosedDuringQuietCheckDoesNotPanic (0.00s)`.
2. **Sửa R2-1:**
   - `internal/application/zombielair/play.go` (`mutate`): trong nhánh `errors.Is(fail, errNoChange)`, kiểm `if err != nil { return nil, err }` và `if run == nil { return nil, dungeonrun.ErrRunNotFound }` trước khi đọc `LairOf(&run.Progress)`.
   - `internal/presentation/rtmp/handlers/zombielair/tick.go` (`Tick`): bỏ qua `dungeonrun.ErrRunNotFound` từ `ExpireFloor` và `WarnFloor`, không ghi log `Error`.
3. **Sửa T1 (`internal/presentation/rtmp/handlers/npc/fix102_r1_missing_b_test.go`):**
   - Trong `TestFix102R1_M7_Level49TicketErrorRefundAndBoundTicket`, cấp vé `3902` còn hạn (`ft.now.Add(24*time.Hour)`), kiểm đúng thông báo `"Cần đạt cấp 50"` và kiểm vé `3902` còn nguyên (`== 1`).
   - **Kiểm tra đột biến T1:** tạm tắt `if char.Level < MinLevel` trong `Service.Enter` (`internal/application/zombielair/service.go`) →
     ```
     mutation_exit=1
     fix102_r1_missing_b_test.go:58: level 49 must not enter lair
     --- FAIL: TestFix102R1_M7_Level49TicketErrorRefundAndBoundTicket (0.00s)
     ```
     Hoàn nguyên xong → `ok mcgame-server/internal/presentation/rtmp/handlers/npc 0.076s`.
4. **Sửa T2 (`gofmt`):** đã chạy `gofmt -w` trên toàn bộ file `FIX_102` (sửa `fix102_r1_missing_a_test.go`).

## 2. Kết quả kiểm tra thực tế

- `gofmt -l` trên toàn bộ file `FIX_102`: `(clean)`
- `go vet ./...`: `vet_exit=0`
- `go build -o bin/gameserver ./cmd/gameserver`: `build_exit=0`
- `go test ./...`: **exit 0** (toàn bộ gói có test đều `ok`)
- `CGO_ENABLED=1 go test -race` các gói đã chạm: **exit 0**
  ```
  ok  	mcgame-server/internal/application/zombielair	1.554s
  ?   	mcgame-server/internal/presentation/rtmp/handlers/zombielair	[no test files]
  ok  	mcgame-server/internal/presentation/rtmp/handlers/instance	(cached)
  ok  	mcgame-server/internal/presentation/rtmp/handlers/npc	14.787s
  ok  	mcgame-server/internal/application/quest	(cached)
  ok  	mcgame-server/internal/presentation/rtmp/handlers/quest	(cached)
  ok  	mcgame-server/internal/application/shop	(cached)
  ```

## 3. Tài liệu & trạng thái kho
- Đã cập nhật `docs/memory/zombie-lair.md` và `docs/CHANGELOG_FIXES.md`.
- `git status --short`: chỉ còn `?? .handoff/`.
- Chưa deploy (`make game up`), chưa `git push`, chưa chơi thử client.
