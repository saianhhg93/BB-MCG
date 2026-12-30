# Result `FIX_79_R2`

Hoàn thành lượt sửa **`FIX_79_R2`** (`S1`, `S2` + ghi chú khóa rollback §3) trên nền commit `4e4968a2` (`FIX_79_R1`).

## 1. Commit cục bộ

- **Commit:** `0424776b` — `fix(stagerun,auth,instance): flush pending rewards before login payload and coalesce ledger changes (FIX_79_R2)`
- **Phạm vi:** `11 files changed, 571 insertions(+), 11 deletions(-)`
- **Ràng buộc đã giữ:**
  - Không `--amend`, không `git push`.
  - Không đổi DB hay seed.
  - Không sửa `.as`, `frontend/h5/`, hay `quietMethods`.
  - Không stage `.handoff/` hoặc `bin/` (`git status -s` chỉ còn `?? .handoff/`).

## 2. Chi tiết sửa lỗi & Bằng chứng RED → GREEN

### S1. Quà chờ trả lúc đăng nhập không hiện trong túi
- **Nguyên nhân:** `ChooseCharacter` gửi `onChooseCharactor` (chụp trường `i`) trước khi gọi `stageLoginHook` xả quà chờ; client H5/Flash bỏ qua `onAddCharactorSlot` tới trong lúc vào game.
- **Cách sửa:**
  - Thêm `stagePreLoginHook` / `SetStagePreLoginHook` trong `internal/presentation/rtmp/handlers/auth/handler.go`.
  - Gọi `stagePreLoginHook` ngay **trước** `sendOnChooseCharactorCallback` trong `internal/presentation/rtmp/handlers/auth/login.go`.
  - Tách `FlushStagePendingOnLogin` (chỉ xả quà Hành Lang & Kiếp Nạn, ghi log cảnh báo nếu lỗi, không chặn đăng nhập, không gửi callback túi thừa) ra khỏi `HandleStageLogin` trong `internal/presentation/rtmp/handlers/instance/stage_playend.go`. Giữ nguyên phần Thí Luyện (chạy tiếp/đưa về thành) trong `HandleStageLogin` sau `onChooseCharactor`.
  - Nối `authHandler.SetStagePreLoginHook(instanceHandler.FlushStagePendingOnLogin)` trong `cmd/gameserver/main.go`.
- **RED trên `4e4968a2`:**
  - `TestFIX79R2_S1_ChooseCharacterFlushesPendingBeforeOnChooseCharactor`:
    `stage_login_fix79_r2_test.go:248: onChooseCharactor.i = map[], want 4926:1 and 3627:10`
- **GREEN trên `0424776b`:**
  - `TestFIX79R2_S1_ChooseCharacterFlushesPendingBeforeOnChooseCharactor`: **PASS** (`onChooseCharactor.i` chứa đủ `4926×1`, `3627×10`; 0 `onAddCharactorSlot`, 0 `onUpChaSlotStackNum`).
  - `TestFIX79R2_S1_PreLoginFlushErrorDoesNotBlockLogin`: **PASS** (lỗi DB khi xả quà chờ không chặn đăng nhập, `onChooseCharactor` vẫn được gửi).
  - `TestFIX79R2_S1_TrialsResumeStillRunsAfterOnChooseCharactor`: **PASS** (`onChooseCharactor` chạy trước `onUpdateTrialsLifeAndTime`).

### S2. Trả nhiều gói quà chờ cùng loại thì số lượng hiển thị sai
- **Nguyên nhân:** `mergeLedgerChanges` (`internal/application/stagerun/pending.go`) nối trực tiếp hai slice `Stacks` và `Added` mà không gộp theo ID món, khiến gói thứ 2 phát `onUpChaSlotStackNum` trước rồi mới `onAddCharactorSlot` với số lượng cũ (`10` thay vì `20`).
- **Cách sửa:**
  - Cập nhật `mergeLedgerChanges` theo đúng cách `Ledger.noteStack`: mỗi phần tử `src.Stacks` nếu trùng ID trong `dst.Added` thì cập nhật trực tiếp (hoặc xoá nếu `Deleted`/số lượng `<= 0`), nếu trùng ID trong `dst.Stacks` thì thay bằng bản mới nhất; mỗi phần tử `src.Added` nếu trùng ID thì thay thế thay vì nối thêm; luôn `Clone()` item.
