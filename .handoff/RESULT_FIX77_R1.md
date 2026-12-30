# RESULT_FIX77_R1

Hoàn tất trọn bộ lượt sửa **`FIX_77_R1`** trên nền `30d7f4ad` (**KHÔNG** amend, **KHÔNG `git push`**, không sửa `.as` / bundle H5 / `quietMethods`, không stage `.handoff/`).

## 1. Commit cục bộ

- **`daae0aab`** — `fix(quest,activity,db): resolve FIX_77 review N1-N8 and add missing tests (FIX_77_R1)` (`19 files changed, 1322 insertions(+), 19 deletions(-)`).

## 2. Chứng minh đỏ → xanh cho 3 lỗi bắt buộc (`N1`–`N3`)

### N1. `Service.roll` dùng `rand.Intn(n)` thay vì `UnixNano() % n`
- File: `internal/application/quest/loop_rewards.go`
- Test: `internal/application/quest/fix77_r1_test.go` — `TestFIX77R1_N1_DefaultRollRandomness`
- **RED (trên `30d7f4ad`):**
  ```
  fix77_r1_test.go:33: default roll(100)<10 hit 10000/10000 times, want in [700,1300]
  --- FAIL: TestFIX77R1_N1_DefaultRollRandomness (0.00s)
  ```
- **GREEN (sau sửa):** `--- PASS: TestFIX77R1_N1_DefaultRollRandomness (0.00s)` (tỉ lệ `10%` trong `[700, 1300]/10000`, đủ 10 loại nguyên liệu và `>= 50` cặp có thứ tự khác nhau trong 2000 lần bốc).

### N2. Chặn làm mới bảng treo thưởng miễn phí vô hạn
- File: `internal/application/quest/callboard_colors.go` (thêm cờ `Issued bool` + tương thích ngược row cũ cùng ngày), `internal/application/quest/callboard_service.go` (`LoadCallBoard` trả đúng danh sách còn lại, kể cả `[]`, khi `st.Issued == true`; chỉ tạo bảng miễn phí khi sang ngày mới hoặc chưa phát).
- Test: `internal/application/quest/fix77_r1_test.go` — `TestFIX77R1_N2_CallBoardNoFreeInfiniteRefresh`
- **RED (trên `30d7f4ad`):**
  ```
  fix77_r1_test.go:115: reopening emptied CallBoard must return 0 quests, got len=10 err=<nil>
  --- FAIL: TestFIX77R1_N2_CallBoardNoFreeInfiniteRefresh (0.00s)
  ```
- **GREEN (sau sửa):** `--- PASS: TestFIX77R1_N2_CallBoardNoFreeInfiniteRefresh (0.00s)` (nhận & bỏ đủ 10 ô -> mở lại `0`, dựng lại service `0`, dùng cờ `731` -> bảng mới `10`, sang ngày mới -> bảng miễn phí `10`).

### N3. Thành tựu đếm lại nhiệm vụ vòng mà không nhân đôi Điểm Năng Nổ
- File: `internal/presentation/rtmp/handlers/quest/lifecycle.go` (phát cả `EmitLoopQuestFinished` lẫn `EmitQuestFinished`), `internal/application/activity/daily_act_events.go` (`OnQuestFinished` bỏ qua `type == 7`).
- Test: `internal/presentation/rtmp/handlers/quest/fix77_r1_n3_test.go` — `TestFIX77R1_N3_FinishLoopQuestAdvancesAchievementsAndSingleDailyAct` (qua `FinishQuest` thật + `appevents.Bus` thật + `achievement.Service` + `DailyActService`).
- **RED (trên `30d7f4ad`):**
  ```
  fix77_r1_n3_test.go:343: achievement type 1 progress = (*achievement.Progress)(nil), want 1
  --- FAIL: TestFIX77R1_N3_FinishLoopQuestAdvancesAchievementsAndSingleDailyAct (0.00s)
  ```
- **GREEN (sau sửa):** `--- PASS: TestFIX77R1_N3_FinishLoopQuestAdvancesAchievementsAndSingleDailyAct (0.00s)` (thành tựu loại `1` = `1`, loại `16` = `1`, nhật ký task `"19"` = `1`).

## 3. Các mục nhỏ `N4`–`N8`

