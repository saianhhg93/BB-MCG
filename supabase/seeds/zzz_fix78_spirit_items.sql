-- FIX_78: rewards of the spirit items 2796, 3251..3253, 5903 and 2480.
-- Row ids are taken after max(id): zzz_fix43 numbers its rows by box position, so a fixed id can belong to another
-- box on a server that ran an older zzz_fix43 (FIX_105). Column "ord" only keeps the row order.
-- Safe to run repeatedly.

BEGIN;

DELETE FROM data.data_tbl_item_award
WHERE item_id IN (2796, 3251, 3252, 3253, 5903)
   OR (item_id = 2480 AND type = 35 AND award_id = 241);

UPDATE data.data_tbl_item_award
SET rate = 10000,
    payload = coalesce(payload, '{}'::jsonb) || '{"pool_chance": 1000}'::jsonb
WHERE item_id = 2480;

INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
SELECT (SELECT coalesce(max(id), 0) FROM data.data_tbl_item_award) + row_number() OVER (ORDER BY v.ord),
       v.item_id, v.award_id, v.type, v.count, 10000, 0, 0, v.payload::jsonb
FROM (VALUES
  (1, 2796, 241, 35, 20000, '{"guaranteed": true}'),
  (2, 3251, 2795, 29, 20, '{"guaranteed": true}'),
  (3, 3252, 2795, 29, 35, '{"guaranteed": true}'),
  (4, 3253, 2795, 29, 50, '{"guaranteed": true}'),
  (5, 5903, 241, 35, 30000000, '{"group": "g1", "group_weight": 60}'),
  (6, 5903, 241, 35, 50000000, '{"group": "g2", "group_weight": 25}'),
  (7, 5903, 241, 35, 100000000, '{"group": "g3", "group_weight": 12}'),
  (8, 5903, 241, 35, 200000000, '{"group": "g4", "group_weight": 3}'),
  (9, 2480, 241, 35, 500, '{"guaranteed": true, "per_level_min": 500, "per_level_max": 1500}')
) AS v (ord, item_id, award_id, type, count, payload);

COMMIT;
