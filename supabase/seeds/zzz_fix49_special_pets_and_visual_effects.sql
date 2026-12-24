-- FIX_49: art, icons and starting skills of the five special pets and their evolved forms, in the codes both clients can
-- load. Kim Lan Tinh Trach (2331, evolved 2332) has models of its own on H5 only; the Flash store has none, so a server
-- that still holds 2060100100061/062 or the short code 2292 shows a bare shadow in battle. It shares the Loi Lan Anh
-- models, which exist for both clients. Until now only zzz_flash_asset_compat.sql did this, and update_server never ran
-- that file. Skills above 7056 are unknown to the Flash main file, so the pet's wild skills use their Flash twins.
-- Safe to run repeatedly.

begin;

update data.data_tbl_creature c
set res_code = v.res_code,
    icon_code = v.icon_code
from (values
    (2279, 2060100100053, 3060100500007),
    (2280, 2060100100054, 3060100500007),
    (2281, 2060100100055, 3060100500008),
    (2282, 2060100100056, 3060100500008),
    (2290, 2060100100057, 3060100500009),
    (2291, 2060100100058, 3060100500009),
    (2292, 2060100100059, 3060100500010),
    (2293, 2060100100060, 3060100500010),
    (2331, 2060100100059, 3060100500010),
    (2332, 2060100100060, 3060100500010)
) as v(id, res_code, icon_code)
where c.id = v.id
  and (c.res_code is distinct from v.res_code or c.icon_code is distinct from v.icon_code);

update data.data_tbl_skill s
set icon_code = v.icon_code
from (values
    (7059, 4140200100550), (7060, 4140200100550), (7061, 4140200100550),
    (7065, 4140200100551), (7066, 4140200100551), (7067, 4140200100551),
    (7068, 4140200100550), (7069, 4140200100550), (7070, 4140200100550),
    (7071, 4140200100550), (7072, 4140200100550), (7073, 4140200100550),
    (7074, 4140200100550), (7075, 4140200100550), (7076, 4140200100550),
    (7077, 4140200100532), (7078, 4140200100532), (7079, 4140200100532),
    (7080, 4140200100550)
) as v(id, icon_code)
where s.id = v.id and s.icon_code is distinct from v.icon_code;

update data.data_tbl_creature_skill
set sid = case sid when 7065 then 7050 else 7054 end
where cid = 2331 and sid in (7065, 7074);

commit;
