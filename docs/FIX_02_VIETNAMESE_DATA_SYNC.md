# FIX_02 — Deep Sync Assets/SWF & UPSERT 86 Bảng XML Tiếng Việt

> **Ngày thực hiện:** 2026-12-16  
> **Phase:** Phase 2 (`00_MASTER_PLAN.md`)  
> **Trạng thái:** Đã hoàn thành & Kiểm tra đạt 100%

---

## 1. Hiện tượng / Vấn đề
- Dữ liệu seed gốc của `luthebao/mcgame` (`da07d97`, mốc `2026-10-06`) còn thiếu nhiều bản ghi mới (vật phẩm, quái, bản đồ, kỹ năng, NPC, công thức, shop slot) so với server online `https://mcgame.beyonderluu.com` (build `2026-12-14T23:22:28Z`).
- Bảng `data.data_tbl_activity` vẫn hiển thị tên tiếng Anh/nội bộ (`Boss Daily`, `BtnTestAct`...).
- `frontend/s/sv/profile/help.xml` trong bản gốc (`216,518 B`, SHA-256 `FFBA625642EA`) cũ hơn bản online (`216,428 B`, SHA-256 `4DA431A9B1C0`), trong khi `info.html` trên bản online lại là tiếng Anh còn bản local đang là Tiếng Việt.
- Script `fetch_vi_xml.go` / `import_vi_xml.go` ở `_old` bị hardcode đường dẫn `D:\Gdrive\MCG` và chỉ `UPDATE` chuỗi hiển thị, chưa thực hiện **UPSERT đầy đủ bản ghi mới**.

---

## 2. Nguyên nhân gốc rễ
1. **Lệch phiên bản dữ liệu (`2026-10-06` vs `2026-12-14`):** Qua đối chiếu `https://mcgame.beyonderluu.com/data/index.xml` (86 bảng), có **26/86 bảng** chứa thêm `+1,482` bản ghi mới và hàng nghìn bản ghi cập nhật Tiếng Việt.
2. **Phân phối tài nguyên trên bản online:** Qua quét trang chủ, `config.xml` và probe các đường dẫn tài nguyên thực tế (`resCode`, `iconCode`, `GameLoaders.swf`, `6a41a5ba5c0006ab4e0c1321a2b05027`, `s/res/*.swf`), server online hiện chỉ phục vụ công khai `/data/*.xml` và `/s/sv/profile/{config.xml,help.xml,info.html}` (còn client được chuyển hướng sang H5/OTA tại `mch5.beyonderluu.com` và `ota-mcgame.beyonderluu.com`, các đường dẫn `/s/sv/*.swf` và `/s/res/*.swf` trả về `404`). Bộ Flash `GameLoaders.swf`, `6a41a5ba5c0006ab4e0c1321a2b05027` và `9,673` file trong `frontend/s/res/` tại `D:\MCG` đã trùng khớp `100%` với bản Việt hóa trong `_old`.
3. **Bẫy SQL alias trên `data_tbl_answer`:** Bảng `data_tbl_answer` có cột tên `t`, nên truy vấn `row_to_json(t)` bị Postgres hiểu nhầm là cột `t` kiểu `text`; cần đặt alias là `_row`.

---

## 3. Giải pháp đã áp dụng
- **[`scripts/fetch_vi_xml.go`](../scripts/fetch_vi_xml.go):**
  - Viết sạch theo chuẩn `CLAUDE.md` (Go thuần, không inline comment, không hardcode path).
  - Tải đồng thời `index.xml` (`version=52110307f6d4`, `built=2026-12-14T23:22:28Z`) và toàn bộ **86/86** XML từ `mcgame.beyonderluu.com/data/`, kiểm tra valid XML & UTF-8.
  - Đồng bộ `frontend/s/sv/profile/help.xml` mới nhất (`4DA431A9B1C0`, `216,428 B`) và **giữ nguyên** `frontend/s/sv/profile/info.html` Tiếng Việt (`818A7078EE1F`), không để bản tiếng Anh online ghi đè.
  - Tích hợp `-probe-assets` kiểm tra đường dẫn SWF/res thực tế và in SHA-256 đối chiếu `frontend/s/sv/`.
