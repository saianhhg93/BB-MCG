# Magic Weapon (Thần Khí / Divine Artifact) System

A parallel equipment layer at slot positions 15–20: **1 Main MW** (position 15, class-bound via template `req_class_id`) plus **5 Sub MW** (positions 16–20, class-agnostic). Player must reach level 50 to open the MWCanvas tab on the character panel (`CHARACTORPANEL_S[62]`). MW items live in the same `player.character_items` table as ordinary equipment (`item_type=2`), distinguished by template `kind=8` and `type=800` (main) or `type=801` (sub). All MW-specific runtime data is stored in the existing `properties` JSONB column — no new schema.

**Key fields stored in `properties`:** `mainProp1/2`, `mainPropNum1/2`, `prop1/2`, `propNum1/2`, `t1`–`t10` (skill IDs), `flag` (JSON: sub-MW carries `succ0/succ1/succ2`; main-MW carries `flagStr` for stage). The `star_level` column doubles as `upgradeNum`. The `is_bound` column maps to `binded` (required for upgrade, prop reset, trans).

**Stones (item TEMPLATE ids; 510/511/514/519/522 are only their item types, never compare them with a template id):** 2330 Thâm Lam Tinh (repair), 2331 Thâm Hồng Tinh (skill reset), 2356 Hoán Thần Thạch (transfer), 3228 Tinh Hồn Thạch (prop reset, 5), 4758 Pha Lê Thần Giới (stage), 3740 Đá Tẩy Luyện (refine).

**Stats (`domain/magicweapon/formulas.go`, `application/item/magic_weapon_stats.go`):** main prop × `MW_HP_GROW_MAP` / `MW_SPEED_GROW_MAP` at the level; refined sub lines × (1 + 4/12/24%) by maxed-line stars. The gear star multiplier never applies. Durability 0 gives nothing.

**Upgrade (`mWeaponUpgrade`):** bound, spirit points only, max level 20, level ≥16 needs character level 100. Base props are never rewritten. Price = difference of two `SPIRITUALITY_COST` entries (the table is read as cumulative; an inference from transfer 10% / resolve 40%).

**Stage (`magicWeaponStage`):** this is what `data.data_tbl_artifact` (tid × 50 levels) is for. Needs level 20, bound, both props ≥ 90% of the template; pays `item_num` × 4758 + `spirit_num`; failure adds 5% (`flag {"stageAdd":n}`); row 50 = tier 8 (200%).

**Skills (`useEnv = 5` on TBL_SKILL):** main and sub MW carry skills (positions 15-20 are sids; `SlotIndex` is one less, use `domainmw.PositionOf`). Up to 10 t-slot skills (`t1`–`t10`) plus a base skill from the template's `artifact_skill` field (pipe-delimited; index 0 is the always-present base). Since FIX_55 `SkillGranter.Sync` makes the useEnv 5 skills of the character equal to those of the worn, unbroken pieces; it runs on equip, unequip, repair, resolve, transfer, skill reset and login. The handler then pushes `onMWeaponSkillUpdate(skillList, true)` so the Flash SkillManager rebuilds its MW tab. Skill reset (`magicWeaponResetSkill`) revokes the old slot's skill and grants the newly rolled one in-place.

**Two-phase prop reset:** `magicWeaponResetProp` takes 5 × 3228 and 40000 spirit points at the preview (bound, level ≥5), lands on the top of a random tier 1..7, max `floor(0.9 × template)`; `applyMWResetProp` applies the preview once.

**Refine (`succinctMW(id, lockArr, autoBuy)`):** `lockArr` true = KEEP (locked or not opened), false = roll. Price = open lines + locked lines, missing stones 5 gold each. `succinctMWByVip` = 10 rounds at ×10, pushed as `showVipSuccinctPanel {eid, oldPro, resultArr:{vip0..vip9}}`, saved with `onSureSuccinctMW(1, index)`; the reply needs `f:true`. Piece: bound, display colour 2, character level 50. `activateMWPro` opens the next line for 20 gold.

**Transfer (`MWTrans(target, source, stone, password)`):** the FIRST id is the target that stays; the source disappears. Same template, target has lower props, costs 1 × 2356 and 10% of the target level's spirit total; target keeps level and skills and becomes bound.

