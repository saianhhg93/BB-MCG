-- FIX_32: Ensure Túi Quà Cánh Ánh Sáng Trắng (3859) drops Cánh Ánh Sáng (1675) instead of generic fallback gear.
DELETE FROM data.data_tbl_item_award WHERE item_id = 3859;

INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES (118314, 3859, 1675, 19, 1, 10000, 0, 0, '{}'::jsonb)
ON CONFLICT (id) DO UPDATE SET
  item_id = EXCLUDED.item_id,
  award_id = EXCLUDED.award_id,
  type = EXCLUDED.type,
  count = EXCLUDED.count,
  rate = EXCLUDED.rate,
  quality = EXCLUDED.quality,
  pre_name_type = EXCLUDED.pre_name_type,
  payload = EXCLUDED.payload;
