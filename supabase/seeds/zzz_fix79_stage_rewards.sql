-- FIX_79: rewards of the 24 stage reward items.
-- Row ids are taken after max(id), see zzz_fix78 (FIX_105). Column "ord" only keeps the row order.
-- Safe to run repeatedly.

BEGIN;

DELETE FROM data.data_tbl_item_award WHERE item_id IN (4926,4927,4928,4929,4930,4931,4932,4933,4934,4935,4725,4726,4727,4728,4729,4730,4731,4732,4733,4734,4591,4592,4673,4674);

INSERT INTO data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, pre_name_type, payload)
SELECT (SELECT coalesce(max(id), 0) FROM data.data_tbl_item_award) + row_number() OVER (ORDER BY v.ord),
       v.item_id, v.award_id, v.type, v.count, v.rate, v.quality, v.pre_name_type, v.payload
FROM (VALUES
  (322819, 4926, 3012, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322820, 4926, 2335, 29, 6, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322821, 4926, 4758, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322822, 4926, 3740, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322823, 4926, 3911, 29, 3, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (322849, 4927, 3012, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322850, 4927, 2335, 29, 6, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322851, 4927, 4758, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322852, 4927, 3740, 29, 75, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322853, 4927, 3911, 29, 3, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322854, 4927, 3017, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (322879, 4928, 3012, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322880, 4928, 2335, 29, 6, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322881, 4928, 4758, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322882, 4928, 3740, 29, 80, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322883, 4928, 3911, 29, 3, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322884, 4928, 3017, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (322909, 4929, 3012, 29, 2, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322910, 4929, 2335, 29, 12, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322911, 4929, 4758, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322912, 4929, 3740, 29, 85, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322913, 4929, 3911, 29, 3, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322914, 4929, 4979, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (322939, 4930, 3012, 29, 2, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322940, 4930, 2335, 29, 12, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322941, 4930, 4758, 29, 60, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322942, 4930, 3740, 29, 90, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322943, 4930, 3911, 29, 5, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322944, 4930, 4979, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (322969, 4931, 3012, 29, 2, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322970, 4931, 2335, 29, 12, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322971, 4931, 4758, 29, 60, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322972, 4931, 3740, 29, 95, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322973, 4931, 3911, 29, 5, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322974, 4931, 3837, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (322975, 4931, 4979, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (322999, 4932, 3012, 29, 3, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323000, 4932, 2335, 29, 16, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323001, 4932, 4758, 29, 60, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323002, 4932, 3740, 29, 100, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323003, 4932, 3911, 29, 5, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323004, 4932, 3837, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323005, 4932, 4979, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (323029, 4933, 3012, 29, 3, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323030, 4933, 2335, 29, 16, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323031, 4933, 4758, 29, 60, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323032, 4933, 3740, 29, 100, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323033, 4933, 3911, 29, 5, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323034, 4933, 3837, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323035, 4933, 4979, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (323059, 4934, 214, 35, 30, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (323089, 4935, 214, 35, 60, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320659, 4725, 2335, 29, 4, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320660, 4725, 3740, 29, 30, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320661, 4725, 4758, 29, 10, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320689, 4726, 2335, 29, 6, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320690, 4726, 3740, 29, 40, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320691, 4726, 4758, 29, 15, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320719, 4727, 2335, 29, 8, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320720, 4727, 3740, 29, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320721, 4727, 4758, 29, 20, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320749, 4728, 2335, 29, 10, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320750, 4728, 3740, 29, 60, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320751, 4728, 4758, 29, 25, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320779, 4729, 2335, 29, 12, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320780, 4729, 3740, 29, 80, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320781, 4729, 4758, 29, 30, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320809, 4730, 2335, 29, 1, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320810, 4730, 3740, 29, 10, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320811, 4730, 4758, 29, 3, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320839, 4731, 2335, 29, 2, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320840, 4731, 3740, 29, 15, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320841, 4731, 4758, 29, 5, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320869, 4732, 2335, 29, 3, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320870, 4732, 3740, 29, 20, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320871, 4732, 4758, 29, 8, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320899, 4733, 2335, 29, 4, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320900, 4733, 3740, 29, 25, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320901, 4733, 4758, 29, 10, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (320929, 4734, 2335, 29, 5, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320930, 4734, 3740, 29, 30, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (320931, 4734, 4758, 29, 15, 10000, 0, 0, '{"guaranteed": true}'::jsonb),

  (356137, 4591, 238, 35, 500, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (131228, 4592, 238, 35, 1500, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (356138, 4673, 239, 35, 10, 10000, 0, 0, '{"guaranteed": true}'::jsonb),
  (356139, 4674, 239, 35, 50, 10000, 0, 0, '{"guaranteed": true}'::jsonb)
) AS v (ord, item_id, award_id, type, count, rate, quality, pre_name_type, payload);

COMMIT;
