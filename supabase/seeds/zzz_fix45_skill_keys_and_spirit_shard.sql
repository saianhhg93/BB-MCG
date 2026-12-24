-- FIX_45: contents of the skill book keys and the spirit shard, which had no award rows and failed on use.
-- 1578: one of the five advanced plant pet skill books. 1564: one of the seventeen dragon pet skill books.
-- 4724: 100 Anh Linh points (award type 35, currency 238 = pvePoint), the amount written in its description.
-- Row ids 291000..291999 are reserved for this seed. Safe to run repeatedly.

begin;

delete from data.data_tbl_item_award
where item_id in (1564, 1578, 4724)
   or id between 291000 and 291999;

insert into data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, payload, pre_name_type)
select v.id, v.item_id, v.award_id, v.type, v.count, v.rate, v.quality, v.payload::jsonb, 0 from (values
    (291000,1578,1574,29,1,100,0,'{}'),
    (291001,1578,1575,29,1,100,0,'{}'),
    (291002,1578,1576,29,1,100,0,'{}'),
    (291003,1578,1577,29,1,100,0,'{}'),
    (291004,1578,1725,29,1,100,0,'{}'),
    (291005,1564,1126,29,1,100,0,'{}'),
    (291006,1564,1127,29,1,100,0,'{}'),
    (291007,1564,1128,29,1,100,0,'{}'),
    (291008,1564,1549,29,1,100,0,'{}'),
    (291009,1564,1550,29,1,100,0,'{}'),
    (291010,1564,1551,29,1,100,0,'{}'),
    (291011,1564,1552,29,1,100,0,'{}'),
    (291012,1564,1553,29,1,100,0,'{}'),
    (291013,1564,1554,29,1,100,0,'{}'),
    (291014,1564,1555,29,1,100,0,'{}'),
    (291015,1564,1556,29,1,100,0,'{}'),
    (291016,1564,1557,29,1,100,0,'{}'),
    (291017,1564,1558,29,1,100,0,'{}'),
    (291018,1564,1560,29,1,100,0,'{}'),
    (291019,1564,1561,29,1,100,0,'{}'),
    (291020,1564,1562,29,1,100,0,'{}'),
    (291021,1564,1563,29,1,100,0,'{}'),
    (291022,4724,238,35,100,100,0,'{"guaranteed":true,"notice":"Nhận được 100 điểm Anh Linh."}')
) as v(id, item_id, award_id, type, count, rate, quality, payload);

commit;
