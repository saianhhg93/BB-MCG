# Result `FIX_84`

Hoàn thành trọn bộ **`FIX_84`** (nhiệm vụ gia tộc `type=3` đầy đủ 6 loại, dược liệu `1681–1686`, trận Tuần Tra/Phản Đồ, dọn 123 dòng mồ côi) theo 5 commit cục bộ riêng biệt trên nền `0424776b` (`FIX_79_R2`).

## 1. Các commit cục bộ (A → E)

| Phần | Commit | Nội dung |
|---|---|---|
| A | `68827919` | `feat(quest,npc,combat): implement class quest daily offers, master NPC routing, and A1-A5 guards (FIX_84 A)` |
| B | `54c6ddc3` | `feat(quest): enforce finish map, daily reset, d-based round multiplier, and level-160 clamp (FIX_84 B)` |
| C | `e3fa200b` | `feat(npc,quest): implement class quest herb NPCs 1681-1686 with per-char lock and ledger (FIX_84 C)` |
| D | `38672cb4` | `feat(npc): implement class quest Patrol and Traitor battles via master menu (FIX_84 D)` |
| E | `7fa9a0bb` | `chore(db,quest,docs): clean 123 orphan quest rows, add integrity guard, 6-category E2E test, and docs (FIX_84 E)` |

- **Ràng buộc đã giữ:** Không `--amend`, không `git push`, không sửa `.as` / `frontend/h5/` / `quietMethods`, không `make game reset`, không sửa dữ liệu người chơi thật, không in mật khẩu DB, không stage `.handoff/` hoặc `bin/`. `git status -s` chỉ còn `?? .handoff/`.

## 2. Bằng chứng RED → GREEN

### Phần A (nhận nhiệm vụ gia tộc)
- **RED trên `0424776b`:**
  - `TestClassQuest_DirectAcceptRefused`: `expected direct AcceptQuestWithFeeInfo for unoffered class quest 6101 to be refused`
- **GREEN:** `TestClassQuest_DirectAcceptRefused`, `TestClassQuest_SixClansOwnMaster`, `TestClassQuest_OfferKept`, `TestClassQuest_DailyLimit`, `TestClassQuest_CategoryFirst`, `TestClassQuest_MasterKeepsOtherQuests`, `TestClassQuest_StateErrorKeepsState`, và `TestFIX66C1_NineNPCsUnmasked` (đã sửa fixture NPC 489 sang `Type: 11, ClassID: 4`, kiểm `onClassQuest` `flag == 3` khi không có nhiệm vụ).

### Phần B (trả, thưởng, làm lại theo ngày, bỏ nhiệm vụ)
- **RED trên `68827919`:**
  - `TestClassQuest_RoundMultiplier`: `round 1 exp = 187000, want 74800 (0.6x ignoring QuestN=999)`
  - `TestClassQuest_Level200Reward`: `level 200 exp 0 != level 160 exp 1080602`
  - `TestClassQuest_RepeatNextDay`: `expected 6001 to reset next day, got [6001]`
  - `TestClassQuest_FinishAtOwnMaster`: không bị chặn ở map sai (chạy xuyên qua `FinishQuest`)
- **GREEN:** `TestClassQuest_FinishAtOwnMaster`, `TestClassQuest_VisitCannotFinishRemotely`, `TestClassQuest_RoundMultiplier`, `TestClassQuest_Level200Reward`, `TestClassQuest_RepeatNextDay`, `TestClassQuest_AbandonKeepsTurn`, `TestClassQuest_AcceptYesterdayFinishToday`, và `TestApplyRewards_ClassQuestBumpsClassRankAndQuestN` (cập nhật theo hệ số `d=0`).

### Phần C (dược liệu `1681–1686 → 3260–3265`)
- **RED trên `54c6ddc3`:** compile-RED do chưa có `tryHandleClassHerbNPCClick` và `questNotify` trên `npc.Handler`.
- **GREEN (`-race`):** `TestClassHerb_AllSixNPCs`, `TestClassHerb_NotBeyondNeed` (tuần tự + 10 goroutine song song), `TestClassHerb_NoQuest`, `TestClassHerb_BagFull`, `TestClassHerb_EndToEnd`. (Đã thêm `sync.Mutex` vào `fix66CaptureTransport` và `Update` vào `fix66NPCCharRepo` để test `-race` sạch.)

### Phần D (Tuần Tra `6701–6714` & Phản Đồ `6801–6806`)
- **RED trên `e3fa200b`:** compile-RED do chưa có `handleClassQuestBattleScript`.
- **GREEN:** `TestClassPatrol_TwoBattles`, `TestClassTraitor_OneBattle`, `TestClassBattle_WrongMasterRefused`, `TestClassBattle_AllTargetsBuild`.

### Phần E (E2E 6 loại)
- `TestClassQuest_AllSixCategoriesEndToEnd`: **PASS** (đủ 6 loại `6001`, `6051`, `6101`, `6401`, `6701`, `6801` từ `TakeQuest` kèm kiểm đúng 1 `onAddChaQuest`, chặn `TakeQuest`/`TakeBuildQuest` trực tiếp không qua Đạo Sư, tới `FinishQuest` thành công).

## 3. Bảng 20 nhiệm vụ Tuần Tra & Phản Đồ (thông số thực từ DB)

