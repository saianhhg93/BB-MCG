# RESULT_FIX74 — Hiệu ứng kỹ năng trong trận (`dc/` + `ac/effectmap/`)

- **Kiểm tra trùng số mã:** Mã mới nhất trên `git log` (`736a9729`) và `docs/CHANGELOG_FIXES.md` là `FIX_69`. Chưa có `FIX_74` nên giữ nguyên mã **`FIX_74`** nhất quán trên toàn bộ commit, tài liệu và báo cáo này.
- **Nền:** HEAD `736a9729` (1 commit sau `972340a1`; `git diff 972340a1..736a9729 -- internal/domain/combat/playback_rounds.go` rỗng).
- **Ràng buộc đã tuân thủ:** Không `git push`, không sửa DB / `.as` / H5 / `quietMethods`, không tải thêm file, không stage `.handoff/`, không có comment trong thân file `.go` mới, mọi file `.go` mới `<= 400` dòng.

---

## 1. Danh sách commit cục bộ (đúng thứ tự Phần A → B → Tài liệu → Test bổ sung)

1. `56cafba8` — `feat(combat): split bullet and global effect playback steps (FIX_74 A1-A3)` (11 files changed, +1223/-16)
2. `e6c7bc7e` — `feat(combat): emit per-target support skillEff and global effects (FIX_74 A4)` (9 files changed, +498/-74)
3. `5dba3e77` — `feat(combat): add effectmap skill visual resolver and wire gamedata adapter (FIX_74 B)` (10 files changed, +4401/-63)
4. `f697ced5` — `docs(combat): document FIX_74 battle animation effects and playback rules` (2 files changed, +42/-4)
5. `dc34597a` — `test(combat): cover remaining class, pet, and artifact modes in FIX_74 playback contract` (1 file changed, +57)

*(Lưu ý: `mcgame-server` đã được dựng lại từ commit `f697ced5` — toàn bộ thay đổi production code. Commit `dc34597a` chỉ thêm unit test trong `support_effects_fix74_test.go`.)*

---

## 2. Tóm tắt triển khai

### Phần A1–A3 (`dc/` & `internal/domain/skill/`)
- `internal/domain/skill/skill.go`: thêm `GlobalEffID int`, `GlobalEffMS int` vào `SkillTemplate`.
- `internal/domain/combat/battle.go`: thêm `GlobalEffMS int` cạnh `GlobalFrontEffID int` trong `BattleAction` (`ToDTO` giữ nguyên xuất `gfe`).
- `internal/domain/combat/playback_effects.go`:
  - Xuất hằng chung `DefaultImpactEffectID = 2080130010008` (dùng chung cho `dc/turn_builder.go` và `ac/effectmap/`).
  - Thêm `skillGlobalEffect`, `skillGlobalEffectFromInfo`, `hasSplitPlaybackEffect`, `collectSingleSkillEffectSegment`, `buildGlobalFrontPlaybackDTO`, `buildGlobalBackPlaybackDTO`, `stripStandaloneEffectFields`.
- `internal/domain/combat/playback_rounds.go`:
  - `BuildPlaybackRounds` dùng `seenGlobal` khử trùng lặp `gfe`/`gbe` theo `(Round, ActorID, ActorPosition, SkillID, effID)`.
  - Tách bước qua cùng hàm `buildMultiTargetSkillRounds` cho cả đơn mục tiêu, đa mục tiêu, đánh nhiều lần, liên kích, phát bắn thêm, pet lặp lại.
  - Thứ tự: Ra chiêu → Toàn sân (`bid = 11500`, `sid = tid = actorPos`, `delay = GlobalEffMS`) → Đạn (`bid = 11500`, bỏ qua `tid < 0`) → Trúng đòn (`hHp`, `cri`, `skillEff` trong `sSObj`) → Theo sau (`idle`/`die`).
  - `collectMultiTargetSkillCluster` dừng khi gặp `TargetID` trùng và `matchesMultiTargetSkillOpener` kiểm thêm `SkillName == first.SkillName`.
  - Kỹ năng không có đạn và không có `gfe` giữ nguyên từng bước như bản cũ (đối chiếu file mẫu `testdata/fix74_playback_invariance_baseline.json` tạo trước khi sửa code).
- `internal/domain/combat/turn_builder.go` & `turn_builder_permille.go`: gán `GlobalFrontEffID`, `GlobalEffMS` ở lần đánh đầu tiên của kỹ năng (kể cả trượt), không gán cho đánh thường / liên kích / phản kích; `resolveActionAttackEffect` dùng `DefaultImpactEffectID`.

