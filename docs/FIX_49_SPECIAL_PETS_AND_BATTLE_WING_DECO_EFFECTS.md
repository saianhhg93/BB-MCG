# Báo Cáo Kỹ Thuật - FIX_49 (2026-12-24)

Kiểm toán 5 pet đặc biệt cùng dạng Tiến Hóa, hiệu ứng trong trận, cánh và 4 ô Hồn Khí Vương Tộc trên Flash và H5. Không đổi schema.

**Phạm vi kiểm tra:** test tự động trên dữ liệu thật, race test, seed chạy 2 lần, curl asset qua `mcgame-rtmp-edge`, khởi động container. **Chưa thao tác trên client Flash/H5 thật**, nên các bước mở túi, đổi tên, đi theo trên map, đánh trận, tiến hóa và đăng nhập lại chưa được nhìn tận mắt.

## 1. Năm pet đặc biệt

Mã đầy đủ của model là `2060100100xxx`, của icon là `3060100500xxx`. Mọi mã trong bảng đều trả HTTP 200 trên cả hai client.

| Pet | creature_id (gốc / Tiến Hóa) | res_code (HTTP 200?) | Icon | Stats OK? | Skills OK? | Flash & H5 | Đã sửa gì |
|---|---|---|---|---|---|---|---|
| Kim Tước | 2279 / 2280 | 053 / 054, 200 | 007 | Có | 6984, 6993, 6996 | Asset đủ | Skill cho bản Tiến Hóa được cấp thẳng |
| Huyền Minh Linh Vũ | 2281 / 2282 | 055 / 056, 200 | 008 | Có | 7002, 7011, 7014 | Asset đủ | Như trên |
| Bạch Hổ Cuồng Nộ | 2290 / 2291 | 057 / 058, 200 | 009 | Có | 7017, 7026, 7029, 7032 | Asset đủ | Như trên |
| Lôi Lân Ảnh | 2292 / 2293 | 059 / 060, 200 | 010 | Có | 7038, 7047, 7050 | Asset đủ | Như trên |
| Kim Lan Tinh Trạch | 2331 / 2332 | 059 / 060, 200 | 010 | Có | 7059, 7074, 7065 | Asset đủ, dùng chung hình Lôi Lân Ảnh | Như trên, thêm seed giữ mã hình, icon skill và skill hoang dã |

- Đã so 39 trường của 10 pet giữa database và `creature.xml`: khớp hết, trừ mã hình và icon của Kim Lan (xem mục 2). Không có chỉ số nào bằng 0.
- Bảng creature không có cột `portrait_code` và `img_code`; client dùng `icon_code` và `res_code`.
- Pet Tiến Hóa được cấp thẳng (không qua tiến hóa) trước đây không có skill, vì sổ tay chỉ ghi ID bản gốc. Nay server tìm theo cả ID bản Tiến Hóa.
- 2332 không có bảng lông vũ tiến hóa riêng ở server, cũng không tìm thấy trong client, nên vẫn dùng mức cộng chung.

## 2. Vì sao Kim Lan Tinh Trạch chỉ còn bóng đen

Lỗi **không tái hiện** được trên database hiện tại: 2331 đang mang mã 059, có file thật. Nguyên nhân dưới đây là suy luận từ mã nguồn, chưa thấy tận mắt.

- Client chỉ vẽ bóng và thanh HP/MP khi không tải được model.
- Mã riêng của Kim Lan là 061/062. H5 có model này, kho Flash trong repo thì không.
- Bản vá chuyển sang 059/060 nằm trong `zzz_flash_asset_compat.sql`, nhưng file này chưa từng có trong `auto_apply_seeds.txt`. Server cập nhật tự động vì vậy có thể còn mã 061/062 hoặc mã ngắn `2292`, và cả hai đều ra bóng đen trên Flash.

Seed FIX_49 đặt lại mã đúng và đã được thêm vào danh sách tự chạy. Thử trên transaction rollback với giá trị hỏng (`2292`, `062`, skill 7065): seed sửa được hết.

**Asset thật sự thiếu trong kho Flash của repo:** model 061/062 (cả bản thường và `_NEW`) và icon `3060100500011`. Vì vậy Kim Lan tạm dùng hình Lôi Lân Ảnh. `creature.xml` của H5 vẫn ghi 061/062/011 vì H5 có đủ file.

## 3. Hiệu ứng trong trận, cánh, Hồn Khí

