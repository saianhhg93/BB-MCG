# REVIEW: `RESEARCH_NEW_FEATURES.md`

**Người kiểm:** Claude (Architect). **Ngày:** 29/12/2026. **Nền:** `33448bb7`.
**Kết luận:** **DÙNG ĐƯỢC để chấm điểm.** Có 6 chỗ phải sửa (mục 3) và 5 việc phải bổ sung nguồn (mục 6). Bảng điểm nằm ở `PLAN_FIX85_ROADMAP.md`.

**Cách kiểm:** đọc nguồn local, DB sandbox (chỉ đọc), code Go, hai client, và tải hai bài VPT gốc. Chưa bấm thử trong game. Không sửa code hay DB.

---

## 1. Ba nguồn `S23`, `S24`, `S25`

Cả ba chỉ là tóm tắt tìm kiếm, không có trang gốc, nên **tự chúng không được tính là bằng chứng**. Nhưng phần lớn mục dựa vào chúng có nguồn khác tốt hơn.

| Mục | Chấm ngay? | Nguồn kiểm được | Còn thiếu |
|---|---|---|---|
| **Mật Đạo** (`Z4`) | **Được** | Hai trang 4399 gốc trong `temp/cn_research/web_data/4399_guides/`: `682ff9a81eeee4ee.html`, `d93c9c582b5301b9.html`. DB có map, quái, NPC, nhiệm vụ | Tỉ lệ rơi sách |
| **Quét phụ bản** (`F1`, `F2`) | **Được** | Trang 4399 gốc cùng thư mục: `18b479e69a382ec4.html` | Phí của bảng 6 ô |
| **Chu Ma Điện** (`Z7`) | **Được** | Bài VPT gốc: `https://vuaphapthuat.go.vn/bai-viet/chu-ma-dien/4156.html`. Khớp `S23` về kênh 7 và các mốc 13:07, 13:15, 13:35 | Số đợt Thống Lĩnh, ruột rương, tỉ lệ |
| **Thế Giới Số** (`Z6`) | **Chấm được, chưa làm được** | Cấp 151 có trong `tbl_085` của Lezi và DB. Phí 500.000 bạc và vé 5973 có ở nhiệm vụ 50332 | Số người, 180 phút, lượt/ngày, đường mê cung, đội hình, thưởng |
| **Sào Huyệt Cương Thi** (`Z9`) | **Chấm được, chưa làm được** | DB: 12 Cổ Đồng, ba map, các NPC | Luật 10 quái chọn 5, 10 phút, cộng trừ Cổ Đồng, vé |
| **Thức Tỉnh +5%** | **Chưa** | Client không ghi số nào | Trang gốc |
| **Boss Thần Thoại, Pet Thần Thú** (`S25`) | Chỉ ghi nhận | Không có | Toàn bộ |

### Luật Mật Đạo theo 4399

- Mỗi ngày 21:00–22:00. Vào qua Trưởng Cận Vệ Mật Đạo ở Lê Dương Bắc, phí 20 vàng, cấp 30 trở lên.
- Quái theo cấp người chơi; đi nhóm thì theo người cấp cao nhất. EXP bằng 200% quái cùng cấp ngoài map.
- Ở tối đa 1 giờ, tính cả lúc offline. Hết giờ bị đưa về Đông Huyền.
- Nhiệm vụ: diệt mỗi loại 100 con trong 4 loại, thưởng 1 Đông Huyền Lệnh Kỳ (Lục).

DB đã có: map 140104–140106, quái 448–452, NPC 61, 300, 1119, nhiệm vụ 1850. Code Go chưa xử lý NPC 61 và 1119.

### Luật Chu Ma Điện theo VPT 4156

- 13:00–14:00 hằng ngày, cấp 120, nhóm từ 3 người, kênh 7, NPC Sứ Giả Ma Điện ở Tử Tức Đảo.
- 13:00–13:05 báo danh, tối đa 5 đội. Mỗi ngày một lần, rời ra là không vào lại.
- 13:07–13:14 quái thường chủ động đánh. 13:15–13:34 Thống Lĩnh ra từng đợt; trước 13:35 chưa diệt hết đợt cuối thì thất bại.
- 13:35 Chư Ma Vương ra cùng Thống Lĩnh, có 25 phút. Phải hạ Thống Lĩnh trước; hạ Ma Vương trước thì quái bỏ chạy.
- Thắng thì ra rương, mỗi người một rương, 5 phút không nhận là mất. Không thắng thì không có thưởng.
- Sách Không Gặp Địch không có tác dụng. Mất kết nối thì phải vào lại đúng kênh.

