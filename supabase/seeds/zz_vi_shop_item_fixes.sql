-- Vietnamese translations and mojibake fixes for remaining foreign-language items in the Gold Shop.
UPDATE data.data_tbl_item_template SET info = 'Chìa khóa' WHERE id = 1078;
UPDATE data.data_tbl_item_template SET info = 'Túi quà' WHERE id = 1722;

UPDATE data.data_tbl_item_template
SET name = 'Huy Chương Cao Quý',
    info = 'Nhận danh hiệu “Nam Tước Đông Huyền”',
    description = 'Sau khi dùng sẽ nhận danh hiệu “Nam Tước Đông Huyền”'
WHERE id = 1869;

UPDATE data.data_tbl_item_template
SET name = 'Trứng Phục Sinh Học Viện Phép Thuật',
    info = 'Quả trứng chứa điều bất ngờ, nếu may mắn sẽ mở ra phần quà giá trị.',
    description = 'Trứng Phục Sinh Học Viện Phép Thuật'
WHERE id = 2109;

UPDATE data.data_tbl_item_template
SET name = 'Bộ Quà Khai Giảng',
    info = 'Nhấp đôi để mở',
    description = 'Bộ quà chúc mừng khai giảng năm học mới'
WHERE id = 2572;

UPDATE data.data_tbl_item_template
SET name = 'Bộ Quà Ngày Của Biển',
    info = 'Nhấp đôi để mở',
    description = 'Bộ quà chúc mừng lễ hội mùa hè'
WHERE id = 2573;

UPDATE data.data_tbl_item_template
SET name = 'Huy Chương Vị Cứu Tinh Đông Huyền',
    info = 'Nhấp đôi để sử dụng',
    description = 'Bạn sẽ nhận được danh hiệu “Vị Cứu Tinh Đông Huyền”!'
WHERE id = 2945;

UPDATE data.data_tbl_item_template
SET name = 'Huy Chương Cố Vấn',
    info = 'Đạo cụ ma pháp, vui lòng nhấp đôi để sử dụng.',
    description = 'Đạo cụ ma pháp, vui lòng nhấp đôi để sử dụng.'
WHERE id = 2988;

UPDATE data.data_tbl_item_template SET description = 'Túi quà cao quý' WHERE id IN (3197, 3198, 3199);

UPDATE data.data_tbl_item_template
SET name = 'Bộ Quà Đền Bù Bang Hội',
    info = 'Bộ vật phẩm (nhấp đôi để mở)',
    description = 'Bộ quà đền bù dành cho thành viên bang hội'
WHERE id = 3243;

UPDATE data.data_tbl_item_template
SET name = 'Túi Quà Giáng Sinh Đặc Biệt',
    info = 'Nhấp đôi để mở túi quà',
    description = 'Radar Vi Mô (1 Tuần)*1, Hành Trình Tự Do (1 Tuần)*1, Thẻ Biến Hình Người Tuyết*1, Búp Bê Thế Mạng*3, Cuộn Mở Rộng Túi Đồ*2'
WHERE id = 3302;

UPDATE data.data_tbl_item_template
SET name = 'Hộp Trải Nghiệm Kỳ Lân',
    info = 'Bộ vật phẩm (nhấp đôi để mở)',
    description = 'Chứa Kỳ Lân (3 Ngày)'
WHERE id = 3409;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 1',
    info = 'Nhấp đôi sử dụng',
    description = 'Pháp sư cùng trái bóng: Tăng HP và MP thêm 5%'
WHERE id = 3411;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 2',
    info = 'Nhấp đôi sử dụng',
    description = 'Chiến binh bất khuất: Tăng HP và MP thêm 10%'
WHERE id = 3412;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 3',
    info = 'Nhấp đôi sử dụng',
    description = 'Không thể thay thế: Tăng HP và MP thêm 15%'
WHERE id = 3413;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 4',
    info = 'Nhấp đôi sử dụng',
    description = 'Bá chủ không chiến: Tăng song phòng thêm 5%'
WHERE id = 3414;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 5',
    info = 'Nhấp đôi sử dụng',
    description = 'Bức tường thép: Tăng song phòng thêm 7%'
WHERE id = 3415;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 6',
    info = 'Nhấp đôi sử dụng',
    description = 'Điểm tựa vững chắc: Tăng song phòng thêm 10%'
WHERE id = 3416;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 7',
    info = 'Nhấp đôi sử dụng',
    description = 'Luôn có mặt đúng lúc: Tăng HP tối đa thêm 5%'
WHERE id = 3417;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 8',
    info = 'Nhấp đôi sử dụng',
    description = 'Ngôi sao tỏa sáng: Tăng HP tối đa thêm 10%'
WHERE id = 3418;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 9',
    info = 'Nhấp đôi sử dụng',
    description = 'Xạ thủ bách phát bách trúng: Tăng song công thêm 5%'
WHERE id = 3419;

