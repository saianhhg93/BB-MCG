-- FIX_106: quests 50170 and 50171 (exchange 5 "Mảnh Ghép" for a fairy box at NPC 272) need items 3831 and 3832, which
-- exist neither in the item table nor in the client. start_npc = -1 is how other quests are kept without being offered.
BEGIN;

UPDATE data.data_tbl_quest q
SET start_npc = -1
WHERE q.id IN (50170, 50171)
  AND q.start_npc = 272
  AND EXISTS (
    SELECT 1 FROM data.data_tbl_quest_require r
    WHERE r.qid = q.id AND r.type = 29
      AND NOT EXISTS (SELECT 1 FROM data.data_tbl_item_template i WHERE i.id = r.item_id)
  );

COMMIT;
