# RESULT_FIX62 — Đợt 1 (`A, B, C1` + `R1/N1/N6`), Đợt 2 (`C2, C3` + `N3` + `R1–R5`) & Đợt 3 (`C4` + `N12`)

> **Trạng thái:** Hoàn tất đủ cả 3 đợt **`FIX_62`** (`A, B, C1, C2, C3, C4` + `N1/N3/N6/N12` + sửa đủ review Đợt 1 & Đợt 2), đã dựng lại và khởi động `mcgame-server` sạch lỗi.  
> **Dừng chờ review Đợt 3:** **KHÔNG `git push`**.

## 1. Các commit cục bộ (base `8777d425`)

| Commit | Nhãn | Nội dung chính |
|---|---|---|
| `5146a3e9` | `FIX_62(A)` | 20 file: sửa `ToDTO` (`ColorCode > 0` thắng `properties.colorCode`), `upgrade.go` ghi thêm `properties.colorCode`, `display_contract.go` (DTO + record `kind=8`: xóa `preNameType`, `holeNum=0`, giữ `t1..t10`), `login_payload.go` & `gamedata/config.go` dùng `BuildClientItemDTO`, `GetHoleNum` & `application/item/hole.go` từ chối `kind=8`, `adminhttp/send_item.go` bỏ điền lỗ cho `kind=8`, helper `*ForKind` ở 8 điểm ghép tên, `docs/memory/magic-weapon.md` + 4 file test mới |
| `3889c3ee` | `FIX_62(B)` | 26 file: bỏ `SavedSP`/`HasSavedSP`/`PersistedSP()`, thêm `ClampSP` (giữ `0` là `0`), lưu & đẩy SP thật sau trận/disconnect, NPC y sĩ hồi `CurrentSP = MaxSP` + đẩy `currentSp`, mở rộng `ItemHandler.ExecuteItemUse` trả `(hp, mp, sp, consumed)` hỗ trợ 5 thuốc SP (`2427=15, 2430=20, 2431=25, 2568=35, 2569=50`, phát `rSp` trong `tSObj`), bỏ fallback `i1/i2` & không tiêu thụ item 0 hiệu ứng, migration `supabase/migrations/20261225200000_fix62_vigor_daily_reset.sql` (`vigor_reset_date` + atomic `player.spend_vigor` theo `Asia/Ho_Chi_Minh` + cập nhật `player.query_characters_full`), `character.VigorSpender`, `farm.go` & `gathering.go` chuyển sang `SpendVigor`, `docs/memory/farm-life-skill.md` + test |
| `461df6a6` | `FIX_62(C1)` | 13 file: thêm `ClassSkillProfile` + `class_skill_executor.go` chỉ áp dụng khi `actor.EntityType == ParticipantTypeCharacter`, sửa `mapCombatTargetType` (`13 -> TargetTeam`, `14/15 -> TargetSelf`), các file profile theo nghề (`priest`, `hunter`, `warrior_music`) đúng số liệu DB, `Khinh Nhu Chi Âm` (Q3: chỉ trừ MP địch, không cộng MP caster), trừ `use_hp` cho `Xung Kích` & `Hậu Phát Chế Nhân`, regression guard 15 skill & quái/pet/thần khí, `docs/memory/battle-combat.md`, `docs/CHANGELOG_FIXES.md` |
| `e56562e0` | `FIX_62(B)` test follow-up | 3 file test cũ của `FIX_61(R1)` (`pk/pvp_sp_fix61_test.go`, `starinstance/click_sp_fix61_test.go`, `activity/boss_daily_sp_fix61_test.go`) cập nhật kỳ vọng từ `150` sang `CurrentSP` thật (`10` / `45`) |

## 2. Chi tiết kiểm chứng Phần A
- `TestFIX62A_FormatEquipmentDisplayNameForKind` & `TestFIX62A_ToDTOColumnColorCodeWins`: PASS (`internal/domain/item`).
- `TestFIX62A_MainArtifactDTOAndRecordContract`: dữ liệu mẫu đúng như item `296` (`star=13`, `color_code=5`, `properties.color=3`, `properties.colorCode=4`, `properties.preNameType=4`, `t1=4802, t2=4808, t3=4867`) qua cả `BuildClientItemDTO` và `ApplyEquipmentDisplayContract` đều trả `color=4`, `colorCode=5`, không có `preNameType`, `holeNum=0`, giữ nguyên `t1=4802, t2=4808, t3=4867`.
- `TestFIX62A_SubArtifactAndNormalGearContracts`: thần khí phụ không có `preNameType` & `holeNum=0`; trang bị thường màu 5 vẫn giữ `preNameType=5` và `holeNum=2`.
- `TestFIX62A_HoleOperationsRejectArtifacts` & `TestFIX62A_GetHoleNumRejectsArtifact`: từ chối đục lỗ/khảm ngọc/đếm lỗ cho cả thần khí chính và phụ.
- `TestFIX62A_Upgrade12To13WritesColorCodeProperty`: nâng `12 -> 13` ghi cả cột `ColorCode=5`, `properties["color"]=4`, `properties["colorCode"]=5`, reload vẫn ra cam.
- Không chỉnh sửa dữ liệu DB của item `296` hay nhân vật `1`.

