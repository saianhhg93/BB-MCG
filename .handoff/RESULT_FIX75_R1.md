# RESULT_FIX75_R1

- **Commit:** `4e867b57` (`test(combat): stabilize catch order and tighten FIX_75 HitIndex and creature debuff assertions (FIX_75_R1)`)
- **Base commit:** `7db2f070`
- **Branch:** `main` (chỉ commit cục bộ, **không** `git push`, **không** amend, **không** đưa `.handoff/` vào commit)
- **Phạm vi:** Chỉ sửa 3 file `*_test.go`, **0** thay đổi mã chạy, DB, `.as`, H5, tài liệu hay `quietMethods`.

## Các thay đổi (`R1`–`R4` theo mục 1 `.handoff/REVIEW_FIX75.md`)

1. **`R1` — `internal/application/combat/catch_effects_fix75_test.go` (`132` dòng):**
   - Trong `newFIX75CatchEnv`: đặt `player.Speed = 100` và `enemy.Speed = 10` để cố định thứ tự lượt (tránh hòa `Speed = 0` khiến quái đi trước).
2. **`R2` — `internal/domain/combat/playback_waves_fix75_test.go` (`353` dòng):**
   - Thêm `TestFIX75A_RealBuilderAssignsHitIndexLegacyAndPermille` chạy trực tiếp `NewTurnProcessor` + `ProcessNextActor` với kỹ năng AoE `AttackCount = 3` (`ID = 8899`, 2 mục tiêu `e1`, `e2`) trên **cả** `usePermilleV2 = false` (legacy `turn_builder.go`) và `usePermilleV2 = true` (`turn_builder_permille.go`).
   - Kiểm tra `HitIndex` thực tế của từng mục tiêu đúng `[0 1 2]`, hợp đồng `assertPlaybackContract`, và đúng `3` bước cast, `3` bước đạn, `3` bước trúng (mỗi bước trúng đủ 2 mục tiêu khác nhau), `1` `gfe`.
3. **`R3` — `internal/application/combat/creature_debuff_fix75_test.go` (`395` dòng):**
   - Thay kiểm tra cũ (chỉ `Character` và ép `BuffID = 0`, `BuffEffect = StatusNormal`) bằng vòng lặp kiểm **cả** `ParticipantTypeCharacter` và `ParticipantTypePet` (`isNPC = false`) với kỹ năng `sleepID` và `3152`, giữ nguyên `BuffID > 0` và `BuffEffect` thật từ DB.
   - Xác nhận cả hai đều không có effect nào được gắn (`len(GetEffects) == 0`).
4. **`R4` — `internal/application/combat/creature_debuff_fix75_test.go` (`395` dòng):**
   - Thêm `TestFIX75E_RepresentativeDebuffCombatEffects` kiểm tác dụng thực chiến cho 5 kỹ năng đại diện từ `testdata/fix75_creature_type6_skills.json`:
     - **`3152` (*Nhân Diệt*):** `ProcessTurnStart` trả `HPChange == -1000` (10% của `10000`) và `TickEffID > 0`.
     - **`3485` (*Tâm Long Biến*):** `ProcessTurnStart` trả `MPChange == -180`.
     - **`2054` (*Điệp Khúc Miên Hoa*):** prop `-92` công vật lý; sát thương đánh thường thực tế trước debuff (`> 500`, ~`640–760`) giảm xuống còn `> 0` và `< beforeDmg/5`.
     - **`3603` (*Tuyệt Đối Linh Độ*):** `CanAct == false` và người chơi mất lượt (HP boss không đổi khi đánh).
     - **`5561` (*Khoá Linh Hồn*):** `NoHeal == true` và kỹ năng hồi máu tự thân giữ nguyên `CurrentHP == 5000`.

## Lỗi gặp khi chạy thử & cách xử lý

- Lần chạy đầu `TestFIX75E_RepresentativeDebuffCombatEffects`: panic trong `executeAttack` do `fix75SingleSkillAdapter` không có kỹ năng đánh thường `1001` -> bổ sung `1001` vào `fix75MultiSkillAdapter`.
- Lần chạy hai: `2054` trả `after=0` do `getOrderedActors()` chỉ xếp lượt các actor đã có lệnh trước khi vòng bắt đầu -> gọi `tp.SetCommand` cho **cả** boss lẫn player trước lần `ProcessNextActor()` đầu tiên (áp dụng cho cả `2054`, `3603`, `5561`).

## Kết quả kiểm chứng (`GOARCH=amd64`)

- `gofmt -l` trên 3 file đã sửa: **sạch** (0 file).
- Số dòng: `catch_effects_fix75_test.go` = `132`, `playback_waves_fix75_test.go` = `353`, `creature_debuff_fix75_test.go` = `395` (đều `<= 400`).
- `git diff --name-only` trước commit: chỉ gồm 3 file `*_test.go` trên.
- `go vet ./...`: **exit 0** (0 lỗi).
- `go test -count=100 -run TestFIX75 ./internal/domain/combat ./internal/application/combat`:
  - `ok mcgame-server/internal/domain/combat 0.558s`
  - `ok mcgame-server/internal/application/combat 9.397s`
- `go test -p 4 -count=1 ./...`: **exit 0** (toàn bộ package đều pass).
- `CGO_ENABLED=1 go test -race -count=1 ./internal/domain/combat/... ./internal/application/combat/...`:
  - `ok mcgame-server/internal/domain/combat 1.900s`
  - `ok mcgame-server/internal/application/combat 16.599s`
  - `ok mcgame-server/internal/application/combat/effectmap 1.267s`
