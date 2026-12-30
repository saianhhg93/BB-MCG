# BÁO CÁO KẾT QUẢ `FIX_63` — Đợt 1 (`A`, `B`, `D`)

**Trạng thái:** Đợt 1 (`A, B, D`) **PASS**; Đợt 2 (`C, E, F` + `N1`, `N2b`) đã sửa `R1`, `R2`, `N4–N6` (`f2fc5f91`) — **chờ Claude review lại**.
**Phạm vi:** Đã thực thi đủ Đợt 1 và Đợt 2 theo `.handoff/TASK_FIX63.md` và `.handoff/REVIEW_FIX63.md`.
- **`git push`:** **KHÔNG thực hiện.**
- **DB / seed / XML / `.as`:** **KHÔNG chỉnh sửa.**
- **`CommonFeaturePropToStat`:** **KHÔNG chỉnh sửa** (prop `15`/`16` xử lý cục bộ trong `internal/application/classpassive`).

---

## 1. Danh sách Commit Cục bộ

| Phần | Commit | Nội dung | Số file |
|---|---|---|---|
| **A** | `6f3ade25` | `fix(classpassive): aggregate class passive skills into character stats (FIX_63 A)` | 9 file (`+686 / -6`) |
| **B** | `428f92dc` | `fix(item,skillgem): push onUPP and onInitViewProp on skill book learn and skill gem changes (FIX_63 B)` | 6 file (`+290 / -0`) |
| **D + Docs** | `7ecd7c2a` | `fix(mail,activity,combat): resolve FIX_62 N2/N7/N9 and document FIX_63 Batch 1 (FIX_63 D)` | 12 file (`+436 / -10`) |

### Chi tiết từng commit

#### `6f3ade25` — Phần A
- `internal/domain/classpassive/passives.go` (157 dòng) & `passives_test.go` (42 dòng): bảng chính xác 13 họ / 112 ID (gồm cả thứ tự không liền nhau `1788`, `1977..1989`, `2175/2177/2176`).
- `internal/application/classpassive/service.go` (189 dòng) & `service_fix63_test.go` (265 dòng): đọc buff DB cho mục 4.1, bảng mô tả cho mục 4.2/4.3, gom theo `code_name` + active override (`3430/3431` đè `3422`, `3432/3433` đè `3423`), xử lý cục bộ prop `15`/`16` -> `PropReduceHurt1/2`, cộng `+50` `PropCriticalDamage` cho `3423` (Q4), trả `0` cho *Phát Hỷ Thuật* và 3 bộ về pet ở Đợt 1.
- `internal/application/classpassive/testdata/passives_db.json`: dữ liệu thật xuất từ `supabase-db` (122 skill, 119 buff).
- `internal/application/skillgem/service.go`: thêm `ActiveGemSkillIDs` (tái dùng điều kiện `on` của `HasActiveGemSkill`).
- `internal/domain/character/equip_stats.go`: kẹp `CurrentHP <= MaxHP` cuối `ApplyEquipmentBonuses`.
- `internal/application/combat/encounter.go`: `char = char.Clone()` trong `buildPlayerParticipant`/`StartPVEBattle` và kẹp `CurrentHP <= MaxHP` trong `copyCharStatsToParticipant`.
- `cmd/gameserver/main.go`: đăng ký `classPassiveService` qua `AddCharacterBonusProvider` sau cả `skillService` và `skillGemService`.

