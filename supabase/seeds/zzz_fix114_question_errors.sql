-- FIX_114: quiz questions that were wrong from the start. Written by scripts/patch_quiz_text from corrections.json.
-- Only rows that still hold the old question and the old answer are touched.
BEGIN;

UPDATE data.data_tbl_answer SET t = 'Nước Mỹ hạ cánh mềm tàu thám hiểm lên Mặt Trăng lần đầu tiên vào năm nào?'
WHERE id IN (4, 1203, 1440, 3952) AND trim(t) = 'Nước Mỹ phóng tàu thám hiểm mặt trăng lần đầu tiên vào năm nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Nước có trữ lượng dầu mỏ nhiều nhất thế giới (trước năm 2010)?'
WHERE id IN (12, 1211, 1448, 3960) AND trim(t) = 'Nước có trữ lượng dầu mỏ nhiều nhất thế giới?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Trong số những người bị xử tử sau Thế chiến II, ai từng là thủ tướng nội các Nhật Bản trong thời kỳ chiến tranh?'
WHERE id IN (28, 1227, 1464, 3976) AND trim(t) = 'Sau khi chiến tranh thế giới thứ 2 kết thúc thì trong số những người bị xử tử, ai là thủ tướng nội các của Nhật lúc đó?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Tên lửa đạn đạo xuyên lục địa có thể bắn xa tới khoảng bao nhiêu km?'
WHERE id IN (32, 1231, 1468, 3980) AND trim(t) = 'Tên lửa đạn đạo có thể bắn xa được bao nhiêu km?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET a = '40.000 tấn', b = '50.000 tấn', c = '60.000 tấn', d = '100.000 tấn'
WHERE id IN (45, 1244, 1336, 1481, 3993) AND trim(t) = 'Tàu chứa được tải trọng bao nhiêu thì được gọi là đại hàng không mẫu hạm?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Súng lục ổ quay truyền thống thường chứa bao nhiêu viên đạn?'
WHERE id IN (47, 1246, 1338, 1483, 3995) AND trim(t) = 'Súng lục có thể chứa bao nhiêu viên đan?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Ngôn ngữ có số người sử dụng làm tiếng mẹ đẻ nhiều nhất trên thế giới?'
WHERE id IN (67, 1266, 1358, 1503, 4015) AND trim(t) = 'Ngôn ngữ có số người sử dụng nhiều nhất trên thế giới?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET r = 'C'
WHERE id IN (86, 1377, 1522, 4034) AND trim(t) = 'Tiểu thuyết Kim Bình Mai thuộc thể loại tiểu thuyết nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (101, 1392, 1537, 4049) AND trim(t) = 'Tính theo số lượng âm tiết phát ra mỗi phút thì quốc gia nào nói nhanh nhất trên thế giới?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Chất cung cấp nhiệt năng chủ yếu cho cơ thể là gì?'
WHERE id IN (105, 1396, 1541, 4053) AND trim(t) = 'Chất cung cấp nhiệt băng chủ yếu cho cơ thể là gì?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = 'Uruguay'
WHERE id IN (122, 1413, 1558, 4070) AND trim(t) = 'World Cup được tổ chức lần đầu tiên tại nước nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Tên gọi bikini của áo tắm nữ bắt nguồn từ đâu?'
WHERE id IN (124, 1415, 1560, 4072) AND trim(t) = 'Tên gọi bikini của áo tắm nữ là tên của ai?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Theo luật bóng rổ FIBA cũ (trước năm 2014), số áo của vận động viên liên quan đến động tác tay của trọng tài, nên không có những số nào?'
WHERE id IN (138, 1429, 1574, 4086) AND trim(t) = 'Số áo của vận động viên bóng rổ liên quan đến động tác tay của trọng tài, vì vậy có một số số áo không có, đó là những số nào?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET b = 'Pavarotti'
WHERE id IN (163, 1599, 4111) AND trim(t) = 'Ca sĩ giọng nam cao nào sau đây là người Italia?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Tháng 10 năm 1945'
WHERE id IN (166, 1602, 4114) AND trim(t) = 'Liên hiệp quốc được thành lập vào năm nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Ngân hàng đứng đầu thế giới theo tổng tài sản hiện nay nằm ở quốc gia nào?', r = 'A'
WHERE id IN (174, 1610, 4122) AND trim(t) = 'Ngân hàng đứng đầu thế giới nằm ở quốc gia nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Tốc độ quay quanh Mặt Trời mỗi giây của Trái Đất là khoảng bao nhiêu?'
WHERE id IN (183, 1619, 4131) AND trim(t) = 'Tốc độ xoay mỗi giây của Trái đất là bao nhiêu?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Thế vận hội Olympic được tổ chức 4 năm 1 lần, thời gian diễn ra mỗi kỳ không quá bao nhiêu ngày?'
WHERE id IN (192, 1628, 4140) AND trim(t) = 'Thế vận hội Olympic được tổ chức 4 năm 1 lần, số ngày chênh lệch giữ 2 lần tổ chức không quá bao nhiêu ngày?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Vitamin nào có thể trị bệnh tê phù (beriberi)?'
WHERE id IN (205, 1641, 4153) AND trim(t) = 'Vitamin nào có thể trị bệnh đau chân?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Loài động vật biển nào không thể phun mực để chống lại kẻ thù?'
WHERE id IN (222, 1658, 4170) AND trim(t) = 'Loài động vật biển nào không thể phun mật để chống lại kẻ thù?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (224, 1660, 4172) AND trim(t) = 'Dựa vào vẩy cá có thể đoán biết tuổi thọ của cá, một vòng trên vẩy cá tương đương bao nhiêu tuổi?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET a = 'Cá voi', r = 'A'
WHERE id IN (226, 1662, 4174) AND trim(t) = 'Loài động vật lớn nhất trên thế giới?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Nữ thần săn bắn'
WHERE id IN (246, 1688, 4194) AND trim(t) = 'Thần Venus trong thần thoại La Mã là thần gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Tổng đốc Hoàng Diệu, người đã hy sinh năm 1882 để bảo vệ thành Hà Nội, quê gốc của ông ở đâu (trước tháng 7/2025)?'
WHERE id IN (249, 1691, 4197) AND trim(t) = 'Tổng đốc Hoàng Diệu, người đã hy sinh năm 1882 để bảo vệ thành Hà Nội, quê gốc của ông ở đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = '2/4/2009', c = '10/5/2009', d = '1/12/2009'
WHERE id IN (251) AND trim(t) = 'Ngày thế giới phòng chống AIDS là ngày nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET d = 'Đơn vị khối lượng'
WHERE id IN (252, 1694, 4200) AND trim(t) = 'Năm ánh sáng là đơn vị đo gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Hoả Diệm Sơn trong tác phẩm Tây Du Ký nằm ở tỉnh nào của Trung Quốc?'
WHERE id IN (253, 1695, 4201) AND trim(t) = 'Hoả Diệm Sơn trong tác phẩm Tây Du Ký năm ở tỉnh nào của Trung Quốc?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (257, 3000, 4205) AND trim(t) = 'Châu lục có diện tích nhỏ nhất?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = 'Reykjavik'
WHERE id IN (258, 3001, 4206) AND trim(t) = 'Thủ đô nào nằm gần cực Bắc nhất?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Muốn thành lập công ty cổ phần (theo Luật Doanh nghiệp Việt Nam) thì phải có ít nhất bao nhiêu cổ đông tham gia?', r = 'A'
WHERE id IN (260, 3003, 4208) AND trim(t) = 'Muốn thành lập công ty cổ phần thì phải có ít nhất bao nhiêu người tham gia?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Liên hoan phim Toronto'
WHERE id IN (263, 3006, 4211) AND trim(t) = 'Liên hoan phim quốc tế đầu tiên?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Tuyến đường sắt ngầm đầu tiên trên thế giới được xây dựng vào năm 1863 ở thành phố nào?'
WHERE id IN (264, 3007, 4212) AND trim(t) = 'Tuyến đường sắt ngầm đầu tiên trên thế giới được xây dựng vào năm 1863 ở quốc gia nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Chu kỳ xuất hiện bình quân của sao chổi Halley là?'
WHERE id IN (274, 3017, 4222) AND trim(t) = 'Chu kỳ xuất hiện bình quân của sao chổi là?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Binh Pháp Tôn Tử tổng cộng có bao nhiêu thiên?', a = '13 thiên', b = '18 thiên', c = '36 thiên', d = '24 thiên'
WHERE id IN (278, 3021, 4226) AND trim(t) = 'Binh Pháp Tôn Tử tổng cộng có bao nhiêu trang?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET d = 'Nhật Bản'
WHERE id IN (279, 3022, 4227) AND trim(t) = 'Tác phẩm 1001 đêm là của quốc gia nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET d = 'Mai, đào, trúc, cúc'
WHERE id IN (287, 3030, 4235) AND trim(t) = 'Bức hoạ nổi tiếng Tứ Quân tử là hoạ những loài hoa nào?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Thiên thể nào sau đây không còn được xếp là hành tinh chính trong hệ Mặt trời?'
WHERE id IN (291, 3034, 4239) AND trim(t) = 'Hành tinh nào không thuộc hệ Mặt trời?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Bộ bách khoa toàn thư viết tay lớn nhất lịch sử (trước thời đại Wikipedia) là gì?'
WHERE id IN (293, 3036, 4241) AND trim(t) = 'Theo bách khoa toàn thư Britannica ghi nhận, bộ bách khoa toàn thư lớn nhất thế giới tính đến nay là gì?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET d = 'Tốc độ âm thanh'
WHERE id IN (312, 3055, 4260) AND trim(t) = 'Muốn phóng vệ tinh nhân tạo thì tốc độ trung bình phải đạt bao nhiêu?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Bài thi thể dục tự do nam phải hoàn thành trong khoảng thời gian bao lâu?', d = '110-130 giây'
WHERE id IN (315, 3058, 4263) AND trim(t) = 'Thể thao tự do cho nam phải hoàn thành trong khoảng thời gian bao lâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Hệ thống định vị toàn cầu (GPS) theo thiết kế chuẩn gồm tối thiểu bao nhiêu vệ tinh hoạt động?'
WHERE id IN (319, 3062, 4267) AND trim(t) = 'Hệ thống định vị vệ tinh toàn cầu được tạo thành từ bao nhiêu vệ tinh?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = 'Khoảng 66 triệu năm', d = '10 triệu năm'
WHERE id IN (321, 3064, 4269) AND trim(t) = 'Khủng long đã tuyệt chủng bao nhiêu năm về trước?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET c = 'Ural'
WHERE id IN (324, 3067, 4272) AND trim(t) = 'Sông nào dài thứ 3 ở Châu Âu?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET b = 'EA Sports'
WHERE id IN (332, 3075, 4280) AND trim(t) = 'Trò chơi bóng đá nổi tiếng FIFA là sản phẩm của cty nào' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Athlon', d = 'Radeon'
WHERE id IN (334, 3077, 4282) AND trim(t) = 'Sản phẩm nào sau đây không phải là của công ty AMD?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Windows 2000 hoàn tất bản phát hành cho nhà sản xuất (RTM) vào năm nào?', d = '1999'
WHERE id IN (335, 3078, 4283) AND trim(t) = 'Năm công bố phát hành Windows 2000?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Thuốc súng là một trong bốn phát minh quan trọng của Trung Quốc cổ đại, chất nào sau đây không phải là thành phần chủ yếu?'
WHERE id IN (382, 3125, 4330) AND trim(t) = 'Thuốc súng là một trong bốn phát minh quan trọng của Trung Quốc cổ đại, thành phần chủ yếu là gì?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Lúc dung hợp pet thì cần bao nhiêu pet phụ?'
WHERE id IN (405, 3149, 4353) AND trim(t) = 'Lúc dung hợp pet thì cân bao nhiêu pet phụ?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET c = 'Sử dụng Sách Huấn Luyện Pet'
WHERE id IN (419, 3163, 4367) AND trim(t) = 'Phương pháp nhanh nhất giúp pet lãnh ngộ kỹ năng là gì?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = 'Sử dụng thuốc tẩy kỹ năng Pet'
WHERE id IN (420, 3164, 4368) AND trim(t) = 'Pet học sai kỹ năng thì nên làm thế nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Khi dung hợp pet, nếu pet chính là màu tím thì pet phụ phải là màu gì?'
WHERE id IN (429, 3173, 4377) AND trim(t) = 'Khi dung hợp pet, nếu pet chính là màu tím thì pet phụ phải làm màu gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Khi nhân vật bị kẹt thì cách nhanh nhất là gì?'
WHERE id IN (433, 3177, 4381) AND trim(t) = 'Khi nhân vật bị kẹt  thi cách nhanh nhất là gì?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Mỗi ngày tối đa có thể cập nhật bao nhiêu lần nhiệm vụ treo giải thưởng?'
WHERE id IN (434, 3178, 4382) AND trim(t) = 'Mỗi ngày tối đa có thể cập nhật bao nhiều lần nhiệm vụ treo giải thưởng?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Tỷ lệ thành công khảm nạm bảo thạch là bao nhiêu?'
WHERE id IN (453, 3197, 4401) AND trim(t) = 'Tỳ lệ thành công khảm nạm bảo thạch là bao nhiêu?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET a = '3'
WHERE id IN (460, 3204, 4408) AND trim(t) = 'Một nhóm tối đa có thể có bao nhiêu người ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET a = 'Nấm Đỏ'
WHERE id IN (471, 3215, 4419) AND trim(t) = 'Loại quái nào dưới đây không ở cùng 1 bản đồ với 3 loại kia?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = 'Lê Dương Hồ Tặc, Hấp Huyết Hải Tinh, Mã Não Tinh, Nấm Ăn Thịt', b = 'Lê Dương Hồ Tặc, Hấp Huyết Hải Tinh, Mã Não Tinh, Nấm Cực Độc', c = 'Lê Dương Hồ Tặc, Hấp Huyết Hải Tinh, Thủy Lam Bọt, Nấm Ăn Thịt', d = 'Lê Dương Hồ Tặc, Tiểu Hải Tinh, Mã Não Tinh, Nấm Ăn Thịt'
WHERE id IN (480, 3224, 4428) AND trim(t) = 'Quái vật nào ở Lê Dương Thôn?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET a = 'Tiểu đoàn 307'
WHERE id IN (509, 3253, 4457) AND trim(t) = 'Tên một tiểu đoàn nổi tiếng đã đi vào thơ ca cách mạng?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Thời Lý Nam Đế (544-548) nước ta có quốc hiệu là gì?'
WHERE id IN (540, 3284, 4488) AND trim(t) = 'Thời Lý Nam Đế (544-548) nước ta có cuốc hiệu là gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Sau đại thắng năm 1975, Miền Nam được hoàn toàn giải phóng thống nhất đất nước, nước ta có quốc hiệu là gì?'
WHERE id IN (547, 3291, 4495) AND trim(t) = 'Sau đại thắng năm 1975, Miền Nam được hoàn toàn giải phóng thông nhất đất nước, nước ta có quốc hiệu là gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = '5/6/1901', b = '5/6/1911', c = '5/6/1910', d = '3/2/1941'
WHERE id IN (550) AND trim(t) = 'Bác Hồ ra đi tìm đường cứu nước vào ngày tháng năm nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = '3/2/1930', d = '2/9/1945'
WHERE id IN (551) AND trim(t) = 'Bản Tuyên ngôn độc lập được Bác đọc vào ngày tháng năm nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET r = 'D'
WHERE id IN (572, 3316, 4520) AND trim(t) = 'Rừng sác chỉ có ở vùng đất nào dưới đây?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET r = 'C'
WHERE id IN (580, 3324, 4528) AND trim(t) = 'Việt Nam gia nhập tổ chức thương mại thế giới (WTO) năm nào?' AND trim(r) = 'c';