### Phần A4 (hồi máu, giải, buff, giảm chỉ số — E4, E5)
- `internal/domain/combat/support_effects.go`: hàm chung `appendSupportStateAction` — cùng phe (gồm bản thân) luôn hiện `skillEff` kể cả khi không đổi trạng thái; khác phe chỉ hiện khi có thay đổi thật sự.
- Bỏ `SkillEffID` khỏi hành động mở chiêu và thêm `GlobalFrontEffID`/`GlobalEffMS` ở `classSkillOpener`, `petSkillOpener` (đồng thời gán `Round: tp.battle.CurrentRound`), và `executeArtifactSupport`.
- Áp dụng `appendSupportStateAction` cho: `executeClassCleanse`, `executeClassRevive` (`reborn` + `skillEff` cùng hành động), `executeClassHealCleanse`, `executeClassBuff`, `executeClassBerserkSoul`, `executeClassDrainMP`, `executeClassHeal`, `executePetSkill` (hỗ trợ), `executeArtifactSupport`.
- Ngoại lệ: `executeClassGuard` hiện `skillEff` trên người được đỡ đòn; `executeClassRandomStrike` hiện 1 lần trên bản thân trước khi gọi chiêu phụ.
- `internal/domain/combat/turn_executor.go`: `executeHealSkill` & `executeBuffOrDebuffSkill` gán `FrontEffID`/`GlobalFrontEffID`/`GlobalEffMS` ở hành động đầu; cùng phe gán `SkillEffID` từng hành động; khác phe gắn `skillEff` vào các hành động do `applySkillBuff` trả về (**không** sửa bên trong `applySkillBuff`).

### Phần B (`ac/effectmap/`, `ac/skill_effects.go`, `ac/skill_adapter.go`)
- Chép nguyên văn 3 file dữ liệu (kiểm SHA-256 trùng khớp 100%):
  - `.handoff/FIX74_skill_effects.json` → `internal/application/combat/effectmap/skill_effects.json` (`8C2AAB1E...`)
  - `.handoff/FIX74_effect_catalog.json` → `internal/application/combat/effectmap/testdata/FIX74_effect_catalog.json` (`401F512F...`)
  - `.handoff/FIX74_active_skills.tsv` → `internal/application/combat/effectmap/testdata/FIX74_active_skills.tsv` (`46B60A63...`)
- `internal/application/combat/effectmap/effectmap.go`: nhúng `//go:embed skill_effects.json`, thứ tự chọn `skills[code_name]` → `elements[hệ]` (chỉ loại sát thương `{1,2,3,4,8,23}`, giữ đạn chỉ loại `{2,4}`) → `types[loại]` → fallback `DefaultImpactEffectID` cho sát thương; bỏ `global` khi `TargetNum < 2`; không đọc trường `name`; JSON hỏng ghi 1 dòng log và dùng fallback.
- `internal/application/combat/skill_effects.go`: kỹ năng bị động (`kind == 2`) để trống mọi hiệu ứng; ghi đè DB độc lập từng trường (`> 0` thắng bảng, `0` dùng bảng, `< 0` cố ý ẩn = `0`); `attack_eff_id` chuyển thẳng từ DB.
- `internal/application/combat/skill_adapter.go`: gỡ `defaultObservedImpactEffect` và `resolveSkillEffectID`, gọi `applySkillEffects(st, tpl)`.

### Tài liệu
- `docs/memory/battle-combat.md`: viết lại mục *Battle Animation Effects* theo luật phát trận của client và bộ chọn `ac/effectmap/`, bỏ thông tin cũ về `data_tbl_skill_effect` / `battle_effect.go` / `3000001–3005999`, ghi rõ bảng JSON là thiết kế của BB-MCG.
- `docs/CHANGELOG_FIXES.md`: thêm dòng `FIX_74`.

---

## 3. Danh sách test cũ đã cập nhật (không xoá)

| File | Thay đổi | Lý do |
|---|---|---|
| `internal/domain/combat/fix45_playback_test.go` | Thay nội dung `assertPlayable` bằng `assertPlaybackContract` mô phỏng bộ đếm `BattleStage.as:830` | Kiểm chặt `bid != 11500` không mang `bullet`/`gfe`/`gbe`, `bid == 11500` mang đúng 1 trường, `bullet` có `tid >= 0`, `gfe`/`gbe` có `delay > 0`, tổng hoàn thành = `len(step)`, không có `buffEff`/`backEff` |
| `internal/domain/combat/battle_test.go` | Bỏ `BulletID: 3003001` khỏi duy nhất test `TestBuildPlaybackRounds_SingleTargetSkillKeepsPairedSkillAndHurt` | Theo luật mới, kỹ năng có đạn đơn mục tiêu bắt buộc tách bước; test này kiểm hành vi ghép cặp cho kỹ năng không có đạn |
| `internal/application/combat/skill_adapter_test.go` | Cập nhật `TestBuildSkillInfoFromGamedata_UsesEffectMapByTypeAndCodeName` (bỏ test `resolveSkillEffectID` cũ đã xoá) | Khớp bộ chọn `effectmap`: `SKILL200043` = `2080130010008`, magic theo loại = `2080130000313`, state-add cùng phe = `2080130000417` |
| `internal/application/combat/pet_skill_fix47_test.go` | Cập nhật kiểm tra `bid == 11500` trong `f.cast()` theo luật bộ đếm mới | Cho phép bước `gfe`/`gbe` hợp lệ (`delay > 0`) và vẫn chặn `bid != 11500` mang trường đặc biệt |

