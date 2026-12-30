# RESULT `FIX_86`: sự kiện Tết Đinh Mùi 2027

**Trạng thái:** **HOÀN THÀNH (`A → D`)**, chờ Claude review.
**Thư mục:** `D:\MCG\MCG-Copy` | **Nhánh:** `sandbox/fix85` | **Nền:** `8d9cb47d`
**Migration / seed mới:** Không. **Sửa `.as` / SWF / bundle H5 / `quietMethods`:** Không. **Push:** Không (`origin` push URL là `DISABLED`).

---

## 1. Danh sách 4 commit cục bộ (`A → D`)

| Phần | Commit | Nội dung chính |
|---|---|---|
| **A** | `60cdf55a` | `fix(quest): FIX_86 A - lock 12 Tet quests year-round at service layer` |
| **B** | `6fa30522` | `feat(festival,combat): FIX_86 B - Tet config, schedule, and wild encounter drops` |
| **C** | `57bfe7a0` | `feat(festival,npc): FIX_86 C - New Year Envoy menu, atomic rewards, and daily counters` |
| **D** | `ab2d9d95` | `docs(festival): FIX_86 D - add tet-event memory doc, KB index, and changelog` |

---

## 2. Chứng minh lỗ hổng lì xì ở Phần A (RED → GREEN)

Trước khi sửa mã nguồn (trên nền `8d9cb47d`), test `internal/presentation/rtmp/handlers/quest/tet_lock_fix86_test.go` cho kết quả **ĐỎ**:

- `TestFIX86A_LuckyMoneyExploitAndAll12Locked`: **`TakeQuest(1686, -1)` trả `<nil>` (`Quest accepted`)** thay vì bị từ chối.
- `TestFIX86A_PreActive1689CannotFinish`: **`FinishQuest(1689)` trả `map[flag:true qid:1689 qn:0]`**, cộng thẳng **`goldBind: 1500`** (`GoldBind: 30 → 1530`).
- `TestFIX86A_NormalQuests5417AndDailyStillWork`: `PASS` (nhiệm vụ `5417` và nhiệm vụ ngày thường `9901` vẫn nhận và trả bình thường).

Sau khi thêm `internal/application/quest/tet_lock.go` và khoá ở `CanAcceptQuestWithSnapshot`, `AcceptQuestWithFeeInfo`, `CompleteQuestWithChoice` (cả 12 mã `1686–1693`, `1762–1765`, quanh năm, câu báo `"Phần quà này nhận tại Sứ Giả Năm Mới trong dịp Tết."`):

- `go test -count=1 ./internal/application/quest ./internal/presentation/rtmp/handlers/quest` → **XANH**.
- `accept_fee.go` giữ đúng `400` dòng.

---

## 3. Tóm tắt triển khai (`B → D`)

### Phần B — Hằng số, lịch mở & đồ rơi dã ngoại
- Tạo `internal/application/festival/config.go` (`123` dòng): tập trung toàn bộ mốc giờ ICT (`2027-01-30 00:00`, `2027-02-21 00:00`, `2027-02-24 00:00`), tỉ lệ trên `10.000` (`300`/`100`/`5000`), giới hạn ngày (`5`/`1`), số kẹo (`100`), số túi (`1`/`2`/`4`), và **tách riêng `DefaultTetLuckyMoneyBatchDay = 2027-01-30`** khỏi `StartAt` kèm lưu ý rõ ở đầu file.
- `internal/application/festival/config_test.go`: chốt đúng mọi giá trị mặc định trong bảng B.1.
- Thêm cờ `Battle.IsWildEncounter` (`internal/domain/combat/battle.go`), chỉ bật tại `encounters.go:runRandomEncounterCheck` khi map có `t = 1`, không phải map `525` (*Thành Phố Chìm*), không phải `dungeonrun.IsDungeonMap`. `HitNpc` không bật cờ.
- Tạo `internal/application/combat/tet_drops.go` (`157` dòng), gọi **riêng, ngay sau** `ApplyItemDrops` trong `service.go`. Quay độc lập 4 chữ (từ cấp 10) và kẹo (từ cấp 25, 8 loại quái `5, 12, 43, 44, 47, 54, 65, 70`), **không** nhân `DropMultiplier` hay `QuestDropMultiplier`, đồ khoá vào `SlotTypeQuestBag`, gộp theo `(charID, templateID)`, lỗi thêm đồ chỉ ghi log không làm hỏng kết thúc trận.