- **RED trên `4e4968a2`:**
  - `TestFIX79R2_S2_FlushPendingMergesTwoSameTemplateBundles`:
    `pending_fix79_r2_test.go:39: Added[0] = tid=3627 stack=10, want tid=3627 stack=20`
  - `TestFIX79R2_S2_FlushPendingDeduplicatesExistingStackAcrossTwoBundles`:
    `pending_fix79_r2_test.go:86: expected 1 Stacks change, got 2`
- **GREEN trên `0424776b`:**
  - `TestFIX79R2_S2_FlushPendingMergesTwoSameTemplateBundles`: **PASS** (1 món trong `Added` với `tid=3627`, `stackNum=20`, `Stacks` rỗng, DB có 1 món `stack=20`).
  - `TestFIX79R2_S2_FlushPendingDeduplicatesExistingStackAcrossTwoBundles`: **PASS** (`Added` rỗng, đúng 1 `Stacks` với `stack=25`).
  - `TestFIX79R2_S2_SendStageFlushResultTwoBundlesEmitsSingleAddWithTotal20` (`rtmp/utils`): **PASS** (1 `onAddCharactorSlot` với `tid=3627`, `stackNum=20`, 0 `onUpChaSlotStackNum`).

### §3 Ghi chú nhỏ (không chặn)
- Bọc `s.stateStore.Save` trong `s.stateStore.WithLock(e.charID, ...)` tại vòng lặp rollback của `EnterTrialsFloor` (`internal/application/instance/trials_run.go`).

## 3. File đã sửa / thêm & Số dòng

| File | Số dòng |
|---|---:|
| `internal/application/stagerun/pending.go` | 233 |
| `internal/application/stagerun/pending_fix79_r2_test.go` | 92 |
| `internal/application/instance/trials_run.go` | 331 |
| `internal/presentation/rtmp/handlers/auth/handler.go` | 297 |
| `internal/presentation/rtmp/handlers/auth/login.go` | 168 |
| `internal/presentation/rtmp/handlers/auth/stage_login_fix79_r2_test.go` | 298 |
| `internal/presentation/rtmp/handlers/instance/stage_playend.go` | 145 |
| `internal/presentation/rtmp/utils/ledger_callbacks_fix79_r1_test.go` | 217 |
| `cmd/gameserver/main.go` | 1766 |
| `docs/memory/stage-runs.md` | (đã cập nhật S1, S2, §3 lock) |
| `docs/CHANGELOG_FIXES.md` | (đã thêm dòng `FIX_79_R2`) |

Tất cả file Go mới/sửa của tính năng đều `<= 400` dòng và không có inline comment trong thân hàm.

## 4. Kết quả kiểm chứng (`GOARCH=amd64`)

- `gofmt -l`: sạch (không có file lệch format).
- `go vet ./...`: `VET_EXIT=0`.
- `make build` (`go build -o bin/gameserver ./cmd/gameserver`): `BUILD_EXIT=0`.
- `go test -p 4 -count=1 ./...`: `TEST_EXIT=0` (0 lỗi toàn repo).
- `CGO_ENABLED=1 go test -race -count=1 ./internal/application/stagerun ./internal/application/instance ./internal/presentation/rtmp/handlers/auth ./internal/presentation/rtmp/handlers/instance ./internal/presentation/rtmp/utils`: `RACE_EXIT=0` (5/5 gói PASS, 0 data race).
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: `COMPOSE_EXIT=0`.
  - Log khởi động sạch: `92` bảng / `177339` bản ghi (`itemAwards: 53159`), DB/Redis/config listener OK, RTMP `0.0.0.0:1935`, Public HTTP/WS `0.0.0.0:8080`, Admin HTTP `0.0.0.0:8081`. (Chỉ có dòng WARN mặc định cũ về `ADMIN_DASHBOARD_SECRET`.)

## 5. Chưa thực hiện

- Chưa playtest thủ công in-game trên Flash/H5.
- Chưa `git push`.

Đang **dừng** chờ Claude review lại.
