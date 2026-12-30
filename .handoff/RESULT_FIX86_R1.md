# RESULT `FIX_86_R1`: sửa `R1–R4` và dọn `rules.go`

**Trạng thái:** **HOÀN THÀNH**, chờ Claude review lại.
**Thư mục:** `D:\MCG\MCG-Copy` | **Nhánh:** `sandbox/fix85` | **Nền:** `ab2d9d95`
**Commit mới (1 commit, không amend, không push):** `33448bb7` — `fix(festival,npc,combat): FIX_86_R1 - resolve R1-R4 review findings`
**Migration / seed mới:** Không. **Sửa `.as` / SWF / bundle H5 / `quietMethods`:** Không.

---

## 1. Tóm tắt thay đổi theo từng mục

### `R1` — Thứ tự nguyên tử mới trong `executeClaim` (`service.go`, `resolve.go`)
1. Kiểm thời gian, map `9`, mẫu nhiệm vụ/mức cấp, rồi **đếm** đủ đồ trong túi nhiệm vụ (`takeOps`, chưa trừ).
2. `ledger.Room(...)` (không đụng vào đồ).
3. `dailyLimiter.ConsumeDailyUse(...)` (lỗi hoặc hết lượt thì dừng ngay; lỗi DB vẫn **không** `RefundDailyUse`, không cần `Undo`).
4. `ledger.Give` → `ledger.Take` → cộng tiền/EXP & `charRepo.Update` → cộng EXP pet đang theo.
5. `SavePlayer` (lỗi giữ nguyên phần thưởng trong cache, ghi log `Error`).

- Nếu bước 4 lỗi: `ledger.Undo(ctx)`, khôi phục `char`, `RefundDailyUse`, và trả kèm `RollbackError` (`ExtractRollbackLedger`).
- Nếu `ledger.Undo(ctx)` lỗi: ghi log `Error` (`Tet claim Undo failed; manual compensation required`) với `character_id`, `action`, `consumed_items`, `granted_items` và `error` để bù tay.

### `R2` — Cập nhật túi khi hoàn đồ (`tet_envoy.go`, `resolve.go`, `mocks_fix86_test.go`, `tet_envoy_fix86_r2_test.go`)
- Trong `execTetClaimScript`: khi `err != nil`, nếu `appfestival.ExtractRollbackLedger(err)` khác `nil`, gửi `rtmputils.SendLedger(...)` về client trước `onNpcMsg`.
- Sửa `tetTestItemRepo.Create` trong `mocks_fix86_test.go` để luôn cấp ID mới (`r.nextID++`), khớp hành vi DB thật.
- Thêm `TestFIX86R2_Step4RollbackSendsUpdatedBagLedgerToClient` kiểm client nhận `onDelCharactorSlot` cho ID cũ và `onAddCharactorSlot` cho ID mới, không nhận túi/lệnh kỳ bị thu hồi.

### `R3` — `gofmt` & đính chính changelog
- Chạy `gofmt -w` sạch cả 4 file còn lệch (`config.go`, `mocks_fix86_test.go`, `tet_drops_fix86_test.go`, `tet_envoy_fix86_test.go`) và toàn bộ file sửa mới.
- Đính chính dòng `FIX_86` và thêm dòng `FIX_86_R1` trong `docs/CHANGELOG_FIXES.md`.

### `R4` — Test bắt cờ `IsWildEncounter` qua handler thật (`tet_encounter_flag_fix86_test.go`)
- `TestFIX86R4_RandomEncounterOnMap40SetsWildFlag`: đi qua `h.CheckBattleOnMove` ở map `40` (`t=1`) → bắt buộc `b.IsWildEncounter == true`.
- `TestFIX86R4_HitNpcLeavesWildFlagFalse`: đi qua `h.HitNpc(43)` ở map `40` → bắt buộc `b.IsWildEncounter == false`.

### Dọn thêm (`rules.go`) & tài liệu (`docs/memory/tet-event.md`)
- Bỏ nhánh `Format("02/01/2027")` không hợp lệ trong `rules.go`, dùng thẳng `Format("02/01/2006")`.
- Cập nhật mục 4 của `docs/memory/tet-event.md` theo thứ tự nguyên tử mới (`R1`/`R2`).

---

## 2. Chứng minh RED → GREEN (`R1` / `R2`) & mutation test (`R4`)