UPDATE data.data_tbl_answer SET r = 'D'
WHERE id IN (584, 3328, 4532) AND trim(t) = 'Di chỉ văn hoá nào sau đây thuộc Hải Phòng ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Chính quốc Pháp có chung biên giới đường bộ với bao nhiêu nước?'
WHERE id IN (627, 3372, 4575) AND trim(t) = 'Pháp có chung biên giới với bao nhiêu nước?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Nhà toán học nào nổi tiếng vì đã tìm ra quỹ đạo hình elip của các hành tinh quanh Mặt Trời?', c = 'Johannes Kepler'
WHERE id IN (643, 3388, 4591) AND trim(t) = 'Nhà toán học nào nổi tiếng vì đã đoán ra quỹ đạo hình elip của mặt Trời:' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Dãy núi dài nhất trên lục địa thế giới là dãy nào?'
WHERE id IN (657, 3402, 4605) AND trim(t) = 'Dãy núi dài nhất thế giới ở đâu?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Chương trình FM Radio Làn Sóng Xanh được phát ở tần số nào?'
WHERE id IN (679, 1290, 3424, 4627) AND trim(t) = 'Chương trình FM Radio Làng sóng xanh được phát  ở tầng số?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Ca khúc Nối vòng tay lớn của nhạc sĩ nào sáng tác?'
WHERE id IN (703, 1314, 3449, 4651) AND trim(t) = 'Ca khúcNối vòng tay lớn của nhạc sĩ nào sáng tác?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Bài hát chính khai mạc SEA GAMES 22 tổ chức ở Việt Nam có tên là gì?', b = 'Vì một thế giới ngày mai', c = 'Hát cùng Sea Games'
WHERE id IN (707, 1318, 3453, 4655) AND trim(t) = 'Bài hát chính khai mạc SEA GAMES 22 tổ chức ở Việt Nam có tên là gi?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Vua Pháp Thuật là game thể loại gì?'
WHERE id IN (709, 1320, 3455, 4657) AND trim(t) = 'Vua Pháp Thuật là game thể loại gi?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET d = 'A và B đúng'
WHERE id IN (723, 3469, 4671) AND trim(t) = 'Khi di chuyển trong khu vực luyện công bạn sẽ gặp gì?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET d = 'A và B đúng'
WHERE id IN (724, 3470, 4672) AND trim(t) = 'Pet có thể học các kỹ năng tấn công không?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'A và B đúng'
WHERE id IN (725, 3471, 4673) AND trim(t) = 'Khi là thành viên trong nhóm, bạn có thể di chuyển tự do không?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET d = 'A và B đúng'
WHERE id IN (726, 3472, 4674) AND trim(t) = 'Khi Party, hành động của Trưởng nhóm có ảnh hưởng đến bạn không?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Màu sắc tên của Pet có thể hiện sự khác nhau của Pet phải không?'
WHERE id IN (728, 3474, 4676) AND trim(t) = 'Mùa sắc tên của Pet có thể hiện sự khác nhau của Pet phải không?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Vua Pháp Thuật là game đánh theo lượt (turn-based) đúng không?'
WHERE id IN (729, 3475, 4677) AND trim(t) = 'Vua Pháp Thuật là game đánh theo lượt (stun) đúng không?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (730, 3476, 4678) AND trim(t) = 'Bạn có thể bắt tất cả các loại quái vật làm Pet?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET d = 'Mạc Đĩnh Chi'
WHERE id IN (737, 3483, 4685) AND trim(t) = 'Người đời gọi ông là Trạng Lường, ông là tên gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Mạc Đĩnh Chi', c = 'A và B đều sai', d = 'A và B đều đúng'
WHERE id IN (743, 3489, 4691) AND trim(t) = 'Ai là Lưỡng Quốc Trạng nguyên?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Địa chấn kế, một công cụ để phát hiện những chấn động của trái đất, đầu tiên được phát minh vào thế kỷ thứ hai sau công nguyên tại?'
WHERE id IN (748, 3494, 4696) AND trim(t) = 'Địa chấn kế, một công cụ để phát hiện những chấn động của trái đất, đầu tiên được phát minh vào thế kỷ thứ nhất trước công nguyên tại?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Các hành tinh trong hệ mặt trời được chia thành 2 kiểu: Kiểu Trái Đất và Kiểu Mộc Tinh. Tiêu chí để phân loại là gì?'
WHERE id IN (754, 3500, 4702) AND trim(t) = 'Các hành tinh trong hệ mặt trời được chia thành 2 kiểu : Kiểu Trái Đát và Kiểu Mộc Tinh .Tiêu chí để phân loại là gì ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Nguồn gốc của ngày 1-5 bắt nguồn từ nước nào?'
WHERE id IN (765, 3511, 4713) AND trim(t) = 'Nguồn ngốc của ngày 1-5 bắt nguồn từ nước nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET r = 'C'
WHERE id IN (774, 3520, 4722) AND trim(t) = 'Ai đã nói câu nói nổi tiếng : Nếu bệ hạ muốn hàng thì hãy chém đầu thần trước !!!' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET r = 'C'
WHERE id IN (780, 3526, 4728) AND trim(t) = 'Khổng Tử và Lão Tử sống vào thế kỷ nào trước công nguyên?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Nhà thơ Hàn Mặc Tử sinh ở đâu (trước tháng 7/2025)?'
WHERE id IN (784, 3530, 4732) AND trim(t) = 'Nhà thơ Hàn Mặc Tử sinh ở đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Xuân Diệu', c = 'Nguyễn Đình Chiểu', d = 'Nguyễn Du'
WHERE id IN (791, 3537, 4739) AND trim(t) = 'Bài thơ Bánh Trôi Nước của nhà thơ nào?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET d = 'Cầu vồng'
WHERE id IN (795, 3541, 4743) AND trim(t) = 'Hiện tượng gây ra bởi sự tán sắc ánh sáng mặt trời qua các giọt nước mưa có tên là gì?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Người đầu tiên đo vận tốc ánh sáng là ai?', b = 'Ole Rømer'
WHERE id IN (796, 3542, 4744) AND trim(t) = 'Nguời đầu tiên đo vận tốc ánh sáng là ai?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Vua Hùng có bao nhiêu đời?'
WHERE id IN (801, 3547, 4749) AND trim(t) = 'Vua Hùng có bao nhiều đời?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Sa mạc nóng lớn nhất thế giới?'
WHERE id IN (802, 3548, 4750) AND trim(t) = 'Sa mạc nào lớn nhất thế Giới?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET c = '1805 - 1812'
WHERE id IN (810, 3556, 4758) AND trim(t) = 'Cột cờ Hà Nội được xây dựng năm nào ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET r = 'A'
WHERE id IN (817, 3563, 4765) AND trim(t) = 'Quạt xếp(quạt giấy) có nguồn gốc từ nước nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (821, 3567, 4769) AND trim(t) = 'Con ruồi có mấy cánh?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET a = '30%', b = '40%', c = '50%', d = '60%'
WHERE id IN (827, 3573, 4775) AND trim(t) = 'Lạc Đà có thể mất tối đa lượng nước bằng bao nhiêu % trọng lượng cơ thể mà vẫn tồn tại được' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Ra đây mau, trước sau gì cũng phải chết do quái vật nào trong game Vua Pháp Thuật nói?'
WHERE id IN (834, 3581, 4782) AND trim(t) = 'Ra đây mau, trước sau gì cũng phải chết do quái vật nào trong game Vua Pháp Phuật nói?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Rừng U Minh thuộc tỉnh nào (từ tháng 7/2025)?'
WHERE id IN (884, 3631, 4832) AND trim(t) = 'Rừng U minh thuộc tỉnh nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET r = 'D'
WHERE id IN (903, 3651, 4851) AND trim(t) = 'If the second day of the month is a Friday, then what is the twelfth day of the month?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Lớp màng vôi mỏng xuất hiện trên răng khi bạn thường xuyên quên chải răng gọi là gì?', b = 'Viêm nướu'
WHERE id IN (907, 3655, 4855) AND trim(t) = 'Lớp màng vôi mỏng xuất hiện trên răng khi bạn thường xuyên quên trải răng gọi là gì?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET a = 'Giấy dó'
WHERE id IN (916, 3664, 4864) AND trim(t) = 'Tranh Đông Hồ được vẽ trên chất liệu gì?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Ba Tư là tên gọi cũ của nước nào?', r = 'A'
WHERE id IN (925, 3673, 4873) AND trim(t) = 'Batư là tên gọi cũ của nước nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET c = 'Hydro'
WHERE id IN (931, 3679, 4879) AND trim(t) = 'Nguyên tố hoá học nào đứng đầu bảng tuần hoàn?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (934, 3682, 4882) AND trim(t) = 'Hành tinh nào có ngày dài nhất ?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET c = 'Linh Lan'
WHERE id IN (944, 3692, 4892) AND trim(t) = 'Vùng đất sơ khai, nơi có kiến thức nghìn năm lưu truyền lại. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Cổ Thành'
WHERE id IN (961, 3709, 4909) AND trim(t) = 'Nơi hẹn ước của công chúa và hoàng tử, giờ đây trở thành nơi hẹn ước của các đôi yêu nhau. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Bàng Bối Thành'
WHERE id IN (962, 3710, 4910) AND trim(t) = 'Vùng đất khô cằn chết chóc.Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Huyền Lâm Tộc'
WHERE id IN (963, 3711, 4911) AND trim(t) = 'Vùng đất tuyết phủ nhưng không kém phần tươi đẹp nhờ vào rừng hoa đỏ tươi rực rỡ. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Thiên Lục Châu'
WHERE id IN (964, 3712, 4912) AND trim(t) = 'Hang động tối tăm vô cùng đáng sợ. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Kỵ Bình Nguyên'
WHERE id IN (965, 3713) AND trim(t) = 'Việc bảo hộ là mãi mãi, nhưng anh hùng lại không thể bất tử. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Cổ Đạo'
WHERE id IN (966, 3714) AND trim(t) = 'Tộc Lưu Hỏa nằm ở phía bắc đại lục, được thừa kế di sản về võ thuật do cổ nhân lưu truyền. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Đoạn Cốc'
WHERE id IN (967, 3715) AND trim(t) = 'Vùng đất nằm ở hướng mặt trời mọc, nơi sinh sống của các tinh linh. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Đăng Vân Địa'
WHERE id IN (968, 3716) AND trim(t) = 'Vùng rừng cây rậm rạp, mặt trời không chiếu tới, sương mù dày đặc. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Tử Mộng Cảnh'
WHERE id IN (969, 3717) AND trim(t) = 'Ban ngày có mây trắng bao phủ, nhưng đêm xuống lại có thể nhìn rõ bầu trời sao sáng rực. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Xuất Vân Thôn'
WHERE id IN (970, 3718) AND trim(t) = 'Không ai có thể sống sót rời khỏi nơi đây để kể về vùng đất này. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Đông Xuất Vân'
WHERE id IN (971, 3719) AND trim(t) = 'Nhờ được thiên thần bảo hộ mà người dân nơi đây luôn được sống thanh bình. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Vân Đài'
WHERE id IN (972, 3720) AND trim(t) = 'Thành phố xinh đẹp nằm ở đông đảo băng, nổi danh với tên gọi Thành phố của nghệ thuật. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Thiện Tĩnh Địa'
WHERE id IN (973, 3721) AND trim(t) = 'Nằm phía đông bắc đảo băng, là nơi lưu trú của các xạ thủ tinh anh, vững về kỹ thuật máy và năng lượng học. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Lê Dương Nam'
WHERE id IN (974, 3722) AND trim(t) = 'Vùng đất bên ngoài thành Tiên Lạp, băng tuyết phủ đầy trên mặt đất. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Quân Cổ Đạo'
WHERE id IN (975, 3723) AND trim(t) = 'Vùng đất trên đỉnh núi tuyết, đầy vẻ mê hoặc nhưng cũng nguy hiểm khó lường. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Tháp Khắc Nguyên'
WHERE id IN (976, 3724) AND trim(t) = 'Mùa đông trường kỳ nơi đây khiến cho chim chóc không bay tới, hoa cỏ khó sinh sôi. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = 'Đông Huyền Thành'
WHERE id IN (977, 3725) AND trim(t) = 'Vùng đất bị lãng quên và trở thành nơi bắt nguồn của ác ma. Đây là đâu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (982, 3730) AND trim(t) = 'Hoàn thành 1 Nhiệm vụ bang hội, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET r = 'D'
WHERE id IN (997, 3745) AND trim(t) = 'Hoàn thành Nhiệm vụ Rèn Luyện Pet, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Mỗi ngày đăng nhập lần đầu, nhận bao nhiêu điểm năng nổ'
WHERE id IN (1006, 3755) AND trim(t) = 'Mỗi ngày dăng nhập lần đầu, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Phím tắt của Giao diện pet (Phím tắt W);'
WHERE id IN (1017, 3766) AND trim(t) = 'Phím tắt của iao diện pet (Phím tắt W);' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET c = 'Do đất nước hẹp ngang, trải dài trên nhiều vĩ độ'
WHERE id IN (1058, 3807) AND trim(t) = 'Nguyên nhân nào làm cho thiên nhiên Việt Nam khác hẳn với thiên nhiên các nước có cùng vĩ độ Tây Á, Đông Phi và Tây Phi' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Pharaon Amenophis IV bãi bỏ tục thờ cúng nhiều thần thánh, chỉ tôn thờ thần nào ? (còn gọi là thần Aton)'
WHERE id IN (1064, 3813) AND trim(t) = 'Pharaon Amenophis IV bãi bỏ tục thờ cũng nhiều thần thánh, chỉ tôn thờ thần nào ? (còn gọi là thần Aton)' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Christopher Columbus được sinh ra tại nước nào?'
WHERE id IN (1070, 3819) AND trim(t) = 'Christospher Columbus được sinh ra tại nước nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = '1885'
WHERE id IN (1073, 3822) AND trim(t) = 'Pasteur tìm ra vacxin chữa bệnh dại vào năm nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (1124, 3873) AND trim(t) = 'Nếu một số Gấu là Lợn và một số Lợn là Gà, thì một số Gấu dứt khoát là Gà.' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET a = '45'
WHERE id IN (1142, 3891) AND trim(t) = 'Số tiếp theo của dãy số 5 11 18 26 35 ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET r = 'D'
WHERE id IN (1160, 3909) AND trim(t) = 'Những người theo đạo Hồi không ăn các món như tôm, thịt chim, lợn và món nào?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Tính cả tiếng Anh, tiếng Việt là ngôn ngữ phổ biến thứ mấy tại Mỹ (theo thống kê U.S. Census ACS)?', r = 'A'
WHERE id IN (1180, 3929) AND trim(t) = 'Tiếng Việt là ngôn ngữ phổ biến thứ mấy tại Mỹ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = '172'
WHERE id IN (1192, 3941) AND trim(t) = 'Bắt đầu từ năm 1903, đợt hạn hán lâu nhất thế giới được ghi nhận ở Arica, Chile. Trận hạn hán đó kéo dài bao nhiêu tháng?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET r = 'B'
WHERE id IN (1199, 3948) AND trim(t) = 'Nếu bạn đang ở vĩ độ 0, kinh độ 0, bạn đang ở:' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET a = '26/3', b = '31/5', c = '11/8', d = '31/7'
WHERE id IN (1651, 4163) AND trim(t) = 'Ngày Thế giới không thuốc lá là ngày nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = '2/4/2009', c = '10/5/2009', d = '1/12/2009'
WHERE id IN (1693, 4199) AND trim(t) = 'Ngày thế giới phòng chống AIDS là ngày nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET a = '5/6/1901', b = '5/6/1911', c = '5/6/1910', d = '3/2/1941'
WHERE id IN (3294, 4498) AND trim(t) = 'Bác Hồ ra đi tìm đường cứu nước vào ngày tháng năm nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = '3/2/1930', d = '2/9/1945'
WHERE id IN (3295, 4499) AND trim(t) = 'Bản Tuyên ngôn độc lập được Bác đọc vào ngày tháng năm nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET a = '1/10/1910', b = '1/11/1910', c = '1/10/1911', d = '1/11/1911'
WHERE id IN (3484, 4686) AND trim(t) = 'Nguyễn Thị Minh Khai sinh vào ngày tháng năm nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = '7/7/1946'
WHERE id IN (3853) AND trim(t) = 'Câu nói nổi tiếng đã trở thành chân lý “Không có gì quý hơn độc lập tự do” được Bác Hồ nói trong thời gian nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Người đầu tiên đo vận tốc ánh sáng là ai?', d = 'Ole Rømer'
WHERE id IN (637, 3382, 4585) AND trim(t) = 'Nguời đầu tiên đo vận tốc ánh sáng là ai?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET b = 'Cầu vồng'
WHERE id IN (639, 3384, 4587) AND trim(t) = 'Hiện tượng gây ra bởi sự tán sắc ánh sáng mặt trời qua các giọt nước mưa có tên là gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET r = 'C'
WHERE id IN (593, 3337, 4541) AND trim(t) = 'Chim di cư bay về hướng Nam vào mùa nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET a = '1/10/1910', b = '1/11/1910', c = '1/10/1911', d = '1/11/1911'
WHERE id IN (738) AND trim(t) = 'Nguyễn Thị Minh Khai sinh vào ngày tháng năm nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = '7/7/1946'
WHERE id IN (1104) AND trim(t) = 'Câu nói nổi tiếng đã trở thành chân lý “Không có gì quý hơn độc lập tự do” được Bác Hồ nói trong thời gian nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET c = 'Malta'
WHERE id IN (9, 1208, 1445, 3957) AND trim(t) = 'Đảo quốc nào không thuộc châu Âu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET d = '《mạnh tử》'
WHERE id IN (73, 1272, 1364, 1509, 4021) AND trim(t) = 'Quyển sách nào sau đây không thuộc Tứ thư?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET c = 'Hemingway'
WHERE id IN (92, 1383, 1528, 4040) AND trim(t) = 'Nhà văn nào sau đây chưa từng nhận được giải Nobel văn học?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET b = 'Giải thưởng Hemingway'
WHERE id IN (82, 1373, 1518, 4030) AND trim(t) = 'Giải thưởng văn học có giá trị phần thưởng nhiều nhất trên thế giới?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = 'Argentina'
WHERE id IN (123, 1414, 1559, 4071) AND trim(t) = 'Quốc gia nào còn được gọi là Vương quốc bóng đá?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Khẩu hiệu nào sau đây không phải khẩu hiệu Olympic?'
WHERE id IN (130, 1421, 1566, 4078) AND trim(t) = 'Khẩu hiệu nào sau đây không phải khẩu hiện Olympic?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Con cờ nào trong cờ tướng không đi theo đường thẳng?'
WHERE id IN (366, 3109, 4314) AND trim(t) = 'Con cờ nào trong cờ tướng không đi theo đường thằng?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET c = 'Nghệ thuật gốm'
WHERE id IN (383, 3126, 4331) AND trim(t) = 'Tượng binh mã Tần Thuỷ Hoàng thể hiện đỉnh cao của nghệ thuật nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Tác dụng của Hải Sản Toàn Gia Phúc là gì?'
WHERE id IN (442, 3186, 4390) AND trim(t) = 'Tác dụng của Hải Tiên Toàn Gia Phúc là gì?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Đích đến cuối cùng của giải đua xe đạp Cúp truyền hình TPHCM là tại đâu?', a = 'Dinh Thống Nhất TPHCM', b = 'Vườn hoa Lý Thái Tổ Hà Nội'
WHERE id IN (522, 3266, 4470) AND trim(t) = 'Đích đến cuối cùng của giải đua xe đạpCúp truyền hình TPHCM là tại đâu?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Trong gia đình, nếu có người bị rủi ro bất hạnh, thì mọi người trong gia đình đều thấy buồn rầu, đau xót. Đó là ý của câu tục ngữ nào ?'
WHERE id IN (552, 3296, 4500) AND trim(t) = 'Trong gia đình, nếu có người bị rũi ro bất hạnh, thì mọi người trong gia đình đều thấy buồn rầu, đau xót. Đó là ý của câu tục ngữ nào ?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Năm 1954 nhân dân Việt Nam có chiến thắng vĩ đại đánh quân xâm lược nào ?'
WHERE id IN (554, 620, 3298, 3364, 4502, 4568) AND trim(t) = 'Năm 1954 nhân dân Vịêt Nam có chiến thắng vĩ đại đánh quân xâm lược nào ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Nguồn cung cấp năng lượng nào dưới đây được xem là sạch vì không gây ô nhiễm môi trường?'
WHERE id IN (571, 3315, 4519) AND trim(t) = 'Nguồn cung cấp năng lượng nào dưới đây được xem là sạch vì không gây ô nhiễm môi trường g?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Tổ kiến trên cây che lấp nhiều lá về hướng nào?'
WHERE id IN (596, 3340, 4544) AND trim(t) = 'Tổ kiến trên cây che lắp nhiều lá về hướng nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET a = 'Quảng Nam', b = 'Quảng Ngãi', c = 'Quảng Trị'
WHERE id IN (605, 3349, 4553) AND trim(t) = 'Sông Vu Gia ở tỉnh nào (trước tháng 7/2025)?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Để xuống hàng trong Microsoft Office Word 2003 thì bấm phím nào trên bàn phím ?'
WHERE id IN (656, 3401, 4604) AND trim(t) = 'Để xuống hàng trong Microsoft Office Word 2003 thì bấm phìm nào trên bàn phím ?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET c = 'Nhạc tiền chiến'
WHERE id IN (665, 3410, 4613) AND trim(t) = 'Các ca khúc Cách mạng thường được gọi là ……?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Trong các ca sĩ sau đây, ca sĩ nào được mệnh danh là ông hoàng nhạc Pop thế giới?', c = 'Michael Bolton'
WHERE id IN (674, 1285, 3419, 4622) AND trim(t) = 'Trong các ca sỉ sau đây, ca sĩ nào được mệnh danh là ông hoàng nhạc Pop thế giới?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Ai là người đăng quang và trở thành thần tượng âm nhạc Việt Nam năm 2008?'
WHERE id IN (684, 1295, 3429, 4632) AND trim(t) = 'Ai là người đăng quang và trở thành thần tượng âm nhac Việt Nam năm 2008?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Khóc cho người đi là ca khúc do ca sĩ nào sau đây trình bày?'
WHERE id IN (693, 1304, 3438, 4641) AND trim(t) = 'Khóc cho người đi là ca khúc do ca sĩ nào sau đay trình bày?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET a = 'Đi đánh riêng lẻ'
WHERE id IN (727, 3473, 4675) AND trim(t) = 'Khi Party, mọi thành viên đều có hành động gì? (trừ trưởng nhóm)' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Nơi lòng sông Mê kông mở rộng nhất thuộc biên giới nước nào?'
WHERE id IN (783, 3529, 4731) AND trim(t) = 'Nơi lòng sông Mê kông mở rộng nhất thuộc biên giới nuớc nào?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET b = 'Tết Nguyên Đán'
WHERE id IN (811, 3557, 4759) AND trim(t) = 'Tết 3-3 âm lịch còn gọi là tết gì ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Chiều cao toàn thân bức tượng Nữ Thần Tự Do là bao nhiêu?'
WHERE id IN (819, 3565, 4767) AND trim(t) = 'Chiều cao toàn thân bực tượng Nữ Thần Tự Do là bao nhiêu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Tết Nguyên Đán'
WHERE id IN (833, 3580, 4781) AND trim(t) = 'Tết diễn ra vào ngày 09-09 âm lịch được gọi là tết gì?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Câu nói Ta đẹp không ? Nói không là ta giết ngươi liền. của quái vật nào thế?'
WHERE id IN (839, 3586, 4787) AND trim(t) = 'Câu nói Ta đẹp không ? Nói không là ta giết ngươi liền. của quái vật nào thế thế?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Thu Bồn'
WHERE id IN (847, 3594, 4795) AND trim(t) = 'Thuỷ điện Trị An được xây dựng trên dòng sông nào?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Ngôi chùa cổ nhất ở Huế?'
WHERE id IN (856, 3603, 4804) AND trim(t) = 'NgôI chùa cổ nhất ở Huế?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Nhà sử học đầu tiên ở Việt Nam là ai ?'
WHERE id IN (861, 3608, 4809) AND trim(t) = 'Nhà sử học đầu tiên ơ Việt Nam là ai ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET a = 'Margaret Mitchell'
WHERE id IN (866, 3613, 4814) AND trim(t) = 'Ai là tác giả của cuốn sách Cuốn theo chiều gió?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Trái Đất là hành tinh thứ mấy của hệ mặt Trời?'
WHERE id IN (877, 3624, 4825) AND trim(t) = 'Trái Đất là hành tinh thư mấy của hệ mặt Trời?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET b = 'Marilyn Monroe'
WHERE id IN (878, 3625, 4826) AND trim(t) = 'Ai được mệnh danh là nữ hoàng sắc đẹp của Hollywood?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Dân tộc đứng thứ hai về số dân sau dân tộc Kinh ở nước ta là gì?'
WHERE id IN (893, 3640, 4841) AND trim(t) = 'Dân tộc đứng thư hai về số dân sau dân tộc Kinh ở nuớc ta là gì?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET b = 'Washington D.C'
WHERE id IN (895, 3643, 4843) AND trim(t) = 'Bang của nước Mỹ không nằm trong lục địa Bắc Mỹ' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET b = 'Nintendo'
WHERE id IN (896, 3644, 4844) AND trim(t) = 'Mario là sản phẩm của công ty nào' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Nhà giáo nào của Việt Nam được thờ ở Văn Miếu Quốc Tử Giám'
WHERE id IN (901, 3649, 4849) AND trim(t) = 'Nhà giáo nào của Việt Nam được thờ ở Văn Miếu Quốc Tư Giám' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Ấn Độ'
WHERE id IN (905, 3653, 4853) AND trim(t) = 'Môn Yoga có nguồn gốc từ quốc gia nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Giới tính của cá sấu được xác định bằng gì?'
WHERE id IN (908, 3656, 4856) AND trim(t) = 'Giơi tính của cá sấu được xác định bằng gì?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Tên bộ phim đã đạt được 11 giải Oscar'
WHERE id IN (920, 3668, 4868) AND trim(t) = 'Tên bộ phim đã đạt đuợc 11 giải Oscar' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Tổ chức “Năng lượng nguyên tử thế giới” có tên viết tắt là gì?'
WHERE id IN (926, 3674, 4874) AND trim(t) = 'Tổ chức “Năng lưọng nguyên tử thế giới” có tên viết tắt là gì?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Hai người đánh máy có thể đánh được 2 trang trong vòng 5 phút. Hỏi để đánh được 20 trang trong vòng 10 phút thì phải có bao nhiêu người?'
WHERE id IN (1112, 3861) AND trim(t) = 'Hai người đánh máy có thể đánh được 2 trang trong vòng 5 phút. Hỏi để đánh được 20 trang trong vòng 10 phút thì phải có bào nhiêu người?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Thủ đô nào sau đây được đặt theo tên con sông chảy qua thành phố?', d = 'Canberra'
WHERE id IN (6, 1205, 1442, 3954) AND trim(t) = 'Phần lớn thủ đô các nước đều được đặt tên theo tên nhân vật lịch sử, thủ đô nào sau đây Không như vậy?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Tàu thuyền phát tín hiệu SOS để báo điều gì?', d = 'Gặp nguy hiểm'
WHERE id IN (14, 1213, 1450, 3962) AND trim(t) = 'Sáu tiếng còi ngắn của tàu có ý nghĩa gì?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Loại tên lửa nào bay thấp và khó bị phát hiện?', a = 'Tên lửa hành trình', b = 'Tên lửa phòng không', c = 'Tên lửa đạn đạo', d = 'Pháo phản lực'
WHERE id IN (35, 1234, 1471, 3983) AND trim(t) = 'Loại tên lửa nào khi bay có độ cao thấp và có tính ẩn giấu cao?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Vũ khí dùng máy gia tốc bắn ra chùm hạt tốc độ cao gọi là gì?', c = 'Vũ khí chùm hạt'
WHERE id IN (38, 1237, 1474, 3986) AND trim(t) = 'Vũ khí hạt gia tốc là chỉ loại vũ khí nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Loại tàu chiến nào chở được nhiều máy bay nhất?', a = 'Tàu ngầm', b = 'Tàu sân bay', c = 'Tàu khu trục', d = 'Tàu tuần tra'
WHERE id IN (44, 1243, 1335, 1480, 3992) AND trim(t) = 'Tàu chiến chủ lực nào có sức chứa lớn nhất?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Áo chống đạn hiện đại thường được làm bằng vật liệu gì?', d = 'Sợi Kevlar'
WHERE id IN (46, 1245, 1337, 1482, 3994) AND trim(t) = 'Áo chống đạn được làm bằng vật liệu gì?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET d = 'Không ai trong số này'
WHERE id IN (61, 1260, 1352, 1497, 4009) AND trim(t) = 'Trong 3 chị em nhà họ Tống thì ai là phu nhân của Tôn Trung Sơn' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = 'Chữ hình nêm', d = 'Chữ Latinh'
WHERE id IN (66, 1265, 1357, 1502, 4014) AND trim(t) = 'Chữ giáp cốt thuộc loại văn tự nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Trường đại học nào lâu đời nhất nước Mỹ?', r = 'B'
WHERE id IN (69, 1268, 1360, 1505, 4017) AND trim(t) = 'Trường đại học nào có quy mô lớn nhất trên thế giới?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Cư dân bản địa châu Phi chủ yếu thuộc chủng tộc nào (theo sách Địa lí)?', a = 'Nê-grô-ít', b = 'Ơ-rô-pê-ô-ít', c = 'Môn-gô-lô-ít', d = 'Ô-xtra-lô-ít'
WHERE id IN (75, 1274, 1366, 1511, 4023) AND trim(t) = 'Chủng tộc nào có màu da đen trong số 3 chủng tộc lớn trên thế giới?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET b = 'Hoa Mộc Lan tòng quân'
WHERE id IN (88, 1379, 1524, 4036) AND trim(t) = 'Tác phẩm nào không phải 1 trong Tứ đại truyền thuyết dân gian Trung Quốc?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Trên thế giới hiện có khoảng bao nhiêu ngôn ngữ?', b = 'Gần 3000', c = 'Gần 5000', d = 'Hơn 7000', r = 'D'
WHERE id IN (100, 1391, 1536, 4048) AND trim(t) = 'Trên thế giới có khoảng bao nhiêu ngôn ngữ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Ngày nào tưởng niệm việc chúa Jesus bị đóng đinh trên thập tự giá?', c = 'Thứ Sáu Tuần Thánh'
WHERE id IN (108, 1399, 1544, 4056) AND trim(t) = 'Ngày lễ nào là ngày chúa Jesus bị chết khi đóng đinh trên thập tự giá?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Năm 2018, quốc gia nào bỏ lệnh cấm phụ nữ lái xe?'
WHERE id IN (109, 1400, 1545, 4057) AND trim(t) = 'Quốc gia nào cấm phụ nữ để lộ gương mặt trước mặt người lạ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Trước năm 2014, mỗi hiệp khúc côn cầu trên cỏ kéo dài bao nhiêu phút?', r = 'A'
WHERE id IN (134, 1425, 1570, 4082) AND trim(t) = 'Thời gian nửa hiệp của một trận khúc côn cầu là bao nhiêu phút?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Năm 2016, đại giáo sĩ nước nào tuyên bố cờ vua là điều bị cấm?'
WHERE id IN (136, 1427, 1572, 4084) AND trim(t) = 'Quốc gia nào cấm môn cờ vua cờ tướng với lý do Tốt có thể đánh tướng?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Eo biển nào nằm giữa châu Á và châu Âu?', b = 'Eo Bosphorus', c = 'Eo Gibraltar', d = 'Eo Bering'
WHERE id IN (145, 1436, 1581, 4093) AND trim(t) = 'Eo biển nổi tiếng nối liền giữa châu Á và châu Âu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Kênh đào nhân tạo nào dài nhất thế giới?', b = 'Kênh đào Suez', d = 'Kênh đào Kiel'
WHERE id IN (146, 1582, 4094) AND trim(t) = 'Con sông vận chuyển dài nhất trên thế giới là con sông nào?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Thai phụ cần bổ sung chất nào để phòng dị tật ống thần kinh cho thai nhi?', a = 'Sắt', b = 'Axit folic'
WHERE id IN (150, 1586, 4098) AND trim(t) = 'Thai phụ cần bổ sung loại nguyên tố nào để có lợi cho sức khoẻ thai nhi?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Phim có ký hiệu PG nghĩa là gì?', a = 'Cấm người dưới 16 tuổi', b = 'Trẻ em nên xem cùng phụ huynh', c = 'Ai cũng có thể tự xem', d = 'Chỉ dành cho người trên 18 tuổi'
WHERE id IN (157, 1593, 4105) AND trim(t) = 'Phim được đóng ký hiệu PG là chỉ thể loại phim gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Ai là người sáng lập công ty dầu mỏ Standard Oil của Mỹ?', c = 'Rockefeller', d = 'Carnegie'
WHERE id IN (180, 1616, 4128) AND trim(t) = 'Tập đoàn tài chính lớn nhất ở Mỹ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Một số điện trên công tơ bằng bao nhiêu?', a = '100 Wh', b = '1000 Wh', c = '1 Wh', d = '10 Wh'
WHERE id IN (182, 1618, 4130) AND trim(t) = 'Biểu thị lượng điện tiêu thụ trên điện kế là gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET a = 'Mayakovsky', b = 'Nikolai Ostrovsky', d = 'Lev Tolstoy'
WHERE id IN (186, 1622, 4134) AND trim(t) = 'Thép đã tôi thế đấy là tác phẩm của ai?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Môn nào sau đây ở Thế vận hội chỉ dành cho nữ?', a = 'Xà đơn', b = 'Bơi tự do', c = 'Thể dục nghệ thuật', d = 'Cử tạ'
WHERE id IN (191, 1627, 4139) AND trim(t) = 'Môn thể thao duy nhất trong Thế Vận Hội chỉ dành cho nữ tham gia?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Bệnh sốt xuất huyết do động vật nào truyền?'
WHERE id IN (203, 1639, 4151) AND trim(t) = 'Bệnh sốt cao là do động vật nào truyền nhiễm?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Máu của đa số loài ốc có màu gì khi chứa oxy?', d = 'Xanh lam', r = 'D'
WHERE id IN (206, 1642, 4154) AND trim(t) = 'Máu ốc đồng có màu gì?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Con người thường chỉ nhịn uống nước được khoảng bao nhiêu ngày?', a = '3 ngày', b = '15 ngày', c = '30 ngày', d = '60 ngày', r = 'A'
WHERE id IN (210, 1646, 4158) AND trim(t) = 'Sức chịu đựng của con người khá cao, có thể nhịn đói trong bao nhiêu ngày?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Phần lớn nam giới ngừng cao thêm ở độ tuổi nào?', b = '25-30', c = '35-40', d = '45-50', r = 'A'
WHERE id IN (212, 1648, 4160) AND trim(t) = 'Độ tuổi nào cố định chiều cao của con người?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Số cặp chân của rết trưởng thành có đặc điểm gì?', a = 'Luôn là số chẵn', b = 'Luôn là số lẻ', c = 'Luôn đúng 50 cặp', d = 'Luôn đúng 10 cặp'
WHERE id IN (219, 1655, 4167) AND trim(t) = 'Loài rết có bao nhiêu chân?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Chim sẻ', c = 'Thỏ', d = 'Trâu'
WHERE id IN (220, 1656, 4168) AND trim(t) = 'Loài nào là thiên địch của loài chuột?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET c = 'Cá chép'
WHERE id IN (223, 1659, 4171) AND trim(t) = 'Động vật nào không phải là cá?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Sông nào có dòng chính chảy qua nhiều quốc gia nhất thế giới?'
WHERE id IN (250, 1692, 4198) AND trim(t) = 'Dòng sông chảy qua nhiều quốc gia nhất trên thế giới?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Nước nào sau đây không nằm lọt trong lãnh thổ nước khác?', b = 'San Marino', d = 'Lesotho'
WHERE id IN (262, 3005, 4210) AND trim(t) = 'Trên thế giới có 4 quốc gia nằm trong quốc gia khác, nước nào sau đây không phải là 1 trong 4 nước đó?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Chữ T đóng trên thư, tem biểu thị ý nghĩa gì?', a = 'Thư thiếu cước phí', b = 'Tem kỷ niệm', c = 'Thư bảo đảm', d = 'Tây Ban Nha'
WHERE id IN (280, 3023, 4228) AND trim(t) = 'Chữ T trên con tem biểu thị ý nghĩa gì' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Từ ballet (múa ba lê) được tiếng Anh mượn từ tiếng nước nào?', a = 'Đức'
WHERE id IN (302, 3045, 4250) AND trim(t) = 'Từ bale trong múa bale bắt nguồn từ quốc gia nào?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Chim gõ kiến dùng bộ phận nào để bắt sâu trong thân cây?', a = 'Lưỡi dài', b = 'Móng vuốt', c = 'Đôi cánh', d = 'Cái đuôi'
WHERE id IN (313, 3056, 4261) AND trim(t) = 'Chim dùng cơ quan nào để bắt sâu dưới đất?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Lĩnh vực nào sau đây không có giải Nobel?', a = 'Văn học', r = 'D'
WHERE id IN (318, 3061, 4266) AND trim(t) = 'Giải thưởng chính của giải Nobel là trao cho nhà khoa học ở lĩnh vực nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = 'Nhân hàm'
WHERE id IN (338, 3081, 4286) AND trim(t) = 'Nhân sâm có rất nhiều tên gọi, tên gọi nào dưới đây không phải là nhân sâm?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Quốc gia nào ở châu Phi có đông người da trắng nhất?'
WHERE id IN (365, 3108, 4313) AND trim(t) = 'QG nào ở Châu Phi có tỉ lệ người da trắng xấp xỉ tỉ lệ người da đen?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = 'Hoa giấy'
WHERE id IN (380, 3123, 4328) AND trim(t) = 'Loài hoa nào không dùng để ướp trà?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Vật phẩm mua bằng loại tiền nào sẽ bị khóa?', b = 'Vàng', c = 'Kim phiếu và ngân phiếu', d = 'Không loại nào'
WHERE id IN (386, 3129, 4334) AND trim(t) = 'Loại tiền nào dùng để mua vật phẩm chưa bị khoá trong shop?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Nhân vật cấp bao nhiêu thì dùng được Quy Nguyên Châu?', a = 'Mọi cấp độ'
WHERE id IN (396, 3139, 4344) AND trim(t) = 'Người chơi có cấp độ bao nhiêu mới có thể sử dụng Quy Nguyên Châu để tẩy điểm?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Ta sẽ cho ngươi biết thế nào là kungfu!', a = 'Gấu Mật', b = 'Gấu Bùn', c = 'Gấu Đen Khổng Lồ', d = 'Gấu Trúc Kungfu'
WHERE id IN (398, 3141, 4346) AND trim(t) = 'Chiêu Kim Ngưu Cường Vũ thích hợp với pet loại nào sử dụng?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Ta được gọi là Vua của muôn thú, ngươi sợ chưa?', a = 'Gấu Mật', b = 'Kê Vương', c = 'Sư Tử Khổng Lồ', d = 'Bối Long'
WHERE id IN (444, 3188, 4392) AND trim(t) = 'Cấp độ bao nhiêu thì có thể tiêu diệt Phản quân đại tướng?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Nhân vật từ cấp bao nhiêu mới nhận được nhiệm vụ Trả Lời Câu Hỏi?', r = 'B'
WHERE id IN (477, 3221, 4425) AND trim(t) = 'Cấp độ tối thiểu bao nhiêu mới có thể tham gia trả lời câu hỏi?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Thăng tinh trang bị từ 8 lên 9 sao mà thất bại thì trang bị còn mấy sao?', a = '0', b = '6', c = '7', d = '8', r = 'A'
WHERE id IN (491, 3235, 4439) AND trim(t) = 'Khi thăng cấp vật phẩm từ 4 lên 5 sao thì khi thất bại, cấp độ trang bị sẽ giảm như thế nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Ai là huấn luyện viên của Manchester United từ năm 1986 đến năm 2013?'
WHERE id IN (520, 3264, 4468) AND trim(t) = 'Phong độ là nhất thời, đẳng cấp là mãi mãi là câu nói bất hủ của ai?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Năm 1804, vua Gia Long đặt quốc hiệu nước ta là gì?'
WHERE id IN (544, 3288, 4492) AND trim(t) = 'Thời nhà Nguyễn (1804-1884) nước ta có danh hiệu là gì?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Vua Minh Mạng đổi quốc hiệu nước ta thành gì?'
WHERE id IN (545, 3289, 4493) AND trim(t) = 'Thời vua Minh Mạng (1820-1840) nước ta có danh hiệu là gì?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Định lý về ba cạnh của tam giác vuông mang tên nhà toán học nào?'
WHERE id IN (559, 3303, 4507) AND trim(t) = 'Nhà toán học đã chứng minh được tổng 3 góc của một tam giác bằng 180 độ?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Biển chỉ dẫn giao thông ở Việt Nam thường có hình gì?', b = 'Vuông hoặc chữ nhật', d = 'Hình bát giác'
WHERE id IN (576, 3320, 4524) AND trim(t) = 'Biển báo hướng dẫn có hình gì?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Thời Bắc thuộc, chính quyền phương Bắc truyền bá tư tưởng nào để cai trị nước ta?', b = 'Đạo Thiên chúa', c = 'Đạo Hồi', d = 'Nho giáo', r = 'D'
WHERE id IN (583, 3327, 4531) AND trim(t) = 'Các triều đại phong kiến phương Bắc đã truyền bá tôn giáo nào vào nước ta và có ảnh hưởng lớn ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Miền nào nước ta có mạng lưới sông ngòi, kênh rạch dày đặc nhất?'
WHERE id IN (601, 3345, 4549) AND trim(t) = 'Trong 3 miền Bắc, Trung, Nam, miền nào có nhiều sông nhất?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Món bánh cuốn trứng là đặc sản của vùng nào?', a = 'Miền núi phía Bắc', b = 'Tây Nguyên', c = 'Nam Bộ', d = 'Nam Trung Bộ', r = 'A'
WHERE id IN (616, 3360, 4564) AND trim(t) = 'Món bánh cuốn trứng thuộc ẩm thực miền nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET a = 'Sao Mai và Sao Hôm', c = 'Sao Chổi'
WHERE id IN (636, 3381, 4584) AND trim(t) = 'Tên dân gian của Venus -Kim tinh (sao Kim) ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Từ "tôn giáo" trong tiếng Việt thuộc loại từ nào?', a = 'Từ Hán Việt', b = 'Từ thuần Việt', c = 'Từ mượn tiếng Pháp', d = 'Từ mượn tiếng Anh'
WHERE id IN (655, 3400, 4603) AND trim(t) = 'Thuật ngữ tôn giáo có nguồn gốc từ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Loại đàn nào của Việt Nam chỉ có 1 dây?', a = 'Đàn bầu'
WHERE id IN (677, 1288, 3422, 4625) AND trim(t) = 'Một loại nhạc cụ của Việt Nam được mệnh danh là Violon 1 dây?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Ca sĩ nào có biệt danh Công chúa bong bóng?'
WHERE id IN (698, 1309, 3443, 4646) AND trim(t) = 'Ca sĩ nào sau đây đã từng đoạt giải Miss Audition năm 2006' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Khu vực Đông Nam Á có bao nhiêu quốc gia?', c = '11'
WHERE id IN (756, 3502, 4704) AND trim(t) = 'Điểm thi đấu SEA Games phải treo bao nhiêu lá cờ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET c = 'Đá bazan', d = 'Đá granit'
WHERE id IN (782, 1198, 3528, 3947, 4730) AND trim(t) = 'Loại đá nào được hình thành từ xác động vật?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Loại hạt nào từng nảy mầm sau khoảng 1.300 năm?', d = 'Hạt sen'
WHERE id IN (786, 3532, 4734) AND trim(t) = 'Loại hạt nào có khả năng tồn tại lâu nhất?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Động vật trên cạn nào có da dày nhất?', d = 'Ngựa'
WHERE id IN (787, 804, 3533, 3550, 4735, 4752) AND trim(t) = 'Loài động vật nào có da dày nhất?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Ai là người làm ra bánh chưng, bánh giầy trong truyền thuyết thời vua Hùng?', a = 'Mai An Tiêm', b = 'Thạch Sanh', c = 'Lang Liêu', d = 'Chử Đồng Tử'
WHERE id IN (800, 3546, 4748) AND trim(t) = 'Truyện sự tích Trầu cau theo truyền thuyết đã xảy ra vào thời vua Hùng thứ bao nhiêu?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Hãng phim nào tạo ra nhân vật chuột Mickey?'
WHERE id IN (808, 3554, 4756) AND trim(t) = 'Xưởng phim hoạt hình lớn nhất thế giới ?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Con rết trưởng thành có ít nhất bao nhiêu cặp chân?', a = '5', b = '8', c = '10', d = '15'
WHERE id IN (822, 3568, 4770) AND trim(t) = 'Con rết có bao nhiêu cặp chân?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Cuộc thi Miss Teen 2009 đã được tổ chức ở đâu?'
WHERE id IN (829, 3575, 4777) AND trim(t) = 'Missteen 2009 sẽ được tổ chức ở đâu ?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Ta là băng tuyết của thiên đường, là hoa tươi của đại dương.', a = 'Lan Thảo Tinh', b = 'Yêu Hoa Mê Hoặc', c = 'Yêu Hoa Diệp Hồn'
WHERE id IN (840, 3587, 4788) AND trim(t) = 'Ai nói câu Ta là băng tuyết của thiên đường, là hoa tươi của hải dương.' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Ta là động vật quý hiếm, dám động vào ta à?', a = 'Gấu Đen Khổng Lồ', b = 'Gấu Trúc', c = 'Gấu Tuyết', d = 'Độc Nhãn Tinh'
WHERE id IN (843, 3590, 4791) AND trim(t) = 'Quái vật nào trong Vua Pháp Thuật nói câu: Ta là thú quý hiếm được liệt và danh sách đỏ, dám giết ta à.' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Rễ cây hút nước từ đất chủ yếu nhờ hiện tượng gì?', a = 'Thẩm thấu', c = 'Bay hơi', d = 'Hô hấp'
WHERE id IN (844, 3591, 4792) AND trim(t) = 'Nhờ hiện tượng gì mà rễ cây có thể hút nước dễ dàng?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Đế chế có diện tích lớn nhất trong lịch sử là:', c = 'Đế quốc Anh'
WHERE id IN (865, 3612, 4813) AND trim(t) = 'Đế chế lớn nhất trong lịch sử loài người là:' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET d = 'Nguyễn Trãi'
WHERE id IN (881, 3628, 4829) AND trim(t) = 'Ông tổ nghề Tuồng là ai?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Ai chủ trương phát hành tiền giấy đầu tiên ở nước ta năm 1396?', a = 'Trần Hưng Đạo', b = 'Lý Thường Kiệt', c = 'Hồ Quý Ly', d = 'Mạc Đăng Dung'
WHERE id IN (902, 3650, 4850) AND trim(t) = 'Tiền giấy của nước ta được phát minh ở thời kì nào?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Khoảng ngày 22/12 hằng năm, Nam Cực có hiện tượng gì?', a = 'Mặt trời không lặn', b = 'Đêm kéo dài 24 giờ', c = 'Ngày dài bằng đêm', d = 'Nhật thực'
WHERE id IN (917, 3665, 4865) AND trim(t) = 'Ngày duy nhất trong năm ở Nam Cực mà mặt trời xuất hiện 24 giờ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Bài hát Tiến quân ca được sáng tác vào năm nào?', r = 'A'
WHERE id IN (923, 3671, 4871) AND trim(t) = 'Bài hát “Tiến quốc ca” trở thành quốc ca của nước ta vào năm bao nhiêu?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET b = 'Madrid', d = 'Helsinki'
WHERE id IN (930, 3678, 4878) AND trim(t) = 'Thành phố nào được mệnh danh là Venice của phương Bắc' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Nước nào có nhiều người dùng đũa nhất thế giới?', r = 'A'
WHERE id IN (936, 3684, 4884) AND trim(t) = 'Người nào trên thế giới sử dụng đũa nhiều nhất?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET d = '5', r = 'D'
WHERE id IN (981, 3729) AND trim(t) = 'Hoàn thành 1 Nhiệm vụ thần tu, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Vượt Ảo Ma Tháp dạng thường 1 lần và nhận thưởng, nhận bao nhiêu điểm năng nổ'
WHERE id IN (986, 3734) AND trim(t) = 'Thành công đột phá 40 tầng Ảo Ma Tháp, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Vượt Ảo Ma Tháp dạng thường 2 lần và nhận thưởng, nhận bao nhiêu điểm năng nổ'
WHERE id IN (987, 3735) AND trim(t) = 'Thành công đột phá 80 tầng Ảo Ma Tháp, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Vượt Ảo Ma Tháp dạng thường 3 lần và nhận thưởng, nhận bao nhiêu điểm năng nổ'
WHERE id IN (988, 3736) AND trim(t) = 'Thành công đột phá 120 tầng Ảo Ma Tháp, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Vượt Ảo Ma Tháp dạng khiêu chiến 1 lần và nhận thưởng, nhận bao nhiêu điểm năng nổ'
WHERE id IN (989, 3737) AND trim(t) = 'Thành công đột phá 160 tầng Ảo Ma Tháp, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Hoàn thành 1 Nhiệm Vụ Trừ Ma, nhận bao nhiêu điểm năng nổ', a = '1', b = '2', c = '3', d = '4'
WHERE id IN (994, 3742) AND trim(t) = 'Hoàn thành Nhiệm vụ Phi Ma Tấn Công, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Hoàn thành 1 Nhiệm Vụ Trị An, nhận bao nhiêu điểm năng nổ', r = 'D'
WHERE id IN (995, 3743) AND trim(t) = 'Hoàn thành Nhiệm vụ Phản Quân Đại Tướng, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Thu thập Năng Lượng Tự Nhiên một lần, nhận bao nhiêu điểm năng nổ'
WHERE id IN (996, 3744) AND trim(t) = 'Hoàn thành Nhiệm vụ Truy Bắt Phi Tặc, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET r = 'C'
WHERE id IN (1003, 3752) AND trim(t) = 'Trong trận đấu Pet, chủ động khiêu chiến người khác, nhận bao nhiêu điểm năng nổ' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Phím tắt của Bay/Xuống (Phím tắt F);'
WHERE id IN (1010, 3759) AND trim(t) = 'Phím tắt của Giao diện bạn bè (Phím tắt F);' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Tuyến đường sắt công cộng đầu tiên dùng tàu hơi nước khai trương năm nào?'
WHERE id IN (1067, 3816) AND trim(t) = 'Tàu hoả hơi nước ra đời năm nào?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Talet nổi tiếng vì đã dự đoán được hiện tượng nào?', a = 'Động đất', b = 'Nhật thực', c = 'Núi lửa phun', d = 'Sóng thần'
WHERE id IN (1078, 3827) AND trim(t) = 'Nhà toán học Talet trở nên nổi tiếng vì đã đoán ra quỹ đạo hình elip của cái gì ?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET r = 'C'
WHERE id IN (1099, 3848) AND trim(t) = 'Chủ tịch đầu tiên của Hội LHTN Việt Nam là' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Khi nào mới lên được chức đội trưởng đây?', a = 'Ốc Vệ Sĩ', b = 'Ốc Đội Trưởng', c = 'Ốc Tiểu Binh', d = 'Tiểu Hải Tinh'
WHERE id IN (1106, 3855) AND trim(t) = 'Sự kiện Truy Bắt Hải Tặc thứ tư diễn ra thời gian nào ?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Ta là cụ tổ của các loài nấm.', a = 'Nấm Xanh', b = 'Nấm Đỏ', c = 'Nấm Vương', d = 'Nấm Kim Điệp'
WHERE id IN (1107, 3856) AND trim(t) = 'Sự kiện Truy Bắt Hải Tặc thứ ba diễn ra thời gian nào ?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Ai nói sao biển không thể sinh sống ở sa mạc chứ?', a = 'Tiểu Hải Tinh', b = 'Thạch Hải Tinh', c = 'Hấp Huyết Hải Tinh', d = 'Cát Hải Tinh'
WHERE id IN (1108, 3857) AND trim(t) = 'Sự kiện Truy Bắt Hải Tặc thứ hai diễn ra thời gian nào ?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Ta không ăn mật ong mà chỉ thích uống nước đá thôi.', a = 'Gấu Mật', b = 'Gấu Bùn', c = 'Gấu Trúc', d = 'Gấu Tuyết'
WHERE id IN (1109, 3858) AND trim(t) = 'Sự kiện Bảo Vệ Gia Tộc thứ năm diễn ra thời gian nào ?' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Quái vật nào nói câu: Huynh đệ, có muốn nhập hội không?', a = 'Cương Thi', b = 'Đạo Tặc', c = 'Dê Ngốc', d = 'Hỏa Kê'
WHERE id IN (1110, 3859) AND trim(t) = 'Đấu trường Võ Đài Đông Huyền (diễn ra vào thứ 2 hàng tuần): 1 điểm sự kiện đổi được bao nhiêu kim phiếu ?' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Vỏ trấu đối với hạt gạo cũng giống như bao thư đối với:', r = 'A'
WHERE id IN (1126, 3875) AND trim(t) = 'Mối quan hệ giữa ruột đối với ngũ cốc tương tự như bao thư đối với :' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Ai đã có công phát hiện ra hai nguyên tố phóng xạ Radi và Poloni?', b = 'Einstein', c = 'Rutherford', d = 'Marie và Pierre Curie'
WHERE id IN (1151, 3900) AND trim(t) = 'Ai đã có công phát hiện ra hai nguyên tố phóng xạ Radi và Poloni' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Vào ngày trăng tròn (Poya), Sri Lanka cấm bán thứ gì?', a = 'Ô tô', b = 'Gạo', c = 'Sữa', d = 'Rượu bia'
WHERE id IN (1158, 3907) AND trim(t) = 'Theo luật mới của Sri Lanka (một đảo quốc với đa số dân theo Phật giáo ở Nam Á) vào ngày trăng tròn không được.' AND trim(r) = 'D';