## 3. Chi tiết kiểm chứng Phần B
- **Migration & `player.spend_vigor` (đã áp dụng lên `supabase-db`):**
  - File: `supabase/migrations/20261225200000_fix62_vigor_daily_reset.sql` (cột `vigor_reset_date`, hàm `player.spend_vigor(bigint, integer)`, cập nhật `player.query_characters_full`).
  - Kết quả kiểm thử DB trong `BEGIN ... ROLLBACK` (nhân vật `1` giữ nguyên):
    - `spend_25_ok`: `ok=t | vigor=5 | max_vigor=100`
    - `spend_25_fail`: `ok=f | vigor=5 | max_vigor=100`
    - `rollover_spend_25` (ngày cũ): `ok=t | vigor=75 | max_vigor=100`
- **Vòng đời SP & thuốc SP:**
  - `TestFIX62B_BattleStartSendsRealSPCallback`: `0 -> 0`, `42 -> 42`, `10 -> 10`.
  - `TestFIX62B_ClampSPBounds`: kẹp đúng `[-5 -> 0, 0 -> 0, 42 -> 42, 999 -> 150]`.
  - `TestFIX62B_EndBattlePersistsRemainingSP`: lưu & gửi `currentSp: 35` thay vì khôi phục `77`.
  - `TestHandleCharacterDisconnect_EndsActiveBattleAndPersistsStats`: lưu đúng `sp=19`.
  - `TestFIX62B_BattleItemRestoresSPAndEmitsRSP` & `TestFIX62B_UnconsumedItemLeavesSPUntouched`: tăng SP kẹp `MaxSP`, phát `tSObj["rSp"]`.
  - `TestFIX62B_SPPotionsAndNoI1I2Fallback`: `2427=15, 2430=20, 2431=25, 2568=35, 2569=50`; item `2435` trả `(0,0,0,false)` và không bị trừ stack.
  - `TestFIX62B_NpcHealRefillsCharacterSP`: hồi `CurrentSP = 150` và gửi `onUPP {currentSp: 150}`.
  - `TestFIX62B_SpendVigorLeavesCurrentSPUntouched` & `TestHasFarmPlantVigor`: trừ `Vigor`, giữ nguyên `CurrentSP`.
- **Danh sách 6 item `type=501` trước đây ăn nhầm fallback `i1/i2` (đã loại bỏ):**
  - `2435` (Khu Thiên Tán, `i1=2498, i2=2496`)
  - `2436` (Cách Địa Hương, `i1=2498, i2=2496`)
  - `2438` (Thiết Bì Phong Tinh, `i1=2499, i2=2495`)
  - `2439` (Cửu Hoa Ngọc Lộ, `i1=2499, i2=2498`)
  - `2682` (Ma Tính Thạch Dung Thủy, `i1=2605, i2=2606`)
  - `2683` (Lý Tính Băng Dung Thủy, `i1=2606, i2=2605`)
  *(Các món `type=502, use_type=1` là đồ ăn ngoài trận, không dùng qua nhánh hồi máu/mana trong trận.)*

## 4. Chi tiết kiểm chứng Phần C1
- `TestFIX62C1_TargetTypes13_14_15`: `13 -> TargetTeam`, `14 -> TargetSelf`, `15 -> TargetSelf`.
- `TestFIX62C1_CleanseAndElementalCleanse`: `Thần Thánh Tịnh Hóa!` (`30503`) giải hết debuff xấu + gắn kháng debuff `30303` (`prop58=3`); `Nguyên Tố Tịnh Hóa` (`6156`) tự giải độc đầu lượt.
- `TestFIX62C1_SurgeCleanseWeights`: `Nguyên Quang Dũng Động` (`6076`) giải đúng số lượng debuff theo trọng số DB.
- `TestFIX62C1_ReviveAllyAndPet`: `Phục Sinh Thuật!` (`30610`) hồi sinh đồng đội `80% HP` + buff `30401` (`-30%` sát thương); `Kích Tâm Thuật!` (`50410`) hồi sinh pet `55% HP` + buff `50201` (`-30%` sát thương).
- `TestFIX62C1_PetHealCleanseAndSacrificeBuff`: `Khẩn Cấp Bao Trát!` (`50210`) hồi `50% HP` + giải 1 debuff; `Tấn Tiệp Thủ Hộ` (`3426`) pet hi sinh `30% MaxHP` + nhận buff `839`, không gắn `StatusRebellion`.
- `TestFIX62C1_DrainMPNoCasterGainAndHPCost`: `Khinh Nhu Chi Âm` (`2012`) trừ `5% MaxMP` chi phí của caster, trừ MP địch, **không cộng MP cho caster (Q3)**; `Xung Kích` (`1746`) trừ `10% MaxHP` caster và fallback đánh thường khi thiếu HP.
- `TestFIX62C1_CreatureAndPetIgnoreClassProfile`: quái & pet không chạy `ClassSkillProfile`.
- `TestFIX62C1_AdapterProfilesAndUntouchedGuard`: đủ 16 đại diện nhóm C1 gắn profile; 15 kỹ năng không thuộc C1 (`10301, 1001..1005, 1701..1703, 1801..1802, 1901, 2001, 2101, 4795`) có `Class == nil`.

