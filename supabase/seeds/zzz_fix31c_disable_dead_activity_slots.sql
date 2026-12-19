-- FIX_31C: Disable legacy dead activity slots with no click handler in ActivityCanvas.as.
UPDATE data.data_tbl_activity
SET enable = false
WHERE id IN (3, 4, 6, 7, 8, 10, 11);
