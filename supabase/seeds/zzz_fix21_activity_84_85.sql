-- Allow activity IDs 84 (Magic King) and 85 (Sunken City) and seed both enabled activity slots.
ALTER TABLE "data"."data_tbl_activity" DROP CONSTRAINT IF EXISTS "data_tbl_activity_id_range";
ALTER TABLE "data"."data_tbl_activity" ADD CONSTRAINT "data_tbl_activity_id_range" CHECK ("id" >= 0 AND "id" <= 85);

INSERT INTO "data"."data_tbl_activity" (
    "id", "name", "style_name", "panel_key", "feature_key",
    "sort_type", "enable", "type", "flag", "note"
) VALUES
    (84, 'Ma Pháp Chi Vương', 'BtnPKZhengBa', '', 'magicking', 84, true, 2, 50, 'Vua Phép Thuật'),
    (85, 'Thành Phố Chìm Đắm', 'BtnPKZhengBa', '', 'sunken', 85, true, 2, 50, 'Thành Phố Chìm Đắm')
ON CONFLICT ("id") DO UPDATE SET
    "name" = EXCLUDED."name",
    "style_name" = EXCLUDED."style_name",
    "panel_key" = EXCLUDED."panel_key",
    "feature_key" = EXCLUDED."feature_key",
    "sort_type" = EXCLUDED."sort_type",
    "enable" = EXCLUDED."enable",
    "type" = EXCLUDED."type",
    "flag" = EXCLUDED."flag",
    "note" = EXCLUDED."note";
