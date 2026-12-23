# FIX_43: Rà soát túi quà theo tên và mô tả

File do `scripts/gen_gift_box_awards` sinh ra, không sửa tay. Chạy lại: `bin/gen_gift_box_awards.exe`.

## 1. Tổng quan

- Túi, hộp, rương mở được: **2709**
- Ghi lại nội dung: **2164**
- Giữ nguyên: **545**
- Vật phẩm thường có bảng thưởng, không phải túi, không đụng tới: **648**
- Dòng thưởng bị gỡ vì tạo vòng lặp: **0**

| Nhóm | Nội dung | Ghi lại | Giữ nguyên |
|---:|---|---:|---:|
| 1 | Thời trang / phi hành / cánh theo tên và thời hạn | 119 | 0 |
| 2 | Chọn 1 trong nhiều món (MultiItemPanel) | 67 | 6 |
| 3 | Túi pet (pet chính 100%, quà phụ quay riêng) | 117 | 0 |
| 4 | Danh sách vật phẩm trong mô tả | 444 | 0 |
| 5 | Khớp theo tên túi | 20 | 6 |
| 6 | Túi lồng túi | 28 | 0 |
| 7 | Túi trả phí | 61 | 5 |
| 8 | Không ghi vật phẩm: 1 trong 4 loại mặc định | 1308 | 0 |
| – | Đã đúng từ các bản sửa trước, không xếp nhóm | 0 | 528 |

## 2. ID thật của 4 loại mặc định (nhóm 8)

Mỗi lần mở quay đều 1 trong 4 loại, sau đó quay đều 1 món trong loại đó.

| Loại | ID | Tên | Số lượng | quality |
|---|---:|---|---:|---:|
| 1-nguyen-lieu | 7 | Kim Loại | 1–10 | 11 |
| 1-nguyen-lieu | 18 | Gỗ | 1–10 | 11 |
| 1-nguyen-lieu | 21 | Gỗ Tốt | 1–10 | 11 |
| 1-nguyen-lieu | 22 | Ngọc | 1–10 | 11 |
| 1-nguyen-lieu | 23 | Pha Lê | 1–10 | 11 |
| 1-nguyen-lieu | 24 | Kim Loại Hiếm | 1–10 | 11 |
| 1-nguyen-lieu | 25 | Vải Thô | 1–10 | 11 |
| 1-nguyen-lieu | 26 | Gấm Vóc | 1–10 | 11 |
| 1-nguyen-lieu | 27 | Lông Thú | 1–10 | 11 |
| 1-nguyen-lieu | 28 | Da Thú | 1–10 | 11 |
| 2-bao-thach | 55 | Thượng Hạng Mệnh Thạch | 1–10 | 0 |
| 2-bao-thach | 56 | Thượng Hạng Trí Thạch | 1–10 | 0 |
| 2-bao-thach | 57 | Thượng Hạng Lực Thạch | 1–10 | 0 |
| 2-bao-thach | 58 | Thượng Hạng Thần Thạch | 1–10 | 0 |
| 2-bao-thach | 59 | Thượng Hạng Xảo Thạch | 1–10 | 0 |
| 2-bao-thach | 89 | Thượng Hạng Nguyệt Thạch | 1–10 | 0 |
| 2-bao-thach | 90 | Thượng Hạng Hỗn Thạch | 1–10 | 0 |
| 2-bao-thach | 91 | Thượng Hạng Mộng Thạch | 1–10 | 0 |
| 2-bao-thach | 92 | Thượng Hạng Tê Thạch | 1–10 | 0 |
| 2-bao-thach | 93 | Thượng Hạng Tỉnh Thạch | 1–10 | 0 |
| 2-bao-thach | 94 | Thượng Hạng Hỏa Thạch | 1–10 | 0 |
| 2-bao-thach | 95 | Thượng Hạng Bích Thạch | 1–10 | 0 |
| 2-bao-thach | 96 | Thượng Hạng Băng Thạch | 1–10 | 0 |
| 2-bao-thach | 2251 | Thượng Hạng Định Thạch | 1–10 | 0 |
| 3-kim-cuong | 16 | Kim Cương | 5 | 11 |
| 4-tay-tuy-dan-tim | 275 | Tẩy Tủy Đan Sức Mạnh | 1 | 0 |
| 4-tay-tuy-dan-tim | 276 | Tẩy Tủy Đan Nhanh Nhẹn | 1 | 0 |
| 4-tay-tuy-dan-tim | 277 | Tẩy Tủy Đan Thể Chất | 1 | 0 |
| 4-tay-tuy-dan-tim | 278 | Tẩy Tủy Đan Trí Lực | 1 | 0 |
| 4-tay-tuy-dan-tim | 279 | Tẩy Tủy Đan Tinh Thần | 1 | 0 |

## 3. Giả định cần biết

- Quà phụ "có cơ hội / xác suất nhận" không có tỷ lệ trong dữ liệu hay trong plan, nên dùng **5%** cho mỗi túi.
- Túi chỉ có câu mô tả chung chung bị thay bằng nhóm 8, kể cả khi bảng thưởng cũ lấy từ file Excel gốc.
- Số lượng "lượng lớn, tối đa N" quay đều từ mức tối thiểu (mặc định 1) tới N.
- Các cách viết lệch với tên thật được ánh xạ theo bảng dưới; đích luôn được tra theo tên thật.

| Chữ trong mô tả | Vật phẩm dùng |
|---|---|
| Canh Gan Dê | Xúp Gan Dê |
| Chân Hồn Thỏ Peter (15 Ngày) | Hồn Thỏ Peter |
| Chìa Khóa Pha Lê | Chìa Khóa Thủy Tinh |
| Chìa Khóa Ý Chí Chiến Thần | Chìa Khóa Ý Chí Chiến Hồn |
| Hoàng Kim Lễ Đại | Hoàng Kim Lễ (Lớn) |
| Huy Chương Trầm Ngư Lạc Nhạn | Cúp Thủy Tinh Trầm Ngư Lạc Nhạn |
| Huy Chương Xuân Nhật Hoa Khai | Huy Chương Xuân Nhật Hoa Khai (24 Ngày) |
| Hồn Thumbelina (15 Ngày) | Thumbelina (15 Ngày) |
| Kết Tinh Thần Dụ (500) | Kết Tinh Thần Dụ Siêu Lớn |
| Linh Vũ Chi Thược | Tinh Vũ Chi Thược |
| Loa Lớn | Loa |
| Mật Thư Tkhải Thị | Mật Thư - Khải Thị |
| Phi Hành Hiếm | Túi Quà Phi Hành Hy Hữu |
| Phi Hành Tuần Lộc Trên Không 30 Ngày | Vật Phẩm Bay Tuần Lộc Tinh Không 30 Ngày |
| S ách Huấn Luyện Pet Cao Cấp | Sách Huấn Luyện Pet Cao Cấp |
| Sách Gặp Địch Tại Chỗ | Sách Gặp Địch Tại Chỗ (15 phút) |
| Sách Gặp Địch Điên Cuồng | Sách Gặp Địch Điên Cuồng (15 phút) |
| Sách Luôn Gặp Địch | Sách Gặp Địch Điên Cuồng (15 phút) |
| Sách Mở Rộng Túi Pet | Sách Mở Rộng Túi Đựng Pet |
| Sách Tăng 3 Lần EXP | Sách Tăng 3 Lần EXP (1 Giờ) |
| Sách Tăng Kinh Nghiệm 3 Lần | Sách Tăng 3 Lần EXP (1 Giờ) |
| Sách Tăng Thần Tu 2 Lần | Sách Tăng Thần Tu 2 Lần (1 Giờ) |
| Sách Vận Chuyển Mật Đạo | Sách Dịch Chuyển Mật Đạo |
| Sách X3 Exp Pet | Sách X3 Exp Pet (1 Giờ) |
| Sách X3 Kinh Nghiệm Pet | Sách X3 Exp Pet (1 Giờ) |
| Sách x3 Exp (1 Giờ) | Sách Tăng 3 Lần EXP (1 Giờ) |
| Sách x3 Exp (3 Giờ) | Sách Tăng 3 Lần EXP (3 Giờ) |
| Thiên Hạ Chi Nhân | Cúp Thủy Tinh Thiên Hạ Chi Nhân |
| Thiên Phú Thạch Cam Cấp 4 | Túi Thiên Phú Thạch Cam |
| Thuốc Tăng Trưởng Pet A | Thuốc Tăng Trưởng Pet Loại A |
| Thánh Thú Bảo Hộ - Bích | Thánh Thú Hủy Diệt - Bích |
| Thánh Thú Bảo Hộ - Cương | Thánh Thú Hủy Diệt - Cương |
| Thánh Thú Bảo Hộ - Linh | Thánh Thú Hủy Diệt - Linh |
| Thần Khí Kinh Điển Mới | Túi Quà Tân Thần Khí Kinh Điểm |
| Tinh Túy Linh Giáp Siêu Cấp | Túi Quà Lớn Tinh Túy Linh Giáp |
| Tân Mệnh Hồn Kinh Điển | Túi Quà Mệnh Hồn Kinh Điển Mới |
| Túi Quà Thánh Thú Hủy Diệt | Túi Quà Quái Thú Hủy Diệt |
| Túi Quà Thần Thú Hủy Diệt | Túi Quà Quái Thú Hủy Diệt |
| Túi Sách x3 Exp (3 Giờ) | Sách Tăng 3 Lần EXP (3 Giờ) |
| Đá Ma Mắn Cam | Đá May Mắn Cam |
| Đá Thiên Phú Cam | Túi Thiên Phú Thạch Cam |

## 4. Túi trả phí

Giá lấy từ "Cần dùng / Cần tiêu phí N Vàng để mở"; "giá gốc" không bao giờ được dùng.

| ID | Tên | Giá (vàng) | Nội dung |
|---:|---|---:|---|
| 5702 | Túi Quà Thần Khí Kinh Điển Mới【Tốn Phí】 | 3000 | 1×Túi Quà Tân Thần Khí Kinh Điểm[29:4878] |
| 5703 | Túi Quà Hắc Diệu Thạch Xa Hoa【Tốn Phí】 | 600 | 1×Túi Quà Hắc Diệu Thạch Xa Hoa[29:6285] |
| 5704 | Túi Quà Sách Kỹ Năng Hiếm【Tốn Phí】 | 2000 | giữ nguyên: nội dung cũ đúng loại: sách kỹ năng |
| 5705 | Túi Quà Nguyên Liệu Cấp 4【Tốn Phí】 | 99 | rút 1×Kim Loại[29:7] q11; rút 1×Gỗ[29:18] q11; rút 1×Gỗ Tốt[29:21] q11; … (10 dòng) |
| 5706 | Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển【Tốn Phí】 | 7000 | chọn 1×Ma Tâm Cao Cấp[29:3467]; chọn 1×Man Lực Cao Cấp[29:3468]; chọn 1×Thuấn Ảnh Cao Cấp[29:3469]; … (5 dòng) |
| 5707 | Túi Quà Sách Huấn Luyện Pet Cao Cấp【Tốn Phí】 | 2999 | 45×Sách Huấn Luyện Pet Cao Cấp[29:1367] |
| 5708 | Túi Quà Cánh Pet Tím【Tốn Phí】 | 2250 | **nhóm 8, cần bạn duyệt nội dung** |
| 5709 | Túi Quà Phi Hành Hiếm【Tốn Phí】 | 700 | 1×Túi Quà Phi Hành Hy Hữu[29:4970] |
| 5710 | Túi Quà Huy Chương Cuồng Chiến【Tốn Phí】 | 1500 | chọn 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967]; chọn 1×Huy Chương ‘Vua Pháp Thuật Mến Yêu‘[29:3757]; chọn 1×Huy Chương ”Hạnh Phúc Trăm Năm”[29:3896]; … (4 dòng) |
| 5711 | Túi Quà Sách Kỹ Năng Trung Cao Cấp【Tốn Phí】 | 480 | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5856 | Túi Quà Kim Cương Cấp 5 (5)【Tốn Phí】 | 500 | 5×Kim Cương[29:16] q16 |
| 5857 | Túi Quà Thần Khí Kinh Điển (Vòng 7)【Tốn Phí】 | 20000 | 1×Túi Quà Thần Khí Kinh Điển (Vòng 7)[29:4602] |
| 5858 | Tiêu Diêu Phù Cao Cấp【Tốn Phí】 | 588 | 1×Tiêu Diêu Phù Cao Cấp[29:2947] |
| 5859 | Túi Quà Tự Chọn Pet Ảo Hóa Cam【Tốn Phí】 | 2000 | chọn 1×Thiên Ma Chiến Tướng[12:2073] q25; chọn 1×Thái Cổ Cự Nhân[12:2075] q25; chọn 1×Mãng Xà Thượng Cổ[12:2076] q25; … (5 dòng) |
| 5860 | Chiến Hồn Ca【Tốn Phí】 | 999 | 1×Chiến Hồn Ca[29:5355] |
| 5861 | Tinh Hồn Linh Giáp (8)【Tốn Phí】 | 768 | 8×Tinh Hồn Linh Giáp[29:2335] |
| 5862 | Túi Quà EXP Mệnh Hồn Cao Cấp【Tốn Phí】 | 999 | 1×Túi Quà EXP Mệnh Hồn Cao Cấp[29:4857] |
| 5863 | Túi Quà Thiên Phú Dị Bẩm【Tốn Phí】 | 4500 | 1×Túi Quà Thiên Phú Dị Bẩm[29:4998] |
| 5864 | Hỗn Độn Ma Tinh (40)【Tốn Phí】 | 500 | 40×Hỗn Độn Ma Tinh[29:4913] |
| 5865 | Túi Quà Đá Thiên Phú Cam【Tốn Phí】 | 4000 | 1×Túi Thiên Phú Thạch Cam[29:4597] |
| 5866 | Lễ Hộp Bí Ngân【Tốn Phí】 | 160 | 1×Lễ Hộp Bí Ngân[29:5208] |
| 5867 | Bụi Vô Hạn (1000)【Tốn Phí】 | 2000 | 1000×Bụi Vô Hạn[29:4841] |
| 5868 | Túi Quà Phi Long (30 Ngày)【Tốn Phí】 | 888 | 1×Phi Long (30 Ngày)[19:1628] |
| 5869 | Pha Lê Thần Giới (40 Cái)【Tốn Phí】 | 768 | 40×Pha Lê Thần Giới[29:4758] |
| 5870 | Túi Quà Thần Thú Tím【Tốn Phí】 | 2250 | chọn 1×Đại Thánh Chí Tôn[12:2145] q19; chọn 1×Momo[12:776] q19; chọn 1×Hoàng Tử Thiên Sứ[12:721] q19; … (11 dòng) |
| 5871 | Túi Quà Pet Ảo Hóa Cam【Tốn Phí】 | 1080 | chọn 1×Thiên Ma Chiến Tướng[12:2073] q25; chọn 1×Thái Cổ Cự Nhân[12:2075] q25; chọn 1×Mãng Xà Thượng Cổ[12:2076] q25; … (5 dòng) |
| 5872 | Long Diên Hương (40)【Tốn Phí】 | 200 | 40×Long Diên Hương[29:2002] |
| 5883 | Túi Quà Thời Trang Hiếm【Tốn Phí】 | 208 | **nhóm 8, cần bạn duyệt nội dung** |
| 5951 | Túi Quà Chìa Khóa【Tốn Phí】 | 160 | chọn 1×Chìa Khóa Thủy Tinh[29:3724]; chọn 1×Chìa Khóa Linh Vũ[29:3690]; chọn 1×Chìa Khóa Tẩy Luyện[29:3761]; … (7 dòng) |
| 5952 | Tinh Hoa Phù Văn【Tốn Phí】 | 160 | 1×Tinh Hoa Phù Văn[29:5215] |
| 5953 | Túi Quà Anh Linh Cao Cấp【Tốn Phí】 | 799 | 1×Túi Quà Anh Linh Cao Cấp[29:5907] |
| 5954 | Chìa Khóa Ý Chí Chiến Thần【Tốn Phí】 | 160 | 1×Chìa Khóa Ý Chí Chiến Hồn[29:5356] |
| 5955 | Chìa Khóa Pha Lê【Tốn Phí】 | 160 | 1×Chìa Khóa Thủy Tinh[29:3724] |
| 5956 | Túi Quà EXP Mệnh Hồn Xa hoa【Tốn Phí】 | 1599 | 1×Túi Quà EXP Mệnh Hồn Xa hoa[29:5906] |
| 5957 | Bảo Rương Tự Chọn Phù Văn Cam【Tốn Phí】 | 2000 | 1×Bảo Rương Tự Chọn Phù Văn Cam[29:5280] |
| 6060 | Túi Quà Lông Vũ Cấp 5 Hiếm Tự Chọn【Tốn Phí】 | 2000 | chọn 1×Lông Vũ Cường Tráng[29:3146]; chọn 1×Lông Vũ Ác Ma[29:3147]; chọn 1×Lông Vũ Chiến Thần[29:3148]; … (16 dòng) |
| 6061 | Túi Quà Đá Kháng Hoàn Mỹ【Tốn Phí】 | 500 | 1×Túi Quà Đá Kháng Hoàn Mỹ[29:4750] |
| 6062 | Lông Vũ Chúc Phúc Cao Cấp【Tốn Phí】 | 400 | 1×Lông Vũ Chúc Phúc Cao Cấp[29:3017] |
| 6064 | Định Hướng Phù【Tốn Phí】 | 15 | 1×Định Hướng Phù[29:4181] |
| 6065 | Kết Tinh Thần Dụ Ưu Tú【Tốn Phí】 | 200 | giữ nguyên: điểm thưởng / dũng khí (FIX_15) |
| 6066 | Túi Quà Thủ Phù Chiến Thú【Tốn Phí】 | 1590 | 75×Thủ Phù Chiến Thú[29:5968] |
| 6067 | Túi Quà Lệnh Bài Trung Thành【Tốn Phí】 | 1080 | 1×Túi Quà Lệnh Bài Trung Thành[29:5931] |
| 6068 | Túi Quà Lông Vũ Phượng Hoàng Siêu Cấp【Tốn Phí】 | 1000 | giữ nguyên: nội dung cũ đúng loại: linh vũ |
| 6069 | Túi Quà Sách Kỹ Năng Hiếm【Tốn Phí】. | 3000 | 1×Túi Quà Sách Kỹ Năng Hiếm【Tốn Phí】[29:5704] |
| 6070 | Túi Quà Sách Kỹ Năng Tinh Linh【Tốn Phí】 | 2000 | giữ nguyên: nội dung cũ đúng loại: sách kỹ năng |
| 6071 | Chìa Khóa Nguyên Tố Cao Năng【Tốn Phí】 | 960 | 1×Chìa Khóa Nguyên Tố Cao Năng[29:5358] |
| 6072 | Túi Quà Tinh Túy Linh Giáp Siêu Cấp【Tốn Phí】 | 1888 | 1×Túi Quà Lớn Tinh Túy Linh Giáp[29:2957] |
| 6073 | Quả Linh Tê【Tốn Phí】 | 300 | 1×Quả Linh Tê[29:4029] |
| 6074 | Tinh Hồn Chi Thực【Tốn Phí】 | 300 | 1×Tinh Hồn Chi Thực[29:3984] |
| 6075 | Chìa Khóa Khế Ước【Tốn Phí】 | 100 | 1×Chìa Khóa Khế Ước[29:5030] |
| 6076 | Túi Quà Hỗn Độn Ma Tinh Xa Hoa【Tốn Phí】 | 1500 | 1000×Hỗn Độn Ma Tinh[29:4913] |
| 6077 | Bảo Rương Phù Văn Hủy Diệt Cam【Tốn Phí】 | 4000 | 1×Bảo Rương Phù Văn Hủy Diệt Cam[29:5213] |
| 6661 | Túi Quà Kỳ Linh Thạch Siêu Cấp【Trả Phí Và Giới Hạn | 3400 | 1000×Kỳ Linh Thạch[29:5974] |
| 6662 | Bảo Rương Phù Văn Hy Hữu Cam【Trả Phí Và Giới Hạn 1 | 2970 | 1×Bảo Rương Phù Văn Hy Hữu Cam[29:5214] |
| 6663 | Túi Quà Mộng Mơ【Trả Phí Và Giới Hạn 1 Giờ】 | 2550 | chọn 1×Túi Quà Thần Thú Tím[29:3691]; chọn 1×Túi Quà Cánh Tím[29:3377] |
| 6664 | Túi Pet Ảo Hóa Cam Tự Chọn【Trả Phí Và Giới Hạn 1 G | 2540 | chọn 1×Thiên Ma Chiến Tướng[12:2073] q25; chọn 1×Thái Cổ Cự Nhân[12:2075] q25; chọn 1×Mãng Xà Thượng Cổ[12:2076] q25; … (5 dòng) |
| 6665 | Túi Tân Mệnh Hồn Kinh Điển【Trả Phí Và Giới Hạn 1 G | 2120 | 1×Túi Quà Mệnh Hồn Kinh Điển Mới[29:4720] |
| 6666 | Bảo Rương Phù Văn Cam Tự Chọn【Trả Phí Và Giới Hạn | 2120 | 1×Bảo Rương Phù Văn Cam[29:5210] |
| 6667 | Túi Thú Thạch Cam Tự Chọn【Trả Phí Và Giới Hạn 1 Gi | 1700 | 1×Túi Thú Thạch Cam Tự Chọn[29:6028] |
| 6668 | Túi Chân Hồn Tự Chọn【Trả Phí Và Giới Hạn 1 Giờ】 | 1090 | chọn 1×Hồn Thỏ Peter[29:5304]; chọn 1×Hồn Kagemusha[29:5305]; chọn 1×Hồn Hồn Ngự Lâm Thiết Vệ[29:5342]; … (5 dòng) |
| 6669 | Túi Kỹ Năng Tinh Linh【Trả Phí Và Giới Hạn 1 Giờ】 | 1700 | chọn 1×Tinh Linh Xung Kích[29:3577]; chọn 1×Tinh Linh Tập Kích[29:3578] |
| 6670 | Túi Sách Kỹ Năng Hy Hữu【Trả Phí Và Giới Hạn 1 Giờ】 | 3400 | giữ nguyên: nội dung cũ đúng loại: sách kỹ năng |
| 6671 | Túi Thiên Phú Thạch Cam Cấp 4【Trả Phí Và Giới Hạn | 3400 | 1×Túi Thiên Phú Thạch Cam[29:4597] |
| 6672 | Túi Lông Vũ Hiếm Tự Chọn Cấp 5【Trả Phí Và Giới Hạn | 2550 | chọn 1×Lông Vũ Cường Tráng[29:3146]; chọn 1×Lông Vũ Ác Ma[29:3147]; chọn 1×Lông Vũ Chiến Thần[29:3148]; … (16 dòng) |
| 6778 | Túi Quà Tụ Linh Thạch【Có Phí】 | 499 | 5×Bảo Rương Tụ Linh Thạch[29:6769] |
| 6779 | Túi Quà Tuần Lộc Tinh Không【Có Phí】 | 999 | 1×Vật Phẩm Bay Tuần Lộc Tinh Không (30 Ngày)[19:2297] |

## 5. Túi có quà phụ quay riêng

| ID | Tên | Nội dung |
|---:|---|---|
| 2516 | Túi Quà Nhím Xanh | 1×Nhím Xanh[12:876] q15; +5.00% 1×Quả Hạch Thần Kỳ[29:2544] |
| 2789 | Túi Quà Thỏ Baby | 1×Thỏ Baby[12:903] q15; +5.00% 1×Cà Rốt Thần Kỳ[29:2793] |
| 3624 | Túi Quà Kỳ Kỳ | 1×Kỳ Kỳ[12:1270] q15; +5.00% 1×Lân Thánh Naga[29:3623] |
| 4190 | Túi Quà Hắc Nhân Mã | 1×Hắc Nhân Mã[12:1672] q15; +5.00% 1×Đôi Cánh Thần Kỳ[29:4191] |
| 5233 | Túi Quà Lạc Lạc | 1×Chiến Dương[12:2071] q15; +5.00% 1×Sừng Thiếc[29:5234] |
| 5937 | Túi Quà Đại Thánh | 1×Đại Thánh Chí Tôn[12:2145] q15; +5.00% 1×Quả Đào Ngàn Năm[29:5938] |
| 6005 | Túi Phúc Lợi | 1×Túi Thời Trang Tân Thủ[29:5338]; 1×Dược Thủy Sức Sống[29:2797]; 10×Hình Nhân[29:721]; 8×Bảo Rương Kinh Nghiệm (50 Triệu)[29:5963]; +5.00% 1×Kết Tinh Thần Tu[29:2336]; +5.00% 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; … (8 dòng) |
| 6031 | Túi Quà Giảm Nhiệm Cấp 1 | 4×Sách Tự Động Hoàn Thành Phụ Bản[29:3630]; 1×Túi Quà Tiêu Diêu Phù Cao Cấp (12 Giờ)[29:4940]; 3×Sách Hồi Nhóm[29:3552]; 20×Hỗn Độn Ma Tinh[29:4913]; 1×Túi Bí Ngân (50)[29:5239]; 2×Lễ Hộp Hắc Diệu Thạch[29:5262]; … (11 dòng) |
| 6051 | Túi Quà Hỷ Kết | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Mảnh Dũng Khí Chiến Hồn[29:5353]; 1×Sách Pha Lê Vĩnh Hằng[29:5949]; 1×Túi Quà Hỗn Độn Ma Tinh (20)[29:4944]; 1×Lễ Hộp Hắc Diệu Thạch[29:5262]; +5.00% 1×Ấn Chương Đấu Pet[29:4162]; … (9 dòng) |
| 6080 | Túi Quà Hạnh Phúc Ngọt Ngào | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Mảnh Dũng Khí Chiến Hồn[29:5353]; 1×Sách Pha Lê Vĩnh Hằng[29:5949]; 1×Túi Quà Hỗn Độn Ma Tinh (20)[29:4944]; 1×Lễ Hộp Hắc Diệu Thạch[29:5262]; +5.00% 1×Ấn Chương Đấu Pet[29:4162]; … (9 dòng) |
| 6091 | Túi Quà Pháp Thuật Vô Biên | 5×Kim Cương[29:16] q16; 2×Tinh Hồn Linh Giáp[29:2335]; 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Túi Quà Hỗn Độn Ma Tinh (20)[29:4944]; 1×Lễ Hộp Hắc Diệu Thạch[29:5262]; +5.00% 1×Túi Thú Thạch Cam Tự Chọn[29:6028]; … (8 dòng) |
| 6132 | Túi Quà Moltres | 1×Moltres[12:2221] q15; +5.00% 1×Thiên Địa Linh Thạch[29:6133] |
| 6582 | Túi Quà Jery | 1×Jery[12:2273] q15; +5.00% 1×Phô Mai Ngọt Ngào[29:6584] |
| 6583 | Túi Quà Jery Tím | 1×Jery[12:2273] q19; +5.00% 1×Phô Mai Ngọt Ngào[29:6584] |
| 6797 | Túi Quà Kim Tước | 1×Kim Tước[12:2279] q15; +5.00% 1×Ly Hỏa Chi Linh[29:6799] |
| 6798 | Túi Quà Kim Tước Tím | 1×Kim Tước[12:2279] q19; +5.00% 1×Ly Hỏa Chi Linh[29:6799] |
| 6860 | Túi Quà Huyền Minh Linh Vũ Tím | 1×Huyền Minh Linh Vũ[12:2281] q19; +5.00% 1×Vạn Linh Bội[29:6859] |
| 6861 | Túi Quà Huyền Minh Linh Vũ | 1×Huyền Minh Linh Vũ[12:2281] q15; +5.00% 1×Vạn Linh Bội[29:6859] |
| 6973 | Túi Quà Bạch Hổ Cuồng Nộ Tím | 1×Bạch Hổ Cuồng Nộ[12:2290] q19; +5.00% 1×Bạch Ngọc[29:6972] |
| 6974 | Túi Quà Bạch Hổ Cuồng Nộ | 1×Bạch Hổ Cuồng Nộ[12:2290] q15; +5.00% 1×Bạch Ngọc[29:6972] |

## 6. Tên khớp gần đúng, đã dùng

| ID | Túi | Khớp |
|---:|---|---|
| 6598 | Túi Quà Ngày Lễ Ẩm Thực | Truyền Thuyết Thất Tịch Hoành Chỉnh → Truyền Thuyết Thất Tịch - Hoàn Chỉnh |
| 6768 | Túi Phúc Kim Cương | Túi Quà Cánh Pet Tím → Túi Quà Cánh Pet Tím【Tốn Phí】; Thiên Ngư Tinh Nghịch 30 Ngày → Thiên Ngưu Tinh Nghịch (30 Ngày) |
| 6812 | Gói Lao Động Vinh Quang – Bạc | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 6813 | Gói Lao Động Vinh Quang – Vàng | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 6826 | Túi Quà Thất Tịch Vàng | Túi Quà Tự Chọn Chân Hồn → Túi Tự Chọn Chân Hồn |
| 6994 | Hộp Quà Đồng Tâm Vị Mẫn | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 6995 | Hộp Quà Cải Lão Hoàn Đồng | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 7008 | Gói Kỳ Nghỉ Nhiệt Huyết | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 7009 | Gói Kỳ Nghỉ Cuồng Nhiệt | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 7016 | Rương Kỷ Niệm Vàng | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 7017 | Rương Kỷ Niệm Bạch Kim | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 7018 | Rương Kỷ Niệm Kim Cương | Túi Quà Thiên Phú Thạch Lam → Túi Thiên Phú Thạch Lam |
| 7032 | Túi Quà Siêu May Mắn | Túi Quà Phi Hành Hi Hữu → Túi Quà Phi Hành Hy Hữu |

## 7. Phần trong mô tả không có vật phẩm tương ứng, bị bỏ qua

| ID | Túi | Không khớp |
|---:|---|---|
| 1294 | Túi Quà Thăng Cấp Nhanh | sách 1.5; lần kinh nghiệm; hoa tươi |
| 1400 | Túi Quà Pet Tinh Linh | bình mỗi; Chìa Khóa Yếu Quyết Ma Thú |
| 2516 | Túi Quà Nhím Xanh | cấp độ sử dụng |
| 2789 | Túi Quà Thỏ Baby | cấp độ mang theo; xác suất |
| 2854 | Túi Mỹ Thực VIP 7 Sao | Hải Sản Chay |
| 4190 | Túi Quà Hắc Nhân Mã | cấp độ mang theo là |
| 4785 | Túi Quà Huy Chương Cuồng Chiến | Huy Chương Phục Thù Chiến Hồn |
| 5233 | Túi Quà Lạc Lạc | Cấp độ mang theo |
| 5759 | Túi Tích Lũy Cống Hiến Hạng 1 Server | nhiều Ma Tâm Đỏ |
| 5760 | Túi Tích Lũy Cống Hiến Hạng 2 Server | nhiều Ma Tâm Đỏ |
| 5911 | Túi Quà Tuyết Rơi Lả Tả | Túi Hủy Diệt Phù Cam |
| 5929 | Túi Quà Bài Ca Mùa Đông | Ma Năng Thạch |
| 5937 | Túi Quà Đại Thánh | Cấp độ mang theo cấp |
| 6005 | Túi Phúc Lợi | Túi Quà Pet Cánh Xanh Dương |
| 6080 | Túi Quà Hạnh Phúc Ngọt Ngào | Huy Chương Sinh Nhật |
| 6091 | Túi Quà Pháp Thuật Vô Biên | ngoài ra có cơ hội nhận Ấn Chương |
| 6210 | Túi Quà Tích Lũy V | Sách Kỹ Năng Trung Cấp Kinh Điển |
| 6212 | Túi Quà Tích Lũy VII | Ấn Chương Chúng Thần; Sách Kỹ Năng Cao Cấp Kinh Điển |
| 6213 | Túi Quà Tích Lũy VIII | Ấn Chương Chúng Thần; Sách Kỹ Năng Cao Cấp Kinh Điển |
| 6214 | Túi Quà Tích Lũy IX | Sách Kỹ Năng Cao Cấp Kinh Điển; Ấn Chương Thống Soái |
| 6215 | Túi Quà Cấp 100 | Tinh Linh Tuần Lộc Miya |
| 6247 | Gói Quà Sinh Nhật | Túi Pet Cánh Tím |
| 6513 | Túi Quà Băng Lửa | Hồng Liên Bôn Lôi; Hàn Sương Thiểm Điện |
| 6582 | Túi Quà Jery | Cấp độ mang theo |
| 6583 | Túi Quà Jery Tím | Cấp độ mang theo |
| 6585 | Túi Quà May Mắn Ngọt Ngào | vật phẩm khác hoặc Thời Trang Thiên Sứ Gothic |
| 6598 | Túi Quà Ngày Lễ Ẩm Thực | Tuổi Thơ Dữ Dội |
| 6630 | Túi Quà Gặp Gỡ Cầu Ô Thước | Túi Quà Phi Hành Cốt Lôi Long |
| 6674 | Túi Thời Quang Siêu Trị (72h) | Kim Phiếu |
| 6740 | Túi Quà Gặp Gỡ Cầu Ô Thước 2021 | Gói Vật Phẩm Bay Cốt Lôi Long |
| 6767 | Túi Phúc Bạc | Thời Trang Ngưu Tử 30 Ngày |
| 6811 | Gói Lao Động Vinh Quang – Đồng | Hộp Socola Tinh Xảo |
| 6813 | Gói Lao Động Vinh Quang – Vàng | Túi Pet Cánh Tím; Hộp Socola Tinh Xảo |
| 6815 | Túi Quà Tiêu Phí Kình Hỉ 23 | Túi Quà Tân Huy Chương |
| 6827 | Túi Quà Thất Tịch Bạc | Huy Chương Đấu Pet |
| 6846 | Túi Phúc X12 Kim Cương | Huy Chương Đấu Pet; Túi Quà Phi Hành Băng Tuyết |
| 6849 | Túi Quà May Mắn Ngọt Ngào2 | Túi Quà Tân Huy Chương |
| 6860 | Túi Quà Huyền Minh Linh Vũ Tím | Cấp độ mang theo |
| 6861 | Túi Quà Huyền Minh Linh Vũ | Cấp độ mang theo |
| 6973 | Túi Quà Bạch Hổ Cuồng Nộ Tím | phẩm chất 1.9; cấp độ mang theo là |
| 6974 | Túi Quà Bạch Hổ Cuồng Nộ | phẩm chất 1.5 |
| 6994 | Hộp Quà Đồng Tâm Vị Mẫn | Mảnh Rương Ấn Thạch; Thời Trang Beita 30 Ngày |
| 6995 | Hộp Quà Cải Lão Hoàn Đồng | Túi Pet Cánh Tím; Túi Quà Thú Cưỡi Heo Nhỏ |
| 6999 | Gói Lễ Hội May Mắn | Túi Quà Tân Huy Chương; Túi Pet Cánh Tím |
| 7008 | Gói Kỳ Nghỉ Nhiệt Huyết | Mảnh Rương Ấn Thạch |
| 7009 | Gói Kỳ Nghỉ Cuồng Nhiệt | Túi Pet Cánh Tím |
| 7016 | Rương Kỷ Niệm Vàng | Mảnh Rương Ấn Thạch |
| 7017 | Rương Kỷ Niệm Bạch Kim | Túi Pet Cánh Tím |
| 7018 | Rương Kỷ Niệm Kim Cương | Túi Pet Cánh Tím |
| 7032 | Túi Quà Siêu May Mắn | Túi Quà Pet Cánh Tím |
| 7052 | Túi Thời Thượng | Túi Quà Tân Huy Chương; Túi Pet Cánh Tím |
| 7222 | Gói Lễ Hội May Mắn 2025 | Túi Quà Tân Huy Chương; Túi Pet Cánh Tím |

## 8. Mô tả có nhắc nội dung nhưng không khớp vật phẩm nào, đang dùng nhóm 8

Gồm mệnh hồn, phù văn, điểm và các loại không có template trong `data_tbl_item_template`.

| ID | Túi | Mô tả |
|---:|---|---|
| 6 | Hộp Tình Duyên | Món quà tình ái do thần tình yêu tặng, nghe nói chỉ ai có tình nhân mới nhận được. |
| 178 | Túi Pet | Túi chứa pet, nhấp đôi để mở |
| 192 | Túi Quà Năm Mới | Túi quà năm mới, chứa nhiều phần quà hậu hĩnh |
| 194 | Túi Quà Tết | Túi quà Tết, chứa nhiều phần quà hậu hĩnh |
| 195 | Túi Quà Cá Tháng Tư | Túi quà Cá Tháng Tư, chứa nhiều phần quà hậu hĩnh |
| 196 | Túi Quà Nguyên Tiêu | Túi quà Nguyên Tiêu, chứa nhiều phần quà hậu hĩnh |
| 197 | Túi Quà Thất Tịch | Túi quà Thất Tịch, chứa nhiều phần quà hậu hĩnh |
| 198 | Túi Quà Quốc Khánh | Túi quà Quốc Khánh, chứa nhiều phần quà hậu hĩnh |
| 199 | Túi Quà Trung Thu | Túi quà Trung Thu, chứa nhiều phần quà hậu hĩnh |
| 291 | Túi Quà Tết Trung Nguyên | Túi quà Tết Trung Nguyên, chứa nhiều phần quà hậu hĩnh |
| 508 | Túi Quà Thẻ Tân Thủ | Cần dùng Thẻ Tân Thủ thì mới nhận được túi này |
| 509 | Túi Quà Thẻ Pha Lê | Cần dùng Thẻ Pha Lê thì mới nhận được túi này |
| 510 | Túi Quà Thẻ Kim Cương | Cần dùng Thẻ Kim Cương thì mới nhận được túi này |
| 726 | Túi Thư | Bưu kiện đoạt lại từ bầy sói, bên trong có nhiều thư (nhấn 2 lần để mở) |
| 819 | Túi Quà Lễ Độc Thân | Tết độc thân vui vẻ, quà này chắc ít người muốn nhận == |
| 847 | Túi Quà Bảo Vật Thần Kỳ | Bên trong chứa rất nhiều bảo vật thần kỳ |
| 1567 | Tặng Phẩm Thành Viên Cấp 10 | Tặng phẩm hệ thống dành cho thành viên cấp 10, khi đạt đến cấp 10 có thể mở ra để nhận quà |
| 1568 | Tặng Phẩm Thành Viên Cấp 20 | Tặng phẩm hệ thống dành cho thành viên cấp 20, khi đạt đến cấp 20 có thể mở ra để nhận quà |
| 1569 | Tặng Phẩm Thành Viên Cấp 30 | Tặng phẩm hệ thống dành cho thành viên cấp 30, khi đạt đến cấp 30 có thể mở ra để nhận quà |
| 1570 | Tặng Phẩm Thành Viên Cấp 40 | Tặng phẩm hệ thống dành cho thành viên cấp 40, khi đạt đến cấp 40 có thể mở ra để nhận quà |
| 1571 | Tặng Phẩm Thành Viên Cấp 50 | Tặng phẩm hệ thống dành cho thành viên cấp 50, khi đạt đến cấp 50 có thể mở ra để nhận quà |
| 1634 | Túi Mừng Tuổi | Bên trong chứa một lượng kim phiếu nhất định và phần quà thần bí |
| 1637 | Túi Cát Tường Đồng Tâm | Có thể nhận được Bó Hoa Hồng Lớn, Bao Lì Xì và Nhẫn Cùng Nhau Tung Cánh |
| 1648 | Túi Quà Kim Phiếu Cấp 60 | Túi quà chứa nhiều kim phiếu |
| 1649 | Túi Quà Kim Phiếu Cấp 80 | Túi quà chứa nhiều kim phiếu |
| 1687 | Túi Quà Cưới Thông Thường | Túi quà mừng kết hôn thông thường, bên trong chứa những món quà bất ngờ |
| 1688 | Túi Quà Cưới Cao Cấp | Túi quà mừng kết hôn cao cấp, bên trong chứa những món quà bất ngờ |
| 1689 | Túi Quà Cưới Quý Giá | Túi quà mừng kết hôn quý giá, bên trong chứa những món quà bất ngờ |
| 1712 | Hộp Quà Kẹo Mừng | Bên trong chứa rất nhiều loại kẹo, cô dâu chú rể có thể rải trong lễ đường |
| 1888 | Túi Mừng Quốc Khánh | Túi quà mừng Quốc khánh, có thể mở ra để nhận phần thưởng hậu hĩnh |
| 2267 | Túi Quà Halloween | Túi quà Halloween, bên trong chứa nhiều quà hậu hĩnh |
| 2272 | Rương Tiền (1 triệu) | Rương tiền chứa 1 triệu bạc (mở rương chưa khóa sẽ nhận được bạc, mở rương đã khóa sẽ nhận được ngân phiếu) |
| 2273 | Rương Tiền (10 triệu) | Rương tiền chứa 10 triệu bạc (mở rương chưa khóa sẽ nhận được bạc, mở rương đã khóa sẽ nhận được ngân phiếu) |
| 2337 | Túi Hoan Hỷ | Túi quà chứa nhiều vật phẩm quý giá |
| 2571 | Quà Cây Thông Giáng Sinh | Quà nhận từ cây thông giáng sinh, mở ra sẽ nhận được quà bất ngờ. |
| 2694 | Túi Tận Hưởng VIP IV (1 sao) | Túi tận hưởng VIP IV, chỉ có VIP mới có thể nhận được |
| 2695 | Túi Tận Hưởng VIP IV (2 sao) | Túi tận hưởng VIP IV, chỉ có VIP mới có thể nhận được |
| 2696 | Túi Tận Hưởng VIP IV (3 sao) | Túi tận hưởng VIP IV, chỉ có VIP mới có thể nhận được |
| 2697 | Túi Tận Hưởng VIP IV (4 sao) | Túi tận hưởng VIP IV, chỉ có VIP mới có thể nhận được |
| 2698 | Túi Tận Hưởng VIP IV (5 sao) | Túi tận hưởng VIP IV, chỉ có VIP mới có thể nhận được |
| 2699 | Túi Tận Hưởng VIP IV (6 sao) | Túi tận hưởng VIP IV, chỉ có VIP mới có thể nhận được |
| 2700 | Túi Tận Hưởng VIP IV (7 sao) | Túi tận hưởng VIP IV, chỉ có VIP mới có thể nhận được |
| 2715 | Túi Quà Giáng Sinh Xa Hoa | Túi quà Giáng Sinh chứa đầy quà hấp dẫn |
| 2717 | Túi Quà Tết Thanh Minh | Túi quà Tết Thanh Minh, bên trong chứa nhiều quá hậu hĩnh |
| 2787 | Túi Rồng Cao Cấp | Có thể nhận được pet hệ rồng |
| 2856 | Túi Tận Hưởng VIP V (1 Sao) | Túi tận hưởng VIP V, chỉ có VIP mới có thể mở và nhận những ưu đãi đặc biệt, còn chờ gì nữa mà không mở ngay đi nào? |
| 2857 | Túi Tận Hưởng VIP V (2 Sao) | Túi tận hưởng VIP V, chỉ có VIP mới có thể mở và nhận những ưu đãi đặc biệt, còn chờ gì nữa mà không mở ngay đi nào? |
| 2858 | Túi Tận Hưởng VIP V (3 Sao) | Túi tận hưởng VIP V, chỉ có VIP mới có thể mở và nhận những ưu đãi đặc biệt, còn chờ gì nữa mà không mở ngay đi nào? |
| 2859 | Túi Tận Hưởng VIP V (4 Sao) | Túi tận hưởng VIP V, chỉ có VIP mới có thể mở và nhận những ưu đãi đặc biệt, còn chờ gì nữa mà không mở ngay đi nào? |
| 2860 | Túi Tận Hưởng VIP V (5 Sao) | Túi tận hưởng VIP V, chỉ có VIP mới có thể mở và nhận những ưu đãi đặc biệt, còn chờ gì nữa mà không mở ngay đi nào? |
| 2861 | Túi Tận Hưởng VIP V (6 Sao) | Túi tận hưởng VIP V, chỉ có VIP mới có thể mở và nhận những ưu đãi đặc biệt, còn chờ gì nữa mà không mở ngay đi nào? |
| 2862 | Túi Tận Hưởng VIP V (7 Sao) | Túi tận hưởng VIP V, chỉ có VIP mới có thể mở và nhận những ưu đãi đặc biệt, còn chờ gì nữa mà không mở ngay đi nào? |
| 2918 | Túi Quà Tân Thủ (cấp 1) | Tặng phẩm hệ thống dành cho thành viên cấp 1, mở ra để nhận quà |
| 2919 | Túi Quà Tân Thủ (cấp 10) | Tặng phẩm hệ thống dành cho thành viên cấp 10, mở ra để nhận quà |
| 2920 | Túi Quà Tân Thủ (cấp 20) | Tặng phẩm hệ thống dành cho thành viên cấp 20, mở ra để nhận quà |
| 2921 | Túi Quà Tân Thủ (cấp 30) | Tặng phẩm hệ thống dành cho thành viên cấp 30, mở ra để nhận quà |
| 2922 | Túi Quà Tân Thủ (cấp 40) | Tặng phẩm hệ thống dành cho thành viên cấp 40, mở ra để nhận quà |
| 2923 | Túi Quà Tân Thủ (cấp 50) | Tặng phẩm hệ thống dành cho thành viên cấp 50, mở ra để nhận quà |
| 2943 | Quà Sinh Nhật | Quà sinh nhật, có cơ hội nhận được quà bất ngờ |
| 2989 | Túi Quà Phúc Tinh | Bên trong chứa nhiều vật phẩm quý |
| 3016 | Túi Quà Ánh Sao | Bên trong chứa rất nhiều quà. |
| 3022 | Túi Quà Cư Dân Mới | Bên trong chứa nhiều lễ vật |
| 3023 | Túi Quà Đấu Sĩ Hoàng Kim | Bên trong chứa nhiều lễ vật |
| 3024 | Túi Quà Đấu Sĩ Thánh Chiến | Bên trong chứa nhiều lễ vật |
| 3025 | Túi Quà Xung Kích Cực Hạn | Bên trong chứa nhiều lễ vật |
| 3229 | Túi Quà Sinh Nhật | Túi quà đổi được từ điểm thưởng sự kiện Sinh nhật, có khả năng nhận được thần khí vòng 5 |
| 3232 | Túi Quà VIP (1 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3233 | Túi Quà VIP (2 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3234 | Túi Quà VIP (3 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3235 | Túi Quà VIP (4 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3236 | Túi Quà VIP (5 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3237 | Túi Quà VIP (6 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3238 | Túi Quà VIP (7 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3270 | Túi Quà Viễn Cổ Thần Binh (Mũ Trác Việt) | Trang bị thần bí truyền lại từ thời viễn cổ, chứa sức mạnh vô hạn, cần có Hiền Triết Thạch để kích hoạt (gia tộc ngẫu nhiên, chất lượng ngẫu nhiên) |
| 3271 | Túi Quà Viễn Cổ Thần Binh (Áo Trác Việt) | Trang bị thần bí truyền lại từ thời viễn cổ, chứa sức mạnh vô hạn, cần có Hiền Triết Thạch để kích hoạt (gia tộc ngẫu nhiên, chất lượng ngẫu nhiên) |
| 3272 | Túi Quà Viễn Cổ Thần Binh (Quần Trác Việt) | Trang bị thần bí truyền lại từ thời viễn cổ, chứa sức mạnh vô hạn, cần có Hiền Triết Thạch để kích hoạt (gia tộc ngẫu nhiên, chất lượng ngẫu nhiên) |
| 3273 | Túi Quà Viễn Cổ Thần Binh (Đai Trác Việt) | Trang bị thần bí truyền lại từ thời viễn cổ, chứa sức mạnh vô hạn, cần có Hiền Triết Thạch để kích hoạt (gia tộc ngẫu nhiên, chất lượng ngẫu nhiên) |
| 3274 | Túi Quà Viễn Cổ Thần Binh (Giày Trác Việt) | Trang bị thần bí truyền lại từ thời viễn cổ, chứa sức mạnh vô hạn, cần có Hiền Triết Thạch để kích hoạt (gia tộc ngẫu nhiên, chất lượng ngẫu nhiên) |
| 3275 | Túi Quà Viễn Cổ Thần Binh (Hộ Vai Trác Việt) | Trang bị thần bí truyền lại từ thời viễn cổ, chứa sức mạnh vô hạn, cần có Hiền Triết Thạch để kích hoạt (gia tộc ngẫu nhiên, chất lượng ngẫu nhiên) |
| 3311 | Túi Quà Tân Xuân | Là túi quà đổi từ điểm sự kiện Tết, có cơ hội nhận được thần khí vòng 5 |
| 3313 | Túi Quà Giáng Sinh Rực Rỡ | Túi quà cao quý, bên trong chứa nhiều quà tặng |
| 3330 | Túi Quà Siêu VIP (1 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3331 | Túi Quà Siêu VIP (2 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3332 | Túi Quà Siêu VIP (3 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3333 | Túi Quà Siêu VIP (4 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3334 | Túi Quà Siêu VIP (5 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3335 | Túi Quà Siêu VIP (6 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3336 | Túi Quà Siêu VIP (7 Sao) | Túi quà dành cho VIP. Chỉ có VIP mới vinh hạnh nhận được túi quà này. Còn chờ gì nữa mà không mở ra ngay! |
| 3356 | Túi Quà Lương Duyên Tiền Định | Túi quà dành cho ngày lễ Tình Nhân.Bên trong chứa nhiều vật phẩm thưởng. |
| 3357 | Túi Quà Bách Hợp 07073 | Túi quà sự kiện, chứa nhiều phần thưởng. |
| 3359 | Túi Quà Thiên Mã | Túi quà sự kiện, chứa nhiều phần thưởng. |
| 3360 | Túi Quà Chí Tôn | Túi quà sự kiện, chứa nhiều phần thưởng. |
| 3361 | Túi Quà Dân Tộc | Túi quà sự kiện, chứa nhiều phần thưởng. |
| 3385 | Túi Quà Lao Động Vinh Quang | Túi Quà được đổi từ điểm thưởng sự kiện Lễ Lao Động. Bên trong là các thần khí vòng 3 và vòng 4. Nếu may mắn có thể nhận được thần khí vòng 5 |
| 3403 | Túi Quà Đón Hè | Hè đến rồi, hãy cùng mở túi quà và nhận những phần quà mang lại sự sảng khoái cho bạn khi tham gia thế giới Vua Pháp Thuật nhé. |
| 3409 | Hộp Trải Nghiệm Kỳ Lân | Chứa Kỳ Lân (3 Ngày) |
| 3426 | Túi Quà Viễn Cổ Thần Binh Cổ Tích | Nhấp đôi để chọn nhận 1 trang bị phòng ngự trác việt |
| 3490 | Túi Quà Thần Khí Kinh Điển | Nhấp đôi để mở chọn ngẫu nhiên 1 thần khí chính vòng 5 - 7 |
| 3567 | Túi Quà Khoáng Thế Kỳ Tài | Nhân tài ngàn năm có 1 |
| 3570 | Túi Quà Viễn Cổ Thần Binh(Trợ Thủ Trác Việt) | Chứa 1 trợ thủ trác việt theo nghề |
| 3573 | Túi Quà Lễ Tạ Ơn Thần Bí | Chỉ cần online vào thời gian sự kiện, người chơi sẽ nhận được Túi Quà Thần Bí! |
| 3585 | Túi Quà Quán Quân | Túi quà nhận được sau khi giết hạ Xà Thần Hydra. Bên trong có nhiều phần quà hấp dẫn |
| 3586 | Túi Quà Á Quân | Túi quà nhận được sau khi giết hạ Xà Thần Hydra. Bên trong có nhiều phần quà hấp dẫn |
| 3587 | Túi Quà Dũng Sĩ | Túi quà nhận được sau khi giết hạ Xà Thần Hydra. Bên trong có nhiều phần quà hấp dẫn |
| 3617 | Túi Quà Thần Tài | Khi mở ra sẽ nhận được phần thưởng bên trong và có cơ hội nhận được thêm 1 Túi Quà Thần Tài |
| 3618 | Túi Quà Chiêu Tài Tiến Bảo | Ẩn chứa nhiều tài sản |
| 3625 | Túi Quà Cát Tinh Cao Chiếu | Cát nhân thiên tướng |
| 3651 | Túi Quà Sắc Nước Hương Trời | Túi quà dành cho các mỹ nhân Đại Lục Vô Ưu |
| 3652 | Túi Quà Tuyệt Thế Giai Nhân | Túi quà dành cho các mỹ nhân Đại Lục Vô Ưu |
| 3653 | Túi Quà Trầm Ngư Lạc Nhạn | Túi quà dành cho các mỹ nhân Đại Lục Vô Ưu |
| 3719 | Túi Quà Mệnh Hồn Cao Cấp | Nhấp đôi sử dụng để nhận Mệnh Hồn tím Nếu may mắn sẽ nhận được Mệnh Hồn cam |
| 3730 | Túi Quà Đá Kháng Thường | Ngẫu nhiên nhận 1 Đá Kháng Thường |
| 3737 | Túi Quà Đường Ngôn Mật Ngọt | Túi quà chứa nhiều vật phẩm giá trị |
| 3738 | Túi Quà Hoạn Nạn Có Nhau | Túi quà chứa nhiều vật phẩm giá trị |
| 3739 | Túi Quà Tỉ Dực Song Phi | Túi quà chứa nhiều vật phẩm giá trị |
| 3756 | Túi Quà Đền Đáp Chân Tình. | Chứa nhiều vật phẩm giá trị |
| 3803 | Túi Quà Bách Kha Tranh Lưu | Túi quà chứa nhiều vật phẩm giá trị |
| 3864 | Túi Quà Ngày Hè | Vật phẩm đổi từ điểm sự kiện Mùa Hè, có cơ hội nhận 1 thần khí vòng 5 theo nghề. |
| 3939 | Túi Quà Hoa Triều Nguyệt Tịch | Túi quà chứa nhiều vật phẩm thú vị |
| 3940 | Túi Quà Minh Nguyệt Thanh Phong | Túi quà chứa nhiều vật phẩm thú vị |
| 3941 | Túi Quà Hạo Nguyệt Thiên Lý | Túi quà chứa nhiều vật phẩm thú vị |
| 3956 | Túi Quà Thông Qua Vĩnh Dạ Cảng | Túi quà nhận được sau khi vượt qua thử thách ở Vĩnh Dạ Cảng. Bên trong túi quà có nhiều kỳ trân dị bảo |
| 3963 | Túi Quà Mệnh Hồn Cao Cấp (Cấp 7) | Mở nhận ngẫu nhiên 1 Mệnh Hồn Cam cấp 7 |
| 3964 | Túi Quà Mệnh Hồn Cao Cấp (Cấp 8) | Mở nhận ngẫu nhiên 1 Mệnh Hồn Cam cấp 8 |
| 3965 | Túi Quà Mệnh Hồn Cao Cấp (Cấp 9) | Mở nhận ngẫu nhiên 1 Mệnh Hồn Cam cấp 9 |
| 3966 | Túi Quà Mệnh Hồn Cao Cấp (Cấp 10) | Mở nhận ngẫu nhiên 1 Mệnh Hồn Cam cấp 10 |
| 3990 | Túi Quà Thẻ Bài Tinh Linh | Mở nhận ngẫu nhiên 1 Thẻ Bài Tinh Linh |
| 4062 | Túi Quà Phong Diệp Tự Hỏa | Túi quà chứa nhiều vật phẩm quý báu |
| 4063 | Túi Quà Đan Quế Phiêu Hương | Túi quà chứa nhiều vật phẩm quý báu |
| 4064 | Túi Quà Kim Phong Ngọc Lộ | Túi quà chứa nhiều vật phẩm quý báu |
| 4078 | Túi Quà Trích Thủy Chi Ân | Túi quà chứa nhiều vật phẩm quý báu |
| 4079 | Túi Quà Uống Nước Nhớ Nguồn | Túi quà chứa nhiều vật phẩm quý báu |
| 4080 | Túi Quà Đền Đáp Công Ơn | Túi quà chứa nhiều vật phẩm quý báu |
| 4084 | Túi Quà Tranh Bá Thú Cưỡi | Mở nhận các loại Thú Cưỡi cho sự kiện Tranh Bá |
| 4135 | Túi Quà Báo Danh Ngày 1 | Hoàn thành báo danh sẽ nhận được phần thưởng |
| 4136 | Túi Quà Báo Danh Ngày 3 | Hoàn thành báo danh sẽ nhận được phần thưởng |
| 4137 | Túi Quà Báo Danh Ngày 5 | Hoàn thành báo danh sẽ nhận được phần thưởng |
| 4138 | Túi Quà Báo Danh Ngày 7 | Hoàn thành báo danh sẽ nhận được phần thưởng |
| 4157 | Túi Quà Nhất Thất Sinh Xuân | Túi quà chứa nhiều vật phẩm quý báu |
| 4158 | Túi Quà Lá Ngọc Cành Vàng | Túi quà chứa nhiều vật phẩm quý báu |
| 4159 | Túi Quà Hương Thơm Ngào Ngạt | Túi quà chứa nhiều vật phẩm quý báu |
| 4163 | Túi Quà Côn Ngọc Thu Sương | Túi quà chứa nhiều vật phẩm quý báu |
| 4164 | Túi Quà Hỗn Kim Bách Ngọc | Túi quà chứa nhiều vật phẩm quý báu |
| 4165 | Túi Quà Hương Thoảng Bóng Thưa | Túi quà chứa nhiều vật phẩm quý báu |
| 4167 | Túi Quà Điểm Thưởng Giác Đấu 1 Sao | Túi quà nhận được sau khi tham gia sự kiện Vô Ưu Viễn Chinh. Mở nhận được lượng lớn điểm Anh Linh |
| 4168 | Túi Quà Điểm Thưởng Giác Đấu 2 Sao | Túi quà nhận được sau khi tham gia sự kiện Vô Ưu Viễn Chinh. Mở nhận được lượng lớn điểm Anh Linh |
| 4169 | Túi Quà Điểm Thưởng Giác Đấu 3 Sao | Túi quà nhận được sau khi tham gia sự kiện Vô Ưu Viễn Chinh. Mở nhận được lượng lớn điểm Anh Linh |
| 4170 | Túi Quà Điểm Thưởng Giác Đấu 4 Sao | Túi quà nhận được sau khi tham gia sự kiện Vô Ưu Viễn Chinh. Mở nhận được lượng lớn điểm Anh Linh |
| 4171 | Túi Quà Điểm Thưởng Giác Đấu 5 Sao | Túi quà nhận được sau khi tham gia sự kiện Vô Ưu Viễn Chinh. Mở nhận được lượng lớn điểm Anh Linh |
| 4182 | Túi Lễ Tình Nhân | Túi quà dành cho các cặp tình nhân |
| 4577 | Túi Quà Xuân Sắc Viên Mãn | Túi quà chứa nhiều vật phẩm quý báu |
| 4578 | Túi Quà Chiếc Lá Mùa Thu | Túi quà chứa nhiều vật phẩm quý báu |
| 4579 | Túi Quà Tuyết Triệu Phong Niên | Túi quà chứa nhiều vật phẩm quý báu |
| 4593 | Túi Quà Dẫn Đầu Xu Thế | Túi quà chứa nhiều vật phẩm quý báu |
| 4594 | Túi Quà Minh Thần | Túi quà chứa nhiều vật phẩm quý báu |
| 4602 | Túi Quà Thần Khí Kinh Điển (Vòng 7) | Mở nhận 1 Thần Khí Chính vòng 7 theo nghề |
| 4615 | Túi Quà Chiến Thắng Ảo Cảnh | Người chơi đạt từ hạng 4 - 10 khi đến tầng 20 sẽ nhận được túi quà này |
| 4616 | Túi Quà Tham Gia Ảo Cảnh | Người chơi đạt đến tầng 20 không nằm trong BXH 10 người thì sẽ nhận được túi quà này. |
| 4625 | Túi Quà Song Tiết | Túi quà chứa nhiều vật phẩm quý báu |
| 4633 | Túi Quà Quất Ngựa Truy Phong | Túi quà chứa nhiều vật phẩm quý báu |
| 4642 | Túi Quà Mảnh Vỡ Tinh Cung | Túi quà thần kỳ chứa đựng mảnh vỡ của 12 tinh cung. Sau khi mở có thể chọn tùy ý 1 loại mảnh vỡ tinh cung, số lượng là 1000 |
| 4664 | Túi Quà Vật Đổi Sao Dời | Túi quà chứa nhiều vật phẩm quý báu |
| 4665 | Túi Quà Xuất Thủy Phù Dung | Túi quà chứa nhiều vật phẩm quý báu |
| 4669 | Túi Quà Mệnh Hồn Hủy Diệt | Túi quà chứa các loại mệnh hồn cam quý hiếm giúp tăng sát thương vật lý. |
| 4671 | Túi Quà Mệnh Hồn Thẩm Phán | Túi quà chứa các loại mệnh hồn cam quý hiếm giúp tăng sát thương ma pháp. |
| 4672 | Túi Quà Mệnh Hồn Kinh Điển | Túi quà chứa các loại mệnh hồn cam quý hiếm. Chọn 1 bất kỳ |
| 4698 | Túi Quà Học Nghề Kỳ Thạch (1 Sao) | Túi quà nhận trong sự kiện Quảng Trường Kỳ Thạch. |
| 4699 | Túi Quà Học Nghề Kỳ Thạch (2 Sao) | Túi quà nhận trong sự kiện Quảng Trường Kỳ Thạch. |
| 4700 | Túi Quà Học Nghề Kỳ Thạch (3 Sao) | Túi quà nhận trong sự kiện Quảng Trường Kỳ Thạch. |
| 4701 | Túi Quà Học Nghề Kỳ Thạch (4 Sao) | Túi quà nhận trong sự kiện Quảng Trường Kỳ Thạch. |
| 4702 | Túi Quà Học Nghề Kỳ Thạch (5 Sao) | Túi quà nhận trong sự kiện Quảng Trường Kỳ Thạch. |
| 4703 | Túi Quà Học Nghề Kỳ Thạch (6 Sao) | Túi quà nhận trong sự kiện Quảng Trường Kỳ Thạch. |
| 4704 | Túi Quà Học Nghề Kỳ Thạch (7 Sao) | Túi quà nhận trong sự kiện Quảng Trường Kỳ Thạch. |
| 4705 | Túi Quà Nhân Tài Kỳ Thạch | Khi đạt điểm đến mốc Nhân Tài trong Quảng Trường Kỳ Thạch sẽ nhận được túi quà này |
| 4706 | Túi Quà Bậc Thầy Kỳ Thạch | Khi đạt điểm đến mốc Bậc Thầy trong Quảng Trường Kỳ Thạch sẽ nhận được túi quà này |
| 4707 | Túi Quà Đại Thần Kỳ Thạch | Khi đạt điểm đến mốc Đại Thần trong Quảng Trường Kỳ Thạch sẽ nhận được túi quà này |
| 4708 | Bảo Rương Thần Kỳ | Bảo rương nhận được trong Quảng Trường Kỳ Thạch |
| 4717 | Túi Quà Sắc Xuân Tươi Đẹp | Túi quà chứa nhiều vật phẩm quý báu |
| 4720 | Túi Quà Mệnh Hồn Kinh Điển Mới | Chứa mệnh hồn cam quý báu. Bên trong chứa các loại mệnh hồn như kháng xuyên, phản kích, tăng sát thương ma pháp và vật lý. Được chọn 1 trong số này. |
| 4721 | Túi Quà Tinh Quang Tươi Sáng | Túi quà chứa nhiều vật phẩm quý báu |
| 4722 | Túi Quà Kim Xà Cuồng Vũ | Túi quà chứa nhiều vật phẩm quý báu |
| 4723 | Túi Quà Sáng Thế Chi Phá | Túi quà chứa nhiều vật phẩm quý báu |
| 4725 | Túi Quà Thủ Sát (1-1) | Lần đầu vượt qua được Vùng Đất Rèn Luyện 1-1 sẽ nhận được túi quà này. |
| 4726 | Túi Quà Thủ Sát (1-2) | Lần đầu vượt qua được Vùng Đất Rèn Luyện 1-2 sẽ nhận được túi quà này. |
| 4727 | Túi Quà Thủ Sát (1-3) | Lần đầu vượt qua được Vùng Đất Rèn Luyện 1-3 sẽ nhận được túi quà này. |
| 4728 | Túi Quà Thủ Sát (1-4) | Lần đầu vượt qua được Vùng Đất Rèn Luyện 1-4 sẽ nhận được túi quà này. |
| 4729 | Túi Quà Thủ Sát (1-5) | Lần đầu vượt qua được Vùng Đất Rèn Luyện 1-5 sẽ nhận được túi quà này. |
| 4730 | Túi Quà Chu Thường (1-1) | Tham gi Vùng Đất Rèn Luyện mỗi tuần cao nhất 1-1 tiếng sẽ nhận được quá này |
| 4731 | Túi Quà Chu Thường (1-2) | Tham gi Vùng Đất Rèn Luyện mỗi tuần cao nhất 1-2 tiếng sẽ nhận được quá này |
| 4732 | Túi Quà Chu Thường (1-3) | Tham gi Vùng Đất Rèn Luyện mỗi tuần cao nhất 1-3 tiếng sẽ nhận được quá này |
| 4733 | Túi Quà Chu Thường (1-4) | Tham gi Vùng Đất Rèn Luyện mỗi tuần cao nhất 1-4 tiếng sẽ nhận được quá này |
| 4734 | Túi Quà Chu Thường (1-5) | Tham gi Vùng Đất Rèn Luyện mỗi tuần cao nhất 1-5 tiếng sẽ nhận được quá này |
| 4748 | Túi Quà Hạ Nhật Viêm Viêm | Túi quà chứa nhiều vật phẩm quý báu |
| 4749 | Túi Quà Xuân Phong Hạ Vũ | Túi quà chứa nhiều vật phẩm quý báu |
| 4750 | Túi Quà Đá Kháng Hoàn Mỹ | Túi quà chứa nhiều vật phẩm quý báu |
| 4751 | Túi Quà Chiến Ca Khải Hoàn | Túi quà chứa nhiều vật phẩm quý báu |
| 4752 | Túi Quà Mạt Binh Lịch Mã | Túi quà chứa nhiều vật phẩm quý báu |
| 4782 | Túi Quà Thâm Minh Đại Nghĩa | Túi quà chứa nhiều vật phẩm quý báu |
| 4783 | Túi Quà Ân Cần Chỉ Dạy | Túi quà chứa nhiều vật phẩm quý báu |
| 4784 | Túi Quà Vĩ Ngạn Như Sơn | Túi quà chứa nhiều vật phẩm quý báu |
| 4789 | Túi Quà Độc Hưởng Người Chơi Cũ | Túi quà chứa nhiều vật phẩm quý báu |
| 4790 | Túi Quà Chí Tôn Người Chơi Cũ | Túi quà chứa nhiều vật phẩm quý báu |
| 4791 | Túi Quà Lục Thụ Thành Âm | Túi quà chứa nhiều vật phẩm quý báu |
| 4803 | Túi Quà Hồng Liên Bôn Lôi | Khi mở sẽ nhận được thú cưỡi Hồng Liên Bôn Lôi |
| 4804 | Túi Quà Hàn Sương Thiểm Điện | Khi mở sẽ nhận được thú cưỡi Hàn Sương Thiểm Điện |
| 4805 | Túi Quà Viễn Cổ Chiến Hùng | Khi mở sẽ nhận được thú cưỡi Viễn Cổ Chiến Hùng |
| 4807 | Túi Quà Vận Động Trường Cấp Sao (Vòng 1) | Túi quà dành tặng trong sự kiện Vận Động Trường, số vòng tham gia càng nhiều thì phần thưởng nhận được càng giá trị |
| 4808 | Túi Quà Vận Động Trường Cấp Sao (Vòng 2) | Túi quà dành tặng trong sự kiện Vận Động Trường, số vòng tham gia càng nhiều thì phần thưởng nhận được càng giá trị |
| 4809 | Túi Quà Vận Động Trường Cấp Sao (Vòng 3) | Túi quà dành tặng trong sự kiện Vận Động Trường, số vòng tham gia càng nhiều thì phần thưởng nhận được càng giá trị |
| 4810 | Túi Quà Vận Động Trường Cấp Sao (Vòng 4) | Túi quà dành tặng trong sự kiện Vận Động Trường, số vòng tham gia càng nhiều thì phần thưởng nhận được càng giá trị |
| 4828 | Túi Quà Tiêu Khiển Ngày Hè | Khi mở sẽ ngẫu nhiên nhận 1 loại thức ăn ngon |
| 4837 | Bảo Rương Thần Bí | Bảo rương chứa nhiều kỳ trân dị bảo |
| 4838 | Túi Quà Năng Lượng Tự Nhiên | Chứa 50 điểm Năng Lượng Tự Nhiên |
| 4839 | Túi Quà Kinh Nghiệm Mệnh Hồn | Chứa 100 exp mệnh hồn |
| 4857 | Túi Quà EXP Mệnh Hồn Cao Cấp | Chứa 15000 exp Mệnh Hồn |
| 4873 | Túi Quà Thần Khí Phụ Cao Cấp | Mở chọn nhận 1 thần khí phụ xanh lam |
| 4875 | Túi Quà Tham Gia | Túi quà nhận được từ sự kiện Đố Vui Có Thưởng. Bên trong có Ấn Chương Thủ Hộ (cấp 80 mới có thể nhận) và nhiều vật phẩm quý |
| 4878 | Túi Quà Tân Thần Khí Kinh Điểm | Ngẫu nhiên nhận 1 thần khí chính vòng 6 - 7 |
| 4883 | Túi Quà Đại Tiệc Sinh Nhật | Túi quà nhận được khi tham gia Báo Danh đúng vào ngày sự kiện. Cấp độ VIP càng cao thì quà nhận được càng nhiều |
| 4884 | Túi Quà EXP Mệnh Hồn Trung Cấp | Chứa 1000 điểm kinh nghiệm mệnh hồn |
| 4885 | Túi Quà Năng Lượng Tự Nhiên Trung Cấp | Chứa 500 điểm năng lượng tự nhiên |
| 4887 | Túi Doraemon | Mở chọn nhận 1 loại bảo vật bên trong |
| 4901 | Túi Quà Thời Trang Kỷ Niệm | Mở nhận Thời Trang Kỷ Niệm |
| 4905 | Túi Quà Thần Khí Phụ Trắng | Mở nhận 1 Thần Khí Phụ Trắng |
| 4906 | Túi Quà Thần Khí Phụ Lục | Mở nhận 1 Thần Khí Phụ Lục |
| 4907 | Túi Quà Thần Khí Phụ Lam | Mở nhận 1 Thần Khí Phụ Lam |
| 4934 | Túi Quà Hành Lang Vô Tận(☆) | Dựa vào tiến độ giải ấn trong Hành Lang Vô Tận mà nhận thưởng |
| 4935 | Túi Quà Hành Lang Vô Tận(☆☆) | Dựa vào tiến độ giải ấn trong Hành Lang Vô Tận mà nhận thưởng |
| 4936 | Túi Quà Hành Lang Vô Tận(☆☆☆) | Dựa vào tiến độ giải ấn trong Hành Lang Vô Tận mà nhận thưởng |
| 4937 | Túi Quà Hành Lang Vô Tận(☆☆☆☆) | Dựa vào tiến độ giải ấn trong Hành Lang Vô Tận mà nhận thưởng |
| 4938 | Túi Quà Hành Lang Vô Tận(☆☆☆☆☆) | Dựa vào tiến độ giải ấn trong Hành Lang Vô Tận mà nhận thưởng |
| 4966 | Túi Quà Tri Kỷ Độc Hưởng | Túi quà chứa nhiều vật phẩm quý |
| 4967 | Túi Quà Tri Kỷ Chí Tôn | Túi quà chứa nhiều vật phẩm quý |
| 4978 | Túi Quà Thập Nhị | Túi quà chứa nhiều vật phẩm quý |
| 4980 | Túi Quà Đặc Quyền Siêu Cấp | Túi quà chứa nhiều vật phẩm quý |
| 4988 | Túi Quà Mệnh Hồn Cao Cấp. | Nhấp đôi mở nhận Mệnh hồn tím, co1 cơ hội nhận Mệnh hồn cam cao cấp! |
| 5108 | Túi Quà Hạng 1 Tiêu Trừ | Top 1 sự kiện Tiêu Trừ Khoái Lạc sẽ nhận được túi này |
| 5109 | Túi Quà Hạng 2 Tiêu Trừ | Top 2 sự kiện Tiêu Trừ Khoái Lạc ẽ nhận được túi này |
| 5110 | Túi Quà Hạng 3 Tiêu Trừ | Top 3 sự kiện Tiêu Trừ Khoái Lạc ẽ nhận được túi này |
| 5111 | Túi Quà Hạng 4 Tiêu Trừ | Top 4 sự kiện Tiêu Trừ Khoái Lạc ẽ nhận được túi này |
| 5112 | Túi Quà Hạng 5 Tiêu Trừ | Top 5 sự kiện Tiêu Trừ Khoái Lạc ẽ nhận được túi này |
| 5113 | Túi Quà Tham Gia Tiêu Trừ | Đạt 20 điểm sự kiệnTiêu Trừ Khoái Lạc ẽ nhận được túi này |
| 5114 | Túi Quà Kinh Nghiệm Ấn Chương | Nhấp đôi nhận 125 điểm exp Thánh Giả |
| 5132 | Túi Quà Phù Văn Sinh Mệnh Tím | Mở nhận 1 Phù Văn Sinh Mệnh Tím |
| 5133 | Túi Quà Phù Văn Công Vật Lý Tím | Mở nhận 1 Phù Văn Công Vật Lý Tím |
| 5134 | Túi Quà Phù Văn Công Ma Pháp Tím | Mở nhận 1 Phù Văn Công Ma Pháp Tím |
| 5135 | Túi Quà Phù Văn Phòng Vật Lý Tím | Mở nhận 1 Phù Văn Phòng Vật Lý Tím |
| 5136 | Túi Quà Phù Văn Phòng Ma Pháp Tím | Mở nhận 1 Phù Văn Phòng Ma Pháp Tím |
| 5137 | Túi Quà Phù Văn Tốc Độ Tím | Mở nhận 1 Phù Văn Tốc Độ Tím |
| 5138 | Túi Quà Phù Văn Chính Xác Tím | Mở nhận 1 Phù Văn Chính Xác Tím |
| 5139 | Túi Quà Phù Văn Né Tránh Tím | Mở nhận 1 Phù Văn Né Tránh Tím |
| 5140 | Túi Quà Phù Văn Bạo Kích Tím | Mở nhận 1 Phù Văn Bạo Kích Tím |
| 5141 | Túi Quà Phù Văn Kháng Bạo Tím | Mở nhận 1 Phù Văn Kháng Bạo Tím |
| 5142 | Túi Quà Phù Văn Debuff Chính Xác Tím | Mở nhận 1 Phù Văn Debuff Chính Xác Tím |
| 5143 | Túi Quà Phù Văn Kháng Debuff Tím | Mở nhận 1 Phù Văn Kháng Debuff Tím |
| 5144 | Túi Quà Phù Văn Miễn Tử Tím | Mở nhận 1 Phù Văn Miễn Tử Tím |
| 5145 | Túi Quà Phù Văn Sinh Mệnh Tím (Pet) | Mở nhận 1 Phù Văn Sinh Mệnh Tím (Pet) |
| 5146 | Túi Quà Phù Văn Công Vật Lý Tím (Pet) | Mở nhận 1 Phù Văn Công Vật Lý Tím (Pet) |
| 5147 | Túi Quà Phù Văn Công Ma Pháp Tím (Pet) | Mở nhận 1 Phù Văn Công Ma Pháp Tím (Pet) |
| 5148 | Túi Quà Phù Văn Phòng Vật Lý Tím (Pet) | Mở nhận 1 Phù Văn Phòng Vật Lý Tím (Pet) |
| 5149 | Túi Quà Phù Văn Phòng Ma Pháp Tím (Pet) | Mở nhận 1 Phù Văn Phòng Ma Pháp Tím (Pet) |
| 5150 | Túi Quà Phù Văn Tốc Độ Tím (Pet) | Mở nhận 1 Phù Văn Tốc Độ Tím (Pet) |
| 5151 | Túi Quà Phù Văn Chính Xác Tím (Pet) | Mở nhận 1 Phù Văn Chính Xác Tím (Pet) |
| 5152 | Túi Quà Phù Văn Né Tránh Tím (Pet) | Mở nhận 1 Phù Văn Né Tránh Tím (Pet) |
| 5153 | Túi Quà Phù Văn Bạo Kích Tím (Pet) | Mở nhận 1 Phù Văn Bạo Kích Tím (Pet) |
| 5154 | Túi Quà Phù Văn Kháng Bạo Tím (Pet) | Mở nhận 1 Phù Văn Kháng Bạo Tím (Pet) |
| 5155 | Túi Quà Phù Văn Debuff Chính Xác Tím (Pet) | Mở nhận 1 Phù Văn Debuff Chính Xác Tím (Pet) |
| 5156 | Túi Quà Phù Văn Kháng Debuff Tím (Pet) | Mở nhận 1 Phù Văn Kháng Debuff Tím (Pet) |
| 5157 | Túi Quà Phù Văn Miễn Tử Tím (Pet) | Mở nhận 1 Phù Văn Miễn Tử Tím (Pet) |
| 5158 | Túi Quà Phù Văn Sinh Mệnh Cam | Mở nhận 1 Phù Văn Sinh Mệnh Cam |
| 5159 | Túi Quà Phù Văn Công Vật Lý Cam | Mở nhận 1 Phù Văn Công Vật Lý Cam |
| 5160 | Túi Quà Phù Văn Công Ma Pháp Cam | Mở nhận 1 Phù Văn Công Ma Pháp Cam |
| 5161 | Túi Quà Phù Văn Phòng Vật Lý Cam | Mở nhận 1 Phù Văn Phòng Vật Lý Cam |
| 5162 | Túi Quà Phù Văn Phòng Ma Pháp Cam | Mở nhận 1 Phù Văn Phòng Ma Pháp Cam |
| 5163 | Túi Quà Phù Văn Tốc Độ Cam | Mở nhận 1 Phù Văn Tốc Độ Cam |
| 5164 | Túi Quà Phù Văn Chính Xác Cam | Mở nhận 1 Phù Văn Chính Xác Cam |
| 5165 | Túi Quà Phù Văn Né Tránh Cam | Mở nhận 1 Phù Văn Né Tránh Cam |
| 5166 | Túi Quà Phù Văn Bạo Kích Cam | Mở nhận 1 Phù Văn Bạo Kích Cam |
| 5167 | Túi Quà Phù Văn Kháng Bạo Cam | Mở nhận 1 Phù Văn Kháng Bạo Cam |
| 5168 | Túi Quà Phù Văn Debuff Chính Xác Cam | Mở nhận 1 Phù Văn Debuff Chính Xác Cam |
| 5169 | Túi Quà Phù Văn Kháng Debuff Cam | Mở nhận 1 Phù Văn Kháng Debuff Cam |
| 5170 | Túi Quà Phù Văn Miễn Tử Cam | Mở nhận 1 Phù Văn Miễn Tử Cam |
| 5171 | Túi Quà Phù Văn Sinh Mệnh Cam (Pet) | Mở nhận 1 Phù Văn Sinh Mệnh Cam (Pet) |
| 5172 | Túi Quà Phù Văn Công Vật Lý Cam (Pet) | Mở nhận 1 Phù Văn Công Vật Lý Cam (Pet) |
| 5173 | Túi Quà Phù Văn Công Ma Pháp Cam (Pet) | Mở nhận 1 Phù Văn Công Ma Pháp Cam (Pet) |
| 5174 | Túi Quà Phù Văn Phòng Vật Lý Cam (Pet) | Mở nhận 1 Phù Văn Phòng Vật Lý Cam (Pet) |
| 5175 | Túi Quà Phù Văn Phòng Ma Pháp Cam (Pet) | Mở nhận 1 Phù Văn Phòng Ma Pháp Cam (Pet) |
| 5176 | Túi Quà Phù Văn Tốc Độ Cam (Pet) | Mở nhận 1 Phù Văn Tốc Độ Cam (Pet) |
| 5177 | Túi Quà Phù Văn Chính Xác Cam (Pet) | Mở nhận 1 Phù Văn Chính Xác Cam (Pet) |
| 5178 | Túi Quà Phù Văn Né Tránh Cam (Pet) | Mở nhận 1 Phù Văn Né Tránh Cam (Pet) |
| 5179 | Túi Quà Phù Văn Bạo Kích Cam (Pet) | Mở nhận 1 Phù Văn Bạo Kích Cam (Pet) |
| 5180 | Túi Quà Phù Văn Kháng Bạo Cam (Pet) | Mở nhận 1 Phù Văn Kháng Bạo Cam (Pet) |
| 5181 | Túi Quà Phù Văn Debuff Chính Xác Cam (Pet) | Mở nhận 1 Phù Văn Debuff Chính Xác Cam (Pet) |
| 5182 | Túi Quà Phù Văn Kháng Debuff Cam (Pet) | Mở nhận 1 Phù Văn Kháng Debuff Cam (Pet) |
| 5183 | Túi Quà Phù Văn Miễn Tử Cam (Pet) | Mở nhận 1 Phù Văn Miễn Tử Cam (Pet) |
| 5184 | Túi Quà Phù Văn Xuyên PN Tím | Mở nhận 1 Phù Văn Xuyên PN Tím |
| 5185 | Túi Quà Phù Văn Kháng Xuyên Tím | Mở nhận 1 Phù Văn Kháng Xuyên Tím |
| 5186 | Túi Quà Phù Văn Tăng Sát Thương VL Tím | Mở nhận 1 Phù Văn Tăng Sát Thương VL Tím |
| 5187 | Túi Quà Phù Văn Giảm STVL Tím | Mở nhận 1 Phù Văn Giảm STVL Tím |
| 5188 | Túi Quà Phù Văn Tăng STMP Tím | Mở nhận 1 Phù Văn Tăng STMP Tím |
| 5189 | Túi Quà Phù Văn Giảm Sát Thương MP Tím | Mở nhận 1 Phù Văn Giảm Sát Thương MP Tím |
| 5190 | Túi Quà Phù Văn Xuyên PN Tím (Pet) | Mở nhận 1 Phù Văn Xuyên PN Tím (Pet) |
| 5191 | Túi Quà Phù Văn Kháng Xuyên Tím (Pet) | Mở nhận 1 Phù Văn Kháng Xuyên Tím (Pet) |
| 5192 | Túi Quà Phù Văn Tăng Sát Thương VL Tím (Pet) | Mở nhận 1 Phù Văn Tăng Sát Thương VL Tím (Pet) |
| 5193 | Túi Quà Phù Văn Giảm STVL Tím (Pet) | Mở nhận 1 Phù Văn Giảm STVL Tím (Pet) |
| 5194 | Túi Quà Phù Văn Tăng STMP Tím (Pet) | Mở nhận 1 Phù Văn Tăng STMP Tím (Pet) |
| 5195 | Túi Quà Phù Văn Giảm Sát Thương MP Tím (Pet) | Mở nhận 1 Phù Văn Giảm Sát Thương MP Tím (Pet) |
| 5196 | Túi Quà Phù Văn Xuyên PN Cam | Mở nhận 1 Phù Văn Xuyên PN Cam |
| 5197 | Túi Quà Phù Văn Kháng Xuyên Cam | Mở nhận 1 Phù Văn Kháng Xuyên Cam |
| 5198 | Túi Quà Phù Văn Tăng Sát Thương VL Cam | Mở nhận 1 Phù Văn Tăng Sát Thương VL Cam |
| 5199 | Túi Quà Phù Văn Giảm STVL Cam | Mở nhận 1 Phù Văn Giảm STVL Cam |
| 5200 | Túi Quà Phù Văn Tăng STMP Cam | Mở nhận 1 Phù Văn Tăng STMP Cam |
| 5201 | Túi Quà Phù Văn Giảm Sát Thương MP Cam | Mở nhận 1 Phù Văn Giảm Sát Thương MP Cam |
| 5202 | Túi Quà Phù Văn Xuyên PN Cam (Pet) | Mở nhận 1 Phù Văn Xuyên PN Cam (Pet) |
| 5203 | Túi Quà Phù Văn Kháng Xuyên Cam (Pet) | Mở nhận 1 Phù Văn Kháng Xuyên Cam (Pet) |
| 5204 | Túi Quà Phù Văn Tăng Sát Thương VL Cam (Pet) | Mở nhận 1 Phù Văn Tăng Sát Thương VL Cam (Pet) |
| 5205 | Túi Quà Phù Văn Giảm STVL Cam (Pet) | Mở nhận 1 Phù Văn Giảm STVL Cam (Pet) |
| 5206 | Túi Quà Phù Văn Tăng STMP Cam (Pet) | Mở nhận 1 Phù Văn Tăng STMP Cam (Pet) |
| 5207 | Túi Quà Phù Văn Giảm Sát Thương MP Cam (Pet) | Mở nhận 1 Phù Văn Giảm Sát Thương MP Cam (Pet) |
| 5208 | Lễ Hộp Bí Ngân | Mở nhận lượng lớn bí ngân, tối đa 1000 ~~ |
| 5209 | Bảo Rương Phù Văn Tím | Mở nhận ngẫu nhiên 1 phù văn tím cấp 1 (trừ loại XPN. Kháng xuyên, Tăng & Giảm sát thương VL, Tăng & Giảm sát thương MP) |
| 5210 | Bảo Rương Phù Văn Cam | Mở nhận ngẫu nhiên 1 phù văn cam cấp 1 (trừ loại XPN. Kháng xuyên, Tăng & Giảm sát thương VL, Tăng & Giảm sát thương MP |
| 5211 | Bảo Rương Phù Văn Hủy Diệt Tím | Mở chọn nhận 1 phù văn Xuyên phòng ngự hoặc Kháng xuyên tím cấp 1 |
| 5212 | Bảo Rương Phù Văn Hy Hữu Tím | Mở chọn nhận 1 phù văn Tăng & Giảm sát thương VL, Tăng & Giảm sát thương MP tím cấp 1 |
| 5213 | Bảo Rương Phù Văn Hủy Diệt Cam | Mở chọn nhận 1 phù văn Xuyên phòng ngự hoặc Kháng xuyên cam cấp 1 |
| 5214 | Bảo Rương Phù Văn Hy Hữu Cam | Mở chọn nhận 1 phù văn Tăng & Giảm sát thương VL, Tăng & Giảm sát thương MP cam cấp 1 |
| 5238 | Túi Bí Ngân (20) | Mở nhận 20 Bí Ngân |
| 5239 | Túi Bí Ngân (50) | Mở nhận 50 Bí Ngân |
| 5240 | Túi Bí Ngân (100) | Mở nhận 100 Bí Ngân |
| 5241 | Túi Bí Ngân (200) | Mở nhận 200 Bí Ngân |
| 5242 | Túi Bí Ngân (500) | Mở nhận 500 Bí Ngân |
| 5243 | Túi Bí Ngân (1000) | Mở nhận 1000 Bí Ngân |
| 5256 | Bảo Rương Hắc Diệu Thạch | Mở nhận 5 Hắc Diệu Thạch! (Xem số lượng trong bảng Hắc Thạch Trận) |
| 5262 | Lễ Hộp Hắc Diệu Thạch | Mở nhận 1 lượng lớn Hắc Diệu Thạch. Tối đa nhận được 300 |
| 5275 | Túi Quà EXP Ấn Chương Cao Cấp | Vật phẩm đặc biệt của quân đoàn Đông Huyền, nhấp đôi nhận 2000 điểm kinh nghiệm Ấn Chương |
| 5276 | Túi Hành Lang Vô Tận Hàng Ngày (★★) | Nhận hàng ngày theo lộ trình giải phong ấn Hành Lanh Vô Tận |
| 5277 | Túi Hành Lang Vô Tận Hàng Ngày (★★★) | Nhận hàng ngày theo lộ trình giải phong ấn Hành Lanh Vô Tận |
| 5278 | Túi Hành Lang Vô Tận Hàng Ngày (★★★★) | Nhận hàng ngày theo lộ trình giải phong ấn Hành Lanh Vô Tận |
| 5280 | Bảo Rương Tự Chọn Phù Văn Cam | Tự chọn nhận 1 trong những Phù Văn Cam Cấp 1 ( Trừ XPN, Kháng Xuyên, Tăng & Giảm ST VL Cuối, Tăng & Giảm ST MP Cuối) |
| 5288 | Túi Hắc Diệu Thạch Tinh Mỹ | Mở nhận 500 Hắc Diệu Thạch! (Xem số lượng trong phần Hắc Diệu Thạch Trận) |
| 5289 | Túi Hắc Diệu Thạch Xa Hoa | Mở nhận 800 Hắc Diệu Thạch! (Xem số lượng trong phần Hắc Diệu Thạch Trận) |
| 5290 | Quà Quán Quân Thám Hiểm Bí Cảnh | Hạng 1 điểm thưởng Thám Hiểm Bí Cảnh mới nhận được túi quà này. |
| 5291 | Quà Hạng 2 Thám Hiểm Bí Cảnh | Hạng 2 điểm thưởng Thám Hiểm Bí Cảnh mới nhận được túi quà này. |
| 5292 | Quà Hạng 3 Thám Hiểm Bí Cảnh | Hạng 3 điểm thưởng Thám Hiểm Bí Cảnh mới nhận được túi quà này. |
| 5293 | Quà Top10 Thám Hiểm Bí Cảnh | Top10 điểm thưởng Thám Hiểm Bí Cảnh mới nhận được túi quà này. |
| 5294 | Quà Quán Quân Tốc Đấu Bí Cảnh | Hạng 1 xếp hạng tốc đấu Thám Hiểm Bí Cảnh mới nhận được túi quà này. |
| 5295 | Quà Hạng 2 Tốc Đấu Bí Cảnh | Hạng 2 xếp hạng tốc đấu Thám Hiểm Bí Cảnh mới nhận được túi quà này. |
| 5296 | Quà Hạng 3 Tốc Đấu Bí Cảnh | Hạng 3 xếp hạng tốc đấu Thám Hiểm Bí Cảnh mới nhận được túi quà này. |
| 5297 | Quà Top10 Tốc Đấu Bí Cảnh | Top10 xếp hạng tốc đấu Thám Hiểm Bí Cảnh mới nhận được túi quà này. |
| 5316 | Quà Quán Quân Huyết Chiến | Người chơi có điểm cao nhất mới nhận được túi quà này. |
| 5317 | Quà Hạng 2 Huyết Chiến | Người chơi có điểm cao thứ 2 mới nhận được túi quà này. |
| 5318 | Quà Hạng 3 Huyết Chiến | Người chơi có điểm cao thứ 3 mới nhận được túi quà này. |
| 5319 | Quà Dũng Sĩ Huyết Chiến | Top 10 người chơi có điểm cao nhất mới nhận được túi quà này. |
| 5338 | Túi Thời Trang Tân Thủ | Mở nhận ngẫu nhiên 1 thời trang quý hiếm 1 Ngày |
| 5339 | Túi Huyết Chiến Cổ Bích | Người chơi giết BOSS cuối trong Huyết Chuyến Cổ Bích mới nhận được túi quà này. |
| 5344 | Túi Tham Chiến Cổ Bích | Người chơi tham gia Huyết Chiến Cổ Bích và nhận điểm thưởng đều nhận được túi quà này. |
| 5373 | Bảo Rương Ký Tự May Mắn | Mở chọn nhận 1 trong 9 từ Mừng Tổ Quốc Mến Yêu Quang Vinh Phồn Thịnh |
| 5740 | Túi Cống Hiến Hạng 2 | Điểm thưởng cá nhân nhận mỗi ngày trong sự kiện Sinh Nhật Top 2 server mới có thể nhận phần quà này! |
| 5741 | Túi Cống Hiến Hạng 3 | Điểm thưởng cá nhân nhận mỗi ngày trong sự kiện Sinh Nhật Top 3 server mới có thể nhận phần quà này! |
| 5742 | Túi Top5 Cống Hiến | Điểm thưởng cá nhân nhận mỗi ngày trong sự kiện Sinh Nhật Top 5 server mới có thể nhận phần quà này! |
| 5743 | Túi Top10 Cống Hiến | Điểm thưởng cá nhân nhận mỗi ngày trong sự kiện Sinh Nhật Top 10 server mới có thể nhận phần quà này! |
| 5749 | Túi Cống Hiến Hạng 1 Mỗi Server | Mỗi người trong server top 1 Sự kiện Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5750 | Túi Cống Hiến Hạng 2 Mỗi Server | Mỗi người trong server top 2 Sự kiện Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5751 | Túi Cống Hiến Hạng 3 Mỗi Server | Mỗi người trong server top 3 Sự kiện Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5752 | Túi Top5 Cống Hiến Mỗi Server | Mỗi người trong server top 5 Sự kiện Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5753 | Túi Top10 Cống Hiến Mỗi Server | Mỗi người trong server top 10 Sự kiện Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5764 | Túi Tích Lũy Cống Hiến Hạng 1 Mỗi Server | Mỗi người trong server top 1 Sự kiện Tích Lũy Điểm Thưởng Server đều có thể nhận 1 ! Mở túi nhận danh hiệu Đại Hội Ngu Lạc và nhiều phần quà khác |
| 5765 | Túi Tích Lũy Cống Hiến Hạng 2 Mỗi Server | Mỗi người trong server top 2 Sự kiện Tích Lũy Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5766 | Túi Tích Lũy Cống Hiến Hạng 3 Mỗi Server | Mỗi người trong server top 3 Sự kiện Tích Lũy Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5767 | Túi Top5 Tích Lũy Cống Hiến Mỗi Server | Mỗi người trong server top 5 Sự kiện Tích Lũy Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5768 | Túi Top10 Tích Lũy Cống Hiến Mỗi Server | Mỗi người trong server top 10 Sự kiện Tích Lũy Điểm Thưởng Server đều có thể nhận 1 ! Mở ngay để nhận thưởng thú vị! |
| 5875 | Túi Quà Mệnh Hồn Vô Hạn | Chứa mệnh hồn cam giúp tăng Giảm SThương VL Cuối |
| 5876 | Túi Quà Mệnh Hồn Hư Ảo | Chứa mệnh hồn cam giúp tăng hiệu quả Giảm Sát Thương MP Cuối |
| 5883 | Túi Quà Thời Trang Hiếm【Tốn Phí】 | Mở nhận các loại thời tra cá tính nhất Vô Ưu! Cần dùng 208 Vàng để mở! |
| 5888 | Túi Quà Vàng Bạc | Ngẫu nhiên nhận lượng lớn Vàng và Vàng! |
| 5903 | Túi Quà Thần Tu Xa Hoa | Mở nhận ngẫu nhiên lượng lớn điểm thần tu, tối thiểu 30 Triệu, tối đa 200 Triệu |
| 5906 | Túi Quà EXP Mệnh Hồn Xa hoa | Mở ngẫu nhiên nhận lượng lớn exp mệnh hồn, tối thiểu30000, tối đa 100000 |
| 5907 | Túi Quà Anh Linh Cao Cấp | Mở nhận ngẫu nhiên lượng lớn điểm Anh Linh, tối thiểu 12000, tối đa 50000 điểm Anh Linh |
| 5916 | Túi Đá Thiên Phú Cam Cấp 3 | Nhận Đá Thiên Phú Cam cấp 1, 3 thuộc tính tự chọn. Thuộc tính nhận: HP, Tốc Độ, Bạo Kích, Tăng Giảm ST VL, Tăng Giảm ST MP, Kháng Xuyên |
| 5917 | Túi Đá Thiên Phú Cam Cấp 2 | Nhận Đá Thiên Phú Cam cấp 1, 2 thuộc tính tự chọn. Thuộc tính nhận: HP, Tốc Độ, Bạo Kích, Tăng Giảm ST VL, Tăng Giảm ST MP, Kháng Xuyên |
| 5931 | Túi Quà Lệnh Bài Trung Thành | Mở nhận 3000 Lệnh Bài Trung Thành |
| 5947 | Túi Pha Lê Cực Hạn | Chứa 200 Pha Lê Cực Hạn |
| 5948 | Túi Bụi Ảo Năng | Chứa 20 Bụi Ảo Năng |
| 5998 | Túi Quà Khởi Hành | Túi quà nhận được khi lần đầu diệt BOSS tầng 9 Hành lang Vô Tận |
| 5999 | Túi Quà Hành Lang Vô Tận(◎) | Túi quà nhận hàng ngày dựa vào tiến trình diệt BOSS Hành Lang Vô Tận |
| 6000 | Túi Quà Tích Tụ | Túi quà nhận được khi lần đầu diệt BOSS tầng 10 Hành lang Vô Tận |
| 6001 | Túi Quà Hành Lang Vô Tận(◎◎) | Túi quà nhận hàng ngày dựa vào tiến trình diệt BOSS Hành Lang Vô Tận |
| 6115 | Túi Phần Thưởng Người Mới Học | Lần đầu hoàn thành sẽ nhận được |
| 6116 | Túi Phần Thưởng Người Mới Đến | Lần đầu hoàn thành sẽ nhận được |
| 6117 | Túi Phần Thưởng Người Mạo Hiểm | Lần đầu hoàn thành sẽ nhận được |
| 6118 | Túi Phần Thưởng Người Thám Hiểm | Lần đầu hoàn thành sẽ nhận được |
| 6119 | Túi Phần Thưởng Người Thăm Dò | Lần đầu hoàn thành sẽ nhận được |
| 6120 | Túi Phần Thưởng Người Tìm Kiếm | Lần đầu hoàn thành sẽ nhận được |
| 6121 | Túi Phần Thưởng Người Mở Lối | Lần đầu hoàn thành sẽ nhận được |
| 6122 | Túi Phần Thưởng Người Khai Phá | Lần đầu hoàn thành sẽ nhận được |
| 6123 | Túi Phần Thưởng Người Du Hành | Lần đầu hoàn thành sẽ nhận được |
| 6124 | Túi Phần Thưởng Người Chinh Phục | Lần đầu hoàn thành sẽ nhận được |
| 6126 | Túi Quà Thám Hiểm | Mở nhận 2520 điểm thám hiểm |
| 6216 | Túi Quà Ấn Chương Chúng Thần | Chứa 1 Ấn Chương Chúng Thần sơ cấp |
| 6217 | Túi Quà Ấn Chương Thống Soái | Chứa 1 Ấn Chương Thống Soái sơ cấp |
| 6282 | Túi Quà Hành Lang Vô Tận(◎◎◎) | Túi quà nhận hàng ngày dựa trên quá trình hoàn thành Hành Lang Vô Tận |
| 6283 | Túi Quà Liệt Hàn | Túi quà nhận khi lần đầu đánh bại BOSS tầng 11 Hành Lang Vô Tận |
| 6284 | Bảo Rương Hắc Diệu Thạch Xa Hoa | Mở nhận 370 Tinh Hoa Hắc Diệu Thạch! (Xem số lượng ở bảng Hắc Diệu Thạch Trận) |
| 6285 | Túi Quà Hắc Diệu Thạch Xa Hoa | Mở nhận lượng lớn Tinh Hoa Hắc Diệu Thạch, tối đa có 150~~ |
| 6286 | Lễ Hộp Hắc Diệu Thạch Xa Hoa | Mở nhận 5 Tinh Hoa Hắc Diệu Thạch! (Xem số lượng ở bảng Hắc Diệu Thạch Trận) |
| 6298 | Túi Quà Thu Thập Chữ | Mở ra nhận ngẫu nhiên các tổ hợp chữ Vua Pháp Thuật 2024 Chúc Mừng Năm Mới. Khi thu thập đủ các chữ, người chơi có thể đến gặp Sứ Giả Sự Kiện Tết đổi thưởng |
| 6438 | Túi Tự Chọn Bí Điển Thần Binh【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6439 | Túi Tự Chọn Bí Điển Chiến Trang【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6440 | Túi Tự Chọn Bí Điển Pháp Sức【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6441 | Túi Tự Chọn Bí Điển Cổ Tịch【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6442 | Túi Tự Chọn Bí Điển Thánh Điện【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6443 | Túi Tự Chọn Bí Điển Hang Động【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6444 | Túi Tự Chọn Bí Điển Đại Mạc【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6445 | Túi Tự Chọn Bí Điển Bí Cảnh【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6446 | Túi Tự Chọn Bí Điển Liệt Diễm【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6447 | Túi Tự Chọn Bí Điển Lang Huyệt【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6448 | Túi Tự Chọn Bí Điển Lạc Viên【Tốn Phí】 | Có thể chọn 1 Bí Điển 3 sao |
| 6456 | Quà Chú Hề Cảm Ơn | Quà nhận được sau khi đánh quái |
| 6492 | Túi Quà Thú Cưỡi Burin | Mở nhận 1 thú cưỡi Burin. Sau khi mở túi quà, thời gian sử dụng thú cưỡi sẽ không làm mới lại! |
| 6524 | Bảo Rương Điêu Khắc | Mở nhận 100 Văn Chỉ |
| 6525 | Bảo Rương Điêu Khắc Xa Hoa | Mở nhận 800 Văn Chỉ |
| 6576 | Túi Đựng Cần Câu Cá Sandiago | Mở sẽ nhận 1 cần câu |
| 6634 | Túi Quà Tự Chọn Hắc Diệu Thạch (Dành Riêng Sự Kiện | Mở sẽ chọn nhận 50 Hắc Diệu Thạch hoặc 25 Tinh Hoa Hắc Diệu Thạch |
| 6635 | Túi Quà Thú Cưỡi Ma Tinh Chi Vương | Mở sẽ nhận được thú cưỡi Ma Tinh Chi Vương |
| 6636 | Túi Quà Thú Cưỡi Viêm Lang | Mở sẽ nhận được thú cưỡi Viêm Lang |
| 6736 | Túi Thiên Phú Thạch Lục Lam | Ngẫu nhiên nhận 1 Túi Thiên Phú Thạch Lục hoặc Tím |
| 6741 | Túi Quà Tết Trung Nguyên Kinh Hỷ | Thứ quý giá nhất trên người Cương Thi, có tỷ lệ nhận được Thời trang Tết Trung Nguyên, vật phẩm phi hành đặc biệt |
| 6758 | Mô Hình Chiến Binh (Nữ) | Mô hình nhân vật phiên bản giới hạn kỷ niệm Học Viện Phép Thuật, có thể mở để nhận quà lưu niệm. |
| 6759 | Mô Hình Nhạc Công (Nam) | Mô hình nhân vật phiên bản giới hạn kỷ niệm Học Viện Phép Thuật, có thể mở để nhận quà lưu niệm. |
| 6760 | Mô Hình Danh Y (Nữ) | Mô hình nhân vật phiên bản giới hạn kỷ niệm Học Viện Phép Thuật, có thể mở để nhận quà lưu niệm. |
| 6761 | Mô Hình Xạ Thủ (Nam) | Mô hình nhân vật phiên bản giới hạn kỷ niệm Học Viện Phép Thuật, có thể mở để nhận quà lưu niệm. |
| 6762 | Mô Hình Thợ Săn (Nữ) | Mô hình nhân vật phiên bản giới hạn kỷ niệm Học Viện Phép Thuật, có thể mở để nhận quà lưu niệm. |
| 6763 | Mô Hình Hiệp Sĩ (Nam) | Mô hình nhân vật phiên bản giới hạn kỷ niệm Học Viện Phép Thuật, có thể mở để nhận quà lưu niệm. |
| 6764 | Mô Hình Xạ Thủ (Nữ) | Mô hình nhân vật phiên bản giới hạn kỷ niệm Học Viện Phép Thuật, có thể mở để nhận quà lưu niệm. |
| 6769 | Bảo Rương Tụ Linh Thạch | Mở nhận 100 Tụ Linh Thạch |
| 6770 | Túi Quà Lạc Tuyết Mùa Đông | Mở nhận 1 Thời Trang Lạc Tuyết Mùa Đông (30 Ngày) |
| 6862 | Túi Quà Thời Trang Kỳ Lạ (30 Ngày) | Mở nhận 1 bộ thời trang |
| 7219 | Túi Điểm Thời Trang 1000 | Chứa 1000 điểm thời thượng (có 7 ngày để mở túi, chú ý thời hạn) |
| 7220 | Gói Điểm Thời Trang 100 | Chứa 100 điểm thời thượng (có 7 ngày để mở túi, chú ý thời hạn) |
| 7234 | Túi Điểm Đấu Pet 50 | Mở nhận 50 điểm đấu pet |
| 7282 | Gói Bất Ngờ Thời Thượng 2026 | Vật phẩm chưa mở sử dụng |
| 7293 | Gói May Mắn Đăng Nhập Nhận Thưởng | Mở có xác suất nhận nhiều phần quà giá trị |
| 7294 | Gói Sự Kiện Đăng Nhập Nhận Thưởng | Vật phẩm chưa mở sử dụng |
| 7296 | Gói Tự Chọn Thời Trang Siêu Giá Trị | Mở chọn nhận 1 Thẻ Kích Hoạt Sổ Tay Thời Trang |
| 7301 | Gói Lễ Hội May Mắn 2026 | Mở có xác suất nhận nhiều phần quà giá trị |
| 7311 | Rương Bạc Halloween | Mở nhận quà Halloween |
| 7312 | Rương Vàng Halloween | Mở nhận quà Halloween |
| 7313 | Rương Bạch Kim Halloween | Mở nhận quà Halloween |
| 7315 | Gói Rút Thưởng Lễ Tạ Ơn | Mở có xác suất nhận nhiều phần quà giá trị |

## 9. Túi giữ nguyên

| Lý do | Số túi | ID |
|---|---:|---|
| Ma Tâm (FIX_36) | 13 | 5842, 5843, 5844, 5845, 5846, 5847, 5848, 5849, 5850, 5885, 5886, 5889, 5890 |
| Thiên Phú Thạch / Thú Thạch (FIX_42) | 413 | 4196, 4197, 4198, 4199, 4200, 4201, 4202, 4203, 4204, 4205, 4206, 4207, 4208, 4209, 4210, 4211, 4212, 4213, 4214, 4215, 4216, 4217, 4218, 4219, 4220, 4221, 4222, 4223, 4224, 4225, 4226, 4227, 4228, 4229, 4230, 4231, 4232, 4233, 4234, 4235, 4236, 4237, 4238, 4239, 4240, 4241, 4242, 4243, 4244, 4245, 4246, 4247, 4248, 4249, 4250, 4251, 4252, 4253, 4254, 4255, 4256, 4257, 4258, 4259, 4260, 4261, 4262, 4263, 4264, 4265, 4266, 4267, 4268, 4269, 4270, 4271, 4272, 4273, 4274, 4275, 4276, 4277, 4278, 4279, 4280, 4281, 4282, 4283, 4284, 4285, 4286, 4287, 4288, 4289, 4290, 4291, 4292, 4293, 4294, 4295, 4296, 4297, 4298, 4299, 4300, 4301, 4302, 4303, 4304, 4305, 4306, 4307, 4308, 4309, 4310, 4311, 4312, 4313, 4314, 4315, 4316, 4317, 4318, 4319, 4320, 4321, 4322, 4323, 4324, 4325, 4326, 4327, 4328, 4329, 4330, 4331, 4332, 4333, 4334, 4335, 4336, 4337, 4338, 4339, 4340, 4341, 4342, 4343, 4344, 4345, 4346, 4347, 4348, 4349, 4350, 4351, 4352, 4353, 4354, 4355, 4356, 4357, 4358, 4359, 4360, 4361, 4362, 4363, 4364, 4365, 4366, 4367, 4368, 4369, 4370, 4371, 4372, 4373, 4374, 4375, 4376, 4377, 4378, 4379, 4380, 4381, 4382, 4383, 4384, 4385, 4386, 4387, 4388, 4389, 4390, 4391, 4392, 4393, 4394, 4395, 4396, 4397, 4398, 4399, 4400, 4401, 4402, 4403, 4404, 4405, 4406, 4407, 4408, 4409, 4410, 4411, 4412, 4413, 4414, 4415, 4416, 4417, 4418, 4419, 4420, 4421, 4422, 4423, 4424, 4425, 4426, 4427, 4428, 4429, 4430, 4431, 4432, 4433, 4434, 4435, 4436, 4437, 4438, 4439, 4440, 4441, 4442, 4443, 4444, 4445, 4446, 4447, 4448, 4449, 4450, 4451, 4452, 4453, 4454, 4455, 4456, 4457, 4458, 4459, 4460, 4461, 4462, 4463, 4464, 4465, 4466, 4467, 4468, 4469, 4470, 4471, 4472, 4473, 4474, 4475, 4476, 4477, 4478, 4479, 4480, 4481, 4482, 4483, 4484, 4485, 4486, 4487, 4488, 4489, 4490, 4491, 4492, 4493, 4494, 4495, 4496, 4497, 4498, 4499, 4500, 4501, 4502, 4503, 4504, 4505, 4506, 4507, 4508, 4509, 4510, 4511, 4512, 4513, 4514, 4515, 4516, 4517, 4518, 4519, 4520, 4521, 4522, 4523, 4524, 4525, 4526, 4527, 4528, 4529, 4530, 4531, 4532, 4533, 4534, 4535, 4536, 4537, 4538, 4539, 4540, 4541, 4542, 4543, 4544, 4545, 4546, 4547, 4548, 4549, 4550, 4551, 4552, 4553, 4554, 4555, 4556, 4557, 4558, 4559, 4560, 4561, 4562, 4563, 4564, 4565, 4566, 4567, 4568, 4569, 4570, 4571, 4572, 4573, 4574, 4575, 4597, 4626, 4627, 4628, 4629, 6006, 6007, 6008, 6009, 6010, 6011, 6012, 6013, 6014, 6015, 6016, 6017, 6018, 6019, 6020, 6021, 6022, 6023, 6024, 6025, 6026, 6027, 6028, 6040, 6041, 6042, 6043, 6044 |
| Tinh Linh (FIX_33) | 15 | 3393, 3394, 3395, 3396, 3397, 3398, 3609, 3817, 3818, 4010, 4030, 6609, 6610, 6611, 7242 |
| bảng chọn dựng trong code | 3 | 3239, 6050, 6831 |
| danh hiệu (FIX_15) | 5 | 4740, 4741, 4742, 4743, 4744 |
| không khớp tên nào, tên không phải túi: giữ nguyên | 17 | 1081, 3551, 4592, 5307, 5967, 5968, 5993, 5994, 6173, 6174, 6175, 6176, 6177, 6178, 6179, 6180, 6526 |
| kinh nghiệm (FIX_15) | 6 | 5958, 5959, 5960, 5961, 5962, 5963 |
| nội dung cũ đúng loại: bảo thạch | 3 | 1203, 1204, 1205 |
| nội dung cũ đúng loại: linh vũ | 1 | 6068 |
| nội dung cũ đúng loại: nội đơn / tẩy tủy đan | 2 | 2956, 3368 |
| nội dung cũ đúng loại: pet | 2 | 6808, 7031 |
| nội dung cũ đúng loại: sách kỹ năng | 7 | 846, 2958, 3012, 5306, 5704, 6070, 6670 |
| nội dung cũ đúng loại: thời trang | 1 | 7326 |
| nội dung cũ đúng loại: trang bị | 11 | 1429, 1430, 1431, 1432, 1433, 1434, 2048, 2049, 2050, 3378, 3571 |
| tiền tệ (FIX_14/FIX_15) | 22 | 643, 1076, 1274, 1275, 1276, 1277, 1278, 1279, 1280, 1281, 1282, 1283, 1284, 1285, 1286, 1287, 1710, 2760, 2761, 2762, 2763, 2908 |
| túi cánh FIX_32 | 1 | 3859 |
| túi cánh FIX_33 | 11 | 2829, 2840, 3000, 3376, 3377, 3502, 3846, 4085, 4606, 5032, 5033 |
| túi tân thủ / trang bị (FIX_44) | 10 | 845, 996, 997, 1068, 1069, 1106, 1107, 1108, 1109, 1110 |
| điểm thưởng / dũng khí (FIX_15) | 2 | 5269, 6065 |

## 10. Nội dung mới của từng túi (trừ nhóm 8)

| ID | Nhóm | Tên | Nguồn khớp | Nội dung |
|---:|---:|---|---|---|
| 540 | 5 | Túi Quà Kim Cương | tên túi | 1×Kim Cương[29:16] |
| 670 | 6 | Túi Quà Kim Cương Cấp 10 | mô tả | 1×Túi Quà Kim Cương[29:540] |
| 671 | 6 | Túi Quà Kim Cương Cấp 20 | mô tả | 1×Túi Quà Kim Cương[29:540] |
| 672 | 6 | Túi Quà Kim Cương Cấp 30 | mô tả | 1×Túi Quà Kim Cương[29:540] |
| 673 | 6 | Túi Quà Kim Cương Cấp 40 | mô tả | 1×Túi Quà Kim Cương[29:540] |
| 674 | 6 | Túi Quà Kim Cương Cấp 50 | mô tả | 1×Túi Quà Kim Cương[29:540] |
| 675 | 6 | Túi Quà Kim Cương Cấp 60 | mô tả | 1×Túi Quà Kim Cương[29:540] |
| 1178 | 3 | Túi Quà Kim Ngưu | mô tả | 1×Tân Niên Kim Ngưu[12:367] q15 |
| 1185 | 4 | Túi Tiêu Diêu Thưởng Kim | mô tả | 10×Tiêu Diêu Phù[29:1036]; 1×Đông Huyền Lệnh Kỳ (Trắng)[29:1330] |
| 1186 | 4 | Túi Đục Lỗ Sơ Cấp | mô tả | 10×Kim Cương[29:16]; 10×Kim Cương[29:16] q1 |
| 1187 | 4 | Túi Đục Lỗ Trung Cấp | mô tả | 10×Kim Cương[29:16]; 10×Kim Cương[29:16] q1; 10×Kim Cương[29:16] q6 |
| 1188 | 4 | Túi Đục Lỗ Cao Cấp | mô tả | 10×Kim Cương[29:16]; 10×Kim Cương[29:16] q1; 10×Kim Cương[29:16] q6; 10×Kim Cương[29:16] q11 |
| 1189 | 4 | Túi Bảo Thạch Sơ Cấp (Vật Lý) | mô tả | rút 1×Kim Cương[29:16]; rút 1×Kim Cương[29:16] q1; rút 1×Kim Cương[29:16] q6; rút 1×Kim Cương[29:16] q11; rút 1×Kim Cương[29:16] q16 |
| 1190 | 4 | Túi Bảo Thạch Trung Cấp (Vật Lý) | mô tả | 10×Lực Thạch[29:52]; 10×Mệnh Thạch[29:50]; 10×Xảo Thạch[29:54] |
| 1191 | 4 | Túi Bảo Thạch Cao Cấp (Vật Lý) | mô tả | 10×Thượng Hạng Mệnh Thạch[29:55]; 10×Thượng Hạng Xảo Thạch[29:59]; 10×Thượng Hạng Lực Thạch[29:57] |
| 1192 | 4 | Túi Bảo Thạch Cao Cấp (Ma Pháp) | mô tả | 10×Hoàn Mỹ Mệnh Thạch[29:60]; 10×Hoàn Mỹ Trí Thạch[29:61]; 10×Hoàn Mỹ Thần Thạch[29:63]; 10×Hoàn Mỹ Xảo Thạch[29:64] |
| 1193 | 4 | Túi Bảo Thạch Trung Cấp (Ma Pháp) | mô tả | 5×Thượng Hạng Mệnh Thạch[29:55]; 1×Thượng Hạng Xảo Thạch[29:59]; 10×Thượng Hạng Thần Thạch[29:58]; 1×Thượng Hạng Trí Thạch[29:56] |
| 1195 | 4 | Túi Bảo Thạch Sơ Cấp (Ma Pháp) | mô tả | 10×Thần Thạch[29:53]; 1×Trí Thạch[29:51]; 5×Mệnh Thạch[29:50]; 1×Xảo Thạch[29:54] |
| 1196 | 4 | Túi Pet Trưởng Thành | mô tả | 1×Thuốc Tăng Trưởng Pet Loại B[29:962]; 10×Nội Đơn Bách Luyện[29:274]; 10×Kẹp Bắt Thú Siêu Cấp[29:805] |
| 1197 | 4 | Túi Pet Trưởng Thành Cao Cấp | mô tả | 1×Thuốc Tăng Trưởng Pet Loại C[29:964]; 10×Nội Đơn Nhiên Thiêu[29:404]; 10×Tinh Linh Cầu[29:790] |
| 1198 | 4 | Túi Tẩy Tủy Lực Lượng | mô tả | 1×Thuốc Tăng Trưởng Pet Loại C[29:964]; 5×Tẩy Tủy Đan Sức Mạnh[29:275] |
| 1199 | 4 | Túi Tẩy Tủy Nhanh Chóng | mô tả | 1×Thuốc Tăng Trưởng Pet Loại C[29:964]; 5×Tẩy Tủy Đan Nhanh Nhẹn[29:276] |
| 1200 | 4 | Túi Nói Chuyện Vui Vẻ | mô tả | 10×Loa[29:719] |
| 1201 | 4 | Túi Mở Rộng Tổng Hợp | mô tả | 1×Sách Mở Rộng Kho[29:324]; 1×Sách Mở Rộng Túi Đồ[29:325]; 6×Sách Mở Rộng Túi Đựng Pet[29:326] |
| 1212 | 4 | Túi Tẩy Tủy Thể Chất | mô tả | 1×Thuốc Tăng Trưởng Pet Loại C[29:964]; 5×Tẩy Tủy Đan Thể Chất[29:277] |
| 1213 | 4 | Túi Tẩy Tủy Trí Lực | mô tả | 1×Thuốc Tăng Trưởng Pet Loại C[29:964]; 5×Tẩy Tủy Đan Trí Lực[29:278] |
| 1214 | 4 | Túi Tẩy Tủy Tinh Thần | mô tả | 1×Thuốc Tăng Trưởng Pet Loại C[29:964]; 5×Tẩy Tủy Đan Tinh Thần[29:279] |
| 1294 | 4 | Túi Quà Thăng Cấp Nhanh | mô tả | 1×Sách Không Gặp Địch[29:327]; 1×Đông Huyền Lệnh Kỳ[29:731]; 1×Tiêu Diêu Phù[29:1036]; 1×Truy Hồn Phù[29:1034]; 1×Trứng Gà[29:783]; 1×Loa[29:719] |
| 1308 | 4 | Túi Quà Tết Nguyên Tiêu | mô tả | 1×Chìa Khóa Nguyên Tiêu[29:1309]; rút 1×Kim Loại[29:7] q11; rút 1×Gỗ[29:18] q11; rút 1×Gỗ Tốt[29:21] q11; rút 1×Ngọc[29:22] q11; rút 1×Pha Lê[29:23] q11; rút 1×Kim Loại Hiếm[29:24] q11; rút 1×Vải Thô[29:25] q11; rút 1×Gấm Vóc[29:26] q11; rút 1×Lông Thú[29:27] q11; rút 1×Da Thú[29:28] q11 |
| 1310 | 3 | Túi Quà Kim Dương | mô tả | 1×Hổ Bì Dương[12:91] q15 |
| 1313 | 4 | Túi Quà Lễ Tình Nhân | mô tả | 11×Đóa Hoa Hồng[29:1977] |
| 1315 | 5 | Hộp Chocolate | tên túi | 1×Chocolate[29:1302] |
| 1326 | 3 | Túi Quà Pet Lễ Tình Nhân | mô tả | rút 1×Thiên Sứ Mít Ướt[12:19] q15; rút 1×Ác Ma Quấy Phá[12:20] q15 |
| 1327 | 4 | Túi Quà Tình Duyên | mô tả | 9×Đóa Hoa Hồng[29:1977]; 1×Thiên Nhãn Phù[29:1033]; 1×Hình Nhân[29:721]; 1×Tiêu Diêu Phù[29:1036]; 5×Loa[29:719]; 1×Đông Huyền Lệnh Kỳ[29:731]; 1×Ma Huyễn Bảo Rương[29:718]; 1×Chìa Khóa Tình Duyên[29:1325] |
| 1339 | 4 | Túi Quà Huyễn Hoành | mô tả | 5×Tiên Hoa[29:724]; 5×Trứng Gà[29:783]; 1×Loa[29:719] |
| 1343 | 4 | Gói Kim Phiếu | mô tả | rút 1×Loa[29:719]; rút 1×Nội Đơn Bách Luyện[29:274]; rút 1×Đông Huyền Lệnh Kỳ[29:731]; 1000×Kim Phiếu[30:4] |
| 1398 | 3 | Túi Quà Tinh Linh | mô tả | 1×Tinh Linh Hộ Thú[12:447] q15 |
| 1400 | 4 | Túi Quà Pet Tinh Linh | mô tả | 3×Thuốc Tẩy Kỹ Năng Pet[29:1364]; 1×Thuốc Tăng Trưởng Pet Loại A[29:961]; 1×Chìa Khóa[29:2527] |
| 1455 | 4 | Túi Quà Kim Loại Hiếm | mô tả | 12×Kim Loại Hiếm[29:24] q11 |
| 1456 | 4 | Túi Quà Gỗ Tốt | mô tả | 12×Gỗ Tốt[29:21] q11 |
| 1457 | 4 | Túi Quà Pha Lê | mô tả | 12×Pha Lê[29:23] q11 |
| 1458 | 4 | Túi Quà Gấm Vóc | mô tả | 12×Gấm Vóc[29:26] q11 |
| 1459 | 4 | Túi Quà Da Thú | mô tả | 12×Da Thú[29:28] q11 |
| 1461 | 4 | Tân Thủ Bao | mô tả | 1×Sách Dịch Chuyển Mật Đạo[29:128]; 1×Sách Tăng 3 Lần EXP (1 Giờ)[29:1140]; 1×Sách Mở Rộng Túi Đồ[29:325]; 1×Đông Huyền Lệnh Kỳ (Lam)[29:1332]; 3×Sách Gặp Địch Điên Cuồng (15 phút)[29:328] |
| 1462 | 4 | Tinh Thần Bao | mô tả | 1×Chìa Khóa Tinh Quang[29:1460]; 1×Ma Huyễn Bảo Rương[29:718]; 5×Tiên Hoa[29:724]; 1×Trứng Gà[29:783]; 10×Loa[29:719] |
| 1463 | 4 | Túi Quà Viễn Cổ Thần Binh | mô tả | 1×Viễn Cổ Thần Binh[29:1466]; 1×Hiền Triết Thạch[29:1467] |
| 1469 | 4 | Túi Quà Kim Loại | mô tả | 12×Kim Loại[29:7] q11 |
| 1470 | 4 | Túi Quà Gỗ | mô tả | 12×Gỗ[29:18] q11 |
| 1472 | 4 | Túi Quà Ngọc | mô tả | 12×Ngọc[29:22] q11 |
| 1473 | 4 | Túi Quà Vải | mô tả | 12×Vải Thô[29:25] q11 |
| 1474 | 4 | Túi Quà Lông Thú | mô tả | 12×Lông Thú[29:27] q11 |
| 1492 | 4 | Túi Quà Bàn Địa Thần Binh | mô tả | 1×Viễn Cổ Thần Binh (Bàn Địa)[29:1486]; 1×Hiền Triết Thạch[29:1467] |
| 1493 | 4 | Túi Quà Liêu Vân Thần Binh | mô tả | 1×Viễn Cổ Thần Binh (Liêu Vân)[29:1491]; 1×Hiền Triết Thạch[29:1467] |
| 1494 | 4 | Túi Quà Thiên Khung Thần Binh | mô tả | 1×Viễn Cổ Thần Binh (Thiên Khung)[29:1490]; 1×Hiền Triết Thạch[29:1467] |
| 1495 | 4 | Túi Quà Huyền Lâm Thần Binh | mô tả | 1×Viễn Cổ Thần Binh (Huyền Lâm)[29:1489]; 1×Hiền Triết Thạch[29:1467] |
| 1496 | 4 | Túi Quà Linh Vũ Thần Binh | mô tả | 1×Viễn Cổ Thần Binh (Linh Vũ)[29:1488]; 1×Hiền Triết Thạch[29:1467] |
| 1497 | 4 | Túi Quà Lưu Hỏa Thần Binh | mô tả | 1×Viễn Cổ Thần Binh (Lưu Hỏa)[29:1487]; 1×Hiền Triết Thạch[29:1467] |
| 1498 | 4 | Bao Thăng Cấp Cuồng Loạn | mô tả | 3×Sách Tăng 3 Lần EXP (1 Giờ)[29:1140]; 3×Sách Gặp Địch Điên Cuồng (15 phút)[29:328]; 2×Sách Dịch Chuyển Mật Đạo[29:128] |
| 1499 | 4 | Bao Đặc Biệt Thiên Sứ Ác Ma | mô tả | 2×Thẻ Mê Ngữ[29:1405]; 2×Thẻ Minh Thần[29:1406] |
| 1508 | 4 | Túi Quà Viễn Cổ Thần Binh (Trợ Thủ) | mô tả | 1×Viễn Cổ Thần Binh[29:1466]; 1×Hiền Triết Thạch[29:1467] |
| 1509 | 4 | Túi Quà Bàn Địa Thần Binh (Trợ Thủ) | mô tả | 1×Viễn Cổ Thần Binh (Bàn Địa Trợ Thủ)[29:1502]; 1×Hiền Triết Thạch[29:1467] |
| 1510 | 4 | Túi Quà Liêu Vân Thần Binh (Trợ Thủ) | mô tả | 1×Viễn Cổ Thần Binh (Liêu Vân Trợ Thủ)[29:1507]; 1×Hiền Triết Thạch[29:1467] |
| 1511 | 4 | Túi Quà Thiên Khung Thần Binh (Trợ Thủ) | mô tả | 1×Viễn Cổ Thần Binh (Thiên Khung Trợ Thủ)[29:1506]; 1×Hiền Triết Thạch[29:1467] |
| 1512 | 4 | Túi Quà Huyền Lâm Thần Binh (Trợ Thủ) | mô tả | 1×Viễn Cổ Thần Binh (Huyền Lâm Trợ Thủ)[29:1505]; 1×Hiền Triết Thạch[29:1467] |
| 1513 | 4 | Túi Quà Linh Vũ Thần Binh (Trợ Thủ) | mô tả | 1×Viễn Cổ Thần Binh (Linh Vũ Trợ Thủ)[29:1504]; 1×Hiền Triết Thạch[29:1467] |
| 1514 | 4 | Túi Quà Lưu Hỏa Thần Binh (Trợ Thủ) | mô tả | 1×Viễn Cổ Thần Binh (Lưu Hỏa Trợ Thủ)[29:1503]; 1×Hiền Triết Thạch[29:1467] |
| 1516 | 5 | Lễ Hộp Bánh Ú | tên túi | rút 1×Bánh Ú Xuất Vân[29:1519]; rút 1×Bánh Ú Bàng Bối[29:1520]; rút 1×Bánh Ú Tiên Lạp[29:1521]; rút 1×Bánh Ú Tinh Linh[29:1522]; rút 1×Bánh Ú Đông Huyền[29:1523] |
| 1529 | 3 | Túi Thần Long | mô tả | 1×Thần Long Viễn Cổ[12:487] q15 |
| 1532 | 3 | Túi Quà Pet Dứa | mô tả | 1×Dứa Mật[12:488] q15 |
| 1541 | 4 | Túi Quà Ngọc Rồng | mô tả | 1×Chìa Khóa Long Hồn[29:1540]; 1×Ma Huyễn Bảo Rương[29:718] |
| 1544 | 4 | Túi Quà Mệnh Thạch | mô tả | 12×Mệnh Thạch[29:50] |
| 1545 | 4 | Túi Quà Trí Thạch | mô tả | 12×Trí Thạch[29:51] |
| 1546 | 4 | Túi Quà Lực Thạch | mô tả | 12×Lực Thạch[29:52] |
| 1547 | 4 | Túi Quà Xảo Thạch | mô tả | 12×Xảo Thạch[29:54] |
| 1548 | 4 | Túi Quà Thần Thạch | mô tả | 12×Thần Thạch[29:53] |
| 1559 | 4 | Túi Quà Nội Đơn Nhiên Thiêu | mô tả | 8×Nội Đơn Nhiên Thiêu[29:404] |
| 1572 | 4 | Túi Quà Kỹ Năng Hệ Rồng | mô tả | 1×Chìa Khóa Yếu Quyết Hệ Long[29:1564]; 1×Ma Huyễn Bảo Rương[29:718] |
| 1579 | 4 | Túi Quà Kỹ Năng Cao Cấp Hệ Thực Vật | mô tả | 1×Chìa Khóa Kỹ Năng Cao Cấp Hệ Thực Vật[29:1578]; 1×Ma Huyễn Bảo Rương[29:718] |
| 1616 | 4 | Túi Nội Đơn Bách Luyện | mô tả | 10×Nội Đơn Bách Luyện[29:274] |
| 1625 | 3 | Túi Quà Thanh Lương Nữ Tỳ | mô tả | 1×Tiểu Lương Tử[12:87] q15 |
| 1636 | 4 | Túi Cùng Nhau Tung Cánh | mô tả | 1×Chân Tâm Thạch[29:1312] |
| 1642 | 5 | Túi Nguyên Liệu Cấp 4 | tên túi | rút 1×Kim Loại[29:7] q11; rút 1×Gỗ[29:18] q11; rút 1×Gỗ Tốt[29:21] q11; rút 1×Ngọc[29:22] q11; rút 1×Pha Lê[29:23] q11; rút 1×Kim Loại Hiếm[29:24] q11; rút 1×Vải Thô[29:25] q11; rút 1×Gấm Vóc[29:26] q11; rút 1×Lông Thú[29:27] q11; rút 1×Da Thú[29:28] q11 |
| 1643 | 5 | Túi Bảo Thạch Cấp 4 | tên túi | rút 1×Thượng Hạng Mệnh Thạch[29:55]; rút 1×Thượng Hạng Trí Thạch[29:56]; rút 1×Thượng Hạng Lực Thạch[29:57]; rút 1×Thượng Hạng Thần Thạch[29:58]; rút 1×Thượng Hạng Xảo Thạch[29:59]; rút 1×Thượng Hạng Nguyệt Thạch[29:89]; rút 1×Thượng Hạng Hỗn Thạch[29:90]; rút 1×Thượng Hạng Mộng Thạch[29:91]; rút 1×Thượng Hạng Tê Thạch[29:92]; rút 1×Thượng Hạng Tỉnh Thạch[29:93]; rút 1×Thượng Hạng Hỏa Thạch[29:94]; rút 1×Thượng Hạng Bích Thạch[29:95]; … (14 dòng) |
| 1740 | 5 | Túi Mừng | tên túi | 1×(Mừng)[29:1849] |
| 1806 | 3 | Túi Quà Kim Ngưu Cam | mô tả | 1×Tân Niên Kim Ngưu[12:367] q23 |
| 1808 | 3 | Túi Quà Dứa Mật Cam | mô tả | 1×Dứa Mật[12:488] q23 |
| 1809 | 3 | Túi Quà Tiểu Lương Tử Cam | mô tả | 1×Tiểu Lương Tử[12:87] q23 |
| 1810 | 3 | Túi Quà Y Tá MM Cam | mô tả | 1×Y Tá MM[12:71] q23 |
| 1811 | 3 | Túi Quà Thần Long Viễn Cổ Cam | mô tả | 1×Thần Long Viễn Cổ[12:487] q23 |
| 1812 | 3 | Túi Quà Đinh Long Cam | mô tả | 1×Đinh Long[12:486] q23 |
| 1813 | 3 | Túi Quà Tinh Linh Hộ Thú Cam | mô tả | 1×Tinh Linh Hộ Thú[12:447] q25 |
| 1814 | 3 | Túi Quà Thiên Sứ Mít Ướt Cam | mô tả | 1×Thiên Sứ Mít Ướt[12:19] q23 |
| 1815 | 3 | Túi Quà Ác Ma Quấy Phá Cam | mô tả | 1×Ác Ma Quấy Phá[12:20] q25 |
| 1833 | 5 | Túi Quà Thăng Tinh Thạch | tên túi | 3000×Thăng Tinh Thạch[29:5] |
| 1834 | 4 | Túi Quà Sách Dịch Chuyển Mật Đạo | mô tả | 10×Sách Dịch Chuyển Mật Đạo[29:128] |
| 1835 | 4 | Túi Quà Sách x3 Exp | mô tả | 1×Sách Tăng 3 Lần EXP (3 Giờ)[29:1141] |
| 1846 | 5 | Túi Kim Cương | tên túi | 1×Kim Cương[29:16] |
| 1847 | 4 | Túi Quà Kim Cương Điểm Thưởng | mô tả | 5×Kim Cương Điểm Thưởng[29:1791] |
| 1877 | 3 | Túi Quà Đinh Long | mô tả | 1×Đinh Long[12:486] q15 |
| 1887 | 4 | Túi Thăng Tinh Thạch | mô tả | 1500×Thăng Tinh Thạch[29:5] |
| 2013 | 4 | Túi Hạt Giống Nhỏ | mô tả | 1×Hạt Giống Cây[29:2001] |
| 2019 | 3 | Túi Quà Y Tá MM | mô tả | 1×Y Tá MM[12:71] q15 |
| 2041 | 4 | Túi Quà Thu Thập Hộ Thủ VIP | mô tả | 1×Thu Thập Hộ Thủ VIP[19:1127] |
| 2084 | 3 | Túi Quà Hoàng Tử Thiên Sứ | mô tả | 1×Hoàng Tử Thiên Sứ[12:721] q15 |
| 2085 | 3 | Túi Quà Công Chúa Ác Ma | mô tả | 1×Công Chúa Ác Ma[12:722] q15 |
| 2087 | 3 | Túi Quà Đổi Dê Con (Lục) | mô tả | 1×Dê Con[12:565] q13 |
| 2088 | 3 | Túi Quà Đổi Dê Con (Xanh) | mô tả | 1×Dê Con[12:565] q14 |
| 2128 | 3 | Túi Quà Kim Hổ | mô tả | 1×Kim Hổ[12:735] q15 |
| 2129 | 4 | Túi Mỹ Thực Cuồng Chiến | mô tả | 5×Canh Khoái Khẩu Cực Phẩm[29:379]; 5×Gân Bò Xào[29:384]; 5×Xúp Gan Dê[29:307]; 5×Nem Nướng[29:381] |
| 2138 | 6 | Túi Quà Bạch Kim Ma Lực | mô tả | 1×Túi Quà Bạch Kim[29:6166] |
| 2139 | 6 | Túi Quà Bạch Kim Ma Lực Cấp 10 | mô tả | 1×Túi Quà Bạch Kim[29:6166] |
| 2140 | 6 | Túi Quà Bạch Kim Ma Lực Cấp 20 | mô tả | 1×Túi Quà Bạch Kim[29:6166] |
| 2141 | 6 | Túi Quà Bạch Kim Ma Lực Cấp 30 | mô tả | 1×Túi Quà Bạch Kim[29:6166] |
| 2262 | 3 | Túi Quà Công Chúa Momo | mô tả | 1×Momo[12:776] q15 |
| 2271 | 4 | Rương Tiền (100000) | mô tả | 100000×Bạc[30:0] |
| 2339 | 1 | Thời Trang Học Sinh (15 ngày) | tên túi | 1×Thời Trang Học Sinh (15 ngày)[19:1432] |
| 2355 | 1 | Thời Trang Học Sinh (30 ngày) | tên túi | 1×Thời Trang Học Sinh (30 ngày)[19:1433] |
| 2512 | 1 | Túi Thời Trang Học Sinh (15 ngày) | mô tả | 1×Thời Trang Học Sinh (15 ngày)[19:1432] |
| 2516 | 3 | Túi Quà Nhím Xanh | mô tả | 1×Nhím Xanh[12:876] q15; +5.00% 1×Quả Hạch Thần Kỳ[29:2544] |
| 2788 | 3 | Thiếu Nữ Rồng | mô tả | 1×Linh Long[12:902] q19 |
| 2789 | 3 | Túi Quà Thỏ Baby | mô tả | 1×Thỏ Baby[12:903] q15; +5.00% 1×Cà Rốt Thần Kỳ[29:2793] |
| 2812 | 1 | Túi Quà Tâm Đầu Ý Hợp | tên túi | 1×Tâm Đầu Ý Hợp[19:1645] |
| 2815 | 3 | Túi Quà Nấm Điện | mô tả | 1×Nấm Điện[12:953] q15 |
| 2841 | 2 | Túi Pet Tím | mô tả | chọn 1×Thỏ Baby[12:903] q19; chọn 1×Momo[12:776] q19; chọn 1×Nhím Xanh[12:876] q19 |
| 2842 | 2 | Túi Pet Xanh Dương | mô tả | chọn 1×Thỏ Baby[12:903] q15; chọn 1×Momo[12:776] q15; chọn 1×Nhím Xanh[12:876] q15; chọn 1×Đại Thánh Chí Tôn[12:2145] q15 |
| 2848 | 3 | Túi Quà Thỏ Baby (4 pet) | mô tả | 4×Thỏ Baby[12:903] q19 |
| 2849 | 4 | Túi Quà Găng Thu Thập VIP Bản Tăng Cường (5 cái Tr | mô tả | 5×Thu Thập Hộ Thủ VIP Tăng Cường[19:1131] q20 |
| 2850 | 4 | Túi Quà Găng Thu Thập VIP Bản Tăng Cường (5 cái Ho | mô tả | 5×Thu Thập Hộ Thủ VIP Tăng Cường[19:1131] q19 |
| 2851 | 4 | Túi Quà Găng Thu Thập VIP Bản Tăng Cường (5 cái Ti | mô tả | 5×Thu Thập Hộ Thủ VIP Tăng Cường[19:1131] q18 |
| 2852 | 4 | Túi Quà Găng Thu Thập VIP Bản Tăng Cường (3 cái Tr | mô tả | 3×Thu Thập Hộ Thủ VIP Tăng Cường[19:1131] q15 |
| 2853 | 4 | Túi Quà Găng Thu Thập VIP Bản Tăng Cường (2 cái Tr | mô tả | 2×Thu Thập Hộ Thủ VIP Tăng Cường[19:1131] q10 |
| 2854 | 4 | Túi Mỹ Thực VIP 7 Sao | mô tả | 10×Canh Mướp Cá Tuyết[29:2703]; 10×Cá Vược Tẩm Mật[29:2664] |
| 2855 | 4 | Túi Mỹ Thực VIP 6 Sao | mô tả | 10×Xúp Bí Ngô[29:2536]; 10×Tinh Tinh Dược Thủy[29:2569]; 10×Canh Cá Hầm Bầu[29:2565]; 10×Cá Vược Tẩm Mật[29:2664] |
| 2864 | 4 | Túi Quà Viễn Cổ Thần Binh (Mũ) | mô tả | 1×Viễn Cổ Thần Binh (Mũ)[29:2870]; 1×Hiền Triết Thạch[29:1467] |
| 2865 | 4 | Túi Quà Viễn Cổ Thần Binh (Áo) | mô tả | 1×Viễn Cổ Thần Binh (Áo)[29:2871]; 1×Hiền Triết Thạch[29:1467] |
| 2866 | 4 | Túi Quà Viễn Cổ Thần Binh (Quần) | mô tả | 1×Viễn Cổ Thần Binh (Quần)[29:2872]; 1×Hiền Triết Thạch[29:1467] |
| 2867 | 4 | Túi Quà Viễn Cổ Thần Binh (Đai) | mô tả | 1×Viễn Cổ Thần Binh (Đai)[29:2873]; 1×Hiền Triết Thạch[29:1467] |
| 2868 | 4 | Túi Quà Viễn Cổ Thần Binh (Giày) | mô tả | 1×Viễn Cổ Thần Binh (Giày)[29:2874]; 1×Hiền Triết Thạch[29:1467] |
| 2869 | 4 | Túi Quà Viễn Cổ Thần Binh (Hộ Vai) | mô tả | 1×Viễn Cổ Thần Binh (Hộ Vai)[29:2875]; 1×Hiền Triết Thạch[29:1467] |
| 2880 | 4 | Túi Quà Kỳ Thạch | mô tả | 1×Kỳ Thạch Nứt Nẻ[29:2883]; 1×Sách Giám Định Kỳ Thạch[29:2886] |
| 2881 | 4 | Túi Quà Linh Thú Thần Bí | mô tả | 1×Linh Thú Thần Bí[29:2884]; 1×Hồn Linh Thú[29:2887] |
| 2882 | 4 | Túi Quà Tôm Cá Đầy Ắp | mô tả | 1×Dụng Cụ Bắt Cá Nhỏ[29:2885]; 1×Máy Khởi Động Dụng Cụ Bắt Cá Nhỏ[29:2888] |
| 2897 | 3 | Túi Quà Nhím Xanh (Phẩm Chất 1.4) | mô tả | 1×Nhím Xanh[12:876] q14 |
| 2912 | 4 | Long Diên Hương (10 cái) | mô tả | 10×Long Diên Hương[29:2002] |
| 2913 | 4 | Long Diên Hương (20 cái) | mô tả | 20×Long Diên Hương[29:2002] |
| 2914 | 4 | Long Diên Hương (40 cái) | mô tả | 40×Long Diên Hương[29:2002] |
| 2915 | 4 | Long Diên Hương (60 cái) | mô tả | 60×Long Diên Hương[29:2002] |
| 2916 | 4 | Nguyệt Thần Thánh Dược (10 cái) | mô tả | 10×Nguyệt Thần Thánh Dược[29:1037] |
| 2917 | 4 | Nguyệt Thần Thánh Dược (20 cái) | mô tả | 20×Nguyệt Thần Thánh Dược[29:1037] |
| 2955 | 4 | Túi Quà Sách Huấn Luyện Pet Cao Cấp | mô tả | 45×Sách Huấn Luyện Pet Cao Cấp[29:1367] |
| 2957 | 4 | Túi Quà Lớn Tinh Túy Linh Giáp | mô tả | 100×Tinh Túy Linh Giáp[29:2334] |
| 2959 | 3 | Túi Quà Lớn Nhím Xanh | mô tả | 12×Nhím Xanh[12:876] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 2960 | 3 | Túi Quà Cực Đại Viễn Cổ Thần Long | mô tả | 12×Thần Long Viễn Cổ[12:487] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 2961 | 3 | Túi Quà Cực Đại Hoàng Tử Thiên Sứ | mô tả | 12×Hoàng Tử Thiên Sứ[12:721] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 2962 | 4 | Túi Quà Cực Đại Công Chúa Momo | mô tả | 1×Nội Đơn Tinh Linh[29:3014] |
| 2963 | 3 | Túi Quà Cực Đại Thỏ Baby | mô tả | 12×Thỏ Baby[12:903] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 2964 | 3 | Túi Quà Cực Đại Kim Hổ | mô tả | 12×Kim Hổ[12:735] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 2966 | 4 | Tinh Vũ Bao | mô tả | 1×Chìa Khóa[29:2527]; 1×Ma Huyễn Bảo Rương[29:718]; 10×Tiên Hoa[29:724]; 1×Trứng Gà[29:783] |
| 2990 | 4 | Túi Quà Thẻ iPhone | mô tả | 1×Thẻ iPhone (7 ngày)[29:2556] |
| 2991 | 4 | Túi Quà Thẻ Âu Lạc | mô tả | 1×Thẻ Âu Lạc (7 ngày)[29:2554] |
| 3013 | 1 | Túi Quà Phi Long | tên túi | 1×Phi Long[19:1995] |
| 3245 | 2 | Túi Quà Lông Vũ Cấp 2 | tên túi | chọn 1×Lông Vũ Tấn Công Vật Lý Cấp 2[29:3058]; chọn 1×Lông Vũ Tấn Công Ma Pháp Cấp 2[29:3059]; chọn 1×Lông Vũ Chính Xác Cấp 2[29:3060]; chọn 1×Lông Vũ Bạo Kích Cấp 2[29:3061]; chọn 1×Lông Vũ Phòng Ngự Cấp 2[29:3062]; chọn 1×Lông Vũ Kháng Bạo Kích Cấp 2[29:3063]; chọn 1×Lông Vũ Sinh Mệnh Cấp 2[29:3064]; chọn 1×Lông Vũ Ma Pháp Cấp 2[29:3065]; chọn 1×Lông Vũ Tốc Độ Cấp 2[29:3066]; chọn 1×Lông Vũ Miễn Tử Cấp 2[29:3067]; chọn 1×Lông Vũ Hỗn Loạn Cấp 2[29:3068]; chọn 1×Lông Vũ Thất Hồn Cấp 2[29:3069]; … (22 dòng) |
| 3246 | 4 | Long Diên Hương (30 cái) | mô tả | 30×Long Diên Hương[29:2002] |
| 3247 | 4 | Long Diên Hương (50 cái) | mô tả | 50×Long Diên Hương[29:2002] |
| 3248 | 5 | Tinh Hồn Linh Giáp (32 cái) | tên túi | 32×Tinh Hồn Linh Giáp[29:2335] |
| 3249 | 5 | Tinh Hồn Linh Giáp (64 cái) | tên túi | 64×Tinh Hồn Linh Giáp[29:2335] |
| 3250 | 5 | Tinh Hồn Linh Giáp (96 cái) | tên túi | 96×Tinh Hồn Linh Giáp[29:2335] |
| 3254 | 3 | Túi Quà Camy | tên túi | 1×Camy[12:1088] q15 |
| 3255 | 4 | Bảo Rương Năng Nổ Trắng | mô tả | rút 1×Loa[29:719]; rút 1×Thăng Tinh Thạch[29:5]; rút 1×Tiêu Diêu Phù Cao Cấp[29:2947] |
| 3256 | 4 | Bảo Rương Năng Nổ Lục | mô tả | rút 1×Thăng Tinh Thạch[29:5]; rút 1×Tiêu Diêu Phù Cao Cấp[29:2947]; rút 1×Tiên Hoa[29:724]; rút 1×Trứng Gà[29:783]; rút 1×Tinh Linh Cầu[29:790] |
| 3257 | 4 | Bảo Rương Năng Nổ Lam | mô tả | rút 1×Tiêu Diêu Phù Cao Cấp[29:2947]; rút 1×Tinh Linh Cầu[29:790]; rút 1×Tinh Hồn Thạch[29:3228]; rút 1×Sách Không Gặp Địch[29:327]; rút 1×Hình Nhân[29:721] |
| 3258 | 4 | Bảo Rương Năng Nổ Tím | mô tả | rút 1×Tinh Linh Cầu[29:790]; rút 1×Tinh Hồn Thạch[29:3228]; rút 1×Sách X3 Exp Pet (1 Giờ)[29:2274]; rút 1×Sách Gặp Địch Tại Chỗ (15 phút)[29:2053]; rút 1×Loa Lớn Siêu Cấp[29:2297]; rút 1×Sách Gặp Địch Điên Cuồng (15 phút)[29:328] |
| 3259 | 4 | Bảo Rương Năng Nổ Cam | mô tả | rút 1×Thăng Tinh Thạch[29:5]; rút 1×Túi Quà Lông Vũ Cấp 2[29:3245]; rút 1×Nội Đơn Tử Cầm[29:407]; rút 1×Sách Tăng Thần Tu 2 Lần (1 Giờ)[29:2951]; rút 1×Sách Tăng 3 Lần EXP (1 Giờ)[29:1140]; rút 1×Sách X3 Exp Pet (1 Giờ)[29:2274]; rút 1×Thẻ Kích Hoạt Dị Tướng[29:7329] |
| 3277 | 1 | Túi Thời Trang Iphone | mô tả | 1×Thời Trang iPhone(7 ngày)[19:1660] |
| 3280 | 4 | Túi Huấn Luyện Pet Cao Cấp Cực Đại | mô tả | 36×Sách Huấn Luyện Pet Cao Cấp[29:1367] |
| 3303 | 1 | Túi Vật Phẩm Bay Furi (30 ngày) | mô tả | 1×Furi (30 ngày)[19:1805] |
| 3312 | 3 | Túi quà Loni | mô tả | 1×Loni[12:1151] q15 |
| 3314 | 4 | Túi Quà Ma Mị | mô tả | 1×Nội Đơn Tinh Linh[29:3014] |
| 3337 | 3 | Túi Quà Camy (4Pet) | mô tả | 4×Camy[12:1088] q15 |
| 3338 | 3 | Túi Quà Camy (5Pet) | mô tả | 5×Camy[12:1088] q19 |
| 3355 | 3 | Túi Quà Hải Vương | mô tả | 12×Loni[12:1151] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 3379 | 1 | Túi Quà Hỏa Phụng Hoàng (15 ngày) | mô tả | 1×Hỏa Phụng Hoàng (15 Ngày)[19:1434] |
| 3380 | 1 | Túi Quà Hỏa Phụng Hoàng (30 ngày) | mô tả | 1×Hỏa Phụng Hoàng (30 Ngày)[19:1633] |
| 3381 | 1 | Túi Quà Ngựa Một Sừng (15 ngày) | mô tả | 1×Ngựa Một Sừng (15 Ngày)[19:1625] |
| 3382 | 1 | Túi Quà Ngựa Một Sừng (30 ngày) | mô tả | 1×Ngựa Một Sừng (30 Ngày)[19:1627] |
| 3383 | 4 | Túi Quà Mê Vụ Vi | mô tả | 1×Mê Vụ Vi[19:1622] |
| 3384 | 4 | Túi Dụng Cụ Phóng Điện Bắt Cá | mô tả | 1×Dụng Cụ Phóng Điện Bắt Cá[19:1630] |
| 3386 | 4 | Túi Quà Tinh Tú | mô tả | 800×Hoa Tinh Tú[29:3315] |
| 3387 | 4 | Túi Quà Vũ Trụ | mô tả | 1600×Hoa Tinh Tú[29:3315] |
| 3402 | 3 | Túi Quà Pony | mô tả | 1×Pony[12:1177] q15 |
| 3427 | 2 | Túi Quà Lông Vũ Cấp 3 | mô tả | chọn 1×Lông Vũ Tấn Công Vật Lý Cấp 3[29:3080]; chọn 1×Lông Vũ Tấn Công Ma Pháp Cấp 3[29:3081]; chọn 1×Lông Vũ Chính Xác Cấp 3[29:3082]; chọn 1×Lông Vũ Bạo Kích Cấp 3[29:3083]; chọn 1×Lông Vũ Phòng Ngự Cấp 3[29:3084]; chọn 1×Lông Vũ Kháng Bạo Kích Cấp 3[29:3085]; chọn 1×Lông Vũ Sinh Mệnh Cấp 3[29:3086]; chọn 1×Lông Vũ Ma Pháp Cấp 3[29:3087]; chọn 1×Lông Vũ Tốc Độ Cấp 3[29:3088]; chọn 1×Lông Vũ Miễn Tử Cấp 3[29:3089]; chọn 1×Lông Vũ Hỗn Loạn Cấp 3[29:3090]; chọn 1×Lông Vũ Thất Hồn Cấp 3[29:3091]; … (22 dòng) |
| 3428 | 2 | Túi Quà Lông Vũ Cấp 4 | mô tả | chọn 1×Lông Vũ Tấn Công Vật Lý Cấp 4[29:3102]; chọn 1×Lông Vũ Tấn Công Ma Pháp Cấp 4[29:3103]; chọn 1×Lông Vũ Chính Xác Cấp 4[29:3104]; chọn 1×Lông Vũ Bạo Kích Cấp 4[29:3105]; chọn 1×Lông Vũ Phòng Ngự Cấp 4[29:3106]; chọn 1×Lông Vũ Kháng Bạo Kích Cấp 4[29:3107]; chọn 1×Lông Vũ Sinh Mệnh Cấp 4[29:3108]; chọn 1×Lông Vũ Ma Pháp Cấp 4[29:3109]; chọn 1×Lông Vũ Tốc Độ Cấp 4[29:3110]; chọn 1×Lông Vũ Miễn Tử Cấp 4[29:3111]; chọn 1×Lông Vũ Hỗn Loạn Cấp 4[29:3112]; chọn 1×Lông Vũ Thất Hồn Cấp 4[29:3113]; … (22 dòng) |
| 3437 | 4 | Túi Quà Tiêu Diêu (7 Ngày) | mô tả | 1×Tiêu Diêu Phù (7 ngày)[29:1515] |
| 3452 | 4 | Túi Quà Tiêu Diêu (30 Ngày) | mô tả | 1×Tiêu Diêu Phù (30 Ngày)[29:1363] |
| 3453 | 1 | Túi Quà Phi Thiên (30 Ngày) | mô tả | 1×Chổi Phi Thiên (30 Ngày)[19:1346] |
| 3454 | 1 | Túi Quà Thời Trang Học Sinh (30 Ngày) | mô tả | 1×Thời Trang Học Sinh (30 ngày)[19:1433] |
| 3456 | 4 | Túi Quà Độc Hưởng Cấp 50 | mô tả | 300×Kim Phiếu[30:4]; 1×Túi Quà Độc Hưởng Cấp 80[29:3457] |
| 3457 | 4 | Túi Quà Độc Hưởng Cấp 80 | mô tả | 200×Kim Phiếu[30:4]; 1×Túi Quà Độc Hưởng Cấp 100[29:3458] |
| 3458 | 4 | Túi Quà Độc Hưởng Cấp 100 | mô tả | 100×Kim Phiếu[30:4]; 1×Túi Quà Độc Hưởng Cấp 110[29:3459] |
| 3459 | 4 | Túi Quà Độc Hưởng Cấp 110 | mô tả | 100×Kim Phiếu[30:4] |
| 3460 | 4 | Túi Quà Độc Hưởng Cấp 130 | mô tả | 100×Kim Phiếu[30:4] |
| 3461 | 4 | Túi Quà Độc Hưởng Cấp 140 | mô tả | 100×Kim Phiếu[30:4] |
| 3478 | 4 | Túi Quà Huấn Luyện Pet Cao Cấp | mô tả | 10×Sách Huấn Luyện Pet Cao Cấp[29:1367] |
| 3479 | 4 | Túi Quà Lông Vũ Phượng Hoàng | mô tả | 60×Lông Vũ Phượng Hoàng[29:2937] |
| 3480 | 4 | Túi Quà Mảnh Ghép Cánh | mô tả | 80×Mảnh Ghép Cánh[29:2843] |
| 3489 | 4 | Túi Quà Thạch Phá Kinh Thiên | mô tả | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 2×Nội Đơn Huyền Thú[29:408]; 1×Túi Quà Cánh Tím[29:3377]; 20×Tinh Hồn Linh Giáp[29:2335]; 1×Chìa Khóa Nguyệt Quang[29:3477]; 2×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 30×Kết Tinh Thần Tu (Mỗi ngày chỉ dùng 5 cái)[29:2796]; 3×Chìa Khóa Tinh Tú[29:3354]; 1×Huy Chương Vô Ưu Chi Quang[29:2968]; 5×Lông Vũ Chúc Phúc[29:3021]; 10×Hoàng Kim Lễ[29:1064] |
| 3507 | 5 | Túi Quà Nội Đơn Huyền Thú | tên túi | 1×Nội Đơn Huyền Thú[29:408] |
| 3508 | 5 | Túi Quà Nội Đơn Tinh Thụ | tên túi | 1×Nội Đơn Tinh Thụ[29:406] |
| 3523 | 5 | Túi Quà Thiên Hạ Chi Nhân | tên túi | 1×Cúp Thủy Tinh “Thiên Hạ Chi Nhân“[29:1292] |
| 3569 | 4 | Túi Quà Viễn Cổ Thần Binh (Chính Trác Việt) | mô tả | 1×Viễn Cổ Thần Binh[29:1466] |
| 3575 | 1 | Túi Quà Quý Tộc | mô tả | 1×Thời Trang Quý Tộc (15 ngày)[19:1705] |
| 3576 | 3 | Túi Quà Đại Dứa Mật | mô tả | 12×Dứa Mật[12:488] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 3584 | 4 | Túi Quà May Mắn | mô tả | rút 1×Liệt Văn Mệnh Thạch[29:14]; rút 1×Liệt Văn Trí Thạch[29:15]; rút 1×Liệt Văn Lực Thạch[29:47]; rút 1×Liệt Văn Thần Thạch[29:48]; rút 1×Liệt Văn Xảo Thạch[29:49]; rút 1×Liệt Văn Nguyệt Thạch[29:73]; rút 1×Liệt Văn Hỗn Thạch[29:74]; rút 1×Liệt Văn Mộng Thạch[29:75]; rút 1×Liệt Văn Tê Thạch[29:76]; rút 1×Liệt Văn Tinh Thạch[29:77]; rút 1×Liệt Văn Hỏa Thạch[29:78]; rút 1×Liệt Văn Bích Thạch[29:79]; … (14 dòng) |
| 3588 | 4 | Túi Quà Nhất Kích | mô tả | rút 1×Nội Đơn Nhiên Thiêu[29:404]; rút 1×Đá May Mắn Cam[29:2326] |
| 3610 | 1 | Túi Quà Máy Bay Giấy Hồng (30 Ngày) | mô tả | 1×Máy Bay Giấy Hồng (30 Ngày)[19:1847] |
| 3611 | 1 | Túi Quà Xe Trượt Giáng Sinh (15 Ngày) | mô tả | 1×Xe Trượt Giáng Sinh (15 Ngày)[19:1694] |
| 3619 | 4 | Túi Quà Như Ý Cát Tường | mô tả | 12×Tinh Hồn Linh Giáp[29:2335]; 2×Chìa Khóa Tinh Tú[29:3354]; 5×Hoàng Kim Lễ (Nhỏ)[29:642]; 3×Linh Hồn Thạch Đặc Cấp[29:1662]; 1×Lông Vũ Chúc Phúc[29:3021]; 1×Túi Quà Lông Vũ Cấp 4[29:3428]; 1×Lông Vũ Chúc Phúc Cao Cấp[29:3017] |
| 3621 | 2 | Túi Quà Kỹ Năng Trung Cấp | mô tả | chọn 1×Ma Tâm Trung Cấp[29:2877]; chọn 1×Man Lực Trung Cấp[29:2878]; chọn 1×Trì Độn Trung Cấp[29:2876]; chọn 1×Thuấn Ảnh Trung Cấp[29:2879]; chọn 1×Thần Thánh Phủ Định Trung Cấp[29:2701] |
| 3624 | 3 | Túi Quà Kỳ Kỳ | mô tả | 1×Kỳ Kỳ[12:1270] q15; +5.00% 1×Lân Thánh Naga[29:3623] |
| 3626 | 1 | Túi Quà Thời Trang Năm Mới (15 Ngày) | mô tả | 1×Thời Trang Năm Mới (15 Ngày)[19:1638] |
| 3639 | 2 | Túi Kỹ Năng Tinh Linh | mô tả | chọn 1×Tinh Linh Xung Kích[29:3577]; chọn 1×Tinh Linh Tập Kích[29:3578] |
| 3640 | 1 | Túi Quà Phi Thuyền Ngân Hà (15 Ngày) | mô tả | 1×Phi Thuyền Ngân Hà (15 Ngày)[19:1701] |
| 3673 | 4 | Túi Quà Đông Huyền Lệnh Kỳ (Cam) | mô tả | 4×Đông Huyền Lệnh Kỳ (Cam)[29:1335] |
| 3674 | 4 | Túi Quà Nội Đơn Huyền Thú Lớn | mô tả | 8×Nội Đơn Huyền Thú[29:408] |
| 3675 | 4 | Túi Sách Dịch Chuyển Mật Đạo 4 Giờ | mô tả | 4×Sách Dịch Chuyển Mật Đạo 4 Giờ[29:2137] |
| 3676 | 4 | Túi Quà Hoa Xuân Khoe Sắc | mô tả | 3×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 5×Lông Vũ Chúc Phúc[29:3021]; 28×Tinh Hồn Linh Giáp[29:2335]; 1×Túi Sách Kỹ Năng[29:5282]; 1×Kim Cương Điểm Thưởng (Nhỏ)[29:2792] |
| 3682 | 1 | Túi Quà Bông Gòn (15 Ngày) | mô tả | 1×Bông Gòn Nhỏ (15 Ngày)[19:1851] |
| 3683 | 1 | Túi Quà Thảm Ma Pháp (30 Ngày) | mô tả | 1×Thảm Ma Pháp (30 Ngày)[19:1347] |
| 3684 | 1 | Túi Quà Xe Trượt Giáng Sinh (30 Ngày) | mô tả | 1×Xe Trượt Giáng Sinh (30 Ngày)[19:1641] |
| 3685 | 1 | Túi Quà Giáng Sinh (15 Ngày) | mô tả | 1×Thời Trang Giáng Sinh (15 Ngày)[19:1636] |
| 3686 | 1 | Túi Quà Xì - Tin (15 Ngày) | mô tả | 1×Thời Trang Xì - tin (15 Ngày)[19:1852] |
| 3687 | 1 | Túi Quà Học Sinh (15 Ngày) | mô tả | 1×Thời Trang Học Sinh (15 ngày)[19:1432] |
| 3688 | 1 | Túi Quà Giáng Sinh (30 Ngày) | mô tả | 1×Thời Trang Giáng Sinh (30 Ngày)[19:1637] |
| 3691 | 2 | Túi Quà Thần Thú Tím | mô tả | chọn 1×Đại Thánh Chí Tôn[12:2145] q19; chọn 1×Momo[12:776] q19; chọn 1×Hoàng Tử Thiên Sứ[12:721] q19; chọn 1×Kim Hổ[12:735] q19; chọn 1×Thỏ Baby[12:903] q19; chọn 1×Nhím Xanh[12:876] q19; chọn 1×Công Chúa Ác Ma[12:722] q19; chọn 1×Kỳ Kỳ[12:1270] q19; chọn 1×Hắc Nhân Mã[12:1672] q19; chọn 1×Võ Sĩ Shiba[12:2246] q19; chọn 1×Burin[12:2249] q19 |
| 3692 | 4 | Túi Quà Mãn Thành Phong Vũ | mô tả | 3×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 3×Lông Vũ Chúc Phúc[29:3021]; 3×Tinh Vũ Chi Thược[29:2965]; 20×Lông Vũ Ngũ Sắc[29:3677]; 5×Túi Quà Lông Vũ Cấp 4[29:3428] |
| 3693 | 4 | Túi Quà Lưu Quang Phi Vũ | mô tả | 24×Tinh Hồn Linh Giáp[29:2335]; 2×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 3×Nội Đơn Huyền Thú[29:408]; 3×Nội Đơn Chúc Phúc[29:2276]; 2×Sách Huấn Luyện Pet Cao Cấp[29:1367] |
| 3723 | 3 | Túi Quà Công Chúa Ác Ma Tím | mô tả | 1×Công Chúa Ác Ma[12:722] q19 |
| 3731 | 3 | Túi Quà Bạo Liệt Long Cam | mô tả | 1×Bạo Liệt Long[12:824] q25 |
| 3732 | 3 | Túi Quà Hỏa Cơ Giáp Cam | mô tả | 1×Hỏa Cơ Giáp[12:1120] q25 |
| 3733 | 3 | Túi Quà Thợ Săn Eskimos Cam | mô tả | 1×Thợ Săn Eskimos[12:1000] q25 |
| 3734 | 3 | Túi Quà Bàng Thạch Long Cam | mô tả | 1×Bàn Thạch Long[12:1115] q25 |
| 3735 | 3 | Túi Quà Ma Thạch Tượng Cam | mô tả | 1×Ma Thạch Tượng[12:1122] q25 |
| 3751 | 3 | Túi Quà Nấm Điện Tím | mô tả | 1×Nấm Điện[12:953] q19 |
| 3752 | 3 | Túi Quà Tinh Linh Hộ Thú Tím | mô tả | 1×Tinh Linh Hộ Thú[12:447] q19 |
| 3753 | 4 | Túi Quà Ngũ Sắc Rực Rỡ | mô tả | 24×Tinh Hồn Linh Giáp[29:2335]; 2×Túi Quà Mệnh Hồn Cao Cấp[29:3719]; 2×Chìa Khóa Thủy Tinh[29:3724]; 1×Chìa Khóa Nguyệt Quang[29:3477]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 3×Nội Đơn Huyền Thú[29:408] |
| 3754 | 4 | Túi Quà Phồn Hoa Rực Rỡ | mô tả | 12×Tinh Hồn Linh Giáp[29:2335]; 2×Lông Vũ Chúc Phúc[29:3021]; 2×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 3755 | 2 | Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển | mô tả | chọn 1×Ma Tâm Cao Cấp[29:3467]; chọn 1×Man Lực Cao Cấp[29:3468]; chọn 1×Thuấn Ảnh Cao Cấp[29:3469]; chọn 1×Trì Độn Cao Cấp[29:3466]; chọn 1×Thần Thánh Phủ Định Cao Cấp[29:2709] |
| 3813 | 4 | Túi Quà Điểu Ngữ Hoa Hương | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 3×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 3×Chìa Khóa Thủy Tinh[29:3724]; 3×Chìa Khóa Tẩy Luyện[29:3761]; 1×Huy Chương ‘Hào Khí Ngất Trời‘[29:3814] |
| 3834 | 4 | Túi Quà Nghĩa Nặng Tình Thâm | mô tả | 2×Túi Quà Chìa Khóa[29:3837]; 2×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 3×Lông Vũ Chúc Phúc[29:3021]; 2×Túi Quà Lông Vũ Cấp 4[29:3428]; 12×Tinh Hồn Linh Giáp[29:2335]; 2×Long Diên Hương (40 cái)[29:2914]; 2×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 3×Linh Hồn Thạch Đặc Cấp[29:1662] |
| 3836 | 2 | Túi Quà Mộng Mơ | mô tả | chọn 1×Túi Quà Thần Thú Tím[29:3691]; chọn 1×Túi Quà Cánh Tím[29:3377] |
| 3837 | 2 | Túi Quà Chìa Khóa | mô tả | chọn 1×Chìa Khóa Thủy Tinh[29:3724]; chọn 1×Chìa Khóa Linh Vũ[29:3690]; chọn 1×Chìa Khóa Tẩy Luyện[29:3761]; chọn 1×Chìa Khóa Tinh Tú[29:3354]; chọn 1×Tinh Vũ Chi Thược[29:2965]; chọn 1×Chìa Khóa Tinh Quang[29:1460]; chọn 1×Chìa Khóa Vô Hạn[29:4872] |
| 3838 | 2 | Túi Quà Lông Vũ Cấp 5 | mô tả | chọn 1×Lông Vũ Tấn Công Vật Lý Cấp 5[29:3124]; chọn 1×Lông Vũ Tấn Công Ma Pháp Cấp 5[29:3125]; chọn 1×Lông Vũ Chính Xác Cấp 5[29:3126]; chọn 1×Lông Vũ Bạo Kích Cấp 5[29:3127]; chọn 1×Lông Vũ Phòng Ngự Cấp 5[29:3128]; chọn 1×Lông Vũ Kháng Bạo Kích Cấp 5[29:3129]; chọn 1×Lông Vũ Sinh Mệnh Cấp 5[29:3130]; chọn 1×Lông Vũ Ma Pháp Cấp 5[29:3131]; chọn 1×Lông Vũ Tốc Độ Cấp 5[29:3132]; chọn 1×Lông Vũ Miễn Tử Cấp 5[29:3133]; chọn 1×Lông Vũ Hỗn Loạn Cấp 5[29:3134]; chọn 1×Lông Vũ Thất Hồn Cấp 5[29:3135]; … (22 dòng) |
| 3839 | 4 | Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi | mô tả | 1-500×Dược Thủy Tiến Hóa Thú Cưỡi[29:3805] |
| 3845 | 4 | Túi Quà Nguyên Liệu | mô tả | rút 1×Kim Loại[29:7] q21; rút 1×Gỗ[29:18] q21; rút 1×Gỗ Tốt[29:21] q21; rút 1×Ngọc[29:22] q21; rút 1×Pha Lê[29:23] q21; rút 1×Kim Loại Hiếm[29:24] q21; rút 1×Vải Thô[29:25] q21; rút 1×Gấm Vóc[29:26] q21; rút 1×Lông Thú[29:27] q21; rút 1×Da Thú[29:28] q21 |
| 3847 | 2 | Túi Quà Pet Cam | mô tả | chọn 1×Thỏ Baby[12:903] q25; chọn 1×Momo[12:776] q25; chọn 1×Nhím Xanh[12:876] q25; chọn 1×Kim Hổ[12:735] q25; chọn 1×Công Chúa Ác Ma[12:722] q25; chọn 1×Hoàng Tử Thiên Sứ[12:721] q25; chọn 1×Kỳ Kỳ[12:1270] q25 |
| 3849 | 4 | Túi Quà Bàn Thạch Ấn Chương | mô tả | 1×Bàn Thạch Ấn Chương[19:1418] |
| 3850 | 4 | Túi Quà Tân Nguyệt Ấn Chương | mô tả | 1×Tân Nguyệt Ấn Chương[19:1427] |
| 3851 | 4 | Túi Quà Hành Giả Tượng | mô tả | 1×Hành Giả Tượng[19:1421] |
| 3852 | 4 | Túi Quà Hiền Giả Tượng | mô tả | 1×Hiền Giả Tượng[19:1426] |
| 3853 | 4 | Túi Quà Mê Thất Kính | mô tả | 1×Mê Thất Kính[19:1422] |
| 3854 | 4 | Túi Quà Hư Không Kính | mô tả | 1×Hư Không Kính[19:1425] |
| 3855 | 4 | Túi Quà Thủy Tinh La Bàn | mô tả | 1×Thủy Tinh La Bàn[19:1423] |
| 3856 | 4 | Túi Quà Vô Tượng La Bàn | mô tả | 1×Vô Tượng La Bàn[19:1424] |
| 3857 | 4 | Túi Quà Hư Không Châm | mô tả | 1×Hư Không Châm[19:1661] |
| 3858 | 4 | Túi Quà Thiên Tinh Châm | mô tả | 1×Thiên Tinh Châm[19:1662] |
| 3921 | 4 | Túi Quà Kim Phong | mô tả | 3×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 3×Túi Quà Chìa Khóa[29:3837]; 12×Tinh Hồn Linh Giáp[29:2335]; 10×Ngọc Vinh Quang[29:3816]; 5×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839]; 3×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 3922 | 4 | Túi Quà Sắc Thu | mô tả | 2×Túi Quà Chìa Khóa[29:3837]; 2×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 10×Ngọc Vinh Quang[29:3816]; 2×Lông Vũ Chúc Phúc[29:3021]; 1×Chìa Khóa Nguyệt Quang[29:3477] |
| 3942 | 2 | Túi Quà Đá Kháng | mô tả | chọn 1×Thượng Hạng Nguyệt Thạch[29:89]; chọn 1×Thượng Hạng Hỗn Thạch[29:90]; chọn 1×Thượng Hạng Mộng Thạch[29:91]; chọn 1×Thượng Hạng Tê Thạch[29:92]; chọn 1×Thượng Hạng Tỉnh Thạch[29:93]; chọn 1×Thượng Hạng Định Thạch[29:2251] |
| 3961 | 1 | Túi Quà Máy Bay Giấy | mô tả | 1×Máy Bay Giấy Hồng (30 Ngày)[19:1847] |
| 3962 | 2 | Túi Quà Sắc Cam | mô tả | chọn 1×Túi Quà Cánh Cam[29:3846]; chọn 1×Túi Quà Pet Cam[29:3847] |
| 3967 | 4 | Hộp Bánh Trung Thu | mô tả | rút 1×Bánh Trung Thu Siêu Cấp[29:1856]; rút 1×Bánh Trung Thu Hải Sản[29:1858]; rút 1×Bánh Trung Thu Nấm[29:1859]; rút 1×Bánh Trung Thu Nhân Thịt[29:1860]; rút 1×Bánh Trung Thu Quế Hoa[29:1861]; rút 1×Bánh Trung Thu Pháp Lực[29:1862]; rút 1×Bánh Trung Thu Đậu Xanh[29:3912]; rút 1×Bánh Trung Thu Nhân Táo[29:3913]; rút 1×Bánh Trung Thu Bách Quả[29:3914]; rút 1×Bánh Trung Thu Thập Cẩm[29:3915]; rút 1×Bánh Trung Thu Hoàng Gia[29:3916] |
| 3980 | 6 | Túi Quà Chân Thành | mô tả | 1×Túi Quà Cung Kính[29:3981] |
| 3981 | 4 | Túi Quà Cung Kính | mô tả | rút 1×Kết Tinh Thần Tu Cao Cấp[29:2480]; rút 1×Túi Quà Mệnh Hồn Cao Cấp[29:3719]; rút 1×Thâm Hồng Tinh[29:2331]; rút 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; rút 1×Túi Quà Kim Cương Cấp 5[29:5248]; rút 1×Mảnh Dũng Khí Chiến Hồn[29:5353]; rút 1×Thủ Phù Chiến Thú[29:5968] |
| 3982 | 4 | Túi Quà Đảnh Lễ | mô tả | rút 1×Túi Pet Xanh Dương[29:2842]; rút 1×Túi Quà Cánh Xanh Dương[29:3376]; rút 1×Tinh Hồn Linh Giáp[29:2335]; rút 1×Túi Quà Chìa Khóa[29:3837]; rút 1×Nội Đơn Huyền Thú[29:408]; rút 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; rút 1×Lông Vũ Chúc Phúc[29:3021]; rút 1×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; rút 1×Chìa Khóa Vĩnh Hằng[29:5950]; rút 1×Chìa Khóa Kỳ Linh[29:6029]; rút 1×Pha Lê Thần Giới[29:4758] |
| 3985 | 4 | Túi Quà Hoàng Kim Thánh Y | mô tả | rút 1×Hiệp Sĩ Hoàng Kim (30 Ngày)[19:1864]; rút 1×Chiến Binh Hoàng Kim (30 Ngày)[19:1913]; rút 1×Danh Y Hoàng Kim (30 Ngày)[19:1914]; rút 1×Nhạc Công Hoàng Kim (30 Ngày)[19:1915]; rút 1×Thợ Săn Hoàng Kim (30 Ngày)[19:1916]; rút 1×Xạ Thủ Hoàng Kim (30 Ngày)[19:1917] |
| 3988 | 4 | Túi Kẹo | mô tả | 1×Kẹo HalloWeen[29:3550] |
| 3993 | 4 | Túi Quà Nhu Tình Tựa Thủy | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 3×Túi Quà Chìa Khóa[29:3837]; 5×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839]; 3×Linh Hồn Thạch Đặc Cấp[29:1662]; 20×Ngọc Vinh Quang[29:3816]; 5×Bùa Cầu Nguyện[29:3911]; 2×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 3994 | 4 | Túi Quà Nhiệt Huyết Tuổi Trẻ | mô tả | 24×Tinh Hồn Linh Giáp[29:2335]; 2×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 3×Nội Đơn Huyền Thú[29:408]; 3×Lông Vũ Chúc Phúc[29:3021]; 1×Long Diên Hương (20 cái)[29:2913]; 10×Dược Thủy Sức Sống[29:2797]; 3×Chìa Khóa Tinh Tú[29:3354] |
| 4053 | 2 | Túi Quà Hoàng Kim Thánh Y (Tự Chọn) | mô tả | chọn 1×Hiệp Sĩ Hoàng Kim (30 Ngày)[19:1864]; chọn 1×Chiến Binh Hoàng Kim (30 Ngày)[19:1913]; chọn 1×Danh Y Hoàng Kim (30 Ngày)[19:1914]; chọn 1×Nhạc Công Hoàng Kim (30 Ngày)[19:1915]; chọn 1×Thợ Săn Hoàng Kim (30 Ngày)[19:1916]; chọn 1×Xạ Thủ Hoàng Kim (30 Ngày)[19:1917] |
| 4057 | 4 | Túi Quà Tiêu Diêu Phù Cao Cấp | mô tả | 1×Tiêu Diêu Phù Cao Cấp (15 ngày)[29:2949] |
| 4100 | 2 | Túi Quà Tranh Bá Phi Hành | mô tả | chọn 1×Chổi Phi Thiên (7 Ngày)[19:1640]; chọn 1×Phi Thuyền Ngân Hà (7 ngày)[19:1713]; chọn 1×Ma Lực Phi Thiên (7 Ngày)[19:1829]; chọn 1×Quạt Ba Tiêu (7 Ngày)[19:1922] |
| 4161 | 4 | Túi Quà Thủ Hộ Kỷ Niệm | mô tả | 1×Thu Thập Hộ Thủ VIP[19:1127] |
| 4166 | 4 | Túi Quà Mùa Đông Giá Rét | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 1×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Mộng Mơ[29:3836]; 1×Túi Quà Lông Vũ Cấp 5[29:3838]; 20×Ngọc Vinh Quang[29:3816]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 1×Tinh Hồn Chi Thực[29:3984]; 5×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839]; 2×Túi Quà Mệnh Hồn Cao Cấp[29:3719]; 3×Túi Quà Chìa Khóa[29:3837] |
| 4180 | 3 | Túi Quà Tộc Navi | tên túi | 1×Tộc Navi[12:731] q25 |
| 4190 | 3 | Túi Quà Hắc Nhân Mã | mô tả | 1×Hắc Nhân Mã[12:1672] q15; +5.00% 1×Đôi Cánh Thần Kỳ[29:4191] |
| 4595 | 4 | Túi Thiên Phú Thạch Lam | mô tả | 1×Mảnh Vỡ Anh Hồn[29:4591] |
| 4596 | 4 | Túi Thiên Phú Thạch Tím | mô tả | 1×Đá Anh Hồn[29:4592] |
| 4598 | 3 | Túi Quà Hắc Nhân Mã Cam | mô tả | 1×Hắc Nhân Mã[12:1672] q23 |
| 4599 | 3 | Túi Quà Hắc Nhân Mã Lam Cực Đại | mô tả | 12×Hắc Nhân Mã[12:1672] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 4600 | 4 | Túi Quà Cúp Thủy Tinh | mô tả | rút 1×Cúp Thủy Tinh “Trầm Ngư Lạc Nhạn“[29:1290]; rút 1×Cúp Thủy Tinh “Thiên Hạ Chi Nhân“[29:1292] |
| 4601 | 4 | Túi Quà Thời Trang Vô Ưu | mô tả | rút 1×Thời Trang Quản Gia[19:1969]; rút 1×Cô Bé Quàng Khăn Đỏ[19:1970] |
| 4603 | 1 | Túi Quà Đồng Đăng Vân | mô tả | 1×Cân Đẩu Vân (15 ngày)[19:1703] |
| 4604 | 3 | Túi Quà Hắc Nhân Mã Lam | mô tả | 1×Hắc Nhân Mã[12:1672] q15 |
| 4605 | 3 | Túi Quà Nai Xanh Cam (Xảo) | mô tả | 1×Nai Xanh[12:1671] q25 |
| 4607 | 3 | Túi Quà Kỳ Kỳ Cực Đại | mô tả | 12×Kỳ Kỳ[12:1270] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 4609 | 4 | Linh Phiến Bạo Kích Phù (50 Cái) | mô tả | 50×Linh Phiến Bạo Kích Phù[29:3628] |
| 4610 | 4 | Ngọc Vinh Quang (10 Viên) | mô tả | 10×Ngọc Vinh Quang[29:3816] |
| 4611 | 4 | Đá Tẩy Luyện (100 Viên) | mô tả | 100×Đá Tẩy Luyện[29:3740] |
| 4645 | 3 | Túi Quà Hắc Nhân Mã Tím (1 Sao) | mô tả | 1×Hắc Nhân Mã[12:1672] q20 |
| 4646 | 3 | Túi Quà Hắc Nhân Mã Tím (2 Sao) | mô tả | 1×Hắc Nhân Mã[12:1672] q20 |
| 4647 | 3 | Túi Quà Hắc Nhân Mã Tím (3 Sao) | mô tả | 1×Hắc Nhân Mã[12:1672] q19 |
| 4648 | 3 | Túi Quà Linh Long Tím | mô tả | 1×Linh Long[12:902] q19 |
| 4649 | 3 | Túi Quà Tiểu Linh Long Tím | mô tả | 1×Tiểu Linh Long[12:921] q19 |
| 4650 | 3 | Túi Quà Kỳ Kỳ Tím | mô tả | 1×Kỳ Kỳ[12:1270] q19 |
| 4651 | 3 | Túi Quà Kim Hổ Tím | mô tả | 1×Kim Hổ[12:735] q19 |
| 4655 | 3 | Túi Quà Thỏ Baby Tím | mô tả | 1×Thỏ Baby[12:903] q19 |
| 4656 | 3 | Túi Quà Momo Tím | mô tả | 1×Momo[12:776] q19 |
| 4657 | 3 | Túi Quà Nhím Xanh Tím | mô tả | 1×Nhím Xanh[12:876] q19 |
| 4658 | 3 | Túi Quà Công Chúa Ác Ma Tím | mô tả | 1×Công Chúa Ác Ma[12:722] q19 |
| 4659 | 3 | Túi Quà Hoàng Tử Thiên Sứ Tím | mô tả | 1×Hoàng Tử Thiên Sứ[12:721] q19 |
| 4660 | 3 | Túi Quà Dứa Mật Tím | mô tả | 1×Dứa Mật[12:488] q19 |
| 4661 | 3 | Túi Quà May Rủi | mô tả | rút 1×Thỏ Baby[12:903] q19; rút 1×Momo[12:776] q19; rút 1×Nhím Xanh[12:876] q19; rút 1×Kim Hổ[12:735] q19; rút 1×Công Chúa Ác Ma[12:722] q19; rút 1×Hoàng Tử Thiên Sứ[12:721] q19; rút 1×Kỳ Kỳ[12:1270] q19 |
| 4687 | 1 | Túi Quà Thời Trang Băng Tuyết Kỳ Duyên | mô tả | 2×Thời Trang Băng Tuyết Kỳ Duyên (30 Ngày)[19:1952] |
| 4718 | 4 | Túi Quà Ngọc Thụ Lâm Phong | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 3×Linh Hồn Thạch Đặc Cấp[29:1662]; 1×Hoàn Mỹ Thần Thạch[29:63]; 6×Mảnh Vỡ Ấn Thạch[29:4674]; 3×Lông Vũ Chúc Phúc[29:3021]; 1×Ấn Chương Đấu Pet[29:4162]; 3×Túi Thiên Phú Thạch Tím[29:4596]; 2×Nội Đơn Huyền Thú[29:408]; 3×Túi Quà Lông Vũ Cấp 4[29:3428] |
| 4719 | 4 | Túi Quà Quân Lâm Thiên Hạ | mô tả | 28×Tinh Hồn Linh Giáp[29:2335]; 1×Túi Quà Mộng Mơ[29:3836]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 3×Túi Quà Chìa Khóa[29:3837]; 3×Ngọc Vinh Quang (10 Viên)[29:4610]; 70×Linh Phiến Bạo Kích Phù[29:3628]; 3×Tinh Hồn Chi Thực[29:3984]; 3×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 1×Túi Quà Mệnh Hồn Kinh Điển Mới[29:4720]; 1×Huy Chương Thần Thánh Bất Tử[29:2971]; 10×Bùa Cầu Nguyện[29:3911] |
| 4746 | 4 | Túi Quà Thành Tựu Rèn Luyện (1-4) | mô tả | 1×Huy Chương Quân Đoàn[29:4134]; 1×Chìa Khóa Thủy Tinh[29:3724] |
| 4747 | 4 | Túi Quà Thành Tựu Rèn Luyện (1-5) | mô tả | 2×Huy Chương Quân Đoàn[29:4134]; 1×Chìa Khóa Thủy Tinh[29:3724] |
| 4785 | 2 | Túi Quà Huy Chương Cuồng Chiến | mô tả | chọn 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967]; chọn 1×Huy Chương ‘Vua Pháp Thuật Mến Yêu‘[29:3757]; chọn 1×Huy Chương ”Hạnh Phúc Trăm Năm”[29:3896]; chọn 1×Huy Chương ‘Hào Khí Ngất Trời‘[29:3814] |
| 4786 | 2 | Túi Quà Thú Ảo Hóa Cam | mô tả | chọn 1×Ma Thạch Tượng[12:1122] q25; chọn 1×Hỏa Cơ Giáp[12:1120] q25; chọn 1×Bạo Liệt Long[12:824] q25; chọn 1×Thợ Săn Eskimos[12:1000] q25; chọn 1×Bàn Thạch Long[12:1115] q25 |
| 4787 | 2 | Túi Quà Sách Kỹ Năng Cấm | mô tả | chọn 1×Cấm Kỵ - Tài[29:4770]; chọn 1×Cấm Kỵ - Diệt[29:4772]; chọn 1×Cấm Kỵ - Giải[29:4773]; chọn 1×Cấm Kỵ - Tán[29:4774]; chọn 1×Mật Thư - Thần Ảnh[29:4767]; chọn 1×Mật Thư - Khải Thị[29:4768] |
| 4788 | 2 | Túi Quà Quái Thú Hủy Diệt | mô tả | chọn 1×Thánh Thú Hủy Diệt - Nộ[29:4775]; chọn 1×Thánh Thú Hủy Diệt - Tiếu[29:4776] |
| 4792 | 4 | Túi Quà Kiêu Dương Như Hỏa | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 5×Đá Anh Hồn[29:4592]; 5×Mảnh Vỡ Ấn Thạch[29:4674]; 1×Lông Vũ Tốc Độ Cấp 5[29:3132]; 1×Quả Linh Tê[29:4029]; 1×Tinh Hồn Chi Thực[29:3984]; 3×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 1×Túi Quà Mỹ Vị[29:3900]; 50×Pha Lê Thần Giới[29:4758]; 1×Túi Thiên Phú Thạch Cam[29:4597] |
| 4793 | 4 | Túi Quà Tinh Hồn Thạch | mô tả | 100×Tinh Hồn Thạch[29:3228] |
| 4816 | 1 | Túi Quà Thời Trang Thần Kỳ Hiệp Lữ | mô tả | 1×Thời Trang Thần Kỳ Hiệp Lữ (30 Ngày)[19:1924] |
| 4817 | 2 | Túi Quà Thần Thú Xanh Dương | mô tả | chọn 1×Thỏ Baby[12:903] q14; chọn 1×Momo[12:776] q14; chọn 1×Nhím Xanh[12:876] q14; chọn 1×Kim Hổ[12:735] q14; chọn 1×Công Chúa Ác Ma[12:722] q14; chọn 1×Hoàng Tử Thiên Sứ[12:721] q14; chọn 1×Kỳ Kỳ[12:1270] q14; chọn 1×Hắc Nhân Mã[12:1672] q14; chọn 1×Đại Thánh Chí Tôn[12:2145] q14 |
| 4818 | 1 | Túi Quà Thời Trang Brazil (30 Ngày) | mô tả | 1×Thời Trang Brazil (30 Ngày)[19:1955] |
| 4819 | 1 | Túi Quà Thời Trang Bikini (30 Ngày) | mô tả | 1×Thời Trang Bikini (30 Ngày)[19:1953] |
| 4820 | 1 | Túi Quà Xe Bay Ếch Xanh (30 Ngày) | mô tả | 1×Xe Bay Ếch Xanh (30 Ngày)[19:1959] |
| 4821 | 1 | Túi Quà Hỏa Phụng Hoàng (30 Ngày). | mô tả | 1×Hỏa Phụng Hoàng (30 Ngày)[19:1633] |
| 4822 | 1 | Túi Quà Phi Long (30 Ngày) | mô tả | 1×Phi Long (30 Ngày)[19:1628] |
| 4823 | 1 | Túi Quà Ngựa Một Sừng (30 Ngày). | mô tả | 1×Ngựa Một Sừng (30 Ngày)[19:1627] |
| 4824 | 1 | Túi Quà Furi (30 Ngày) | mô tả | 1×Furi (30 ngày)[19:1805] |
| 4825 | 1 | Túi Quà Máy Bay Giấy Xanh (30 Ngày) | mô tả | 1×Máy Bay Giấy Xanh (30 Ngày)[19:1846] |
| 4826 | 1 | Túi Quà Máy Bay Giấy Hồng (30 Ngày). | mô tả | 1×Máy Bay Giấy Hồng (30 Ngày)[19:1847] |
| 4827 | 1 | Túi Quà Băng Tuyết Kỳ Duyên (30 Ngày) | mô tả | 1×Thời Trang Băng Tuyết Kỳ Duyên (30 Ngày)[19:1952] |
| 4840 | 3 | Túi Quà Dê Con II | mô tả | 1×Dê Con II[12:728] q15 |
| 4846 | 1 | Túi Quà Thời Trang Punk Rock | mô tả | 1×Thời Trang Punk Rock[19:1998] |
| 4847 | 4 | Túi Quà Hỗn Độn Kính | mô tả | 1×Hỗn Độn Kính[19:1429] |
| 4848 | 4 | Túi Quà Quang Diệu Châm | mô tả | 1×Quang Diệu Châm[19:1663] |
| 4849 | 4 | Túi Quà Diễm Dương Ấn Chương | mô tả | 1×Diễm Dương Ấn Chương[19:1431] |
| 4850 | 4 | Túi Quà Thánh Giả Tượng | mô tả | 1×Thánh Giả Tượng[19:1430] |
| 4851 | 4 | Túi Quà Hỗn Thiên La Bàn | mô tả | 1×Hỗn Thiên La Bàn[19:1428] |
| 4853 | 4 | Túi Quà Liệt Nhật Trung Thiên | mô tả | 2×Túi Quà Đá Kháng Hoàn Mỹ[29:4750]; 7×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839]; 3×Quả Linh Tê[29:4029]; 2×Long Diên Hương (60 cái)[29:2915] |
| 4854 | 4 | Túi Quà Đào Hồng Liễu Lục | mô tả | 1×Lông Vũ Sinh Mệnh Cấp 4[29:3108]; 45×Lông Vũ Phượng Hoàng[29:2937]; 3×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 3×Lông Vũ Chúc Phúc[29:3021]; 2×Túi Quà Lông Vũ Cấp 5[29:3838] |
| 4855 | 4 | Túi Quà Lôi Điểu | mô tả | 1×Túi Quà EXP Mệnh Hồn Cao Cấp[29:4857]; 3×Nội Đơn Huyền Thú[29:408]; 3×Nội Đơn Chúc Phúc[29:2276]; 2×Ấn Chương Đấu Pet[29:4162]; 3×Đá May Mắn Cam[29:2326]; 3×Tinh Hồn Chi Thực[29:3984] |
| 4856 | 4 | Túi Quà Pha Lê Thần Giới (50 Cái) | mô tả | 50×Pha Lê Thần Giới[29:4758] |
| 4858 | 4 | Pha Lê Thần Giới (10 Cái) | mô tả | 10×Pha Lê Thần Giới[29:4758] |
| 4859 | 4 | Pha Lê Thần Giới (20 Cái) | mô tả | 20×Pha Lê Thần Giới[29:4758] |
| 4860 | 4 | Pha Lê Thần Giới (30 Cái) | mô tả | 30×Pha Lê Thần Giới[29:4758] |
| 4861 | 4 | Pha Lê Thần Giới (40 Cái) | mô tả | 40×Pha Lê Thần Giới[29:4758] |
| 4862 | 4 | Túi Quà Đá Ma Mắn Cam | mô tả | 8×Đá May Mắn Cam[29:2326] |
| 4863 | 4 | Bụi Vô Hạn (10) | mô tả | 10×Bụi Vô Hạn[29:4841] |
| 4864 | 4 | Bụi Vô Hạn (20) | mô tả | 20×Bụi Vô Hạn[29:4841] |
| 4865 | 4 | Bụi Vô Hạn (30) | mô tả | 30×Bụi Vô Hạn[29:4841] |
| 4866 | 4 | Bụi Vô Hạn (40) | mô tả | 40×Bụi Vô Hạn[29:4841] |
| 4867 | 4 | Bụi Vô Hạn (50) | mô tả | 50×Bụi Vô Hạn[29:4841] |
| 4868 | 4 | Bụi Vô Hạn (35) | mô tả | 35×Bụi Vô Hạn[29:4841] |
| 4869 | 4 | Bụi Vô Hạn (60) | mô tả | 60×Bụi Vô Hạn[29:4841] |
| 4870 | 4 | Bụi Vô Hạn (80) | mô tả | 80×Bụi Vô Hạn[29:4841] |
| 4871 | 4 | Bụi Vô Hạn (1000) | mô tả | 1000×Bụi Vô Hạn[29:4841] |
| 4874 | 2 | Túi Quà Công Thức Nấu Ăn Cấp 4 | mô tả | chọn 1×Sách Dạy Nấu Thịt Xào[29:2459]; chọn 1×Sách Dạy Nấu Canh Thập Cẩm[29:2460]; chọn 1×Sách Dạy Nấu Xúc Xích Loại 1[29:2461]; chọn 1×Sách Dạy Nấu Cá Trích Hầm[29:2631]; chọn 1×Sách Dạy Nấu Cá Trích Đông[29:2711]; chọn 1×Công Thức Tứ Phương Linh Động Hoàn[29:2474]; chọn 1×Công Thức Khu Thiên Tán[29:2475] |
| 4877 | 1 | Túi Quà Cá Vàng Ngân Hà | mô tả | 1×Cá Vàng Ngân Hà[19:1999] |
| 4881 | 4 | Túi Quà Đối Tửu Đương Ca | mô tả | 1×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà EXP Mệnh Hồn Cao Cấp[29:4857]; 2×Bụi Vô Hạn (50)[29:4867]; 2×Nội Đơn Huyền Thú[29:408]; 2×Nội Đơn Chúc Phúc[29:2276]; 1×Lông Vũ Bạo Kích Cấp 4[29:3105]; 1×Túi Quà Mộng Mơ[29:3836] |
| 4882 | 1 | Túi Quà Furi (15 Ngày) | mô tả | 1×Furi (15 ngày)[19:1804] |
| 4888 | 3 | Túi Quà Xích Luyện Phi Mã | mô tả | 1×Xích Luyện Phi Mã  【Tiến Hóa】[12:1675] q15 |
| 4890 | 2 | Túi Quà Tẩy Tủy Đan | mô tả | chọn 1×Tẩy Tủy Đan Sức Mạnh[29:275]; chọn 1×Tẩy Tủy Đan Nhanh Nhẹn[29:276]; chọn 1×Tẩy Tủy Đan Thể Chất[29:277]; chọn 1×Tẩy Tủy Đan Trí Lực[29:278]; chọn 1×Tẩy Tủy Đan Tinh Thần[29:279] |
| 4891 | 2 | Túi Quà Bảo Thạch Thượng Hạng | mô tả | chọn 1×Thượng Hạng Mệnh Thạch[29:55]; chọn 1×Thượng Hạng Trí Thạch[29:56]; chọn 1×Thượng Hạng Lực Thạch[29:57]; chọn 1×Thượng Hạng Thần Thạch[29:58]; chọn 1×Thượng Hạng Xảo Thạch[29:59]; chọn 1×Thượng Hạng Nguyệt Thạch[29:89]; chọn 1×Thượng Hạng Hỗn Thạch[29:90]; chọn 1×Thượng Hạng Mộng Thạch[29:91]; chọn 1×Thượng Hạng Tê Thạch[29:92]; chọn 1×Thượng Hạng Tỉnh Thạch[29:93]; chọn 1×Thượng Hạng Hỏa Thạch[29:94]; chọn 1×Thượng Hạng Bích Thạch[29:95]; … (14 dòng) |
| 4908 | 4 | Túi Quà Hỗn Thiên La Bàn (KK) | mô tả | 1×Hỗn Thiên La Bàn[19:1428] |
| 4909 | 4 | Túi Quà Thánh Giả Tượng (KK) | mô tả | 1×Thánh Giả Tượng[19:1430] |
| 4910 | 4 | Túi Quà Diễm Dương Ấn Chương (KK) | mô tả | 1×Diễm Dương Ấn Chương[19:1431] |
| 4911 | 4 | Túi Quà Quang Diệu Châm (KK) | mô tả | 1×Quang Diệu Châm[19:1663] |
| 4912 | 4 | Túi Quà Hỗn Độn Kính (KK) | mô tả | 1×Hỗn Độn Kính[19:1429] |
| 4914 | 1 | Túi Quà Thời Trang Hoàng Gia (30 Ngày) | mô tả | 1×Thời Trang Hoàng Gia[19:2048] |
| 4915 | 1 | Túi Quà Thời Trang Giải 1 | tên túi | 1×Thời Trang Giải 1 (90 Ngày)[19:2005] |
| 4916 | 1 | Túi Quà Thời Trang Giải 2 | tên túi | 1×Thời Trang Giải 2 (90 Ngày)[19:2006] |
| 4917 | 1 | Túi Quà Thời Trang Giải 3 | tên túi | 1×Thời Trang Giải 3 (90 Ngày)[19:2007] |
| 4918 | 1 | Túi Quà Thời Trang Arale Đỏ | mô tả | 1×Thời Trang Arale Đỏ[19:2045] |
| 4919 | 1 | Túi Quà Thời Trang Arale Hồng | mô tả | 1×Thời Trang Arale Hồng[19:2044] |
| 4924 | 2 | Túi Quà Tự Chọn Lông Vũ Cấp 4 | tên túi | chọn 1×Lông Vũ Tấn Công Vật Lý Cấp 4[29:3102]; chọn 1×Lông Vũ Tấn Công Ma Pháp Cấp 4[29:3103]; chọn 1×Lông Vũ Chính Xác Cấp 4[29:3104]; chọn 1×Lông Vũ Bạo Kích Cấp 4[29:3105]; chọn 1×Lông Vũ Phòng Ngự Cấp 4[29:3106]; chọn 1×Lông Vũ Kháng Bạo Kích Cấp 4[29:3107]; chọn 1×Lông Vũ Sinh Mệnh Cấp 4[29:3108]; chọn 1×Lông Vũ Ma Pháp Cấp 4[29:3109]; chọn 1×Lông Vũ Tốc Độ Cấp 4[29:3110]; chọn 1×Lông Vũ Miễn Tử Cấp 4[29:3111]; chọn 1×Lông Vũ Hỗn Loạn Cấp 4[29:3112]; chọn 1×Lông Vũ Thất Hồn Cấp 4[29:3113]; … (22 dòng) |
| 4925 | 4 | Túi Quà Hỗn Độn Ma Tinh (120) | mô tả | 120×Hỗn Độn Ma Tinh[29:4913] |
| 4939 | 4 | Túi Quà Tiêu Diêu Phù Cao Cấp (1 Ngày) | mô tả | 1×Tiêu Diêu Phù Cao Cấp (1 Ngày)[29:4942] |
| 4940 | 4 | Túi Quà Tiêu Diêu Phù Cao Cấp (12 Giờ) | mô tả | 1×Tiêu Diêu Phù Cao Cấp (12 Giờ)[29:4941] |
| 4943 | 4 | Túi Quà Hỗn Độn Ma Tinh (10) | mô tả | 10×Hỗn Độn Ma Tinh[29:4913] |
| 4944 | 4 | Túi Quà Hỗn Độn Ma Tinh (20) | mô tả | 20×Hỗn Độn Ma Tinh[29:4913] |
| 4945 | 4 | Túi Quà Hỗn Độn Ma Tinh (40) | mô tả | 40×Hỗn Độn Ma Tinh[29:4913] |
| 4946 | 4 | Túi Quà Hỗn Độn Ma Tinh (60) | mô tả | 60×Hỗn Độn Ma Tinh[29:4913] |
| 4947 | 4 | Bụi Vô Hạn (180) | mô tả | 180×Bụi Vô Hạn[29:4841] |
| 4960 | 4 | Túi Quà Pha Lê Lớn | mô tả | 50000×Pha Lê[29:23] |
| 4961 | 2 | Túi Quà Tân Huy Chương (3 Ngày) | tên túi | chọn 1×Huy Chương Viên Ngọc Tri Thức (3 Ngày)[29:4950]; chọn 1×Huy Chương Người Tiên Phong (3 Ngày)[29:4953]; chọn 1×Huy Chương Ý Chí Kiên Cường (3 Ngày)[29:4956]; chọn 1×Huy Chương Vô Kiên Bất Diệt (3 Ngày)[29:4959] |
| 4962 | 2 | Túi Quà Tân Huy Chương (7 Ngày) | tên túi | chọn 1×Huy Chương Viên Ngọc Tri Thức (7 Ngày)[29:4949]; chọn 1×Huy Chương Người Tiên Phong (7 Ngày)[29:4952]; chọn 1×Huy Chương Ý Chí Kiên Cường (7 Ngày)[29:4955]; chọn 1×Huy Chương Vô Kiên Bất Diệt (7 Ngày)[29:4958] |
| 4963 | 2 | Túi Quà Tân Huy Chương (30 Ngày) | tên túi | chọn 1×Huy Chương Viên Ngọc Tri Thức (30 Ngày)[29:4948]; chọn 1×Huy Chương Người Tiên Phong (30 Ngày)[29:4951]; chọn 1×Huy Chương Ý Chí Kiên Cường (30 Ngày)[29:4954]; chọn 1×Huy Chương Vô Kiên Bất Diệt (30 Ngày)[29:4957] |
| 4964 | 2 | Túi Quà Thánh Thú Thủ Hộ | mô tả | chọn 1×Thánh Thú Hủy Diệt - Cương[29:4777]; chọn 1×Thánh Thú Hủy Diệt - Linh[29:4778]; chọn 1×Thánh Thú Hủy Diệt - Bích[29:4779] |
| 4965 | 2 | Túi Quà Thánh Thú Viễn Cổ | mô tả | chọn 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; chọn 1×Túi Quà Thánh Thú Thủ Hộ[29:4964] |
| 4970 | 2 | Túi Quà Phi Hành Hy Hữu | mô tả | chọn 1×Xe Bay Ếch Xanh (30 Ngày)[19:1959]; chọn 1×Máy Bay Giấy Xanh (30 Ngày)[19:1846]; chọn 1×Máy Bay Giấy Hồng (30 Ngày)[19:1847]; chọn 1×Furi (30 ngày)[19:1805]; chọn 1×Phi Long (30 Ngày)[19:1628]; chọn 1×Ngựa Một Sừng (30 Ngày)[19:1627]; chọn 1×Hỏa Phụng Hoàng (30 Ngày)[19:1633] |
| 4971 | 4 | Quả Linh Tê (10) | mô tả | 10×Quả Linh Tê[29:4029] |
| 4972 | 4 | Tinh Hồn Chi Thực (10) | mô tả | 10×Tinh Hồn Chi Thực[29:3984] |
| 4973 | 4 | Tinh Hoa Tự Nhiên (10) | mô tả | 10×Tinh Hoa Tự Nhiên[29:4054] |
| 4974 | 4 | Nguyên Tố Quả Thực (10) | mô tả | 10×Nguyên Tố Quả Thực[29:3815] |
| 4975 | 4 | Đá Anh Hồn (10) | mô tả | 10×Đá Anh Hồn[29:4592] |
| 4981 | 6 | Túi Quà Đặc Quyền Mệnh Hồn Cao Cấp | mô tả | 3×Túi Quà Mệnh Hồn Cao Cấp[29:3719] |
| 4982 | 4 | Túi Quà Đặc Quyền Tinh Tú | mô tả | 160×Hoa Tinh Tú[29:3315] |
| 4983 | 4 | Túi Quà Đặc Quyền Thăng Tinh Thạch | mô tả | 300×Thăng Tinh Thạch[29:5] |
| 4984 | 4 | Túi Quà Đặc Quyền Đá Tẩy Luyện | mô tả | 30×Đá Tẩy Luyện[29:3740] |
| 4985 | 4 | Túi Quà Đặc Quyền Tinh Hồn Linh Giáp | mô tả | 3×Tinh Hồn Linh Giáp[29:2335] |
| 4986 | 4 | Túi Quà Đặc Quyền Kim Phiếu | mô tả | 300×Kim Phiếu[30:4] |
| 4987 | 4 | Túi Quà Tiêu Diêu Phù Cao Cấp. | mô tả | 1×Tiêu Diêu Phù Cao Cấp (15 ngày)[29:2949] |
| 4989 | 1 | Túi Quà Thời Trang Wonderland (30 Ngày) | tên túi | 1×Thời Trang Wonderland (30 Ngày)[19:2021] |
| 4990 | 1 | Túi Quà Thời Trang Tân Xuân (30 Ngày) | tên túi | 1×Thời Trang Tân Xuân (30 Ngày)[19:2023] |
| 4991 | 1 | Túi Quà Thời Trang Dạ Tiệc (30 Ngày) | tên túi | 1×Thời Trang Dạ Tiệc (30 Ngày)[19:2025] |
| 4992 | 1 | Túi Quà Thời Trang Wonderland (15 Ngày) | tên túi | 1×Thời Trang Wonderland (15 Ngày)[19:2022] |
| 4993 | 1 | Túi Quà Thời Trang Tân Xuân (15 Ngày) | tên túi | 1×Thời Trang Tân Xuân (15 Ngày)[19:2024] |
| 4994 | 1 | Túi Quà Thời Trang Dạ Tiệc (15 Ngày) | tên túi | 1×Thời Trang Dạ Tiệc (15 Ngày)[19:2026] |
| 4997 | 4 | Túi Quà Quang Minh Tự Tiễn | mô tả | 3×Túi Quà Chìa Khóa[29:3837]; 3×Tinh Hoa Tự Nhiên[29:4054]; 20×Ngọc Vinh Quang[29:3816]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5002 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 60 | mô tả | 50×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Tiểu Ngạch Cấp 65[29:5003] |
| 5003 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 65 | mô tả | 50×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Tiểu Ngạch Cấp 70[29:5004] |
| 5004 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 70 | mô tả | 100×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Tiểu Ngạch Cấp 75[29:5005] |
| 5005 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 75 | mô tả | 100×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Tiểu Ngạch Cấp 80[29:5006] |
| 5006 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 80 | mô tả | 150×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Tiểu Ngạch Cấp 85[29:5007] |
| 5007 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 85 | mô tả | 150×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Tiểu Ngạch Cấp 90[29:5008] |
| 5008 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 90 | mô tả | 150×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Tiểu Ngạch Cấp 95[29:5009] |
| 5009 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 95 | mô tả | 200×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Tiểu Ngạch Cấp 100[29:5010] |
| 5010 | 4 | Túi Quà Chiêu Tài Tiểu Ngạch Cấp 100 | mô tả | 400×Kim Phiếu[30:4] |
| 5011 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 60 | mô tả | 400×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Đại Ngạch Cấp 65[29:5012] |
| 5012 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 65 | mô tả | 600×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Đại Ngạch Cấp 70[29:5013] |
| 5013 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 70 | mô tả | 600×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Đại Ngạch Cấp 75[29:5014] |
| 5014 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 75 | mô tả | 700×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Đại Ngạch Cấp 80[29:5015] |
| 5015 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 80 | mô tả | 800×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Đại Ngạch Cấp 85[29:5016] |
| 5016 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 85 | mô tả | 1200×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Đại Ngạch Cấp 90[29:5017] |
| 5017 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 90 | mô tả | 1700×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Đại Ngạch Cấp 95[29:5018] |
| 5018 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 95 | mô tả | 1900×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Đại Ngạch Cấp 100[29:5019] |
| 5019 | 4 | Túi Quà Chiêu Tài Đại Ngạch Cấp 100 | mô tả | 2100×Kim Phiếu[30:4] |
| 5020 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 60 | mô tả | 900×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Xa Hoa Cấp 65[29:5021] |
| 5021 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 65 | mô tả | 1200×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Xa Hoa Cấp 70[29:5022] |
| 5022 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 70 | mô tả | 1200×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Xa Hoa Cấp 75[29:5023] |
| 5023 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 75 | mô tả | 1400×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Xa Hoa Cấp 80[29:5024] |
| 5024 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 80 | mô tả | 1900×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Xa Hoa Cấp 85[29:5025] |
| 5025 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 85 | mô tả | 3000×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Xa Hoa Cấp 90[29:5026] |
| 5026 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 90 | mô tả | 3500×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Xa Hoa Cấp 95[29:5027] |
| 5027 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 95 | mô tả | 5000×Kim Phiếu[30:4]; 1×Túi Quà Chiêu Tài Xa Hoa Cấp 100[29:5028] |
| 5028 | 4 | Túi Quà Chiêu Tài Xa Hoa Cấp 100 | mô tả | 6000×Kim Phiếu[30:4] |
| 5029 | 4 | Túi Quà Đá Khế Ước | mô tả | 240×Đá Khế Ước[29:4979] |
| 5031 | 4 | Ánh Sáng Khế Ước | mô tả | 1500×Đá Khế Ước[29:4979] |
| 5034 | 4 | Túi Quà Đặc Quyền Hỗn Độn Ma Tinh | mô tả | 15×Hỗn Độn Ma Tinh[29:4913] |
| 5035 | 4 | Túi Quà Đặc Quyền Bụi Vô Hạn | mô tả | 25×Bụi Vô Hạn[29:4841] |
| 5036 | 6 | Túi Quà Đặc Quyền Lông Vũ Cấp 4 | mô tả | 1×Túi Quà Lông Vũ Cấp 4[29:3428] |
| 5037 | 5 | Túi Quà Đặc Quyền Xu Đấu Pet | tên túi | 200×Xu Đấu Pet[29:4886] |
| 5038 | 4 | Túi Quà Đặc Quyền Kết Tinh Thần Tu Cao Cấp | mô tả | 2×Kết Tinh Thần Tu Cao Cấp[29:2480] |
| 5039 | 4 | Túi Quà Đặc Quyền Linh Phiến | mô tả | 15×Linh Phiến Bạo Kích Phù[29:3628] |
| 5040 | 4 | Túi Quà Đặc Quyền Đá Tẩy Luyện Mới | mô tả | 100×Đá Tẩy Luyện[29:3740] |
| 5041 | 4 | Túi Quà Đặc Quyền Tinh Hồn Linh Giáp Mới | mô tả | 4×Tinh Hồn Linh Giáp[29:2335] |
| 5115 | 5 | Bảo Rương Bí Kíp Mật Bảo Cấp 1 | tên túi | rút 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 1[29:5042]; rút 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 1[29:5043]; rút 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 1[29:5044]; rút 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 1[29:5045]; rút 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 1[29:5046] |
| 5116 | 5 | Bảo Rương Bí Kíp Mật Bảo Cấp 2 | tên túi | rút 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 2[29:5053]; rút 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 2[29:5054]; rút 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 2[29:5055]; rút 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 2[29:5056]; rút 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 2[29:5057] |
| 5117 | 5 | Bảo Rương Bí Kíp Mật Bảo Cấp 3 | tên túi | rút 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 3[29:5064]; rút 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 3[29:5065]; rút 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 3[29:5066]; rút 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 3[29:5067]; rút 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 3[29:5068] |
| 5118 | 5 | Bảo Rương Bí Kíp Mật Bảo Cấp 4 | tên túi | rút 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 4[29:5075]; rút 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 4[29:5076]; rút 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 4[29:5077]; rút 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 4[29:5078]; rút 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 4[29:5079] |
| 5119 | 2 | Bảo Rương Bí Kíp Mật Bảo Cấp 5 | tên túi | chọn 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 5[29:5086]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 5[29:5087]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 5[29:5088]; chọn 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 5[29:5089]; chọn 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 5[29:5090] |
| 5120 | 2 | Bảo Rương Bí Kíp Mật Bảo Cấp 6 | tên túi | chọn 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 6[29:5097]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 6[29:5098]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 6[29:5099]; chọn 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 6[29:5100]; chọn 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 6[29:5101] |
| 5121 | 4 | Bảo Rương Bí Kíp Mật Bảo Hang Động | mô tả | rút 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 1[29:5047]; rút 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 2[29:5058]; rút 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 3[29:5069]; rút 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 4[29:5080]; rút 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 5[29:5091]; rút 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 6[29:5102] |
| 5122 | 4 | Bảo Rương Bí Kíp Mật Bảo Đại Mạc | mô tả | rút 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 1[29:5048]; rút 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 2[29:5059]; rút 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 3[29:5070]; rút 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 4[29:5081]; rút 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 5[29:5092]; rút 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 6[29:5103] |
| 5123 | 4 | Bảo Rương Bí Kíp Mật Bảo Di Cảnh | mô tả | rút 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 1[29:5049]; rút 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 2[29:5060]; rút 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 3[29:5071]; rút 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 4[29:5082]; rút 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 5[29:5093]; rút 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 6[29:5104] |
| 5124 | 4 | Bảo Rương Bí Kíp Mật Bảo Liệt Diễm | mô tả | rút 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 1[29:5050]; rút 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 2[29:5061]; rút 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 3[29:5072]; rút 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 4[29:5083]; rút 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 5[29:5094]; rút 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 6[29:5105] |
| 5125 | 4 | Bảo Rương Bí Kíp Mật Bảo Lang Huyệt | mô tả | rút 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 1[29:5051]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 2[29:5062]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 3[29:5073]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 4[29:5084]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 5[29:5095]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 6[29:5106] |
| 5126 | 4 | Bảo Rương Bí Kíp Mật Bảo Lạc Viên | mô tả | rút 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 1[29:5052]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 2[29:5063]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 3[29:5074]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 4[29:5085]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 5[29:5096]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 6[29:5107] |
| 5131 | 4 | Bảo Rương Bí Kíp Mật Bảo | mô tả | rút 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 1[29:5042]; rút 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 1[29:5043]; rút 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 1[29:5044]; rút 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 1[29:5045]; rút 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 1[29:5046]; rút 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 1[29:5047]; rút 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 1[29:5048]; rút 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 1[29:5049]; rút 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 1[29:5050]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 1[29:5051]; rút 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 1[29:5052]; rút 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 2[29:5053]; … (44 dòng) |
| 5217 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Vô Ưu Cấp 1 (Tự C | mô tả | chọn 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 1[29:5042]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 1[29:5043]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 1[29:5044]; chọn 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 1[29:5045]; chọn 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 1[29:5046] |
| 5218 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Vô Ưu Cấp 2 (Tự C | mô tả | chọn 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 2[29:5053]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 2[29:5054]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 2[29:5055]; chọn 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 2[29:5056]; chọn 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 2[29:5057] |
| 5219 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Vô Ưu Cấp 3 (Tự C | mô tả | chọn 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 3[29:5064]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 3[29:5065]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 3[29:5066]; chọn 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 3[29:5067]; chọn 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 3[29:5068] |
| 5220 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Vô Ưu Cấp 4 (Tự C | mô tả | chọn 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 4[29:5075]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 4[29:5076]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 4[29:5077]; chọn 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 4[29:5078]; chọn 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 4[29:5079] |
| 5221 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Vô Ưu Cấp 5 (Tự C | mô tả | chọn 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 5[29:5086]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 5[29:5087]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 5[29:5088]; chọn 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 5[29:5089]; chọn 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 5[29:5090] |
| 5222 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Vô Ưu Cấp 6 (Tự C | mô tả | chọn 1×Bí Kíp Chế Tạo Thái Cổ Thần Binh Cấp 6[29:5097]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Chiến Trang Cấp 6[29:5098]; chọn 1×Bí Kíp Chế Tạo Thái Cổ Pháp Sức Cấp 6[29:5099]; chọn 1×Bí Kíp Chế Tạo Cổ Tích Vô Ưu Cấp 6[29:5100]; chọn 1×Bí Kíp Chế Tạo Di Vật Thánh Điện Cấp 6[29:5101] |
| 5223 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Phụ Bản Cấp 1 (Tự | mô tả | chọn 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 1[29:5047]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 1[29:5048]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 1[29:5049]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 1[29:5050]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 1[29:5051]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 1[29:5052] |
| 5224 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Phụ Bản Cấp 2 (Tự | mô tả | chọn 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 2[29:5058]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 2[29:5059]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 2[29:5060]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 2[29:5061]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 2[29:5062]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 2[29:5063] |
| 5225 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Phụ Bản Cấp 3 (Tự | mô tả | chọn 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 3[29:5069]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 3[29:5070]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 3[29:5071]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 3[29:5072]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 3[29:5073]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 3[29:5074] |
| 5226 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Phụ Bản Cấp 4 (Tự | mô tả | chọn 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 4[29:5080]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 4[29:5081]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 4[29:5082]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 4[29:5083]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 4[29:5084]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 4[29:5085] |
| 5227 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Phụ Bản Cấp 5 (Tự | mô tả | chọn 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 5[29:5091]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 5[29:5092]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 5[29:5093]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 5[29:5094]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 5[29:5095]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 5[29:5096] |
| 5228 | 2 | Bảo Rương Bí Kíp Chế Tạo Mật Bảo Phụ Bản Cấp 6 (Tự | mô tả | chọn 1×Bí Kíp Chế Tạo Mật Bảo Hang Động Cấp 6[29:5102]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Đại Mạc Cấp 6[29:5103]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Di Cảnh Cấp 6[29:5104]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Liệt Diễm Cấp 6[29:5105]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lang Huyệt Cấp 6[29:5106]; chọn 1×Bí Kíp Chế Tạo Mật Bảo Lạc Viên Cấp 6[29:5107] |
| 5229 | 1 | Túi Quà Thời Trang Thiên Thần Ác Quỷ (30 Ngày) | tên túi | 1×Thời Trang Thiên Thần Ác Quỷ (30 Ngày)[19:2027] |
| 5230 | 1 | Thời Trang Arale (30 Ngày) | tên túi | 1×Thời Trang Arale (30 Ngày)[19:2028] |
| 5231 | 1 | Túi Quà Thời Trang Black Rock Shooter (30 Ngày) | tên túi | 1×Thời Trang Black Rock Shooter (30 Ngày)[19:2029] |
| 5233 | 3 | Túi Quà Lạc Lạc | mô tả | 1×Chiến Dương[12:2071] q15; +5.00% 1×Sừng Thiếc[29:5234] |
| 5244 | 4 | Túi Quà Kim Cương Cấp 1 | mô tả | 1×Kim Cương[29:16] |
| 5245 | 4 | Túi Quà Kim Cương Cấp 2 | mô tả | 1×Kim Cương[29:16] q1 |
| 5246 | 4 | Túi Quà Kim Cương Cấp 3 | mô tả | 1×Kim Cương[29:16] q6 |
| 5247 | 4 | Túi Quà Kim Cương Cấp 4 | mô tả | 1×Kim Cương[29:16] q11 |
| 5248 | 4 | Túi Quà Kim Cương Cấp 5 | mô tả | 1×Kim Cương[29:16] q16 |
| 5257 | 3 | Túi Quà Thiên Ma Chiến Tướng Cam (Lực) | mô tả | 1×Thiên Ma Chiến Tướng[12:2073] q25 |
| 5258 | 3 | Túi Quà Ma Nhãn Cam (Thần) | mô tả | 1×Ma Nh?n[12:2074] q25 |
| 5259 | 3 | Túi Quà Thái Cổ Cự Nhân Cam (Nhẫn) | mô tả | 1×Thái Cổ Cự Nhân[12:2075] q25 |
| 5260 | 3 | Túi Quà Mãng Xà Thượng Cổ Cam (Trí) | mô tả | 1×Mãng Xà Thượng Cổ[12:2076] q25 |
| 5264 | 4 | Túi Quà Đạm Yên Như Mộng | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 1×Túi Quà Mộng Mơ[29:3836]; 1×Bảo Rương Phù Văn Cam[29:5210]; 1×Nội Đơn Huyền Thú[29:408]; 1×Ấn Chương Đấu Pet[29:4162]; 1×Long Diên Hương (60 cái)[29:2915]; 20×Tinh Nguyên Linh Giáp[29:3491]; 20×Linh Phiến Bạo Kích Phù[29:3628]; 10×Dược Thủy Hoạt Lực Siêu Cấp[29:2077] |
| 5266 | 2 | Túi Quà Tự Chọn Pet Ảo Hóa Cam | mô tả | chọn 1×Thiên Ma Chiến Tướng[12:2073] q25; chọn 1×Thái Cổ Cự Nhân[12:2075] q25; chọn 1×Mãng Xà Thượng Cổ[12:2076] q25; chọn 1×Nai Xanh[12:1671] q25; chọn 1×Ma Nh?n[12:2074] q25 |
| 5267 | 1 | Thời Trang Baymax (30 Ngày) | tên túi | 1×Thời Trang Baymax (30 Ngày)[19:2040] |
| 5268 | 1 | Baymax (30 Ngày) | tên túi | 1×Baymax (30 Ngày)[19:2041] |
| 5281 | 2 | Túi Tự Chọn Lông Vũ Cấp 5 | tên túi | chọn 1×Lông Vũ Tấn Công Vật Lý Cấp 5[29:3124]; chọn 1×Lông Vũ Tấn Công Ma Pháp Cấp 5[29:3125]; chọn 1×Lông Vũ Chính Xác Cấp 5[29:3126]; chọn 1×Lông Vũ Bạo Kích Cấp 5[29:3127]; chọn 1×Lông Vũ Phòng Ngự Cấp 5[29:3128]; chọn 1×Lông Vũ Kháng Bạo Kích Cấp 5[29:3129]; chọn 1×Lông Vũ Sinh Mệnh Cấp 5[29:3130]; chọn 1×Lông Vũ Ma Pháp Cấp 5[29:3131]; chọn 1×Lông Vũ Tốc Độ Cấp 5[29:3132]; chọn 1×Lông Vũ Miễn Tử Cấp 5[29:3133]; chọn 1×Lông Vũ Hỗn Loạn Cấp 5[29:3134]; chọn 1×Lông Vũ Thất Hồn Cấp 5[29:3135]; … (22 dòng) |
| 5282 | 2 | Túi Sách Kỹ Năng | mô tả | chọn 1×Long Lân Chi Giáp Cao Cấp[29:2584]; chọn 1×Vỏ Ngoài Phóng Điện Cao Cấp[29:2583]; chọn 1×Báo Chi Tấn Tiệp Cao Cấp[29:2582]; chọn 1×Thú Tính Tỉnh Ngộ Cao Cấp[29:2576]; chọn 1×Cổ Long Chi Hồn Cao Cấp[29:2577]; chọn 1×Thụ Bì Ngoại Sáo Cao Cấp[29:2574] |
| 5308 | 4 | Túi Hỗn Độn Ma Tinh (30) | mô tả | 30×Hỗn Độn Ma Tinh[29:4913] |
| 5320 | 1 | Thời Trang Huyết Sắc Chiến Thần (2 Ngày) | tên túi | 1×Thời Trang Huyết Sắc Chiến Thần (2 Ngày)[19:2054] |
| 5321 | 1 | Thời Trang Huyết Sắc Chiến Thần (1 Ngày) | tên túi | 1×Thời Trang Huyết Sắc Chiến Thần (1 Ngày)[19:2056] |
| 5322 | 1 | Thời Trang Baymax (1 Ngày) | tên túi | 1×Thời Trang Baymax (1 Ngày)[19:2057] |
| 5324 | 1 | Thời Trang Black Rock Shooter (1 Ngày) | mô tả | 1×Thời Trang Black Rock Shooter (1 Ngày)[19:2059] |
| 5325 | 1 | Thời Trang Thiên Thần Ác Quỷ (1 Ngày) | mô tả | 1×Thời Trang Thiên Thần Ác Quỷ (1 Ngày)[19:2060] |
| 5326 | 1 | Thời Trang Hoàng Gia (1 Ngày) | mô tả | 1×Thời Trang Hoàng Gia (1 Ngày)[19:2061] |
| 5327 | 1 | Thời Trang Wonderland (1 Ngày) | mô tả | 1×Thời Trang Wonderland (1 Ngày)[19:2062] |
| 5328 | 1 | Thời Trang Tân Xuân (1 Ngày) | mô tả | 1×Thời Trang Tân Xuân (1 Ngày)[19:2063] |
| 5329 | 1 | Thời Trang Dạ Tiệc (1 Ngày) | mô tả | 1×Thời Trang Dạ Tiệc (1 Ngày)[19:2064] |
| 5330 | 1 | Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày) | mô tả | 1×Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày)[19:2065] |
| 5331 | 1 | Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày)1 | mô tả | 1×Thời Trang Băng Tuyết Kỳ Duyên (1 Ngày)[19:2065] |
| 5332 | 1 | Thời Trang Quý Tộc(1 Ngày) | mô tả | 1×Thời Trang Quý Tộc(1 Ngày)[19:2067] |
| 5333 | 1 | Thời Trang Âu Lạc (1 Ngày) | mô tả | 1×Thời Trang Âu Lạc (1 Ngày)[19:2068] |
| 5334 | 1 | Thời Trang Quản Gia (1 Ngày) | mô tả | 1×Thời Trang Quản Gia (1 Ngày)[19:2069] |
| 5335 | 1 | Thời Trang Trung Hoa (1 Ngày) | mô tả | 1×Thời Trang Trung Hoa (1 Ngày)[19:2070] |
| 5336 | 1 | Thời Trang Luffy (1 Ngày) | mô tả | 1×Thời Trang Luffy (1 Ngày)[19:2071] |
| 5337 | 5 | Túi May Mắn | tên túi | 1×May Mắn[29:2773] |
| 5357 | 6 | Hộp Nguyên Tố Cao Năng | mô tả | 10×Quả Nguyên Tố Cao Năng[29:5343] |
| 5698 | 4 | Túi Quà Tâm Tinh Thạch | mô tả | 1×Tâm Tinh Thạch[29:5884] |
| 5700 | 4 | Túi Quà Đại Đoàn Tụ | mô tả | 1×Túi Quà Đại Kình Hỉ[29:5701]; 1×Sách Dịch Chuyển Mật Đạo[29:128]; 6×Sách Tự Động Hoàn Thành Phụ Bản[29:3630] |
| 5702 | 7 | Túi Quà Thần Khí Kinh Điển Mới【Tốn Phí】 | tên túi | 1×Túi Quà Tân Thần Khí Kinh Điểm[29:4878] |
| 5703 | 7 | Túi Quà Hắc Diệu Thạch Xa Hoa【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Hắc Diệu Thạch Xa Hoa) | 1×Túi Quà Hắc Diệu Thạch Xa Hoa[29:6285] |
| 5705 | 7 | Túi Quà Nguyên Liệu Cấp 4【Tốn Phí】 | tên túi (bản miễn phí Túi Nguyên Liệu Cấp 4) | rút 1×Kim Loại[29:7] q11; rút 1×Gỗ[29:18] q11; rút 1×Gỗ Tốt[29:21] q11; rút 1×Ngọc[29:22] q11; rút 1×Pha Lê[29:23] q11; rút 1×Kim Loại Hiếm[29:24] q11; rút 1×Vải Thô[29:25] q11; rút 1×Gấm Vóc[29:26] q11; rút 1×Lông Thú[29:27] q11; rút 1×Da Thú[29:28] q11 |
| 5706 | 7 | Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển) | chọn 1×Ma Tâm Cao Cấp[29:3467]; chọn 1×Man Lực Cao Cấp[29:3468]; chọn 1×Thuấn Ảnh Cao Cấp[29:3469]; chọn 1×Trì Độn Cao Cấp[29:3466]; chọn 1×Thần Thánh Phủ Định Cao Cấp[29:2709] |
| 5707 | 7 | Túi Quà Sách Huấn Luyện Pet Cao Cấp【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Sách Huấn Luyện Pet Cao Cấp) | 45×Sách Huấn Luyện Pet Cao Cấp[29:1367] |
| 5709 | 7 | Túi Quà Phi Hành Hiếm【Tốn Phí】 | tên túi | 1×Túi Quà Phi Hành Hy Hữu[29:4970] |
| 5710 | 7 | Túi Quà Huy Chương Cuồng Chiến【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Huy Chương Cuồng Chiến) | chọn 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967]; chọn 1×Huy Chương ‘Vua Pháp Thuật Mến Yêu‘[29:3757]; chọn 1×Huy Chương ”Hạnh Phúc Trăm Năm”[29:3896]; chọn 1×Huy Chương ‘Hào Khí Ngất Trời‘[29:3814] |
| 5711 | 7 | Túi Quà Sách Kỹ Năng Trung Cao Cấp【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Sách Kỹ Năng Trung Cao Cấp) | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5739 | 6 | Túi Cống Hiến Hạng 1 | mô tả | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5744 | 6 | Túi Cống Hiến Hạng 1 Server | mô tả | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5745 | 6 | Túi Cống Hiến Hạng 2 Server | mô tả | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5746 | 6 | Túi Cống Hiến Hạng 3 Server | mô tả | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5747 | 6 | Túi Top5 Cống Hiến Server | mô tả | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5748 | 6 | Túi Top10 Cống Hiến Server | mô tả | 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012] |
| 5754 | 4 | Túi Tích Lũy Cống Hiến Hạng 1 | mô tả | rút 1×Thời Trang Tinh Linh[29:5769]; rút 1×Ma Tâm[29:2243]; rút 1×Bảo Rương Phù Văn Cam[29:5210]; rút 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; rút 1×Túi Quà Lông Vũ Phượng Hoàng[29:3479] |
| 5755 | 4 | Túi Tích Lũy Cống Hiến Hạng 2 | mô tả | rút 1×Ma Tâm[29:2243]; rút 1×Bảo Rương Phù Văn Cam[29:5210]; rút 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; rút 1×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; rút 1×Túi Long Lân[29:2839]; rút 1×Chìa Khóa Nguyệt Quang[29:3477] |
| 5756 | 4 | Túi Tích Lũy Cống Hiến Hạng 3 | mô tả | rút 1×Ma Tâm[29:2243]; rút 1×Bảo Rương Phù Văn Cam[29:5210]; rút 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; rút 1×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; rút 1×Túi Long Lân[29:2839] |
| 5757 | 4 | Túi Top5 Tích Lũy Cống Hiến | mô tả | rút 1×Bảo Rương Phù Văn Cam[29:5210]; rút 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; rút 1×Túi Long Lân[29:2839] |
| 5758 | 4 | Túi Top10 Tích Lũy Cống Hiến | mô tả | rút 1×Bảo Rương Phù Văn Cam[29:5210]; rút 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; rút 1×Long Diên Hương[29:2002] |
| 5759 | 4 | Túi Tích Lũy Cống Hiến Hạng 1 Server | mô tả | rút 1×Thời Trang Tinh Linh[29:5769]; rút 1×Túi Quà Sách Kỹ Năng Kinh Điển[29:5306]; rút 1×Bảo Rương Phù Văn Cam[29:5210] |
| 5760 | 4 | Túi Tích Lũy Cống Hiến Hạng 2 Server | mô tả | rút 1×Thời Trang Tinh Linh[29:5769]; rút 1×Túi Quà Sách Kỹ Năng Kinh Điển[29:5306]; rút 1×Bảo Rương Phù Văn Cam[29:5210] |
| 5761 | 4 | Túi Tích Lũy Cống Hiến Hạng 3 Server | mô tả | rút 1×Thời Trang Tinh Linh[29:5769]; rút 1×Ma Tâm[29:2243]; rút 1×Túi Quà Sách Kỹ Năng Kinh Điển[29:5306]; rút 1×Bảo Rương Phù Văn Cam[29:5210] |
| 5762 | 4 | Túi Top5 Tích Lũy Cống Hiến Server | mô tả | rút 1×Thời Trang Tinh Linh[29:5769]; rút 1×Ma Tâm[29:2243]; rút 1×Túi Quà Sách Kỹ Năng Kinh Điển[29:5306]; rút 1×Bảo Rương Phù Văn Cam[29:5210]; rút 1×Túi Tự Chọn Lông Vũ Cấp 5[29:5281] |
| 5763 | 4 | Túi Top10 Tích Lũy Cống Hiến Server | mô tả | rút 1×Thời Trang Tinh Linh[29:5769]; rút 1×Ma Tâm[29:2243]; rút 1×Túi Quà Sách Kỹ Năng Kinh Điển[29:5306]; rút 1×Bảo Rương Phù Văn Cam[29:5210]; rút 1×Túi Tự Chọn Lông Vũ Cấp 5[29:5281] |
| 5851 | 1 | Túi Thời Trang Moe Chronicle (30 Ngày) | tên túi | 1×Thời Trang Moe Chronicle (30 Ngày)[19:2080] |
| 5852 | 1 | Túi Thời Trang Sona (30 Ngày) | tên túi | 1×Thời Trang Sona (30 Ngày)[19:2079] |
| 5853 | 1 | Túi Thời Trang Riven (30 Ngày) | tên túi | 1×Thời Trang Riven (30 Ngày)[19:2078] |
| 5854 | 4 | Túi Quà Đại May Mắn | mô tả | 1×Sách Dịch Chuyển Mật Đạo[29:128]; 6×Sách Tự Động Hoàn Thành Phụ Bản[29:3630] |
| 5856 | 7 | Túi Quà Kim Cương Cấp 5 (5)【Tốn Phí】 | tên túi | 5×Kim Cương[29:16] q16 |
| 5857 | 7 | Túi Quà Thần Khí Kinh Điển (Vòng 7)【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Thần Khí Kinh Điển (Vòng 7)) | 1×Túi Quà Thần Khí Kinh Điển (Vòng 7)[29:4602] |
| 5858 | 7 | Tiêu Diêu Phù Cao Cấp【Tốn Phí】 | tên túi (bản miễn phí Tiêu Diêu Phù Cao Cấp) | 1×Tiêu Diêu Phù Cao Cấp[29:2947] |
| 5859 | 7 | Túi Quà Tự Chọn Pet Ảo Hóa Cam【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Tự Chọn Pet Ảo Hóa Cam) | chọn 1×Thiên Ma Chiến Tướng[12:2073] q25; chọn 1×Thái Cổ Cự Nhân[12:2075] q25; chọn 1×Mãng Xà Thượng Cổ[12:2076] q25; chọn 1×Nai Xanh[12:1671] q25; chọn 1×Ma Nh?n[12:2074] q25 |
| 5860 | 7 | Chiến Hồn Ca【Tốn Phí】 | tên túi (bản miễn phí Chiến Hồn Ca) | 1×Chiến Hồn Ca[29:5355] |
| 5861 | 7 | Tinh Hồn Linh Giáp (8)【Tốn Phí】 | tên túi | 8×Tinh Hồn Linh Giáp[29:2335] |
| 5862 | 7 | Túi Quà EXP Mệnh Hồn Cao Cấp【Tốn Phí】 | tên túi (bản miễn phí Túi Quà EXP Mệnh Hồn Cao Cấp) | 1×Túi Quà EXP Mệnh Hồn Cao Cấp[29:4857] |
| 5863 | 7 | Túi Quà Thiên Phú Dị Bẩm【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Thiên Phú Dị Bẩm) | 1×Túi Quà Thiên Phú Dị Bẩm[29:4998] |
| 5864 | 7 | Hỗn Độn Ma Tinh (40)【Tốn Phí】 | tên túi | 40×Hỗn Độn Ma Tinh[29:4913] |
| 5865 | 7 | Túi Quà Đá Thiên Phú Cam【Tốn Phí】 | tên túi | 1×Túi Thiên Phú Thạch Cam[29:4597] |
| 5866 | 7 | Lễ Hộp Bí Ngân【Tốn Phí】 | tên túi (bản miễn phí Lễ Hộp Bí Ngân) | 1×Lễ Hộp Bí Ngân[29:5208] |
| 5867 | 7 | Bụi Vô Hạn (1000)【Tốn Phí】 | tên túi (bản miễn phí Bụi Vô Hạn (1000)) | 1000×Bụi Vô Hạn[29:4841] |
| 5868 | 7 | Túi Quà Phi Long (30 Ngày)【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Phi Long (30 Ngày)) | 1×Phi Long (30 Ngày)[19:1628] |
| 5869 | 7 | Pha Lê Thần Giới (40 Cái)【Tốn Phí】 | tên túi (bản miễn phí Pha Lê Thần Giới (40 Cái)) | 40×Pha Lê Thần Giới[29:4758] |
| 5870 | 7 | Túi Quà Thần Thú Tím【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Thần Thú Tím) | chọn 1×Đại Thánh Chí Tôn[12:2145] q19; chọn 1×Momo[12:776] q19; chọn 1×Hoàng Tử Thiên Sứ[12:721] q19; chọn 1×Kim Hổ[12:735] q19; chọn 1×Thỏ Baby[12:903] q19; chọn 1×Nhím Xanh[12:876] q19; chọn 1×Công Chúa Ác Ma[12:722] q19; chọn 1×Kỳ Kỳ[12:1270] q19; chọn 1×Hắc Nhân Mã[12:1672] q19; chọn 1×Võ Sĩ Shiba[12:2246] q19; chọn 1×Burin[12:2249] q19 |
| 5871 | 7 | Túi Quà Pet Ảo Hóa Cam【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Tự Chọn Pet Ảo Hóa Cam) | chọn 1×Thiên Ma Chiến Tướng[12:2073] q25; chọn 1×Thái Cổ Cự Nhân[12:2075] q25; chọn 1×Mãng Xà Thượng Cổ[12:2076] q25; chọn 1×Nai Xanh[12:1671] q25; chọn 1×Ma Nh?n[12:2074] q25 |
| 5872 | 7 | Long Diên Hương (40)【Tốn Phí】 | tên túi | 40×Long Diên Hương[29:2002] |
| 5874 | 1 | Túi Quạt Ba Tiêu (90 Ngày) | mô tả | 1×Quạt Ba Tiêu (90 Ngày)[19:2076] |
| 5881 | 4 | Túi Quà Cô Đơn | mô tả | 1×Sách Gặp Địch Điên Cuồng (15 phút)[29:328]; 1×Sách X3 Exp Pet (1 Giờ)[29:2274]; 1×Túi Quà Đại Cuồng Hoan[29:5882] |
| 5887 | 4 | Túi Đại Tâm Động | mô tả | 1×Tiêu Diêu Phù Cao Cấp (1 giờ)[29:2948]; 1×Đông Huyền Lệnh Kỳ (Cam)[29:1335]; 1×Sách Dịch Chuyển Mật Đạo[29:128]; 1×Sách Mở Rộng Túi Đồ[29:325]; 1×Sách Mở Rộng Túi Đựng Pet[29:326] |
| 5899 | 2 | Túi Quà Huy Chương | mô tả | chọn 1×Huy Chương ”Vương Miện Phượng Hoàng”[29:5891]; chọn 1×Huy Chương ”Nước Mắt Nhân Ngư”[29:5892]; chọn 1×Huy Chương ”Nộ Lẫm Đông”[29:5894] |
| 5902 | 1 | Túi Quà Thời Trang Nhạc Rock (30 Ngày) | mô tả | 1×Thời Trang Nhạc Rock[19:2077] |
| 5904 | 4 | Túi Quà Pha Lê Thần Giới Xa Hoa | mô tả | 180-1000×Pha Lê Thần Giới[29:4758] |
| 5905 | 4 | Túi Quà Hỗn Độn Ma Tinh Xa Hoa | mô tả | 1000×Hỗn Độn Ma Tinh[29:4913] |
| 5910 | 4 | Túi Quà Hoa Tuyết Bay Bay | mô tả | 12×Tinh Hồn Linh Giáp[29:2335]; 1×Túi Quà Mệnh Hồn Kinh Điển[29:4672]; 2×Túi Quà EXP Mệnh Hồn Cao Cấp[29:4857]; 1×Chiến Hồn Ca[29:5355]; 5×Túi Quà Chìa Khóa[29:3837] |
| 5911 | 4 | Túi Quà Tuyết Rơi Lả Tả | mô tả | 12×Tinh Hồn Linh Giáp[29:2335]; 8×Tinh Hoa Phù Văn[29:5215]; 1×Túi Quà Kỹ Năng Trung Cấp[29:3621]; 3×Túi Quà EXP Ấn Chương Cao Cấp[29:5275] |
| 5912 | 4 | Túi Quà Băng Phong Vương Tọa | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 3×Túi Quà Thần Tu Xa Hoa[29:5903]; 1×Túi Quà Kinh Điển[29:5913]; 4×Bảo Rương Ma Tâm Hiếm Đỏ[29:5886]; 5×Ma Năng Thạch (Lớn)[29:5877] |
| 5913 | 2 | Túi Quà Kinh Điển | mô tả | chọn 1×Túi Quà Viễn Cổ Thần Binh[29:1463]; chọn 1×Túi Quà Viễn Cổ Thần Binh (Trợ Thủ Trác Việt)[29:3378]; chọn 1×Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển[29:3755] |
| 5927 | 4 | Túi Quà Dư Âm Văng Vẳng | mô tả | 20×Kim Cương[29:16] q11; rút 10×Kim Loại[29:7] q11; rút 10×Gỗ[29:18] q11; rút 10×Gỗ Tốt[29:21] q11; rút 10×Ngọc[29:22] q11; rút 10×Pha Lê[29:23] q11; rút 10×Kim Loại Hiếm[29:24] q11; rút 10×Vải Thô[29:25] q11; rút 10×Gấm Vóc[29:26] q11; rút 10×Lông Thú[29:27] q11; rút 10×Da Thú[29:28] q11; 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; … (15 dòng) |
| 5928 | 4 | Túi Quà Tình Nghĩa Chân Thành | mô tả | 1×Nội Đơn Huyền Thú[29:408]; 1×Túi Quà Thần Thú Tím[29:3691]; 1×Kết Tinh Thần Dụ Siêu Lớn[29:5302]; 10×Tinh Hoa Tự Nhiên[29:4054]; 50×Định Hướng Phù[29:4181]; 1×Ấn Chương Đấu Pet[29:4162]; 10×Linh Phiến Bạo Kích Phù[29:3628]; 11×Dược Thủy Hoạt Lực Siêu Cấp[29:2077] |
| 5929 | 4 | Túi Quà Bài Ca Mùa Đông | mô tả | 75×Thủ Phù Chiến Thú[29:5968]; 500×Đá Khế Ước[29:4979]; 3×Bụi Vô Hạn (180)[29:4947]; 2×Túi Quà EXP Ấn Chương Cao Cấp[29:5275]; 2×Túi Quà Tẩy Tủy Đan Cao Cấp[29:3368]; 2×Túi Quà EXP Mệnh Hồn Cao Cấp[29:4857]; 6×Tinh Hoa Tự Nhiên[29:4054] |
| 5930 | 4 | Túi Quà Thủ Phù Chiến Thú | mô tả | 75×Thủ Phù Chiến Thú[29:5968] |
| 5937 | 3 | Túi Quà Đại Thánh | mô tả | 1×Đại Thánh Chí Tôn[12:2145] q15; +5.00% 1×Quả Đào Ngàn Năm[29:5938] |
| 5951 | 7 | Túi Quà Chìa Khóa【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Chìa Khóa) | chọn 1×Chìa Khóa Thủy Tinh[29:3724]; chọn 1×Chìa Khóa Linh Vũ[29:3690]; chọn 1×Chìa Khóa Tẩy Luyện[29:3761]; chọn 1×Chìa Khóa Tinh Tú[29:3354]; chọn 1×Tinh Vũ Chi Thược[29:2965]; chọn 1×Chìa Khóa Tinh Quang[29:1460]; chọn 1×Chìa Khóa Vô Hạn[29:4872] |
| 5952 | 7 | Tinh Hoa Phù Văn【Tốn Phí】 | tên túi (bản miễn phí Tinh Hoa Phù Văn) | 1×Tinh Hoa Phù Văn[29:5215] |
| 5953 | 7 | Túi Quà Anh Linh Cao Cấp【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Anh Linh Cao Cấp) | 1×Túi Quà Anh Linh Cao Cấp[29:5907] |
| 5954 | 7 | Chìa Khóa Ý Chí Chiến Thần【Tốn Phí】 | tên túi (bản miễn phí Chìa Khóa Ý Chí Chiến Hồn) | 1×Chìa Khóa Ý Chí Chiến Hồn[29:5356] |
| 5955 | 7 | Chìa Khóa Pha Lê【Tốn Phí】 | tên túi (bản miễn phí Chìa Khóa Thủy Tinh) | 1×Chìa Khóa Thủy Tinh[29:3724] |
| 5956 | 7 | Túi Quà EXP Mệnh Hồn Xa hoa【Tốn Phí】 | tên túi (bản miễn phí Túi Quà EXP Mệnh Hồn Xa hoa) | 1×Túi Quà EXP Mệnh Hồn Xa hoa[29:5906] |
| 5957 | 7 | Bảo Rương Tự Chọn Phù Văn Cam【Tốn Phí】 | tên túi (bản miễn phí Bảo Rương Tự Chọn Phù Văn Cam) | 1×Bảo Rương Tự Chọn Phù Văn Cam[29:5280] |
| 5964 | 1 | Thời Trang S.A.O (15 Ngày) | tên túi | 1×Thời Trang S.A.O (15 Ngày)[19:2095] |
| 5965 | 1 | Thời Trang S.A.O (1 Ngày) | tên túi | 1×Thời Trang S.A.O (1 Ngày)[19:2096] |
| 5966 | 1 | Thời Trang S.A.O (30 Ngày) | tên túi | 1×Thời Trang S.A.O (30 Ngày)[19:2097] |
| 5978 | 2 | Túi Hộ Thú | mô tả | chọn 1×Camy[12:1088] q25; chọn 1×Dê Con II[12:728] q25; chọn 1×Loni[12:1151] q25; chọn 1×Pony[12:1177] q25 |
| 5989 | 2 | Túi Quà Sách Kỹ Năng | mô tả | chọn 1×Kí Sinh Chủng Tử Cao Cấp[29:5990]; chọn 1×Diệp Vũ Chi Thuật Cao Cấp[29:5986]; chọn 1×Cự Mộc Áp Thân Cao Cấp[29:5987]; chọn 1×Ảo Hoa Kỳ Hương[29:1144] |
| 5995 | 4 | Túi Quà Thận Trọng | mô tả | 10×Ngọc Vinh Quang[29:3816]; 1×Đá May Mắn Cam[29:2326]; 100×Linh Phiến Bạo Kích Phù[29:3628]; 1×Lông Vũ Chúc Phúc[29:3021]; 10×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839]; 1×Túi Quà EXP Mệnh Hồn Xa hoa[29:5906] |
| 5996 | 4 | Túi Quà Khí Thế Ngất Trời | mô tả | 25×Túi Bụi Ảo Năng[29:5948]; 1×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Mộng Mơ[29:3836]; 1×Túi Quà Chìa Khóa[29:3837]; 10×Bùa Cầu Nguyện[29:3911]; 2×Long Diên Hương (40 cái)[29:2914] |
| 6002 | 1 | Thời Trang Công Chúa Pháp Thuật (30 Ngày) | tên túi | 1×Thời Trang Công Chúa Pháp Thuật (30 Ngày)[19:2199] |
| 6003 | 1 | Thời Trang Công Chúa Pháp Thuật (1 Ngày) | tên túi | 1×Thời Trang Công Chúa Pháp Thuật (1 Ngày)[19:2198] |
| 6004 | 1 | Thời Trang Công Chúa Pháp Thuật (15 Ngày) | tên túi | 1×Thời Trang Công Chúa Pháp Thuật (15 Ngày)[19:2197] |
| 6005 | 4 | Túi Phúc Lợi | mô tả | 1×Túi Thời Trang Tân Thủ[29:5338]; 1×Dược Thủy Sức Sống[29:2797]; 10×Hình Nhân[29:721]; 8×Bảo Rương Kinh Nghiệm (50 Triệu)[29:5963]; +5.00% 1×Kết Tinh Thần Tu[29:2336]; +5.00% 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; +5.00% 1×Nội Đơn Huyền Thú[29:408]; +5.00% 1×Túi Quà Viễn Cổ Thần Binh[29:1463] |
| 6030 | 4 | Túi Quà Kỳ Linh Thạch Siêu Cấp | mô tả | 1000×Kỳ Linh Thạch[29:5974] |
| 6031 | 4 | Túi Quà Giảm Nhiệm Cấp 1 | mô tả | 4×Sách Tự Động Hoàn Thành Phụ Bản[29:3630]; 1×Túi Quà Tiêu Diêu Phù Cao Cấp (12 Giờ)[29:4940]; 3×Sách Hồi Nhóm[29:3552]; 20×Hỗn Độn Ma Tinh[29:4913]; 1×Túi Bí Ngân (50)[29:5239]; 2×Lễ Hộp Hắc Diệu Thạch[29:5262]; +5.00% 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; +5.00% 1×Túi Quà Chìa Khóa[29:3837]; +5.00% 1×Nội Đơn Huyền Thú[29:408]; +5.00% 1×Túi Quà Viễn Cổ Thần Binh Cổ Tích[29:3426]; +5.00% 1×Túi Quà Chí Tôn Viễn Cổ Thần Binh[29:3571] |
| 6032 | 4 | Túi Quà Giảm Nhiệm Cấp 2 | mô tả | 4×Sách Tự Động Hoàn Thành Phụ Bản[29:3630]; 1×Túi Quà Tiêu Diêu Phù Cao Cấp (12 Giờ)[29:4940]; 3×Sách Hồi Nhóm[29:3552]; 10×Hỗn Độn Ma Tinh[29:4913]; 1×Túi Bí Ngân (50)[29:5239]; 1×Lễ Hộp Hắc Diệu Thạch[29:5262] |
| 6045 | 4 | Túi Quà Mùa Hè Rực Rỡ | mô tả | 12×Tinh Hồn Linh Giáp[29:2335]; 1×Túi Quà Mộng Mơ[29:3836]; 7×Tinh Hồn Chi Thực[29:3984]; 4×Chìa Khóa Vĩnh Hằng[29:5950]; 10×Dược Thủy Sức Sống[29:2797] |
| 6046 | 4 | Túi Quà Mùa Hè Sảng Khoái | mô tả | 32×Tinh Hồn Linh Giáp[29:2335]; 2×Bảo Rương Tự Chọn Ma Tâm Đỏ[29:5885]; 50×Túi Quà Kim Cương Cấp 4[29:5247]; 2×Ma Năng Thạch (Lớn)[29:5877]; 15×Quả Nguyên Tố Cao Năng[29:5343]; 10×Dược Thủy Hoạt Lực Siêu Cấp[29:2077]; 200×Tiên Hoa[29:724] |
| 6047 | 4 | Túi Quà Mùa Hè Tưng Bừng | mô tả | 1×Túi Hộ Thú[29:5978]; 5×Túi Thú Thạch Cam Tự Chọn[29:6028]; 1×Túi Quà Sách Kỹ Năng Cấm[29:4787]; 3×Ấn Chương Đấu Pet[29:4162]; 50×Bùa Cầu Nguyện[29:3911]; 3×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 8×Quả Linh Tê[29:4029]; 10×Hộp Chocolate[29:1315] |
| 6048 | 3 | Túi Quà Đại Thánh Chí Tôn Siêu Cấp | mô tả | 12×Đại Thánh Chí Tôn[12:2145] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 6049 | 3 | Túi Quà Công Chúa Ác Ma Siêu Cấp | mô tả | 12×Công Chúa Ác Ma[12:722] q15; 1×Nội Đơn Tinh Linh[29:3014] |
| 6051 | 4 | Túi Quà Hỷ Kết | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Mảnh Dũng Khí Chiến Hồn[29:5353]; 1×Sách Pha Lê Vĩnh Hằng[29:5949]; 1×Túi Quà Hỗn Độn Ma Tinh (20)[29:4944]; 1×Lễ Hộp Hắc Diệu Thạch[29:5262]; +5.00% 1×Ấn Chương Đấu Pet[29:4162]; +5.00% 1×Túi Thú Thạch Cam Tự Chọn[29:6028]; +5.00% 1×Pháo Kích[29:1885]; +5.00% 1×Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển[29:3755] |
| 6052 | 4 | Túi Quà Pasar | mô tả | 30×Mảnh Pasar[29:5351] |
| 6060 | 7 | Túi Quà Lông Vũ Cấp 5 Hiếm Tự Chọn【Tốn Phí】 | tên túi | chọn 1×Lông Vũ Cường Tráng[29:3146]; chọn 1×Lông Vũ Ác Ma[29:3147]; chọn 1×Lông Vũ Chiến Thần[29:3148]; chọn 1×Lông Vũ Ma Thần[29:3149]; chọn 1×Lông Vũ Thủ Hộ[29:3150]; chọn 1×Lông Vũ Niết Bàn[29:3151]; chọn 1×Lông Vũ Thần Ân[29:3152]; chọn 1×Lông Vũ Thánh Quang[29:3153]; chọn 1×Lông Vũ Mộng Mị[29:3154]; chọn 1×Lông Vũ Tà Niệm[29:3155]; chọn 1×Lông Vũ Phách Y[29:3156]; chọn 1×Lông Vũ Dera[29:3157]; … (16 dòng) |
| 6061 | 7 | Túi Quà Đá Kháng Hoàn Mỹ【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Đá Kháng Hoàn Mỹ) | 1×Túi Quà Đá Kháng Hoàn Mỹ[29:4750] |
| 6062 | 7 | Lông Vũ Chúc Phúc Cao Cấp【Tốn Phí】 | tên túi (bản miễn phí Lông Vũ Chúc Phúc Cao Cấp) | 1×Lông Vũ Chúc Phúc Cao Cấp[29:3017] |
| 6064 | 7 | Định Hướng Phù【Tốn Phí】 | mô tả | 1×Định Hướng Phù[29:4181] |
| 6066 | 7 | Túi Quà Thủ Phù Chiến Thú【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Thủ Phù Chiến Thú) | 75×Thủ Phù Chiến Thú[29:5968] |
| 6067 | 7 | Túi Quà Lệnh Bài Trung Thành【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Lệnh Bài Trung Thành) | 1×Túi Quà Lệnh Bài Trung Thành[29:5931] |
| 6069 | 7 | Túi Quà Sách Kỹ Năng Hiếm【Tốn Phí】. | tên túi (bản miễn phí Túi Quà Sách Kỹ Năng Hiếm【Tốn Phí】) | 1×Túi Quà Sách Kỹ Năng Hiếm【Tốn Phí】[29:5704] |
| 6071 | 7 | Chìa Khóa Nguyên Tố Cao Năng【Tốn Phí】 | tên túi (bản miễn phí Chìa Khóa Nguyên Tố Cao Năng) | 1×Chìa Khóa Nguyên Tố Cao Năng[29:5358] |
| 6072 | 7 | Túi Quà Tinh Túy Linh Giáp Siêu Cấp【Tốn Phí】 | tên túi | 1×Túi Quà Lớn Tinh Túy Linh Giáp[29:2957] |
| 6073 | 7 | Quả Linh Tê【Tốn Phí】 | mô tả | 1×Quả Linh Tê[29:4029] |
| 6074 | 7 | Tinh Hồn Chi Thực【Tốn Phí】 | mô tả | 1×Tinh Hồn Chi Thực[29:3984] |
| 6075 | 7 | Chìa Khóa Khế Ước【Tốn Phí】 | tên túi (bản miễn phí Chìa Khóa Khế Ước) | 1×Chìa Khóa Khế Ước[29:5030] |
| 6076 | 7 | Túi Quà Hỗn Độn Ma Tinh Xa Hoa【Tốn Phí】 | tên túi (bản miễn phí Túi Quà Hỗn Độn Ma Tinh Xa Hoa) | 1000×Hỗn Độn Ma Tinh[29:4913] |
| 6077 | 7 | Bảo Rương Phù Văn Hủy Diệt Cam【Tốn Phí】 | tên túi (bản miễn phí Bảo Rương Phù Văn Hủy Diệt Cam) | 1×Bảo Rương Phù Văn Hủy Diệt Cam[29:5213] |
| 6079 | 4 | Túi Quà Tinh Tú Siêu Cấp | mô tả | 4000×Hoa Tinh Tú[29:3315] |
| 6080 | 4 | Túi Quà Hạnh Phúc Ngọt Ngào | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Mảnh Dũng Khí Chiến Hồn[29:5353]; 1×Sách Pha Lê Vĩnh Hằng[29:5949]; 1×Túi Quà Hỗn Độn Ma Tinh (20)[29:4944]; 1×Lễ Hộp Hắc Diệu Thạch[29:5262]; +5.00% 1×Ấn Chương Đấu Pet[29:4162]; +5.00% 1×Túi Thú Thạch Cam Tự Chọn[29:6028]; +5.00% 1×Pháo Kích[29:1885]; +5.00% 1×Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển[29:3755] |
| 6081 | 2 | Túi Quà Thần Thú Tím (1.63) | mô tả | chọn 1×Thỏ Baby[12:903] q16; chọn 1×Momo[12:776] q16; chọn 1×Nhím Xanh[12:876] q16; chọn 1×Kim Hổ[12:735] q16; chọn 1×Công Chúa Ác Ma[12:722] q16; chọn 1×Hoàng Tử Thiên Sứ[12:721] q16; chọn 1×Kỳ Kỳ[12:1270] q16; chọn 1×Hắc Nhân Mã[12:1672] q16; chọn 1×Đại Thánh Chí Tôn[12:2145] q16 |
| 6082 | 2 | Túi Quà Thần Thú Tím (1.66) | mô tả | chọn 1×Thỏ Baby[12:903] q17; chọn 1×Momo[12:776] q17; chọn 1×Nhím Xanh[12:876] q17; chọn 1×Kim Hổ[12:735] q17; chọn 1×Công Chúa Ác Ma[12:722] q17; chọn 1×Hoàng Tử Thiên Sứ[12:721] q17; chọn 1×Kỳ Kỳ[12:1270] q17; chọn 1×Hắc Nhân Mã[12:1672] q17; chọn 1×Đại Thánh Chí Tôn[12:2145] q17 |
| 6083 | 2 | Túi Quà Thần Thú Tím (1.69) | mô tả | chọn 1×Thỏ Baby[12:903] q17; chọn 1×Momo[12:776] q17; chọn 1×Nhím Xanh[12:876] q17; chọn 1×Kim Hổ[12:735] q17; chọn 1×Công Chúa Ác Ma[12:722] q17; chọn 1×Hoàng Tử Thiên Sứ[12:721] q17; chọn 1×Kỳ Kỳ[12:1270] q17; chọn 1×Hắc Nhân Mã[12:1672] q17; chọn 1×Đại Thánh Chí Tôn[12:2145] q17 |
| 6084 | 2 | Túi Quà Thần Thú Tím (1.72) | mô tả | chọn 1×Thỏ Baby[12:903] q17; chọn 1×Momo[12:776] q17; chọn 1×Nhím Xanh[12:876] q17; chọn 1×Kim Hổ[12:735] q17; chọn 1×Công Chúa Ác Ma[12:722] q17; chọn 1×Hoàng Tử Thiên Sứ[12:721] q17; chọn 1×Kỳ Kỳ[12:1270] q17; chọn 1×Hắc Nhân Mã[12:1672] q17; chọn 1×Đại Thánh Chí Tôn[12:2145] q17 |
| 6085 | 2 | Túi Quà Thần Thú Tím (1.75) | mô tả | chọn 1×Thỏ Baby[12:903] q18; chọn 1×Momo[12:776] q18; chọn 1×Nhím Xanh[12:876] q18; chọn 1×Kim Hổ[12:735] q18; chọn 1×Công Chúa Ác Ma[12:722] q18; chọn 1×Hoàng Tử Thiên Sứ[12:721] q18; chọn 1×Kỳ Kỳ[12:1270] q18; chọn 1×Hắc Nhân Mã[12:1672] q18; chọn 1×Đại Thánh Chí Tôn[12:2145] q18 |
| 6086 | 2 | Túi Quà Thần Thú Tím (1.78) | mô tả | chọn 1×Thỏ Baby[12:903] q18; chọn 1×Momo[12:776] q18; chọn 1×Nhím Xanh[12:876] q18; chọn 1×Kim Hổ[12:735] q18; chọn 1×Công Chúa Ác Ma[12:722] q18; chọn 1×Hoàng Tử Thiên Sứ[12:721] q18; chọn 1×Kỳ Kỳ[12:1270] q18; chọn 1×Hắc Nhân Mã[12:1672] q18; chọn 1×Đại Thánh Chí Tôn[12:2145] q18 |
| 6087 | 2 | Túi Quà Thần Thú Tím (1.81) | mô tả | chọn 1×Thỏ Baby[12:903] q18; chọn 1×Momo[12:776] q18; chọn 1×Nhím Xanh[12:876] q18; chọn 1×Kim Hổ[12:735] q18; chọn 1×Công Chúa Ác Ma[12:722] q18; chọn 1×Hoàng Tử Thiên Sứ[12:721] q18; chọn 1×Kỳ Kỳ[12:1270] q18; chọn 1×Hắc Nhân Mã[12:1672] q18; chọn 1×Đại Thánh Chí Tôn[12:2145] q18 |
| 6088 | 2 | Túi Quà Thần Thú Tím (1.84) | mô tả | chọn 1×Thỏ Baby[12:903] q18; chọn 1×Momo[12:776] q18; chọn 1×Nhím Xanh[12:876] q18; chọn 1×Kim Hổ[12:735] q18; chọn 1×Công Chúa Ác Ma[12:722] q18; chọn 1×Hoàng Tử Thiên Sứ[12:721] q18; chọn 1×Kỳ Kỳ[12:1270] q18; chọn 1×Hắc Nhân Mã[12:1672] q18; chọn 1×Đại Thánh Chí Tôn[12:2145] q18 |
| 6089 | 2 | Túi Quà Thần Thú Tím (1.87) | mô tả | chọn 1×Thỏ Baby[12:903] q19; chọn 1×Momo[12:776] q19; chọn 1×Nhím Xanh[12:876] q19; chọn 1×Kim Hổ[12:735] q19; chọn 1×Công Chúa Ác Ma[12:722] q19; chọn 1×Hoàng Tử Thiên Sứ[12:721] q19; chọn 1×Kỳ Kỳ[12:1270] q19; chọn 1×Hắc Nhân Mã[12:1672] q19; chọn 1×Đại Thánh Chí Tôn[12:2145] q19 |
| 6091 | 4 | Túi Quà Pháp Thuật Vô Biên | mô tả | 5×Kim Cương[29:16] q16; 2×Tinh Hồn Linh Giáp[29:2335]; 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Túi Quà Hỗn Độn Ma Tinh (20)[29:4944]; 1×Lễ Hộp Hắc Diệu Thạch[29:5262]; +5.00% 1×Túi Thú Thạch Cam Tự Chọn[29:6028]; +5.00% 1×Pháo Kích[29:1885]; +5.00% 1×Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển[29:3755] |
| 6128 | 1 | Thời Trang Rilakkuma (1 Ngày) | tên túi | 1×Thời Trang Rilakkuma (1 Ngày)[19:2200] |
| 6129 | 1 | Thời Trang Rilakkuma (15 Ngày) | tên túi | 1×Thời Trang Rilakkuma (15 Ngày)[19:2201] |
| 6130 | 1 | Thời Trang Rilakkuma (30 Ngày) | tên túi | 1×Thời Trang Rilakkuma (30 Ngày)[19:2202] |
| 6131 | 1 | Thời Trang Rilakkuma (90 Ngày) | tên túi | 1×Thời Trang Rilakkuma (90 Ngày)[19:2203] |
| 6132 | 3 | Túi Quà Moltres | mô tả | 1×Moltres[12:2221] q15; +5.00% 1×Thiên Địa Linh Thạch[29:6133] |
| 6134 | 4 | Túi Quà Moltres Cực Đại | mô tả | 12×Túi Quà Moltres[29:6132]; 1×Nội Đơn Tinh Linh[29:3014] |
| 6139 | 4 | Túi Quà Tích Lũy Nạp 1 | mô tả | 300×Thăng Tinh Thạch[29:5]; 1×Túi Quà Cánh Xanh Dương[29:3376] |
| 6140 | 4 | Túi Quà Tích Lũy Nạp 2 | mô tả | 500×Thăng Tinh Thạch[29:5]; 2×Túi Quà Cánh Xanh Dương[29:3376]; 2×Sách Huấn Luyện Pet Cao Cấp[29:1367] |
| 6141 | 4 | Túi Quà Tích Lũy Nạp 3 | mô tả | 800×Thăng Tinh Thạch[29:5]; 3×Túi Quà Cánh Xanh Dương[29:3376]; 3×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967] |
| 6142 | 4 | Túi Quà Tích Lũy Nạp 4 | mô tả | 1000×Thăng Tinh Thạch[29:5]; 4×Túi Quà Cánh Xanh Dương[29:3376]; 4×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Thời Trang Baymax[19:2052]; 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967] |
| 6143 | 4 | Túi Quà Tích Lũy Nạp 5 | mô tả | 1×Viễn Cổ Thần Binh (Trợ Thủ)[29:1500]; 1×Thời Trang Baymax (30 Ngày)[19:2040]; 1×Túi Quà Cánh Tím[29:3377]; 4×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967] |
| 6144 | 4 | Túi Quà Tích Lũy Nạp 6 | mô tả | 1×Viễn Cổ Thần Binh[29:1466]; 1×Thời Trang Baymax (30 Ngày)[19:2040]; 1×Baymax (30 Ngày)[19:2041]; 2×Túi Quà Cánh Tím[29:3377]; 1×Ấn Chương Đấu Pet[29:4162]; 1×Túi Bảo Thạch Cấp 4[29:1643]; 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967] |
| 6145 | 4 | Túi Quà Tích Lũy Nạp 7 | mô tả | 1×Viễn Cổ Thần Binh[29:1466]; 1×Thời Trang Baymax (30 Ngày)[19:2040]; 1×Baymax (30 Ngày)[19:2041]; 3×Túi Quà Cánh Tím[29:3377]; 1×Ấn Chương Đấu Pet[29:4162]; 2×Túi Bảo Thạch Cấp 4[29:1643]; 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967]; 1×Túi Quà Sách Kỹ Năng[29:5989] |
| 6146 | 4 | Túi Quà Tích Lũy Nạp 8 | mô tả | 1×Viễn Cổ Thần Binh[29:1466]; 1×Viễn Cổ Thần Binh (Trợ Thủ)[29:1500]; 1×Thời Trang Baymax (30 Ngày)[19:2040]; 1×Baymax (30 Ngày)[19:2041]; 1×Hồn Thỏ Peter[29:5304]; 3×Túi Quà Cánh Tím[29:3377]; 2×Ấn Chương Đấu Pet[29:4162]; 2×Túi Bảo Thạch Cấp 4[29:1643]; 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967]; 1×Túi Quà Sách Kỹ Năng[29:5989] |
| 6147 | 4 | Túi Quà Tích Lũy Nạp 9 | mô tả | 1×Viễn Cổ Thần Binh[29:1466]; 1×Viễn Cổ Thần Binh (Trợ Thủ)[29:1500]; 1×Thời Trang Baymax (30 Ngày)[19:2040]; 1×Baymax (30 Ngày)[19:2041]; 1×Hồn Thỏ Peter[29:5304]; 4×Túi Quà Cánh Tím[29:3377]; 3×Ấn Chương Đấu Pet[29:4162]; 2×Túi Bảo Thạch Cấp 4[29:1643]; 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967]; 1×Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển[29:3755] |
| 6148 | 4 | Túi Quà Tích Lũy Nạp 10 | mô tả | 1×Viễn Cổ Thần Binh[29:1466]; 1×Viễn Cổ Thần Binh (Trợ Thủ)[29:1500]; 1×Cánh Chiến Thần Hoàng Kim[19:1911]; 1×Thời Trang Baymax (30 Ngày)[19:2040]; 1×Baymax (30 Ngày)[19:2041]; 1×Hồn Thỏ Peter[29:5304]; 5×Túi Quà Cánh Tím[29:3377]; 3×Ấn Chương Đấu Pet[29:4162]; 3×Túi Bảo Thạch Cấp 4[29:1643]; 1×Huy Chương Tôi Yêu Vua Pháp Thuật[29:2967]; 1×Túi Quà Sách Kỹ Năng Cao Cấp Kinh Điển[29:3755] |
| 6149 | 4 | Top1 Đấu Pet | mô tả | 1×Mê Vụ Vi[19:1622]; 1×Nội Đơn Huyền Thú[29:408]; 10×Thuốc Tăng Trưởng Pet Siêu Cấp Loại D[29:1836] |
| 6150 | 4 | Top2 Đấu Pet | mô tả | 1×Mê Vụ Vi[19:1622]; 1×Nội Đơn Tử Cầm[29:407]; 10×Thuốc Tăng Trưởng Pet Siêu Cấp Loại D[29:1836] |
| 6151 | 4 | Top3 Đấu Pet | mô tả | 1×Mê Vụ Vi[19:1622]; 1×Nội Đơn Long Tâm[29:405]; 10×Thuốc Tăng Trưởng Pet Siêu Cấp Loại D[29:1836] |
| 6152 | 4 | Top4-5 Đấu Pet | mô tả | 1×Dụng Cụ Phóng Điện Bắt Cá[19:1630]; 10×Thuốc Tăng Trưởng Pet Siêu Cấp Loại D[29:1836] |
| 6166 | 6 | Túi Quà Bạch Kim | mô tả | 1×Túi Quà Chí Tôn[29:3360] |
| 6167 | 6 | Túi Quà Kim Cương. | mô tả | 1×Túi Quà Chí Tôn[29:3360] |
| 6168 | 4 | Túi Quà Lá Bánh Ú | mô tả | rút 1×Lá Bánh Ú Xanh[29:6169]; rút 1×Lá Bánh Ú Nâu[29:6170]; rút 1×Lá Bánh Ú Bạc[29:6171]; rút 1×Lá Bánh Ú Vàng[29:6172] |
| 6185 | 4 | Túi Quà Bánh Ú Lớn | mô tả | 1×Bánh Ú Xanh[29:6173] |
| 6186 | 4 | Túi Quà Lá Bánh Ú Cao Cấp | mô tả | rút 1×Lá Bánh Ú Nâu[29:6170]; rút 1×Lá Bánh Ú Bạc[29:6171]; rút 1×Lá Bánh Ú Vàng[29:6172] |
| 6206 | 4 | Túi Quà Tích Lũy I | mô tả | 800×Thăng Tinh Thạch[29:5]; 40×Lông Vũ Thăng Tinh[29:2906]; 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 10×Long Diên Hương[29:2002]; 1×Túi Quà Kinh Nghiệm Ấn Chương[29:5114] |
| 6207 | 4 | Túi Quà Tích Lũy II | mô tả | 1000×Thăng Tinh Thạch[29:5]; 60×Lông Vũ Thăng Tinh[29:2906]; 2×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 20×Long Diên Hương[29:2002]; 2×Túi Quà Kinh Nghiệm Ấn Chương[29:5114] |
| 6208 | 4 | Túi Quà Tích Lũy III | mô tả | 1500×Thăng Tinh Thạch[29:5]; 3×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 30×Long Diên Hương[29:2002]; 2×Túi Quà Kinh Nghiệm Ấn Chương[29:5114]; 1×Túi Quà Cánh Tím[29:3377] |
| 6209 | 4 | Túi Quà Tích Lũy IV | mô tả | 40×Long Diên Hương[29:2002]; 3×Túi Quà Kinh Nghiệm Ấn Chương[29:5114]; 2×Túi Quà Cánh Tím[29:3377]; 1×Túi Bảo Thạch Cấp 4[29:1643] |
| 6210 | 4 | Túi Quà Tích Lũy V | mô tả | 40×Long Diên Hương[29:2002]; 5×Túi Quà Kinh Nghiệm Ấn Chương[29:5114]; 1×Túi Quà Cánh Tím[29:3377]; rút 2×Thượng Hạng Mệnh Thạch[29:55]; rút 2×Thượng Hạng Trí Thạch[29:56]; rút 2×Thượng Hạng Lực Thạch[29:57]; rút 2×Thượng Hạng Thần Thạch[29:58]; rút 2×Thượng Hạng Xảo Thạch[29:59]; rút 2×Thượng Hạng Nguyệt Thạch[29:89]; rút 2×Thượng Hạng Hỗn Thạch[29:90]; rút 2×Thượng Hạng Mộng Thạch[29:91]; rút 2×Thượng Hạng Tê Thạch[29:92]; … (19 dòng) |
| 6211 | 4 | Túi Quà Tích Lũy VI | mô tả | 5×Túi Quà Kinh Nghiệm Ấn Chương[29:5114]; 3×Túi Quà Cánh Tím[29:3377]; 1×Túi Bảo Thạch Cấp 4[29:1643]; 1×Túi Quà Sách Kỹ Năng[29:5989] |
| 6212 | 4 | Túi Quà Tích Lũy VII | mô tả | 7×Túi Quà Kinh Nghiệm Ấn Chương[29:5114]; 4×Túi Quà Cánh Tím[29:3377]; 2×Túi Bảo Thạch Cấp 4[29:1643]; 3×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Thánh Thú Viễn Cổ[29:4965]; 1×Túi Quà Thời Trang Cool Ngầu[29:5944] |
| 6213 | 4 | Túi Quà Tích Lũy VIII | mô tả | 10×Túi Quà Kinh Nghiệm Ấn Chương[29:5114]; 5×Túi Quà Cánh Tím[29:3377]; 3×Túi Bảo Thạch Cấp 4[29:1643]; 3×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Thánh Thú Viễn Cổ[29:4965]; 1×Túi Quà Thời Trang Cool Ngầu[29:5944] |
| 6214 | 4 | Túi Quà Tích Lũy IX | mô tả | 10×Túi Quà Kinh Nghiệm Ấn Chương[29:5114]; 5×Túi Quà Cánh Tím[29:3377]; 3×Túi Bảo Thạch Cấp 4[29:1643]; 3×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Thánh Thú Viễn Cổ[29:4965]; 1×Túi Quà EXP Mệnh Hồn Cao Cấp[29:4857]; 1×Túi Quà Thời Trang Cool Ngầu[29:5944] |
| 6215 | 3 | Túi Quà Cấp 100 | mô tả | 1×Thỏ Baby[12:903] q20; 1×Cà Rốt Thần Kỳ[29:2793] |
| 6247 | 4 | Gói Quà Sinh Nhật | mô tả | 1×Thời trang Thệ Ước Lam Ảo[19:2433]; 1×Túi Quà Phi Hành Hy Hữu[29:4970]; 1×Pháo Kích[29:1885]; 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963] |
| 6248 | 4 | Kỳ Linh Thạch (500) | mô tả | 500×Kỳ Linh Thạch[29:5974] |
| 6249 | 4 | Túi Phúc Niên | mô tả | rút 1×Tinh Hồn Chi Thực[29:3984]; rút 1×Quả Linh Tê[29:4029] |
| 6253 | 4 | Kỳ Linh Thạch (100) | mô tả | 100×Kỳ Linh Thạch[29:5974] |
| 6254 | 6 | Túi Phúc Niên (10) | mô tả | 10×Túi Phúc Niên[29:6249] |
| 6255 | 6 | Túi Phúc Niên (50) | mô tả | 50×Túi Phúc Niên[29:6249] |
| 6256 | 4 | Túi Kỷ Niệm Chương Pháp Thuật | mô tả | 1×Kỷ Niệm Chương Pháp Thuật[29:6232] |
| 6276 | 4 | Túi Quà Tiến Hóa Hoàn Mỹ | mô tả | 2×Túi Quà Lông Vũ Cấp 5[29:3838]; 2×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 60×Lông Vũ Phượng Hoàng[29:2937]; 5×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839]; 1×Long Diên Hương (40 cái)[29:2914]; 2×Linh Hồn Thạch Đặc Cấp[29:1662]; 16×Tinh Hồn Linh Giáp[29:2335]; 3×Chìa Khóa Linh Vũ[29:3690]; 5×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp[29:6278] |
| 6277 | 4 | Túi Quà Cả Đời Viên Mãn | mô tả | 2×Quả Linh Tê[29:4029]; 1×Túi Thiên Phú Thạch Cam[29:4597]; 5×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp[29:6278]; 1×Bảo Rương Phù Văn Hy Hữu Cam[29:5214]; 2×Túi Quà EXP Mệnh Hồn Cao Cấp[29:4857]; 2×Túi Quà Tự Chọn Lông Vũ Cấp 4[29:4924]; 3×Túi Quà Tự Chọn Pet Ảo Hóa Cam[29:5266] |
| 6278 | 4 | Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp | mô tả | 1×Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp[29:6273] |
| 6279 | 4 | Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp (20 Cái) | mô tả | 20×Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp[29:6273] |
| 6280 | 4 | Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp (50 Cái) | mô tả | 50×Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp[29:6273] |
| 6281 | 4 | Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp (100 Cái) | mô tả | 100×Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp[29:6273] |
| 6294 | 2 | Túi Tự Chọn Chân Hồn | tên túi | chọn 1×Hồn Thỏ Peter[29:5304]; chọn 1×Hồn Kagemusha[29:5305]; chọn 1×Hồn Hồn Ngự Lâm Thiết Vệ[29:5342]; chọn 1×Chân Hồn Cute Lạc Lối[29:6187]; chọn 1×Himegami Aisa (15 Ngày)[29:6295] |
| 6296 | 3 | Túi Quà Võ Sĩ Shiba Tím | mô tả | 1×Võ Sĩ Shiba[12:2246] q19 |
| 6297 | 3 | Túi Quà Võ Sĩ Shiba | mô tả | 1×Võ Sĩ Shiba[12:2246] q15 |
| 6301 | 1 | Thời Trang Cún GoGo (90 Ngày) | mô tả | 1×Thời Trang Cún GoGo (90 Ngày)[19:2251] |
| 6302 | 1 | Thời Trang Cún GoGo (30 Ngày) | mô tả | 1×Thời Trang Cún GoGo (30 Ngày)[19:2252] |
| 6303 | 1 | Thời Trang Cún GoGo (15 Ngày) | tên túi | 1×Thời Trang Cún GoGo (15 Ngày)[19:2253] |
| 6304 | 1 | Thời Trang Cún GoGo (1 Ngày) | mô tả | 1×Thời Trang Cún GoGo (1 Ngày)[19:2254] |
| 6475 | 4 | Đá Tẩy Luyện (50) | mô tả | 50×Đá Tẩy Luyện[29:3740] |
| 6491 | 4 | Túi Quà Ái Mộ May Mắn | mô tả | rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963] |
| 6501 | 3 | Túi Quà Burin | mô tả | 1×Burin[12:2249] q15 |
| 6502 | 3 | Túi Quà Burin Tím | mô tả | 1×Burin[12:2249] q19 |
| 6503 | 4 | Túi Quà Kỷ Hợi | mô tả | rút 1×Bích Hải Triều Sinh (30 Ngày)[29:6257]; rút 1×Lam Châu (30 Ngày)[29:6258]; rút 1×Phụng Cầu Hoàng (30 Ngày)[29:6259]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963]; rút 1×May Mắn[29:2773]; rút 1×Túi Quà Burin Tím[29:6502] |
| 6512 | 4 | Túi Quà Hấp Dẫn | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 50×Đá Tẩy Luyện[29:3740]; 1×Túi Quà Chìa Khóa[29:3837]; 2×Lễ Hộp Hắc Diệu Thạch[29:5262]; 10×Túi Quà Kim Cương Cấp 4[29:5247] |
| 6513 | 4 | Túi Quà Băng Lửa | mô tả | 1×Túi Quà EXP Ấn Chương Cao Cấp[29:5275]; 1×Túi Quà Mỹ Vị[29:3900]; 20×Linh Phiến Bạo Kích Phù[29:3628]; 2×Bảo Rương Phù Văn Tím[29:5209]; 1×Túi Quà Lông Vũ Cấp 5[29:3838] |
| 6514 | 4 | Túi Quà Như Mưa Đầu Hạ | mô tả | 1×Bảo Rương Phù Văn Hy Hữu Cam[29:5214]; 1×Ấn Chương Đấu Pet[29:4162]; 1×Thời Trang Sơ Hạ[19:2331]; 1×Túi Quà Mộng Mơ[29:3836]; 3×Đá May Mắn Cam[29:2326]; 1×Túi Quà Lông Vũ Cấp 5[29:3838]; 5×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839]; 1×Lông Vũ Chúc Phúc Cao Cấp[29:3017]; 1×Túi Quà Tự Chọn Pet Ảo Hóa Cam[29:5266] |
| 6516 | 4 | Túi Quà Thiên Phú Thạch Xanh Lục | mô tả | 1×Mảnh Vụn Tinh Hồn[29:4724] |
| 6529 | 4 | Túi Quà Lớn Tâm Động Ngọt Ngào | mô tả | 1×Tiêu Diêu Phù Cao Cấp (1 giờ)[29:2948]; 1×Đông Huyền Lệnh Kỳ (Cam)[29:1335]; 1×Sách Dịch Chuyển Mật Đạo[29:128]; 1×Sách Mở Rộng Túi Đồ[29:325]; 1×Sách Mở Rộng Túi Đựng Pet[29:326] |
| 6543 | 4 | Hộp Quà 4 Nhân Kiểu Quảng | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Túi Bụi Ảo Năng[29:5948]; 1×Túi Quà Chìa Khóa[29:3837]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6544 | 4 | Hộp Quà Bánh Đậu Hoa Hồng | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 5×Nội Đơn Huyền Thú[29:408]; 5×Nội Đơn Chúc Phúc[29:2276]; 2×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 2×Hoàng Kim Lễ (Lớn)[29:653]; 1×Túi Quà Thời Trang Sang Trọng[29:6542] |
| 6545 | 4 | Hộp Quà Trứng Gà Hạt Sen | mô tả | 24×Tinh Hồn Linh Giáp[29:2335]; 2×Ấn Chương Đấu Pet[29:4162]; 2×Túi Quà Mộng Mơ[29:3836]; 2×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 4×Hoàng Kim Lễ (Lớn)[29:653]; 1×Huy Chương Hồng Diệp Thêm Hương[29:6541] |
| 6546 | 4 | Túi Quà Lễ Hội May Mắn | mô tả | rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; rút 1×Túi Quà Mộng Mơ[29:3836]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963]; rút 1×Túi Tự Chọn Chân Hồn[29:6294] |
| 6555 | 4 | Túi Quà Pet Hoàng Kim | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 5×Nội Đơn Huyền Thú[29:408]; 5×Nội Đơn Chúc Phúc[29:2276]; 5×Túi Bụi Ảo Năng[29:5948]; 2×Hoàng Kim Lễ (Lớn)[29:653] |
| 6556 | 4 | Túi Quà Hồng Diệp Thêm Hương | mô tả | 24×Tinh Hồn Linh Giáp[29:2335]; 10×Chìa Khóa Vĩnh Hằng[29:5950]; 1×Túi Quà Mộng Mơ[29:3836]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 2×Hoàng Kim Lễ (Lớn)[29:653]; 1×Huy Chương Hồng Diệp Thêm Hương[29:6541] |
| 6557 | 4 | Túi Quà Ma Quái | mô tả | rút 1×Túi Quà Thẻ Bài Tinh Linh[29:3990]; rút 1×Sách Dạy Nấu Xúp Bí Ngô[29:2533]; rút 1×Bích Hải Triều Sinh (30 Ngày)[29:6257]; rút 1×Lam Châu (30 Ngày)[29:6258]; rút 1×Phụng Cầu Hoàng (30 Ngày)[29:6259]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963]; rút 1×Túi Quà Mộng Mơ[29:3836] |
| 6561 | 4 | Hộp Kẹo Noel | mô tả | 1×Kẹo Noel[29:6562] |
| 6563 | 4 | Túi Quà Tết Đại Cát | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Túi Quà Chìa Khóa[29:3837]; 5×Tinh Hồn Linh Giáp[29:2335]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6564 | 4 | Túi Quà Tết Khí Thế | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 4×Nội Đơn Huyền Thú[29:408]; 4×Nội Đơn Chúc Phúc[29:2276]; 1×Quả Linh Tê[29:4029]; 2×Hoàng Kim Lễ (Lớn)[29:653]; 1×Thời Trang Giáng Sinh Ước Nguyện Sao Băng (30 Ngày[19:2296] |
| 6565 | 4 | Túi Quà Tết Trùng Thiên | mô tả | 25×Tinh Hồn Linh Giáp[29:2335]; 3×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Mộng Mơ[29:3836]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 1×Vật Phẩm Bay Tuần Lộc Tinh Không (30 Ngày)[19:2297]; 4×Hoàng Kim Lễ (Lớn)[29:653] |
| 6566 | 4 | Túi Quà May Mắn Tết Nguyên Đán | mô tả | rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963]; rút 1×Túi Tự Chọn Chân Hồn[29:6294] |
| 6575 | 2 | Bảo Rương Tự Chọn Hắc Diệu Thạch | mô tả | chọn 1×Túi Hắc Diệu Thạch Xa Hoa[29:5289]; chọn 1×Bảo Rương Hắc Diệu Thạch Xa Hoa[29:6284] |
| 6582 | 3 | Túi Quà Jery | mô tả | 1×Jery[12:2273] q15; +5.00% 1×Phô Mai Ngọt Ngào[29:6584] |
| 6583 | 3 | Túi Quà Jery Tím | mô tả | 1×Jery[12:2273] q19; +5.00% 1×Phô Mai Ngọt Ngào[29:6584] |
| 6585 | 4 | Túi Quà May Mắn Ngọt Ngào | mô tả | rút 1×Túi Quà Jery Tím[29:6583]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963] |
| 6586 | 4 | Matcha Chocolate | mô tả | 1×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 1×Chìa Khóa Vĩnh Hằng[29:5950]; 1×Túi Quà Chìa Khóa[29:3837]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6587 | 4 | Chocolate Việt Quất | mô tả | 2×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 4×Nội Đơn Huyền Thú[29:408]; 4×Nội Đơn Chúc Phúc[29:2276]; 2×Hoàng Kim Lễ (Lớn)[29:653]; 1×Thời Trang Tha Thứ (30 Ngày)[19:2288] |
| 6598 | 4 | Túi Quà Ngày Lễ Ẩm Thực | mô tả | 2×Bánh Trôi Thần Kỳ[29:4584]; 2×Kem Ngọt Ngào[29:3439]; 2×Truyền Thuyết Thất Tịch - Hoàn Chỉnh[29:3890] |
| 6599 | 4 | Túi Quà Quốc Tế Thiếu Nhi May Mắn | mô tả | rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; rút 1×Túi Quà Mộng Mơ[29:3836]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963]; rút 1×Túi Tự Chọn Chân Hồn[29:6294] |
| 6606 | 4 | Túi Quà Bạch Ngân | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Túi Quà Chìa Khóa[29:3837]; 1×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6607 | 4 | Túi Quà Hoàng Kim | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 5×Nội Đơn Huyền Thú[29:408]; 5×Nội Đơn Chúc Phúc[29:2276]; 1×Tinh Hồn Chi Thực[29:3984]; 2×Hoàng Kim Lễ (Lớn)[29:653]; 1×Túi Quà Thời Trang Sang Trọng[29:6542] |
| 6613 | 4 | Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Đặc Cung | mô tả | 1-650×Dược Thủy Tiến Hóa Thú Cưỡi[29:3805] |
| 6614 | 4 | Túi Quà Bụi Vô Hạn Đặc Cung (55 Cái) | mô tả | 55×Bụi Vô Hạn[29:4841] |
| 6626 | 4 | Túi Quà Tình Nhân Bất Ngờ | mô tả | rút 1×Túi Quà Long Tiểu Thanh Tím[29:6694]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963]; rút 1×Túi Tự Chọn Chân Hồn[29:6294] |
| 6628 | 4 | Túi Quà Ngân Hà Bao La | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Túi Bụi Ảo Năng[29:5948]; 1×Túi Quà Chìa Khóa[29:3837]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6629 | 4 | Túi Quà Ngưu Lang Chức Nữ | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 5×Nội Đơn Huyền Thú[29:408]; 5×Nội Đơn Chúc Phúc[29:2276]; 1×Tinh Hồn Chi Thực[29:3984]; 2×Hoàng Kim Lễ (Lớn)[29:653]; 1×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575] |
| 6630 | 4 | Túi Quà Gặp Gỡ Cầu Ô Thước | mô tả | 24×Tinh Hồn Linh Giáp[29:2335]; 1×Ấn Chương Đấu Pet[29:4162]; 2×Túi Quà Mộng Mơ[29:3836]; 2×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 4×Hoàng Kim Lễ (Lớn)[29:653] |
| 6631 | 1 | Vật Phẩm Bay Cốt Lôi Long (30 Ngày) | mô tả | 1×Vật Phẩm Bay Cốt Lôi Long (30 Ngày)[19:2292] |
| 6632 | 2 | Túi Quà Tự Chọn Thú Cưỡi (Dành Riêng Sự Kiện Tiêu | mô tả | chọn 1×Túi Quà Hồng Liên Bôn Lôi[29:4803]; chọn 1×Túi Quà Hàn Sương Thiểm Điện[29:4804]; chọn 1×Túi Quà Thú Cưỡi Burin[29:6492] |
| 6633 | 2 | Túi Quà Tự Chọn Thời Trang (Dành Riêng Sự Kiện Tiê | mô tả | chọn 1×Phụng Cầu Hoàng[19:2226]; chọn 1×Lam Châu[19:2225]; chọn 1×Bích Hải Triều Sinh[19:2224]; chọn 1×Shuke Và Beita[19:2274]; chọn 1×Thời Trang Cún GoGo (30 Ngày)[19:2252] |
| 6637 | 4 | Phần Thưởng Hạng Nhất Tiêu Trừ | mô tả | 20×Túi Quà Tự Chọn Hắc Diệu Thạch (Dành Riêng Sự Kiện[29:6634]; 1×Huy Chương Vua Tiêu Trừ (14 Ngày)[29:6645] |
| 6638 | 4 | Phần Thưởng Hạng Nhì Tiêu Trừ | mô tả | 16×Túi Quà Tự Chọn Hắc Diệu Thạch (Dành Riêng Sự Kiện[29:6634]; 1×Huy Chương Đại Sư Tiêu Trừ (14 Ngày)[29:6644] |
| 6639 | 4 | Phần Thưởng Hạng Ba Tiêu Trừ | mô tả | 10×Túi Quà Tự Chọn Hắc Diệu Thạch (Dành Riêng Sự Kiện[29:6634]; 1×Huy Chương Cao Thủ Tiêu Trừ (14 Ngày)[29:6643] |
| 6640 | 6 | Phần Thưởng Hạng Bốn Năm Tiêu Trừ | mô tả | 6×Túi Quà Tự Chọn Hắc Diệu Thạch (Dành Riêng Sự Kiện[29:6634] |
| 6641 | 6 | Phần Thưởng Hạng 6-10 Tiêu Trừ | mô tả | 3×Túi Quà Tự Chọn Hắc Diệu Thạch (Dành Riêng Sự Kiện[29:6634] |
| 6642 | 6 | Phần Thưởng Hạng 11-20 Tiêu Trừ | mô tả | 1×Túi Quà Tự Chọn Hắc Diệu Thạch (Dành Riêng Sự Kiện[29:6634] |
| 6656 | 4 | Túi Quà Kim Thu Bạch Ngân | mô tả | 1×Chìa Khóa Vĩnh Hằng[29:5950]; 1×Túi Bụi Ảo Năng[29:5948]; 1×Túi Quà Chìa Khóa[29:3837]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6657 | 4 | Túi Quà Kim Thu Hoàng Kim | mô tả | 2×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 5×Nội Đơn Huyền Thú[29:408]; 5×Nội Đơn Chúc Phúc[29:2276]; 1×Tinh Hồn Chi Thực[29:3984]; 2×Hoàng Kim Lễ (Lớn)[29:653]; 1×Dark Ranger (30 Ngày)[19:2294] |
| 6658 | 4 | Túi Quà Kim Thu Bạch Kim | mô tả | 5×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 2×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Mộng Mơ[29:3836]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 4×Hoàng Kim Lễ (Lớn)[29:653]; 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963] |
| 6660 | 2 | Túi Quà Giảm Giá Tự Chọn【Thời Hạn 1 Giờ】 | mô tả | chọn 1×Túi Quà Mệnh Hồn Kinh Điển Mới[29:4720]; chọn 1×Bảo Rương Phù Văn Cam Tự Chọn【Trả Phí Và Giới Hạn[29:6666]; chọn 1×Túi Thú Thạch Cam Tự Chọn[29:6028]; chọn 1×Túi Chân Hồn Tự Chọn【Trả Phí Và Giới Hạn 1 Giờ】[29:6668]; chọn 1×Túi Kỹ Năng Tinh Linh【Trả Phí Và Giới Hạn 1 Giờ】[29:6669]; chọn 1×Túi Sách Kỹ Năng Hy Hữu【Trả Phí Và Giới Hạn 1 Giờ】[29:6670]; chọn 1×Túi Thiên Phú Thạch Cam Cấp 4【Trả Phí Và Giới Hạn[29:6671]; chọn 1×Túi Lông Vũ Hiếm Tự Chọn Cấp 5【Trả Phí Và Giới Hạn[29:6672]; 1×Túi Quà Kỳ Linh Thạch Siêu Cấp【Trả Phí Và Giới Hạn[29:6661]; 1×Bảo Rương Phù Văn Hy Hữu Cam【Trả Phí Và Giới Hạn 1[29:6662]; 1×Túi Quà Mộng Mơ【Trả Phí Và Giới Hạn 1 Giờ】[29:6663] |
| 6661 | 7 | Túi Quà Kỳ Linh Thạch Siêu Cấp【Trả Phí Và Giới Hạn | tên túi (bản miễn phí Túi Quà Kỳ Linh Thạch Siêu Cấp) | 1000×Kỳ Linh Thạch[29:5974] |
| 6662 | 7 | Bảo Rương Phù Văn Hy Hữu Cam【Trả Phí Và Giới Hạn 1 | tên túi (bản miễn phí Bảo Rương Phù Văn Hy Hữu Cam) | 1×Bảo Rương Phù Văn Hy Hữu Cam[29:5214] |
| 6663 | 7 | Túi Quà Mộng Mơ【Trả Phí Và Giới Hạn 1 Giờ】 | tên túi (bản miễn phí Túi Quà Mộng Mơ) | chọn 1×Túi Quà Thần Thú Tím[29:3691]; chọn 1×Túi Quà Cánh Tím[29:3377] |
| 6664 | 7 | Túi Pet Ảo Hóa Cam Tự Chọn【Trả Phí Và Giới Hạn 1 G | tên túi (bản miễn phí Túi Quà Tự Chọn Pet Ảo Hóa Cam) | chọn 1×Thiên Ma Chiến Tướng[12:2073] q25; chọn 1×Thái Cổ Cự Nhân[12:2075] q25; chọn 1×Mãng Xà Thượng Cổ[12:2076] q25; chọn 1×Nai Xanh[12:1671] q25; chọn 1×Ma Nh?n[12:2074] q25 |
| 6665 | 7 | Túi Tân Mệnh Hồn Kinh Điển【Trả Phí Và Giới Hạn 1 G | tên túi | 1×Túi Quà Mệnh Hồn Kinh Điển Mới[29:4720] |
| 6666 | 7 | Bảo Rương Phù Văn Cam Tự Chọn【Trả Phí Và Giới Hạn | tên túi (bản miễn phí Bảo Rương Phù Văn Cam) | 1×Bảo Rương Phù Văn Cam[29:5210] |
| 6667 | 7 | Túi Thú Thạch Cam Tự Chọn【Trả Phí Và Giới Hạn 1 Gi | tên túi (bản miễn phí Túi Thú Thạch Cam Tự Chọn) | 1×Túi Thú Thạch Cam Tự Chọn[29:6028] |
| 6668 | 7 | Túi Chân Hồn Tự Chọn【Trả Phí Và Giới Hạn 1 Giờ】 | tên túi (bản miễn phí Túi Tự Chọn Chân Hồn) | chọn 1×Hồn Thỏ Peter[29:5304]; chọn 1×Hồn Kagemusha[29:5305]; chọn 1×Hồn Hồn Ngự Lâm Thiết Vệ[29:5342]; chọn 1×Chân Hồn Cute Lạc Lối[29:6187]; chọn 1×Himegami Aisa (15 Ngày)[29:6295] |
| 6669 | 7 | Túi Kỹ Năng Tinh Linh【Trả Phí Và Giới Hạn 1 Giờ】 | tên túi (bản miễn phí Túi Kỹ Năng Tinh Linh) | chọn 1×Tinh Linh Xung Kích[29:3577]; chọn 1×Tinh Linh Tập Kích[29:3578] |
| 6671 | 7 | Túi Thiên Phú Thạch Cam Cấp 4【Trả Phí Và Giới Hạn | tên túi | 1×Túi Thiên Phú Thạch Cam[29:4597] |
| 6672 | 7 | Túi Lông Vũ Hiếm Tự Chọn Cấp 5【Trả Phí Và Giới Hạn | tên túi | chọn 1×Lông Vũ Cường Tráng[29:3146]; chọn 1×Lông Vũ Ác Ma[29:3147]; chọn 1×Lông Vũ Chiến Thần[29:3148]; chọn 1×Lông Vũ Ma Thần[29:3149]; chọn 1×Lông Vũ Thủ Hộ[29:3150]; chọn 1×Lông Vũ Niết Bàn[29:3151]; chọn 1×Lông Vũ Thần Ân[29:3152]; chọn 1×Lông Vũ Thánh Quang[29:3153]; chọn 1×Lông Vũ Mộng Mị[29:3154]; chọn 1×Lông Vũ Tà Niệm[29:3155]; chọn 1×Lông Vũ Phách Y[29:3156]; chọn 1×Lông Vũ Dera[29:3157]; … (16 dòng) |
| 6673 | 4 | Túi Tinh Hồn Linh Giáp (72h) | mô tả | 3×Tinh Hồn Linh Giáp[29:2335] |
| 6674 | 4 | Túi Thời Quang Siêu Trị (72h) | mô tả | 1×Túi Quà Chìa Khóa[29:3837]; 1×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839]; 1×Chìa Khóa Kỳ Linh[29:6029] |
| 6675 | 4 | Túi Thời Quang Thần Thú (72h) | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Túi Quà Tẩy Tủy Đan Cao Cấp[29:3368]; 1×Túi Quà Mộng Mơ[29:3836] |
| 6676 | 4 | Túi Thời Quang Tân Nhân (72h) | mô tả | 1×Lễ Hộp Bí Ngân[29:5208]; 1×Long Diên Hương (40 cái)[29:2914]; 1×Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi[29:3839] |
| 6677 | 6 | Túi Thời Quang Pet Jery(72h) | mô tả | 4×Túi Quà Jery[29:6582] |
| 6678 | 4 | Túi Thời Quang Phát Tài (72h) | mô tả | rút 300×Kim Phiếu[30:4]; rút 3×Hoàng Kim Lễ (Nhỏ)[29:642] |
| 6679 | 1 | Thời Trang Giáng Sinh Ước Nguyện Sao Băng (30 Ngày | mô tả | 1×Thời Trang Giáng Sinh Ước Nguyện Sao Băng (30 Ngày[19:2296] |
| 6680 | 1 | Vật Phẩm Bay Tuần Lộc Tinh Không (30 Ngày) | mô tả | 1×Vật Phẩm Bay Tuần Lộc Tinh Không (30 Ngày)[19:2297] |
| 6690 | 4 | Túi Quà Sách Dạy Nấu Ăn Ngẫu Nhiên Cấp 5 | mô tả | rút 1×Sách Dạy Nấu Rượu Nếp[29:2462]; rút 1×Sách Dạy Nấu Trứng Cá Đuối[29:2463]; rút 1×Sách Dạy Nấu Kẹo Cà Phê[29:2464]; rút 1×Sách Dạy Nấu Xúc Xích Loại 2[29:2501]; rút 1×Sách Dạy Nấu Canh Xuất Thần[29:2540]; rút 1×Sách Dạy Nấu Cá Vược Tẩm Mật[29:2637]; rút 1×Sách Dạy Nấu Cá Lóc Chưng Rượu[29:2638]; rút 1×Sách Dạy Nấu Cá Sốt Cacao[29:2639]; rút 1×Hải Sản Xào Toàn Gia Phúc[29:1638] |
| 6691 | 4 | Túi Quà Sách Dạy Nấu Ăn Ngẫu Nhiên Cấp 6 | mô tả | rút 1×Sách Dạy Nấu Hải Sản Hấp[29:2632]; rút 1×Sách Dạy Nấu Canh Cá Hầm Bầu[29:2633]; rút 1×Sách Dạy Nấu Cá Lóc Hấp Mướp[29:2635]; rút 1×Sách Dạy Nấu Lẩu Hải Sản[29:2636]; rút 1×Sách Dạy Nấu Canh Mướp Cá Tuyết[29:2705]; rút 1×Sách Dạy Nấu Canh Cá Thập Cẩm[29:2712] |
| 6692 | 4 | Túi Quà Sách Dạy Nấu Ăn Ngẫu Nhiên Cấp 7 | mô tả | rút 1×Sách Dạy Nấu Bầu Nhồi Cá[29:2640]; rút 1×Sách Dạy Nấu Cá Xào Thạch Trúc[29:2641]; rút 1×Sách Dạy Nấu Cá Chiên Thảo Dược[29:2642]; rút 1×Sách Dạy Nấu Cá Gỗ Bảy Sắc[29:2643]; rút 1×Sách Dạy Nấu Canh Cá Dao[29:2644]; rút 1×Sách Dạy Nấu Salad Hoa Quả[29:2645]; rút 1×Sách Dạy Nấu Cá Dao Thủy Tinh[29:2646]; rút 1×Sách Dạy Nấu Cá Hầm Hoàng Kim[29:2647] |
| 6693 | 3 | Túi Quà Long Tiểu Thanh | mô tả | 1×Long Tiểu Thanh[12:2277] q15 |
| 6694 | 3 | Túi Quà Long Tiểu Thanh Tím | mô tả | 1×Long Tiểu Thanh[12:2277] q19 |
| 6704 | 1 | Thiên Ngưu Tinh Nghịch (30 Ngày) | mô tả | 1×Thiên Ngưu Tinh Nghịch (30 Ngày)[19:2311] |
| 6705 | 1 | Thời Trang Nghé Con (30 Ngày) | mô tả | 1×Thời Trang Nghé Con (30 Ngày)[19:2310] |
| 6706 | 1 | Túi Phúc Ngày Xuân | mô tả | 1×Thiên Ngưu Tinh Nghịch (30 Ngày)[19:2311] |
| 6716 | 3 | Túi Quà Pet Thần Kỳ | mô tả | 3×Jery[12:2273] q15; 3×Long Tiểu Thanh[12:2277] q15 |
| 6718 | 4 | Túi Quà Tiêu Phí Kinh Hỷ | mô tả | rút 1×Yếu Quyết Hệ Người Sơ Cấp[29:436]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Jery Tím[29:6583]; rút 1×Túi Quà Long Tiểu Thanh Tím[29:6694]; rút 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963]; rút 1×Túi Tự Chọn Chân Hồn[29:6294] |
| 6737 | 4 | Túi Quà Đặc Huấn | mô tả | rút 1×Nội Đơn Bách Luyện[29:274]; rút 1×Định Hướng Phù[29:4181]; rút 1×Nguyệt Thần Thánh Dược[29:1037]; rút 1×Chocolate[29:1302]; rút 1×Hoa Hồng[29:1303]; rút 1×Thẻ Mê Ngữ[29:1405]; rút 1×Thẻ Minh Thần[29:1406]; rút 1×Túi Quà Chìa Khóa[29:3837] |
| 6738 | 4 | Túi Quà Ngân Hà Bao La 2021 | mô tả | 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 1×Túi Bụi Ảo Năng[29:5948]; 1×Túi Quà Chìa Khóa[29:3837]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6739 | 4 | Túi Quà Ngưu Lang Chức Nữ 2021 | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 5×Nội Đơn Huyền Thú[29:408]; 5×Nội Đơn Chúc Phúc[29:2276]; 1×Hoàng Kim Lễ (Lớn)[29:653]; 1×Túi Tự Chọn Chân Hồn[29:6294] |
| 6740 | 4 | Túi Quà Gặp Gỡ Cầu Ô Thước 2021 | mô tả | 24×Tinh Hồn Linh Giáp[29:2335]; 1×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Mộng Mơ[29:3836]; 4×Hoàng Kim Lễ (Lớn)[29:653]; 1×Túi Quà Tân Huy Chương (30 Ngày)[29:4963] |
| 6742 | 4 | Bánh Trung Thu Hạt Sen Vàng Trắng | mô tả | 1×Tinh Hoa Phù Văn[29:5215]; 1×Chìa Khóa Ý Chí Chiến Hồn[29:5356]; 1×Túi Quà Chìa Khóa[29:3837]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 1×Hoàng Kim Lễ (Lớn)[29:653]; 500×Kim Phiếu[30:4] |
| 6743 | 4 | Bánh Trung Thu Băng Tuyết | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 6×Nội Đơn Huyền Thú[29:408]; 6×Chìa Khóa Vĩnh Hằng[29:5950]; 1×Hoàng Kim Lễ (Lớn)[29:653]; 1×Vật Phẩm Bay Bán Nguyệt (30 Ngày)[19:2320] |
| 6745 | 1 | Túi Thời Trang Đêm Thu Sương Ảnh | mô tả | 1×Thời Trang Đêm Thu Sương Ảnh (30 Ngày)[19:2321] |
| 6746 | 4 | Túi Vật Phẩm Bay Bán Nguyệt | mô tả | 1×Thẻ Nhân Vật[29:2518] |
| 6747 | 4 | Túi Vật Phẩm Bay Tinh Linh Cuối Thu | mô tả | 1×Thẻ Nhân Vật[29:2518] |
| 6757 | 4 | Quả Trứng May Mắn Kinh Hỷ | mô tả | rút 1×Yếu Quyết Hệ Người Sơ Cấp[29:436]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Mộng Mơ[29:3836]; rút 1×Túi Tự Chọn Chân Hồn[29:6294] |
| 6766 | 4 | Túi Phúc Vàng | mô tả | 1×Chìa Khóa Vĩnh Hằng[29:5950]; 1×Túi Bụi Ảo Năng[29:5948]; 1×Túi Quà Chìa Khóa[29:3837]; 1×Túi Quà Sách Kỹ Năng Trung Cao Cấp[29:3012]; 2×Hoàng Kim Lễ (Lớn)[29:653] |
| 6767 | 4 | Túi Phúc Bạc | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 5×Nội Đơn Huyền Thú[29:408]; 5×Nội Đơn Chúc Phúc[29:2276]; 3×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6768 | 4 | Túi Phúc Kim Cương | mô tả | 25×Tinh Hồn Linh Giáp[29:2335]; 2×Ấn Chương Đấu Pet[29:4162]; 1×Túi Quà Cánh Pet Tím【Tốn Phí】[29:5708]; 7×Bảo Rương Tụ Linh Thạch[29:6769]; 3×Hoàng Kim Lễ (Lớn)[29:653]; 2×Thiên Ngưu Tinh Nghịch (30 Ngày)[19:2311] |
| 6777 | 1 | Túi Quà Pha Lê Băng Tuyết | mô tả | 1×Pha Lê Băng Tuyết (30 Ngày)[19:2325] |
| 6778 | 7 | Túi Quà Tụ Linh Thạch【Có Phí】 | mô tả | 5×Bảo Rương Tụ Linh Thạch[29:6769] |
| 6779 | 7 | Túi Quà Tuần Lộc Tinh Không【Có Phí】 | mô tả | 1×Vật Phẩm Bay Tuần Lộc Tinh Không (30 Ngày)[19:2297] |
| 6787 | 1 | Túi Thời Trang Gấu Rilakkuma | mô tả | 1×Thời Trang Gấu Rilakkuma[19:2335] |
| 6788 | 4 | Túi Quà Năm Mới Cát Tường | mô tả | rút 1×Bảo Rương Tụ Linh Thạch[29:6769]; rút 1×Yếu Quyết Hệ Người Sơ Cấp[29:436]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788] |
| 6797 | 3 | Túi Quà Kim Tước | mô tả | 1×Kim Tước[12:2279] q15; +5.00% 1×Ly Hỏa Chi Linh[29:6799] |
| 6798 | 3 | Túi Quà Kim Tước Tím | mô tả | 1×Kim Tước[12:2279] q19; +5.00% 1×Ly Hỏa Chi Linh[29:6799] |
| 6811 | 4 | Gói Lao Động Vinh Quang – Đồng | mô tả | 5×Bảo Rương Tụ Linh Thạch[29:6769]; 3×Bảo Rương Điêu Khắc[29:6524]; 2×Hoàng Kim Lễ (Lớn)[29:653] |
| 6812 | 4 | Gói Lao Động Vinh Quang – Bạc | mô tả | 4×Nội Đơn Huyền Thú[29:408]; 4×Nội Đơn Chúc Phúc[29:2276]; 1×Túi Thiên Phú Thạch Lam[29:4595]; 12×Bảo Rương Tụ Linh Thạch[29:6769]; 2×Hoàng Kim Lễ (Lớn)[29:653]; 7×Bảo Rương Điêu Khắc[29:6524] |
| 6813 | 4 | Gói Lao Động Vinh Quang – Vàng | mô tả | 9×Bảo Rương Điêu Khắc[29:6524]; 1×Ấn Chương Đấu Pet[29:4162]; 16×Bảo Rương Tụ Linh Thạch[29:6769]; 2×Túi Thiên Phú Thạch Lam[29:4595]; 3×Hoàng Kim Lễ (Lớn)[29:653]; 1×Huy Chương Xuân Nhật Hoa Khai (24 Ngày)[29:6883] |
| 6815 | 4 | Túi Quà Tiêu Phí Kình Hỉ 23 | mô tả | rút 1×Bảo Rương Tụ Linh Thạch[29:6769]; rút 1×Túi Quà Yếu Quyết Ma Thú Sơ Cấp[29:6831]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Mộng Mơ[29:3836]; rút 1×Túi Quà Long Tiểu Thanh[29:6693]; rút 1×Túi Quà Jery[29:6582] |
| 6816 | 1 | Túi Thời Trang Khu Rừng Cổ Tích (30 Ngày) | mô tả | 1×Thời Trang Khu Rừng Cổ Tích (30 Ngày)[19:2353] |
| 6825 | 4 | Túi Thất Tịch Bạc | mô tả | 5×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Túi Quà Chìa Khóa[29:3837]; 3×Chìa Khóa Vĩnh Hằng[29:5950]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6826 | 4 | Túi Quà Thất Tịch Vàng | mô tả | 2×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 4×Nội Đơn Huyền Thú[29:408]; 4×Nội Đơn Chúc Phúc[29:2276]; 12×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Hoàng Kim Lễ (Lớn)[29:653]; 1×Túi Tự Chọn Chân Hồn[29:6294] |
| 6827 | 4 | Túi Quà Thất Tịch Bạc | mô tả | 4×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 1×Túi Quà Mộng Mơ[29:3836]; 16×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Tinh Hồn Chi Thực[29:3984]; 3×Hoàng Kim Lễ (Lớn)[29:653]; 1×Thời Trang Bãi Biển Du Mộng (30 Ngày)[19:2354] |
| 6828 | 1 | Túi Thời Trang Bãi Biển Du Mộng (30 Ngày) | mô tả | 1×Thời Trang Bãi Biển Du Mộng (30 Ngày)[19:2354] |
| 6829 | 4 | Túi Quà Mỹ Thực Trung Thu | mô tả | 1×Xúp Gan Dê[29:307]; 1×Cá Lóc Hấp Mướp[29:2563]; 1×Canh Xuất Thần[29:2541]; 1×Cá Chiên Thảo Dược[29:2669]; 1×Toàn Gia Phúc[29:269]; 1×Hải Tiên Toàn Gia Phúc[29:382]; 1×Hải Sản Xào Toàn Gia Phúc[29:1638]; 1×Lẩu Hải Sản[29:2562]; 1×Bánh Trung Thu Nấm[29:1859] |
| 6832 | 1 | Túi Phi Hành Nguyệt Quế Dạ Ảnh | mô tả | 1×Phi Hành Nguyệt Quế Dạ Ảnh (30 Ngày)[19:2355] |
| 6842 | 1 | Túi Thời Trang Ca Vũ Hội | mô tả | 1×Thời Trang Ca Vũ Hội (30 Ngày)[19:2357] |
| 6844 | 4 | Túi Phúc X12 Vàng | mô tả | 1×Túi Quà Chìa Khóa[29:3837]; 5×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Hoàng Kim Lễ (Lớn)[29:653]; 1×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575] |
| 6845 | 4 | Túi Phúc X12 Bạc | mô tả | 2×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 5×Nội Đơn Huyền Thú[29:408]; 5×Nội Đơn Chúc Phúc[29:2276]; 12×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Hoàng Kim Lễ (Lớn)[29:653]; 1×Túi Quà Thời Trang Ấm Áp (30 Ngày)[29:6847] |
| 6846 | 4 | Túi Phúc X12 Kim Cương | mô tả | 4×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 1×Túi Quà Mộng Mơ[29:3836]; 16×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Quả Linh Tê[29:4029]; 3×Hoàng Kim Lễ (Lớn)[29:653] |
| 6847 | 1 | Túi Quà Thời Trang Ấm Áp (30 Ngày) | mô tả | 1×Thời Trang Ấm Áp (30 Ngày)[19:2358] |
| 6848 | 4 | Túi Quà Phần Thưởng Phụ Bản | mô tả | 1×Răng Sói Bạch Kim[29:2016]; 1×Nghi Thức Thạch Bản[29:293]; 1×Chìa Khóa Tiên Cảnh[29:1973]; 1×Truyền Thuyết Thâm Uyên[29:2845]; 1×Hoa Mê Ảo[29:3018]; 1×Thư Cầu Cứu Kỳ Quái[29:3444] |
| 6849 | 4 | Túi Quà May Mắn Ngọt Ngào2 | mô tả | rút 1×Bảo Rương Tụ Linh Thạch[29:6769]; rút 1×Túi Quà Yếu Quyết Ma Thú Sơ Cấp[29:6831]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Mộng Mơ[29:3836]; rút 1×Túi Quà Long Tiểu Thanh[29:6693]; rút 1×Túi Quà Jery[29:6582] |
| 6851 | 4 | Túi Quà Bang Hội Giáng Sinh | mô tả | 999×Kim Phiếu[30:4] |
| 6860 | 3 | Túi Quà Huyền Minh Linh Vũ Tím | mô tả | 1×Huyền Minh Linh Vũ[12:2281] q19; +5.00% 1×Vạn Linh Bội[29:6859] |
| 6861 | 3 | Túi Quà Huyền Minh Linh Vũ | mô tả | 1×Huyền Minh Linh Vũ[12:2281] q15; +5.00% 1×Vạn Linh Bội[29:6859] |
| 6882 | 3 | Túi Thần Thú Đặc Cách | mô tả | 3×Jery[12:2273] q15; 3×Huyền Minh Linh Vũ[12:2281] q15 |
| 6896 | 1 | Túi Quà Thời Trang Hỏa Ca (30 Ngày) | mô tả | 1×Thời Trang Hỏa Ca (30 Ngày)[19:2383] |
| 6897 | 4 | Túi Quà Tự Chọn Huy Chương (30 Ngày) | mô tả | 1×Huy Chương ‘Hào Khí Ngất Trời‘[29:3814] |
| 6973 | 3 | Túi Quà Bạch Hổ Cuồng Nộ Tím | mô tả | 1×Bạch Hổ Cuồng Nộ[12:2290] q19; +5.00% 1×Bạch Ngọc[29:6972] |
| 6974 | 3 | Túi Quà Bạch Hổ Cuồng Nộ | mô tả | 1×Bạch Hổ Cuồng Nộ[12:2290] q15; +5.00% 1×Bạch Ngọc[29:6972] |
| 6975 | 1 | Thời Trang Fantasy (30 Ngày) | mô tả | 1×Thời Trang Fantasy (30 Ngày)[19:2399] |
| 6984 | 3 | Túi Thần Thú Mới | mô tả | 3×Jery[12:2273] q25; 3×Bạch Hổ Cuồng Nộ[12:2290] q25 |
| 6993 | 4 | Hộp Quà Tuổi Thơ Không Giày | mô tả | 5×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 2×Hoàng Kim Lễ (Lớn)[29:653] |
| 6994 | 4 | Hộp Quà Đồng Tâm Vị Mẫn | mô tả | 2×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 4×Nội Đơn Huyền Thú[29:408]; 4×Nội Đơn Chúc Phúc[29:2276]; 1×Túi Thiên Phú Thạch Lam[29:4595]; 12×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Hoàng Kim Lễ (Lớn)[29:653] |
| 6995 | 4 | Hộp Quà Cải Lão Hoàn Đồng | mô tả | 4×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 2×Ấn Chương Đấu Pet[29:4162]; 2×Túi Thiên Phú Thạch Lam[29:4595]; 16×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Tinh Hồn Chi Thực[29:3984]; 3×Hoàng Kim Lễ (Lớn)[29:653] |
| 6996 | 1 | Thời Trang Cá Lượn Bên Sen (30 ngày) | mô tả | 1×Thời trang Cá Lượn Bên Sen (30 Ngày)[19:2401] |
| 6997 | 4 | Hộp Nguyên Liệu Cấp 5 | mô tả | rút 1×Kim Loại[29:7] q16; rút 1×Gỗ[29:18] q16; rút 1×Gỗ Tốt[29:21] q16; rút 1×Ngọc[29:22] q16; rút 1×Pha Lê[29:23] q16; rút 1×Kim Loại Hiếm[29:24] q16; rút 1×Vải Thô[29:25] q16; rút 1×Gấm Vóc[29:26] q16; rút 1×Lông Thú[29:27] q16; rút 1×Da Thú[29:28] q16 |
| 6998 | 4 | Hộp Bảo Thạch Tím | mô tả | rút 1×Thượng Hạng Mệnh Thạch[29:55]; rút 1×Thượng Hạng Trí Thạch[29:56]; rút 1×Thượng Hạng Lực Thạch[29:57]; rút 1×Thượng Hạng Thần Thạch[29:58]; rút 1×Thượng Hạng Xảo Thạch[29:59]; rút 1×Thượng Hạng Nguyệt Thạch[29:89]; rút 1×Thượng Hạng Hỗn Thạch[29:90]; rút 1×Thượng Hạng Mộng Thạch[29:91]; rút 1×Thượng Hạng Tê Thạch[29:92]; rút 1×Thượng Hạng Tỉnh Thạch[29:93]; rút 1×Thượng Hạng Hỏa Thạch[29:94]; rút 1×Thượng Hạng Bích Thạch[29:95]; … (14 dòng) |
| 6999 | 3 | Gói Lễ Hội May Mắn | mô tả | rút 1×Bảo Rương Tụ Linh Thạch[29:6769]; rút 1×Túi Quà Yếu Quyết Ma Thú Sơ Cấp[29:6831]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Long Tiểu Thanh[29:6693]; rút 1×Túi Quà Jery[29:6582]; rút 1×Bạch Hổ Cuồng Nộ[12:2290] q19 |
| 7007 | 4 | Gói Kỳ Nghỉ Sắc Màu | mô tả | 5×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Túi Quà Chìa Khóa[29:3837]; 6×Tinh Hồn Linh Giáp[29:2335]; 2×Hoàng Kim Lễ (Lớn)[29:653] |
| 7008 | 4 | Gói Kỳ Nghỉ Nhiệt Huyết | mô tả | 16×Tinh Hồn Linh Giáp[29:2335]; 3×Nội Đơn Huyền Thú[29:408]; 3×Nội Đơn Chúc Phúc[29:2276]; 1×Túi Thiên Phú Thạch Lam[29:4595]; 12×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Hoàng Kim Lễ (Lớn)[29:653]; 2×Thời trang Bãi Biển Mộng Mơ[19:2430] hạn 43200 phút |
| 7009 | 4 | Gói Kỳ Nghỉ Cuồng Nhiệt | mô tả | 26×Tinh Hồn Linh Giáp[29:2335]; 1×Ấn Chương Đấu Pet[29:4162]; 16×Bảo Rương Tụ Linh Thạch[29:6769]; 2×Túi Thiên Phú Thạch Lam[29:4595]; 3×Hoàng Kim Lễ (Lớn)[29:653]; 1×Tinh Hồn Chi Thực[29:3984]; 2×Túi Tự Chọn Chân Hồn[29:6294] |
| 7011 | 4 | Gói Độc Quyền | mô tả | 1×Radar Nhỏ (7 ngày)[29:1615]; 1×Túi Mỹ Thực Cuồng Chiến[29:2129]; 1×Hoàng Kim Lễ (Nhỏ)[29:642]; 1×Túi Nguyên Liệu Cấp 4[29:1642]; 1×Túi Bảo Thạch Cấp 4[29:1643]; 1×Túi Bổ Sung Sinh Mệnh Hoàn[29:2038]; 1×Túi Bổ Sung Pháp Lực Hoàn[29:2037]; 1×Linh Long Tinh[29:2255]; 1×Linh Long Túy[29:2260]; 1×Kết Tinh Thần Tu[29:2336] |
| 7015 | 4 | Rương Kỷ Niệm Bạc | mô tả | 5×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Sách Huấn Luyện Pet Cao Cấp[29:1367]; 6×Tinh Hồn Linh Giáp[29:2335]; 2×Hoàng Kim Lễ (Lớn)[29:653] |
| 7016 | 4 | Rương Kỷ Niệm Vàng | mô tả | 2×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 4×Nội Đơn Huyền Thú[29:408]; 4×Nội Đơn Chúc Phúc[29:2276]; 1×Túi Thiên Phú Thạch Lam[29:4595]; 12×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Hoàng Kim Lễ (Lớn)[29:653]; rút 1×Hồn Thỏ Peter[29:5304]; rút 1×Hồn Kagemusha[29:5305]; rút 1×Hồn Hồn Ngự Lâm Thiết Vệ[29:5342]; rút 1×Chân Hồn Cute Lạc Lối[29:6187]; rút 1×Himegami Aisa (15 Ngày)[29:6295] |
| 7017 | 4 | Rương Kỷ Niệm Bạch Kim | mô tả | 26×Tinh Hồn Linh Giáp[29:2335]; 1×Ấn Chương Đấu Pet[29:4162]; 2×Túi Thiên Phú Thạch Lam[29:4595]; 16×Bảo Rương Tụ Linh Thạch[29:6769]; 1×Tinh Hồn Chi Thực[29:3984]; 3×Hoàng Kim Lễ (Lớn)[29:653]; 2×Huy Chương Xuân Nhật Hoa Khai (24 Ngày)[29:6883] |
| 7018 | 4 | Rương Kỷ Niệm Kim Cương | mô tả | 6×Bảo Rương Tự Chọn Hắc Diệu Thạch[29:6575]; 40×Tinh Hồn Linh Giáp[29:2335]; 1×Túi Quà Sách Kỹ Năng Cấm[29:4787]; 2×Ấn Chương Đấu Pet[29:4162]; 4×Túi Thiên Phú Thạch Lam[29:4595]; 32×Bảo Rương Tụ Linh Thạch[29:6769]; 3×Tinh Hồn Chi Thực[29:3984]; 4×Hoàng Kim Lễ (Lớn)[29:653] |
| 7028 | 3 | Gói Thần Thú Sinh Nhật | mô tả | 3×Bạch Hổ Cuồng Nộ[12:2290] q15; 3×Kim Tước[12:2279] q15 |
| 7029 | 4 | Túi Thẻ Đổi Tên | mô tả | 1×Thẻ Đổi Tên[29:2126] |
| 7032 | 3 | Túi Quà Siêu May Mắn | mô tả | rút 1×Bảo Rương Tụ Linh Thạch[29:6769]; rút 1×Túi Quà Yếu Quyết Ma Thú Sơ Cấp[29:6831]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Huy Chương[29:5899]; rút 1×Túi Quà Long Tiểu Thanh[29:6693]; rút 1×Túi Quà Jery[29:6582]; rút 1×Bạch Hổ Cuồng Nộ[12:2290] q19; rút 1×Huyền Minh Linh Vũ[12:2281] q19 |
| 7033 | 1 | Thời trang Rừng Đêm Huyền Ảo (30 Ngày) | mô tả | 1×Thời trang Rừng Đêm Huyền Ảo (30 Ngày)[19:2403] |
| 7035 | 3 | Túi Lôi Lân Ảnh Tím | mô tả | 1×Lôi Lân Ảnh[12:2292] q19 |
| 7036 | 3 | Túi Lôi Lân Ảnh | mô tả | 1×Lôi Lân Ảnh[12:2292] q15 |
| 7052 | 3 | Túi Thời Thượng | mô tả | rút 1×Bảo Rương Tụ Linh Thạch[29:6769]; rút 1×Túi Quà Yếu Quyết Ma Thú Sơ Cấp[29:6831]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Long Tiểu Thanh[29:6693]; rút 1×Túi Quà Jery[29:6582]; rút 1×Bạch Hổ Cuồng Nộ[12:2290] q19 |
| 7053 | 1 | Thời trang Bông Tuyết Mềm Mại (30 Ngày) | mô tả | 1×Thời trang Bông Tuyết Mềm Mại (30 Ngày)[19:2420] |
| 7218 | 3 | Gói Thú Thần 2025 | mô tả | 3×Jery[12:2273] q15; 3×Lôi Lân Ảnh[12:2292] q15 |
| 7221 | 1 | Thời trang Màn Sao Bay Lượn (30 Ngày) | mô tả | 1×Thời trang Màn Sao Bay Lượn (30 Ngày)[19:2422] |
| 7222 | 3 | Gói Lễ Hội May Mắn 2025 | mô tả | rút 1×Bảo Rương Tụ Linh Thạch[29:6769]; rút 1×Túi Quà Yếu Quyết Ma Thú Sơ Cấp[29:6831]; rút 1×Túi Quà Phi Hành Hy Hữu[29:4970]; rút 1×Pháo Kích[29:1885]; rút 1×Túi Quà Quái Thú Hủy Diệt[29:4788]; rút 1×Túi Quà Long Tiểu Thanh[29:6693]; rút 1×Túi Quà Jery[29:6582]; rút 1×Bạch Hổ Cuồng Nộ[12:2290] q19 |
| 7232 | 1 | Thời trang Tiệc Kẹo Ngọt (7 Ngày) | mô tả | 1×Thời trang Tiệc Kẹo Ngọt (7 Ngày)[19:2424] |
| 7233 | 1 | Thời trang Nhật Ký Nắng Vàng (7 Ngày) | mô tả | 1×Thời trang Nhật Ký Nắng Vàng (7 Ngày)[19:2426] |
| 7244 | 3 | Túi Thần Thú Kỷ Niệm XVII | mô tả | 3×Jery[12:2273] q15; 3×Lôi Lân Ảnh[12:2292] q15 |
| 7246 | 1 | Thời trang Thệ Ước Lam Ảo (30 Ngày) | mô tả | 1×Thời trang Thệ Ước Lam Ảo (30 Ngày)[19:2431] |
| 7247 | 4 | Hộp Quà Quả Tinh Linh | mô tả | rút 3×Quả Tinh Linh (Lớn)[29:3392]; rút 3×Quả Tinh Linh (Vừa)[29:3391]; rút 3×Quả Tinh Linh (Nhỏ)[29:3390] |
| 7274 | 3 | Gói Thú Thần 2026 | mô tả | 3×Jery[12:2273] q15; 3×Kim Lan Tinh Trạch[12:2331] q15 |
| 7281 | 4 | Túi Chứng Nhận Cánh Du Hành Vũ Trụ (21 Ngày) | mô tả | 1×Chứng Nhận Cánh Du Hành Vũ Trụ (21 Ngày)[29:7280] |
| 7292 | 1 | Túi Quà Phi Hành Tinh Hải Phiêu Du | mô tả | 1×Phi Hành Tinh Hải Phiêu Du (30 Ngày)[19:2436] |
| 7297 | 3 | Gói Cấp 100 Đua Cấp Server Mới | mô tả | 1×Kim Lan Tinh Trạch[12:2331] q20 |
| 7298 | 3 | Gói Như Hổ Thêm Cánh | mô tả | 1×Bạch Hổ Cuồng Nộ[12:2290] q13 |
| 7299 | 3 | Túi Bách Biến Chí Tôn Tím | mô tả | 1×Đại Thánh Chí Tôn[12:2145] q19 |
| 7302 | 1 | Thời trang Câu Đố Cơ Giới (30 Ngày) | mô tả | 1×Thời trang Câu Đố Cơ Giới (30 Ngày)[19:2438] |
| 7316 | 3 | Túi Kim Lan Tinh Trạch Tím | mô tả | 1×Kim Lan Tinh Trạch[12:2331] q19 |
| 7317 | 3 | Túi Kim Lan Tinh Trạch | mô tả | 1×Kim Lan Tinh Trạch[12:2331] q15 |
| 100011 | 3 | Túi Quà Hải Vương | mô tả | 1×Hải Vương[12:2347] q19 |

## 11. Túi dùng nội dung mặc định (1310 túi)

6, 178, 179, 192, 193, 194, 195, 196, 197, 198, 199, 200, 201, 216, 217, 291, 508, 509, 510, 726, 819, 843, 847, 998, 1065, 1066, 1067, 1080, 1157, 1158, 1159, 1160, 1177, 1183, 1184, 1202, 1206, 1207, 1208, 1209, 1210, 1211, 1217, 1219, 1220, 1221, 1222, 1223, 1224, 1225, 1226, 1227, 1228, 1229, 1230, 1231, 1232, 1233, 1234, 1235, 1236, 1237, 1238, 1239, 1240, 1241, 1242, 1243, 1244, 1245, 1246, 1247, 1248, 1249, 1250, 1251, 1252, 1253, 1254, 1255, 1256, 1257, 1258, 1259, 1260, 1261, 1262, 1263, 1264, 1265, 1266, 1267, 1268, 1269, 1270, 1271, 1272, 1273, 1349, 1350, 1351, 1352, 1353, 1354, 1355, 1447, 1517, 1518, 1566, 1567, 1568, 1569, 1570, 1571, 1588, 1589, 1590, 1591, 1592, 1593, 1594, 1595, 1596, 1597, 1598, 1599, 1600, 1601, 1602, 1603, 1604, 1605, 1606, 1607, 1608, 1609, 1610, 1611, 1612, 1613, 1614, 1634, 1637, 1641, 1644, 1648, 1649, 1685, 1687, 1688, 1689, 1706, 1712, 1713, 1715, 1716, 1717, 1722, 1844, 1845, 1888, 2014, 2020, 2029, 2030, 2031, 2032, 2033, 2034, 2035, 2057, 2058, 2059, 2060, 2061, 2062, 2063, 2114, 2115, 2116, 2117, 2118, 2119, 2120, 2130, 2131, 2132, 2133, 2134, 2135, 2136, 2143, 2144, 2145, 2146, 2147, 2267, 2272, 2273, 2277, 2278, 2279, 2280, 2281, 2282, 2283, 2284, 2285, 2286, 2287, 2288, 2289, 2290, 2291, 2292, 2293, 2294, 2295, 2296, 2298, 2299, 2300, 2301, 2302, 2303, 2304, 2305, 2306, 2307, 2308, 2309, 2310, 2311, 2312, 2313, 2314, 2315, 2318, 2319, 2320, 2321, 2322, 2323, 2324, 2327, 2337, 2351, 2359, 2504, 2505, 2506, 2507, 2508, 2509, 2510, 2571, 2572, 2573, 2630, 2692, 2694, 2695, 2696, 2697, 2698, 2699, 2700, 2715, 2717, 2718, 2720, 2721, 2722, 2723, 2724, 2725, 2726, 2727, 2787, 2813, 2814, 2856, 2857, 2858, 2859, 2860, 2861, 2862, 2890, 2891, 2892, 2893, 2918, 2919, 2920, 2921, 2922, 2923, 2936, 2943, 2952, 2953, 2954, 2989, 3001, 3002, 3003, 3004, 3005, 3006, 3007, 3008, 3009, 3010, 3011, 3015, 3016, 3022, 3023, 3024, 3025, 3185, 3186, 3187, 3188, 3189, 3193, 3194, 3195, 3196, 3197, 3198, 3199, 3200, 3201, 3202, 3203, 3204, 3205, 3206, 3207, 3208, 3209, 3210, 3211, 3212, 3213, 3214, 3215, 3229, 3232, 3233, 3234, 3235, 3236, 3237, 3238, 3243, 3270, 3271, 3272, 3273, 3274, 3275, 3278, 3279, 3302, 3311, 3313, 3330, 3331, 3332, 3333, 3334, 3335, 3336, 3352, 3353, 3356, 3357, 3358, 3359, 3360, 3361, 3365, 3366, 3367, 3369, 3370, 3371, 3372, 3373, 3374, 3375, 3385, 3403, 3404, 3405, 3406, 3407, 3408, 3409, 3421, 3422, 3423, 3424, 3425, 3426, 3429, 3430, 3445, 3446, 3447, 3448, 3449, 3450, 3451, 3455, 3462, 3463, 3464, 3487, 3488, 3490, 3525, 3526, 3527, 3528, 3529, 3530, 3531, 3532, 3533, 3534, 3535, 3566, 3567, 3568, 3570, 3573, 3585, 3586, 3587, 3595, 3596, 3597, 3598, 3599, 3600, 3601, 3602, 3603, 3608, 3617, 3618, 3620, 3625, 3631, 3632, 3633, 3634, 3635, 3636, 3637, 3638, 3651, 3652, 3653, 3666, 3667, 3668, 3669, 3670, 3671, 3672, 3712, 3713, 3714, 3715, 3716, 3717, 3718, 3719, 3730, 3737, 3738, 3739, 3756, 3801, 3802, 3803, 3819, 3833, 3835, 3864, 3900, 3939, 3940, 3941, 3956, 3963, 3964, 3965, 3966, 3972, 3973, 3974, 3975, 3976, 3977, 3978, 3990, 4056, 4062, 4063, 4064, 4078, 4079, 4080, 4084, 4091, 4092, 4093, 4094, 4095, 4096, 4097, 4098, 4099, 4135, 4136, 4137, 4138, 4139, 4140, 4141, 4142, 4143, 4144, 4157, 4158, 4159, 4163, 4164, 4165, 4167, 4168, 4169, 4170, 4171, 4172, 4173, 4174, 4175, 4176, 4177, 4178, 4182, 4184, 4577, 4578, 4579, 4593, 4594, 4602, 4612, 4613, 4614, 4615, 4616, 4625, 4633, 4634, 4635, 4636, 4637, 4638, 4639, 4640, 4641, 4642, 4644, 4663, 4664, 4665, 4666, 4667, 4668, 4669, 4671, 4672, 4678, 4679, 4680, 4681, 4682, 4683, 4684, 4685, 4686, 4693, 4694, 4695, 4696, 4697, 4698, 4699, 4700, 4701, 4702, 4703, 4704, 4705, 4706, 4707, 4708, 4717, 4720, 4721, 4722, 4723, 4725, 4726, 4727, 4728, 4729, 4730, 4731, 4732, 4733, 4734, 4748, 4749, 4750, 4751, 4752, 4753, 4754, 4755, 4756, 4757, 4782, 4783, 4784, 4789, 4790, 4791, 4794, 4795, 4796, 4797, 4798, 4799, 4800, 4803, 4804, 4805, 4807, 4808, 4809, 4810, 4811, 4812, 4813, 4814, 4815, 4828, 4837, 4838, 4839, 4852, 4857, 4873, 4875, 4878, 4879, 4880, 4883, 4884, 4885, 4887, 4894, 4895, 4896, 4897, 4898, 4899, 4900, 4901, 4902, 4903, 4905, 4906, 4907, 4922, 4923, 4926, 4927, 4928, 4929, 4930, 4931, 4932, 4933, 4934, 4935, 4936, 4937, 4938, 4966, 4967, 4969, 4978, 4980, 4988, 4995, 4996, 4998, 5108, 5109, 5110, 5111, 5112, 5113, 5114, 5132, 5133, 5134, 5135, 5136, 5137, 5138, 5139, 5140, 5141, 5142, 5143, 5144, 5145, 5146, 5147, 5148, 5149, 5150, 5151, 5152, 5153, 5154, 5155, 5156, 5157, 5158, 5159, 5160, 5161, 5162, 5163, 5164, 5165, 5166, 5167, 5168, 5169, 5170, 5171, 5172, 5173, 5174, 5175, 5176, 5177, 5178, 5179, 5180, 5181, 5182, 5183, 5184, 5185, 5186, 5187, 5188, 5189, 5190, 5191, 5192, 5193, 5194, 5195, 5196, 5197, 5198, 5199, 5200, 5201, 5202, 5203, 5204, 5205, 5206, 5207, 5208, 5209, 5210, 5211, 5212, 5213, 5214, 5235, 5236, 5237, 5238, 5239, 5240, 5241, 5242, 5243, 5249, 5250, 5251, 5252, 5253, 5254, 5255, 5256, 5262, 5263, 5265, 5275, 5276, 5277, 5278, 5280, 5283, 5284, 5285, 5286, 5287, 5288, 5289, 5290, 5291, 5292, 5293, 5294, 5295, 5296, 5297, 5309, 5310, 5311, 5312, 5313, 5314, 5315, 5316, 5317, 5318, 5319, 5338, 5339, 5340, 5343, 5344, 5359, 5360, 5361, 5362, 5363, 5373, 5701, 5708, 5716, 5717, 5718, 5719, 5720, 5721, 5722, 5740, 5741, 5742, 5743, 5749, 5750, 5751, 5752, 5753, 5764, 5765, 5766, 5767, 5768, 5855, 5873, 5875, 5876, 5880, 5882, 5883, 5888, 5900, 5901, 5903, 5906, 5907, 5909, 5916, 5917, 5920, 5921, 5922, 5923, 5924, 5925, 5926, 5931, 5944, 5947, 5948, 5979, 5980, 5981, 5982, 5983, 5984, 5985, 5997, 5998, 5999, 6000, 6001, 6033, 6034, 6035, 6036, 6037, 6038, 6039, 6092, 6093, 6094, 6095, 6096, 6097, 6098, 6115, 6116, 6117, 6118, 6119, 6120, 6121, 6122, 6123, 6124, 6126, 6135, 6136, 6137, 6138, 6159, 6160, 6161, 6162, 6163, 6164, 6165, 6188, 6189, 6190, 6191, 6192, 6193, 6194, 6216, 6217, 6245, 6246, 6250, 6251, 6260, 6261, 6262, 6263, 6264, 6265, 6266, 6282, 6283, 6284, 6285, 6286, 6287, 6288, 6289, 6290, 6291, 6292, 6293, 6298, 6438, 6439, 6440, 6441, 6442, 6443, 6444, 6445, 6446, 6447, 6448, 6456, 6457, 6460, 6461, 6462, 6463, 6464, 6465, 6466, 6476, 6477, 6478, 6479, 6480, 6481, 6482, 6483, 6484, 6485, 6486, 6487, 6488, 6489, 6492, 6493, 6494, 6495, 6496, 6497, 6498, 6499, 6504, 6505, 6506, 6507, 6508, 6509, 6510, 6517, 6518, 6519, 6520, 6521, 6522, 6523, 6524, 6525, 6542, 6547, 6548, 6549, 6550, 6551, 6552, 6553, 6568, 6569, 6570, 6571, 6572, 6573, 6574, 6576, 6591, 6592, 6593, 6594, 6595, 6596, 6597, 6616, 6617, 6618, 6619, 6620, 6621, 6622, 6634, 6635, 6636, 6648, 6649, 6650, 6651, 6652, 6653, 6654, 6681, 6682, 6683, 6684, 6685, 6686, 6687, 6709, 6710, 6711, 6712, 6713, 6714, 6715, 6719, 6722, 6723, 6724, 6725, 6726, 6727, 6728, 6736, 6741, 6749, 6750, 6751, 6752, 6753, 6754, 6755, 6758, 6759, 6760, 6761, 6762, 6763, 6764, 6765, 6769, 6770, 6780, 6781, 6782, 6783, 6784, 6785, 6786, 6801, 6802, 6803, 6804, 6805, 6806, 6807, 6817, 6818, 6819, 6820, 6821, 6822, 6823, 6834, 6835, 6836, 6837, 6838, 6839, 6840, 6852, 6853, 6854, 6855, 6856, 6857, 6858, 6862, 6875, 6876, 6877, 6878, 6879, 6880, 6881, 6886, 6887, 6888, 6889, 6890, 6891, 6892, 6893, 6894, 6895, 6900, 6901, 6902, 6903, 6904, 6905, 6906, 6911, 6912, 6913, 6914, 6915, 6916, 6917, 6985, 6986, 6987, 6988, 6989, 6990, 6991, 7000, 7001, 7002, 7003, 7004, 7005, 7006, 7020, 7021, 7022, 7023, 7024, 7025, 7026, 7043, 7044, 7045, 7046, 7047, 7048, 7049, 7050, 7211, 7212, 7213, 7214, 7215, 7216, 7217, 7219, 7220, 7224, 7225, 7226, 7227, 7228, 7229, 7230, 7234, 7235, 7236, 7237, 7238, 7239, 7240, 7241, 7259, 7260, 7261, 7262, 7263, 7264, 7265, 7266, 7267, 7268, 7269, 7270, 7271, 7272, 7273, 7282, 7283, 7284, 7285, 7286, 7287, 7288, 7289, 7293, 7294, 7296, 7301, 7303, 7304, 7305, 7306, 7307, 7308, 7309, 7311, 7312, 7313, 7315, 7318, 7319, 7320, 7321, 7322, 7323, 7324, 7330, 7331, 7332, 100009, 100010
