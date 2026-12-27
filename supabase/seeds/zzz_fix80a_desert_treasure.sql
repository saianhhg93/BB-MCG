UPDATE data.data_tbl_npc_creature
SET level = 60
WHERE id BETWEEN 48 AND 58
  AND nid BETWEEN 898 AND 908
  AND cid = 204
  AND level <> 60;
