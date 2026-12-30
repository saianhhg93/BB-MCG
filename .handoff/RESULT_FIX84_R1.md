# Result `FIX_84_R1`

Hoàn thành trọn bộ lượt sửa **`FIX_84_R1`** (`R1`–`R6`, `M34`) trên nền commit `7fa9a0bb` (`FIX_84`).

## 1. Commit cục bộ

- **Commit:** `007c1a34` — `fix(quest,npc,docs): sync class quest clsData.num, apply M34 battle scaling, and resolve FIX_84 review R1-R6 (FIX_84_R1)`
- **Phạm vi:** `16 files changed, 802 insertions(+), 268 deletions(-)`
- **Ràng buộc đã giữ:**
  - Không `--amend`, không `git push`.
  - Không đổi DB hay seed.
  - Không sửa `.as`, `frontend/h5/`, hay `quietMethods`.
  - Không stage `.handoff/` hoặc `bin/` (`git status -s` chỉ còn `?? .handoff/`).

## 2. Chi tiết sửa lỗi & Bằng chứng RED → GREEN

### R1. `clsData.num` gửi về client sai (`0` thay vì `min(d, 9)`)
- **Cách sửa:** Trong `EnrichQuestDTO` (`internal/application/quest/service.go`), với `type == 3`, đọc `loadClassQuestState` (không gọi `lockChar` để tránh deadlock khi gọi từ `OfferClassQuest`), gán `dto["clsData"] = map[string]interface{}{"num": min(cqSt.D, 9)}`. Lỗi đọc giữ `0` và ghi log cảnh báo. Kẹp `min(st.D, 9)` cả trong `OfferClassQuest`.
- **RED trên `7fa9a0bb`:**
  - `TestFIX84R1_R1_ClassQuestClsDataNumMatchesDailyDone`:
    `class_quest_r1_fix84_test.go:163: onAddChaQuest.clsData.num = 0, want 9`
- **GREEN trên `007c1a34`:** **PASS** (cả `onAddChaQuest` lẫn `InitQuestManager` trả đúng `clsData.num = 9`).

### R2. Giảm chỉ số quái Tuần Tra (`6701–6714`) & Phản Đồ (`6801–6806`) theo M34
- **Cách sửa:**
  - Tách 6 hằng số M34 ngay đầu `internal/presentation/rtmp/handlers/npc/class_quest_battle.go`:
    - Tuần Tra: `classPatrolHPPercent = 20`, `classPatrolAttackPercent = 15`, `classPatrolDefensePercent = 25`.
    - Phản Đồ: `classTraitorHPPercent = 20`, `classTraitorAttackPercent = 25`, `classTraitorDefensePercent = 25`.
  - Tách `launchQuestBattle` trong `internal/presentation/rtmp/handlers/npc/quest_battle.go` để `startQuestBattleForQuest` (23 nhiệm vụ boss `FIX_66`) giữ nguyên 100% hành vi cũ.
  - `startClassQuestBattle` gọi `applyClassQuestBattleScale` sau `BuildCreatureTemplateAtLevel`, chỉ giảm `Life`, `Attack`, `MagicAttack`, `Defense`, `MagicDefense`; giữ nguyên `Speed`, `Hit`, `Dodge`, `Critical`, `MaxMP`, `Level`.
- **RED trên `7fa9a0bb`:**
  - `TestFIX84R1_R2_PatrolAndTraitorBattleStatsScaled`:
    `class_battle_fix84_test.go:258: patrol 6701 MaxHP = 3858, want 771 (20% of 3858)`
- **GREEN trên `007c1a34`:** **PASS** (cả `6701` Tuần Tra, `6801` Phản Đồ đều khớp chính xác tỉ lệ trong trận thật; boss `FIX_66` `1940` giữ nguyên chỉ số gốc).

### Bảng 20 trận thật từ dữ liệu DB (`data.data_tbl_creature`) — Gốc → Sau giảm M34

