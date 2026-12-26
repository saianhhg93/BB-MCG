# Guild System

## Domain layout

- `internal/domain/guild/guild.go` — `Guild`, `GuildMember`, constants; `ToDTO()` emits 18-key live wire shape.
- `internal/domain/guild/extras.go` — `GuildApplication`, `GuildWarehouseSlot`.
- `internal/application/guild/service.go` — `Repository` interface + `Service` struct.
- `internal/application/guild/service_extra.go` — enrichment helpers, `GetGuildByMemberForClient`, `GetGuildSkillData`, `enrichGuild`, etc.
- `internal/infrastructure/persistence/postgres/guild_repository_extra.go` — repo impl; `GetGuildSkillLevels` does a direct query (no PG function needed — simple two-column SELECT).

## DB schema

- `player.guilds` — 19 columns including `buildings` JSONB (read explicitly via shared `guildSelectColumns` in `scanGuild`). Note: no `icon_code`, `daily_produce`, `money_limit`, `total_exp` columns — these are stubs emitted as defaults in `ToDTO()`.
- `player.guild_skills` — `(id, guild_id, skill_id, level)`, UNIQUE on `(guild_id, skill_id)`. Managed atomically by `player.develop_guild_skill(bigint, integer, integer, integer[], bigint, bigint)`.

## Wire shape (18-key guild object, M5 parity)

`ToDTO()` emits:
- `id`, `name`, `cid`, `ln` (leader id), `level`, `exp`, `money`, `guildInfo`, `bagSlotNum`, `memLimit`, `memberNumber`, `announcement`, `joinLevelReq`, `members` — from real DB data.
- `iconCode: null` — stub; DB has only `icon` column; live capture shows `null`.
- `dailyProduce: "0"`, `daliyCost: "0"` (sic — live protocol misspelling), `moneyLimit: "0"`, `timeStamp: null`, `totalExp: g.Experience` — stubs/defaults (no backing columns).
- `time` — formatted from `g.CreatedAt` as `"2006-01-02 15:04:05"` or `nil` if zero.
- `skillData` — JSON string `{skillId: level}` from `SkillLevels map[int]int`; `"{}"` when no skills.

## skillData flow

`enrichGuild` calls `GetGuildSkillLevels` (returns `map[int]int` of skill_id→level from `guild_skills`), stores in `Guild.SkillLevels`. `buildSkillDataJSON()` serializes to JSON string. The existing `GetGuildSkillData` and `SkillDevData` are retained for backward compat with non-login guild handlers.

## Open questions (M5)

- `iconCode` has no backing DB column. Live shows `null`. When guild emblem feature lands, add `icon_code` column via Supabase CLI + `db diff` and wire it.
- `daliyCost` / `dailyProduce` / `moneyLimit` / `timeStamp` / `totalExp` as separate columns — not yet in schema. Emit defaults for now.


## FIX_22 Update (2026-12-18)
- `player.upsert_guild_skill(bigint, int, int)` supports real guild skill levels; `player.guilds.buildings` JSONB + `get_guild_buildings` / `set_guild_buildings` persist building upgrades in `zzz_fix22_schema_and_data.sql`.
- `application/guild` & `handlers/guild/{buildings,construction_rpc,updates}.go` validate `Rank <= 2`, guild funds/exp, and restrict `UpgradeGuildLevel` to Hall.

## FIX_64 Update (2026-12-26)
- **Part 0 (`G9`, `G10`):** Fixed `scanGuild` to read all 19 columns including `buildings`, removed hardcoded 5 buildings (start from 11 empty slots), unified building IDs `160 + extendID`, scoped `buildStates` by `(guildID, extendID)`, enforced DB costs/`pre_building`/`num_limit`, and committed completions atomically via `player.complete_guild_building`. Fixed Flash signposts (`000100`/`000101`) and `onDelCharactorSlot(id, sid)`.
- **Part A (`G1`, `G6`, `G7`):** Added `player.add_guild_resources`, wired Guild Loop Quest (Loop 2, round `k=1..15`: `4,000*k` guild EXP, `2,500*k` guild funds, `200*k` personal contrib), unified contribution add/spend through `guild.Service.AdjustMemberContribution` / `SpendMemberContribution` / `RefundMemberContribution` (negative delta with `p_total=0`), set guild level to Hall level on `finishUpgrade`, and blocked cheap `guildLevelUp`.
- **Part B (`G4`, `G5`, `N1`, `N2`):** Added `player.develop_guild_skill` (locked row, requires `Rank <= 2`, `use_env = 4`, levels `1..6`, not in 4 locked families, Academy `BUILD100004`, guild level >= skill level, strict next level, sufficient EXP/funds). Split `getGuildPrivateSkillData` (`{id: 1}`) from `onShowGuildSkillPanel` (`{gid, skillDevData}`). Guarded `ExecBuildFunc` with `buildingHasFunc` (`N1`) and removed `SaveGuildBuilding` (`N2`).
- **Part C (`G2`, `G3`):** Registered `addGuildSkill` (lv 1 only) and `improveGuildSkill` (next level, returns `true`/`false`) with `int64` EXP, per-character lock, and dual-store rollback. Blocked `use_env = 4` in `skill.Service.LearnSkill`/`UpgradeSkill` (`G3`).
- **Hardening (`N10`, `N5–N7`):** Fixed `player.upsert_guild_warehouse_material` ambiguous `guild_id` + added guild `FOR UPDATE` lock and full item/warehouse rollback in `ContribMaterial` (`N10`). Added full rollback on `life_skill.go` (`N5`), re-check + additive refund in `guild_skill.go` (`N6`), Warn logs on `SyncMemberContributionDelta`, and shop currency `20`/`21` sync in `shop/service.go` (`N7`).
- **Part D (`G8`):** Added `internal/domain/guildpassive/` (54-ID allow-list, levels `1..6`) and `internal/application/guildpassive/` registered via `itemService.AddCharacterBonusProvider` (separate from `classpassive`'s 112-ID suite). Applies the 6 stat families from gamedata buffs (HP, MP, phys/mag atk, phys/mag def) and persists after leaving guild (`Q1`).
- **Part E & `9.1`:** New pet-catch formula (`50/36/5` base, `missingHPBonus=65`, `deficitPenalty=2`, `[5, 95]`) with 4 new `rate_tuning` keys (`pet_catch_base_higher/equal/lower`, `pet_catch_deficit_penalty`; legacy `pet_catch_base_rate` ignored). Wired *Pet Nhanh Nhẹn* (`5187–5192`, `+40..450` flat speed prop 11 in `enrichPet` + `onRefreshPetProp`), *Thuật Bắt Thú* (`5298..5293`, `+3..18%` prop 39 into `calculateCatchRateDetailed`), and *Sức Lực Tràn Trề* (`5338..5333`, absolute `max_vigor = 100 + 40..240` via `player.set_character_max_vigor` + `onUPP` `maxVigor`).
