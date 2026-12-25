# `FIX_61`: Thần Khí (`SYS-005`) và 13 dòng dữ liệu mồ côi (`SYS-004`)

**Ngày thực hiện:** 2026-12-25  
**Nền:** `main` tại `d68ca8a60b8040ce9e1ebf90fbee3efd8ebaa0a4` (`FIX_60`)  
**Trạng thái:** Đã triển khai đủ 5 phần (`A, B1, B2, B3, C`), test/vet/gofmt/race đạt, `mcgame-server` rebuild & `Up`; **chờ người dùng thử trong game và Claude nghiệm thu**.

## 1. Tóm tắt thay đổi

### Phần A — Màu hiển thị thần khí chính (`4/7/10/13`)
- Chuyển `DisplayColorAt(level int) int` sang `internal/domain/magicweapon/formulas.go`: `0–3` trắng (`0`), `4–6` xanh lục (`1`), `7–9` xanh dương (`2`), `10–12` tím (`3`), `13–20` cam (`4`).
- `internal/application/magicweapon/upgrade.go` gọi `domainmw.DisplayColorAt(gear.StarLevel)` cho cả `ColorCode` và `properties.color`.
- Test: `internal/application/magicweapon/fix61_color_test.go`.

### Phần B1 — Vòng đời SP trong trận (`Q1`)
- Thêm `SavedSP`, `HasSavedSP`, `PersistedSP()` vào `internal/domain/combat/battle.go`.
- `copyCharStatsToParticipant` (`internal/application/combat/encounter.go`): lưu `SavedSP = c.CurrentSP`, đặt `CurrentSP = MaxSP` (`150` nếu `<= 0`) khi vào mỗi trận.
- `HandleCharacterDisconnect` (`internal/application/combat/service.go:387`) và `BattlePlayEnd` (`internal/presentation/rtmp/handlers/combat/battle.go:463`): chỉ lưu lại `PersistedSP()` / `SavedSP`, không ghi đè hoạt lực trồng cây/câu cá bằng SP trong trận.
- `sendBattleStartCallbacks` (`battle_start_callback.go`): gửi `onUPP {currentSp: target.CurrentSP}` trước `onBattleStart`.
- `sendBattleEndCallbacks` (`group_battle.go:154`): gửi kèm `currentSp: participant.PersistedSP()`.
- Test: cập nhật 2 test disconnect trong `internal/application/combat/service_test.go` và thêm `internal/presentation/rtmp/handlers/combat/battle_sp_fix61_test.go`.

### Phần B2 & B3 — 18 kỹ năng chủ động thần khí (54 ID, cấp 1–3)
- Tạo bảng ID viết tay `artifactDefs` trong `internal/application/combat/artifact_skill_profile.go` (không đoán từ khóa văn bản), `ArtifactSkillProfile` trong `internal/domain/combat/artifact_skill_profile.go`, và executor trong `internal/domain/combat/artifact_skill_executor.go`.
- B2 (12 kỹ năng trưởng thành / 36 ID): `Tuyệt Mệnh` (hạ gục dưới `30/40/50%` HP cả PvP & khi đang phòng thủ, cấm chọn boss, vẫn chịu miễn sát thương/khiên), `Khiên Chế` (boss đủ), `Trấn Áp`, `Phá Quân`, `Thiên Phệ` (`% MaxMP`, trả `hMp`/`rMp`), `Thiên Khiển`, `Độc Thần` (bỏ hẳn trúng độc DoT, giảm kháng hiệu ứng xấu), `Đoạn Không`/`Toái Không` (sát thương ngẫu nhiên đúng khoảng), `Tiêu Lệ` (PvP, trừ SP 1 lần mỗi mục tiêu, trả `hSp`), `Trục Tà`, `Quỷ Phược` (giảm hồi máu trong `tp.heal`). Các hiệu ứng có ghi giảm với boss đều áp dụng `50%` (`Q2`).
- B3 (6 kỹ năng thiên phú / 18 ID): `Họa Địa Vi Lao` (xóa buff có lợi, `StatusBind=120`, miễn sát thương, đơn mục tiêu không đánh phe mình, boss tỉ lệ `50%`), `Thiên Hựu Quang` (khiên `100/150/200% MaxMP`, 3 đòn), `Hỗn Ma Âm` (hôn mê `16`), `Vô Tận Thiên Khung` (giảm `85%` SP kỹ năng thần khí), `Sinh Tử Đồng Lộ` (chuyển sát thương chỉ giữa cặp chủ–pet), `Ngọc Thạch Thiêu` (`+15/25/40%` sát thương gây ra và nhận vào).
- Giữ nguyên 100% đường chạy của pet/quái/nghề; tỉ lệ trúng tung riêng từng mục tiêu; không phát `bid=11500`.