*(Nạp đủ `life = 3500`, `att_*`, `apt_*`, `prop_*`, `grow_base = 1.0`, `q_level = 3` từ DB thật vào `TestClassBattle_AllTargetsBuild`.)*

| QID | CID | Cấp | Máu gốc → Sau giảm | Công gốc → Sau giảm | Thủ gốc → Sau giảm |
|---:|---:|---:|---:|---:|---:|
| 6701 | 1068 | 10 | 3858 → 771 | 1886 → 282 | 1531 → 382 |
| 6702 | 1069 | 15 | 7930 → 1586 | 2303 → 345 | 1909 → 477 |
| 6703 | 1070 | 20 | 12431 → 2486 | 2721 → 408 | 2288 → 572 |
| 6704 | 1071 | 25 | 17361 → 3472 | 3139 → 470 | 2667 → 666 |
| 6705 | 1072 | 30 | 22719 → 4543 | 3556 → 533 | 3046 → 761 |
| 6706 | 1073 | 35 | 28506 → 5701 | 3974 → 596 | 3425 → 856 |
| 6707 | 1074 | 40 | 34722 → 6944 | 4392 → 658 | 3804 → 951 |
| 6708 | 1075 | 45 | 41366 → 8273 | 4810 → 721 | 4182 → 1045 |
| 6709 | 1076 | 50 | 48439 → 9687 | 5227 → 784 | 4561 → 1140 |
| 6710 | 1077 | 55 | 55941 → 11188 | 5645 → 846 | 4940 → 1235 |
| 6711 | 1078 | 60 | 63871 → 12774 | 6063 → 909 | 5319 → 1329 |
| 6712 | 1079 | 65 | 72230 → 14446 | 6481 → 972 | 5698 → 1424 |
| 6713 | 1080 | 70 | 81018 → 16203 | 6898 → 1034 | 6077 → 1519 |
| 6714 | 1081 | 72 | 84653 → 16930 | 7066 → 1059 | 6228 → 1557 |
| 6801 | 635 | 40 | 63558 → 12711 | 3013 → 753 | 5169 → 1292 |
| 6802 | 636 | 40 | 63558 → 12711 | 3013 → 753 | 5169 → 1292 |
| 6803 | 637 | 40 | 63558 → 12711 | 3013 → 753 | 5169 → 1292 |
| 6804 | 638 | 40 | 63558 → 12711 | 3013 → 753 | 5169 → 1292 |
| 6805 | 639 | 40 | 63558 → 12711 | 3013 → 753 | 5169 → 1292 |
| 6806 | 640 | 40 | 63558 → 12711 | 3013 → 753 | 5169 → 1292 |

### R3. Khoá túi đồ chung khi hái thuốc
- Bỏ `classHerbLocks` khỏi `internal/presentation/rtmp/handlers/npc/handler.go` và `lockClassHerb` khỏi `class_herb.go`.
- Dùng `unlock := h.itemService.LockCharacter(characterID)` (đã kiểm không có lời gọi khoá lồng bên trong; `-race` PASS).

### R4. Thông báo hết lượt nhiệm vụ gia tộc
- Trong `tryHandleClassMasterClick` (`npc/class_quest_npc.go`), khi `peek.OutOfTurns`, luôn gửi `onSystemMidMsg(appquest.MsgClassQuestDailyLimit)` kể cả khi Đạo Sư có nhiệm vụ loại khác (`hasOther == true`).
- Đã thêm assertion trong `TestClassQuest_MasterKeepsOtherQuests`.

