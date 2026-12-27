DELETE FROM data.data_tbl_creature_loot
WHERE item_id = 2825 AND qid = 5185 AND cid IN (954, 955);

UPDATE data.data_tbl_map_creature AS mc
SET start_rate = v.low, end_rate = v.high
FROM (VALUES (713, 0, 4), (714, 4, 8), (715, 8, 12), (716, 12, 16), (717, 16, 20), (718, 20, 100)) AS v (cid, low, high)
WHERE mc.mid = 512 AND mc.cid = v.cid
  AND (mc.start_rate, mc.end_rate) IS DISTINCT FROM (v.low, v.high);
