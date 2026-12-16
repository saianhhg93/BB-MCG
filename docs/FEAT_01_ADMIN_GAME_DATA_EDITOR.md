# FEAT_01 — Trình Quản lý & Chỉnh sửa Dữ liệu Game (Admin Game Data & Balance Editor)

## 1. Tổng quan

Phân hệ **Quản lý & Chỉnh sửa Dữ liệu Game** (`/dashboard/game-editor`) được tích hợp trực tiếp vào **Admin Dashboard** (`dashboard/`, cổng `3000`) với giao diện **Tiếng Việt 100%**, cho phép tra cứu, chỉnh sửa trực tiếp dữ liệu game trong PostgreSQL, tự động bảo lưu các thay đổi vào file seed riêng `supabase/seeds/zz_admin_panel_overrides.sql` và kích hoạt **Hot-Reload Cache Server** ngay trên giao diện web.

---

## 2. Kiến trúc Giao diện 7 Tab (`/dashboard/game-editor`)

Liên kết điều hướng **"Cấu hình Dữ liệu Game"** được thêm vào `dashboard/src/components/sidebar.tsx`.

| STT | Tab | Bảng dữ liệu nguồn | Chức năng chính |
|---|---|---|---|
| 1 | **Vật phẩm** | `data.data_tbl_item_template`, `data.data_tbl_equipt_template` | Tìm theo ID/Tên/Loại, lọc 7 nhóm (Tất cả, Trang bị, Dược phẩm, Túi quà, Nguyên liệu, Sách kỹ năng, Khác), sửa trực tiếp Tên, Mô tả, Phẩm chất, Cấp YC, Nghề, Giá, Thời hạn (`t`), `use_type`, `prop_type`, `i1..i3`, `n1..n3` |
| 2 | **Túi quà & Phần thưởng** | `data.data_tbl_item_template`, `data.data_tbl_item_award` | Chọn túi quà, sửa thuộc tính gốc, **Thêm / Sửa / Xóa** phần thưởng với `EntityCombobox` gợi ý tìm kiếm theo tên, chỉnh Số lượng, Phẩm chất, Thời hạn (ngày), Trọng số (`rate` + % ước tính) và cờ Cố định (`guaranteed`) |
| 3 | **Kỹ năng** | `data.data_tbl_skill`, `data.data_tbl_buff` | Tìm theo ID/Tên, lọc Nhân vật/Pet, sửa Tên, Mô tả, MP/SP, Sát thương cơ bản (`exp_skill`), Hệ số (`dex_skill`), Mục tiêu, chọn `buff_id` qua gợi ý & chỉnh tỷ lệ kích hoạt `buff_rate` |
| 4 | **Pet & Sinh vật** | `data.data_tbl_creature`, `data.data_tbl_creature_skill` | Tìm theo ID/Tên, lọc Hệ nguyên tố, sửa chỉ số gốc (`att_*`), tư chất (`apt_*`), tăng trưởng (`grow_base`), phẩm chất, và **Thêm / Xóa** kỹ năng gắn liền (`data_tbl_creature_skill`) |
| 5 | **Danh hiệu** | `data.data_tbl_title`, `data.data_tbl_buff` | Tìm theo ID/Tên, sửa Tên (`n`), Điều kiện (`i`), Thời hạn (`t`), ID Buff (`b`/`buff_id`), và chỉnh trực tiếp 4 cặp chỉ số cộng thêm (`prop1..4` / `prop_num1..4`) của Buff liên kết |
| 6 | **Nhân vật & Ví tiền** | `player.characters`, `character_progression`, `character_wallet`, `character_resources`, `character_attributes` | Tìm theo Tên NV/ID/Tài khoản, hiển thị Online/Offline, sửa Level/EXP/Bậc nghề (`class_rank`), Tiền tệ (`gold`, `gold_bind`, `money`, `money_bind`, `honor`), Tiềm năng/HP/MP/SP, Thể lực/Hoạt lực, GM Level, kèm nút **"Gửi nhanh Vật phẩm / Pet / Danh hiệu"** |
| 7 | **Cấu hình Server** | `public.game_tuning`, `public.server_settings`, `public.gm_settings` | Đọc, chỉnh sửa trực tiếp (Switch/Input), thêm mới hoặc xóa tham số cân bằng (`exp_multiplier`, `drop_multiplier`, `gold_multiplier`...) và cấu hình vận hành server |

---

## 3. Backend API, Bảo lưu Seed & Hot-Reload Cache

