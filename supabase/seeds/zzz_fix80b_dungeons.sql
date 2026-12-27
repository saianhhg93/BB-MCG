INSERT INTO data.data_tbl_creature_loot (id, b, cid, item_id, qid, quality, rate, type, qty_max, qty_min)
VALUES (358001, 1, 626, 1998, -1, 1, 15000, 29, 1, 1)
ON CONFLICT (id) DO UPDATE
SET b = excluded.b, cid = excluded.cid, item_id = excluded.item_id, qid = excluded.qid, quality = excluded.quality,
    rate = excluded.rate, type = excluded.type, qty_max = excluded.qty_max, qty_min = excluded.qty_min;

INSERT INTO data.data_tbl_quest_award (id, b, item_id, kind, num, q, qid, type)
VALUES (1080001, 1, 1977, 1, 1, 0, 3818, 29)
ON CONFLICT (id) DO UPDATE
SET b = excluded.b, item_id = excluded.item_id, kind = excluded.kind, num = excluded.num, q = excluded.q,
    qid = excluded.qid, type = excluded.type;
