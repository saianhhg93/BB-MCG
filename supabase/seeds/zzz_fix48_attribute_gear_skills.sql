-- FIX_48: Jery (creature 2273, evolved 2274) is the only pet with attribute gear for a skill it could never learn. Six
-- sets enhance Thiên Kim Nhất Trịch and only Jery can wear them, yet its handbook row lists the two passives alone; every
-- other pet of that generation lists its named active skill too. New pets take their skills from this row.
-- The client files get the same value from bin/patch_item_text.exe. Safe to run repeatedly.

begin;

update data.data_tbl_creature_handbook
set skill_id3 = 6950
where id = 87 and relate_id = 2273 and skill_id3 is distinct from 6950;

commit;
