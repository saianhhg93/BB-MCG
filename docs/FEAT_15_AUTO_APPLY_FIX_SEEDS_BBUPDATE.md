# FEAT_15 — Tự Động Áp Seed `zzz_fix*.sql` An Toàn Vào `bb-update` & `update_server.sh`

**Ngày:** 2026-12-20  
**Phạm vi:** Cơ chế theo dõi & tự động áp các seed `zzz_fix*.sql` an toàn, idempotent trên cả **Windows (`bb-update.exe`)** và **Linux (`scripts/update_server.sh` / `bb-update-linux`)** mà không cần cài Supabase CLI trên server online.

---

## 1. Hiện tượng

Trước `FEAT_15`, mỗi khi `git pull` cập nhật server qua `bb-update.exe` hoặc `scripts/update_server.sh`, quản trị viên phải tự mở SQL và chạy tay từng file `supabase/seeds/zzz_fix*.sql` (như `zzz_fix33`, `zzz_fix35`, `zzz_fix36`). Dễ bỏ sót seed mới hoặc vô tình chạy nhầm các seed chứa DDL / ghi đè `public.gateway_config` / ghi đè `public.gm_settings`.

---

## 2. Nguyên nhân gốc rễ

- `cmd/bbupdate/main.go` và `scripts/update_server.sh` chỉ thực hiện `git pull` → `RenderConfigXML` → assets → `docker compose up -d --build`, hoàn toàn không có bước đối chiếu và áp các seed sửa dữ liệu game.
- Chưa có bảng theo dõi checksum (`public.applied_fix_seeds`) và chưa có manifest phân loại nguồn sự thật duy nhất (`apply` vs `skip`) cho các file `supabase/seeds/zzz_fix*.sql`.

---

## 3. Giải pháp

