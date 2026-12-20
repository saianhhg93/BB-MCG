-- FIX_37: Fix 4 boss encounter formations (Mehdi 2275, Rada 2468, Buli 2567, Bula 2568),
-- add missing skill_pool rows for 6 type=506 pet skill books (pi=7,14,21,208,209,210),
-- and expand req_class for cross-race Siêu Cấp pet skill books (3225, 3226, 3612).

BEGIN;

DELETE FROM data.data_tbl_npc_creature
WHERE nid IN (2275, 2468, 2567, 2568);

INSERT INTO data.data_tbl_npc_creature
    (id, boss_flag, cid, end_rate, exp, exp_multi, exp_set, level, nid, q_level, start_rate, unique_flag)
VALUES
    (20556, 1, 2012, 100, 36000, 1.00, 0, 150, 2275, 3, 0, 1),
    (20557, 2, 2013, 100, 36000, 1.00, 0, 150, 2275, 3, 0, 0),

    (20585, 1, 2196, 100, 38400, 1.00, 0, 160, 2468, 3, 0, 1),

    (20586, 1, 2285, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 1),
    (20587, 2, 2284, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 0),
    (20588, 2, 2283, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 0),
    (20589, 2, 2283, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 0),
    (20590, 2, 2283, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 0),
    (21001, 2, 2283, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 0),
    (21002, 2, 2283, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 0),
    (21003, 2, 2283, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 0),
    (21004, 2, 2283, 100, 40800, 1.00, 0, 170, 2567, 3, 0, 0),

    (20591, 1, 2286, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 1),
    (20592, 2, 2287, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0),
    (20593, 2, 2288, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0),
    (20594, 2, 2288, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0),
    (20595, 2, 2288, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0),
    (21005, 2, 2289, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0),
    (21006, 2, 2289, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0),
    (21007, 2, 2289, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0),
    (21008, 2, 2289, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0),
    (21009, 2, 2289, 100, 40800, 1.00, 0, 170, 2568, 3, 0, 0)
ON CONFLICT (id) DO UPDATE SET
    boss_flag = EXCLUDED.boss_flag,
    cid = EXCLUDED.cid,
    end_rate = EXCLUDED.end_rate,
    exp = EXCLUDED.exp,
    exp_multi = EXCLUDED.exp_multi,
    exp_set = EXCLUDED.exp_set,
    level = EXCLUDED.level,
    nid = EXCLUDED.nid,
    q_level = EXCLUDED.q_level,
    start_rate = EXCLUDED.start_rate,
    unique_flag = EXCLUDED.unique_flag;

INSERT INTO data.data_tbl_skill_pool (id, pi, si)
VALUES
    (501, 7, 2388),
    (502, 7, 2608),
    (503, 7, 2611),
    (504, 14, 3113),
    (505, 14, 3117),
    (506, 14, 3119),
    (507, 21, 3120),
    (508, 21, 3121),
    (509, 21, 3122),
    (510, 208, 3915),
    (511, 209, 4749),
    (512, 210, 6635)
ON CONFLICT (id) DO UPDATE SET
    pi = EXCLUDED.pi,
    si = EXCLUDED.si;

UPDATE data.data_tbl_item_template
SET req_class = '|1|2|3|4|5|6|'
WHERE id IN (3225, 3226, 3612);

COMMIT;