- **N4:** Bọc toàn bộ `AbandonQuest` (`internal/application/quest/service.go`) trong `lockChar(charID)`.
- **N5:** Trong `TakeLoopWithFee` (`internal/application/quest/loop_service.go`), lưu snapshot trạng thái vòng trước khi `Upsert`; nếu `grantLoopChild` lỗi thì khôi phục đúng trạng thái cũ (hoặc `LoopState` rỗng nếu chưa có) để không khoá 200 Vòng `72h` hay vòng ngày tới mai. Test: `TestFIX77R1_N5_TakeLoopGrantChildFailRestoresPreviousState` — PASS.
- **N6:**
  - `complete_quest.go`: snapshot active pet và gọi `RestorePetState` khi thưởng chính hoặc phát `1407`/nguyên liệu treo thưởng lỗi.
  - `callboard_service.go` + `accept_fee.go`: thêm `revertCallBoardAccepted` (xoá `active` và trả lại `Taken = false` khi lưu nhiệm vụ lỗi).
  - `handlers/quest/callboard.go`: `TakeCBQuest` gửi `appquest.RuleErrorMessage(err)` qua `onSystemMidMsg`.
  - Test: `TestFIX77R1_N6_CallBoardPetRollbackAndRevertTakenSlot` & `TestFIX77R1_N6_TakeCBQuestSendsRuleErrorMessage` — PASS.
- **N7:** Đã bổ sung đủ 8 ca test trong `internal/application/quest/fix77_r1_n7_test.go`:
  - `#2`, `#3`, `#6`: `TestFIX77R1_N7_Items2_3_6_LoopBagNoPetAndUpsertRefund` — PASS (rương `4837` thật trong túi `1` ở vòng 5 và `2` ở vòng 10; Rèn Luyện Pet không có pet vẫn xong; `TakeLoop(9)` lỗi `Upsert` hoàn bạc).
  - `#7`: `TestFIX77R1_N7_Item7_LoopRollbackEveryPostRewardStep` — PASS đủ 6 subtest (`milestone_item`, `loop_upsert`, `grant_next`, `loop_deactivate`, `delete_done`, `spirituality_delete_done`), kiểm túi, ấn chương, tiền, `ExpBattle`, `Spirituality`, `char.Experience`, `pet.Experience`.
  - `#10`, `#12`: `TestFIX77R1_N7_Items10_12_RefreshFilterAndBagFull` — PASS (`RefreshCallBoard` loại sai cấp, đang làm, xong hôm nay; túi đầy 30/30 giữ nguyên vật phẩm nộp, pet nộp và trạng thái `QuestStatusActive`).
  - `#16`, `#17`: `TestFIX77R1_N7_Items16_17_MedalsAndAll32Rt10Quests` — PASS (đổi thật `5191–5193` rồi `itemSvc.UseItem` từng Huy Chương không tăng tổng `ExpBattle`; đủ **32/32** nhiệm vụ `rt=10` đúng `rn`, thiếu 1 bị chặn, lưu lỗi hoàn đủ, đủ trừ đúng; `1102` đóng; `1662` nhận trước vẫn trả được).
- **N8:** Thu hẹp quyền thực thi 3 hàm DB mới (`spend_character_daily_act`, `refund_character_daily_act`, `count_quest_completions_since`) chỉ cho `postgres` và `service_role`.
  - Migration (sinh qua `supabase db diff`): `supabase/migrations/20261226235036_fix77_r1_function_grants.sql`
  - `proacl` thực tế trên `supabase-db`:
    ```
    count_quest_completions_since      | {postgres=X/postgres,service_role=X/postgres}
    increment_character_daily_act_task | {postgres=X/postgres,service_role=X/postgres}
    refund_character_daily_act         | {postgres=X/postgres,service_role=X/postgres}
    spend_character_daily_act          | {postgres=X/postgres,service_role=X/postgres}
    ```

## 4. Kiểm chứng thực tế (`GOARCH=amd64`)

- **`gofmt -l`:** sạch (0 file lệch).
- **Số dòng file mới & `service.go`:**
  - `internal/application/quest/fix77_r1_test.go`: `258` dòng (`<= 400`)
  - `internal/application/quest/fix77_r1_n7_test.go`: `397` dòng (`<= 400`)
  - `internal/presentation/rtmp/handlers/quest/fix77_r1_n3_test.go`: `396` dòng (`<= 400`)
  - `internal/application/quest/service.go`: `1383` dòng (`<= 1385`)
- **`go vet ./...`:** `VET_EXIT=0`.
- **`go test -p 4 -count=1 ./...`:** `TEST_EXIT=0` (toàn bộ repo xanh).
- **`CGO_ENABLED=1 go test -race -count=1` (4 gói đã sửa):** `RACE_EXIT=0` (`activity` `1.487s`, `achievement` `1.487s`, `quest` `2.116s`, `handlers/quest` `1.397s`).
- **`make build`:** `Build complete: bin/gameserver`, `MAKE_BUILD_EXIT=0`.
- **`docker compose -f docker/docker-compose.yml up -d --build mcgame-server`:** `COMPOSE_EXIT=0`, container `mcgame-server` Up, log kết nối DB/Redis và nạp gamedata sạch lỗi.
- **Tài liệu đã cập nhật:** `docs/memory/{npc-quest-system,quest-loop-system,daily-act}.md`, `docs/CHANGELOG_FIXES.md`.
- **Chưa làm:** chưa test trực tiếp trên client Flash/H5 thật (mục 9 của `TASK_FIX77.md`); chưa `git push`.
