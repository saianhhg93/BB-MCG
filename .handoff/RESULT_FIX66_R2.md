# RESULT_FIX66_R2 — Sửa nốt `N6`, `N11` và kiểm ID mới `N5`

- **Nền:** `dc34597a` (working tree sạch trước khi làm, chỉ còn `?? .handoff/`).
- **Commit mới (cục bộ):** `07e403a3` — `fix(quest,combat): resolve FIX_66_R2 (defer loop quest delete for cache-safe rollback, block early PvP win)` (9 files changed, 437 insertions(+), 25 deletions(-)).
- **Ràng buộc đã tuân thủ:** Không `amend`, không `git push`, không stage `.handoff/`, không sửa DB / `.as` / H5 / `quietMethods`.

---

## 1. Thay đổi chính

| Mục | File | Nội dung |
|---|---|---|
| **N6 (Hoàn tác nhiệm vụ vòng)** | `internal/application/quest/loop_completion.go` | Bỏ xoá sớm `s.questRepo.Delete(ctx, qp.ID)` và bỏ `restoreQP` khỏi `rollbackAll`. Chỉ xoá dòng nhiệm vụ cũ **sau khi** trạng thái vòng (`Upsert`/`Deactivate`) và nhiệm vụ con kế tiếp đã lưu xong. Nếu vòng chỉ có một nhiệm vụ (`int(child.ID) == questID`), cập nhật lại tiến độ ngay trên dòng cũ bằng `Update` (không xoá rồi tạo mới, tránh đụng khoá duy nhất `(character_id, quest_id)`). Nếu bước `Delete` cuối lỗi thì `rollbackAll(true, createdNextQPID)` hoàn tác trạng thái vòng, xoá nhiệm vụ con vừa tạo, hoàn trả ledger/pet/nhân vật. |
| **N11 (Chặn thắng sớm PvP)** | `internal/presentation/rtmp/handlers/combat/round_support.go`, `battle.go` | Truyền `callerID` vào `closeActiveBattle(ctx, battle, callerID)`. Khi trận chưa phân thắng bại (`!ended`), phe thua luôn là phe của người gọi (`ParticipantSide(callerID)`): người ở `SideEnemy` gọi `battlePlayEnd` sớm → `winner = SidePlayer`, người ở `SidePlayer` gọi sớm → `winner = SideEnemy`. PvE gọi sớm vẫn thua; trận đã phân thắng bại giữ nguyên kết quả thật. |
| **N5 (Siết test)** | `internal/presentation/rtmp/handlers/quest/finish_rollback_fix66_r1_test.go` | Kiểm trực tiếp payload `onAddCharactorSlot` (`dto["id"]`) mang đúng ID mới `wantNewID` (không chỉ kiểm tên callback). |
| **Tài liệu** | `docs/memory/quest-loop-system.md`, `docs/memory/quest-battle-rules.md`, `docs/CHANGELOG_FIXES.md` | Cập nhật câu mô tả `N6` theo hành vi mới, thêm ghi chú `N11`, và thêm dòng `FIX_66_R2` trong changelog. |

---

## 2. Chứng minh ĐỎ (`dc34597a`) → XANH (`07e403a3`)

### ĐỎ trước khi sửa
- `TestFIX66R2_N6_CachedQuestRollbackPersistsAcrossFlush` (dùng `cache.NewPlayerCache` + `cache.NewCachedQuestRepository` + `SavePlayer` thật với `r2StrictQuestDB`):
  - `upsert_error: old quest 7411 vanished from DB after PlayerCache flush`
  - `grant_child_error: old quest 7411 vanished from DB after PlayerCache flush`
  - `deactivate_error: old quest 7411 vanished from DB after PlayerCache flush`
- `TestFIX66R2_N6_FinalDeleteErrorAndSingleQuestLoop`:
  - `expected same quest row ID 1 reused, got (*quest.QuestProgress)(nil)`
- `TestFIX66R2_N11_ActivePvPEarlyEndCallerAlwaysLoses`:
  - `SideEnemy calling early must lose (winner=SidePlayer), got &combat.BattleResult{WinnerSide:1, ...}`

### XANH sau khi sửa (`GOARCH=amd64 CGO_ENABLED=1 go test -race`)
- `mcgame-server/internal/application/quest`: **PASS** (`1.988s`) — gồm cả 3 subcase `Upsert`/`grantLoopChild`/`Deactivate` qua `CachedQuestRepository` + `SavePlayer`, lỗi `Delete` cuối, và vòng 1 nhiệm vụ tái sử dụng cùng ID dòng.
- `mcgame-server/internal/presentation/rtmp/handlers/combat`: **PASS** (`1.931s`) — gồm cả `SideEnemy` gọi sớm, `SidePlayer` gọi sớm, PvE gọi sớm, và PvP đã phân thắng bại.
- `mcgame-server/internal/presentation/rtmp/handlers/quest`: **PASS** (`1.435s`) — `N5` xác nhận `dto["id"] == wantNewID`.

---

## 3. Số dòng & Kiểm chứng toàn repo (`GOARCH=amd64`)

- `internal/application/quest/loop_completion.go`: **353** dòng (`<= 400`)
- `internal/application/quest/loop_rollback_fix66_r2_test.go`: **305** dòng (`<= 400`)
- `gofmt -l` trên 6 file `.go` sửa/tạo: **trống (sạch)**
- `GOARCH=amd64 go vet ./...`: **PASS (`VET_EXIT=0`)**
- `GOARCH=amd64 go test -p 4 -count=1 ./...`: **PASS (`TEST_EXIT=0`)**
- `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1 ./internal/application/quest/... ./internal/presentation/rtmp/handlers/combat/... ./internal/presentation/rtmp/handlers/quest/...`: **PASS (`RACE_EXIT=0`)**
- `GOARCH=amd64 CGO_ENABLED=0 go build -o bin/gameserver ./cmd/gameserver`: **PASS (`BUILD_EXIT=0`)**
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: **PASS (`DOCKER_EXIT=0`)**
  - Khởi động sạch: `Game data loaded {"tables": 92, "total_records": 177912}`, lắng nghe `1935`, `8080`, `8081`.

---

## 4. Trạng thái Git

- `HEAD`: `07e403a3` (**không amend**, **không `git push`**).
- `git status --short`: chỉ còn `?? .handoff/`.
