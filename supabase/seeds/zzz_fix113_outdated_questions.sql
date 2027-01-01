-- FIX_113: quiz questions whose answer changed over time. Written by scripts/patch_quiz_text, which changes both clients the same way.
-- Only rows that still hold the old text and the old answer are touched.
BEGIN;

UPDATE data.data_tbl_answer SET t = 'Tổng thống Mỹ năm 2010 là ai?'
WHERE trim(t) = 'Tổng thống Mỹ hiện nay là ai?' AND upper(trim(r)) = 'B';

UPDATE data.data_tbl_answer SET t = 'Tổng thư ký Liên hiệp quốc năm 2010 là ai?', d = 'Ban Ki-moon'
WHERE trim(t) = 'Tổng thư ký Liên hiệp quốc hiện tại là ai?' AND upper(trim(r)) = 'D';

UPDATE data.data_tbl_answer SET t = 'Chủ tịch uỷ ban Olympic quốc tế năm 2010 là ai?'
WHERE trim(t) = 'Chủ tịch uỷ ban Olympic quốc tế là ai?' AND upper(trim(r)) = 'B';

UPDATE data.data_tbl_answer SET r = 'C'
WHERE trim(t) = 'Hiện nay thái dương hệ có mấy hành tinh?' AND upper(trim(r)) = 'D';

UPDATE data.data_tbl_answer SET r = 'A'
WHERE trim(t) = 'Tính đến nay, thành tích cao nhất của thể thao Việt Nam  tại các kỳ Olympic?' AND upper(trim(r)) = 'B';

UPDATE data.data_tbl_answer SET r = 'A'
WHERE trim(t) = 'Nước nào có sản lượng lá trà nhiều nhất trên thế giới?' AND upper(trim(r)) = 'D';

UPDATE data.data_tbl_answer SET t = 'Toà tháp cao nhất thế giới năm 2000?'
WHERE trim(t) = 'Toà tháp cao nhất thế giới?' AND upper(trim(r)) = 'B';

UPDATE data.data_tbl_answer SET t = 'Dựa trên số lượng hàng xuất nhập thì cảng nào lớn nhất thế giới năm 2000?'
WHERE trim(t) = 'Dựa trên số lượng hàng xuất nhập thì cảng nào lớn nhất trên thế giới?' AND upper(trim(r)) = 'C';

UPDATE data.data_tbl_answer SET t = 'Quốc gia nào lớn nhất châu Phi trước năm 2011?'
WHERE trim(t) = 'Quốc gia nào lớn nhất châu Phi?' AND upper(trim(r)) = 'B';

UPDATE data.data_tbl_answer SET t = 'Vận động viên đua xe đạp nào bị tước 7 danh hiệu Tour de France năm 2012?'
WHERE trim(t) = 'Vận động viên đua xe đạp 7 lần vô địch Tour de France tên gì?' AND upper(trim(r)) = 'D';

UPDATE data.data_tbl_answer SET t = 'Nữ thủ môn đầu tiên đạt danh hiệu Quả Bóng Vàng Việt Nam?'
WHERE trim(t) = 'Nữ thủ môn duy nhất đến nay đạt danh hiệu Quả Bóng Vàng Việt Nam?' AND upper(trim(r)) = 'C';

UPDATE data.data_tbl_answer SET t = 'Chùa Hương thuộc huyện nào của tỉnh Hà Tây cũ?'
WHERE trim(t) = 'Chùa Hương thuộc huyện nào của tỉnh Hà Tây?' AND upper(trim(r)) = 'B';

UPDATE data.data_tbl_answer SET t = 'Hồ Ba Bể thuộc tỉnh nào (trước tháng 7/2025)?'
WHERE trim(t) = 'Hồ Ba Bể thuộc tỉnh nào?' AND upper(trim(r)) = 'D';

UPDATE data.data_tbl_answer SET t = 'Cây cầu Đà Rằng nổi tiếng thuộc địa phận tỉnh nào (trước tháng 7/2025)?'
WHERE trim(t) = 'Cây cầu Đà Rằng nổi tiếng thuộc địa phận tỉnh nào ở nước ta?' AND upper(trim(r)) = 'B';

UPDATE data.data_tbl_answer SET t = 'Vùng đất khô hạn nhất nước ta thuộc tỉnh nào (trước tháng 7/2025)?'
WHERE trim(t) = 'Vùng đất khô hạn nhất nước ta thuộc tỉnh nào dưới đây?' AND upper(trim(r)) = 'D';

UPDATE data.data_tbl_answer SET t = 'Sông Vu Gia ở tỉnh nào (trước tháng 7/2025)?'
WHERE trim(t) = 'Sông Vu Gia ở tỉnh nào?' AND upper(trim(r)) = 'A';

UPDATE data.data_tbl_answer SET t = 'Khu di tích Côn Sơn thuộc tỉnh nào (trước tháng 7/2025)?'
WHERE trim(t) = 'Khu di tích Côn Sơn thuộc tỉnh nào?' AND upper(trim(r)) = 'C';

UPDATE data.data_tbl_answer SET t = 'Phần lãnh thổ Việt Nam hẹp nhất theo chiều Đông Tây thuộc tỉnh nào (trước tháng 7/2025)?'
WHERE trim(t) = 'Phần lãnh thổ Việt Nam hẹp nhất theo chiều Đông Tây thuộc địa bàn tỉnh nào?' AND upper(trim(r)) = 'B';

COMMIT;