## 5. Kiểm chứng tổng thể & dựng lại `mcgame-server`
- `gofmt -w` sạch trên toàn bộ file sửa/tạo mới của A, B, C1 và 3 file test follow-up. *(Lưu ý: `gofmt -l internal/` toàn repo báo danh sách lớn file cũ khác CRLF Windows chưa đụng.)*
- `go vet ./...` (`GOARCH=amd64`): **exit 0**.
- `go test -p 4 -count=1 ./...` (`GOARCH=amd64`): toàn bộ package **PASS** (chỉ 2 test cũ `pk/pvp_sp_fix61_test.go`, `starinstance/click_sp_fix61_test.go` fail trước đó do còn assert `want 150`, đã sửa cùng `activity/boss_daily_sp_fix61_test.go` và chạy lại **PASS**: `pk 0.417s`, `starinstance 0.373s`, `activity 0.472s`).
- `CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1` trên **21 package** đã chạm: **PASS 21/21 (0 data race)**.
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: build & restart thành công (`mcgame-server` Up, nạp `92` bảng / `177,912` bản ghi, RTMP `1935`, HTTP/WS `8080`, Admin `8081` sẵn sàng, không lỗi khởi động).
- `git status --short`: sạch, chỉ còn `?? .handoff/` và 2 file `docs/research/` có sẵn trước đó.

## 6. Sửa R1, N1, N6 theo `.handoff/REVIEW_FIX62.md`

- **Commit cục bộ riêng:** `6e64ae10` — `fix(character,npc,mail,trade,combat): wire SpendVigor through cache, fix mail/trade artifact DTO and heal pct (FIX_62 R1/N1/N6)` (73 file: production, 58 mock `character.Repository` + 3 file test mới; không `git push`, không làm Đợt 2).
- **`R1` (chặn — `SpendVigor` qua `CachedCharacterRepository`):**
  - Đưa `SpendVigor` trực tiếp vào interface `character.Repository`, xóa `character.VigorSpender` và nhánh dự phòng `repo.Update` trong `internal/application/character/service.go`.
  - Thêm `PlayerData.UpdateCharacterVigor(vigor, maxVigor)` (dưới `p.mu.Lock()`) và `CachedCharacterRepository.SpendVigor` (gọi `delegate.SpendVigor`, cập nhật cache **kể cả khi `ok == false`**, không chạm `CurrentSP`).
  - Thay 2 chỗ kiểm tra trước `hasFarmPlantVigor` ở `internal/presentation/rtmp/handlers/npc/farm.go:122,282` bằng `ensureFarmPlantVigor(ctx, char, cost)` gọi `SpendVigor(ctx, id, 0)` để làm mới ngày qua nửa đêm trước khi kiểm tra đủ sức lực.
  - Bổ sung `SpendVigor` cho toàn bộ 58 mock `character.Repository` trong các file test (`npcHealCharacterRepo` thực hiện trừ `r.char.Vigor` thật).
- **`N1` (DTO Thần Khí qua thư & giao dịch):**
  - `internal/presentation/rtmp/handlers/mail/handler.go`: thêm `SetItemService` và dùng `h.itemService.BuildClientItemDTO(it)` trong `TakeMail` (nối tại `cmd/gameserver/main.go`).
  - `internal/application/trade/{types,service}.go`: thêm `SetItemDTOBuilder` và dùng trong `toItemDTOList`/`toItemDTOMapList` (nối `itemService.BuildClientItemDTO` tại `cmd/gameserver/main.go`).
- **`N6` (`Khẩn Cấp Bao Trát` thường):**
  - `internal/application/combat/class_skill_profile_hunter.go`: sửa `healBase` từ `20..47%` thành `23..50%` (khớp bản `!`, giữ `CleanseChance: 0`).

