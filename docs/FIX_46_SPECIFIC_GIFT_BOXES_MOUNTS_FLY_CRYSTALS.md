# Báo Cáo Kỹ Thuật - FIX_46 (2026-12-24)

Chuẩn hóa 41 túi quà thuộc 8 nhóm: đục lỗ, nguyên liệu, lễ hội, tình duyên, thú cưỡi, phi hành và tinh hồn, Bạch Hổ, pha lê. Áp dụng cho Flash và H5. Không đổi schema.

**Phạm vi kiểm tra:** unit test, race test, seed chạy 2 lần trên database thật và khởi động container. Chưa mở túi trên client Flash/H5 thật.

ID lấy từ `supabase-db`. Chỗ mô tả tiếng Việt thiếu hoặc mơ hồ thì đối chiếu dữ liệu gốc tiếng Trung có trong repo. Các điểm phải suy luận nằm ở mục 9.

## 1. Quy ước

- Cấp nguyên liệu và Kim Cương nằm ở cột `quality`: `0` = cấp 1, `1` = cấp 2, `6` = cấp 3, `11` = cấp 4.
- `type` của dòng thưởng: 12 pet, 19 trang bị, 29 vật phẩm, 30 tiền tệ (`4` = Kim Phiếu), **97 thú cưỡi (mới)**.
- Dòng thưởng của FIX_46 dùng id 292000-292999.

## 2. Túi Đục Lỗ

| ID | Túi | Phần thưởng (Kim Cương, ID 16) |
|---|---|---|
| 1186 | Túi Đục Lỗ Sơ Cấp | cấp 1 ×10, cấp 2 ×10 |
| 1187 | Túi Đục Lỗ Trung Cấp | cấp 1, 2, 3, mỗi cấp ×10 |
| 1188 | Túi Đục Lỗ Cao Cấp | cấp 1, 2, 3, 4, mỗi cấp ×10 |

## 3. Túi Nguyên Liệu

Mỗi túi cho đủ 5 loại, mỗi loại ×10.

- **Thường:** Kim Loại (7), Gỗ (18), Ngọc (22), Vải Thô (25), Lông Thú (27).
- **Hiếm:** Gỗ Tốt (21), Pha Lê (23), Kim Loại Hiếm (24), Gấm Vóc (26), Da Thú (28).

| Thường | Hiếm | Cỡ | Cấp nguyên liệu |
|---|---|---|---|
| 1206 | 1209 | Nhỏ | 2 |
| 1207 | 1210 | Trung | 3 |
| 1208 | 1211 | Lớn (Cao Cấp) | 4 |

Túi (Nhỏ) là cấp 2 vì Trung là 3 và Lớn là 4, mỗi cỡ hơn nhau một cấp.

## 4. Túi lễ hội

### 1308 Túi Quà Tết Nguyên Tiêu: nhận 1 món

| Nhóm | Tỷ lệ | Vật phẩm (chia đều trong nhóm) |
|---|---|---|
| Bánh trôi | 22,5% | 1297 Thịt, 1298 Đậu Đỏ, 1299 Sữa, 1300 Nấm, 1301 Hải Sản |
| Chìa khóa | 22,5% | 1309 Chìa Khóa Nguyên Tiêu |
| Nguyên liệu cấp 4 | 22,5% | 7, 18, 21, 22, 23, 24, 25, 26, 27, 28 |
| Bảo thạch cấp 4 (Thượng Hạng) | 22,5% | 55, 56, 57, 58, 59, 89, 90, 91, 92, 93, 94, 95, 96, 2251 |
| Sách | **10%** | 1304 Dã Thú Cuồng Vũ |

"Kim Ngưu Cuồng Vũ" không tồn tại trong database. Bản gốc gọi 1304 bằng cả hai tên 兽之狂舞 và 金牛狂舞, nên đây là cùng một cuốn sách. Mô phỏng 40.000 lần mở cho sách khoảng 10%, bốn nhóm còn lại từ 22,2% đến 23,0%.

### 1327 Túi Quà Tình Duyên: nhận đủ 8 món

| ID | Vật phẩm | SL |
|---|---|---|
| 1303 | Hoa Hồng | 9 |
| 1033 | Thiên Nhãn Phù | 1 |
| 721 | Hình Nhân | 1 |
| 1036 | Tiêu Diêu Phù | 1 |
| 719 | Loa | 5 |
| 731 | Đông Huyền Lệnh Kỳ | 1 |
| 718 | Ma Huyễn Bảo Rương | 1 |
| 1325 | Chìa Khóa Tình Duyên | 1 |

Trước đây túi trả nhầm 1977 "Đóa Hoa Hồng" (hạn 3 giờ, không xếp chồng, chiếm 9 ô).