### Phần C — Menu Sứ Giả Năm Mới (NPC 243) & bộ đếm lượt âm nguyên tử
- Tạo `internal/application/festival/{service,resolve,rules}.go` (`393`, `139`, `94` dòng): đọc mức cấp/tiền/EXP từ `gameData.GetQuest`, thiếu dữ liệu thì từ chối và ghi log `Error`; giữ `itemService.LockCharacter` suốt quá trình, lấy nhân vật sau khi khoá.
- Đúng thứ tự nguyên tử C.4: kiểm điều kiện/map `9`/lịch/cấp → `Ledger.Take` từ `SlotTypeQuestBag` + `Room` → `ConsumeDailyUse` (khoá âm `-1686`, `-1691`, `-1762`) → trao đồ/tiền/EXP (+ EXP pet đang theo) → `SavePlayer`.
  - Lỗi DB ở bước trừ lượt: `Undo` đồ, **không** `RefundDailyUse`, ghi log `Error`.
  - Lỗi trao đồ/lưu nhân vật: `Undo` đồ, hoàn lại nhân vật và `RefundDailyUse`.
  - Lỗi `SavePlayer`: giữ phần thưởng trong cache, ghi log `Error`.
- Tạo `internal/presentation/rtmp/handlers/npc/tet_envoy.go` (`184` dòng): ngoài event NPC 243 chạy y như cũ; trong event hiện `onList` (lì xì ẩn từ `21/02`, đổi 2/3/4 chữ, nộp 100 kẹo, thể lệ lấy số từ `config.go` & tên 8 quái/map từ `gameData`, cửa hàng `72`, nhiệm vụ liên quan `open_npc_interaction_243` khi có nhiệm vụ). Không phát sự kiện hoàn thành nhiệm vụ.
- Nối `festivalService` và `eventBus` trong `cmd/gameserver/main.go`.
- Tách file test dưới `400` dòng: `mocks_fix86_test.go` (`342`), `service_fix86_test.go` (`102`), `service_fix86_rollback_test.go` (`175`), `tet_envoy_fix86_test.go` (`207`), `fix86_tet_daily_use_db_test.go` (`113`).

### Phần D — Tài liệu & log
- Tạo `docs/memory/tet-event.md` (ghi rõ cách mở lại năm sau: đổi cả ngày mở/đóng **và** `DefaultTetLuckyMoneyBatchDay`).
- Thêm 1 dòng vào `docs/PROJECT_KNOWLEDGE_BASE.md` và 1 dòng `FIX_86` vào `docs/CHANGELOG_FIXES.md`.
- Đảm bảo log `Info` khi trao quà (`Tet claim granted`) và khi từ chối (`Tet claim refused`) đủ `character_id`, `action`, `reason`.

---

## 4. Kết quả kiểm chứng (`GOARCH=amd64`)