**Resolve (`magicWeaponResolve(id, password, kind)`):** main = 40% spirit back + one 2330 or 2331 (50/50, own number); sub = one 2330; kind 1 = whole stack of sub packs (3849-3858, 4905-4907), one 2330 each.

**Repair (`magicWeaponRepair`, `magicWeaponAllRepair`, `magicWeaponAutoRepair`):** one 2330 per piece restores full durability; a full piece is refused for free.

**Push pipeline:** every RPC runs on `appitem.Bench` (character lock, item ledger, refund on error) and returns an `Outcome`; `Handler.push` sends the ledger rows, `onUPP` wallet, `onAddCharactorSlot`, `onMWeaponSkillUpdate` when skills changed and a stat refresh when the piece is worn. Refusals go out as `onSystemMidMsgOrNote`.

**Code organization:**
- Domain: `internal/domain/magicweapon/` — constants, growth/quality/price tables (`formulas.go`), `SubFlag`/`MainFlag` JSON, accessors on `*item.Item`.
- Application: `internal/application/magicweapon/` — one file per operation, `skill_grant.go` (MWSkillGranter wired into the item handler). Tests: `fix51_test.go`.
- Presentation: `internal/presentation/rtmp/handlers/magicweapon/` — one file per RPC slice, shared `handler.go` (`refuse`, `push`, `idArgs`, `passwordOK`).
- Wiring: `cmd/gameserver/main.go` instantiates `appmagicweapon.Service` + `SkillGranter`, wires `mwHandler` into the dispatcher and `itemHandler.SetMWSkillGranter` + `SetMWSkillUpdatePusher` so the equip/unequip RPC fires the grant/revoke hook.

**Vòng tier label (`slotData.q`):** the Flash client's MW tooltip appends `[Vòng N]` (where N = 1..8) by reading `slotData.q` directly — `TipEquip.as:1174` does `vo.name += GamePredef.ARTIFACT_QUALITY_NAME_ARR[q-1]` gated on `temp.kind == ITEM_KIND_MAGICWEAPON`. The same `q` field has dual semantics (it is the 1–25 quality scale on non-MW equipment). For MW items, `applyEquipmentDTOContract` and `ApplyEquipmentDisplayContract` in `internal/application/item/display_contract.go` inject `q = clamp(StarLevel, 0, 8)` at DTO build time (purely derived — not persisted) and skip `equipmentContractPrefixType` so the 1–25 quality prefix logic doesn't corrupt the MW name. MW detection uses `domainmw.IsMWTemplate(equipTpl)` for the DTO path and `templateData["kind"] == 8` for the recordData path. Vòng 8 unlock requires `upgradeNum >= 20` (`STAGE_EIGHT_LEVEL`, confirmed at `EquiptFuncPanel.as:8502`). Since FIX_51 the number is the RATIO of the rolled prop to the template (`domainmw.Tier`), not the level.

References:
- Research: `docs/research/2026-04-27_01_MW_DIVINE_ARTIFACT_RESEARCH.md`, `docs/research/2026-04-27_03_MW_VONG_FIELD_RESEARCH.md`
- Plan: `docs/plans/2026-04-27_01_MW_DIVINE_ARTIFACT_PLAN.md`

## FIX_55 Artifact skills (2026-12-25)
- `artifact_skill` token i fills `t<i>`: a number is a skill id, `7-N` a pool. The pools were first inferred; FIX_56 replaced them.
- Pieces without skills get them once, when first seen worn. Passives reach the panel and battles through `SkillGranter.AggregateCharacterStatBonuses`; one skill counts once.

## FIX_56 Skill pools of the official guide (2026-12-25)
- Sources and full tables: [`FIX_56_ARTIFACT_SKILLS_OFFICIAL_GUIDE.md`](../FIX_56_ARTIFACT_SKILLS_OFFICIAL_GUIDE.md). Pools live in `domain/magicweapon/skills.go`, one per `7-N` token.
- Main: `t2` appears at artifact level 3, `t3` and `t4` at level 4 (`FillSkills`, called by `Upgrade`). `t2` is passive, `t3`/`t4` are active skills. A reset rolls the pool of its own position and may give the same skill again.
- Passives without a character stat go through `SkillGranter.BattleEffects` → `combat.Service.SetArtifactEffectProvider`: EXP and silver (`rewards.go`), SP per turn (`turn_start.go`), block chance, buff props 41/42 (`buff_reactions.go`).
- Open: upgrading artifact skills to levels 2 and 3.