## 5. Túi thú cưỡi

Túi mở thẳng thú cưỡi trong bảng Thú Cưỡi. Thời hạn 30 ngày (`effective_time` = 720 giờ trong `data_tbl_mount_dress`).

| ID | Túi | Thú cưỡi (id trong `data_tbl_mount_dress`) |
|---|---|---|
| 4803 | Túi Quà Hồng Liên Bôn Lôi | 9 Hồng Liên Bôn Lôi |
| 4804 | Túi Quà Hàn Sương Thiểm Điện | 10 Hàn Sương Thiểm Điện |
| 4805 | Túi Quà Viễn Cổ Chiến Hùng | 11 Viễn Cổ Chiến Hùng |
| 6492 | Túi Quà Thú Cưỡi Burin | 20 Burin |
| 6635 | Túi Quà Thú Cưỡi Ma Tinh Chi Vương | 6 Ma Tinh Chi Vương (gốc 魔晶之主) |
| 6636 | Túi Quà Thú Cưỡi Viêm Lang | 7 Viêm Lang |
| 4084 | Túi Quà Tranh Bá Thú Cưỡi | ngẫu nhiên đều 1 trong 7 thú: 6, 7, 8 Cửu Vĩ Hồ, 9, 10, 11, 20 |
| 6632 | Túi Quà Tự Chọn Thú Cưỡi | chọn 1 trong 5 túi: 4803, 4804, 6492, 6635, 6636 |

- Mở nhiều túi cùng loại thì **cộng dồn** thời gian, đúng câu gốc 同种坐骑的时间可累计.
- Đã sở hữu vĩnh viễn thì túi được giữ lại, kèm thông báo.
- Hạn dùng gửi cho client là mốc thời gian thật. Trước đây lúc đăng nhập luôn gửi `1`, nghĩa là vĩnh viễn.
- Thú cưỡi hết hạn không còn được tính là sở hữu và không còn hiện là đang cưỡi.
- Gia hạn thú cưỡi cộng vào thời gian còn lại, không đặt lại từ hôm nay.
- Mọi thay đổi trạng thái thú cưỡi dùng khóa theo nhân vật, nên mở song song không mất ngày.

## 6. Phi hành và Tinh Hồn Thạch

| ID | Túi | Phần thưởng |
|---|---|---|
| 6719 | Túi Quà Phi Hành Sang Trọng | ngẫu nhiên đều 1 trong 11 phi hành cam, 30 ngày: 2297, 2311, 2315, 2316, 2317, 2319, 2320, 2325, 2355, 2385, 2436 |
| 7292 | Túi Quà Phi Hành Tinh Hải Phiêu Du | 2436 Phi Hành Tinh Hải Phiêu Du, màu cam, 30 ngày |
| 4793 | Túi Quà Tinh Hồn Thạch | 3228 Tinh Hồn Thạch ×100 |

11 mẫu này là các phi hành có `color = 4` và hạn 30 ngày. Tooltip Flash lấy màu từ mẫu, nên mẫu khác sẽ không hiện màu cam.

| ID | Phi hành | ID | Phi hành |
|---|---|---|---|
| 2297 | Tuần Lộc Tinh Không | 2320 | Bán Nguyệt |
| 2311 | Thiên Ngưu Tinh Nghịch | 2325 | Pha Lê Băng Tuyết |
| 2315 | Rái Cá Ma Thuật | 2355 | Nguyệt Quế Dạ Ảnh |
| 2316 | Linh Vũ | 2385 | Tốc Thố |
| 2317 | Tuturan | 2436 | Tinh Hải Phiêu Du |
| 2319 | Bóng Ma Đưa Đón | | |

## 7. 7298 Gói Như Hổ Thêm Cánh

| ID | Phần thưởng | SL |
|---|---|---|
| 2290 | Pet Bạch Hổ Cuồng Nộ, phẩm chất 1.5 | 1 |
| 6972 | Bạch Ngọc | 1 |
| 1870 | Phẩm Chất Hồi Đơn | 1 |
| 1335 | Đông Huyền Lệnh Kỳ (Cam) | 1 |
| 427 | Cao Cấp Thủy Dược | 5 |
| 325 | Sách Mở Rộng Túi Đồ | 1 |
| 326 | Sách Mở Rộng Túi Đựng Pet | 1 |
| 1140 | Sách Tăng 3 Lần EXP (1 Giờ) | 1 |
| 5 | Thăng Tinh Thạch | 50 |

Phẩm chất pet trước đây là 1.3; bản gốc ghi 白虎啸野1.5.

## 8. Túi Quà Pha Lê

