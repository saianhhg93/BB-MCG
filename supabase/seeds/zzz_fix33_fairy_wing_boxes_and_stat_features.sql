-- FIX_33: Fix 15 Fairy summon boxes (type=86), 11 Player Wing boxes (kind=13, 0-based quality), and missing stat_feature catalog rows.

DELETE FROM data.data_tbl_item_award
WHERE item_id IN (
  3393, 3394, 3395, 3396, 3397, 3398, 3609, 3817, 3818, 4010, 4030, 6609, 6610, 6611, 7242,
  2829, 2840, 3000, 3376, 3377, 3502, 3846, 4085, 4606, 5032, 5033
);

INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload) VALUES
  (190001, 3393, 1,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190002, 3394, 2,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190003, 3395, 3,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190004, 3396, 4,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190005, 3397, 5,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190006, 3398, 6,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190007, 3609, 7,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190008, 3817, 8,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190009, 3818, 9,  86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190010, 4010, 10, 86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190011, 4030, 11, 86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190012, 6609, 12, 86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190013, 6610, 13, 86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190014, 6611, 14, 86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190015, 7242, 17, 86, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),

  (190101, 2829, 1675, 19, 1, 2500, 0, 0, '{}'::jsonb),
  (190102, 2829, 1676, 19, 1, 2500, 0, 0, '{}'::jsonb),
  (190103, 2829, 1677, 19, 1, 2500, 0, 0, '{}'::jsonb),
  (190104, 2829, 1678, 19, 1, 2500, 0, 0, '{}'::jsonb),
  (190105, 2840, 1678, 19, 4, 10000, 6, 0, '{"guaranteed":true}'::jsonb),
  (190106, 3000, 1677, 19, 1, 10000, 0, 0, '{"guaranteed":true}'::jsonb),
  (190107, 3376, 1676, 19, 1, 100, 6, 0, '{"choose":true}'::jsonb),
  (190108, 3376, 1677, 19, 1, 100, 6, 0, '{"choose":true}'::jsonb),
  (190109, 3376, 1678, 19, 1, 100, 6, 0, '{"choose":true}'::jsonb),
  (190110, 3377, 1676, 19, 1, 100, 11, 0, '{"choose":true}'::jsonb),
  (190111, 3377, 1677, 19, 1, 100, 11, 0, '{"choose":true}'::jsonb),
  (190112, 3377, 1678, 19, 1, 100, 11, 0, '{"choose":true}'::jsonb),
  (190113, 3502, 1675, 19, 1, 2500, 6, 0, '{}'::jsonb),
  (190114, 3502, 1676, 19, 1, 2500, 6, 0, '{}'::jsonb),
  (190115, 3502, 1677, 19, 1, 2500, 6, 0, '{}'::jsonb),
  (190116, 3502, 1678, 19, 1, 2500, 6, 0, '{}'::jsonb),
  (190117, 3846, 1676, 19, 1, 100, 16, 0, '{"choose":true}'::jsonb),
  (190118, 3846, 1677, 19, 1, 100, 16, 0, '{"choose":true}'::jsonb),
  (190119, 3846, 1678, 19, 1, 100, 16, 0, '{"choose":true}'::jsonb),
  (190120, 4085, 1675, 19, 1, 2500, 0, 0, '{}'::jsonb),
  (190121, 4085, 1676, 19, 1, 2500, 0, 0, '{}'::jsonb),
  (190122, 4085, 1677, 19, 1, 2500, 0, 0, '{}'::jsonb),
  (190123, 4085, 1678, 19, 1, 2500, 0, 0, '{}'::jsonb),
  (190124, 4606, 1911, 19, 1, 10000, 16, 0, '{"guaranteed":true}'::jsonb),
  (190125, 5032, 1675, 19, 1, 10000, 1, 0, '{"guaranteed":true}'::jsonb),
  (190126, 5033, 1675, 19, 1, 10000, 6, 0, '{"guaranteed":true}'::jsonb)
ON CONFLICT (id) DO UPDATE SET
  item_id = EXCLUDED.item_id,
  award_id = EXCLUDED.award_id,
  type = EXCLUDED.type,
  count = EXCLUDED.count,
  rate = EXCLUDED.rate,
  quality = EXCLUDED.quality,
  pre_name_type = EXCLUDED.pre_name_type,
  payload = EXCLUDED.payload;

WITH missing(feature_key, name, ord) AS (
  VALUES
    ('pra_buff', 'Ma Pháp Bí Trận', 1),
    ('mystery_treasure', 'Mật Bảo', 2),
    ('deco_hole', 'Hồn Khí & Phù Văn', 3),
    ('events_phase6c', 'Đồ Giám Ma Ấn (MYTC)', 4)
),
base AS (
  SELECT COALESCE((SELECT MAX(id) FROM data.data_tbl_stat_feature), 20) AS max_id
)
INSERT INTO data.data_tbl_stat_feature (id, feature_key, name, enable, bonus_ready)
SELECT base.max_id + m.ord, m.feature_key, m.name, 1, 1
FROM missing m
CROSS JOIN base
WHERE NOT EXISTS (
  SELECT 1 FROM data.data_tbl_stat_feature sf WHERE sf.feature_key = m.feature_key
);
