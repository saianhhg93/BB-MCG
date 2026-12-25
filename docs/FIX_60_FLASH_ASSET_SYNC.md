# `FIX_60`: Đồng bộ asset Flash còn thiếu (`Q1 = Có`, `Q2 = Có`)

**Ngày thực hiện:** 2026-12-25  
**Nền:** `main` tại `05d3b461535be860296880226b5103d9a82b4e69`  
**Trạng thái:** Đã triển khai & kiểm chứng tự động; **chờ người dùng thử trong game và Claude nghiệm thu (chưa commit/push)**.

## 1. Tóm tắt thay đổi

1. **Tải và chép 47 asset Flash vào `frontend/s/res/`** (`9.673` → `9.720` file):
   - 43 file bảng 3.1 (14.231.983 byte: 35 VPT, 8 Lezi): Kim Lan Tinh Trạch (`100061`/`100062`/`500011`), 6 model thời trang (`200269..200272`, `200275..200276`), `EQUIP_FLY_000045`, 4 model tinh linh `_NEW` (`300019..300022`), và 27 icon skill/item/equip.
   - 4 file bảng 3.2 theo `Q1 = Có` (736.788 byte: 3 VPT, 1 Lezi): bản `.swf` thường của Tinh Linh `19–22` (`NPC_CRE_300019..300022.swf`).
   - Toàn bộ 47 file đạt HTTP `200`, đúng số byte từng byte, kiểm tra giải nén `CWS`/`FWS` + quét token gọi ra ngoài (`urlrequest`, `externalinterface`, `loadbytes`, `navigatetourl`, `http`) so với SWF tham chiếu cùng loại, và giải mã + so kích thước ảnh (`50x50` cho creature, `32x32` cho skill/item/equip).
   - Lưu ý: `icon/creature/NPC_CRE_500011.jpg` có dữ liệu `PNG` nằm trong tên `.jpg` (giống hệt `NPC_CRE_500010.jpg` sẵn có trong kho).
2. **Tinh Linh `19–22` dùng model riêng:** bỏ `lastFairyWithModel = 18` và nhánh `tid > lastFairyWithModel` trong `internal/application/fairy/guard.go`; bỏ nhánh `tid > 18` trong `internal/presentation/rtmp/handlers/fairy/fix57_guard_test.go`.
3. **Sửa cache `404` trên edge (`Q2 = Có`):** bỏ `always` ở dòng `Cache-Control` trong `location /s/res/` và `location /s/sv/res/` của `docker/nginx/rtmp.conf` (giữ `always` ở `Access-Control-Allow-Origin`). Đã `nginx -t` và `nginx -s reload`.
4. **Khôi phục model/icon riêng cho Kim Lan Tinh Trạch (`2331`/`2332`):**
   - Seed mới `supabase/seeds/zzz_fix60_kim_lan_models.sql` (idempotent, bọc `BEGIN; ... COMMIT;`) đặt `2331` → `2060100100061`/`3060100500011`, `2332` → `2060100100062`/`3060100500011`.
   - Thêm `apply zzz_fix60_kim_lan_models.sql` vào cuối `supabase/seeds/auto_apply_seeds.txt`.
   - Xóa 2 lệnh `UPDATE` cho `2331`/`2332` ở đầu `supabase/seeds/zzz_flash_asset_compat.sql`.
   - Cập nhật `res_code` và `icon_code` của `2331`/`2332` trong `internal/testsupport/petseed/data/special.txt`.
5. **Kiểm tra 2 HEAD cho `icon/creature/NPC_FUNC_100110.swf` (`6798ca54bf11a23671fed95526db22e4`, creature `1484` Vua Gà Tây):** không tải; ghi log riêng tại `logs/fix60_head_100110.tsv`:
   - Lezi: HTTP `404` (`content_length=237`)
   - VPT: HTTP `404` (`content_length=-1`)

## 2. Nguồn từng file (47 file)

Toàn bộ danh sách, URL, byte, SHA-256, chữ ký, kích thước ảnh và thời gian tải được lưu trong `logs/fix60_fetch.tsv` (38 GET từ VPT, 9 GET từ Lezi; 0 retry; 0 bị chặn).

## 3. Kiểm chứng đã chạy

- **Kho asset:** `9.720` file (`9.673 + 47`), kiểm tra SHA-256 toàn bộ `9.673` file baseline (`logs/fix60_baseline.tsv`): `missing=0`, `changed=0`.
- **Edge cục bộ (`http://127.0.0.1:8888`):**
  - 47/47 file mới trả `200`, đúng byte, có `Cache-Control: public, max-age=31536000, immutable`.
  - MD5 không tồn tại trả `404`, **không** có header `Cache-Control`, vẫn giữ `Access-Control-Allow-Origin: *` ở cả `/s/res/` và `/s/sv/res/`.
- **DB:**
  - Áp `zzz_fix60_kim_lan_models.sql` lần 1: `UPDATE 1` / `UPDATE 1`.
  - Áp lần 2 (idempotency): `UPDATE 0` / `UPDATE 0`.
  - Mô phỏng cài mới (`FIX_49` → `FIX_60` → `zzz_flash_asset_compat.sql`) trong transaction `ROLLBACK`: `2331` = `2060100100061` / `3060100500011`, `2332` = `2060100100062` / `3060100500011`.
- **Quét lại mã DB (`logs/fix60_check5_db_scan.txt`):**
  - `missing=0` cho toàn bộ model `creature`, `npc`, `equipt_template` (male/female), `mount_dress`, `prs_show`, `deco_show`.
  - Icon còn thiếu đúng 8 mục đã biết: `SKILL_NORMAL_000000`, `SKILL_NORMAL_180208`, `SKILL_NORMAL_180212`, `SKILL_NORMAL_200188`, `ITEM_NORMAL_990001`, `NPC_CRE_001129`, `NPC_FUNC_100096`, `NPC_FUNC_100110` (và sentinel `-1`).
- **Go (`GOARCH=amd64`):** `gofmt -l` sạch, `go vet ./...` PASS, `go test -p 4 -count=1 ./...` PASS, `go test -race -count=1 ./internal/application/fairy ./internal/presentation/rtmp/handlers/fairy ./internal/application/pet ./internal/application/combat` PASS (`0` race).

## 4. Lưu ý vận hành & commit

- Khi đưa lên production có CDN phía trước, cần xóa cache các URL `/s/res/<MD5>` mới.
- `frontend/s/res/` nằm trong `.gitignore`: khi commit (sau khi thử game & nghiệm thu), phải dùng `git add -f` cho từng file mới trong 47 file.

## 5. Checklist thử trong game (chưa thực hiện)

Xóa cache trình duyệt/Flash trước khi thử.

| Hạng mục | Thao tác | Flash | H5 |
|---|---|---|---|
| Thời trang `2434`, `2437`, `2438` | Mặc, cả nam và nữ: bảng nhân vật, trên map, trong trận | ☐ | ☐ |
| Phi hành `2436` | Bay, đáp, người khác nhìn thấy | ☐ | ☐ |
| Kim Lan `2331`, `2332` | Đi theo, trong trận, tiến hóa, icon | ☐ | ☐ |
| Tinh Linh 19–22 | Bảng quản lý, ngoại hình, hộ vệ trên map | ☐ | ☐ |
| Icon | Buff `3438`, `3441`, `3444`; vật phẩm `7275`, `7280`, `7325`; ấn `18130`–`18141` | ☐ | ☐ |
