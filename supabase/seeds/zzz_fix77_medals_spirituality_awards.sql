BEGIN;

UPDATE data.data_tbl_item_award
SET award_id = 242, type = 35, count = 10, rate = 100, payload = '{"guaranteed": true}'::jsonb
WHERE item_id = 1084;

UPDATE data.data_tbl_item_award
SET award_id = 242, type = 35, count = 50, rate = 100, payload = '{"guaranteed": true}'::jsonb
WHERE item_id = 1083;

UPDATE data.data_tbl_item_award
SET award_id = 242, type = 35, count = 100, rate = 100, payload = '{"guaranteed": true}'::jsonb
WHERE item_id = 1085;

UPDATE data.data_tbl_item_award
SET award_id = 242, type = 35, count = 500, rate = 100, payload = '{"guaranteed": true}'::jsonb
WHERE item_id = 1453;

UPDATE data.data_tbl_item_award
SET award_id = 242, type = 35, count = 1000, rate = 100, payload = '{"guaranteed": true}'::jsonb
WHERE item_id = 1086;

UPDATE data.data_tbl_quest_award
SET item_id = 1453
WHERE qid = 1673 AND type = 29;

UPDATE data.data_tbl_quest_award
SET item_id = 1086
WHERE qid = 1674 AND type = 29;

DELETE FROM data.data_tbl_item_award WHERE item_id = 2336 AND id <> 160824;
INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES (160824, 2336, 241, 35, 400000, 100, 0, 0, '{"guaranteed": true}'::jsonb)
ON CONFLICT (id) DO UPDATE SET
    item_id = EXCLUDED.item_id,
    award_id = EXCLUDED.award_id,
    type = EXCLUDED.type,
    count = EXCLUDED.count,
    rate = EXCLUDED.rate,
    quality = EXCLUDED.quality,
    pre_name_type = EXCLUDED.pre_name_type,
    payload = EXCLUDED.payload;

DELETE FROM data.data_tbl_item_award WHERE item_id = 2795 AND id <> 160863;
INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
VALUES (160863, 2795, 241, 35, 20000, 100, 0, 0, '{"guaranteed": true}'::jsonb)
ON CONFLICT (id) DO UPDATE SET
    item_id = EXCLUDED.item_id,
    award_id = EXCLUDED.award_id,
    type = EXCLUDED.type,
    count = EXCLUDED.count,
    rate = EXCLUDED.rate,
    quality = EXCLUDED.quality,
    pre_name_type = EXCLUDED.pre_name_type,
    payload = EXCLUDED.payload;

UPDATE data.data_tbl_item_award
SET award_id = 241, type = 35, count = 20000, rate = 100, payload = '{"guaranteed": true}'::jsonb
WHERE item_id = 2992;

UPDATE data.data_tbl_item_award
SET award_id = 241, type = 35, count = 50000, rate = 100, payload = '{"guaranteed": true}'::jsonb
WHERE item_id = 2993;

UPDATE data.data_tbl_item_award
SET award_id = 241, type = 35, count = 100000, rate = 100, payload = '{"guaranteed": true}'::jsonb
WHERE item_id = 2994;

COMMIT;
