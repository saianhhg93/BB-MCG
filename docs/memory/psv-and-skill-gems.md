# PSV & Skill Gems (`FEAT_05` — Phase 3)

## 1. PSV — Pet Special View (`activatePSV`, `changePSVVisible`)
- **Packages:** `internal/application/pet/psv.go`, `internal/application/pet/pet_guard.go`, `internal/presentation/rtmp/handlers/pet/psv.go`, `internal/domain/pet/pet.go`.
- **Storage:** Persisted inside `player.characters.pet_guard_data` under keys `PSVData` (`"1"` = shown, `"2"` = hidden, keyed by `petID`) and `unlockNum` (capped at `4`), plus `isShowPSV` (`resCode` or `-1`) inside `player.character_pets.property`.
- **Activation (`activatePSV`):** Requires `5`× PSV Card (`TID 7329`), sets `PSVData[petId] = 1`, updates `pet.Property["isShowPSV"] = resCode`, emits `onUpdatePet` + `onChangePSVVisible`, and refreshes scene (`onCreatePet`) if following.
- **Visibility (`changePSVVisible`):** Toggles `1 <-> 2` and `isShowPSV` (`resCode <-> -1`), emitting `onUpdatePet` and scene pet refresh if following.
- **`ToSceneDTO` contract:** `Pet.ToSceneDTO()` emits `isShowPSV` at top level whenever `Property["isShowPSV"] != 0` (even when `CreatureData` is absent).

## 2. Skill Gems (`skillGemInit`, `skillGemSet`, `skillGemRemove`)
- **Packages:** `internal/application/skillgem/service.go`, `internal/presentation/rtmp/handlers/skillgem/handler.go`.
- **Persistence:** Stored in `player.character_stat_features` under `feature_key = "skill_gems"` (`domainfeature.FeatureSkillGems`) as `{"3": {"tid", "sid", "level"}, "7": {...}}`.
- **Catalog:** Built dynamically from `TBL_ITEM_TEMPLATE` (`Type == 505`, `66` skill books across `6` classes) matched against `TBL_SKILL` (`SkillID` first, then stripping `"Sách Kỹ Năng - "` prefix). `skillGemInit` MUST return non-nil `books: []BookEntry` or client leaves `skillGems.ready = false`.
- **Unlock & Validation (`skillGemSet` / `skillGemRemove`):**
  - Only `equipSid == 3` (Weapon) or `equipSid == 7` (Offhand) are valid.
  - Requires `FeatureStoneSeal` (`stone[equipSid]`) with `lvl >= 5` and `>= 10` filled holes (`s1..s10 > 0`), plus an equipped item in that slot with durability `> 0`.
  - Rejects books belonging to the character's own class (`book.Cls == char.ClassID`) and duplicate `tid` across slots `3` & `7`.
  - **CRITICAL H5 Trap:** Both `skillGemSet` and `skillGemRemove` MUST include `"data": stoneSealData` alongside `"flag": true, "gems": ...` because the client `onAnswer` handler overwrites `this.charFlag = resp.data ?? null`.
  - **FIX_20 Slot, Rollback & Activation Parity (`application/skillgem/service.go`, `handlers/skillgem/handler.go`, `application/skill/service.go`):**
    - `annotateGemEntries` adds `"on": isStoneSealUnlocked && hasValidEquippedTarget` onto each gem slot (`"3"`, `"7"`) while preserving `"data": stoneSealData`.
    - `SetWithSlotUpdate` captures consumed book item metadata before consumption and rolls back on `saveGemsState` error; handler pushes `onDelCharactorSlot` or `onUpChaSlotStackNum` after `SetWithSlotUpdate`.
    - `HasActiveGemSkill` + `SkillGemOwnershipChecker` (wired in `cmd/gameserver/main.go`) authorizes cross-class gem skills at cast time only while `on == true`.


## FIX_22 Update (2026-12-18)
- **FIX_22 PSV Hardening (`application/pet/psv.go`, `handlers/pet/psv.go`):** `ActivatePSV` validates `petTid == p.TemplateID`, enforces `len(state.PSVData) < psvMaxUnlock`, and refunds consumed `7329` cards on DB save failure; `ChangePSVVisible` rejects client `petTid` mismatches; `handlers/pet/psv.go` passes `CalculateSID()` to `onDelCharactorSlot` and `onUpChaSlotStackNum`.

## FIX_51 Update (2026-12-24)
- `skillGemSet` / `skillGemRemove` go through the item ledger: gem and book are returned on a storage error, stats are pushed in the same call, the `"data"` key stays in every reply. Files: `application/skillgem/{service,books,socket}.go`.

## FIX_63 Update (2026-12-25)
- Added `ActiveGemSkillIDs` in `internal/application/skillgem/service.go` (reused by `HasActiveGemSkill`) so `internal/application/classpassive` aggregates active cross-class passive Skill Gems into character stats.
- `skillGemSet` and `skillGemRemove` in `internal/presentation/rtmp/handlers/skillgem/handler.go` now push `onUPP` and `onInitViewProp` via `pushStatRefresh` whenever `flag == true`.
- Batch 2: `skillgem/books.go` strips `"Sách Skill Gems - "` prefixes (`7251 -> 3422`, `7252 -> 3423`), maps book `1415` to passive `3422` (matching `effect_skill_book.go`), tie-breaks identical `(name, level)` rows by smallest `sk.ID` (`1419 -> 3424`), and `loadGemsState` skips corrupt saved entries with `sid <= 0`.