| ID | Túi | Kim Phiếu |
|---|---|---|
| 3712 | Trắng | 10 |
| 3713 | Lục | 50 |
| 3714 | Lam | 100 |
| 3715 | Tím | 200 |
| 3716 | Cam | 300 |
| 3717 | Vàng | 500 |
| 3718 | Đỏ | 1000 |

Kim Phiếu là tiền tệ loại 4 (`goldBind`). Tiền được lưu xuống database và client nhận `onAddMoney`.

## 9. Điểm suy luận

- **4084:** mô tả chỉ ghi "các loại Thú Cưỡi", không nêu tên. Hiện cho ngẫu nhiên một thú có thời hạn.
- **1206, 1209 (Nhỏ):** cấp 2 theo bậc thang của Trung và Lớn.
- **1327:** bản gốc cho ×5 ở vài món; ở đây theo mô tả tiếng Việt.

## 10. Thay đổi kỹ thuật

- `award_mount.go`: loại thưởng 97 và màu hiển thị `display_color`.
- `award_rules.go`: `group_weight` cho nhóm có tỷ lệ riêng. Nhóm không khai báo vẫn chia đều như cũ.
- `mount/dress_time.go`: cộng dồn, hết hạn và khóa theo nhân vật.
- `effect_award.go` và `use.go` vượt 350 dòng nên tách ra `effect_award_special.go` và `use_callbacks.go`, không đổi logic.
- 41 túi do `zzz_fix46_gift_boxes_specific_fixes.sql` quản lý và bị khóa trong `scripts/gen_gift_box_awards`.
- Túi chỉ bị trừ sau khi đủ ô trống; dùng chung `charLocks` sẵn có.

## 11. Kết quả kiểm tra

| Hạng mục | Kết quả |
|---|---|
| Inline comment mới trong `.go` | 0 |
| `go vet` | Sạch, trừ thư mục nháp bên dưới |
| Build `gameserver.exe`, `gen_gift_box_awards.exe` | Đạt |
| `go test -p 4 -count=1 ./...` | 147 package đạt |
| `go test -race -p 1` trên 5 package liên quan | 0 race |
| Seed chạy 2 lần | Cùng 56.296 dòng, cùng mã băm |
| `mcgame-server` | `Up`, log không có lỗi |

`go vet ./...` và `go test ./...` vẫn trả mã lỗi vì `temp/cn_research/tools` có nhiều hàm `main` trong một package. Đây là thư mục nháp bị gitignore, không thuộc FIX_46. Log: `logs/build_test_fix46_20261223.log`.

## 12. Bổ sung sau khi xác nhận

### 6995 Hộp Quà Cải Lão Hoàn Đồng

| ID | Phần thưởng | SL |
|---|---|---|
| 6575 | Bảo Rương Tự Chọn Hắc Diệu Thạch | 4 |
| 4162 | Ấn Chương Đấu Pet | 2 |
| 3377 | Túi Quà Cánh Tím (**mới**) | 1 |
| 4595 | Túi Thiên Phú Thạch Lam | 2 |
| 6769 | Bảo Rương Tụ Linh Thạch | 16 |
| 3984 | Tinh Hồn Chi Thực | 1 |
| 653 | Hoàng Kim Lễ (Lớn) | 3 |
| 6492 | Túi Quà Thú Cưỡi Burin (**mới**) | 2 |

- Mô tả đổi "Túi Pet Cánh Tím" thành "Túi Cánh Tím" và "Túi Quà Thú Cưỡi Heo Nhỏ" thành "Túi Quà Thú Cưỡi Burin".
- Client đọc mô tả từ file riêng, nên ngoài database còn sửa `ChFields.swf` (Flash) và `item_template.xml` (H5) bằng `scripts/patch_item_text`. Trong SWF chỉ đúng một chuỗi thay đổi.
- nginx cho phép cache `/s/res/` một năm, nên máy đã cache phải xóa cache Flash mới thấy mô tả mới. Phần thưởng không phụ thuộc cache.

### Các điểm đã xác nhận

- **4084:** giữ ngẫu nhiên 1 trong 7 thú cưỡi.
- **1308:** "Kim Ngưu Cuồng Vũ" dùng 1304 Dã Thú Cuồng Vũ.
- **6635 Ma Tinh Chi Vương:** giữ túi. Thú cưỡi có trong database: dòng 6 của `data_tbl_mount_dress`, bản gốc tên 魔晶之主, trùng tên trong tên gốc của túi 坐骑“魔晶之主”礼包.

## 13. Đợt bổ sung thứ hai

### Tên thú cưỡi

Thú cưỡi số 6 đổi tên "Bông Gòn" thành "Ma Tinh Chi Vương" trong `data_tbl_mount_dress`, `mount_dress.xml` (H5) và file chính của Flash (`frontend/s/sv/6a41…`). Phi hành và thời trang tên "Bông Gòn" giữ nguyên.