### `R1` (trước khi sửa `service.go`, trên `ab2d9d95`)
- `TestFIX86R1_CounterAndCreateErrorKeepAllItems/candy_100_preserved`: `before=map[1:100] after=map[]` (mất 100 kẹo!).
- `TestFIX86R1_CounterAndCreateErrorKeepAllItems/letters_preserved`: `before=map[1:1 2:1] after=map[]` (mất 2 chữ!).
- `TestFIX86R1_LimitBagFullCounterErrPreserveIDsAndCounts/limit_reached_6th_exchange`: `before=map[1:1 2:1] after=map[4:1 5:1]` (đổi ID!).
- `TestFIX86R1_LimitBagFullCounterErrPreserveIDsAndCounts/bag_full`: `before=map[901:1 902:1] after=map[903:1 904:1]` (đổi ID!).
- `TestFIX86R1_LimitBagFullCounterErrPreserveIDsAndCounts/counter_db_error`: `before=map[1:1 2:1] after=map[3:1 4:1]` (đổi ID!).
- Sau khi sửa: tất cả **PASS** (cả `-race`).

### `R4` (mutation check trên `encounters.go`)
- Trước khi gỡ: `TestFIX86R4_RandomEncounterOnMap40SetsWildFlag` **PASS**, `TestFIX86R4_HitNpcLeavesWildFlagFalse` **PASS**.
- Gỡ tạm dòng `battle.IsWildEncounter = isWildEncounterEligibleMap(h.gameData, currentMapID)`:
  `FAIL: random encounter on map 40 (t=1) must set IsWildEncounter=true` (`MUTATION_EXIT=1`).
- Hoàn trả `encounters.go`: cả 2 test **PASS** (`0.409s`).

---

## 3. Kết quả kiểm chứng (`GOARCH=amd64`)

| Kiểm tra | Kết quả |
|---|---|
| `gofmt -l` (toàn bộ file Go sửa từ `8d9cb47d`) | **Rỗng** (`GOFMT_EMPTY_OK`) |
| `git diff --name-only 8d9cb47d` | `SCOPE_OK (31 files)` — không có `supabase/`, `.as`, SWF, H5 bundle, `quietMethods`, `.handoff/`, `bin/` |
| Số dòng mọi file Go sửa/mới trong `FIX_86_R1` | Tất cả `<= 400` dòng (lớn nhất: `service.go` `397`, `tet_drops_fix86_test.go` `382`, `mocks_fix86_test.go` `351`) |
| `go vet ./...` | Exit `0` |
| `go build -o bin/gameserver ./cmd/gameserver` | `VET_BUILD_OK` |
| `go test -p 4 -count=1 ./...` | Exit `0` (toàn bộ gói đạt) |
| `CGO_ENABLED=1 go test -race -count=1` (7 gói: `app/festival`, `app/combat`, `app/quest`, `app/item`, `h/npc`, `h/quest`, `h/combat`) | Exit `0` (`festival 1.700s`, `combat 21.424s`, `quest 1.564s`, `item 20.402s`, `h/npc 6.017s`, `h/quest 1.440s`, `h/combat 1.517s`) |
| Test DB thật `FIX86` (2 lượt liên tiếp, không skip) | Lượt 1: `PASS (1.71s)` (char `232`); Lượt 2: `PASS (0.30s)` (char `233`) |
| Kiểm DB sạch sau 2 lượt test | `player.characters = 2`; `player.character_item_daily_use (item_id < 0) = 0`; `public.accounts (fix86%) = 0` |

### Log dựng lại & khởi động `mcgame-server`

```text
docker compose --env-file docker/.env -f docker/docker-compose.yml up -d --build mcgame-server
Image mcgame-copy-mcgame-server Built
Container mcgame-server Started
2026-12-29T06:40:44.448+0700 INFO gamedata/manager.go:69 Game data loaded {"tables": 92, "total_records": 177232}
2026-12-29T06:40:44.456+0700 INFO bossloot/service.go:54 boss loot loaded {"entry_count": 30, "boss_count": 10}
2026-12-29T06:40:44.460+0700 INFO gameserver/main.go:1140 Loaded active dungeon runs on startup {"count": 0}
2026-12-29T06:40:44.461+0700 INFO rtmp/server.go:162 RTMP server started {"address": "0.0.0.0:1935", "max_connections": 1000, "proxy_protocol": true}
2026-12-29T06:40:44.461+0700 INFO adminhttp/server.go:294 Public HTTP/WebSocket server starting {"addr": "0.0.0.0:8080"}
2026-12-29T06:40:44.461+0700 INFO adminhttp/server.go:301 Internal Admin HTTP server starting {"addr": "0.0.0.0:8081"}
```

(Chỉ có 1 `WARN` có sẵn từ trước về `ADMIN_DASHBOARD_SECRET` mặc định ở môi trường dev.)