### R5. Hai test đi đúng đường chạy thật
- `TestClassQuest_RoundMultiplier` (`application/quest/class_quest_b_fix84_test.go`): đi qua `AcceptQuestWithFeeInfo` + `CompleteQuestWithChoice` cho `d = 0` (`QuestN = 999`, `6051`), `d = 9` (`6101`), và `Level = 200` (`6550` khớp `Level = 160` cả EXP lẫn bạc).
- `TestClassQuest_AllSixCategoriesEndToEnd` (`handlers/npc/class_quest_e2e_fix84_test.go` + `class_quest_e2e_helpers_fix84_test.go`): dùng dữ liệu quái thật từ DB, bắt đầu từ `ClickNpc(489)` thật với RNG cố định (không chèn `offer` tay), và Tuần Tra `6701` / Phản Đồ `6801` đi qua menu `onList` → `NpcScript` → kiểm chỉ số sau giảm trong trận thật → kết thúc trận → trả nhiệm vụ.

### R6. Dọn nhỏ
- Chạy `gofmt -w` sạch toàn bộ file `.go` đã sửa/thêm (kể cả `class_quest_e2e_fix84_test.go`).
- Xoá dòng giữ chỗ `_ = predef.QuestTypeClass` và `_ = domainquest.QuestStatusActive` cùng import thừa.
- Sửa `docs/memory/npc-quest-system.md` (đưa dòng `rt=13` về lại dưới `FIX_77`, đổi tên file `class_quest_state.go`, bổ sung R1–R4 & M34) và `docs/CHANGELOG_FIXES.md`.

## 3. Số dòng các file Go mới / sửa chính

| File | Số dòng |
|---|---:|
| `internal/application/quest/class_quest.go` | 343 |
| `internal/application/quest/class_quest_fix84_test.go` | 273 |
| `internal/application/quest/class_quest_b_fix84_test.go` | 262 |
| `internal/presentation/rtmp/handlers/quest/class_quest_r1_fix84_test.go` | 181 |
| `internal/presentation/rtmp/handlers/npc/quest_battle.go` | 255 |
| `internal/presentation/rtmp/handlers/npc/class_quest_battle.go` | 163 |
| `internal/presentation/rtmp/handlers/npc/class_battle_fix84_test.go` | 327 |
| `internal/presentation/rtmp/handlers/npc/handler.go` | 182 |
| `internal/presentation/rtmp/handlers/npc/class_herb.go` | 122 |
| `internal/presentation/rtmp/handlers/npc/class_quest_npc.go` | 218 |
| `internal/presentation/rtmp/handlers/npc/class_quest_fix84_test.go` | 177 |
| `internal/presentation/rtmp/handlers/npc/class_quest_e2e_fix84_test.go` | 246 |
| `internal/presentation/rtmp/handlers/npc/class_quest_e2e_helpers_fix84_test.go` | 223 |

Tất cả file Go mới/chuyên biệt đều `<= 343` dòng, không có inline comment trong thân hàm.

## 4. Kết quả kiểm chứng (`GOARCH=amd64`)

- `gofmt -l`: sạch (trống).
- `go vet ./...`: `VET_EXIT=0`.
- `make build` (`go build -o bin/gameserver ./cmd/gameserver`): `BUILD_EXIT=0`.
- `go test -p 4 -count=1 ./...`: đạt toàn bộ repo sau khi sửa fixture `6550` (`MaxLevel: 200`) trong `TestClassQuest_RoundMultiplier` (chạy lại `application/quest` PASS).
- `CGO_ENABLED=1 go test -race -count=1 ./internal/application/quest ./internal/presentation/rtmp/handlers/quest ./internal/presentation/rtmp/handlers/npc ./internal/presentation/rtmp/handlers/combat`: `RACE_EXIT=0` (4/4 gói PASS, 0 data race).
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: `COMPOSE_EXIT=0`.
  - Log khởi động sạch: `92` bảng / `177216` bản ghi (`itemAwards: 53159`), DB/Redis/config listener OK, RTMP `0.0.0.0:1935`, Public HTTP/WS `0.0.0.0:8080`, Admin HTTP `0.0.0.0:8081`. (Chỉ có WARN mặc định cũ về `ADMIN_DASHBOARD_SECRET`.)

## 5. Chưa thực hiện

- Chưa playtest thủ công in-game trên Flash/H5.
- Chưa `git push`.

Đang **dừng** chờ Claude review lại.
