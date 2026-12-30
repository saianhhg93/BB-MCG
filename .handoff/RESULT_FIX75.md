# RESULT_FIX75 — Hiệu ứng pet, quái, boss, độc/cháy, bắt pet, gom đợt đánh (`D1 = a`)

- **Nền:** HEAD `07e403a3` (working tree sạch, chỉ còn `?? .handoff/`).
- **Ràng buộc đã tuân thủ:** Đúng thứ tự `A → B → C → D → E → tài liệu`, mỗi phần có test riêng đạt rồi mới commit cục bộ. Không `git push`, không stage `.handoff/`, không đổi DB / `.as` / H5 / `quietMethods`.

---

## 1. Danh sách commit cục bộ

1. `711b2a52` — `feat(combat): group multi-target multi-hit skills into waves (FIX_75 A)` (7 files changed, +354/-8)
2. `d2f7c804` — `feat(combat): expand effectmap to 650 skill groups, ticks, and catch effects (FIX_75 B)` (4 files changed, +608/-22)
3. `50390330` — `feat(combat): emit DoT tick visual effects on beginActorTurn (FIX_75 C)` (11 files changed, +186/-1)
4. `88f2af7d` — `feat(combat): emit catch success/fail visual text effects (FIX_75 D)` (4 files changed, +152/-3)
5. `0698826e` — `feat(combat): enable 40 creature debuff skills from buff table (FIX_75 E)` (8 files changed, +3076/-16)
6. `7db2f070` — `docs(combat): document FIX_75 wave playback, ticks, catch effects, and creature debuffs` (2 files changed, +10/-2)

---

## 2. Xác minh SHA-256 dữ liệu gốc (chép nguyên văn)

- `FIX75_skill_effects.json` → `internal/application/combat/effectmap/skill_effects.json`:
  `3c0781c23057b60aaf7acef9959b77c2b923eed5bc3962485fed14c3f5d39416` (**KHỚP**)
- `FIX75_effect_catalog.json` → `internal/application/combat/effectmap/testdata/FIX75_effect_catalog.json`:
  `213c0c92b4cec3aea0b30de02cfd864471a94a665b8eb7e7e36c32ea3b6fbdc1` (**KHỚP**)
- Đã xoá file cũ `internal/application/combat/effectmap/testdata/FIX74_effect_catalog.json`.

---

## 3. Tóm tắt từng phần

- **Phần A (`G1` — Gom đợt đánh):** Thêm `HitIndex int` nội bộ vào `BattleAction` (không xuất `ToDTO`), gán trong `turn_builder.go`, `turn_builder_permille.go`, và `class_skill_damage_heal.go`. Tách logic vào `internal/domain/combat/playback_waves.go` (`wave = max(HitIndex, lastWave[target]+1)`). Giữ `uMp`/`uHp`/`uSp`/`skill`/`frontEff` ở đợt 1 (lấy giá trị chi phí cuối), `gfe` 1 lần cho cả chiêu, chuỗi đơn mục tiêu đổi mục tiêu khi giết vẫn tuần tự. `testdata/fix74_playback_invariance_baseline.json` **không đổi một byte**.
- **Phần B (`G2` — Bảng 650 nhóm):** Mở rộng `effectmap` đọc thêm `ticks` và `catch`, xuất `TickEffect(buffID, status)` và `CatchEffect(success)`. Cập nhật `effectmap_test.go`: `total = 3456` (`code_name = 2140`, `element = 7`, `type = 1309`, `fallback = 0`), catalog `81` mã đúng vai trò, mọi `code_name` trong JSON có trong TSV.
- **Phần C (`G3` — Độc/cháy/chảy máu):** Thêm `TickEffID` vào `BuffSpec`, `StatusEffect`, `TurnStartResult`, `SkillInfo`; thêm `internal/domain/combat/tick_effects.go`. `ProcessTurnStart` chọn nguồn trừ **nhiều HP nhất** (bằng nhau giữ nguồn trước), `beginActorTurn` gắn `skillEff` vào `dotAction.SourceState`. Không hiện khi miễn sát thương, được cứu khỏi chết hoặc chỉ mất MP. Gán sẵn `TickEffID` trong `pet_buff_spec.go` và `populateSkillTickEffects` (`skill_effects.go`).
- **Phần D (`G4` — Chữ bắt pet):** Thêm `EffectID` vào `CatchResult`. `catch.go` gán `effectmap.CatchEffect(true/false)` (`010010`/`010011`) chỉ khi thành công hoặc thất bại thường (`rate >= 0`). Các nhánh chặn `rate = -1` (không bắt được, cấp > +5, kho pet đầy, lỗi lưu) và mục tiêu không hợp lệ giữ `SkillEffID = 0`. Đã cập nhật `catch_feedback_fix65_part_c_test.go` (giữ toàn bộ điều kiện cũ) và thêm `catch_effects_fix75_test.go`.
- **Phần E (`G5` — 40 chiêu giảm chỉ số quái, `D1 = a`):** Thêm `SkillInfo.CreatureDebuff`, `internal/application/combat/creature_debuff.go`, và `internal/domain/combat/creature_debuff.go` (chỉ chạy cho `isCreatureActor()`). Kiểm trên fixture 89 chiêu quái loại 6 thật từ DB (`testdata/fix75_creature_type6_skills.json`):
  - **Đúng 40 chiêu** được bật: `[2043 2049 2051 2054 2078 2081 2082 2087 2386 2388 3127 3129 3151 3152 3156 3334 3445 3448 3452 3482 3485 3520 3539 3566 3567 3603 3616 3631 3641 3643 3663 3790 3981 4744 4891 4955 5133 5561 7011 7054]`.
  - **5 chiêu loại trừ giữ nguyên** (`CreatureDebuff == nil`): `3990`, `4894`, `3984`, `6903`, `2845`.
  - Kiểm `BuffRate * 100` ở 50% (2000 lượt), 10 mục tiêu tung riêng kèm kháng Debuff (mục tiêu kháng không nhận `skillEff`), ngủ bị đánh tỉnh, hết hạn gỡ icon, và nhân vật/pet không đi vào đường `CreatureDebuff`.