### Test bắt buộc & kiểm chứng `R1/N1/N6`
- `TestFIX62R1_CachedCharacterRepoSpendVigor` (`internal/infrastructure/cache/cached_character_vigor_fix62_test.go`): **PASS** — `delegate.SpendVigor` được gọi đúng `1` lần, `delegate.Update` = `0` lần, cache cập nhật `100 -> 75`, `CurrentSP` giữ nguyên `88`; khi `ok == false` trả `(10, 100, false, nil)`, cache vẫn cập nhật thành `10`.
- `TestFIX62R1_FarmEnsureVigorRolloverAllowsPlanting` (`internal/presentation/rtmp/handlers/npc/healer_vigor_fix62_test.go`): **PASS** — cache còn `5` điểm của hôm qua, `SpendVigor(0)` trả `100` -> trồng cây được chấp nhận -> `SpendVigor(25)` còn `75` (cả cache & DB), `CurrentSP` giữ nguyên `44`, calls = `[0 25]`.
- `TestFIX62N1_TradeUsesItemDTOBuilder` & `TestFIX62N1_MailHandlerSetItemService`: **PASS** — DTO Thần Khí `kind=8` không có `preNameType`, `holeNum=0`, `color=4`, `colorCode=5`.
- `TestFIX62N6_FirstAidBaseHealPctMatchesUpgraded`: **PASS** — `2124` = `23%`, `2133` = `50%`.
- `go vet ./...` (`GOARCH=amd64`): **exit 0**.
- `go test -p 4 -count=1 ./...` (`GOARCH=amd64`): **PASS toàn bộ**.
- `CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1` (7 package: `cache`, `domain/character`, `application/character`, `handlers/npc`, `handlers/mail`, `application/trade`, `application/combat`): **PASS 7/7 (0 data race)**.
- **`mcgame-server` rebuild & kiểm chứng DB thật:**
  - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: **Up**, nạp `92` bảng / `177,912` bản ghi, RTMP `1935` / HTTP `8080` / Admin `8081` sạch lỗi.
  - Kiểm chứng hàm `player.spend_vigor` trực tiếp trên nhân vật `2` (`Người chơi1739`, trong `BEGIN ... ROLLBACK`, không chạm nhân vật `1`):
    - Trước: `vigor=100`, `max_vigor=100`, `current_sp=150`
    - Sau `player.spend_vigor(2, 25)`: `ok=t`, `vigor=75`, `max_vigor=100`, `current_sp=150`
    - Gọi `player.spend_vigor(2, 0)`: `ok=t`, `vigor=75`, `max_vigor=100`
  - **Chưa bấm thử trong client Flash/H5 thật** (chờ người dùng test mục 4 trong `REVIEW_FIX62.md`: trồng cây/câu cá -> `vigor` giảm, `SP` không đổi, đăng nhập lại vẫn giữ số đã giảm).

## 7. Đợt 2 (Phần C2, C3 + N3)

### Các commit cục bộ (NO `git push`)

| Commit | Nhãn | Nội dung chính |
|---|---|---|
| `25e5c3b8` | `FIX_62(C2)` + `N3` | 23 file: bổ sung hook buff/phản ứng (`TickCap`, `GuardTargetID`, cộng dồn phục thù, phản đòn có trần, khiên hồi máu khi trúng đòn, hấp thụ thành HP, `resolveGuardTarget`, `triggerDeathBomb`, `counterStunChance`, `propMaxHP`, `propDodge >= 0`, `ReduceHurt1/2` âm kẹp `[-0.75, 0.75]`, `TauntNPCOnly`, `ResiDefyBonus`, `ResiCritBonus`, `skillRampCounts`, `commandSpeedFactor`); `encounter.go` sao chép `Spirit` & `Agility`; tách profile theo từng nghề (`class_skill_profile_{warrior,musician,priest,mage,hunter,assassin}.go`); hằng số đề xuất tại `internal/domain/combat/class_skill_constants.go`; test domain/app C2 + guard `N3` |
| `2eca48f4` | `FIX_62(C3)` | 9 file: thêm `class_skill_profile_c3_{warrior,priest,music_hunter,assassin}.go` và xóa stub C1 trùng (`1726..1735`, `1746..1755`) khỏi `class_skill_profile_warrior.go`; bổ sung test `domain/combat/class_skill_fix62_c3_test.go`, `application/combat/class_skill_fix62_c3_test.go` (kèm `TestFIX62_AllAppendixSkillIDsAccountedFor`); cập nhật `docs/memory/battle-combat.md` & `docs/CHANGELOG_FIXES.md` |
| `b021184c` | `FIX_62(C3)` test | 1 file: gỡ `10301` (`Xung Kích!`, nay đã được triển khai ở C3) khỏi danh sách `untouchedIDs` cũ trong `internal/application/combat/class_skill_fix62_c1_test.go` |

