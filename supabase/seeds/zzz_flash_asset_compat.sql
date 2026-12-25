-- Flash SWF compatibility mapping for post-SWF skill icons/IDs (FIX_19: runs after z*/zz* seeds).
-- Kim Lan Tinh Trạch (2331/2332) model/icon overrides removed in FIX_60 (see zzz_fix60_kim_lan_models.sql).

UPDATE data.data_tbl_skill
SET icon_code = 4140200100551
WHERE id IN (7065, 7066, 7067);

UPDATE data.data_tbl_skill
SET icon_code = 4140200100550
WHERE id IN (7059, 7060, 7061, 7068, 7069, 7070, 7071, 7072, 7073, 7074, 7075, 7076, 7080);

UPDATE data.data_tbl_skill
SET icon_code = 4140200100532
WHERE id IN (7077, 7078, 7079);

UPDATE data.data_tbl_creature_skill
SET sid = 7050
WHERE cid = 2331 AND sid = 7065;

UPDATE data.data_tbl_creature_skill
SET sid = 7054
WHERE cid = 2331 AND sid = 7074;

UPDATE player.pet_skills
SET skill_id = 7050
WHERE skill_id = 7065
  AND NOT EXISTS (
    SELECT 1 FROM player.pet_skills ps2
    WHERE ps2.pet_id = player.pet_skills.pet_id AND ps2.skill_id = 7050
  );

UPDATE player.pet_skills
SET skill_id = 7054
WHERE skill_id = 7074
  AND NOT EXISTS (
    SELECT 1 FROM player.pet_skills ps2
    WHERE ps2.pet_id = player.pet_skills.pet_id AND ps2.skill_id = 7054
  );
