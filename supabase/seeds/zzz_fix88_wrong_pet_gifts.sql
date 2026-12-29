-- FIX_88: fix wrong pet gift awards (1169, 1444), delete invalid pet awards (1540 + 11 PRS items),
-- replace Platinum Egg (6983) with 7 guaranteed item rows (357001..357007),
-- disable shop slot 2000745 (item 1540), and fix creature 2074 name encoding.
-- Idempotent: safe to run repeatedly.

begin;

update data.data_tbl_item_award
set award_id = 367
where item_id = 1169 and type = 12 and award_id = 455;

update data.data_tbl_item_award
set award_id = 32
where item_id = 1444 and type = 12 and award_id = 331;

delete from data.data_tbl_item_award
where type = 12
  and item_id in (1540, 5303, 5304, 5305, 5342, 5351, 6187, 6196, 6201, 6295, 6527, 6528);

delete from data.data_tbl_item_award
where (item_id = 6983 and type = 12)
   or id between 357001 and 357007;

insert into data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, payload, pre_name_type)
select v.id, v.item_id, v.award_id, v.type, v.count, v.rate, v.quality, v.payload::jsonb, 0 from (values
    (357001,6983,2335,29,26,100,0,'{"guaranteed":true}'),
    (357002,6983,4162,29,1,100,0,'{"guaranteed":true}'),
    (357003,6983,3836,29,1,100,0,'{"guaranteed":true}'),
    (357004,6983,4595,29,2,100,0,'{"guaranteed":true}'),
    (357005,6983,6769,29,16,100,0,'{"guaranteed":true}'),
    (357006,6983,653,29,4,100,0,'{"guaranteed":true}'),
    (357007,6983,6883,29,1,100,0,'{"guaranteed":true}')
) as v(id, item_id, award_id, type, count, rate, quality, payload);

update data.data_tbl_shop_slot
set is_enabled = false
where id = 2000745 and item_id = 1540;

update data.data_tbl_creature
set name = 'Ma Nhãn'
where id = 2074;

commit;