#### `428f92dc` — Phần B
- `internal/application/item/effect_skill_book.go`: đặt `result.RefreshCharacterView = true` sau khi học kỹ năng.
- `internal/application/item/award_grant.go`: đặt `result.RefreshCharacterView = true` ở `case 34` khi `added == true`.
- `internal/presentation/rtmp/handlers/item/reward_callbacks.go`: gửi thêm `SendInitViewProp` sau `SendStatRefreshUPP` khi có `granted_skill_ids`.
- `internal/presentation/rtmp/handlers/skillgem/handler.go`: gọi `pushStatRefresh` (`SendStatRefreshUPP` + `SendInitViewProp`) trong `finish` khi `flag == true`.
- `internal/presentation/rtmp/handlers/item/skill_book_refresh_fix63_test.go` (131 dòng): kiểm sách `type=505` (1725) và hộp `awardType=34` (1745) gửi đúng 1 `onUPP` + 1 `onInitViewProp` với chỉ số mới; thất bại/trùng gửi `0/0`. *(Lưu ý sửa fixture: đổi mẫu hộp `50002` sang `type: 509` để đi qua `awardEffectHandler` và dùng khóa JSON `finalMDefence`.)*
- `internal/presentation/rtmp/handlers/skillgem/stat_refresh_fix63_test.go` (139 dòng): kiểm `skillGemSet` và `skillGemRemove` gửi đúng 1 `onUPP` + 1 `onInitViewProp`; thất bại gửi `0/0`. *(Lưu ý sửa fixture: dùng `memrepo.NewItems(equipItem, bookItem)` để giữ ID `1`/`2`.)*

#### `7ecd7c2a` — Phần D + Tài liệu mục 11
- **`N2`:**
  - `internal/presentation/rtmp/utils/exp_helper.go`: thay `"maxVigor": 110` bằng `char.MaxVigor` (giữ nguyên `maxMovePnt: 110`, `maxAct: 1160`).
  - `internal/presentation/rtmp/handlers/activity/offline_exp.go`: thêm tham số `maxVigor int` vào `sendOfflineCharacterExpRefresh`, truyền `result.Character.MaxVigor` tại `GetOfflineExp`, thay `"maxVigor": 110` bằng `maxVigor`.
  - Test mới: `internal/presentation/rtmp/utils/exp_helper_fix63_test.go` (44 dòng), `internal/presentation/rtmp/handlers/activity/offline_exp_fix63_test.go` (59 dòng).
- **`N7`:**
  - `internal/presentation/rtmp/handlers/mail/artifact_dto_fix62_test.go` (186 dòng): bổ sung `TestFIX63N7_TakeMailArtifactDTOCallbacks` đi qua `Handler.TakeMail` + `appmail.Service` + `appitem.Service` thật và kiểm cả `onCreateEquiptInst` lẫn `onAddCharactorSlot` (không có `preNameType`, `holeNum == 0`, `color == 4`, `colorCode == 5`, `t1 == 4802`).
- **`N9`:**
  - Chép phụ lục bảng ID vào `internal/application/combat/testdata/fix62_skill_ids.md`.
  - Sửa `internal/application/combat/class_skill_fix62_c3_test.go` đọc `filepath.Join("testdata", "fix62_skill_ids.md")` và đổi `t.Skipf` -> `t.Fatalf`.
- **Điều chỉnh dữ liệu mẫu test `TestFIX62B2_R3_LearnedSkillIDsPopulatedViaRealBattleCreation` (`N1` từ review Đợt 1):**
  - `internal/application/combat/class_skill_fix62_b2_revisions_test.go`: sau phép kẹp `CurrentHP <= MaxHP` của Phần A, nhân vật mẫu thiếu điểm thuộc tính (`Stamina: 0, Agility: 0, Spirit: 0`) bị hạ HP tối đa rất thấp sau `RecalculateStats()` nên `p1` chết ngẫu nhiên trước khi cast `6146` (không phải lỗi chập chờn có sẵn). Đã bổ sung `Strength: 100, Agility: 500, Stamina: 500, Spirit: 200`; kiểm chứng đạt **20/20** lần chạy liên tiếp.
- **Tài liệu mục 11:**
  - Tạo `docs/memory/class-passive-skills.md`
  - Thêm liên kết trong `docs/PROJECT_KNOWLEDGE_BASE.md` (`## Battle, Combat & Skills`)
  - Cập nhật `docs/memory/psv-and-skill-gems.md` (`## FIX_63 Update`)
  - Thêm dòng `FIX_63` Đợt 1 trong `docs/CHANGELOG_FIXES.md`

---

