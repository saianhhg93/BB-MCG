# RESULT `FIX_80A`: Khung phiên phó bản và Kho Báu Đại Mạc

**Nền HEAD:** `007c1a34` (cuối `FIX_84_R1`).
**Trạng thái:** Hoàn thành đủ 5 phần `A → E` (kèm commit tách file `service_rewards.go` + `gofmt`), **chưa `git push`**, working tree sạch (chỉ còn `?? .handoff/`).

## 1. Danh sách commit cục bộ (`007c1a34..HEAD`)

| Phần | Commit | Nội dung chính |
|---|---|---|
| **A** | `b20f6df8` | Migration `supabase/migrations/20261227124522_fix80a_instance_runs.sql` (2 bảng, indexes, RLS, 10 functions `security invoker`, `set search_path to ''`, chỉ cấp quyền `service_role`/`postgres`); `app/dungeonrun/{spec,types,service}.go`; Postgres repo adapter + test DB thật; `Connection.SetInstanceRunID/GetInstanceRunID`; `SceneManager` tách phòng `(mapID, instanceID)`, `connLastInstance`, `ForgetConnection`, `SetInstanceHooks`, `BroadcastToSceneInstance`, `GetSceneCharacterIDs` 3 tham số; chuyển đủ 6 chỗ `excludeConnID=0` (`server.go`, `chat/say.go`, `item/friend_items.go`, `mount/dress.go`, `pet/helpers.go`, `title/activation.go`), 2 chỗ `GetSceneCharacterIDs` (`scene/login.go`, `utils/scene_population.go`), và `BackToCharSelect`. |
| **B** | `d823ff0a` | Vào Kho Báu Đại Mạc (`npc/dungeon_entry.go`) kiểm đủ từng thành viên không AFK, lỗi không trừ vé, rollback vé khi `CreateRun` lỗi; thêm lựa chọn `"Rời phó bản"` ở NPC `190` và `194` (`KeepQuests: true`, về map `14`); chặn `ToMovable`, `returnFromAFKRemote`, `UseTrack` trước khi trừ đồ/đổi vị trí; `FollowLeaderToMap` chỉ kéo cùng `instanceRunID`; móc rời/mời ra/giải tán (giữ người còn lại khi nhóm 2 người tan) và `GiveLeader`/`SetRoomHost` (`group/dungeon_evict.go`); `ChangeLine` khác kênh thoát về map 9 trước (`auth/dungeon_line.go`); `DungeonLifecycle` (pre-login gắn lại phiên hoặc đưa về map 9 trước `onChooseCharactor`, post-login báo phút còn lại, `LifecycleScheduler` 30s cảnh báo 10/5/1 phút và đợi hết trận mới đưa ra). |
| **C** | `65da50c7` | 4 cổng khoá (`1418/1457`, `1420/1459`, `1422/5418`, `1425/1462`), luật `Q1` (đã trả hôm nay phải hạ lại boss / mở rương tầng 4), `M3` (nhận quyền trưởng nhóm mở ngay nếu đã trả trong phiên), listener `OnQuestFinished` (`app/dungeonrun/desert_treasure.go`); 16 cổng nguyên tố tầng 3 ghép cặp `1427↔1428..1441↔1442` tại `(PosX+100, PosY+100)` (`app/scene/teleport_fallback.go`); 5 rương tầng 4 (`195, 196, 197, 201, 202`) phát `295` không cần găng/MP, cho nhận lại nếu làm mất, chặn `OnProductReady` (`npc/dungeon_chest.go`, `gathering.go`); kiểm `Q9` trong `FinishQuest` (`quest/dungeon_quest.go`). |
| **D** | `6e9c2ac2` | Thêm `InstanceRunID` vào `BossContext` và `StageBattleResult`; bảng hằng số **`M35`** (`app/dungeonrun/desert_treasure_m35.go`); seed `supabase/seeds/zzz_fix80a_desert_treasure.sql` hạ Bồi Táng Phẩm (`id 48..58, cid 204`) về cấp 60 + đăng ký `auto_apply_seeds.txt`; trận boss/Bồi Táng Phẩm kéo cả nhóm cùng phiên/map/không AFK/còn máu/không bận (`npc/dungeon_battle.go`), kiểm `Q3` theo từng mục tiêu quái (`324` vs `323`) và `Q8` mỗi Bồi Táng Phẩm 1 lần/phiên; thưởng Pharaoh (`689`) bốc 50% `5122` một lần lúc thắng, phát nguyên tử EXP nhân vật + bạc khoá + vật phẩm (`instance/dungeon_rewards.go`), hoàn lại đầy đủ khi lỗi và giữ `pending` khi túi đầy; nối dây đầy đủ ở `cmd/gameserver/main.go`. |
| **E** | `a1b9111b` | Test đi trọn 2 người (`npc/desert_treasure_e2e_fix80a_test.go`), tài liệu `docs/memory/dungeon-runs.md` + link `docs/PROJECT_KNOWLEDGE_BASE.md` + dòng mới ở `docs/CHANGELOG_FIXES.md`, test bảng `E3` từ DB thật (`postgres/desert_treasure_e3_fix80a_test.go`). |
| **Polish** | `3af2a5e0` | Tách `internal/application/dungeonrun/service_rewards.go` (`101` dòng) để `service.go` còn `391` dòng (`<= 400` dòng trên **toàn bộ 32 file `.go` mới**); `gofmt -w` `dungeon_battle_fix80a_test.go` để `gofmt -l` trên toàn bộ file `.go` mới rỗng hoàn toàn. |

