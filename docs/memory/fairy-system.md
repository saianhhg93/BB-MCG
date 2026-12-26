# Fairy (Tinh Linh)

Code: `internal/domain/fairy/` (level tables, attribute formula, `GuardOf`), `internal/application/fairy/` (one file per function: `feed`, `grow`, `skill`, `skill_config`, `skin`, `guard`), `handlers/fairy/` (`push.go` lists the pushes), `statfeature/fairy_bonus.go`, `application/combat/fairy_skills.go`, `domain/combat/fairy_skill.go`, `scene/fairy_visual.go`, `handlers/auth/login_fairy.go`.

- `changeFairyState` pushes `onUpdateFairy id,'state',value`, then `onFairyOn {cid, fairy:{resCode}}` or `onFairyOff cid` to the player and to the map.
- `resCode` is the creature model of the template (`rc`) as `int64`, or of the active skin. Sending the fairy id instead gives #2044 on Flash.
- One fairy guards at a time; turning one on rests the others. Deleting the guarding fairy sends `onFairyOff`.
- The guarding fairy is in the login data and in the scene row, so it survives a relog and a map change.
- All 22 fairy models (`NPC_CRE_300001`..`300022`, both base `.swf` and `_NEW.swf`) exist in `frontend/s/res` since `FIX_60`, so every fairy guards with its own model code (`guard.go` no longer caps at 18).

## Numbers (`FIX_76`)

- A level starts at its cumulative threshold, so a new fairy has exp **1** and gexp **500**. Exp 0 draws `-1/49`. Old rows are repaired when they are loaded and saved by the next `initCharFairy`.
- Attribute given to the owner while guarding: `round(quality * satiety * (base + (level-1) * (growth + 0.2 * growLevel)))`. Quality is 20/25/30/35/40% by ten grow levels; satiety counts in full from 75 of 100. Satiety 0 gives nothing. The formula is `FairyLogic.as` / `FairyDetailCanvas.as` and the H5 `fairyDetailBonuses`.
- Passive skills 5917-5934 add the percentages of their buff row. They need the fairy to guard, not a place in the battle order.
- Satiety is stored times 100. Neither client shows a decay, so the server has none.

## RPCs

| RPC | Rule | Refusal codes |
|---|---|---|
| `fairyRaise(id, slot, 1)` | item types 601-605 only, +1 point each; answer `num` = left in the stack | `full`, `item`, `num` |
| `addFairyExp(id, [slots], n)` | `n` fruits in total over all slots, 10 a day (ICT); answer `num` = eaten | `item`, `max`, `out` |
| `fairyGrowUp(id, type)` | 100000 silver / 39 gold / 39 gold x up to 20; 20 a day | `rmb`, `lv`, `out` |
| `onSkill(id, slot)` | book `reqLevel` <= grow level, each `code_name` once, 20 places | `sindex` 1 |
| `upFairySkill(id, n)` | item 3583: 1 book, then 3 | `sindex` 2 |
| `fairySkillConfigChange` | learned active skills only; a place follows the raised skill | none |
| `setFairyResList(tid)` | 550 gold; 15 costs item 6885, 16 item 6907; 8, 9, 12, 13, 14 not on sale | unchanged list + `onSystemMidMsg` |

- Flash sends arrays as ECMA arrays. Read them with `rtmputils.AMFArrayValues` / `NormalizeAMFMap`; a plain `[]interface{}` cast was the "Sai vật phẩm" bug.
- The clients do not work out new values from the answer. After each call push `onUpdateFairy(id, key, "value")` (string value), the item stacks and `onMinusMoney`; if the fairy guards, also `onUPP` + `onInitViewProp`.
- Neither client has a call to delete, lock or replace a learned skill.
- Not in any client table, chosen by the server: points of a plain cultivation (1/20 of the grow level) and the crit chances (silver 15% small; gold 5% big, 15% small).

## Battle

- The chosen list has five places; place `n` is cast in rounds `n`, `n+5`, ... before the owner acts, and not when the owner is stunned.
- 48 active skills 6227-6277 (6233-6235 are not fairy buffs). On-hit effects pick one struck target and roll once on its first blow.
- Bí Diệm: the skill says 5/8/13% MP, the debuff row 10/15/20%. The skill text is used.