### A. Bảng theo dõi & Migration
- Tạo bảng `public.applied_fix_seeds` (`filename text PRIMARY KEY`, `sha256 text NOT NULL`, `applied_at timestamptz NOT NULL DEFAULT now()`) có bật RLS, cấp quyền cho `postgres`/`service_role` và thu hồi quyền của `anon`/`authenticated`.
- Migration capture qua `supabase db diff --db-url "$DB_URL" -f applied_fix_seeds`: [20261220013820_applied_fix_seeds.sql](file:///d:/MCG/supabase/migrations/20261220013820_applied_fix_seeds.sql).
- Trong runtime của `bb-update` và `scripts/update_server.sh`, luôn chạy `CREATE TABLE IF NOT EXISTS public.applied_fix_seeds (...)` để server online cũ chưa chạy migration vẫn hoạt động mà không cần Supabase CLI.

### B. Manifest nguồn sự thật duy nhất (`supabase/seeds/auto_apply_seeds.txt`)
Phân loại toàn bộ **14/14** file `zzz_fix*.sql` hiện có trên disk (**7 `apply` / 7 `skip`**), được kiểm chứng tự động bởi unit test `TestAutoApplyManifest_CoversAllZZZFixSeeds`:

| File | Hành động | Lý do / Ghi chú |
|---|---|---|
| `zzz_fix20_pet_skill_data_cleanup.sql` | **`apply`** | Thuần sửa dữ liệu tĩnh (`data_tbl_creature_handbook`, `data_tbl_skill`, `data_tbl_creature_skill`), idempotent |
| `zzz_fix21_activity_84_85.sql` | `skip` | Chứa `ALTER TABLE` DDL trên `data.data_tbl_activity` (đã có trong migration `FIX_34`) |
| `zzz_fix22_schema_and_data.sql` | `skip` | Chứa DDL (bảng/hàm) trộn DML (đã có trong migration `FIX_34`) |
| `zzz_fix23_shop_tabs_and_security.sql` | `skip` | Chứa DDL RLS/GRANT + cập nhật tab shop sandbox |
| `zzz_fix24_activity_astrology_level.sql` | **`apply`** | Thuần `UPDATE data.data_tbl_activity` (`id=28`), idempotent |
| `zzz_fix25_auth_id_or_email_and_indexes.sql` | `skip` | Chứa DDL (hàm auth / index trên `public.accounts`) |
| `zzz_fix26_channel_names_bb_mcg.sql` | `skip` | Chạm `public.gateway_config` (cấu hình kênh theo môi trường) |
| `zzz_fix28_p1_activities.sql` | `skip` | Chứa DDL (`player.guild_war_ranks` + function) |
| `zzz_fix31a_gm_announcements_and_activity_dedup.sql` | `skip` | Ghi đè `public.gm_settings` (`headline`, `repeat_sys_msgs`) |
| `zzz_fix31c_disable_dead_activity_slots.sql` | **`apply`** | Thuần `UPDATE data.data_tbl_activity` (`enable=false` cho slot chết), idempotent |
| `zzz_fix32_wing_light_bag_loot.sql` | **`apply`** | Thuần sửa loot túi `3859` trong `data.data_tbl_item_award`, idempotent |
| `zzz_fix33_fairy_wing_boxes_and_stat_features.sql` | **`apply`** | Thuần sửa 15 túi Tinh Linh, 11 túi Cánh, `data_tbl_stat_feature`, idempotent |
| `zzz_fix35_pet_stat_features.sql` | **`apply`** | Thuần cập nhật `data.data_tbl_stat_feature` (`pet_guard` & scope `pet`), idempotent |
| `zzz_fix36_monster_heart_boxes_and_corridor.sql` | **`apply`** | Thuần sửa 13 rương Ma Tâm & 32 dòng HLVT `2301..2308`, idempotent |

### C. Bộ chạy seed an toàn (`internal/deploytool/seeds.go` + `cmd/bbupdate/main.go` + `scripts/update_server.sh`)
- **Đọc chuẩn UTF-8 & SHA-256:** Đọc file trực tiếp bằng Go (bỏ BOM UTF-8, chặn UTF-8 lỗi), không pipe qua PowerShell.
- **Static SQL Safety Guard (fail-fast):** Bóc SQL comment (`--`, `/* */`, tôn trọng chuỗi `'...'`), từ chối chạy nếu xuất hiện `public.gateway_config`, `gateway_config`, `player.accounts`, `player.characters`, `DROP TABLE`, `TRUNCATE`, hoặc `DELETE FROM player.`. Chặn path traversal (`..`, `/`, `\`).
- **Đối chiếu checksum:**
  - Khớp `sha256` → bỏ qua.
  - Lệch `sha256` → in `[WARN]` rõ ràng và bỏ qua (không tự ghi đè).
  - Chưa áp → `docker cp` vào `/tmp/bb_seed_<unique>.sql` (luôn xóa trong `defer`/`trap`), chạy `psql -v ON_ERROR_STOP=1` (`-1` nếu không chứa `BEGIN`/`COMMIT`/`CONCURRENTLY`), chỉ ghi bảng sau khi `psql` thoát `0`, gặp lỗi là dừng ngay.
- **CLI flags đồng bộ Win & Linux:**
  - `-dry-run-seeds` / `--dry-run-seeds`: chỉ liệt kê seed sẽ áp / bỏ qua / cảnh báo lệch checksum.
  - `-baseline-seeds` / `--baseline-seeds`: đánh dấu các seed `apply` đã chạy tay trước đó vào `public.applied_fix_seeds` mà không thực thi SQL.
  - `-skip-seeds` / `--skip-seeds`: bỏ qua bước áp seed trong lần cập nhật hiện tại.

---

## 4. Cách kiểm tra

- **Unit tests (`internal/deploytool/seeds_test.go`):**
  - `TestAutoApplyManifest_CoversAllZZZFixSeeds`
  - `TestParseSeedManifest`
  - `TestValidateSafeSeedSQL`
  - `TestReadNormalizedUTF8SQL`
  - `TestNeedsSingleTransaction`
  - `TestRunAutoFixSeeds_Lifecycle`
- **Quality Gate (`logs/build_test_feat15_20261220.log`):**
  - Inline comment check: `0 inline comments found`.
  - `BIN_BUILD_EXIT=0` (đủ 7 binary Windows + Linux: `bb-install.exe`, `bb-update.exe`, `bb-publish.exe`, `MCGameLauncher.exe`, `bb-install-linux`, `bb-update-linux`, `bb-publish-linux`, đã đồng bộ `_output/tools/`).
  - `BASH_SYNTAX_EXIT=0` (`bash -n scripts/update_server.sh`).
  - `VET_EXIT=0` (`go vet ./cmd/... ./internal/... ./pkg/...`).
  - `TEST_EXIT=0` (`./internal/deploytool/... ./cmd/...`).
  - `RACE_EXIT=0` (`go test -race ./internal/deploytool/...`).
  - `bb-publish.exe -DryRun` → `DRY_RUN_OK`.
- **Live Verify trên `supabase-db`:**
  - Chạy `-dry-run-seeds` (Go & Bash) OK.
  - Chạy thật 2 lần liên tiếp với `-skip-docker`: lần 1 áp & ghi nhận đủ **7/7** seed; lần 2 bỏ qua đủ **7/7** seed (`applied=0`).
  - `public.gateway_config` & `public.gm_settings` giữ nguyên 100%.

### Hướng dẫn áp lần đầu trên server online
- **Nếu server online ĐÃ chạy tay** các seed `zzz_fix20..zzz_fix36`:
  - Windows: `bb-update.exe -dir <thu_muc_cai> -baseline-seeds`
  - Linux: `./scripts/update_server.sh --baseline-seeds <thu_muc_cai>`
- **Nếu server online CHƯA chạy đủ seed** (khuyến nghị, an toàn vì 7 seed đều idempotent):
  - Windows: `bb-update.exe -dir <thu_muc_cai>`
  - Linux: `./scripts/update_server.sh <thu_muc_cai>`