### Phần C — Xóa 13 dòng mồ côi (`SYS-004`)
- Backup đầy đủ 13 dòng vào `logs/fix61_orphan_rows.tsv`.
- Seed mới `supabase/seeds/zzz_fix61_orphan_rows.sql` (kiểm tra khớp `id`, `mid`/`cid` và `NOT EXISTS`), thêm vào cuối `supabase/seeds/auto_apply_seeds.txt`.
- Chạy lần 1: `DELETE 12` (`data_tbl_map_creature`: `1192 → 1180`), `DELETE 1` (`data_tbl_creature_loot`: `1679 → 1678`). Chạy lần 2: `DELETE 0`, `DELETE 0`.

## 2. Kiểm chứng đã chạy (`GOARCH=amd64`)

- `gofmt -l` sạch (0 diff).
- `go vet ./...` PASS.
- `go test -p 4 -count=1 ./...` PASS (148/148 package sau khi thêm `1001` và reset SP cho test mới `TestFIX61_B3_TalentSkillsAndPermilleSmoke`).
- `CGO_ENABLED=1 go test -race -count=1` cho 5 package (`domain/magicweapon`, `application/magicweapon`, `domain/combat`, `application/combat`, `handlers/combat`) PASS (`0` data race).
- Các test pet hiện có (`pet_skill_fix47_test.go`, `attribute_gear_fix48_test.go`, `visual_effects_fix49_test.go`) đạt mà không sửa dòng nào.

## 4. Bản sửa sau review (`R1`, `N1`, `N5`)

- **`R1`:** Tách helper dùng chung `internal/presentation/rtmp/utils/battle_sp_push.go` (`SendBattleStartCharacterSP`, `SendBattleEndCharacterSP`), gọi trước `onBattleStart` ở cả 4 điểm còn thiếu (`handlers/pk/pvp_start.go`, `handlers/activity/boss_daily.go`, `handlers/npc/quest_battle.go`, `handlers/starinstance/click.go`), và gọi `SendBattleEndCharacterSP` trong `EndBattle` (`handlers/combat/battle.go`) sau block lưu nhân vật (chạy cả khi tải/lưu lỗi và trước nhánh `return` WebSocket).
- **`N1`:** Xét `hasDamageImmune(actor.ID)` **trước** `ProcessTurnStart` trong `internal/domain/combat/turn_start.go` để miễn cả độc/lửa kiểu cũ và `HPChange` âm theo lượt trong mọi lượt trói (kể cả lượt cuối).
- **`N5`:** `TurnProcessor.canPaySkill` (`internal/domain/combat/skill_override.go`) kiểm tra SP thần khí có tính giảm giá SP của Vô Tận Thiên Khung.

## 3. Checklist thử trong game (chưa thực hiện)

| Hạng mục | Flash | H5 |
|---|---|---|
| Thăng cấp 3→4, 6→7, 9→10, 12→13: màu đổi đúng | ☐ | ☐ |
| Dùng kỹ năng 3 lần, thanh SP giảm; lần 4 client báo thiếu SP | ☐ | ☐ |
| Thoát trận rồi vào trận mới: SP đầy, dùng lại được | ☐ | ☐ |
| Từng kỹ năng giảm chỉ số: có biểu tượng, biến mất đúng lượt, trận không treo | ☐ | ☐ |
| Thiên Phệ: MP hai bên đổi đúng | ☐ | ☐ |
| Kỹ năng thiên phú của từng nghề (B3) | ☐ | ☐ |
| Trồng cây và câu cá sau trận: hoạt lực không đổi vì trận đấu | ☐ | ☐ |