### Tóm tắt Phần C2
- Mở rộng domain combat (`battle.go`, `pet_skill_profile.go`, `status_effect.go`, `buff_effects.go`, `damage.go`, `buff_reactions.go`, `turn_builder.go`, `turn_processor.go`, `class_skill_constants.go`, `class_skill_profile.go`, `class_skill_executor.go`, `class_skill_damage_heal.go`).
- Profile C2 tách theo nghề: `warrior`, `musician`, `priest`, `mage`, `hunter`, `assassin` (đã thay thế file `class_skill_profile_warrior_music.go`).
- `encounter.go` sao chép đủ `Spirit` và `Agility` cho nhân vật khi vào trận.
- `TestFIX62C2_ProfilesRegisteredWithExactValues` và test domain C2 đều **PASS**.

### Tóm tắt Phần C3
- **Chiến sĩ (`class_skill_profile_c3_warrior.go`):** `Khai Sơn Chi Lực` & `!`, `Phá Toái` & `!`, `Thuẫn Kích` & `!`, `Xung Kích` & `!`, `Hậu Phát Chế Nhân` (Q4: phần trăm máu trước khi trừ chi phí, gấp đôi xuyên giáp).
- **Mục sư (`class_skill_profile_c3_priest.go`):** `Thần Chi Mệnh` & `!`, `Quang Minh Hộ Thân` & `!` (kèm HoT `67..76` / `30201..30210`), `Thần Ân Khôi Phục!`.
- **Nhạc sĩ & Thợ săn (`class_skill_profile_c3_music_hunter.go`):** `Âm Hưởng Cuồng Triều` (cộng sát thương khi mục tiêu chảy máu), `Phấn Lực Đầu Cầu` (+Agility).
- **Sát thủ (`class_skill_profile_c3_assassin.go`):** `Hoành Tảo Thiên Quân` (+30% tốc độ tạm), `Ám Hồn` & `!`, `Huyết Mê Cuồng Sát` & `!` (hút máu), `Ngưng Khí Quyết`, `Táng Thần` & `!`, `Hồng Liên Xung Trảm` (ramp).
- **Test C3 (`domain` & `application`):**
  - `TestFIX62C3_PhaToaiConditionAndHauPhatQ4AndXungKichCap`: **PASS**
  - `TestFIX62C3_LifestealSelfDebuffRampAndTempSpeed`: **PASS**
  - `TestFIX62C3_HealMissingHPBonusAndHoT`: **PASS**
  - `TestFIX62C3_HealMultipliersExact`: **PASS**
  - `TestFIX62_AllAppendixSkillIDsAccountedFor` (đọc trực tiếp `.handoff/FIX62_SKILL_IDS.md`): **PASS (0 ID thiếu)**.

### Bảng 10 hằng số đề xuất (`internal/domain/combat/class_skill_constants.go`)
*(Dùng cho các hiệu ứng C2/C3 mà mô tả DB tiếng Việt không ghi con số chính xác.)*

| Hằng số | Giá trị | Ý nghĩa |
|---|---|---|
| `ClassSkillDefenseCounterStunChance` | `30.0` | Xác suất (%) gây choáng khi phản đòn từ buff Phòng Ngự |
| `ClassSkillKillHealLostPct` | `30.0` | % HP đã mất được hồi khi hạ gục mục tiêu |
| `ClassSkillNearDeathHPPct` | `10.0` | Ngưỡng % HP coi là cận tử |
| `ClassSkillShatterDebuffBonusPct` | `10.0` | % sát thương cộng thêm mỗi debuff cho `Phá Toái` |
| `ClassSkillShatterDebuffBonusCap` | `50.0` | Trần % sát thương cộng thêm của `Phá Toái` |
| `ClassSkillBleedBonusPct` | `30.0` | % sát thương cộng thêm khi mục tiêu đang chảy máu |
| `ClassSkillDarkSoulUpReducePenalty` | `-30.0` | % giảm phòng thủ/chống chịu kèm theo của `Ám Hồn!` |
| `ClassSkillBuryGodLowHPMaxBonusPct` | `50.0` | Trần % sát thương cộng thêm theo máu thấp của `Táng Thần` |
| `ClassSkillHealMissingHPMaxBonusPct` | `50.0` | Trần % hồi máu cộng thêm theo lượng HP đã mất |
| `ClassSkillTauntReduceDamagePct` | `4.0` | % giảm sát thương của hiệu ứng khiêu khích NPC |

### Hai dòng `kind = 3` để loại trừ có chủ đích
- **`Trúng Độc!` (`50701..50710`)** và **`Cường Dũ!` (`30801..30810`)**: đều là dòng phụ kích hoạt (`kind = 3`, `use_mp = 0`, `buff_id = -1`, `req_level = 1`, `ex_sid = none`), không phải kỹ năng người chơi chủ động thi triển nên được giữ ngoài `classSkillRegistry`.

