# Unified Stat Formula (2026-04-23)

Creature template `life` still acts as a final max-HP percentage multiplier in the unified stat pipeline: `10000 = 100%`, `3500 = 35%`, and missing/non-positive values fall back to `100%`. Pet combat HP is no longer scaled by any `life` value.

All creature-based pets loaded from `TBL_CREATURE` now use the flat stat-growth rule: keep `growthScale = growBase + growRateAdd` without multiplying by level, and add `level - 1` to each raw `attStrength`, `attAgility`, `attStamina`, `attIntelligence`, and `attEnergy` input before the shared stat builder runs. Non-creature/default pet templates still use the original `(growRate + growRateAdd) * level` scaling path.

All character, pet, creature, and boss stat calculations now share a single formula via `internal/domain/stats.BuildBaseStats(Profile)`.

**Shared Coefficients:**

- HP from stamina: 8.50
- MP from intelligence: 4.07; from energy/spirit: 5.75
- SP from stamina: 5.00
- Attack from strength: 1.60
- MagicAttack from intelligence: 3.38; from energy/spirit: 1.15
- Defense from stamina: 2.57; from agility: 0.85
- MagicDefense from intelligence: 2.71; from energy/spirit: 4.60
- Hit from strength: 0.08; from agility: 0.05
- Dodge from agility: 0.11
- Speed from agility: 1.70
- Critical from agility: 0.10

**Characters:** `Character.RecalculateStats()` populates a `stats.Profile` with `Strength = att_* + distributed Apt*` and `AptStrength = ClassAptStrength`. Class `apt_*` values are applied as per-mille efficiency multipliers in the shared stat engine (`effective_attr = attr + attr * apt / 1000`), not `/100`. The `ClassApt*` fields stay separate so distributed `Apt*` points (from aptitude items) remain independent of class aptitude. `applyClassDefaultStats` also sets `ClassApt*` from the class template's `apt_*` fields.

**Pets:** `Pet.RecalculateStats()` reads `attStr/aptStr` from the CreatureData map. `Strength = attStr + AptStrengthEx + equipBonuses`. `AptStrength = aptStr` uses the same per-mille shared-engine scaling (`/1000`). `GrowthScale = (GrowRate + GrowRateAdd) * Level`. `AptStrengthEx` and similar Ex fields remain additive raw attribute bonuses.

**Creatures:** `CalculateCreatureStats()` sends `att_*` and `apt_*` directly into `stats.BuildBaseStats()`, and creature aptitude also uses per-mille scaling (`effective_attr = att + att * apt / 1000`) before growth/coefficients are applied. `GrowthScale = max(1, GrowBase)`. `SeedHP = normalizeCreatureLife(Life) + level*20`. `PropHit`, `PropSpeed`, `PropDodge`, and `PropCritical` stay as additive direct overrides via `Profile.Prop*`.

**Bosses:** Follow the creature flow via `CalculateCreatureStats`; no separate boss multiplier was introduced.

## FIX_20 Unit & Pipeline Alignment (2026-12-18)
- **`FinalDebuffResiRate` & `FinalAdds[13]` (`domain/character/{character,equip_stats,effective}.go`):** `PropDebuffResist` routes into `FinalDebuffResiRate` (serialized to DTO `"finalDebuffResiRate"`). `applyFinalAdds` routes `case 13 -> FinalCritical` and `case 71 -> FinalCriticalDamage`. `NormalizeRatePropValue` no longer has the `< 1 => *100` cliff (explicit fraction-to-percent scaling for `data_tbl_dress` stays in `application/dress/bonuses.go`). `effective.go` & `combat/encounter.go` use `math.Round` when converting percent rates to per-mille.
- **WarSprite & MonsterHeart (`application/statfeature/{character,monster_heart_bonus}.go`):** WarSprite `propID == 13` uses `AddFinal(13, scaled)` and other feature bonuses route through `applyScaledFeaturePropBonus`; MonsterHeart `propID == 13` uses `AddFinal(13, value)` and `propID == 71` scales by `/100.0`.