## 2. Kết quả kiểm chứng

| Lệnh kiểm tra | Kết quả |
|---|---|
| `gofmt -w` (tất cả file Go đã sửa/tạo) | Đạt |
| Giới hạn dòng (`<= 400`) & không inline comment (14 file Go) | Đạt (max 303 dòng, `comments=0`) |
| `GOARCH=amd64 go vet ./...` | Exit `0` |
| `GOARCH=amd64 go build -o NUL ./cmd/gameserver` | Exit `0` (`VET_BUILD_OK`) |
| `GOARCH=amd64 go test -p 4 -count=1 ./...` | Exit `0` — **`OK_PACKAGES=155`, `FAIL_PACKAGES=0`** |
| `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1` (11 package đã sửa) | Exit `0` — **11/11 PASS, 0 data race** |
| `GOARCH=amd64 go test -count=20 -run TestFIX62B2_R3_... ./internal/application/combat` | Exit `0` (20/20 PASS) |
| `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` | Build & Up thành công |

### 11 package `-race` đã PASS
1. `internal/domain/classpassive`
2. `internal/application/classpassive`
3. `internal/domain/character`
4. `internal/application/combat`
5. `internal/application/item`
6. `internal/application/skillgem`
7. `internal/presentation/rtmp/handlers/item`
8. `internal/presentation/rtmp/handlers/skillgem`
9. `internal/presentation/rtmp/handlers/mail`
10. `internal/presentation/rtmp/handlers/activity`
11. `internal/presentation/rtmp/utils`

### Trạng thái `mcgame-server`
- Container `mcgame-server` (`051653bac459`): `Up`, port `127.0.0.1:2112->2112/tcp`.
- Log khởi động sạch: `Game data loaded` — **`tables: 92`, `total_records: 177912`**; RTMP `0.0.0.0:1935`, Public HTTP/WS `0.0.0.0:8080`, Admin HTTP `0.0.0.0:8081` sẵn sàng.

### Trạng thái `git status`
Chỉ còn các file untracked có sẵn trước task:
- `.handoff/`
- `docs/research/ANIMATIONS_CATALOG_AND_DIFF.md`
- `docs/research/SYSTEMS_DUNGEONS_BOSSES_REFERENCE.md`

---

## 4. Bản sửa Đợt 2 (`R1`, `R2`, `N4–N6`) — Commit `f2fc5f91`

**Commit cục bộ:** `f2fc5f91` — `fix(combat,skillgem): handle mid-battle pet passives, stabilize R2 test, and resolve N4-N6 (FIX_63 Batch 2 rev)` (15 file, `+361 / -165`). **KHÔNG `git push`.**

### Chi tiết các mục đã sửa
- **`R1` (pet gọi ra / đổi giữa trận):**
  - `internal/domain/combat/battle.go`: thêm `BattlePetPairPct int` và `BattlePetPairApplied bool` trên `Participant`.
  - `internal/domain/combat/pet_pair_passive.go` (19 dòng, file mới): `ApplyPetPairPassive()` áp *Phát Hỷ Thuật* (`Attack`, `MagicAttack`, `Speed` và `EffStats`) tối đa **1 lần mỗi trận** và giữ nguyên đến hết trận. Không gọi repository từ `internal/domain/combat`.
  - `internal/domain/combat/turn_executor.go`: gọi `owner.ApplyPetPairPassive()` ngay sau khi `tp.battle.AddParticipant(replacement)` thành công ở cả nhánh đổi pet và nhánh gọi pet mới.
  - `internal/application/combat/class_passive_effects.go` (65 dòng): tách `applyPetClassPassives(ctx, pet, ownerID)` dùng chung cho cả `applyBattleClassPassives` và `ResolveBattlePetSelection`; đặt `player.BattlePetPairPct` trong `applyPlayerClassPassives`.
  - `internal/application/combat/service.go`: gọi `s.applyPetClassPassives(ctx, petParticipant, charID)` trong `ResolveBattlePetSelection`.
  - `internal/application/combat/class_passive_fix63_r1_test.go` (156 dòng, file mới): kiểm đủ 4 tình huống bắt buộc (đổi pet giữa trận; gọi pet khi vào trận tay không; thu về rồi gọi lại không cộng dồn; gọi pet thất bại thì không áp), kiểm cả trường gốc và `EffStats`.