### Kiểm chứng `N3`, phụ lục, test tổng thể & `mcgame-server`
- **`N3` (`TestFIX62N3_RealUntouched15SkillsStayUnchanged`):** **PASS** — kiểm tra đủ **15 nhóm kỹ năng thật** (11 nhóm "đúng, không được làm đổi" + 4 nhóm "để nguyên") đều không có `ClassSkillProfile`.
- **Phụ lục (`TestFIX62_AllAppendixSkillIDsAccountedFor`):** **PASS** — mọi ID trong `.handoff/FIX62_SKILL_IDS.md` đều đã được đăng ký hoặc nằm trong danh sách loại trừ rõ ràng (`C4` Cung Thủ, 15 nhóm `N3`, 2 dòng `kind = 3`).
- **`go vet ./...` (`GOARCH=amd64`):** **exit 0**.
- **`go test -p 4 -count=1 ./...` (`GOARCH=amd64`):** **PASS toàn bộ** (sau khi gỡ `10301` khỏi `untouchedIDs` cũ ở `class_skill_fix62_c1_test.go`, `internal/application/combat` chạy lại **PASS `1.369s`**).
- **`CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1` (3 gói combat):** **PASS 3/3 (0 data race)** — `domain/combat` (`1.465s`), `application/combat` (`12.812s`), `handlers/combat` (`1.748s`).
- **`mcgame-server`:** đã rebuild & restart qua `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` -> **Up**, nạp `92` bảng / `177,912` bản ghi (`4,934` skills, `3,218` buffs), RTMP `1935`, HTTP/WS `8080`, Admin `8081` sẵn sàng, không lỗi khởi động.
- **Lưu ý:** chưa bấm thử các kỹ năng C2/C3 trong client Flash/H5 thật (chờ nghiệm thu và test in-game).

## 8. Sửa R1–R5 Đợt 2 theo `.handoff/REVIEW_FIX62.md`

- **Commit cục bộ:** `4f390292` — `fix(combat): resolve Batch 2 review items R1-R5 and drop unused taunt constant (FIX_62 B2)` (`24` file; **KHÔNG `git push`**, **KHÔNG làm Đợt 3 `C4`**).
- **Đã xóa hằng số thừa:** `ClassSkillTauntReduceDamagePct` khỏi `internal/domain/combat/class_skill_constants.go` (còn đúng 9 hằng số).

### Chi tiết sửa R1–R5
1. **`R1` (số theo từng cấp chép đúng DB + `tpl.BuffRate` / `tpl.BuffRound`):**
   - Thêm helper `skillBuffRate(tpl, fallback)` và `skillBuffRounds(tpl, fallback)` tại `internal/application/combat/class_skill_profile.go` (ưu tiên `tpl.BuffRate` / `tpl.BuffRound` khi `> 0`, bỏ `max(int(tpl.BuffRound), N)`).
   - Cập nhật đúng bảng 10 cấp theo review cho toàn bộ 11 file `class_skill_profile*.go`: *Lạc Kích*, *Tứ Diện Sở Ca* & `!`, *Phấn Lực Đầu Cầu*, *Thối Độc Chi Đinh* & `!`, *Phá Giáp Kích* & `!`, *Huyết Mê Cuồng Sát* & `!`, *Ngưng Khí Quyết*, *Quang Minh Hộ Thân* & `!` (HoT), *Khai Sơn Chi Lực!*, *Khiêu Khích*, *Sinh Mệnh Chúc Phúc*, *Linh Hồn Võ Thánh*, *Phục Thù Đẫm Máu*, *Phòng Ngự*, *Ôm Bom Cùng Chết*, *Lạc Phù Kết Giới*, và *Xung Kích* `1749` (`MaxAttackCapMult: 1.62`).
   - Test `TestFIX62B2_R1_AllLevelsExactFromDB` (`internal/application/combat/class_skill_fix62_b2_revisions_test.go`): **PASS** — đối chiếu **đủ mọi cấp 1–10** và xác nhận `tpl.BuffRate` / `tpl.BuffRound` ghi đè đúng (`20201: 44/1`, `6137: 36`, `6146: 90`).
2. **`R2` (*Hồng Liên Xung Trảm* `6087..6096` cộng dồn xuyên lượt):**
   - Chuyển bộ đếm từ `TurnProcessor.skillRampCounts` sang `Participant.SkillRampCounts` (`battle.go`, `turn_processor.go`, `class_skill_damage_heal.go`).
   - Test `TestFIX62B2_R2_HongLienRampPersistsAcrossNewTurnProcessors`: **PASS** — tạo `NewTurnProcessor` mới cho từng lượt trong 4 lượt liên tiếp, sát thương tăng dần đúng bậc và `SkillRampCounts[6096] == 4`.
