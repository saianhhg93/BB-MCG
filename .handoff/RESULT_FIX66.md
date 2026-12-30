# Báo cáo hoàn thành `FIX_66`: Lõi nhiệm vụ và khoá thưởng miễn phí

**Ngày:** 2026-12-26  
**Nền:** `2da79005`  
**HEAD hiện tại:** `aa648682` (9 commit cục bộ, **KHÔNG `git push`**)  
**DB / Client `.as` / Bundle H5:** **KHÔNG chỉnh sửa**  
**`quietMethods`:** **KHÔNG thay đổi** (`git diff 2da79005..HEAD -- '*dispatcher*'` rỗng)

---

## 1. Danh sách commit cục bộ (đúng thứ tự §9: `D → A → B1+B2 → B3+B4 → C → Docs`)

| # | Hash | Thông điệp |
|---|---|---|
| 1 | `f3b6386a` | `fix(security): lock free-reward exploits, sweep/autotask, sceneChange, and closed-map doors (FIX_66 Part D)` |
| 2 | `c413334a` | `fix(security): align Part D maze no-reward, HMT reset path, useBook check, and closed-door text (FIX_66 Part D)` |
| 3 | `77be3a4a` | `fix(quest,combat): dedup shop quest notify, remove duplicate onAddChaQuest, guard battlePlayEnd replay (FIX_66 Part A)` |
| 4 | `25ed1e5c` | `fix(quest,combat): complete Part A Q1 bag-only NPC state cache and Q12 party replay cleanup (FIX_66 Part A)` |
| 5 | `4c3d508b` | `fix(quest): enforce accept fees, T1/T3 gates, CallBoard snapshot, and Vietnamese errors (FIX_66 Part B1-B2)` |
| 6 | `f1c26202` | `fix(quest): support at=2/3 reward choice, transactional rollback, and loop milestone 4837 (FIX_66 Part B3-B4)` |
| 7 | `f307fc07` | `fix(npc): unmask 9 quest NPCs, enable 23 boss quests dynamically, and filter non-positive sub_type (FIX_66 Part C)` |
| 8 | `dcb4b655` | `fix(quest): split completion files under 400 lines and roll back consumed items via Ledger (FIX_66 Part B3)` |
| 9 | `aa648682` | `docs: update quest, battle, autotask, instance memory docs and changelog for FIX_66` |

---

## 2. Kết quả đối chiếu dữ liệu bắt buộc

### 2.1. Đối chiếu `at=2` (134 nhiệm vụ / 602 dòng quà — §4 B3)
- Nguồn: Postgres `data.data_tbl_quest_award`, Flash `docs/database/game_data/TBL_QUEST_AWARD.json`, H5 `frontend/h5/data/quest_award.xml`.
- Kết quả: **134/134 nhiệm vụ, 602/602 dòng quà khớp 100%, 0 sai lệch** giữa cả 3 nguồn (`DB vs Flash: 0`, `DB vs H5: 0`).

### 2.2. Đối chiếu công thức vàng `TaskSweep` giữa Flash và H5 (§6 D2)
- Flash (`TaskSweepPanel.as:2055-2065`): loại 3 (Tinh Cung) tính giá nền `max(1, ceil(((time * battleCount) / 60000) * 0.5))`; loại khác dùng `gold` của danh mục. Khi đang quét tính theo tỉ lệ thời gian còn lại, làm tròn lên, tối thiểu `1`.
- H5 (`frontend/h5/assets/main/index.0323f.js`): dùng `calcGoldBuyout(gold, totalMs, elapsedMs) = max(1, ceil(gold * max(0, totalMs - elapsedMs) / totalMs))` — khớp công thức tỉ lệ thời gian còn lại. Ghi chú khác biệt nhỏ ở client H5: hàm `onBt1Click` đọc `currentData.gold` cho loại 3 thay vì công thức phút × 0,5 của Flash, nhưng `onTaskSweepLeftTimeCheck` trên H5 hiển thị trực tiếp `gold` từ server trả về (`taskSweepLeftTimeCheck`).

### 2.3. Phân loại `rt/rn` trên DB (§4 B1 & T1/T3)
- `rt=10, type != 6`: **25 nhiệm vụ** (`1952, 2464–2469, 4038–4043, 5295/5298/5301/5304/5307/5310, 5407–5412`) → cho nhận chưa thu phí và ghi log (`T1`).
- `rt IN (10, 13), type = 6`: **27 nhiệm vụ** (`7` nhiệm vụ `rt=10`: `1662, 1669–1671, 5191–5193`; `20` nhiệm vụ `rt=13`: `2769–2778, 3155–3164`) → từ chối `"Tính năng này chưa mở."`.
- Vé nơi đang đóng (`T3`): `3979`, `4702`, `50332` → từ chối `"Khu vực này hiện chưa mở."`.

---

## 3. Các thay đổi chính theo phần

