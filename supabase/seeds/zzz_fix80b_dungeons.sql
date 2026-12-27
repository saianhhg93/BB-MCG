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

UPDATE data.data_tbl_npc AS n
SET pos_map_id = v.map_id, pos_x = v.x, pos_y = v.y
FROM (VALUES
  (2501, 583, 911, 245),
  (2502, 584, 1702, 1232),
  (2503, 585, 603, 1411),
  (2504, 586, 649, 291),
  (2505, 587, 965, 510),
  (2511, 584, 1638, 614),
  (2488, 583, 724, 233),
  (2491, 584, 1501, 633),
  (2489, 585, 480, 1431),
  (2497, 585, 560, 1510),
  (2490, 586, 920, 243),
  (2506, 587, 728, 1523),
  (2510, 588, 960, 630)
) AS v (id, map_id, x, y)
WHERE n.id = v.id
  AND (n.pos_map_id, n.pos_x, n.pos_y) IS DISTINCT FROM (v.map_id, v.x, v.y);

INSERT INTO data.data_tbl_npc_creature
  (id, nid, cid, level, boss_flag, exp, exp_multi, exp_set, start_rate, end_rate, unique_flag, q_level)
VALUES
  (358001, 2501, 2197, 65, 1, 6000, 1, 2, 0, 100, 1, 3),
  (358002, 2501, 2208, 63, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358003, 2501, 2208, 63, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358004, 2502, 2198, 66, 1, 6000, 1, 2, 0, 100, 1, 3),
  (358005, 2502, 2208, 64, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358006, 2502, 2208, 64, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358007, 2503, 2199, 67, 1, 6000, 1, 2, 0, 100, 1, 3),
  (358008, 2503, 2208, 65, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358009, 2503, 2208, 65, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358010, 2504, 2200, 68, 1, 6000, 1, 2, 0, 100, 1, 3),
  (358011, 2504, 2208, 66, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358012, 2504, 2208, 66, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358013, 2505, 2201, 69, 1, 6000, 1, 2, 0, 100, 1, 3),
  (358014, 2505, 2208, 67, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358015, 2505, 2208, 67, 2, 3000, 1, 2, 0, 100, 1, 3),
  (358016, 2511, 2214, 70, 1, 6000, 1, 2, 0, 100, 1, 3)
ON CONFLICT (id) DO UPDATE
SET nid = excluded.nid, cid = excluded.cid, level = excluded.level, boss_flag = excluded.boss_flag,
    exp = excluded.exp, exp_multi = excluded.exp_multi, exp_set = excluded.exp_set,
    start_rate = excluded.start_rate, end_rate = excluded.end_rate, unique_flag = excluded.unique_flag,
    q_level = excluded.q_level;
