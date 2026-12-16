-- Restore clean enable flags for unimplemented activities while preserving Vietnamese names.
BEGIN;

UPDATE data.data_tbl_activity
SET enable = false
WHERE id IN (
  1, 3, 4, 5, 6, 7, 8, 10, 11, 21, 23, 31, 33, 36, 37, 40, 42, 45, 46,
  47, 48, 50, 52, 53, 54, 56, 60, 62, 67, 69, 70, 73, 74, 76, 77, 78, 83
);

COMMIT;