Ghi chú: hướng dẫn trong game (`npc_script.go`) khớp giờ báo danh, cấp, số đội.

---

## 2. Bốn điểm sửa ở mục 6 của báo cáo

| Điểm | Kết quả |
|---|---|
| Ảo Cảnh chỉ có 4 NPC | **Đúng**: 2070, 2069, 2068, 2075. Không có quái. VPT `5353` cần 2 NPC mỗi tầng 1–19 và 1 NPC ở tầng 20 |
| Mật Đạo là giờ vàng 21:00–22:00 | **Đúng giờ, sai mô tả**: là ba map riêng, không phải cộng EXP cho quái ở Lê Dương Bắc |
| Thế Giới Số cấp 151 | **Đúng** |
| Dương Đà có thật | **Đúng, nhưng sai phần hiện trạng**: xem mục 3 |

---

## 3. Chỗ sai trong báo cáo

1. **Dương Đà không phải loại (c).** Trong game tên là **Dê Con**: pet 565, 728, bản tiến hóa 1417; map 47 Không Gian Ma Chiến; bốn linh kiện 1879–1882; NPC 242 và 1094. Linh kiện đang có tỉ lệ rơi 0. Đây là loại **(a)**.
2. **Thức Tỉnh không phải +9 điểm mỗi cảm.** 9 điểm là tổng cả bảy cảm: 1 điểm ở cấp 11, 22, 33, 44, 55 và 2 điểm ở cấp 66, 77. Dòng tự kiểm số 8 ghi "Đạt" là sai.
3. **Khối Ma Thuật không mâu thuẫn.** Mỗi ngày 1 ván, trong ván có 15 bước miễn phí.
4. **Luật Cân Đá và Nông Trại có sẵn** ở `ANNIVERSARY_LANG[22]` và `[23]`, trong chính file Gemini đã trích.
5. **Mật Đạo** mô tả sai, như mục 2.
6. **Thiên Sứ Hạ Phàm có bài VPT** (`/bai-viet/thien-su-ha-pham/4258.html`). Bài chỉ xác nhận nhiệm vụ kỳ ngộ ngẫu nhiên, ba bậc. Không có tỉ lệ hay thưởng.

Các luật đã đối chiếu và đúng: Bang Hội Chiến, Viễn Chinh, Đoạt Bảo, Thi Câu Cá, Sổ Tay, Đấu Trường Pet, Achilles, Không Gian Đa Chiều, Đào Kim, Thú Vương Tranh Bá (thiếu điều kiện cấp 95). Phần upstream cũng khớp dữ liệu GitHub đã lưu.

---

## 4. Đề xuất chốt mâu thuẫn

| Chủ đề | Đề xuất | Lý do |
|---|---|---|
| **Sổ Tay Ma Thú 10 hay 16** | **10. Cần bạn duyệt** | VPT `6127` và mặc định của client đều là 10. Số 16 có từ code gốc, không có nguồn. Đổi thì người chơi mất 6 lượt/ngày |
| **Khối Ma Thuật** | 1 ván, 15 bước miễn phí | Không mâu thuẫn |
| **Tu La 17:00 hay 18:00** | **18:00** | Chữ trong client Việt ghi 18:00 (`Language.as:7577`), trùng Funmily |
| **Số phụ bản quét** | **Đã thay bằng `TASK_FIX90.md`:** lệnh quét 6 ô nằm trong đoạn code Flash không chạy tới. Đề xuất cũ: nhận tới 6 ô, mỗi phụ bản trừ 1 lượt trong giới hạn 5 lượt/ngày | Giữ thu nhập mỗi ngày như cũ. Đây là đề xuất của mình, không phải luật gốc |
| **Thế Giới Số** | 151 | Lezi và nhiệm vụ trong DB |

