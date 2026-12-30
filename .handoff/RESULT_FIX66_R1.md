# RESULT_FIX66_R1 — Báo cáo sửa review `FIX_66` (`N1`–`N10`)

- **Nền trước đó:** `aa648682` (`docs: update quest, battle, autotask, instance memory docs and changelog for FIX_66`)
- **Commit mới (cục bộ):** `47533026` — `fix(quest,combat): resolve FIX_66 review N1-N10 (PvP cleanup, sweep panel, milestone room, ledger push, loop rollback)` (20 files changed, 1323 insertions(+), 548 deletions(-))
- **Ràng buộc đã tuân thủ:** Không `amend`, không `git push`, không sửa DB / `.as` / bundle H5 / `quietMethods`, không stage `.handoff/`.

---

## 1. Tóm tắt thay đổi theo từng mục `N1`–`N10`

| Mục | File chính | Nội dung sửa |
| --- | --- | --- |
| **N1 (PvP)** | `internal/domain/combat/battle.go`, `internal/presentation/rtmp/handlers/combat/battle.go` | Thêm `ParticipantSide(charID int64) (Side, bool)` nhận người chơi ở cả 2 phe (`!IsNPC && (EntityType == ParticipantTypeCharacter \|\| EntityType == 0) && EntityID == charID`); `HasPlayerParticipant` ủy quyền cho `ParticipantSide`. Nhánh từ chối chỉ xóa battleID & gửi `onSetCharState(normal)` cho người gọi nếu `ctx.Connection.GetBattleID() == battleID`. Nhánh gọi lặp (`!firstClaim`) chỉ xóa/phát trạng thái khi `curBattleID == "" \|\| curBattleID == battleID`. `OnInstanceBattleWon`, `EmitBattleEnded`, `EmitMonsterKilled` tính `callerWon` theo `ParticipantSide(characterID)` và chỉ phát hạ quái cho phe đối phương. |
| **N2 (Quét nhanh loại 3)** | `internal/application/quest/task_sweep.go` | `InitSweepPanelForChar` dùng `sweepRounds` đã lưu cho cả `battleCount` lẫn `gold` khi nhân vật đang quét. |
| **N3 (H5 offline hết giờ quét)** | `internal/application/quest/task_sweep.go` | Giới hạn trên của `st` là `totalMs - 2000` (ms) để client đếm 2 giây rồi tự gửi `taskSweepEnd`. |
| **N4 (Quà mốc vòng túi đầy)** | `internal/application/quest/loop_completion.go`, `internal/application/quest/loop_milestone.go` | Tính trước quà mốc (`state.Ft + 1`, Bảo Rương Thần Bí `4837`), gộp vào `grants` trước `ledger.Room` và phát qua `ledger.Give`. |
| **N5 (Hoàn đồ khi túi đầy)** | `internal/application/quest/accept_fee.go`, `internal/presentation/rtmp/handlers/quest/lifecycle.go` | Thêm `QuestRollbackError`, `ExtractRollbackLedger`, `wrapRollbackErr`. `FinishQuest` gọi `rtmputils.SendLedger` khi `ExtractRollbackLedger(err) != nil` để đẩy thay đổi (kể cả ID chồng đồ mới tạo lại khi `Undo`) về client. |
| **N6 (Nhiệm vụ vòng)** | `internal/application/quest/loop_completion.go`, `internal/application/quest/loop_milestone.go` | Gom `rollbackAll(restoreQP, restoreLoop)` để hoàn tác ledger, pet đã cấp, snapshot nhân vật, trạng thái vòng và tiến độ nhiệm vụ khi `Delete`, `Upsert`, `grantLoopChild` hoặc `Deactivate` lỗi. Đẩy `ClearLoopBossSummonWithContext`, xóa pet nộp và `GrantGuildLoopReward` xuống sau khi trạng thái vòng và nhiệm vụ con đã lưu. |
| **N7 (Nhiệm vụ `2570`)** | `internal/application/quest/complete_precheck.go` | Đã kiểm chứng DB cho nhiệm vụ `2570` (*Học Dung Hợp Pet*): nộp 1 pet (`kind=3, item_id=81`) và thưởng 1 pet (`kind=2, item_id=32`). Giữ kiểm tra `len(pets) + incomingPets <= char.PetMaxNum` (không trừ `submitCount` vì pet nộp bị xóa cuối cùng) và trả rõ thông báo `"kho pet đầy"` (`MsgPetSlotsFull`). |
| **N8 (Tách file `<= 400` dòng)** | `internal/application/quest/complete_precheck.go`, `complete_quest.go`, `complete_rewards.go`, `loop_completion.go`, `loop_milestone.go`, `accept_fee.go` | Tách `complete_precheck.go` khỏi `complete_quest.go` và `loop_milestone.go` khỏi `loop_completion.go`; mọi file mới/sửa liên quan đều `<= 400` dòng (xem bảng số dòng `\n` bên dưới). |
| **N9 (Xóa mã chết)** | `internal/presentation/rtmp/handlers/quest/notify.go`, `internal/application/quest/add_quest_payload.go`, `internal/application/quest/accept_fee.go` | Đã kiểm tra không còn caller và xóa `PushQuestProgress`, `AddQuestPayloads`, `MsgNotEnoughBindSil`, `MsgNotEnoughBindGld`, `MsgNotEnoughGold`. |
| **N10 (Tài liệu)** | `docs/memory/npc-quest-system.md` | Ghi chú về khóa nhân vật riêng. |

---

## 2. Số dòng thực tế (`wc -l` / đếm ký tự `\n`)

