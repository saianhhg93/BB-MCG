# Class Passive Skills (`FIX_63`)

## Scope
Covers single-class character passive skills from `data.data_tbl_skill` where `kind = 2`, `type = 11`, `use_env = 1`, and `req_class` contains exactly one class: **13 families, 112 skill IDs**.

- **Section 4.1 (41 IDs, DB-backed):** *Cường Thể* (1716–1723, **1788**, 1725), *Động Sát* (1736–1745), *Linh Năng Minh Mẫn* (3423), *Hữu Dưỡng Thuật* lv1–5 (2134–2138), *Dịch Cân Kinh* lv1–5 (2225–2229), *Liên Hoàn Quyết* (2278–2287). Buff stats are read from `TBL_BUFF` at runtime (no duplicated numbers in code).
- **Section 4.2 (41 IDs, description-backed):** *Năng Thuẫn* (1086–1095), *Kết Giới Tà Năng* (3422), *Thần Thánh Trị Liệu* (1977, 1978, 1981–1986, 1988, 1989), *Hữu Dưỡng Thuật* lv6–10 (2139–2143), *Phát Hỷ Thuật* (2154–2163), *Dịch Cân Kinh* lv6–10 (2230–2234). Their `TBL_BUFF` rows have `prop1..6 = 0` in DB, `TBL_BUFF.json`, and `buff.xml`.
- **Section 4.3 (30 IDs, pet-related):** *Khai Linh Quyết* (2164–2173), *Phục Pháp Thuật* (2175, **2177, 2176**, 2178–2184), *Kích Trí Thuật* (2205–2214).

IDs are listed explicitly in `internal/domain/classpassive/passives.go` because several sequences are non-contiguous or reordered (`1788`, `1977..1989`, `2175/2177/2176`).

## Architecture
- `internal/domain/classpassive/passives.go`: explicit 112-ID whitelist and exact tables for Sections 4.2 / 4.3.
- `internal/application/classpassive/service.go`: `AggregateCharacterStatBonuses(ctx, charID)` registered via `itemService.AddCharacterBonusProvider` in `cmd/gameserver/main.go` after both `skillService` and `skillGemService`.
- Panel, login, potions, PvE, party, and PvP all flow through `AggregateEquipmentStats`.
- **Skills included:** learned skills + active Skill Gems (slots 3 and 7 via `skillgem.Service.ActiveGemSkillIDs`, reusing the `on` condition of `HasActiveGemSkill`). No player-class filter is applied because Skill Gems intentionally grant cross-class skills.

## Rules & Isolation
- **ID-whitelist only:** keeps artifact skills (`use_env = 5`, already granted by `SkillGranter`), guild skills (`use_env = 4`), and shared `3093–3112` out. In particular, artifact `4817` shares buff `99` with *Dịch Cân Kinh* lv1 (`2225`), so matching must be by **skill ID**, never buff ID.
- **Per-family deduplication (`code_name`):** keeps only the highest level per family. If the highest-level skill in a family is active (`kind != 2`), the passive is suppressed (`3430`/`3431` suppress `3422`; `3432`/`3433` suppress `3423`).
- **Props 15 & 16 (physical/magic damage reduction):** handled locally in `application/classpassive` -> `PropReduceHurt1`/`PropReduceHurt2`. **Do NOT** add cases 15/16 to `CommonFeaturePropToStat` (116 other buff rows use those props).
- **HP clamp:** `CurrentHP` is clamped to `<= MaxHP` at the end of `ApplyEquipmentBonuses` (`internal/domain/character/equip_stats.go`) and in `copyCharStatsToParticipant` (`internal/application/combat/encounter.go`, with `char = char.Clone()` in `buildPlayerParticipant`).

## Approved Design Decisions (`Q1–Q6`)
- **Q1:** Descriptions mentioning "a cap of HP" with no number (*Dịch Cân Kinh*, *Hữu Dưỡng Thuật*, *Thần Thánh Trị Liệu* lv6–10, *Kết Giới Tà Năng*) grant **no HP bonus**.
- **Q2:** *Phát Hỷ Thuật* buffs **only the Hunter** (+5%..+40% attack & speed) when the Hunter's own pet enters combat; not shown on panel (Batch 2, Part E).
- **Q3:** Raise `MaxComboChance` from `0.25` to `0.30` (Batch 2, Part E).
- **Q4:** *Linh Năng Minh Mẫn* (`3423`): keeps DB magic attack +10% & HP −10%, drops the erroneous counter line, adds `PropCriticalDamage` +50 in Batch 1 (Part A), and multiplies elemental chain damage bonus by 1.5 (+30% -> +45%) in Batch 2 (Part E).
- **Q5:** *Khai Linh Quyết* (`2164–2173`, pet enlightenment) is a **no-op** because no pet enlightenment mechanic exists on the server.
- **Q6:** Shared *Hào Quang Chiến Thần* / *Chiến Thần Bảo Hộ* (`3093–3112`) and guild skills (`use_env = 4`) are excluded from `FIX_63` (guild skills implemented separately in `FIX_64` via `internal/domain/guildpassive/` and `internal/application/guildpassive/`; see [`docs/memory/guild-system.md`](guild-system.md)).

## Batch Status
- **Batch 1 (Done):** Part A (stat provider, 112-ID table, `ActiveGemSkillIDs`, HP clamp, `3423` +50 crit dmg), Part B (`onUPP` + `onInitViewProp` push on skill book learn, award type 34, and `skillGemSet`/`skillGemRemove`), Part D (`N2` `char.MaxVigor`, `N7` `TakeMail` artifact DTO test, `N9` `testdata/fix62_skill_ids.md`).
- **Batch 2 (Done):**
  - **Part C:** Added `Sách Skill Gems - ` prefixes in `skillgem/books.go`, deterministic `sk.ID` tie-break (`1419 -> 3424`), `sid <= 0` guard in `loadGemsState`, and ID override `1415 -> 3422` for both learning and Skill Gem paths. Also tightened `TestFIX63A_All112DBRowsProduceExactBonuses` against independent `testdata/expected_112.json` (`N2b`).
  - **Part E:** Copied `FinalDebuffResiRate` into `Participant.DebuffResistPct`, unified `landsOn`/`classBuffLandsOn`/`artifactLandsOn` into `debuff_resist.go:debuffLandsOn` (every source contributing to `FinalDebuffResiRate`, not only *Thần Hựu* `4786–4788`, now takes effect in combat), applied `3423` `1.5x` elemental chain damage multiplier (`+30% -> +45%`, keeping `50%` proc & `+20` crit), wired *Phát Hỷ Thuật* (`2154–2163`) via `pet_pair_passive.go` and `class_passive_effects.go` across PvE/party/PvP (Hunter only, once per battle on initial presence or first mid-battle summon, syncing `EffStats`), and raised `MaxComboChance` from `0.25` to `0.30`.
  - **Part F:** Applied *Phục Pháp Thuật* (`2175, 2177, 2176, 2178–2184`) catch **points** (`PetCatchPoints`, prop 27: `1..10`, renamed from `PetCatchRateBonus` in `FIX_65` — reduces `difficulty - points` deficit by 2% per point after `FIX_64 §9.1`, lv10 covers difficulty 10; stacks with active prop-27 item), *Kích Trí Thuật* (`2205–2214`) pet EXP integer multiplier (`scaled * (100+pct) / 100`) after levelling book in `exp_buff.go` (owner's pet only), and *Kích Trí Thuật* pet debuff resistance in both `applyBattleClassPassives` and `ResolveBattlePetSelection` (owner's pet only).
