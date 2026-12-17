-- FIX_20.4: clean orphan handbook/skill/creature_skill references and missing icon_code values in static data.
BEGIN;

UPDATE data.data_tbl_creature_handbook
SET skill_id1 = NULL
WHERE id = 65 AND skill_id1 = 5916;

UPDATE data.data_tbl_skill SET buff_id = 656 WHERE id = 3155;
UPDATE data.data_tbl_skill SET buff_id = -1 WHERE id = 5973;
UPDATE data.data_tbl_skill SET buff_id = 2487 WHERE id = 5977;
UPDATE data.data_tbl_skill SET buff_id = -1 WHERE id = 3741;

DELETE FROM data.data_tbl_creature_skill
WHERE cid IN (281, 283, 345, 500, 594, 757, 758, 886);

DELETE FROM data.data_tbl_creature_skill
WHERE (cid = 152 AND sid = 2654)
   OR (cid = 169 AND sid = 2602)
   OR (cid = 231 AND sid = 2345);

UPDATE data.data_tbl_skill SET icon_code = 4140200000018 WHERE id = 3158;
UPDATE data.data_tbl_skill SET icon_code = 4140200100504 WHERE id IN (60723, 60724);
UPDATE data.data_tbl_skill SET icon_code = 4140200100204 WHERE id = 6041;
UPDATE data.data_tbl_skill SET icon_code = 4140200000003 WHERE id IN (4894, 4896);
UPDATE data.data_tbl_skill SET icon_code = 4140200100362 WHERE id IN (4827, 6045);
UPDATE data.data_tbl_skill SET icon_code = 4140200000062 WHERE id = 5400;
UPDATE data.data_tbl_skill SET icon_code = 4140200000024 WHERE id = 5466;
UPDATE data.data_tbl_skill SET icon_code = 4140200100550 WHERE id IN (5467, 5468, 5469);
UPDATE data.data_tbl_skill SET icon_code = 4140200100365 WHERE id = 5730;
UPDATE data.data_tbl_skill SET icon_code = 4140200000040 WHERE id IN (5880, 6008);
UPDATE data.data_tbl_skill SET icon_code = 4140200100550 WHERE id IN (3783, 3789, 3790, 3791, 3792, 3795);

COMMIT;
