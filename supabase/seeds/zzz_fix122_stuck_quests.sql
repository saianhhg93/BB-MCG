-- FIX_122: quests that could not be finished.
--   31589 gives item 3790 on accept (its own give-up script removes one 3790); 31590-31593 need it to be accepted.
--   1189 asks for the single hunter king seal (923) that quest 1188 pays, instead of four.
--   5048 tells where the salmon bites (fishing_quest_catch.go) and where the crops come from.
BEGIN;

UPDATE data.data_tbl_quest
SET start_grant_item = 3790, start_grant_qty = 1
WHERE id = 31589 AND start_grant_item IS NULL;

UPDATE data.data_tbl_quest_pre
SET num = 1
WHERE qid = 1189 AND kind = 1 AND type = 29 AND item_id = 923 AND num = 4;

UPDATE data.data_tbl_quest_require
SET num = 1
WHERE qid = 1189 AND kind = 1 AND type = 29 AND item_id = 923 AND num = 4;

UPDATE data.data_tbl_quest
SET info = info || ' (Cao Lương và Cacao trồng ở nông trại, Cá Hồi câu ở Đàn Cá Cấp 7 tại Linh Lan)'
WHERE id = 5048 AND info NOT LIKE '%Linh Lan%';

COMMIT;