- **`R2` (`TestFIX63E_ElementChain3423BoostsDamageBy1_5x`):**
  - `internal/domain/combat/class_passive_fix63_e_test.go` (148 dòng): đặt `target.ResiCritical = 100`, `target.ResiCriticalPct = 100`, tăng `trials` từ `400` lên `2000`.
  - **Kết quả chạy lặp:** `GOARCH=amd64 go test -count=200 -run TestFIX63E_ElementChain3423BoostsDamageBy1_5x ./internal/domain/combat` → **`ok mcgame-server/internal/domain/combat 10.925s` (200/200 PASS, 0 fail)**.
- **`N4`:** Xuất lại đủ **4.934** kỹ năng từ `data.data_tbl_skill` vào `internal/application/skillgem/testdata/books_db.json`; cập nhật `books_baseline.json` (đúng 7 sách `1727 → 3774`, `2400 → 4931`, `2408 → 4975`, `2409 → 4965`, `2410 → 4976`, `2411 → 4986`, `2412 → 4996`, **0** sách khác đổi) và `char_books_baseline.json`; thêm assertion kiểm 7 sách này trong `books_fix63_test.go`.
- **`N5`:** `internal/application/combat/exp_buff.go` đổi sang phép nhân số nguyên `scaled = scaled * int64(100+pct) / 100`; bổ sung kiểm tra sweep `exp=1..200` ở cấp 7 (`+17%`) kèm sách luyện cấp `2x` trong `class_passive_fix63_f_test.go`.
- **`N6`:** Cập nhật `docs/CHANGELOG_FIXES.md` và `docs/memory/class-passive-skills.md` ghi rõ **mọi nguồn cộng vào `FinalDebuffResiRate`** (không riêng *Thần Hựu* `4786–4788`) đều bắt đầu có tác dụng trong trận.

### Kiểm chứng bản sửa Đợt 2

| Lệnh kiểm tra | Kết quả |
|---|---|
| `gofmt -w`, giới hạn dòng (`<= 156`) & `comments=0` (8 file Go bản sửa) | Đạt |
| `GOARCH=amd64 go test -count=200 -run TestFIX63E_ElementChain3423BoostsDamageBy1_5x ./internal/domain/combat` | Exit `0` — **200/200 PASS (`10.925s`)** |
| `GOARCH=amd64 go vet ./...` | Exit `0` |
| `GOARCH=amd64 go build -o NUL ./cmd/gameserver` | Exit `0` (`VET_BUILD_OK`) |
| `GOARCH=amd64 go test -p 4 -count=1 ./...` | Exit `0` — **`OK_PACKAGES=155`, `FAIL_PACKAGES=0`** |
| `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1` (6 package Đợt 2) | Exit `0` — **6/6 PASS, 0 data race** |
| `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` | Build & Up thành công (`50c19e7f568d`, **92 bảng / 177.912 bản ghi**, `:1935`/`:8080`/`:8081` sẵn sàng) |

---

## 3. Đợt 2 (`C`, `E`, `F` + `N2b`)

### Danh sách Commit Cục bộ Đợt 2

| Phần | Commit | Nội dung | Số file |
|---|---|---|---|
| **C + `N2b`** | `757cd038` | `fix(skillgem,item): resolve skill books 1415/7251/7252, skip sid<=0 gems, and tighten 112-ID test (FIX_63 C)` | 10 file (`+2117 / -33`) |
| **E** | `cf299c0a` | `feat(combat): wire class passive debuff resist, 3423 chain boost, Phat Hy Thuat, and 30% combo cap (FIX_63 E)` | 16 file (`+486 / -35`) |
| **F + Docs** | `f8449821` | `feat(combat): apply pet catch, pet EXP, and pet debuff resist passives and update FIX_63 docs (FIX_63 F)` | 8 file (`+169 / -10`) |