**Hệ thống đã có code:**

| Hệ thống | Kết quả |
|---|---|
| Thức Tỉnh, điểm | Đúng, không sửa |
| Thức Tỉnh, cộng tỉ lệ khi thất bại | Đã có trang gốc `S31`, `S32`: **đổi sang 5%**, làm trong `FIX_88` |
| Đấu Trường Pet | Khớp VPT `196` và chữ trong client, không sửa |
| Sổ Tay Ma Thú | Chỉ còn câu 10 hay 16 |

---

## 5. Túi Quà Kim Ngưu và lỗi cùng loại

**Món 1178 trong `MCG-Copy` không bị lỗi:** trả pet 367 Tân Niên Kim Ngưu. Test của gói `item` đạt.

**Nhưng 14 món khác bị gán sai**, đọc thấy trong DB và code, chưa bấm thử. Trong DB sandbox chưa nhân vật nào có các pet hoặc món đó.

| Nhóm | Món | Đang nhận | Đúng ra |
|---|---|---|---|
| **G1** | 1169 Chìa Khoá Kim Ngưu | Quái 455, năng lượng 9999 | Pet 367, như món 1178 |
| **G2** | 11 món kích hoạt hình Chân Hồn: 5303, 5304, 5305, 5342, 5351, 6187, 6196, 6201, 6295, 6527, 6528 | Pet 797 **Chấn** Hồn; 5303 và 5305 có 50% ra pet 825 hoặc 1344 | Không mở ra pet. Chỉ dùng trong Chân Hồn Pet; bảng `data_tbl_prs_show` đã có đủ 11 món |
| **G3** | 6983 Trứng Bạch Kim | Pet 531 hoặc 798 | 7 loại vật phẩm ghi trong mô tả |
| **G4** | 1540 Chìa Khóa Long Hồn | 100% quái 496 | "Nội Đơn mạnh hoặc pet". Không có nguồn cho tỉ lệ hay pet nào |

11 trong 14 món đang bán ở shop với giá 1 vàng. Ba món 6201, 6527, 6528 bán ở shop 115 bằng loại tiền khác, giá 2688 với hai món đầu. Người chơi mua hình Chân Hồn rồi nhấp đôi là mất món và nhận nhầm pet.

**Khi viết TASK phải nhắc:**
- Xóa dòng thưởng của G2 chưa đủ: hàm mở quà còn các bước dò pet theo tên và mô tả. Cần chặn rõ và báo "Dùng trong Chân Hồn Pet".
- DB đã có dữ liệu có thể không chạy lại seed. TASK phải chỉ rõ cách đưa bản sửa vào DB đang chạy.
- Cần một test quét toàn bộ dòng thưởng loại pet, để không còn món nào trả quái 455 hoặc 496.
- Tên quái 2074 bị hỏng dấu: "Ma Nh?n", đúng là "Ma Nhãn". Sửa cùng lúc.
- Món 100011 Túi Quà Hải Vương trả pet 2347 cùng tên, không phải lỗi.

---

## 6. Gemini cần bổ sung

Mỗi mục phải có **HTML gốc lưu vào `new_features_2026/raw/`** kèm URL. Tóm tắt tìm kiếm không được tính. Đã tìm mà không có thì ghi "KHÔNG TÌM THẤY".

| # | Việc | Để làm gì |
|---|---|---|
| **B1** | Lưu hai bài VPT `4156` và `4258`. Tìm trang 4399 về Chu Ma Điện: số đợt Thống Lĩnh, ruột rương, tỉ lệ | `FIX_92` |
| **B2** | Thế Giới Số: số người, thời hạn, lượt/ngày, đường qua mê cung map 579, đội hình, thưởng | `FIX_93`. Không có thì chưa làm |
| **B3** | Thức Tỉnh: trang ghi +5% khi thất bại | Đổi hay giữ 1% |
| **B4** | Dê Con: cách ghép bốn linh kiện, nơi rơi, tỉ lệ | Chấm lại |
| **B5** | Sào Huyệt Cương Thi: luật chọn 5 trong 10 quái và vé | Trước dịp Trung Nguyên |