UPDATE data.data_tbl_item_template
SET name = 'Danh Hiệu Vinh Dự 10',
    info = 'Nhấp đôi sử dụng',
    description = 'Bậc thầy may mắn: Tăng May Mắn thêm 10'
WHERE id = 3420;

UPDATE data.data_tbl_item_template
SET name = 'Chìa Khóa Vạn Năng',
    info = 'Nhấp đôi sử dụng',
    description = 'Chìa khóa dùng để quay vòng quay may mắn Lễ Độc Thân 11/11'
WHERE id = 4058;

UPDATE data.data_tbl_item_template
SET description = 'Mở nhận 4 Tinh Hồn Linh Giáp. Sau khi kích hoạt đặc quyền, có thể nhận mỗi ngày trong thời gian hiệu lực.'
WHERE id = 5041;

UPDATE data.data_tbl_item_template
SET description = 'Chứa mệnh hồn cam giúp tăng hiệu quả Giảm Sát Thương MP Cuối'
WHERE id = 5876;

UPDATE data.data_tbl_item_template
SET info = 'Dùng tại Luyện Hóa - Kỹ Năng Pet'
WHERE id IN (5986, 5987, 5990);

UPDATE data.data_tbl_item_template
SET name = 'Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp (20 Cái)',
    description = 'Mở nhận 20 Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp'
WHERE id = 6279;

UPDATE data.data_tbl_item_template
SET name = 'Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp (50 Cái)',
    description = 'Mở nhận 50 Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp'
WHERE id = 6280;

UPDATE data.data_tbl_item_template
SET name = 'Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp (100 Cái)',
    description = 'Mở nhận 100 Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp'
WHERE id = 6281;

UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 18-10 (1 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6483;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 18-10 (2 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6484;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 18-10 (3 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6485;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 18-10 (4 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6486;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 18-10 (5 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6487;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 18-10 (6 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6488;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 18-10 (7 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6489;

UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 19-01 (1 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6493;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 19-01 (2 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6494;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 19-01 (3 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6495;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 19-01 (4 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6496;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 19-01 (5 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6497;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 19-01 (6 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6498;
UPDATE data.data_tbl_item_template SET name = 'Gói Quà VIP Đặc Quyền 19-01 (7 Sao)', info = 'Nhấp đôi mở túi quà', description = 'Gói quà VIP đặc quyền cao cấp với nhiều phần thưởng giá trị dành riêng cho hội viên VIP!' WHERE id = 6499;

UPDATE data.data_tbl_item_template
SET description = 'Mở có thể nhận: Tinh Hồn Linh Giáp*24, Ấn Chương Đấu Pet*1, Túi Quà Mộng Mơ*1, Hoàng Kim Lễ (Lớn)(500 Kim Phiếu)*4, Gói Vật Phẩm Bay Cốt Lôi Long*1, Túi Quà Tân Huy Chương (30 Ngày)*1'
WHERE id = 6740;

UPDATE data.data_tbl_item_template
SET info = 'Nhấp đôi mở túi quà',
    description = 'Mô hình nhân vật phiên bản giới hạn kỷ niệm Học Viện Phép Thuật, có thể mở để nhận quà lưu niệm.'
WHERE id BETWEEN 6758 AND 6764;

UPDATE data.data_tbl_item_template
SET name = 'Mưu Kế Tình Ái',
    info = 'Dùng tại Luyện Hóa - Kỹ Năng Pet',
    description = 'Sách kỹ năng pet hệ Ác Ma trung cấp, chủ động - tấn công ma pháp'
WHERE id = 1320;

UPDATE data.data_tbl_item_template SET description = 'Pha lê vàng' WHERE id = 1841;
UPDATE data.data_tbl_item_template SET description = 'Pha lê tím' WHERE id = 1842;

UPDATE data.data_tbl_item_template
SET name = 'Chữ (Xuân)',
    description = 'Thu thập tổ hợp chữ sự kiện Tết Nguyên Đán để đổi phần thưởng tại Sứ Giả Sự Kiện Tết ở Đông Huyền Thành'
WHERE id = 2090;

UPDATE data.data_tbl_item_template
SET name = 'Chữ (Tiết)',
    description = 'Thu thập tổ hợp chữ sự kiện Tết Nguyên Đán để đổi phần thưởng tại Sứ Giả Sự Kiện Tết ở Đông Huyền Thành'
WHERE id = 2091;

UPDATE data.data_tbl_item_template SET name = 'Năng Lượng Hộ Giáp' WHERE id = 2248;
UPDATE data.data_tbl_item_template SET name = 'Kim Cang Hộ Thể' WHERE id = 2249;

UPDATE data.data_tbl_item_template
SET name = 'Máy Dò Tìm',
    info = 'Nhấp đôi sử dụng',
    description = 'Đạo cụ dùng để dò tìm lông thú'
WHERE id = 4050;

UPDATE data.data_tbl_item_template
SET info = 'Ghi chép bí mật Kho Báu Thành Phố Trên Không'
WHERE id = 5991;