### Chi tiết từng commit Đợt 2

#### `757cd038` — Phần C & `N2b`
- **`N2b`:** Tạo `internal/application/classpassive/testdata/expected_112.json` độc lập với code Go và siết `TestFIX63A_All112DBRowsProduceExactBonuses` so khớp chính xác độ dài map và giá trị mọi thuộc tính (`attack`, `magic_attack`, `defense`, `magic_def`, `max_hp`, `hit`, `dodge`, `combo`, `counter`, `reduce_hurt1/2`, `debuff_resist`, `critical_damage`) cho đủ **112/112** ID.
- **Phần C:**
  - `internal/application/skillgem/books.go` (126 dòng): thêm tiền tố `"Sách Skill Gems - "` (`7251 -> Sid 3422, Cls 2, Level 1`; `7252 -> Sid 3423, Cls 4, Level 1`), override `1415 -> 3422` (`Cls 2, Level 1`), và thêm tie-break tất định `sk.ID < existing.ID` (sửa `1419` từng dao động ngẫu nhiên giữa `3424` và `60601`).
  - `internal/application/skillgem/service.go` (224 dòng): bỏ qua gem đã lưu có `sid <= 0` trong `loadGemsState`.
  - `internal/application/item/effect_skill_book.go` (178 dòng): override `1415 -> 3422` trong `resolveCharacterSkillFromBook`.
  - Test + snapshot thật 199 sách `type=505` từ DB: `internal/application/skillgem/testdata/{books_db.json,books_baseline.json,char_books_baseline.json}`, `books_fix63_test.go` (146 dòng), `internal/application/item/effect_skill_book_fix63_test.go` (134 dòng).

#### `cf299c0a` — Phần E
- `internal/domain/classpassive/passives.go` (165 dòng) & `internal/application/classpassive/service.go` (223 dòng): thêm `CombatEffects` (dùng chung `collectCandidateSkillIDs` + `selectFamilyWinners`, giữ nguyên active override `3432/3433` đè `3423`).
- `internal/domain/combat/debuff_resist.go` (9 dòng, file mới): gộp phép trừ kháng debuff (`propResistDebuff` + `target.DebuffResistPct`) vào hàm chung `debuffLandsOn` cho cả `landsOn`, `classBuffLandsOn`, `artifactLandsOn` — đồng thời giúp *Thần Hựu* (`4786–4788`) bắt đầu có tác dụng trong trận.
- `internal/domain/combat/battle.go`: thêm `DebuffResistPct` và `ElementChainDamageMult` trên `Participant`.
- `internal/domain/combat/class_skill_damage_heal.go`: nhân mức thưởng sát thương chuỗi nguyên tố với `1.5` (`+30% -> +45%`) khi có `3423` (giữ nguyên `50%` kích hoạt và `+20` bạo kích).
- `internal/domain/combat/damage.go`: nâng `MaxComboChance` từ `0.25` lên `0.30` (Q3).
- `internal/application/combat/class_passive_effects.go` (56 dòng ở E, 68 dòng sau F, file mới): gắn `applyPlayerClassPassives` và `applyBattleClassPassives` (*Phát Hỷ Thuật* `2154–2163` chỉ tăng cho Thợ Săn khi có pet riêng còn sống, đồng bộ `EffStats`), giữ diff tối thiểu trên `encounter.go` (+3 dòng, tổng 694), `pvp.go` (+2 dòng, tổng 144), `service.go` (+1 dòng), `cmd/gameserver/main.go` (+1 dòng, tổng 1666).
- Test mới: `internal/domain/combat/class_passive_fix63_e_test.go` (148 dòng) và `internal/application/combat/class_passive_fix63_e_test.go` (199 dòng).