## FIX_61 Artifact colors & active skills (2026-12-25)
- Main artifact display colors moved to `domain/magicweapon/formulas.go` (`DisplayColorAt`): 0–3 white (0), 4–6 green (1), 7–9 blue (2), 10–12 purple (3), 13–20 orange (4).
- All 18 active artifact skills (54 IDs, levels 1–3) now run through a hardcoded ID table (`application/combat/artifact_skill_profile.go` → `domain/combat/artifact_skill_executor.go`) instead of text keyword guessing.
- Battle SP starts full (`MaxSP`, 150) each fight and is never written back over the saved outside-battle SP (`SavedSP`). *(Superseded by FIX_62 Part B: SP now persists directly from `CurrentSP` without resetting.)*

## FIX_62(A) Artifact color, prefix, and hole display (2026-12-25)
- `domain/item/item.go` (`ToDTO`): keeps column `ColorCode` authoritative over stale `properties.colorCode` when `ItemType == ItemTypeEquipment && ColorCode > 0`.
- `application/magicweapon/upgrade.go` (`Upgrade`): writes `properties["colorCode"]` alongside `gear.ColorCode` and `properties["color"]`.
- `application/item/display_contract.go`: for `kind == 8` (main and sub artifacts) deletes `preNameType` and forces `holeNum = 0` in both `applyEquipmentDTOContract` and `ApplyEquipmentDisplayContract`, while preserving `t1..t10` skill IDs.
- `presentation/rtmp/handlers/auth/login_payload.go` and `handlers/gamedata/config.go` now emit equipment via `itemService.BuildClientItemDTO`.
- `handlers/item/hole.go` (`GetHoleNum`) and `application/item/hole.go` (`DrillEquipmentHole`, `SetHoleGem`, `BulkSetHoleGems`) reject `kind == 8` artifacts; `adminhttp/send_item.go` skips hole pre-fill for `kind == 8`.
- `domain/item/display.go` adds `*ForKind` display-name helpers that skip quality prefixes when `kind == 8`; wired into chat links, battle reward popups, orange notices, shop/VIP buy, and quest rewards.

## FIX_78 Spirituality sync, spirit items, stage calibration, RepairAll notice & miss drain (2026-12-27)
- **A (`onInitViewProp`):** Flash and H5 read spirituality from `player.property.spirituality`. Single/batch item rewards (`handlers/item/reward_callbacks.go`, `paid_package.go` — once after `charService.Update`), Thần Tu loop completion (`handlers/quest/lifecycle.go`), and magicweapon wallet updates (`handlers/magicweapon/handler.go`) now emit `SendInitViewProp` once per operation.
- **B (Items & daily limits):** Seed `supabase/seeds/zzz_fix78_spirit_items.sql` fixes `2796` (`20.000`), `3251–3253` (`20/35/50 × 2795`), `5903` (`30/50/100/200M` via `group_weight` `60/25/12/3`), `2480` (`per_level_min=500`, `per_level_max=1500`, `pool_chance=1000` in `award_rules.go`). Book `2951` activates buff `278` (1h, stacks duration, 2× `LoopSpiritualityID` only). `5919` is locked via `usageHints` without consuming or emitting `EmitItemUsed`. Daily use limits `{2795: 3, 2796: 5}` live in `player.character_item_daily_use` with atomic `consume_item_daily_use` / `refund_item_daily_use`.
- **C1 (Stage calibration):** Off-milestone level-20 bound main artifacts move once for free to the lowest `data_tbl_artifact` row where both `prop_num1 >= hp` and `prop_num2 >= speed`, preserving `StageAdd` and returning the real stone stack count (not `Ledger.Left` == 0).
- **C2 (`RepairAll`):** Returns `(outcomes, missing)` counting only damaged artifacts left unrepaired for lack of stones `2330`; handler notifies `"Không đủ đá, còn {n} Thần khí chưa sửa."` once when `missing > 0`.
- **D (Combat):** `executeArtifactDamage` gates `DrainMaxMPPct` (`Thiên Phệ`) and `DrainSPFlat` (`Tiêu Lệ`) on `artifactDamageHitTarget(dmgActions, actor.ID, target.ID)`. No extra RNG calls; `Tiêu Lệ` keeps real PvP SP loss (`Q9`).