3. **`R3` (*Nhất Kích Phản Chiến* `6137..6146` nạp `LearnedSkillIDs` khi tạo trận):**
   - Trong `internal/application/combat/encounter.go` (`buildPlayerParticipant`), nạp danh sách `cs.SkillID > 0` từ `s.skillRepo.FindByCharacterID(ctx, charID)` cho mọi đường tạo trận (PvE đơn, tổ đội, PvP đơn & tổ đội).
   - Test `TestFIX62B2_R3_LearnedSkillIDsPopulatedViaRealBattleCreation`: **PASS** — đi qua `StartPVEBattleWithRoster` và `StartPVPBattle` thật (không gán tay `LearnedSkillIDs`), xác nhận `6146` tự tung kỹ năng tấn công đã học `2195`.
4. **`R4` (*Khiêu Khích* giảm sát thương quái gây ra, không tăng sát thương quái nhận):**
   - Bỏ `Props: [{ID: 15, Value: -red}, {ID: 16, Value: -red}]` và dùng `DamageDealtPct: -red` theo bảng R1 (`4, 6, 8, 10, 10, 12, 14, 16, 16, 18`).
   - Test `TestFIX62B2_R4_TauntReducesNPCOutgoingDamageNotIncoming`: **PASS** — quái cấp 10 bị khiêu khích gây `820/1000` sát thương (`-18%`), sát thương nhận vào giữ nguyên `1000/1000`, và bị ép đánh người khiêu khích.
5. **`R5` (3 lỗi trạng thái):**
   - **R5.1:** `StatusEffect.refresh` chép thêm `TickCap`, `GuardTargetID`, `MaxStacks`.
   - **R5.2:** gọi `triggerDeathBomb` thêm ở `beginActorTurn` (DoT chết, kèm flush phản ứng trước khi return), `buildComboActions`, `buildCounterActions`, và `reflectDamage` (vẫn chỉ nổ 1 lần mỗi trận).
   - **R5.3:** thêm `StatusEffect.MaxStacks`; `newBuffEffect` khởi tạo `StackCount = 0`, `MaxStacks = max(rounds, 1)` cho `StackingDamageDealtPct`; `AddEffect` khi làm mới thì reset `StackCount = 0` (không cộng bậc khi dùng lại); `ProcessTurnStart` giới hạn `StackCount < MaxStacks`; `buffedDamage` chỉ cộng khi `StackCount > 0`.
   - Test riêng: `TestFIX62B2_R5_1_GuardRefreshSwitchesTargetAndUpdatesTickCap` (**PASS**), `TestFIX62B2_R5_2_DeathBombTriggersOnDoTComboCounterAndReflectOnce` (**PASS 4/4 subtest**: DoT/Reflect/Combo/Counter), `TestFIX62B2_R5_3_BloodRevengeStacksExactAndCappedNoRecastOverflow` (**PASS**: `+27%`, `+54%`, `+81%`, reset khi recast, hết hạn lượt 4).

### Kiểm chứng sau sửa R1–R5
- `go vet ./...` (`GOARCH=amd64`): **exit 0**.
- `go test -p 4 -count=1 ./...` (`GOARCH=amd64`): **PASS 100%** (toàn bộ 152 package).
- `CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1`: **PASS 4/4 (0 data race)** — `domain/combat` (`1.492s`), `application/combat` (`13.930s`), `application/battle` (`1.882s`), `handlers/combat` (`1.778s`).
- **`mcgame-server`:** đã rebuild & restart, **Up**, nạp `92` bảng / `177,912` bản ghi (`4,934` skills, `3,218` buffs), RTMP `1935`, HTTP/WS `8080`, Admin `8081` sẵn sàng, không lỗi khởi động.

## 9. Đợt 3 (C4 chuỗi nguyên tố Xạ Thủ + N12)

- **Commit cục bộ:** `ba6e37f5` — `fix(combat): implement C4 archer elemental chain and N12 resolvePctStat (FIX_62 C4)` (`12` file; **KHÔNG `git push`**).