---

## 4. Test mới & số dòng thực tế (`\n`)

| File | Số dòng | Ghi chú |
|---|---|---|
| `internal/domain/combat/playback_effects.go` | **135** | `<= 400`, 0 inline comment |
| `internal/domain/combat/playback_effects_fix74_test.go` | **366** | Ma trận 512 tổ hợp (gồm đường `usePermilleV2` thật), 5 mục tiêu, đa đòn, pet lặp, extra shot, catch/flee |
| `internal/domain/combat/playback_invariance_fix74_test.go` | **118** | Đối chiếu 8 kịch bản không đạn/không `gfe` với `testdata/fix74_playback_invariance_baseline.json` (8.622 bytes) |
| `internal/domain/combat/support_effects.go` | **25** | Helper `appendSupportStateAction` |
| `internal/domain/combat/support_effects_fix74_test.go` | **340** | *Thần Ân Khôi Phục* 4 người (1 đầy máu), giảm chỉ số 3 quái (1 kháng), hồi sinh kèm `reborn`, Guard, RandomStrike, mặc định, `ClassSkillDamageWithHPCost`, `ArtifactSkillDamage`/`Support`, `PetSkillHeal`/`Support`/`Cleanse`/`Revive` |
| `internal/domain/combat/combat_invariance_fix74_test.go` | **81** | Cùng seed `1, 42, 2026` (`usePermilleV2 = true`): HP/MP/SP/buff/người thắng/RNG state trùng khớp |
| `internal/application/combat/effectmap/effectmap.go` | **181** | Bộ chọn `go:embed` |
| `internal/application/combat/effectmap/effectmap_test.go` | **202** | Phủ 3.456/3.456 TSV (`code_name=1265`, `element=44`, `type=2147`, `fallback=0`), kiểm 69 mã catalog + cấm `000463..465`, *Phi Vũ* 6 hệ, *Tấn Tiệp Thủ Hộ* 1 vs 10, `SKILL200043`, JSON hỏng |
| `internal/application/combat/skill_effects.go` | **47** | Ghi đè DB độc lập từng trường, `kind=2` rỗng |
| `internal/application/combat/skill_effects_fix74_test.go` | **74** | Kiểm ghi đè `>0`/`0`/`-1` + `attack_eff_id` + bị động |
| `internal/application/combat/skill_adapter.go` | **375** | Đã giảm từ 397 xuống 375 |
| `internal/domain/combat/playback_rounds.go` | **310** | Đã sửa tại chỗ |

Quét comment thân hàm trên toàn bộ 10 file `.go` mới: **0 inline comment**.

---

## 5. Kết quả kiểm chứng (`GOARCH=amd64`)

- `gofmt -l`: **trống (sạch)**
- `GOARCH=amd64 go vet ./...`: **PASS (`VET_EXIT=0`)**
- `GOARCH=amd64 go test -p 4 -count=1 ./...` (sau Phần B, `task-4314`): **PASS (`TEST_EXIT=0`)**
  - `mcgame-server/internal/application/combat/effectmap`: **PASS** (`0.171s`) — `3456` dòng: `code_name=1265`, `element=44`, `type=2147`, `fallback=0`
- `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1 ./internal/domain/skill/... ./internal/domain/combat/... ./internal/application/combat/...` (`task-4314`): **PASS (`RACE_EXIT=0`)**
  - `mcgame-server/internal/domain/combat` — `2.061s`
  - `mcgame-server/internal/application/combat` — `15.370s`
  - `mcgame-server/internal/application/combat/effectmap` — `1.260s`
- `GOARCH=amd64 CGO_ENABLED=0 go build -o bin/gameserver ./cmd/gameserver`: **PASS (`BUILD_EXIT=0`)**
- Kiểm chứng lại sau commit test bổ sung `dc34597a` (`support_effects_fix74_test.go`): `gofmt -l` sạch, `go vet ./...` (`VET_EXIT=0`), `CGO_ENABLED=1 go test -race -count=1 ./internal/domain/combat/...` **PASS (`1.872s`, `RACE_EXIT=0`)**.

---

## 6. Dựng lại container `mcgame-server`

- Lệnh: `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` — **PASS (`DOCKER_EXIT=0`)**
- Log khởi động thực tế:
  - `Game data loaded {"tables": 92, "total_records": 177912}`
  - `Monolith server started {"rtmp_address": "0.0.0.0:1935", "public_http_address": "0.0.0.0:8080", "admin_http_address": "0.0.0.0:8081"}`

---

## 7. Trạng thái Git & Ghi chú

- `HEAD`: `dc34597a` (**không `git push`**).
- `git status --short`: chỉ còn `?? .handoff/`.
- Chưa test trong game (mục 7 của `TASK_FIX74.md` để người dùng thử trên Flash và H5).
- Ghi chú về bảng hiệu ứng: Không tự ý đổi bất kỳ mã nào trong `skill_effects.json`; chờ người dùng thử in-game nếu muốn chỉnh thẩm mỹ ở `FIX_76`.