UPDATE data.data_tbl_answer SET t = 'Dải vải thắt ngang lưng khi mặc kimono gọi là gì?', a = 'Obi', b = 'Geta', c = 'Tabi', d = 'Haori'
WHERE id IN (1171, 3920) AND trim(t) = 'Điều đặc biệt Kimono y phục truyền thống của Nhật Bản là?' AND trim(r) = 'A';

UPDATE data.data_tbl_answer SET t = 'Dân tộc Kinh chiếm khoảng bao nhiêu % dân số Việt Nam?', a = '65%', c = '75%'
WHERE id IN (1174, 3923) AND trim(t) = 'Bạn cho biết khoảng bao nhiêu % dân số Việt Nam sử dụng tiếng Việt.' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Nước nào dưới đây tiêu thụ mì ăn liền nhiều nhất?'
WHERE id IN (1176, 3925) AND trim(t) = 'Nước nào tiêu thụ mì ăn liền nhiều nhất thế Giới?' AND trim(r) = 'C';

UPDATE data.data_tbl_answer SET t = 'Khi đi dã ngoại nếu gặp mưa sấm có thể trú dưới cây đại thụ ở gần đó.'
WHERE id IN (4917) AND trim(t) = 'Khi đi dã ngoại nếu gặp mưa sấm có thể trú dưới cây đại thụ ở cần đó.' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Ráng đỏ rực lúc bình minh báo hiệu thời tiết hôm đó sẽ rất đẹp.'
WHERE id IN (4923) AND trim(t) = 'Buổi sáng thức dậy nhìn thấy ánh sáng bình minh báo hiệu thời tiết hôm nay rất tốt' AND trim(r) = 'B';

UPDATE data.data_tbl_answer SET t = 'Buổi sáng thấy giọt sương đọng trên mạng nhện, chứng tỏ hôm nay thời tiết khô ráo.'
WHERE id IN (4930) AND trim(t) = 'Buổi sáng nhìn thấy trên mạng nhện có bọt nước, chứng tỏ hôm nay thời tiết khô ráo.' AND trim(r) = 'A';

COMMIT;
