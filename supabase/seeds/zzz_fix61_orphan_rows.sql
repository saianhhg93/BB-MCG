BEGIN;

DELETE FROM data.data_tbl_map_creature mc
WHERE (
    (mc.id IN (1, 2) AND mc.mid = 437)
    OR (mc.id IN (1067, 1069, 1070, 1071, 1072, 1073, 1074, 1075) AND mc.mid = 620)
    OR (mc.id IN (1085, 1086) AND mc.mid = 100)
)
AND NOT EXISTS (
    SELECT 1 FROM data.data_tbl_map m WHERE m.id = mc.mid
);

DELETE FROM data.data_tbl_creature_loot cl
WHERE cl.id = 5257 AND cl.cid = 666
AND NOT EXISTS (
    SELECT 1 FROM data.data_tbl_creature c WHERE c.id = cl.cid
);

COMMIT;
