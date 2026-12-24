# Báo Cáo Kỹ Thuật - FIX_48 (2026-12-24)

Phủ toàn bộ trang bị Thuộc tính I/II có dòng nâng cấp skill, không riêng Bộ Thường Thế. Áp dụng cho Flash và H5. Không đổi schema.

**Phạm vi kiểm tra:** test tự động trên dữ liệu thật của mọi món, race test, seed chạy 2 lần, khởi động container. Chưa thao tác trên client Flash/H5 thật.

## 1. Kết quả rà soát

- Ô Thuộc tính I/II có 476 món thuộc 238 bộ.
- **167 bộ** có dòng nâng cấp skill, quy về **28 skill**. Tất cả đã hoạt động: Tím cho `◆…◆`, Cam cho `★…★`, tháo ra thì trở về bản gốc, đúng ở cả 3 cấp skill.
- **71 bộ** còn lại không ghi skill nào trong database và H5, nên chỉ cộng chỉ số.

## 2. Lỗi tìm thấy và cách sửa

| Skill | Số bộ | Lỗi | Cách sửa |
|---|---|---|---|
| Tịnh Hồn Sam, Tịnh Hồn Sam Ma | 10 | Server chưa chạy hiệu ứng, nên nâng cấp vô ích | Trước mỗi lượt có tỉ lệ tạo khiên bằng 7% MP tối đa: khiên vật lý (Sam) hoặc ma pháp (Sam Ma) |
| Thông Hiểu Vạn Vật | 6 | Flash không có skill này, hiện nhầm tên Lôi Đình Thần Phạt và bắt chọn kẻ địch | Thêm 9 dòng skill vào file chính của Flash |
| Thiên Kim Nhất Trịch | 6 | Chỉ Jery mặc được, nhưng Jery không có cách nào học skill | Thêm skill này vào danh sách skill gốc của Jery |
| Duy Trì Tín Ngưỡng | 6 | Mô tả chỉ ghi bằng chữ và dịch lộn xộn, có cấp bản Cam yếu hơn bản Tím | Bản cường hóa tính theo cấp và màu, luôn mạnh dần |

Tỉ lệ tạo khiên Tịnh Hồn Sam, lấy từ database:

| Cấp skill | Gốc | Tím | Cam |
|---|---|---|---|
| 1 | 25% | 30% | 35% |
| 2 | 35% | 40% | 45% |
| 3 | 50% | 55% | 60% |

## 3. Danh sách 28 skill

ID là của skill cấp 1. "Pet" là pet mặc được bộ; dạng tiến hóa của nó cũng mặc được.

| Skill | Số bộ | Pet | Gốc | Tím | Cam |
|---|---|---|---|---|---|
| Tích Lực Trung Cấp | 6 | Thần Long Viễn Cổ | 3529 | 5129 | 5132 |
| Tự Nhiên Thuẫn Quần Thể | 5 | Dứa Mật | 3575 | 5121 | 5124 |
| Năng Lượng Oanh Tạc | 6 | Công Chúa Ác Ma | 4017 | 5103 | 5106 |
| Duy Trì Tín Ngưỡng | 6 | Hoàng Tử Thiên Sứ | 4018 | 5115 | 5118 |
| Tấn Công Cấp Tốc | 6 | Kim Hổ | 4048 | 5097 | 5100 |
| Khóa Mục Tiêu | 11 | Momo, Momo 2 | 4743 | 5091 | 5094 |
| Thích Vũ | 6 | Nhím Xanh | 5133 | 5350 | 5347 |
| Tịnh Hồn Sam | 5 | Linh Long | 5352 | 5564 | 5576 |
| Hào Quang May Mắn | 6 | Thỏ Baby | 5366 | 5473 | 5470 |
| Tịnh Hồn Sam Ma | 5 | Tiểu Linh Long | 5379 | 5575 | 5587 |
| Khoá Linh Hồn | 5 | Camy | 5561 | 5718 | 5721 |
| Long Ngữ Bí Chú | 5 | Loni | 5731 | 5817 | 5820 |
| Thần Thánh Chi Giác | 5 | Pony | 5824 | 5830 | 5833 |
| Huyết Cuồng Loạn | 6 | Kỳ Kỳ | 5944 | 5950 | 5953 |
| Sáng Thế Chi Phá | 6 | Hắc Nhân Mã | 6365 | 6368 | 6371 |
| Xung Kích Chấn Động | 6 | Chiến Dương | 6626 | 6629 | 6632 |
| Bách Biến Trùng Kích | 6 | Đại Thánh Chí Tôn | 6712 | 6715 | 6718 |
| Đầu Đào Báo Lý | 6 | Moltres | 6839 | 6851 | 6854 |
| Tàn Tâm | 6 | Võ Sĩ Shiba | 6891 | 6894 | 6897 |
| Trảm Linh | 6 | Võ Sĩ Shiba | 6903 | 6906 | 6909 |
| Tiếng Kêu Phẫn Nộ | 6 | Burin | 6920 | 6923 | 6926 |
| Thiên Kim Nhất Trịch | 6 | Jery | 6950 | 6953 | 6956 |
| Hủy Diệt Phún Xạ | 6 | Long Tiểu Thanh | 6969 | 6972 | 6975 |
| Mãnh Lực Trùng Kích | 6 | Kim Tước | 6984 | 6987 | 6990 |
| U Minh Huyền Vũ | 6 | Huyền Minh Linh Vũ | 7002 | 7005 | 7008 |
| Thú Vương Đột Kích | 6 | Bạch Hổ Cuồng Nộ | 7017 | 7020 | 7023 |
| Lôi Đình Thần Phạt | 6 | Lôi Lân Ảnh | 7038 | 7041 | 7044 |
| Thông Hiểu Vạn Vật | 6 | Kim Lan Tinh Trạch | 7059 | 7068 | 7071 |

Tích Lực Trung Cấp, Tấn Công Cấp Tốc và Khóa Mục Tiêu không có sẵn trên pet. Người chơi học bằng sách 1563, 2122 và 2264.

## 4. Cần biết

- Trang bị chỉ nâng skill mà pet **đã học**. Pet chưa có skill thì chỉ nhận chỉ số.
- Pet Jery tạo từ bây giờ mới có Thiên Kim Nhất Trịch. Lúc sửa, chưa người chơi nào có Jery.
- Mức tăng của Duy Trì Tín Ngưỡng bản cường hóa là suy luận, vì dữ liệu gốc không ghi số: 30% + 10% mỗi cấp + 5% mỗi bậc màu.
- Icon của Thông Hiểu Vạn Vật không có trong bộ tài nguyên Flash, nên Flash dùng icon của Lôi Đình Thần Phạt.
- Người chơi Flash phải tải lại trang để nhận file mới.

## 5. Kiểm tra

Log: `logs/build_test_fix48_20261224.log` (không đưa vào git).

| Bước | Kết quả |
|---|---|
| Test 476 món × 3 cấp × 3 màu | đạt |
| Test trong trận 28 skill × 3 cấp × 3 bản | đều có tác dụng, bản Tím mạnh hơn gốc, bản Cam không yếu hơn Tím |
| `go vet`, `go build`, `go test` mọi gói của dự án | đạt |
| `go test -race` trên các gói đã sửa | 0 race |
| Seed `zzz_fix48_attribute_gear_skills.sql` | lần 1 sửa 1 dòng, lần 2 sửa 0 dòng |
| So sánh file Flash trước và sau | 113.742 dòng bảng cũ giữ nguyên, trừ ô skill của Jery; thêm 9 dòng |
| Container `mcgame-server` | Up, 0 dòng ERROR |