#### `f8449821` — Phần F & Tài liệu mục 11
- `internal/application/combat/class_passive_effects.go` (68 dòng): thêm `petCatchRateBonus` và vòng cộng `PetDebuffResist` chỉ cho pet của chính chủ sở hữu.
- `internal/application/combat/catch.go` (158 dòng): thêm `calculateCatchRateWithBonus` cộng điểm *Phục Pháp Thuật* (`2175, 2177, 2176, 2178–2184`) trước khi kẹp `[5, 95]`, sau các điều kiện chặn `Catchable`/chênh cấp/`HasPetCapacity`; thêm `rng` tùy chọn trên `combatCatchHandler`.
- `internal/application/combat/exp_buff.go` (45 dòng): `buffedPetExp` nhân `1 + %/100` của *Kích Trí Thuật* (`2205–2214`) **sau** hệ số sách luyện cấp, chỉ cho pet của chủ sở hữu.
- Test mới: `internal/application/combat/class_passive_fix63_f_test.go` (122 dòng).
- Tài liệu mục 11 đã cập nhật: `docs/memory/class-passive-skills.md`, `docs/memory/psv-and-skill-gems.md`, `docs/PROJECT_KNOWLEDGE_BASE.md`, `docs/CHANGELOG_FIXES.md` (ghi rõ *Thần Hựu* bắt đầu có tác dụng trong trận và `MaxComboChance = 0.30`).

### Kết quả kiểm chứng Đợt 2

| Lệnh kiểm tra | Kết quả |
|---|---|
| `gofmt -w` (tất cả file Go đã sửa/tạo) | Đạt |
| Số dòng & inline comment (18 file Go Đợt 2) | Toàn bộ file mới/nhỏ `<= 336` dòng, `comments=0` (riêng `encounter.go`: 694 dòng, `main.go`: 1666 dòng là file lớn có sẵn, chỉ thêm 1–3 dòng theo `N3`) |
| `GOARCH=amd64 go vet ./...` | Exit `0` |
| `GOARCH=amd64 go build -o NUL ./cmd/gameserver` | Exit `0` (`VET_BUILD_OK`) |
| `GOARCH=amd64 go test -p 4 -count=1 ./...` | Exit `0` — **`OK_PACKAGES=155`, `FAIL_PACKAGES=0`** |
| `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1` (6 package Đợt 2) | Exit `0` — **6/6 PASS, 0 data race** |
| `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` | Build & Up thành công (`4214be5d65a4`, nạp **92 bảng / 177.912 bản ghi**, `:1935`/`:8080`/`:8081` sẵn sàng) |

### 6 package `-race` Đợt 2 đã PASS
1. `internal/domain/classpassive`
2. `internal/application/classpassive`
3. `internal/domain/combat`
4. `internal/application/combat`
5. `internal/application/skillgem`
6. `internal/application/item`

### Trạng thái `git status`
Chỉ còn các file untracked có sẵn trước task:
- `.handoff/`
- `docs/research/ANIMATIONS_CATALOG_AND_DIFF.md`
- `docs/research/SYSTEMS_DUNGEONS_BOSSES_REFERENCE.md`

---

## 4. Bản sửa Đợt 2 (`R1`, `R2`, `N4–N6`) — Commit `f2fc5f91`

**Commit cục bộ:** `f2fc5f91` — `fix(combat,skillgem): handle mid-battle pet passives, stabilize R2 test, and resolve N4-N6 (FIX_63 Batch 2 rev)` (15 file, `+361 / -165`). **KHÔNG `git push`.**