- **Phần D (`f3b6386a`, `c413334a`):**
  - `AutoTaskSweepService`: khoá theo nhân vật, tra cứu chặt trong `autoTaskCatalog`, kiểm tra trùng/thiếu bạc trước khi trừ thẻ và bạc, dung sai `DurationMs - 3000ms`, `CompleteByGold` chỉ chạy khi nhiệm vụ đang chạy, sang ngày chỉ reset số lượt (giữ active/queue/finish).
  - `TaskSweep`: 5 lượt/ngày dùng chung mọi loại (huỷ không hoàn lượt), loại 3 nhận `1..lượt còn lại` và chia thưởng theo tỉ lệ số trận, kiểm `useBook` trước khi trừ bạc/vàng/lượt, `initTaskSweepPanel` trả `snum` (số lượt đã dùng) và `st` (ms đã chạy), `taskSweepLeftTimeCheck` trả đúng `gold`, `taskFinishByGold` hỗ trợ đủ chế độ `1` và `2`.
  - Feature gate (`internal/application/instance/feature_gate.go`): đóng `Trials`, `NineFloor`, `Dota`, `HMTReset` (trả `"Tính năng này chưa mở."`, không đổi trạng thái/vàng/túi; giữ `TrialsOut` và panel read-only). `ResetHMTProgress` đã viết sẵn logic 999 vàng/mỗi tuần/chặn đang tu luyện & còn thưởng chờ.
  - `sceneChange` (`GetTeleportDestinationFromMap`): kiểm `sourceGate.PosMapID` khớp map hiện tại và chặn đích là map trống `515, 578, 2005`.
  - Mê Trận (`AnswerQuestion`): không thưởng nữa, chỉ xoá `questionPending` để đi tiếp.
  - Cửa map trống (`515, 578, 2005`): `chu_ma_dien_enter_`, `hmt_challenge_start_`, `hmt_tele_515_`, `hmt_reset_confirm_`, `park_enter_`, `park_status_`, `ao_ma_thap`, `the_gioi_so` trả `"Tính năng này chưa mở."` trước khi trừ vé/vàng.
- **Phần A (`77be3a4a`, `25ed1e5c`):**
  - `Q1`: Thêm `npcQuestStates` cache theo kết nối (xoá khi đổi map/đóng kết nối), `EvaluateQuestCompleteInMemory` đọc túi trong bộ nhớ (không ghi DB), `PushCollectQuestNpcStates` cho `shop/handler.go` (0 `onAddChaQuest`, chỉ gửi `onSetNpcState` khi trạng thái thay đổi).
  - `Q2`: Xoá `onAddChaQuest` bị trùng trước `onUpdateQuestKill` trong `EndBattle`.
  - `Q12`: Thêm `HasPlayerParticipant` và `ClaimBattleEnd` có khoá trên `domain/combat.Battle`; replay dọn trạng thái trận của kết nối nhưng không cộng lại quái/sự kiện/thưởng; người ngoài bị từ chối.
- **Phần B1+B2 (`4c3d508b`):**
  - `accept_fee.go`: thu phí `rt=1/2/3/4` trong `AcceptQuestWithResult` (lỗi lưu thì hoàn tiền, thu xong đẩy `onUPP`), thông báo `"Không đủ {loại tiền}, cần {số}."`, `T1`/`T3`.
  - `lifecycle.go`: từ chối `type=7/9` ở `TakeQuest`; `TakeBuildQuest` đọc object `{"id","nid"}`, xoá `parseObjectives`, thành công trả `nil`.
  - `callboard.go` / `helpers.go`: xoá `getDefaultObjectives` và fallback tự nạp lại; mất bảng tra trả `{"f": false}` + `"Bảng treo thưởng đã đổi, hãy mở lại."`; `LoadCallBoard` lưu snapshot đã lọc.
- **Phần B3+B4 (`f1c26202`, `dcb4b655`):**
  - `complete_quest.go` (394 dòng) & `complete_rewards.go` (218 dòng): lọc quà theo `at=1/2/3` (`at=2` bắt buộc đúng `s`, `at=3` lọc theo `ReqClass`), kiểm tra đầy đủ trước khi trừ, tiêu thụ vật phẩm nộp qua `item.Ledger.Take`, rollback toàn bộ (vật phẩm nộp, vật phẩm thưởng, pet thưởng, nhân vật, trạng thái nhiệm vụ) khi lỗi giữa chừng, xoá pet nộp sau cùng. Lỗi trả về `{"flag": false, "info": "..."}`. `QuestRuleError.Unwrap()` giữ tương thích `errors.Is(err, ErrInvalidInput)`.
  - `loop_completion.go`: áp cùng cơ chế khoá + `Ledger` rollback; đổi mốc vòng `1624 → 4837` (*Bảo Rương Thần Bí*), sửa kiểu `notifiedItems` thành `[]map[string]interface{}`, dùng `BuildClientItemDTO`, và cộng EXP mốc qua `GainExperience`.