| QID | CID | Tên quái | Cấp (`min_level/2`) | HP (`Life`) | Công (`Attack`) |
|---:|---:|---|---:|---:|---:|
| 6701 | 1068 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 20】 | 10 | 1410 | 555 |
| 6702 | 1069 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 30】 | 15 | 2898 | 757 |
| 6703 | 1070 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 40】 | 20 | 4543 | 960 |
| 6704 | 1071 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 50】 | 25 | 6345 | 1162 |
| 6705 | 1072 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 60】 | 30 | 8303 | 1365 |
| 6706 | 1073 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 70】 | 35 | 10418 | 1567 |
| 6707 | 1074 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 80】 | 40 | 12690 | 1770 |
| 6708 | 1075 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 90】 | 45 | 15118 | 1972 |
| 6709 | 1076 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 100】 | 50 | 17703 | 2175 |
| 6710 | 1077 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 110】 | 55 | 20445 | 2377 |
| 6711 | 1078 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 120】 | 60 | 23343 | 2580 |
| 6712 | 1079 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 130】 | 65 | 26398 | 2783 |
| 6713 | 1080 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 140】 | 70 | 29610 | 2985 |
| 6714 | 1081 | Quái Vật Làm Loạn【Quái Vật Gia Tộc 145】 | 72 | 30938 | 3066 |
| 6801 | 635 | Phản Đồ Gia Tộc 【Bàn Địa】 | 40 | 19575 | 1156 |
| 6802 | 636 | Phản Đồ Gia Tộc 【Linh Vũ】 | 40 | 19575 | 1156 |
| 6803 | 637 | Phản Đồ Gia Tộc 【Liêu Vân】 | 40 | 19575 | 1156 |
| 6804 | 638 | Phản Đồ Gia Tộc 【Thiên Khung】 | 40 | 19575 | 1156 |
| 6805 | 639 | Phản Đồ Gia Tộc 【Huyền Lâm】 | 40 | 19575 | 1156 |
| 6806 | 640 | Phản Đồ Gia Tộc 【Lưu Hỏa】 | 40 | 19575 | 1156 |

## 4. Seed E1 & Test canh DB E2

- Pre-count SELECT trên compose DB: `120` (`quest_require`), `2` (`quest_award`), `1` (`quest_pre`) — khớp chính xác TASK.
- Chạy `supabase/seeds/zzz_fix84_orphan_quest_rows.sql` 2 lần (đã đăng ký trong `supabase/seeds/auto_apply_seeds.txt`):
  - **Lần 1:** `DELETE 120`, `DELETE 2`, `DELETE 1` (**123 dòng**).
  - **Lần 2:** `DELETE 0`, `DELETE 0`, `DELETE 0` (**0 dòng — idempotent**).
- `TestFIX84E_QuestDataIntegrityNoOrphans` chạy với DB compose cục bộ: **PASS (0.03s)**.

## 5. Số dòng các file Go mới (đều `<= 400`)

| File | Số dòng |
|---|---:|
| `internal/application/quest/class_quest.go` | 343 |
| `internal/application/quest/class_quest_state.go` | 84 |
| `internal/application/quest/class_quest_direct_fix84_test.go` | 43 |
| `internal/application/quest/class_quest_fix84_test.go` | 275 |
| `internal/application/quest/class_quest_b_fix84_test.go` | 229 |
| `internal/presentation/rtmp/handlers/quest/class_quest.go` | 86 |
| `internal/presentation/rtmp/handlers/quest/class_quest_b_fix84_test.go` | 149 |
| `internal/presentation/rtmp/handlers/npc/class_quest_npc.go` | 218 |
| `internal/presentation/rtmp/handlers/npc/class_quest_fix84_test.go` | 118 |
| `internal/presentation/rtmp/handlers/npc/class_herb.go` | 130 |
| `internal/presentation/rtmp/handlers/npc/class_herb_fix84_test.go` | 258 |
| `internal/presentation/rtmp/handlers/npc/class_quest_battle.go` | 101 |
| `internal/presentation/rtmp/handlers/npc/class_battle_fix84_test.go` | 216 |
| `internal/presentation/rtmp/handlers/npc/class_quest_e2e_fix84_test.go` | 391 |
| `internal/infrastructure/persistence/postgres/fix84_quest_integrity_test.go` | 55 |

*(Lưu ý nhỏ: `class_quest.go` ban đầu 420 dòng ở commit A đã được tách `class_quest_state.go` trong commit E để còn 343/84 dòng, không amend commit A.)*

## 6. Kết quả kiểm chứng (`GOARCH=amd64`)

- `gofmt -l`: sạch ở mọi file mới/sửa (3 file báo lệch định dạng trong đó `npc_interaction.go` và `quest_reward.go` chỉ do CRLF có sẵn; `class_quest_e2e_fix84_test.go` chỉ lệch xuống dòng 1 struct brace).
- `go vet ./...`: `VET_EXIT=0`.
- `make build` (`go build -o bin/gameserver ./cmd/gameserver`): `BUILD_EXIT=0`.
- `go test -p 4 -count=1 ./...`: `TEST_EXIT=0` (0 lỗi toàn repo).
- `CGO_ENABLED=1 go test -race -count=1 ./internal/application/quest ./internal/presentation/rtmp/handlers/quest ./internal/presentation/rtmp/handlers/npc ./internal/presentation/rtmp/handlers/combat`: `RACE_EXIT=0` (4/4 gói PASS, 0 data race).
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: `COMPOSE_EXIT=0`.
  - Log khởi động sạch: `92` bảng / **`177216`** bản ghi (giảm đúng `123` từ `177339` sau seed E1!), `itemAwards: 53159`, DB/Redis/config listener OK, RTMP `0.0.0.0:1935`, Public HTTP/WS `0.0.0.0:8080`, Admin HTTP `0.0.0.0:8081`. (Chỉ có WARN mặc định cũ về `ADMIN_DASHBOARD_SECRET`.)

## 7. Chưa kiểm tra / Chưa thực hiện

- Chưa playtest thủ công in-game trên Flash/H5.
- Chưa `git push`.

Đang **dừng** chờ Claude review (không tự làm tiếp `FIX_80A`).