File Flash chỉ đổi 3 byte sau khi giải nén: tên mới đã có sẵn trong vùng chuỗi, nên chỉ cần trỏ lại. Bản cũ `frontend/s/6a41…` không được trang nào tải nên không sửa.

### 10 túi ghi "Túi Pet Cánh Tím"

Mô tả của cả 10 túi đổi thành "Túi Cánh Tím", và túi trả thêm 3377 Túi Quà Cánh Tím:

| ID | Túi | Cách nhận | SL |
|---|---|---|---|
| 6247 | Gói Quà Sinh Nhật | chắc chắn | 1 |
| 6813 | Gói Lao Động Vinh Quang – Vàng | chắc chắn | 1 |
| 7009 | Gói Kỳ Nghỉ Cuồng Nhiệt | chắc chắn | 1 |
| 7017 | Rương Kỷ Niệm Bạch Kim | chắc chắn | 1 |
| 7018 | Rương Kỷ Niệm Kim Cương | chắc chắn | 2 |
| 6999 | Gói Lễ Hội May Mắn | 1 trong 9 món | 1 |
| 7032 | Túi Quà Siêu May Mắn | 1 trong 11 món | 1 |
| 7052 | Túi Thời Thượng | 1 trong 9 món | 1 |
| 7222 | Gói Lễ Hội May Mắn 2025 | 1 trong 9 món | 1 |
| 7031 | Gói Tự Chọn 11/11 | thêm vào bảng chọn | 1 |

Nội dung 9 túi đầu nằm trong seed FIX_46, không nằm trong seed FIX_43. `bb-update` chỉ chạy mỗi file seed một lần, nên server đã chạy FIX_43 sẽ bỏ qua mọi sửa đổi sau đó trong file ấy. Đã mô phỏng server online (FIX_43 bản cũ, rồi 44, 45, 46): nội dung giống hệt khi chạy đủ từ đầu.

### 7031 Gói Tự Chọn 11/11

Bỏ 2 pet (531, 797). Bảng chọn có đủ 14 túi theo đúng thứ tự trong mô tả:

| ID | Túi | Giá mở (Vàng) |
|---|---|---|
| 6778 | Túi Quà Tụ Linh Thạch【Có Phí】 | 499 |
| 6779 | Túi Quà Tuần Lộc Tinh Không【Có Phí】 | 999 |
| 6661 | Túi Quà Kỳ Linh Thạch Siêu Cấp | 3400 |
| 6662 | Bảo Rương Phù Văn Hy Hữu Cam | 2970 |
| 3377 | Túi Quà Cánh Tím | miễn phí |
| 6664 | Túi Pet Ảo Hóa Cam Tự Chọn | 2540 |
| 6665 | Túi Tân Mệnh Hồn Kinh Điển | 2120 |
| 6666 | Bảo Rương Phù Văn Cam Tự Chọn | 2120 |
| 6667 | Túi Thú Thạch Cam Tự Chọn | 1700 |
| 6668 | Túi Chân Hồn Tự Chọn | 1090 |
| 6669 | Túi Kỹ Năng Tinh Linh | 1700 |
| 6670 | Túi Sách Kỹ Năng Hy Hữu | 3400 |
| 6671 | Túi Thiên Phú Thạch Cam Cấp 4 | 3400 |
| 6672 | Túi Lông Vũ Hiếm Tự Chọn Cấp 5 | 2550 |

Đây là các bản【付费且限1小时】(trả phí, hạn 1 giờ) trong dữ liệu gốc. Bản trả phí của túi cánh tím là 6663 (2550 Vàng), chưa dùng ở đây.

### Đưa lên server online

Assets (`frontend/s/res`, `frontend/s/sv`, `frontend/h5/data`) được git theo dõi, nên `bb-update` kéo về cùng code bằng `git pull`. Không cần đóng gói lại `bb-mcg-assets.zip`. Server không tự cập nhật; phải chạy `bb-update` (Windows) hoặc `scripts/update_server.sh` (Linux).

## 14. Còn sai, chưa sửa

- **3682 Túi Quà Bông Gòn (15 Ngày):** chỉ cho loại nhỏ (1851), trong khi mô tả ghi loại lớn (1849) hoặc nhỏ.
- **Hạn 1 giờ của túi:** client hiện thời hạn, nhưng server chưa chặn mở túi đã quá hạn.
- **6660 Túi Quà Giảm Giá Tự Chọn:** cho sẵn 3 túi và chọn thêm 1, trong khi tên ghi tự chọn; 2 lựa chọn (4720, 6028) là bản miễn phí thay vì bản trả phí 6665, 6667.