### 1. Đối chiếu cột `element` với mô tả DB (200/200 dòng)
- Đã kiểm tra toàn bộ **100 dòng bản thường** và **100 dòng bản `!` (`40101..41010`)** trong `data.data_tbl_skill`:
  - **0 dòng lệch** giữa cột `element` và mô tả tiếng Việt (cả bản thường lẫn bản `!`).
  - Chuỗi hệ thống nhất trên cả 200 dòng (`1`=Quang, `2`=Ám, `3`=Phong, `4`=Địa, `5`=Thủy, `6`=Hỏa):
    - `1` (Quang) → `[2]` (Ám)
    - `2` (Ám) → `[3, 4, 5, 6]` (Phong, Địa, Thủy, Hỏa)
    - `3` (Phong) → `[4, 1]` (Địa, Quang)
    - `4` (Địa) → `[5, 1]` (Thủy, Quang)
    - `5` (Thủy) → `[6, 1]` (Hỏa, Quang)
    - `6` (Hỏa) → `[3, 1]` (Phong, Quang)
  - Chỉ **`Phi Vũ!` (`40101..40110`)** có phát bắn phụ `1%..10%` sát thương đòn chính.

### 2. Thay đổi chính
- **4 hằng số Q5 đặt tại `internal/domain/combat/class_skill_constants.go`:**
  - `ClassSkillElementChainProcChance = 50.0`
  - `ClassSkillElementChainDamageBonusPct = 30.0`
  - `ClassSkillElementChainCritBonus = 20.0`
  - `ClassSkillPhiVuExtraShotChance = 50.0`
- **Lưu trạng thái chuỗi trên `Participant` (`battle.go`):** thêm `ElementChainState{Elements, ExpiresRound}` và trường `Participant.ElementChain` để trạng thái sống qua các `TurnProcessor` mới mỗi lượt; tiêu thụ/xóa khi ra đòn tiếp hoặc hết hạn, và chỉ áp dụng cho nhân vật người chơi.
- **Thực thi C4 (`class_skill_profile.go`, `class_skill_damage_heal.go`):** không ghi đè `Template.Multiplier` (`DamageMult = 0`); cộng `+30%` sát thương và `+20` bạo kích khi trùng hệ và đúng lượt kế tiếp; xử lý phát bắn phụ `Phi Vũ!` (`1%..10%`, floor 1, không phát `11500`, gọi `triggerDeathBomb` nếu hạ gục).
- **Đăng ký đủ 200 ID (`internal/application/combat/class_skill_profile_c4_archer.go`):** đủ 10 nhóm thường (100 ID, gồm cả ID không liền nhau `Vẫn Thạch` & `Tinh Hà Chấn Động`) và 10 nhóm `!` (`40101..41010`).
- **Sửa kèm `N12` (`internal/domain/combat/buff_effects.go`):** `ResiDefyBonus` và `ResiCritBonus` cộng trên `resolvePctStat(...)` để không mất giá trị gốc nguyên.
- **Cập nhật test:** gỡ 20 tên kỹ năng Xạ Thủ khỏi `excludedNames` trong `TestFIX62_AllAppendixSkillIDsAccountedFor` và gỡ `1801, 1802` khỏi `untouchedIDs` cũ trong `class_skill_fix62_c1_test.go`.

### 3. Kiểm chứng
- `TestFIX62C4_AllLevelsBaseAndUpgraded` (`internal/application/combat`): **PASS** — kiểm tra đủ **200/200 ID** (`DamageMult == 0`, giữ nguyên `Template.Multiplier`, đúng `Element`, đúng `NextElements`, chỉ `40101..40110` có `ExtraShotDamagePct = 1..10`).
- `TestFIX62_AllAppendixSkillIDsAccountedFor`: **PASS (0 ID thiếu)**.
- `TestFIX62C4_ElementChainPersistsAcrossNewTurnProcessorsAndExpires` (`internal/domain/combat`): **PASS** — tạo `NewTurnProcessor` mới mỗi lượt, xác nhận cộng `+30%` sát thương & `+20` bạo kích, xóa khi không trùng hệ / hết hạn, và không áp dụng cho quái.
- `TestFIX62C4_PhiVuUpgradedExtraShot1To10Pct`: **PASS** — phát bắn phụ đúng `10%` ở `40110`, không phát `11500`.
- `TestFIX62N12_ResiDefyAndResiCritBonusUseResolvePctStat`: **PASS** — giữ nguyên `ResiDefy`/`ResiCritical` dạng nguyên khi cộng bonus.
- `go vet ./...` (`GOARCH=amd64`): **exit 0**.
- `go test -p 4 -count=1 ./...` (`GOARCH=amd64`): **PASS toàn bộ** (152/152 package; `internal/application/combat` chạy lại sau khi gỡ `1801, 1802`: **PASS `1.395s`**).
- `CGO_ENABLED=1 GOARCH=amd64 go test -race -count=1`: **PASS 4/4 (0 data race)** — `domain/combat` (`1.474s`), `application/combat` (`12.966s`), `application/battle` (`1.879s`), `handlers/combat` (`1.703s`).
- **`mcgame-server`:** đã rebuild & restart, **Up** (`92` bảng / `177,912` bản ghi, RTMP `1935`, HTTP/WS `8080`, Admin `8081` sẵn sàng, không lỗi khởi động).