## FIX_35 Pet Stat Precision & Feature Units (2026-12-19)
- `domain/pet/equipment_bonuses.go`: added `PercentFloat` (rounded float percentage scaling via `applyPetPctFloat`) and `AddFeatureFloat` (preserving fractional `%` and mapping feature prop IDs without colliding with `26..32`).
- `domain/pet/pet.go`: `RecalculateStats()` adds `apt*Evolution` before `BuildBaseStats`; `Effective()` uses `math.Round(v * 10)` on float properties directly, takes penetration from `finalDefy` (FIX_69), handles bonus-form `finalCriticalDamage < 150`, and populates `PropDeathImmune`/`PropBreakDeathImmune`/`PropStunAcc`/`PropConfuseAcc`/`PropResistStun`/`PropResistConfuse`.

References:

- Plan: `docs/plans/2026-04-23_01_UNIFIED_STAT_FORMULA_PLAN.md`
- Research: `docs/research/2026-04-22_02_ATTRIBUTE_POINT_BASE_STAT_FORMULA_RESEARCH.md`

## FIX_39 Updates (2026-12-21)
- **Detail Stats & Active Soul Props:** Added semantic `PropReduceHurt1` and `PropReduceHurt2` in `internal/domain/character/equip_stats.go` and routed `ActivePropReduceHurt1/2/All` to `finalReduceHurt1`/`finalReduceHurt2`, `ActivePropCritical` to `FinalAdds[13]`, and `PropRebornRate` in `addFloatBonus` so float bonuses (e.g. Feathers `Miễn Tử`) are no longer dropped.
- **E2E Stat Pipeline Audit:** `internal/application/statfeature/stat_pipeline_audit_test.go` verifies concrete Before → After stat changes across Character & Pet stat providers, `DetailStatPropPayload`, and `Effective()`.

## `FIX_40` Creature & Boss Level/Life Scaling Normalization (2026-12-23)
- Replaced cubic `CreatureHPLevelMultiplier` (`level^3/1000`) and uncapped `ApplyLifePercent` (`life/10000`) in `internal/domain/stats/profile.go` + `internal/application/combat/npc_stats.go` across all 5 encounter groups:
  - `CreatureHPLevelMultiplier(lv)`: `1.0` for `lv <= 10`, `1 + (lv-10)*0.20 + (lv-10)^2/450` for `lv > 10`.
  - `CreatureMPLevelMultiplier(lv)`: `1.0` for `lv <= 10`, `1 + (lv-10)/40` for `lv > 10`.
  - `ScaleCreatureCombatStat(base, lv)`: diminishing scale `1 + (lv/10 - 1) * (1500 / (1500 + base))` so high-`att` bosses don't inflate Atk/Def by 17x.
  - `ApplyCreatureLifeMultiplier(maxHP, life)`: baseline `life <= 3500` = `1.0x`; `life > 3500` = `min(5.5, 1 + sqrt(life/3500 - 1)*0.30)`.
  - `normalizeCreatureResiDefy`: normalizes `>100` values by `/100` and caps at `30%`.

## FIX_55 Vitals and clamping (2026-12-25)
- Loading a character only recalculates; `RefreshRuntimeStats` never cuts current HP/MP/SP. Clamp with `SyncToEffectiveMax` against the maximum including gear, statfeature and buffs (login payload, equip change). Heals must use the effective maximum too.
- Pets read at login go through `enrichPetPreservingVitals`.

## FIX_69 Notes (2026-12-26)
- `FinalRebornRate` and `FinalReduceHurt1/2` are `float64`. Read hit and dodge with `ExactHit`/`ExactDodge`; `Hit`/`Dodge` hold whole points.
- Penetration comes from `finalDefy` only, for both damage types. `finalPraDef`/`finalPraMagDef` fill `PropFinalPhysDmgDown`/`PropFinalMagDmgDown`.
- No client reads `finalDebuffResiRate` or `finalDebuffSuccRate`; `stats.ShowDebuffRates` adds them to the six resistance and six accuracy rows of outgoing payloads. Combat reads the general rates.
- Details: [`FIX_69`](../FIX_69_DECO_RUNES_CHAR_AND_PET_STATS_AUDIT.md)