### 3.1 API Routes (`dashboard/src/app/api/game-editor/`)
Toàn bộ 8 route đều được bảo vệ bởi `readAdminSessionFromRequest` (`admin-session.ts`) và truy vấn tham số hóa qua `createAdminClient()`:
- `items/route.ts` (`GET`, `PATCH`)
- `boxes/route.ts` (`GET`, `POST`, `PATCH`, `DELETE`)
- `skills/route.ts` (`GET`, `PATCH`)
- `creatures/route.ts` (`GET`, `POST`, `PATCH`, `DELETE`)
- `titles/route.ts` (`GET`, `PATCH`)
- `characters/route.ts` (`GET`, `PATCH`, `POST`)
- `config/route.ts` (`GET`, `PATCH`, `DELETE`)
- `reload/route.ts` (`GET` trạng thái seed bảo lưu, `POST` gửi lệnh reload tới `mcgame-server`)

### 3.2 Tự động bảo lưu vào `supabase/seeds/zz_admin_panel_overrides.sql`
- Module `dashboard/src/lib/server/admin-overrides-seed.ts` dùng hàng đợi tuần tự (in-process mutex) ghi idempotent SQL (`INSERT ... ON CONFLICT (...) DO UPDATE SET ...;` và `DELETE FROM ... WHERE ...;`) theo định dạng UTF-8 without BOM.
- `docker/docker-compose.yml` mount `../supabase/seeds:/app/supabase/seeds` vào container `mcgame-dashboard` với biến môi trường `ADMIN_OVERRIDES_SEED_PATH=/app/supabase/seeds/zz_admin_panel_overrides.sql`.

### 3.3 Go Backend Hot-Reload & Quick-Grant (`mcgame-server`)
- `internal/gamedata/manager.go`: chuyển `cache` sang `atomic.Pointer[Cache]`, bổ sung `ReloadAll(ctx) (int, int, error)` nạp toàn bộ bảng vào `Cache` mới rồi swap nguyên tử (không làm gián đoạn luồng đọc, không nhân đôi slice).
- `internal/infrastructure/config/store/store.go`: bổ sung `Reload(ctx)`.
- `internal/infrastructure/adminhttp/gamedata_reload.go`: đăng ký `POST /api/admin/gamedata/reload` (xác thực `X-Admin-Secret` / `Authorization: Bearer`), gọi `ReloadAll`, callback `appheiyaoshi.InitFromGameData`, và `configReloader.Reload`.
- `internal/infrastructure/adminhttp/player_action_grants.go`: bổ sung action `grant_pet` và `grant_title` cho `POST /api/admin/players/action` (đẩy realtime `onAddPet` / `onAddTitle` / `onAddActTitle` khi nhân vật online).

---

## 4. Kết quả Kiểm thử & Nghiệm thu

- **Go Backend**:
  - `$env:GOARCH='amd64'; go vet ./...` → 0 lỗi.
  - `go test ./internal/gamedata/... ./internal/infrastructure/adminhttp/... ./internal/infrastructure/config/store/...` → PASS (`manager_reload_test.go`, `gamedata_reload_test.go`, `player_action_grants_test.go`).
  - `go build -o bin/gameserver.exe ./cmd/gameserver` → build thành công.
- **Dashboard (`dashboard/`)**:
  - `corepack pnpm typecheck` (`tsgo --noEmit`) → 0 lỗi.
  - `corepack pnpm lint` (`next lint`) → 0 lỗi.
  - `docker compose up -d --build mcgame-server dashboard` → `pnpm build` (Linux `node:22-alpine`) thành công 30/30 routes, cả 2 container `Up`.
- **Kiểm thử End-to-End (`http://localhost:3000`)**:
  - `GET /dashboard/game-editor` → HTTP 200.
  - Tất cả 8 API GET `/api/game-editor/{items,boxes,skills,creatures,titles,characters,config,reload}` → `ok: true`.
  - Thử `PATCH /api/game-editor/items` (item `#110`) và `PATCH /api/game-editor/config` (`exp_multiplier`), xác nhận DB cập nhật và `zz_admin_panel_overrides.sql` ghi UTF-8 không BOM (`HAS_BOM=False`), dry-run SQL trong `BEGIN; ... ROLLBACK;` trên `supabase-db` thành công, sau đó hoàn nguyên về giá trị gốc.
  - `POST /api/game-editor/reload` → HTTP 200 (`tablesLoaded: 92`, `totalRecords: 179810`, `configReloaded: true`).
  - *Lưu ý*: Kiểm thử trình duyệt tương tác trực tiếp bằng `browser` subagent không thể kết nối do Chrome trên máy chưa bật Remote Debugging (`DevToolsActivePort` ENOENT); toàn bộ trang SSR và API được xác minh trực tiếp qua HTTP và PostgreSQL.

---

## 5. Cập nhật `FEAT_01B` (Thêm mới, Xóa có Backup & Khôi phục, Hình minh họa & Hiệu ứng, Bỏ Tab 6–7)

