-- FIX_24: Align Activity 28 (BtnZiRanZhiLi / Natural Energy) icon level gate with Flash & H5 client minimum level 70.
UPDATE "data"."data_tbl_activity"
SET "flag" = 70
WHERE "id" = 28;