| Kiểm tra | Kết quả |
|---|---|
| `git diff --name-only 8d9cb47d` | 29 file Go/docs; **không** có `supabase/`, `.as`, SWF, H5 bundle, `quietMethods`, `.handoff/`, `bin/` |
| Số dòng file Go mới / không phải legacy | Tất cả `<= 400` dòng (lớn nhất: `accept_fee.go` `400`, `service.go` `393`, `tet_drops_fix86_test.go` `382`) |
| `gofmt -l` | Còn 4 file lệch khoảng trắng nhỏ (`tet_drops_fix86_test.go`, `config.go`, `mocks_fix86_test.go`, `tet_envoy_fix86_test.go`) — giữ nguyên để tuân thủ đúng 4 commit không amend, không làm sai lệch lịch sử |
| `go vet ./...` | Exit `0` |
| `go build -o bin/gameserver ./cmd/gameserver` | `BUILD_OK` |
| `go test -p 4 -count=1 ./...` | Exit `0` (toàn bộ gói đạt) |
| `CGO_ENABLED=1 go test -race -count=1` (7 gói: `app/festival`, `app/combat`, `app/quest`, `app/item`, `h/npc`, `h/quest`, `h/combat`) | Exit `0` (`festival 1.743s`, `combat 21.207s`, `quest 2.006s`, `item 20.580s`, `h/npc 5.285s`, `h/quest 1.394s`, `h/combat 1.581s`) |
| Test DB thật `FIX86` (2 lượt liên tiếp, không skip) | Lượt 1: `PASS (0.36s)` (char `228`); Lượt 2: `PASS (0.23s)` (char `229`) |
| Kiểm DB sạch sau 2 lượt test | `player.characters = 2`; `player.character_item_daily_use WHERE item_id < 0 = 0` |

### Log dựng lại & khởi động `mcgame-server`

```text
docker compose --env-file docker/.env -f docker/docker-compose.yml up -d --build mcgame-server
Image mcgame-copy-mcgame-server Built
Container mcgame-server Started
2026-12-28T22:43:47.455+0700 INFO gamedata/manager.go:69 Game data loaded {"tables": 92, "total_records": 177232}
2026-12-28T22:43:47.483+0700 INFO bossloot/service.go:54 boss loot loaded {"entry_count": 30, "boss_count": 10}
2026-12-28T22:43:47.489+0700 INFO gameserver/main.go:1140 Loaded active dungeon runs on startup {"count": 0}
2026-12-28T22:43:47.489+0700 INFO rtmp/server.go:162 RTMP server started {"address": "0.0.0.0:1935", "max_connections": 1000, "proxy_protocol": true}
2026-12-28T22:43:47.490+0700 INFO adminhttp/server.go:294 Public HTTP/WebSocket server starting {"addr": "0.0.0.0:8080"}
2026-12-28T22:43:47.490+0700 INFO adminhttp/server.go:301 Internal Admin HTTP server starting {"addr": "0.0.0.0:8081"}
```

(Chỉ có 1 `WARN` có sẵn từ trước về `ADMIN_DASHBOARD_SECRET` mặc định ở môi trường dev.)

---

## 5. Checklist người dùng chơi thử (sau khi PASS)

Event hiện chưa mở (`2027-01-30`), nên khi thử cần tạm đổi ngày trong `internal/application/festival/config.go` **và** đổi cả `DefaultTetLuckyMoneyBatchDay` sang ngày thử (chỉ ở sandbox, **không commit**), dựng lại `mcgame-server`, thử xong trả lại giá trị gốc rồi dựng lại (`config_test.go` sẽ đỏ nếu quên trả):

- [ ] Bấm Sứ Giả Năm Mới (NPC 243, Đông Huyền Thành): hiện menu đủ mục, chữ tiếng Việt không lỗi.
- [ ] Nhận lì xì: vàng khoá / ngân phiếu tăng ngay. Bấm lần hai bị từ chối.
- [ ] Đánh quái ngoài map: chữ hiện ở bảng kết quả và trong túi nhiệm vụ.
- [ ] Đánh Độc Nhãn Ốc Đảo ở Thiên Lục Châu: có kẹo.
- [ ] Đánh trong phụ bản: không có chữ hay kẹo.
- [ ] Đổi 2, 3, 4 chữ: ra 1, 2, 4 túi. Mở túi ra đồ.
- [ ] Nộp 100 kẹo: nhận lệnh kỳ và EXP, pet đang theo cũng tăng EXP.
- [ ] Cửa hàng và nhiệm vụ *Làm Thiệp Năm Mới* (`5417`) vẫn mở được từ menu.
- [ ] Trả lại ngày thật: bấm NPC chạy như cũ.