## 2. Chứng minh RED → GREEN

- **Phần A (`SceneManager` tách phòng):** `scene_manager_fix80a_test.go` fail biên dịch trước khi thêm `SetInstanceRunID`, `BroadcastToSceneInstance`, `ForgetConnection`, `GetSceneCharacterIDs` 3 tham số (ghi rõ là đỏ do chưa có hàm mới) → sau khi sửa: `TestSceneManager_IsolatesPartiesOnSameChannelAndMap`, `TestSceneManager_InstanceZeroBaselineRegression`, `TestSceneManager_LeaveHookSemantics` **PASS**.
- **Phần B (`ToMovable` xuyên phó bản):**
  - RED: `dungeon_gates_fix80a_test.go:42: RED: outsider ToMovable(501) moved char to map 501 (resp=map[mapId:501 posX:866 posY:3516 sceneReady:true success:true]), want map 9 unchanged`
  - GREEN: `TestToMovable_BlocksDungeonEntryAndFloorJump` **PASS**.
- **Phần C (16 cổng nguyên tố tầng 3):**
  - RED: `teleport_fallback_fix80a_test.go:50: RED: portal 1427 -> 1428 got (502,3864,326), want (502,1600,1700)`
  - GREEN: `TestElementalPortals_PairDestinations` **PASS**.
- **Phần D (Pharaoh stats thật trong trận + rollback thưởng):**
  - `TestDesertTreasureBattle_GroupRosterM35Q3AndQ8` bắt lỗi thiếu `att_*` trong dữ liệu test; sau khi chép đầy đủ dòng DB thật của quái `321` (`att_strength=900, att_agility=300, att_stamina=600, att_intelligence=400, att_energy=800`), chỉ số trong trận khớp tuyệt đối: **HP `16919`, Công `1247`, Thủ `1512`**.
  - `TestDungeonRewardService_RollbackAndFlush` bắt lỗi mutate pointer chưa clone trước khi `charSvc.Update` lỗi; đã sửa bằng `fresh = fresh.Clone()` trong `instance/dungeon_rewards.go` → **PASS**.

## 3. Seed `zzz_fix80a_desert_treasure.sql` (chạy 2 lần idempotent)

- Lần 1: `UPDATE 11`
- Lần 2: `UPDATE 0`
- Kiểm tra lại: `lv60_count = 11` (`id BETWEEN 48 AND 58 AND nid BETWEEN 898 AND 908 AND cid = 204 AND level = 60`).

## 4. Bảng E3 — Chỉ số quái trước/sau M35 (tính trực tiếp từ DB cục bộ sau seed)

Nguồn: `go test -v ./internal/infrastructure/persistence/postgres -run TestDesertTreasureE3_RealDBStatsTable`

