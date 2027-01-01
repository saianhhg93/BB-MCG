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

COMMIT;