- `internal/application/quest/complete_precheck.go`: **262** (`<= 400`)
- `internal/application/quest/complete_quest.go`: **156** (`<= 400`)
- `internal/application/quest/complete_rewards.go`: **230** (`<= 400`)
- `internal/application/quest/loop_completion.go`: **336** (`<= 400`)
- `internal/application/quest/loop_milestone.go`: **120** (`<= 400`)
- `internal/application/quest/accept_fee.go`: **285** (`<= 400`)
- `internal/presentation/rtmp/handlers/npc/quest_boss_override.go`: **229** (`<= 400`)
- File nền sẵn có (không tách thêm):
  - `internal/application/quest/service.go`: **1688**
  - `internal/presentation/rtmp/handlers/npc/npc_click.go`: **927**

---

## 3. Chứng minh test ĐỎ (`aa648682`) → XANH (`47533026`, `-race`)

### ĐỎ trên `aa648682` (trước khi sửa)
- `TestFIX66R1_N1_PvP1v1AndTeamBothSidesCleanedUp`:
  `SideEnemy EndBattle failed: res=map[string]interface {}{"rewards":map[string]interface {}{"exp":0, "items":[]interface {}{}, "money":0}, "success":false} err=<nil>`
- `TestFIX66R1_N1_LateReplayDoesNotClearNewBattleAndOutsiderClearsStaleConn`:
  `late replay cleared new battleID: got ""`
- `TestFIX66R1_N2_InitSweepPanelUsesSavedRoundsAndGold`:
  `expected saved battleCount=2, got 5`
- `TestFIX66R1_N3_InitSweepPanelClampsStForOfflineCompletion`:
  `expected st <= 359000 (clamped below totalMs), got 3.6e+06`
- `TestFIX66R1_N4_LoopMilestoneChecksBagRoomAndRollsBack`:
  `full bag at milestone round must fail with MsgBagFull, got <nil>`
- `TestFIX66R1_N5_BagFullRollbackPushesNewItemIDToClient`:
  `expected onAddCharactorSlot push for recreated item ID 31, calls=[]quest.notifyTestCall(nil)`

### XANH sau khi sửa (kèm `N6`, chạy `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1`)
- `mcgame-server/internal/presentation/rtmp/handlers/combat`: **PASS** (`TestFIX66R1_N1_PvP1v1AndTeamBothSidesCleanedUp`, `TestFIX66R1_N1_LateReplayDoesNotClearNewBattleAndOutsiderClearsStaleConn`)
- `mcgame-server/internal/application/quest`: **PASS** (`TestFIX66R1_N4_LoopMilestoneChecksBagRoomAndRollsBack`, `TestFIX66R1_N6_LoopRollbackOnDeleteUpsertDeactivateErrors`, `TestFIX66R1_N2_InitSweepPanelUsesSavedRoundsAndGold`, `TestFIX66R1_N3_InitSweepPanelClampsStForOfflineCompletion`)
- `mcgame-server/internal/presentation/rtmp/handlers/quest`: **PASS** (`TestFIX66R1_N5_BagFullRollbackPushesNewItemIDToClient` — dùng mock repo luôn cấp ID mới khi `Create`, xác nhận ID `30` được hoàn thành ID `31` và đẩy qua `SendLedger`)

---

## 4. Kết quả kiểm chứng toàn repo (`GOARCH=amd64`)

- `gofmt -l` trên toàn bộ 15 file `.go` sửa/tạo: **trống (sạch)**
- `GOARCH=amd64 go vet ./...`: **PASS (`VET_EXIT=0`)**
- `GOARCH=amd64 go test -p 4 -count=1 ./...`: **PASS (`TEST_EXIT=0`)**
- `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1 ./internal/domain/combat/... ./internal/application/quest/... ./internal/presentation/rtmp/handlers/combat/... ./internal/presentation/rtmp/handlers/quest/...`: **PASS (`RACE_EXIT=0`)**
  - `mcgame-server/internal/domain/combat` — `1.607s`
  - `mcgame-server/internal/application/quest` — `1.345s`
  - `mcgame-server/internal/presentation/rtmp/handlers/combat` — `1.453s`
  - `mcgame-server/internal/presentation/rtmp/handlers/quest` — `1.374s`
- `GOARCH=amd64 CGO_ENABLED=0 go build -o bin/gameserver ./cmd/gameserver`: **PASS (`BUILD_EXIT=0`)**

---

## 5. Tài liệu đã cập nhật

- `docs/memory/quest-battle-rules.md` (`N1`)
- `docs/memory/maze-sth-autotask.md` (`N2`, `N3`)
- `docs/memory/quest-loop-system.md` (`N4`, `N6`)
- `docs/memory/npc-quest-system.md` (`N5`, `N7`, `N8`, `N10`)
- `docs/CHANGELOG_FIXES.md` (dòng `FIX_66_R1`)

---

## 6. Dựng lại container `mcgame-server`

- Lệnh: `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` — **PASS (`DOCKER_EXIT=0`)**
- `mcgame-server` khởi động sạch: `Game data loaded {"tables": 92, "total_records": 177912}`, `Monolith server started {"rtmp_address": "0.0.0.0:1935", "public_http_address": "0.0.0.0:8080", "admin_http_address": "0.0.0.0:8081"}`.

---

## 7. Trạng thái Git

- `HEAD`: `47533026` (trên nền `aa648682`, **không amend**, **không `git push`**).
- `git status --short`: chỉ còn `?? .handoff/` (chưa stage theo quy định).