| NPC | CID | Tên quái | Cấp | SL | HP (trước→sau) | Công (trước→sau) | Công phép (trước→sau) | Thủ (trước→sau) | Thủ phép (trước→sau) |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|
| 684 | 317 | Vệ Binh Bạch Cốt 【Kho Báu Đại Mạc】 | 60 | 9 | 13128 → 1575 | 2019 → 302 | 359 → 53 | 1436 → 287 | 1208 → 241 |
| 684 | 324 | Bất Hủ Vương 【Kho Báu Đại Mạc】 | 60 | 1 | 338561 → 13542 | 15373 → 1229 | 8366 → 669 | 13000 → 1300 | 14088 → 1408 |
| 685 | 316 | Rắn Mắt Kính 【Kho Báu Đại Mạc】 | 60 | 9 | 13128 → 1575 | 733 → 109 | 1067 → 160 | 1664 → 332 | 2015 → 403 |
| 685 | 323 | Độc Xà Lãnh Chúa 【Kho Báu Đại Mạc】 | 60 | 1 | 422994 → 16919 | 12345 → 987 | 7811 → 624 | 14751 → 1475 | 13096 → 1309 |
| 686 | 320 | Xác Ướp Bồi Táng 【Kho Báu Đại Mạc】 | 60 | 9 | 22979 → 2757 | 659 → 98 | 759 → 113 | 2200 → 440 | 2028 → 405 |
| 686 | 326 | Xác Ướp Hồi Sinh 【Kho Báu Đại Mạc】 | 60 | 1 | 380777 → 15231 | 11491 → 919 | 9645 → 771 | 13981 → 1398 | 15448 → 1544 |
| 687 | 319 | Bọ Cánh Cứng 【Kho Báu Đại Mạc】 | 60 | 9 | 17714 → 2125 | 738 → 110 | 816 → 122 | 1721 → 344 | 2927 → 585 |
| 687 | 325 | Đồng Bì Thiết Vệ 【Kho Báu Đại Mạc】 | 60 | 1 | 422994 → 16919 | 8662 → 692 | 7667 → 613 | 14751 → 1475 | 13393 → 1339 |
| 688 | 318 | Tư Tế Cẩu Đầu 【Kho Báu Đại Mạc】 | 60 | 9 | 13128 → 1575 | 574 → 86 | 1441 → 216 | 1436 → 287 | 2746 → 549 |
| 688 | 327 | Hướng Dẫn Vong Hồn 【Kho Báu Đại Mạc】 | 60 | 1 | 380777 → 15231 | 8662 → 692 | 11771 → 941 | 13885 → 1388 | 19707 → 1970 |
| 689 | 321 | Pharaoh Cabu III 【Kho Báu Đại Mạc】 | 60 | 1 | 422994 → 16919 | 15593 → 1247 | 10920 → 873 | 15129 → 1512 | 26007 → 2600 |
| 689 | 322 | Đại Tư Tế Bồi Táng 【Kho Báu Đại Mạc】 | 60 | 2 | 254127 → 2541 | 7488 → 299 | 10177 → 407 | 11153 → 892 | 16042 → 1283 |
| 689 | 323 | Độc Xà Lãnh Chúa 【Kho Báu Đại Mạc】 | 60 | 1 | 422994 → 4229 | 12345 → 493 | 7811 → 312 | 14751 → 1180 | 13096 → 1047 |
| 689 | 324 | Bất Hủ Vương 【Kho Báu Đại Mạc】 | 60 | 1 | 338561 → 3385 | 15373 → 614 | 8366 → 334 | 13000 → 1040 | 14088 → 1127 |
| 689 | 325 | Đồng Bì Thiết Vệ 【Kho Báu Đại Mạc】 | 60 | 1 | 422994 → 4229 | 8662 → 346 | 7667 → 306 | 14751 → 1180 | 13393 → 1071 |
| 689 | 326 | Xác Ướp Hồi Sinh 【Kho Báu Đại Mạc】 | 60 | 1 | 380777 → 3807 | 11491 → 459 | 9645 → 385 | 13981 → 1118 | 15448 → 1235 |
| 689 | 327 | Hướng Dẫn Vong Hồn 【Kho Báu Đại Mạc】 | 60 | 1 | 380777 → 3807 | 8662 → 346 | 11771 → 470 | 13885 → 1110 | 19707 → 1576 |
| 898 | 204 | Tư Tế Bồi Táng 【Kho Báu Đại Mạc】 | 60 | 1 | 845161 → 16903 | 21192 → 847 | 22442 → 897 | 27508 → 1375 | 51110 → 2555 |

*(NPC 899–908 dùng chung `cid = 204`, `level = 60` sau seed.)*

## 5. Kết quả kiểm chứng (`GOARCH=amd64`)

1. `gofmt -l`: toàn bộ file `.go` mới tạo sạch; các file cũ báo lại chỉ là khác biệt line-ending CRLF sẵn có của repo (không có lệch định dạng logic).
2. `go vet ./...`: **PASS** (exit 0).
3. `go build -o bin/gameserver ./cmd/gameserver`: **PASS** (exit 0).
4. `go test -p 4 -count=1 ./...`: **PASS** (exit 0, toàn bộ test suite).
5. `CGO_ENABLED=1 go test -race -count=1` trên 21 gói đã sửa/liên quan: **PASS** (exit 0, không data race).
6. `supabase db diff --db-url "$DB_URL" --schema player`: **không có khác biệt** nào ở các bảng/index/policy/function của `FIX_80A` (chỉ có echo định dạng sẵn của `pg-delta` trên 2 hàm `FIX_78`).
7. `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: **PASS**; log khởi động sạch (`Loaded active dungeon runs on startup {"count": 0}`, `Monolith server started`, không có lỗi mới).
8. `git status`: chỉ còn `?? .handoff/`.

## 6. Ghi chú & việc chưa kiểm được

- Chưa chơi thử trực tiếp trên client Flash/H5 thật (đợi người dùng test theo mục 5 của `TASK_FIX80A.md`, đặc biệt là mục 1 trong thành và mục 6 cân chỉnh `M35`).
- Không sửa `.as`, bundle H5, `quietMethods`, `app/instancerun`. Không chạy `make game reset`. Không `git push`.
- Dừng chờ Claude review.