| Nhóm | Hạng mục | Lỗi tìm thấy | Cách sửa |
|---|---|---|---|
| Trận | Buff/debuff từ skill nhân vật | Có tác dụng nhưng không gửi `buffAdd`/`buffDel`, nên không hiện icon | Gửi icon trên đúng người mang; gỡ icon cũ khi bị thay |
| Trận | Buff Flash không có dữ liệu | Gửi sang sẽ làm Flash ngừng phát diễn biến trận | Không gửi các ID này |
| Trận | Đòn phản kích | Thiếu hiệu ứng trúng đòn | Dùng `2080130010008` như đánh thường |
| Trận | Hình nhân vật | Mã hình và avatar nam/nữ bị đảo | Trả đúng theo giới tính (1 = nữ) |
| Trận | Cánh, thời trang, Hồn Khí, dạng Chân Hồn | Hàng nhân vật trong trận không có các trường này | Thêm `gender`, `wingResCode`, `dressResCode`, `prsUseId`, `decoInfo` |
| Trận | Hình đặc biệt của pet (PSV) | Không gửi `isShowPSV` | Đã gửi; chỉ H5 hiển thị, Flash bỏ qua |
| Cánh | Nhuộm thường | Tính mã bằng cách cộng 1, 2 nên tạo ra mẫu không tồn tại ở họ 005, 033, 061, 062, làm mất cánh | Chỉ chọn trong 23 mẫu có thật; cánh một màu thì báo lỗi và không trừ lông vũ |
| Cánh | Đồng bộ `curRescode` | Lưu dạng chuỗi nên có chỗ không đọc được; mã đã hỏng vẫn được gửi | Đọc cả chuỗi và số, gửi `int64`; mã hỏng thì lùi về mẫu gốc |
| Hồn Khí | Đăng nhập, đổi map | `decoInfo` luôn rỗng, `prsUseId` luôn 0, nên mình và người khác đều không thấy | Lấy từ dữ liệu thật khi tạo hàng nhân vật trên map |
| Hồn Khí | Cường hóa | `showLvl` tăng theo từng cấp, trong khi client chỉ có 3 mẫu, nên hiệu ứng biến mất | Chỉ tính mẫu 1/2/3, mở ở cấp 1/30/50; dữ liệu đã lưu sai được sửa khi đọc |
| Hồn Khí | Kích hoạt lần đầu | Không tự hiện | Đeo và hiện ngay |
| Hồn Khí | Người khác trên map | Kích hoạt và cường hóa không phát cho map | Phát `onDeco{Head,Light,Foot,Bottom}{On,Off}` |
| Chân Hồn | Đổi dạng | Chỉ người đổi thấy | Phát `onReplacePRSShow` cho map |

Asset kiểm tra qua edge, Flash và H5 đều 200: 10 model pet, 10 icon pet, 81 mã Hồn Khí của 4 ô, 22 dạng Chân Hồn, 23 mẫu cánh, 1 hiệu ứng đánh thường.

## 4. Giới hạn còn lại

- **Skill không có hiệu ứng riêng.** Cả 4.934 skill trong `data_tbl_skill` có mã hiệu ứng tấn công, đạn, mặt trước và skill bằng 0. Không tìm thấy nguồn mã gốc nên không điền. Skill gây sát thương dùng hiệu ứng trúng đòn chung; hồi máu và buff chỉ có icon, số và động tác.
- **Buff phòng thủ từ skill nhân vật** hiện icon nhưng server chưa giảm sát thương theo nó. Đây là cân bằng trận, ngoài phạm vi hiệu ứng.
- **Icon không có file:** buff 3438–3447 trên Flash (`4140200100552`, `553`, `555`); trên cả hai client là `4140200200188`, `4140200000000`, `4140200180208`, `4140200180212`.
- **Hồn Khí trong trận:** cả hai client không có mã vẽ Hồn Khí trong trận. Server đã gửi dữ liệu nhưng sẽ không thấy hiệu ứng.
- `wingStar` và `hideWing` không tồn tại trong client nào. `brightCode` là độ sáng của creature, không thuộc cánh.
- Tên callback Hồn Khí lấy từ H5, vì `CallBack.as` của Flash bị dịch ngược dở dang.

## 5. Kiểm tra

| Mục | Kết quả |
|---|---|
| `go vet`, `gofmt` | Đạt với mọi gói dự án |
| Build `bin/gameserver.exe` | Đạt |
| `go test -p 4 -count=1 ./...` | 147 gói đạt, gồm `deploytool` |
| `go test -race -p 1` trên các gói đã sửa | Đạt, 0 race |
| Comment inline mới trong `.go` | 0 |
| Seed chạy 2 lần, `ON_ERROR_STOP=1` | 0 lỗi, 0 dòng đổi ở cả hai lần |
| Container `mcgame-server` | Up, 0 dòng lỗi |

`go vet ./...` và `go test ./...` vẫn trả mã lỗi vì `temp/cn_research/tools`, thư mục nháp ngoài git có nhiều hàm `main` trong một gói. Thư mục này không bị đụng tới.

Test mới nằm trong các file `*_fix49_test.go`. Log đầy đủ: `logs/build_test_fix49_20261224.log` (chỉ lưu trên máy, git bỏ qua).
