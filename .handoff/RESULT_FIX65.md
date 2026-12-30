# RESULT `FIX_65`: bắt pet và vật phẩm bắt pet trong trận

**Ngày hoàn thành:** 2026-12-26
**Nền:** `646ee875` (`FIX_64` Phần 0) → **HEAD:** `6490b14f` (**CHƯA `git push`**)
**Phạm vi:** Trọn bộ Phần A, B, C theo `.handoff/TASK_FIX65.md` (không đụng `FIX_64`, không sửa DB/seed/XML/`.as`/H5 bundle).

## 1. Commit cục bộ

| Phần | Commit | Nội dung |
|---|---|---|
| **A** | `c71c64c3` | `fix(combat): FIX_65 part A - catchable 1-12 difficulty formula and PetCatchPoints` |
| **B** | `fa837309` | `feat(combat): FIX_65 part B - in-battle catch items, buffs, and bag sync callbacks` |
| **C + Docs** | `6490b14f` | `fix(combat): FIX_65 part C - blocked catch feedback, timeout parity, e2e tests, and docs` |

Khoảng commit: `646ee875..6490b14f` (3 commit riêng, không `git push`).

## 2. Tóm tắt thay đổi

### Phần A — Công thức bắt pet mềm, `catchable` 1–12, `PetCatchPoints`, `SelfCatch`
- Đổi tên `PetCatchRateBonus` → `PetCatchPoints` ở `internal/domain/classpassive/passives.go`, `passives_test.go`, `internal/application/classpassive/service.go`, `internal/application/combat/class_passive_effects.go` (`petCatchPoints`), giữ nguyên giá trị `1..10`.
- Thêm struct `CatchRequest` (`ActorID, CreatureEntityID, CreatureLevel, CurrentHP, MaxHP, ItemCatchPoints, ItemCatchRatePct`) cho `CatchHandler.AttemptCatch` trong `internal/domain/combat/pet_actions.go` và cập nhật lời gọi ở `internal/domain/combat/turn_executor.go`.
- Sửa `internal/application/combat/catch.go`:
  - Chỉ chặn khi `Catchable <= 0` (cho phép độ khó `1..12`).
  - Công thức `calculateCatchRateDetailed`: `points = PhucPhap(0..10) + max(ItemCatchPoints, 0)`, `deficit = max(0, difficulty - points)`, `rate = clamp(base + hpBonus ± levelDelta + rateBonusPct - deficit*5, 5, 95)`. Điểm dư không cộng thêm.
  - `SelfCatch` trả về tổng điểm bắt pet (`totalPoints`), không còn trả cấp nhân vật.
- Cập nhật `internal/application/combat/class_passive_fix63_f_test.go` (*Phục Pháp Thuật* 10 cấp → 1–10 điểm; giữ nguyên test *Kích Trí Thuật*) và thêm `internal/application/combat/catch_fix65_part_a_test.go` (kiểm đủ 12 ô bảng §3, độ khó 1/12, sàn 5, trần 95, điểm dư).

### Phần B — 8 vật phẩm bắt pet trong trận, buff & đồng bộ túi đồ
- Chép dữ liệu thật từ DB vào `internal/presentation/rtmp/handlers/combat/testdata/fix65_catch_items.json` (8 item `29, 789, 790, 805, 1480, 1481, 3399, 3400`, 6 skill, 6 buff, quái `608`, nhiệm vụ `30635`).
- Thêm `internal/domain/combat/catch_item.go` (`76` dòng) và `internal/presentation/rtmp/handlers/combat/catch_item.go` (`86` dòng):
  - Đọc chuỗi `item (use_type=3) → skill_id → buff_id` từ `gamedata`, chỉ nhận buff mang prop `27` hoặc `39` (không ghi cứng bảng số trong Go, không mở rộng sang buff khác).
  - Gắn buff lên **nhân vật chủ túi** (kể cả khi pet ra lệnh hoặc target khác) qua `BuffSpec` + `newBuffEffect` + `addShownEffect` (`buffAdd`/`buffDel`).
  - `catchBuffBonuses` lấy **MAX** theo từng prop (`27` và `39`) — hai vật phẩm cùng loại không cộng dồn, vật phẩm yếu hơn không đè vật phẩm mạnh hơn.
  - Chỉ trừ 1 vật phẩm (gồm bản 30 ngày `1480`/`1481`) khi chủ còn sống, trận đang chạy và DB `ConsumeItemStackByID` thành công; dùng lại làm mới số lượt.
  - Chụp `sid`, `slotType`, `slotIndex` **trước** khi xoá/trừ stack và đẩy `onUpChaSlotStackNum` / `onDelCharactorSlot(id, sid)` cho mọi vật phẩm dùng trong trận (gồm cả thuốc hồi phục) qua `rtmputils.SendInventoryChanges` trên **cả** đường `battleUpdateCmd` (`round_support.go`, `commands.go`) lẫn đường hết giờ (`application/battle/timeout_rounds.go`).
- Cập nhật mock/test cũ (`item_executor_fix47_test.go`, `sp_item_fix62_test.go`, `sp_potion_fix62_test.go`) và thêm `catch_item_fix65_part_b_test.go` (`310` dòng) + `catch_timeout_fix65_test.go` (`163` dòng).