- **Phần C (`f307fc07`):**
  - Mở khoá nhiệm vụ cho đủ 9 NPC (`280, 421, 489, 929, 1227, 1742, 937, 2412, 1637`), giữ nguyên `auto_spirit_929` và câu cũ của `489` khi không có nhiệm vụ.
  - `quest_boss_override.go` (216 dòng): nạp động 23 nhiệm vụ boss từ `gamedata` (type `10/19/20` vào trận ngay; type `1/11` hiện menu `"Khiêu chiến: {tên}"` + `"Nhiệm vụ"`, kiểm tra lại map/NPC/nhiệm vụ đang làm khi bấm `boss_quest_battle_<npcID>_<questID>`).
  - `quest_battle.go`: lọc bỏ giá trị `<= 0` trong `sub_type` trước khi so.
  - Snapshot DB xuất vào `internal/presentation/rtmp/handlers/npc/testdata/fix66_boss_quests.json` (26 nhiệm vụ = 23 boss + 3 kiểm hồi quy `50, 645, 3165`).
- **Tài liệu (`aa648682`):** Cập nhật 5 file `docs/memory/` và `docs/CHANGELOG_FIXES.md`; đã kiểm chỉ mục `docs/PROJECT_KNOWLEDGE_BASE.md` có đủ 5 liên kết.

---

## 4. Test cũ đã cập nhật theo luật mới (không xoá test nào)

1. `internal/application/instance/fix26_test.go` — `TestTrialsPanelInitAndWeeklyReset`: kiểm `TrialsStart` bị chặn khi đóng, vẫn kiểm kẹp `nf` và reset tuần trên `TrialsPanelInit`.
2. `internal/application/instance/service_test.go` — `TestInstanceModesContracts`: kiểm `Trials`/`NineFloor`/`Dota` bị chặn, không phát đồ/trừ vàng; `HMT`/`DXD` giữ nguyên.
3. `internal/presentation/rtmp/handlers/instance/handler_fix26_test.go` — `TestTrialsHandlersFlashAndH5`: kiểm `TrialsStart` trả `false`, không gửi `onSceneEnter`, có `onSystemMidMsg`.
4. `internal/presentation/rtmp/handlers/instance/dxd_ninefloor_fix27_test.go` — `TestInitNineFloorPanelReadsFeatureNineFloor`: kiểm `AttachThisFloorBoss` bị chặn không ghi DB, seed thẳng `FeatureNineFloor` (kèm `day`) để kiểm `InitNineFloorPanel` đọc đúng.
5. `internal/application/quest/autotask_sweep_test.go` — `TestAutoTaskAndSweepFlow`: cập nhật sang `InitSweepPanelForChar` (`snum=0`, `smax=5`) và số vàng sau khi sửa công thức loại 3 (`200 → 182`).
6. `internal/presentation/rtmp/handlers/quest/lifecycle_test.go` — `TestTakeBuildQuest_GrantsConfiguredQuestStartItems`: cập nhật kỳ vọng kết quả trả về thành `nil` theo §4 B2.
7. `internal/application/quest/loop_milestone_fix22_test.go` — `TestQuestLoop_BossPairingAndMilestones`: đổi `1624 → 4837`.

---

## 5. Kết quả kiểm chứng

- **16 nhóm test bắt buộc:** Đã bổ sung và chạy đạt trong các file `*_fix66_test.go` (`domain/combat`, `application/quest`, `application/instance`, `application/scene`, `application/maze`, `handlers/quest`, `handlers/combat`, `handlers/npc`).
- **Ràng buộc kích thước & format:**
  - `gofmt -l` trên mọi file `.go` đã sửa/tạo: **rỗng (sạch)**.
  - `internal/application/quest/service.go`: **1.497 dòng** (giảm từ 1.775).
  - `internal/presentation/rtmp/handlers/npc/npc_click.go`: **801 dòng** (giảm từ 814).
  - File mới đều `<= 400` dòng: `feature_gate.go` (15), `collect_check.go` (78), `quest_boss_override.go` (216), `complete_rewards.go` (218), `accept_fee.go` (236), `complete_quest.go` (394).
- **`GOARCH=amd64 go vet ./...`:** PASS (exit 0).
- **`GOARCH=amd64 go test -p 4 -count=1 ./...`:** PASS toàn bộ repo (exit 0).
- **`GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1` (13 gói đã sửa):** PASS 13/13, 0 data race (`domain/combat`, `infrastructure/rtmp`, `application/{quest,instance,scene,maze,item}`, `handlers/{quest,combat,npc,instance,scene,shop}`).
- **`GOARCH=amd64 go build -o bin/gameserver ./cmd/gameserver`:** PASS (exit 0).
- **Docker rebuild (`docker compose -f docker/docker-compose.yml up -d --build mcgame-server`):** Thành công, container khởi động sạch (kết nối Postgres + Redis + config store listener + nạp game data).

---

## 6. Ghi chú
- Chưa thực hiện test trực tiếp trong client Flash/H5 thật (mục §8 của `TASK_FIX66.md`).
- **Chưa `git push`**, chờ Claude review.