### Chi tiết các mục đã sửa
- **`R1` (pet gọi ra / đổi giữa trận):**
  - `internal/domain/combat/battle.go`: thêm `BattlePetPairPct int` và `BattlePetPairApplied bool` trên `Participant`.
  - `internal/domain/combat/pet_pair_passive.go` (19 dòng, file mới): `ApplyPetPairPassive()` áp *Phát Hỷ Thuật* (`Attack`, `MagicAttack`, `Speed` và `EffStats`) tối đa **1 lần mỗi trận** và giữ nguyên đến hết trận. Không gọi repository từ `internal/domain/combat`.
  - `internal/domain/combat/turn_executor.go`: gọi `owner.ApplyPetPairPassive()` ngay sau khi `tp.battle.AddParticipant(replacement)` thành công ở cả nhánh đổi pet và nhánh gọi pet mới.
  - `internal/application/combat/class_passive_effects.go` (65 dòng): tách `applyPetClassPassives(ctx, pet, ownerID)` dùng chung cho cả `applyBattleClassPassives` và `ResolveBattlePetSelection`; đặt `player.BattlePetPairPct` trong `applyPlayerClassPassives`.
  - `internal/application/combat/service.go`: gọi `s.applyPetClassPassives(ctx, petParticipant, charID)` trong `ResolveBattlePetSelection`.
  - `internal/application/combat/class_passive_fix63_r1_test.go` (156 dòng, file mới): kiểm đủ 4 tình huống bắt buộc (đổi pet giữa trận; gọi pet khi vào trận tay không; thu về rồi gọi lại không cộng dồn; gọi pet thất bại thì không áp), kiểm cả trường gốc và `EffStats`.
- **`R2` (`TestFIX63E_ElementChain3423BoostsDamageBy1_5x`):**
  - `internal/domain/combat/class_passive_fix63_e_test.go` (148 dòng): đặt `target.ResiCritical = 100`, `target.ResiCriticalPct = 100`, tăng `trials` từ `400` lên `2000`.
  - **Kết quả chạy lặp:** `GOARCH=amd64 go test -count=200 -run TestFIX63E_ElementChain3423BoostsDamageBy1_5x ./internal/domain/combat` → **`ok mcgame-server/internal/domain/combat 10.925s` (200/200 PASS, 0 fail)**.
- **`N4`:** Xuất lại đủ **4.934** kỹ năng từ `data.data_tbl_skill` vào `internal/application/skillgem/testdata/books_db.json`; cập nhật `books_baseline.json` (đúng 7 sách `1727 → 3774`, `2400 → 4931`, `2408 → 4975`, `2409 → 4965`, `2410 → 4976`, `2411 → 4986`, `2412 → 4996`, **0** sách khác đổi) và `char_books_baseline.json`; thêm assertion kiểm 7 sách này trong `books_fix63_test.go`.
- **`N5`:** `internal/application/combat/exp_buff.go` đổi sang phép nhân số nguyên `scaled = scaled * int64(100+pct) / 100`; bổ sung kiểm tra sweep `exp=1..200` ở cấp 7 (`+17%`) kèm sách luyện cấp `2x` trong `class_passive_fix63_f_test.go`.
- **`N6`:** Cập nhật `docs/CHANGELOG_FIXES.md` và `docs/memory/class-passive-skills.md` ghi rõ **mọi nguồn cộng vào `FinalDebuffResiRate`** (không riêng *Thần Hựu* `4786–4788`) đều bắt đầu có tác dụng trong trận.

### Kiểm chứng bản sửa Đợt 2

| Lệnh kiểm tra | Kết quả |
|---|---|
| `gofmt -w`, giới hạn dòng (`<= 156`) & `comments=0` (8 file Go bản sửa) | Đạt |
| `GOARCH=amd64 go test -count=200 -run TestFIX63E_ElementChain3423BoostsDamageBy1_5x ./internal/domain/combat` | Exit `0` — **200/200 PASS (`10.925s`)** |
| `GOARCH=amd64 go vet ./...` | Exit `0` |
| `GOARCH=amd64 go build -o NUL ./cmd/gameserver` | Exit `0` (`VET_BUILD_OK`) |
| `GOARCH=amd64 go test -p 4 -count=1 ./...` | Exit `0` — **`OK_PACKAGES=155`, `FAIL_PACKAGES=0`** |
| `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1` (6 package Đợt 2) | Exit `0` — **6/6 PASS, 0 data race** |
| `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` | Build & Up thành công (`50c19e7f568d`, **92 bảng / 177.912 bản ghi**, `:1935`/`:8080`/`:8081` sẵn sàng) |