- **Gọn 5 Tab chuyên biệt**: Gỡ bỏ Tab 6 (Nhân vật) và Tab 7 (Cấu hình Server) cùng `api/game-editor/{characters,config}` vì các phân hệ quản lý người chơi và cấu hình đã có sẵn trong Admin Panel.
- **Thêm mới (`POST`) & Xóa có Backup (`DELETE`)**:
  - Cả 5 tab (**Vật phẩm / Trang bị**, **Túi quà**, **Kỹ năng**, **Pet & Sinh vật**, **Danh hiệu**) đều có nút **"+ Thêm mới"** (tự điền đầy đủ giá trị mặc định cho toàn bộ cột `NOT NULL`) và nút **"Xóa"** (kèm `AlertDialog` xác nhận).
  - Mọi thao tác xóa đều tự động sao lưu bản ghi chính + bản ghi con (`data_tbl_item_award`, `data_tbl_creature_skill`) vào `supabase/seeds/backups/deleted_records_backup.{json,sql}` (`dashboard/src/lib/server/admin-delete-backup.ts`) và cho phép khôi phục 1-click qua nút **"Kho Backup"** (`GET/POST /api/game-editor/backups`).
- **Xem, Chọn & Tải lên Hình minh họa & Hiệu ứng**:
  - Cập nhật `dashboard/src/lib/icons/resolver.ts` với đầy đủ bảng `RES_URL_WORD2` (fix 404 icon Pet `NPC_CRE_*.jpg` -> HTTP 200) và `resource/` hash candidates.
  - Thêm `/api/game-editor/assets` + component `AssetMediaPicker` (xem trước, chọn từ thư viện lưới, tải ảnh PNG/JPG/WEBP trực tiếp vào `frontend/s/res`) và `EffectSelector` (chọn hiệu ứng SWF `front_eff_id`, `attack_eff_id`, `skill_eff_id`, `bullet_id`, `res_code`, `bright_code`).
  - Tab **Danh hiệu** bổ sung **Banner xem trước màu + khung ký hiệu** trực tiếp (`0xff3737|◆|◆`) kèm bộ chọn màu và preset khung.

---

## 6. Cập nhật `FEAT_01C` (Nghề nghiệp, Xem Hình & Hiệu ứng SWF Trực quan, Lọc Chuẩn Túi quà & Chuyển Nhóm)

- **Tên nghề nghiệp trực quan**: `constants.ts` + `ClassPicker` (`_components/class-picker.tsx`) ánh xạ đầy đủ 6 nghề (`1`: Chiến Binh, `2`: Nhạc Công, `3`: Danh Y, `4`: Xạ Thủ, `5`: Thợ Săn, `6`: Hiệp Sĩ) cho `req_class` (`|1|`) trên cả Vật phẩm, Trang bị và Kỹ năng.
- **Xem trước Hình ảnh + Hiệu ứng SWF trực tiếp**:
  - Cài `@ruffle-rs/ruffle` (self-hosted tại `dashboard/public/ruffle/`, copy vào Docker runner) + `SwfPreview` (`_components/swf-preview.tsx`) + endpoint `GET /api/game-editor/swf/[code]`.
  - `EffectSelector` nâng cấp hiển thị đồng thời **Hình ảnh minh họa** + **Hiệu ứng SWF động** (hoặc hào quang phát sáng cho `bright_code` số) cho `res_code`, `bright_code` và các hiệu ứng kỹ năng.
- **Lọc chuẩn Túi quà thực thụ**:
  - Thêm hàm SQL `public.list_gift_boxes` (migration `supabase/migrations/20261216121750_list_gift_boxes_fn.sql`) chỉ lấy các vật phẩm có phần thưởng trong `data_tbl_item_award` hoặc mở trực tiếp `use_type=1 AND i1>0` (`3,363` túi quà).
  - Tab **Túi quà** cho chọn trực tiếp vật phẩm nhận được bằng `EntityCombobox` + thumbnail cho cả Simple Box (`i1`/`i2`) và Award Box.
- **Tách Bảo thạch & Chuyển nhóm Vật phẩm**:
  - Tách riêng nhóm **Bảo thạch** (`type IN (503, 504, 507)`, 102 món) khỏi **Dược phẩm** (`type IN (501, 502)`, 250 món).
  - Thêm nút **Chuyển nhóm** (`ArrowRightLeft`) trên mỗi dòng vật phẩm để chuyển nhanh giữa Dược phẩm, Bảo thạch, Túi quà, Nguyên liệu, Sách kỹ năng và Khác (lưu DB + `zz_admin_panel_overrides.sql`).
