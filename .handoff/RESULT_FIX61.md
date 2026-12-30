# BÁO CÁO KẾT QUẢ `FIX_61`: Thần Khí (`SYS-005`) và 13 dòng dữ liệu mồ côi (`SYS-004`)

**Ngày thực hiện:** 2026-12-25  
**Nền (`FIX_60`):** `d68ca8a60b8040ce9e1ebf90fbee3efd8ebaa0a4`  
**Trạng thái:** Đã hoàn tất cả 5 phần (`A, B1, B2, B3, C`), **chỉ commit cục bộ (KHÔNG `git push`)**, chờ Claude nghiệm thu và người dùng thử trong game.

## 1. Các commit cục bộ

| Commit | Hash | Nội dung |
|---|---|---|
| `FIX_60` (nền) | `d68ca8a6` | Bỏ chặn asset Flash/H5 trong `.gitignore` (chỉ thêm `frontend/s/sv/profile/pk/`), commit 59 file (`47` asset + `11` file `FIX_60` + `.gitignore`) |
| `FIX_61(A)` | `c1c37643` | Đổi màu hiển thị thần khí chính ở mốc `4/7/10/13` |
| `FIX_61(C)` | `988d7b13` | Xóa 13 dòng mồ côi (`data_tbl_map_creature` 12, `data_tbl_creature_loot` 1) |
| `FIX_61(B)` | `62ca1074` | Vòng đời SP trong trận (`B1`), 12 kỹ năng trưởng thành (`B2`), 6 kỹ năng thiên phú (`B3`), tài liệu |

## 2. File đã sửa theo phần

- **A:** `internal/domain/magicweapon/formulas.go`, `internal/application/magicweapon/upgrade.go`, `internal/application/magicweapon/fix61_color_test.go`.
- **C:** `supabase/seeds/zzz_fix61_orphan_rows.sql`, `supabase/seeds/auto_apply_seeds.txt` (backup: `logs/fix61_orphan_rows.tsv`).
- **B1/B2/B3:**
  - `internal/domain/combat/`: `battle.go`, `status_effect.go`, `turn_start.go`, `pet_skill_profile.go`, `buff_effects.go`, `buff_reactions.go`, `turn_processor.go`, `turn_builder.go`, `turn_builder_permille.go`, `turn_executor.go`, `artifact_skill_profile.go`, `artifact_skill_executor.go`, `artifact_skill_fix61_test.go`.
  - `internal/application/combat/`: `encounter.go`, `service.go`, `service_test.go`, `skill_adapter.go`, `artifact_skill_profile.go`, `artifact_skill_fix61_test.go`.
  - `internal/presentation/rtmp/handlers/combat/`: `battle.go`, `battle_start_callback.go`, `group_battle.go`, `battle_sp_fix61_test.go`.
  - Docs: `docs/FIX_61_ARTIFACT_SKILLS_AND_ORPHANS.md`, `docs/CHANGELOG_FIXES.md`, `docs/memory/magic-weapon.md`, `docs/memory/battle-combat.md`.

## 3. Kết quả 10 kiểm tra (mục 9)

