# REVIEW `FIX_60`: Đồng bộ asset Flash còn thiếu

**Kết luận: PASS.** Không cần sửa gì trước khi commit. Còn **một điều kiện**: người dùng thử trong game theo mục 6 của `RESULT_FIX60.md`.
**Reviewer:** Claude, 25/12/2026. Chỉ đọc; không sửa code, không gửi request ra ngoài, không commit.

## 1. Asset và 2 HEAD: đạt

| Kiểm tra (chạy lại độc lập) | Kết quả |
|---|---|
| `fix60_fetch.tsv` so với bảng 3.1 và 3.2 của TASK | Đủ 47/47: đúng đường dẫn, MD5, số byte, host. 38 VPT, 9 Lezi |
| SHA-256 file trong kho so với log và `temp/fix60_assets/` | 47/47 khớp |
| 19 SWF | Giải nén hết, đúng độ dài header; không có `URLRequest`, `ExternalInterface`, `loadBytes`, `navigateToURL`, `http` |
| 28 ảnh | CRC đúng, giải nén được; 27 icon 32×32, 1 icon creature 50×50 |
| 9.673 file baseline | 0 file đổi, theo SHA-256 trong baseline và theo `git diff HEAD` |
| Kho hiện tại | 9.720 file; phần thêm đúng bằng danh sách 47 |
| Nhịp tải VPT | 38 request, trung bình 1 giây/request |
| `NPC_FUNC_100110.swf` | Log ghi `404` ở cả hai host. Không gửi lại request để kiểm tra |

**`NPC_CRE_500011.jpg` là PNG: hợp lệ.** `NPC_CRE_500010.jpg` có sẵn trong kho cũng là PNG 50×50 mang đuôi `.jpg`.

Số lần thử lại (0) lấy từ báo cáo; `fix60_fetch.tsv` không có cột này.

## 2. Code và Nginx: đạt

- `guard.go`: đã bỏ mốc 18 và nhánh thay model. `FreeFairyTid` vẫn được chỗ khác dùng nên giữ lại là đúng. DB có `rc` đúng `300018`–`300022`.
- `fix57_guard_test.go`: cả 22 tinh linh phải trả model riêng.
- `rtmp.conf`: hai khối `/s/res/` và `/s/sv/res/` chỉ bỏ `always` ở `Cache-Control`, CORS giữ nguyên. Edge đang chạy đúng cấu hình này.
- Thử qua edge cục bộ: 47/47 file `200`, đúng SHA-256, có `immutable`. MD5 không tồn tại trả `404`, không có `Cache-Control` hay `Expires`, vẫn có CORS.
- `special.txt`: chỉ đổi mã hình và icon của `2331`, `2332`.
- Test: chạy lại toàn bộ `internal`, `pkg`, `cmd`: 148 package đạt, 0 lỗi (Go có thể dùng lại kết quả cache của package không đổi; 5 package fairy, pet, combat chạy với `-count=1`). `-race` đạt cho hai package tinh linh; `pet` và `combat` không chạy lại `-race`. `go vet` chạy lại cho hai package tinh linh, đạt.
- `gofmt`: hai file Go đã sửa đều sạch.

## 3. DB và seed Kim Lan: đạt

- DB: `2331` = `061` / `500011`, `2332` = `062` / `500011`. `2292`, `2293` không đổi.
- Seed có điều kiện `IS DISTINCT FROM` nên chạy lại không đổi gì thêm. Manifest đặt sau `FIX_49`.
- Đã xóa đúng hai lệnh `UPDATE` cũ; phần còn lại của `zzz_flash_asset_compat.sql` giữ nguyên.
- **Mô phỏng cài mới:** đã đọc `logs/fix60_fresh_sim.sql`: đúng thứ tự `FIX_49` → `FIX_60` → `zzz_flash_asset_compat.sql` và kết thúc bằng `ROLLBACK`. Trong nhóm seed `zzz*`, chỉ `FIX_49` và `FIX_60` ghi vào `data_tbl_creature`, nên kết quả cuối là `061`/`062`/`500011`. Không chạy lại vì review chỉ được đọc.

## 4. Phạm vi và tài liệu: đạt

- `docs/research/`, `temp/cn_research/reports/`, `RESULT_ANIMATION_AND_SYSTEMS.md`: lần sửa cuối là 18:04, trước baseline của `FIX_60` (18:32). `animations_head_log.tsv` dừng ở 15:00.
- `git status`: chỉ có file được phép sửa. Chưa có commit mới.
- `CHANGELOG_FIXES.md`, `fairy-system.md`, `pet-system.md` khớp code và DB.

## 5. Ghi chú, không chặn

- **N1.** Chú thích đầu `zzz_fix49_special_pets_and_visual_effects.sql` vẫn nói Flash không có hình Kim Lan. Nay đã sai, nhưng TASK cấm sửa seed này. Không ảnh hưởng dữ liệu.
- **N2.** File `200` trả hai dòng `Cache-Control`: một từ `expires 1y`, một từ `add_header`. Có từ trước `FIX_60`, không gây lỗi.
- **N3.** Máy nào đã nhớ lỗi `404` từ trước vẫn giữ lỗi đó tới khi xóa cache. Người chơi thật cũng cần được nhắc.
- **N4.** `NPC_FUNC_100110.swf` (creature `1484` Vua Gà Tây) không có ở cả hai CDN. Giữ trong danh sách 8 icon còn thiếu.

## 6. Việc còn lại

1. **Người dùng:** xóa cache trình duyệt/Flash, thử 5 hạng mục trên Flash và H5. Model nào lỗi thì chỉ rollback nhóm đó.
2. **Gemini**, sau khi người dùng báo thử đạt: commit cục bộ, không push.
   - `git add` **từng file**: 9 file đã sửa, cùng `docs/FIX_60_FLASH_ASSET_SYNC.md` và `supabase/seeds/zzz_fix60_kim_lan_models.sql`.
   - `git add -f` đúng 47 file theo cột `md5_name` của `logs/fix60_fetch.tsv`.
   - Trước khi commit, `git diff --cached --name-only` phải ra đúng **58** dòng: 47 asset và 11 file khác. Không có `.handoff/`, `docs/research/`, `logs/`, `temp/`.
3. Commit xong thì `FIX_61` được bắt đầu.