Ưu tiên B1, B2. Việc này không được làm chậm `FIX_87`.

---

## 7. Kiểm lại nguồn bổ sung B1–B5 (29/12/2026)

**Kết luận: đạt.** `S26`–`S41` đều đúng mã SHA-256 trong `sources.tsv`. Đã đọc nội dung chính của 14 trang `S26`–`S39`. Cả 6 điểm ở mục 3 đã được sửa.

| Mục | Kết quả | Kiểm được |
|---|---|---|
| **B1** Chu Ma Điện | Đạt | `S28` và `S29` cùng nội dung: 13:15 Thống Lĩnh đợt đầu, hạ xong 5 phút thì ra lại, 13:35 biến mất; 13:35 Ma Vương và đợt hai, hạn 25 phút. Mỗi người một rương. Trang không ghi số con và tỉ lệ |
| **B2** Thế Giới Số | Đạt | `S30` khớp báo cáo. Cửa map 579 có gợi ý trong DB, xem dưới |
| **B3** Thức Tỉnh | Đạt | Hai trang cùng câu: thất bại cộng 5%, tối đa 100%, thành công thì về 0; tổng 9 điểm |
| **B4** Dê Con | Đạt | `S33`–`S36` khớp báo cáo. Không trang nào có tỉ lệ rơi |
| **B5** Sào Huyệt | Đạt | `S37`–`S39` khớp nhau: 3 tầng, mỗi tầng 10 con, tìm đúng 5 trong 10 phút |

### Sửa thêm khi viết TASK

1. **Map 579 không phải có 30 cửa.** 30 NPC gồm **25 cửa** (2421–2441, 2447–2450), **4 quái gợi ý** (2451–2454) và Huyền Nội Lão Nhân (2445).
2. **DB có sẵn câu đố mê cung**, trong `on_service_text`. Lão Nhân nói bốn quái chỉ có một con nói thật:

| Quái | Lời |
|---|---|
| Nấm (2451) | Trong lòng có **Hy Vọng** thì sẽ nhận được **Quang Minh** |
| Bánh Mật (2452) | Cứ quẹo phải, đừng quay đầu |
| Pyocomon (2453) | Đừng tin các quái thú |
| Tiểu Hổ (2454) | Cửa ra bị giấu, phải phá cơ quan |

   Đọc theo Nấm thì đích là cửa Quang Minh (2441). Đây là suy luận của mình. Bảng Lezi gốc để trống các câu này.

3. **NPC 2420 là cửa từ map 578 sang 579.** Tên gốc `数码森林->真理之门`, nghĩa là "Rừng Số → Cổng Chân Lý". Tên Việt "Cổng Chính Nghĩa" dịch lệch.
4. **Thế Giới Số có đủ mẫu NPC cho các giai đoạn:** 2414–2419 (quái), 2442 Bánh Răng, 2443 Bảo Rương Số; vật phẩm 5976, 5977.
5. **Nhưng dữ liệu nhiệm vụ còn thiếu:** 50333 và 50335 không có dòng yêu cầu 30 món; 50333–50336 không có thưởng. Nhiệm vụ 50332 đang trả **5** Thời Không Đăng mỗi lần.
6. **Cửa Thế Giới Số trong code đang mở tự do** từ cấp 60, không cần vé hay nhóm (`instance_doors.go`). Đúng ra là cấp 151, từ 2 người, mỗi người một vé.
7. **Vua Cương Thi: 1942 là mã NPC, không phải mã quái.** Quái 1942 là Đoạt Mộng Ma Linh. Quái cần dùng là **1431**; ba tầng dùng 1405, 1406, 1430.
8. **Dê Con: chưa ai làm được nhiệm vụ ghép 3620**, vì cấp tối thiểu và tối đa đều là 200. Đồ cần đã đủ trong DB: bốn linh kiện và một Quy Nguyên Đơn (1526); thưởng pet 728. Bốn linh kiện rơi từ quái 591 nhưng tỉ lệ 0; quái này chỉ chiếm 1% lượt gặp ở map 47.
9. **Quái Chu Ma Điện 1240–1252 không có đồ rơi trong DB**, nên cả rương và đồ rơi đều phải tự đặt.