| # | Phần | Kết quả | Bằng chứng / Output |
|---:|---|---|---|
| 1 | A | **ĐẠT** | `TestFIX61_DisplayColorBreakpoints` (0,3,4,6,7,9,10,12,13,20) và `TestFIX61_UpgradeChangesColorAtThreeToFour` PASS (`ok internal/application/magicweapon 0.365s`). |
| 2 | B1 | **ĐẠT** | `TestFIX61_B1_SPSpendingAndFallback`: 150 SP dùng 3 lần 50 SP (`uSp`: `100`, `50`, `0`), lần 4 đánh thường; chi phí `0.5` = `75` SP. Test disconnect (`service_test.go`) xác nhận `updatedSP == 55` (SP đã lưu). |
| 3 | B1 | **ĐẠT** | `TestFIX61_BattleStartSendsFullSPCallback`: test cả `solo_pve`, `group_pve`, `pvp` gửi `onUPP {currentSp: 150}` trước `onSetCharState`/`onBattleStart`. `TestFIX61_PersistedSPDoesNotUseBattleSP` xác nhận trả `77`. |
| 4 | B2 | **ĐẠT** | `TestFIX61_B2_ExecuteSkill` (29% PvP đang thủ bị hạ gục, 30% không, cấm boss), `TestFIX61_B2_DebuffsBossHalfNoPoisonAndPerTargetRoll` (Độc Thần không trừ HP theo lượt, boss ½ cho Trấn Áp/Quỷ Phược/Độc Thần, đủ cho Khiên Chế), `TestFIX61_B2_MPDrainSPDrainAndRange` (Thiên Phệ `hMp`/`rMp`, Tiêu Lệ trừ SP 1 lần dù `attack_num=2` + `hSp`, Đoạn Không ngẫu nhiên trong khoảng). |
| 5 | B2 | **ĐẠT** | Test Khiên Chế 2 mục tiêu với `BuffRate=50`: xác nhận có seed mà 1 mục tiêu trúng, 1 mục tiêu trượt. |
| 6 | B3 | **ĐẠT** | `TestFIX61_B3_TalentSkillsAndPermilleSmoke`: Họa Địa (xóa buff có lợi, trói, miễn sát thương, không trúng phe mình), Thiên Hựu Quang (khiên 1000 MP), Hỗn Ma Âm (ngủ), Vô Tận Thiên Khung (`50 -> 8`), Sinh Tử Đồng Lộ (chỉ chia giữa chủ–pet), Ngọc Thạch Thiêu (`1000 -> 1150` cả gây & nhận), smoke `COMBAT_PERMILLE_V2=1` không panic. |
| 7 | B | **ĐẠT** | `internal/application/combat` PASS toàn bộ (gồm `pet_skill_fix47_test.go`, `attribute_gear_fix48_test.go`, `visual_effects_fix49_test.go` không sửa dòng nào). |
| 8 | B | **ĐẠT** | `assertSafePlayback` trên mọi test: không có `bid == 11500`, hành động cuối là `idle`/`turnBack`/`die`. |
| 9 | C | **ĐẠT** | Backup `logs/fix61_orphan_rows.tsv`: `13` dòng. Run 1: `DELETE 12`, `DELETE 1`. Run 2: `DELETE 0`, `DELETE 0`. Số dòng: `map_creature` `1192 → 1180` (`-12`), `creature_loot` `1679 → 1678` (`-1`). |
| 10 | Chung | **ĐẠT** | `GOFMT_FIXED`, `GOVET_OK`, `go test -p 4 -count=1 ./...` PASS (148/148 package sau sửa test mới `TestFIX61_B3_TalentSkillsAndPermilleSmoke`), `CGO_ENABLED=1 go test -race -count=1` 5/5 pkg PASS (`0` data race). `mcgame-server` rebuild & `Up`. `git status --short` chỉ còn `.handoff/` và 2 file `docs/research/`. |

## 4. Test cũ đã sửa và lý do

- `internal/application/combat/service_test.go` (`TestHandleCharacterDisconnect_...`, dòng `924/954` và `975/1055`): trước đây kiểm tra lưu SP trong trận (`19`). Theo `Q1` của `FIX_61`, khi mất kết nối phải lưu SP đã lưu trước trận (`SavedSP = 55`, `HasSavedSP = true`), nên đã cập nhật assertion thành `charRepo.updatedSP == 55`.

## 5. Thử trong game (người dùng làm, chưa đánh dấu)

DB cục bộ hiện có **0 món thần khí** và **0 kỹ năng thần khí** của người chơi. Nếu bạn đồng ý, mình có thể chạy một lệnh SQL cấp thử 1 thần khí chính + tinh hồn cho **1 nhân vật thử** bạn chỉ định (chưa chạy khi chưa có xác nhận).

| Hạng mục | Flash | H5 |
|---|---|---|
| Thăng cấp 3→4, 6→7, 9→10, 12→13: màu đổi đúng | ☐ | ☐ |
| Dùng kỹ năng 3 lần, thanh SP giảm; lần 4 client báo thiếu SP | ☐ | ☐ |
| Thoát trận rồi vào trận mới: SP đầy, dùng lại được | ☐ | ☐ |
| Từng kỹ năng giảm chỉ số: có biểu tượng, biến mất đúng lượt, trận không treo | ☐ | ☐ |
| Thiên Phệ: MP hai bên đổi đúng | ☐ | ☐ |
| Kỹ năng thiên phú của từng nghề (B3) | ☐ | ☐ |
| Trồng cây và câu cá sau trận: hoạt lực không đổi vì trận đấu | ☐ | ☐ |

## 6. Sai khác nhỏ so với kế hoạch

1. Các điểm vào `onBattleStart` nằm ngoài thư mục mục 7 (`handlers/pk/pvp_start.go`, `handlers/activity/boss_daily.go`, `handlers/npc/quest_battle.go`, `handlers/starinstance/click.go`) chưa sửa để tuân thủ đúng phạm vi mục 7; chỉ sửa `handlers/combat/battle_start_callback.go` (dùng chung cho PVE đơn, tổ đội và PvP ngẫu nhiên).
2. `TestFIX61_B3_TalentSkillsAndPermilleSmoke` lần đầu bị panic vì thiếu skill `1001` trong mock `artSkillGetter` khi `hero.CurrentSP == 0` rơi về đánh thường; đã thêm `1001` và reset `hero.CurrentSP = 150` trước smoke `COMBAT_PERMILLE_V2=1`.
3. `go test -race` cần thêm `$env:CGO_ENABLED='1'`. Rebuild `mcgame-server` bằng `docker compose --env-file docker/.env -f docker/docker-compose.yml up -d --build mcgame-server` vì `sh` không có trong PATH PowerShell.
