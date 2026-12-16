-- Vietnamese localization cleanup for remaining Portuguese and foreign strings (FIX_15)
BEGIN;

UPDATE data.data_tbl_title
SET n = 'Vị Cứu Tinh Đông Huyền',
    i = 'Chiến binh đã đánh bại kẻ thù tấn công Đông Huyền, nay được toàn dân tôn vinh là anh hùng. Tăng 15% HP và tốc độ cho nhân vật.'
WHERE id = 13;

UPDATE data.data_tbl_item_template
SET name = 'Huy Chương Cao Quý',
    description = 'Sau khi dùng sẽ nhận danh hiệu “Nam Tước Đông Huyền”',
    info = 'Nhận danh hiệu “Nam Tước Đông Huyền”'
WHERE id = 1869;

UPDATE data.data_tbl_item_template
SET name = 'Huy Chương Vị Cứu Tinh Đông Huyền',
    description = 'Bạn sẽ nhận được danh hiệu “Vị Cứu Tinh Đông Huyền”!',
    info = 'Nhấp đôi để sử dụng'
WHERE id = 2945;

UPDATE data.data_tbl_item_template
SET name = 'Huy Chương Cố Vấn',
    description = 'Vật phẩm pháp thuật, nhấp đôi để nhận danh hiệu Cố Vấn.',
    info = 'Nhấp đôi để sử dụng'
WHERE id = 2988;

UPDATE data.data_tbl_item_template
SET description = 'Kỹ năng thiên phú Long Nhan Huyết Mạch dành cho Pet'
WHERE id = 1130;

UPDATE data.data_tbl_item_template
SET description = 'Pha lê xanh'
WHERE id = 1839;

COMMIT;
