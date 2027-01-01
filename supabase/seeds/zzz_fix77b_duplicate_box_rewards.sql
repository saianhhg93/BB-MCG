-- FIX_117: boxes 1083-1086 and 1453 must pay their spirituality reward once.
-- zzz_fix77 rewrote every row of these boxes to the same guaranteed reward, so servers that held
-- 16 rows per box paid 16 times. Keeps the oldest of each group of identical rows. Safe to run again.
-- The name sorts right after zzz_fix77 because a fresh install runs the seeds by name.
DELETE FROM data.data_tbl_item_award a
USING data.data_tbl_item_award b
WHERE a.item_id IN (1083, 1084, 1085, 1086, 1453)
  AND b.item_id = a.item_id
  AND b.id < a.id
  AND (b.award_id, b.type, b.count, b.rate, b.quality, b.pre_name_type, b.payload)
      IS NOT DISTINCT FROM (a.award_id, a.type, a.count, a.rate, a.quality, a.pre_name_type, a.payload);
