BEGIN;

DELETE FROM data.data_tbl_item_award WHERE item_id = 2796;
INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES (160865, 2796, 241, 35, 20000, 10000, 0, 0, '{"guaranteed": true}'::jsonb);

DELETE FROM data.data_tbl_item_award WHERE item_id IN (3251, 3252, 3253);
INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES
  (160956, 3251, 2795, 29, 20, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (160958, 3252, 2795, 29, 35, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (160960, 3253, 2795, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb);

DELETE FROM data.data_tbl_item_award WHERE item_id = 5903;
INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES
  (329029, 5903, 241, 35, 30000000, 10000, 0, 0, '{"group": "g1", "group_weight": 60}'::jsonb),
  (329030, 5903, 241, 35, 50000000, 10000, 0, 0, '{"group": "g2", "group_weight": 25}'::jsonb),
  (329031, 5903, 241, 35, 100000000, 10000, 0, 0, '{"group": "g3", "group_weight": 12}'::jsonb),
  (329032, 5903, 241, 35, 200000000, 10000, 0, 0, '{"group": "g4", "group_weight": 3}'::jsonb);

UPDATE data.data_tbl_item_award
SET rate = 10000,
    payload = coalesce(payload, '{}'::jsonb) || '{"pool_chance": 1000}'::jsonb
WHERE item_id = 2480 AND id <> 356136;

DELETE FROM data.data_tbl_item_award WHERE id = 356136;
INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES (356136, 2480, 241, 35, 500, 10000, 0, 0, '{"guaranteed": true, "per_level_min": 500, "per_level_max": 1500}'::jsonb);

COMMIT;
