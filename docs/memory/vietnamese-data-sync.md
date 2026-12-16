# Vietnamese Data & Asset Deep Sync

- **Sync source:** `https://mcgame.beyonderluu.com/data/index.xml` (86 tables, latest build `2026-12-14T23:22:28Z`, `version=52110307f6d4`) and `/s/sv/profile/help.xml` (`4DA431A9B1C0`, `216,428 B`).
- **Tools (`scripts/`):**
  - `scripts/fetch_vi_xml/main.go`: downloads and validates all 86 XML files into `tmp_vi_xml/`, syncs `help.xml`, preserves local Vietnamese `info.html` (online `info.html` is English), and audits online `/s/` asset paths.
  - `scripts/import_vi_xml/main.go`: performs a full delta **UPSERT** (`INSERT ... ON CONFLICT (id) DO UPDATE` for new rows and targeted `UPDATE` for changed rows) across matching `data.data_tbl_*` tables, plus Vietnamese names for all 84 `data.data_tbl_activity` rows (`0..83`), writing `supabase/seeds/z_vietnamese_deep_sync.sql` (UTF-8 without BOM) and applying it via `docker exec -i supabase-db psql`.
- **SQL & Seed rules:** Static localization/data lives in `supabase/seeds/z_vietnamese_deep_sync.sql` (sorted last with `z_` prefix), never in `supabase/migrations/`. `public.accounts`, `public.gateway_config`, `public.gm_settings`, and `runtime_config.sql` are untouched.
- **Postgres pitfall:** `data.data_tbl_answer` has a column named `t`; queries using `row_to_json` must alias the table as `_row` (never `t`).