### Phần C — Phản hồi khi bị chặn (`rate = -1`, `onSystemMidMsg`), đồng bộ timeout, e2e & tài liệu
- **Callback thông báo được chọn:** `onSystemMidMsg` — đã kiểm trên cả hai client là toast giữa màn hình **không chặn trận** (không mở hộp thoại Alert):
  - Flash: `docs/client/system/CallBackGlobal.as:188`
  - H5: `frontend/h5/assets/main/index.0323f.js` (`I['line']('mid', Q)`)
- Bổ sung `CatchResult.Notice` và `CatchNotice` trong `pet_actions.go`, thu thập trong `turn_executor.go` / `turn_processor.go`, đẩy **riêng tư** cho đúng người bắt trên cả `round_support.go` và `application/battle/timeout_rounds.go`.
- `internal/application/combat/catch.go` trả `Rate = -1` kèm đúng 4 câu thông báo (3 trường hợp đầu **không quay số** RNG):
  - Độ khó 0: `Quái này không thể bắt.`
  - Quái cao hơn quá 5 cấp: `Pet cao hơn bạn 5 cấp, không thể bắt!`
  - Hết chỗ: `Pet đã đầy!`
  - Lỗi lưu pet (`ContractPet`): `Bắt pet không thành công, vui lòng thử lại.` (hoặc `Pet đã đầy!` nếu `errors.Is(err, pkgerrors.ErrInventoryFull)`).
- Bắt trượt bình thường vẫn trả `rate > 0` và không gửi `onSystemMidMsg`. `onAddPet` vẫn giữ nguyên chỉ gửi 1 lần khi hết trận (`combat/battle.go:506`).
- Thêm `internal/application/combat/catch_fix65_part_c_test.go` (`278` dòng, gồm test luồng đầy đủ: nhân vật lớp 2 cấp 150, quái 608, dùng 1481 → bắt được pet 608, nhiệm vụ 30635 thành `1/1`) và `internal/presentation/rtmp/handlers/combat/catch_feedback_fix65_part_c_test.go` (`177` dòng, gồm `stack 2→1→0` trên đường thường, thuốc hồi máu `+300` HP + đồng bộ túi, bị chặn vs trượt vs bắt được không gửi `onAddPet` giữa trận, hết hạn 10 lượt của `1481`).
- Cập nhật tài liệu: `docs/memory/battle-combat.md`, `docs/memory/class-passive-skills.md` (sửa mô tả *Phục Pháp Thuật* thành điểm năng lực bắt Pet), `docs/CHANGELOG_FIXES.md`.

## 3. Kiểm chứng & build

- **`gofmt` (24 file của `FIX_65`):** `GOFMT OK` (đã khôi phục các file ngoài phạm vi trước đó bị `gofmt` chạm tới; `git status` sạch).
- **Giới hạn độ dài file mới (`<= 400` dòng):**
  - `internal/domain/combat/catch_item.go`: `76` dòng
  - `internal/presentation/rtmp/handlers/combat/catch_item.go`: `86` dòng
  - `internal/application/combat/catch_fix65_part_a_test.go`: `186` dòng
  - `internal/application/combat/catch_fix65_part_c_test.go`: `278` dòng
  - `internal/application/battle/catch_timeout_fix65_test.go`: `163` dòng
  - `internal/presentation/rtmp/handlers/combat/catch_item_fix65_part_b_test.go`: `310` dòng
  - `internal/presentation/rtmp/handlers/combat/catch_feedback_fix65_part_c_test.go`: `177` dòng
- **`GOARCH=amd64 go vet ./...`:** PASS (`VET ALL OK`).
- **`GOARCH=amd64 go test -p 4 -count=1 ./...`:** toàn bộ các package khác PASS ngay lượt đầu; 2 test mới của Phần C đã sửa setup (`SetCharacterRepository` + `PetMaxNum: 36` và reset `CurrentHP = 400` / thứ tự kiểm thuốc trước khi chạy 10 lượt bắt) rồi PASS.
- **`GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1` (6 gói đã sửa):**
  - `internal/domain/classpassive`: PASS (`1.369s`)
  - `internal/application/classpassive`: PASS (`1.767s`)
  - `internal/domain/combat`: PASS (`1.685s`)
  - `internal/application/battle`: PASS (`1.909s`)
  - `internal/application/combat`: PASS (`12.788s`)
  - `internal/presentation/rtmp/handlers/combat`: PASS (`1.740s`)
- **Rebuild `mcgame-server`:** `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` thành công, container khởi động lại và kết nối DB/Redis bình thường.

## 4. Ghi chú còn lại

- Chưa `git push` — chờ Claude nghiệm thu `FIX_65` và bạn test in-game trên Flash/H5 theo checklist mục 7 của `TASK_FIX65.md`.
- Lưu ý: `catch_fix65_part_c_test.go` và `catch_feedback_fix65_part_c_test.go` được sửa ở lượt chạy lại cuối; `go test -race` đã xác nhận PASS cho cả 2 gói chứa chúng.
