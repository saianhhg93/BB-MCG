# RESULT_FIX79_R1

Hoàn tất trọn bộ lượt sửa **`FIX_79_R1`** (`R1–R6` + 4 mục dọn §3) trên nền `111928da` theo `.handoff/REVIEW_FIX79.md`.

- **Commit cục bộ duy nhất:** `4e4968a2` — `fix(stagerun,instance,rtmp): resolve FIX_79 review R1-R6 and cleanups (FIX_79_R1)` (`19` file thay đổi, **không** amend, **không `git push`**, không đổi seed/DB, không sửa `.as`/`frontend/h5/`/`dispatcher.go`/`.handoff/`).

## 1. Kết quả sửa `R1–R6` và bằng chứng RED → GREEN

| Mục | RED (trên `111928da`) | Sửa đổi | GREEN (sau sửa, `-race`) |
|---|---|---|---|
| **R1** *(chặn PASS)* | `ledger_callbacks.go` gửi sai `onAddItem` (DTO ô túi), `onUpdateCharactorSlot`, `onUpdateTempBag` | Viết lại `SendLedgerBagUpdates` dùng `SendInventoryChanges` (`onUpChaSlotStackNum(id, count, sid)` / `onDelCharactorSlot`) + `onAddCharactorSlot` (`BuildClientItemDTO`); bỏ 2 tên callback sai | PASS (`TestFIX79R1_R1_SendLedgerBagUpdatesUsesValidCallbacks`) |
| **R2** | `TestFIX79R1_R2_TrialsOnStageBattleEndRetriesOnce` FAIL (`kt` rỗng sau lỗi ghi tạm thời) | Thêm `StateStore.UpdateWithRetry` (thử lại 1 lần); 3 hàm `OnStageBattleEnd` (Hành Lang, Kiếp Nạn, Thí Luyện) dùng retry và ghi log `error` kèm `char_id`, `stage`, `floor`, `battle_id`; nối `corridorService.SetLogger(log)` trong `main.go` | PASS (`TestCorridorService_OnStageBattleEndRetriesOnce`, `TestFIX79C_NineFloorRealCombatAndRewards` retry, `TestFIX79R1_R2_TrialsOnStageBattleEndRetriesOnce`) |
| **R3** | `TestFIX79R1_R3_EnterTrialsFloorRollbackOnSecondMemberError` FAIL (`res.OK=false`, `err=nil` do lỗi ở bước validate thay vì rollback) | `EnterTrialsFloor` lưu trừ lượt xong cho cả nhóm rồi mới gọi `MoveCharacterMap`; nếu bất kỳ người nào lưu lỗi thì hoàn lại state của các thành viên đã lưu theo thứ tự ngược lại và trả `err` | PASS (`TestFIX79R1_R3_EnterTrialsFloorRollbackOnSecondMemberError`: `c1` giữ `n=0`, không có `run`/`endAt`/`life`, `MapID=9`) |
| **R4** | `undefined: SendStageFlushResult` & 4 khối lặp `FlushPending` bỏ qua `Changes` khi lỗi | Thêm `SendStageFlushResult` trong `utils/ledger_callbacks.go` (vẫn đẩy `res.Changes` khi `GrantedCount > 0` kể cả khi `flushErr != nil`, kèm log `warn`). Gộp cả 4 chỗ lặp (`npc/corridor.go`, `instance/nine_floor.go`, `instance/stage_playend.go`) | PASS (`TestFIX79R1_R4_SendStageFlushResultPushesEvenOnError`) |
| **R5** | `isRestrictedNineFloorMap` thiếu map `69` (*Quỷ Hút Máu*) | Thêm `mapID == 69` vào `isRestrictedNineFloorMap` | PASS (kiểm chặn map `69` trong `TestFIX79C_NineFloorRealCombatAndRewards`) |
| **R6** | `TestFIX79R1_R6_TrialsDoesNotRecordDiary38ButNineFloorDoes` FAIL (`Trials win must NOT record diary 38, got map[80:1]`) | Bỏ lời gọi `dailyActRecorder(ctx, charID, "38", 1)` trong `OnTrialsBattleEnd`, giữ nguyên ở `OnNineFloorBattleEnd` | PASS (Thí Luyện `0` lần ghi `38`; Kiếp Nạn ghi đúng `1` lần/người) |

## 2. Các mục dọn cùng lúc (§3)

- **Bỏ `Dispatcher.seen`:** xoá map không giới hạn trong `internal/application/stagerun/recorder.go` (chống trùng đã do `Battle.MarkStageRecorded()` đảm nhận); đổi tên test sang `TestDispatcher_RoutesByStageKey`.
- **Xoá `AttachNineFloorBoss`:** đã xoá hàm không còn nơi gọi trong `internal/application/instance/nine_floor.go`.
- **Tách file `trials_run.go`:** tách `TrialsRunStatus`, `ResumeOrEvictTrialsOnLogin`, `ExpireTimedOutTrialsRuns` sang `internal/application/instance/trials_timer.go` (`110` dòng), giúp `trials_run.go` còn `329` dòng.
- **Sửa `docs/memory/stage-runs.md`:** bỏ nhắc `party.go` không tồn tại; ghi rõ helper nhóm nằm trong `recorder.go` và cập nhật ghi chú `R1–R6`. Bổ sung dòng `FIX_79_R1` vào `docs/CHANGELOG_FIXES.md`.
- **2 test còn thiếu đã bổ sung & PASS (`-race`):**
  - `TestCorridorService_Concurrent20DailyClaimsOnlyOneSucceeds` (gọi `ClaimDailyReward` thật từ 20 goroutine -> đúng 1 lần nhận `4934`, túi có 1 vật phẩm).
  - `TestFIX79R1_Bag4932RequiresThreeSeparateSlotsFor3012` (mở `4932` thật với `3012` `StackMax=1`: thiếu chỗ -> `ErrInventoryFull`, đủ 9 ô trống -> thành công và tạo đúng 3 ô riêng cho `3012`).

## 3. Kiểm chứng (`GOARCH=amd64`)

- **`gofmt -l`:** sạch (trống).
- **Giới hạn dòng file `.go` mới/sửa:** tất cả file tính năng và test `<= 365` dòng (`trials_run.go`=`329`, `trials_timer.go`=`110`, `nine_floor.go`=`359`, `corridor.go`=`365`, `ledger_callbacks.go`=`47`, `ledger_callbacks_fix79_r1_test.go`=`122`, `stage_rewards_fix79_test.go`=`231`).
- **`go vet ./...`:** `VET_EXIT=0`.
- **`go build -o bin/gameserver ./cmd/gameserver`:** `BUILD_EXIT=0`.
- **`CGO_ENABLED=1 go test -race -count=1` (đủ 9 gói):** PASS toàn bộ (`stagerun`, `instance`, `combat`, `events`, `handlers/npc`, `handlers/instance`, `handlers/combat`, `handlers/item`, `rtmp/utils`).
- **`go test -p 4 -count=1 ./...`:** `TEST_EXIT=0` (đã hoàn tất, 0 test hỏng trên toàn repo).
- **`docker compose -f docker/docker-compose.yml up -d --build mcgame-server`:** `COMPOSE_EXIT=0`; container `mcgame-server` Up, log sạch: nạp `92` bảng / `177339` bản ghi gamedata (`itemAwards: 53159`), kết nối DB/Redis/config listener OK, RTMP `0.0.0.0:1935`, Public HTTP/WS `0.0.0.0:8080`, Admin HTTP `0.0.0.0:8081`.
- **Chưa làm:** chưa test trực tiếp trên client Flash/H5 thật; chưa `git push`.
