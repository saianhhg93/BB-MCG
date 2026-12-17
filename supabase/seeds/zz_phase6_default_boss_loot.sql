INSERT INTO data.data_tbl_boss_loot (boss_nid, item_id, quality, rate, qty_min, qty_max, bound, type, source_filter, notes, is_active)
SELECT b.nid, v.item_id, v.quality, v.rate, 1, 1, false, 29, NULL, 'Default Phase 6 boss loot seed', true
FROM data.data_tbl_schedule_boss b
CROSS JOIN (
  VALUES
    (4724, 3, 25000),
    (4725, 3, 15000),
    (4753, 4, 5000)
) AS v(item_id, quality, rate)
WHERE b.nid IN (169, 170, 171, 182, 183, 184, 185, 706, 707, 708)
  AND NOT EXISTS (
    SELECT 1 FROM data.data_tbl_boss_loot existing
    WHERE existing.boss_nid = b.nid AND existing.item_id = v.item_id
  );