- **[`scripts/import_vi_xml.go`](../scripts/import_vi_xml.go):**
  - Thực hiện **Full Delta UPSERT**: đối chiếu từng dòng XML với DB qua `row_to_json(_row)`, tự động map tên thuộc tính camelCase/acronym (`classIDs` → `class_ids`, `pN1` → `p_n1`), điền giá trị mặc định an toàn cho cột `NOT NULL` khi `INSERT` bản ghi mới, và giữ nguyên chuỗi Tiếng Việt hiện có nếu XML rỗng/`???`.
  - Áp dụng tên Tiếng Việt cho toàn bộ **84 dòng** `data.data_tbl_activity` (`0..83`).
  - Xuất seed chuẩn UTF-8 without BOM tại [`supabase/seeds/z_vietnamese_deep_sync.sql`](../supabase/seeds/z_vietnamese_deep_sync.sql) (`3,892,240 bytes`) và nạp trực tiếp vào PostgreSQL (`APPLIED_DEEP_SYNC_OK`). Tuyệt đối không đụng tới `public.accounts`, `public.gateway_config`, `public.gm_settings`, `runtime_config.sql`.

---

## 4. Cách kiểm tra (Verification)
1. **Build & Chạy pipeline:**
   - `go build -o bin\fetch_vi_xml.exe ./scripts/fetch_vi_xml.go` & `.\bin\fetch_vi_xml.exe` → `Data XMLs downloaded & validated: 86/86`, `help.xml synced: FFBA625642EA -> 4DA431A9B1C0`.
   - `go build -o bin\import_vi_xml.exe ./scripts/import_vi_xml.go` & `.\bin\import_vi_xml.exe` → `tables_touched=44 inserted=1482 updated=14076 skipped=100067 activity_vi=84`, `APPLIED_DEEP_SYNC_OK`.
   - `go vet ./scripts/fetch_vi_xml.go` & `go vet ./scripts/import_vi_xml.go` → `exit code 0`.
2. **Reload Cache trên `mcgame-server`:**
   - `docker compose --env-file docker\.env -f docker\docker-compose.yml restart mcgame-server`
   - Log server: `Game data loaded {"tables": 92, "total_records": 119269}` (tăng từ `117,787` lên `119,269`), gồm `items: 6568`, `equipment: 1891`, `creatures: 2045`, `maps: 239`, `npcs: 2015`, `quests: 5532`, `skills: 4934`, `buffs: 3218`.
3. **Kiểm tra PostgreSQL `UTF8` & Dữ liệu Tiếng Việt:**
   - `SHOW server_encoding;` → `UTF8`.
   - Mẫu Tiếng Việt từ `data_tbl_activity` (`Hoạt Động Hàng Ngày`, `Boss Thế Giới`, `Điểm Danh Hàng Ngày`), `data_tbl_class` (`Chiến Binh`, `Nhạc Công`, `Danh Y`), `data_tbl_item_template` (`100014|Danh Hiệu Hải Vương Nhất Kích`), `data_tbl_map` (`150006|Kiểm Tra Chiến Lực`) hiển thị chuẩn dấu Tiếng Việt, không mojibake, không bị tiếng Anh/`pt-BR` ghi đè.
   - `public.accounts` (`2`), `public.gateway_config` (`3`), `public.gm_settings` (`3`) giữ nguyên vẹn.
4. **Kiểm tra HTTP `8888` & Dọn dẹp:**
   - `HEAD http://localhost:8888/s/sv/profile/help.xml` → `200`, `Len=216428`.
   - `GET http://localhost:8888/s/sv/profile/info.html` → còn nguyên Tiếng Việt.
   - Đã xóa thư mục tạm `tmp_vi_xml/` để giữ repo gọn nhẹ.