---

## 4. Số dòng file `.go` mới & quét inline comment

- `internal/domain/combat/playback_waves.go`: **104** dòng
- `internal/domain/combat/playback_waves_fix75_test.go`: **235** dòng
- `internal/domain/combat/tick_effects.go`: **28** dòng
- `internal/domain/combat/tick_effects_fix75_test.go`: **102** dòng
- `internal/domain/combat/creature_debuff.go`: **38** dòng
- `internal/application/combat/catch_effects_fix75_test.go`: **132** dòng
- `internal/application/combat/creature_debuff.go`: **50** dòng
- `internal/application/combat/creature_debuff_fix75_test.go`: **295** dòng
- Quét inline comment thân hàm: **0 inline comment**.

---

## 5. Kết quả kiểm chứng (`GOARCH=amd64`)

- `gofmt -l`: **trống (sạch)**
- `GOARCH=amd64 go vet ./...`: **PASS (`VET_EXIT=0`)**
- `GOARCH=amd64 go test -p 4 -count=1 ./...`: **PASS (`TEST_EXIT=0`)**
- `GODEBUG=randseednop=0 go test -count=1 ./internal/domain/combat -run 'TestFIX74_CombatInvariance|TestFIX74_PlaybackInvariance|TestFIX75'`: **PASS (`0.360s`)**
- `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1 ./internal/domain/combat/... ./internal/application/combat/... ./internal/presentation/rtmp/handlers/combat/...`: **PASS (`RACE_EXIT=0`)**
  - `internal/domain/combat`: `1.929s`
  - `internal/application/combat`: `17.708s`
  - `internal/application/combat/effectmap`: `1.274s`
  - `internal/presentation/rtmp/handlers/combat`: `1.811s`
- `GOARCH=amd64 CGO_ENABLED=0 go build -o bin/gameserver ./cmd/gameserver`: **PASS (`BUILD_EXIT=0`)**
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: **PASS (`DOCKER_EXIT=0`)**
  - Log khởi động: `Game data loaded {"tables": 92, "total_records": 177912}`, lắng nghe `1935`, `8080`, `8081`.

---

## 6. Trạng thái Git & Lưu ý test trong game

- `HEAD`: `7db2f070` (**không `git push`**).
- `git status --short`: chỉ còn `?? .handoff/`.
- Chưa test trong game (mục 9 của `TASK_FIX75.md` để người dùng thử trên Flash/H5, đặc biệt kiểm chữ bắt pet thành công `010010` có đọc kịp trước khi quái mờ dần và độ khó Thánh Long / Gấu Trúc Vương).
