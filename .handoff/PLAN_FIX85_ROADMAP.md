# PLAN: Lộ trình sau `FIX_85`

**Trạng thái:** **ĐÃ DUYỆT** 29/12/2026: thứ tự `FIX_88`–`FIX_94` và U1–U7.
**Người lập:** Claude (Architect). **Cập nhật:** 29/12/2026. **Nền:** `2ef7a5b9` trên `sandbox/fix85`.

| Cụm | Việc | Tình trạng |
|---|---|---|
| **`FIX_86`** | Nhiệm vụ Tết | **ĐÃ ĐÓNG** ở sandbox, `33448bb7`. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_87`** | Không Gian Đa Chiều, NPC 2351 | **ĐÃ ĐÓNG** ở sandbox, `8e1628fd` (`REVIEW_FIX87.md`). **Chưa chơi thử** trên Flash và H5 |
| **`FIX_88`** | Sửa 15 món quà trả nhầm pet; Sổ Tay 10 lượt; Thức Tỉnh cộng 5% | **ĐÃ ĐÓNG** ở sandbox, `5ee7d973` (`REVIEW_FIX88.md`). **Chưa chơi thử** trên Flash và H5 |
| **`FIX_89`** | Mật Đạo Phản Kích Chiến | **ĐÃ ĐÓNG** ở sandbox, `8f4be4ae` (`REVIEW_FIX89.md`). Đã bỏ M7. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_90`** | Tự động hoàn thành nhiều phụ bản (Flash và H5) | **ĐÃ ĐÓNG** ở sandbox, `2ef7a5b9` (`REVIEW_FIX90.md`). **Chưa chơi thử** trên Flash và H5. Phạm vi đã đổi so với bản đầu |
| **`FIX_91`** | Thi Câu Cá | Claude đã làm xong ở sandbox (`RESULT_FIX91.md`). **Chưa chơi thử** trên Flash và H5 |
| **`FIX_92`** | Chu Ma Điện | Claude đã làm xong ở sandbox (`RESULT_FIX92.md`), **chờ bạn duyệt số tự đặt**. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_93`** | Thế Giới Số | Claude đã làm xong ở sandbox (`RESULT_FIX93.md`), **chờ bạn duyệt số tự đặt**. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_94`** | Dê Con, Không Gian Ma Chiến | Claude đã làm xong ở sandbox (`RESULT_FIX94.md`), **chờ bạn duyệt số tự đặt**. Đã chạy trên server sandbox. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_95`** | Viễn Chinh Vô Ưu, trận thật | Claude đã làm xong ở sandbox (`RESULT_FIX95.md`), **chờ bạn duyệt số tự đặt**. Đã chạy trên server sandbox. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_96`** | Bang Hội Chiến | Claude đã làm xong ở sandbox (`RESULT_FIX96.md`), **chờ bạn duyệt số tự đặt**. Đã chạy trên server sandbox. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_97`** | Đoạt Bảo Kỳ Binh | Claude đã làm xong ở sandbox (`RESULT_FIX97.md`), **chờ bạn duyệt số tự đặt**. Đã chạy trên server sandbox. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_98`** | Ảo Cảnh Tầm Bảo | Claude đã làm xong ở sandbox (`RESULT_FIX98.md`), **chờ bạn duyệt số tự đặt**. Đã chạy trên server sandbox. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_99`** | Trận Chiến Achilles | Claude đã làm xong ở sandbox (`RESULT_FIX99.md`), **chờ bạn duyệt phần tự đặt**. Đã chạy trên server sandbox. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_100`** | Đấu Trường Tu La | Claude đã làm xong ở sandbox (`RESULT_FIX100.md`), **chờ bạn duyệt phần tự đặt**. Đã chạy trên server sandbox. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_101`** | Khối Ma Thuật, Cân Đá, Nông Trại | Claude đã làm xong ở sandbox (`RESULT_FIX101.md`), **chờ bạn duyệt phần tự đặt**. Đã chạy trên server sandbox. **Chưa chơi thử** trên Flash và H5 |
| **`FIX_102`** | Sào Huyệt Cương Thi | Claude đã viết `TASK_FIX102.md`, **Gemini xong lượt 1; R1, R2 xong; đã duyệt và lên sandbox, chờ chơi thử** |
| **`FIX_103`** | Thiên Sứ Hạ Phàm | Claude đã viết `TASK_FIX103.md`, **đã duyệt cả R1, đã lên sandbox, chờ chơi thử** |

**30/12/2026:** theo yêu cầu của người dùng, `FIX_85` đến `FIX_103` đã đưa về `MCG` gốc trước khi chơi thử, để thử trên server online.

Bằng chứng và phần kiểm nguồn: `REVIEW_RESEARCH_NEW_FEATURES.md`.

---

## 1. `FIX_86`: 11 nhiệm vụ Tết

### 1.1 Dữ liệu có sẵn

Tên, cấp, tiền và NPC trả của 11 nhiệm vụ khớp với bảng `tbl_045` của client gốc Lezi. Phần thưởng và vật phẩm cần lấy từ DB sandbox.

| Mã | Tên | Cấp | Cần | Thưởng |
|---|---|---|---|---|
| 1686 | Lì xì | 25–34 | Không | 500 bạc khoá |
| 1687 | Lì xì | 35–44 | Không | 700 vàng khoá |
| 1688 | Lì xì | 45–54 | Không | 1.000 vàng khoá |
| 1689 | Đại hồng bao | 55–160 | Không | 1.500 vàng khoá |
| 1691 | Đổi 2 chữ | 10–160 | Mới, Năm (1161, 1162) | Túi 1158 |
| 1692 | Đổi 3 chữ | 10–160 | Thêm Vui (1163) | Túi 1159 |
| 1693 | Đổi 4 chữ | 10–160 | Thêm Vẻ (1164) | Túi 1160 |
| 1762 | Kẹo năm mới | 25–34 | 100 Kẹo Ngưu Ngưu (1288) | 1 Đông Huyền Lệnh Kỳ (731), 30.000 EXP |
| 1763 | Kẹo năm mới | 35–44 | Như trên | 1 lệnh kỳ, 50.000 EXP |
| 1764 | Kẹo năm mới | 45–54 | Như trên | 1 lệnh kỳ, 80.000 EXP |
| 1765 | Kẹo năm mới | 55–160 | Như trên | 1 lệnh kỳ, 100.000 EXP |

EXP chỉ có trong DB của mình; bản gốc để trống.

**Quái rơi kẹo:** tên trong mô tả khớp đủ 8 loại, tất cả đang có trên map.

| Mã nhiệm vụ | Quái (mã) | Map |
|---|---|---|
| 1762 | Độc Nhãn Ốc Đảo (43), Ốc Tiểu Binh (54) | Thiên Lục Châu, Lê Dương Bắc |
| 1763 | Lão Cổ Thụ (5), Ốc Vệ Sĩ (12) | Quang Bình Nguyên, Lê Dương Đảo |
| 1764 | Mèo Kính Đen (44), Chiến Sĩ Sói (70) | Anh Vũ Cảnh, Kỵ Bình Nguyên |
| 1765 | Gấu Bùn (65), Gấu Đen Khổng Lồ (47) | Tháp Khắc Nguyên, Trầm Thụy Lâm |

**Người giao:** Sứ Giả Năm Mới (NPC 243, map 9) đang có trong game. Dùng NPC này là đề xuất của mình; dữ liệu gốc không ghi ai giao.

### 1.2 Chỗ còn thiếu

1. **Không ai giao, không ai nhận.** `start_npc = -2`. Ba NPC trả nhiệm vụ (13, 14, 721) không có trong DB.
2. **Chữ và kẹo không rơi ở đâu cả.** `data_tbl_creature_loot` không có dòng nào cho 1161–1164 và 1288.
3. **Ba túi quà giống hệt nhau.** 1158, 1159, 1160 cùng 30 dòng thưởng, cùng trọng số. Đổi 4 chữ không lợi hơn 2 chữ, trái với lời nhiệm vụ.
4. **Không có lịch mở.**
5. **Client không hiện nhiệm vụ nếu chỉ sửa DB.** Cả Flash và H5 lấy mã NPC giao và trả từ bảng riêng của client.

**Lỗ hổng nên bịt trong `FIX_86`:** theo code, lì xì không có điều kiện nào ngoài cấp, và `takeQuest`/`finishQuest` không kiểm NPC với loại nhiệm vụ này. Client bị sửa có thể nhận tới 1.500 vàng khoá mỗi ngày ngay từ bây giờ. Mình đọc code thấy vậy, chưa chạy thử.

### 1.3 Cách làm

Dùng **menu ở NPC 243**, toàn bộ xử lý ở server. Không phải vá client, loại (a), độ phức tạp `M`.

- **Menu:** Nhận lì xì, Đổi chữ (2, 3, 4), Nộp kẹo. Mỗi mục báo rõ còn thiếu gì hoặc đã nhận chưa. Giữ lối vào cửa hàng hiện có của NPC.
- **Đổi và nhận thưởng một lần:** kiểm cấp, kiểm lượt, trừ đồ, trao thưởng, ghi lượt. Lỗi giữa chừng thì trả lại đủ.
- **Đồ rơi:** chỉ rơi trong thời gian mở.
- **Lịch:** một chỗ cấu hình duy nhất, tính theo giờ Việt Nam. Hết hạn thì ngừng rơi, NPC chỉ còn đổi đồ trong thời gian gia hạn.
- **Bịt lỗ hổng:** `takeQuest` và `finishQuest` luôn từ chối 11 mã trên, cộng 1690.
- **1690 (đổi 1 chữ):** để đóng. DB không có vật phẩm cần, không có thưởng.

**Phương án khác:** vá bảng nhiệm vụ trong SWF và H5 để hiện trong sổ nhiệm vụ. Đẹp hơn nhưng phải vá cả hai client. Không cần cho dịp này.

### 1.4 Test bắt buộc

- Ngoài lịch: không rơi, không nhận, không đổi. Kiểm sát mốc mở và đóng.
- Mỗi lì xì nhận đúng số lượt đã chốt, kể cả hai yêu cầu cùng lúc và sau khi server khởi động lại.
- Lên cấp giữa event không nhận được thêm lì xì của mốc khác.
- Thiếu đồ, túi đầy, lưu lỗi: không mất đồ, không nhân đôi.
- Gọi thẳng `takeQuest`/`finishQuest` với 12 mã: bị từ chối.
- Bấm thử trên cả Flash và H5.

### 1.5 Đã chốt (theo cột đề xuất)

Các con số ở cột đề xuất là **do mình tự đặt**, vì không có nguồn trong kho local.

| # | Câu hỏi | Đề xuất |
|---|---|---|
| **T1** | Mở từ ngày nào? | **30/01/2027 đến hết 20/02/2027** (23 tháng Chạp đến Rằm tháng Giêng), thêm 3 ngày chỉ để đổi đồ |
| **T2** | Lì xì nhận mấy lần? | **Một lần mỗi nhân vật cho cả event**, theo cấp lúc nhận. Nếu mỗi ngày một lần thì 22 ngày được 33.000 vàng khoá |
| **T3** | Làm túi 3 và 4 chữ đáng hơn? | **Đổi 2 chữ được 1 túi, 3 chữ được 2 túi, 4 chữ được 4 túi**, giữ nguyên ruột túi |
| **T4** | Chữ rơi ở đâu? | **Mọi quái ngoài map**, 3% mỗi con; "Vẻ" 1%. Không rơi trong phụ bản và trận nhiệm vụ |
| **T5** | Giới hạn đổi chữ? | **5 lần mỗi ngày**, tính chung cả ba loại |
| **T6** | Kẹo rơi bao nhiêu? | **50% mỗi con** ở 8 loại quái trên, khoảng 200 quái cho 100 kẹo. Nộp 1 lần mỗi ngày |

### 1.6 Mốc thời gian

| Mốc | Việc |
|---|---|
| 28/12/2026 | Đã viết `TASK_FIX86.md` |
| 29/12/2026 | Đã đóng `FIX_86` ở sandbox |
| 16–25/01/2027 | Chơi thử trên Flash và H5, đưa về `MCG` gốc |
| 30/01/2027 | Mở |

**Xem khi chơi thử `FIX_86`:** chữ và kẹo người chơi tự chuyển sang túi thường thì menu báo thiếu, vì chỉ đếm ở túi nhiệm vụ. Chuyển lại là dùng được.

---

## 2. Các cụm từ `FIX_87`

### 2.1 Đã chốt 29/12/2026

| # | Chốt |
|---|---|
| **U1** | Thứ tự `FIX_88` đến `FIX_93`. Điều kiện chờ nguồn B2 của `FIX_93` **đã xong** |
| **U6** | Thức Tỉnh: thất bại cộng **5%**, gộp vào `FIX_88` |
| **U7** | Dê Con xếp thành **`FIX_94`**, ngay sau `FIX_93` |
| **U2** | Sổ Tay Ma Thú: **10 lượt/ngày** |
| **U3** | Chìa Khóa Long Hồn (1540): **ngừng bán và tạm khoá mở** |
| **U4** | Tự động hoàn thành phụ bản: tối đa **5 lần/ngày, đếm riêng** với quét Tinh Cung. Chốt 29/12/2026 ở Q7 của `TASK_FIX90`, thay cho bản đầu "giữ chung 5 lượt/ngày" |
| **U5** | Đấu Trường Tu La kết thúc lúc **18:00** |

### 2.2 `FIX_88`: quà trả nhầm pet

Lỗi đang ảnh hưởng người chơi nên làm trước, **không chấm điểm**. Loại (a), độ phức tạp `S`.

- **1169 Chìa Khoá Kim Ngưu** trả quái 455 thay vì pet 367. Đây là lỗi mà upstream báo cho món 1178; món 1178 của mình không bị.
- **11 món hình Chân Hồn** mở ra pet Chấn Hồn, vì nhầm tên.
- **6983 Trứng Bạch Kim** trả pet thay vì 7 loại vật phẩm trong mô tả.
- **1540 Chìa Khóa Long Hồn**: theo U3.
- **1444 Chứng Nhận Nuôi Pet Cực Phẩm** trả quái 331 thay vì pet 32. Tìm thấy thêm khi khảo sát cho TASK.
- Sửa tên quái 2074, số lượt Sổ Tay theo U2, và Thức Tỉnh theo U6.

Bản để thi công là `TASK_FIX88.md`. Nếu nộp kịp trước 16/01/2027 thì chơi thử chung.

### 2.3 Bảng điểm

Thứ tự cột: chơi lại 30%, số người 15%, nguồn 20%, ít sửa client 20%, ít rủi ro 15%.

**P1: có lịch**

| Cụm | Chơi lại | Người | Nguồn | Client | Rủi ro | **Điểm** | Loại, cỡ |
|---|---:|---:|---:|---:|---:|---:|---|
| `FIX_87` Không Gian Đa Chiều | 5 | 5 | 4 | 5 | 4 | **4,65** | (a), M |
| `FIX_89` Mật Đạo | 5 | 5 | 4 | 5 | 4 | **4,65** | (a), M |
| `FIX_90` Quét nhiều phụ bản (điểm chấm theo phạm vi cũ) | 5 | 2 | 4 | 5 | 4 | **4,20** | (a), M |
| `FIX_91` Thi Câu Cá | 3 | 5 | 4 | 5 | 3 | **3,90** | (a), M |
| `FIX_92` Chu Ma Điện | 5 | 2 | 3 | 5 | 3 | **3,85** | (a), M |
| `FIX_93` Thế Giới Số | 5 | 1 | 3 | 5 | 4 | **3,85** | (a), M |
| `FIX_94` Dê Con | 3 | 3 | 3 | 5 | 4 | **3,55** | (a), M |

**P2: cỡ L, làm sau P1**

| Cụm | Chơi lại | Người | Nguồn | Client | Rủi ro | **Điểm** | Phần nặng |
|---|---:|---:|---:|---:|---:|---:|---|
| Viễn Chinh, trận thật | 5 | 5 | 4 | 5 | 2 | **4,35** | Thay công thức bằng trận thật |
| Bang Hội Chiến | 5 | 4 | 4 | 5 | 2 | **4,20** | Ghép cặp, chiến trường |
| Đoạt Bảo Kỳ Binh | 3 | 5 | 4 | 5 | 2 | **3,75** | Hai đội, Thủ Hộ Thú |
| Ảo Cảnh Tầm Bảo | 3 | 5 | 3 | 5 | 3 | **3,70** | Quái và rương cho 20 tầng |
| Trận Chiến Achilles | 3 | 5 | 3 | 5 | 2 | **3,55** | Đấu 1v1 và Gai |
| Đấu Trường Tu La | 3 | 3 | 3 | 5 | 2 | **3,25** | Ba đường, trụ, lính |

**P3: theo mùa hoặc bổ sung**

| Cụm | Chơi lại | Người | Nguồn | Client | Rủi ro | **Điểm** | Ghi chú |
|---|---:|---:|---:|---:|---:|---:|---|
| Khối Ma Thuật, Cân Đá, Nông Trại | 5 | 5 | 3 | 5 | 3 | **4,30** | Đủ luật chơi, thiếu cách tính điểm và thưởng |
| Sào Huyệt Cương Thi | 5 | 5 | 3 | 5 | 3 | **4,30** | Đủ luật chơi. Trung Nguyên 2027 vào khoảng 16/08, nên viết TASK trong tháng 6 |
| Thiên Sứ Hạ Phàm | 5 | 5 | 2 | 5 | 3 | **4,10** | Có 92 nhiệm vụ, thiếu tỉ lệ gặp |
| Nhiệm vụ bang 11-1 | 5 | 5 | 2 | 5 | 3 | **4,10** | Có 302 nhiệm vụ, thiếu luật giao |
| Tu hành gia tộc | 5 | 3 | 1 | 5 | 3 | **3,60** | Không có luật |
| Công Viên Trên Không | – | – | – | – | – | – | Không có nguồn, không chấm |

**P2, loại (c): bị chặn theo `N4`**

| Cụm | Chơi lại | Người | Nguồn | Client | Rủi ro | **Điểm** |
|---|---:|---:|---:|---:|---:|---:|
| Đào Kim Ma Lực | 5 | 5 | 3 | 1 | 1 | **3,20** |
| Thú Vương Tranh Bá | 5 | 2 | 4 | 1 | 2 | **3,10** |
| Boss Thần Thoại | 3 | 2 | 1 | 1 | 3 | **2,05** |
| Pet Thần Thú mới | 1 | 2 | 1 | 1 | 3 | **1,45** |

Khóa trang bị, Đoán Số và GHDS cũng là loại (c), cùng bị chặn, chưa chấm. Upstream không có mã nguồn hay công cụ build cho H5 và Flash, nên `N4` giữ nguyên: **không lên lịch mục nào trước khi thử vá client** ở mục 1.5 của plan nghiên cứu.

**Chấm lại 29/12/2026 sau khi có nguồn B1–B5** (chỉ đổi cột nguồn):
- **Thế Giới Số** nguồn 2 → 3: có luật và câu đố mê cung, thiếu số.
- **Dê Con** nguồn 1 → 3: có luật ghép và hai lối vào, thiếu tỉ lệ rơi. Điểm từ 3,15 lên 3,55, qua mốc P1. Thứ tự đã duyệt giữ nguyên, nên đứng cuối là `FIX_94`.
- **Sào Huyệt** nguồn 2 → 3. Vẫn ở P3 vì theo mùa.
- **Chu Ma Điện** giữ 3: rõ mốc giờ nhưng vẫn thiếu số.

**Khác bản xếp tạm:**
- **Thi Câu Cá** từ P3 lên P1: nguồn đủ luật, loại (a), cỡ M, mở hằng tuần quanh năm.
- **Ảo Cảnh** từ P1 xuống P2: cỡ L, gần như phải tự đặt quái và rương cho cả 20 tầng.
- **Mật Đạo** vào P1: tìm được luật gốc và DB đã có map.
- **Quét nhiều phụ bản:** nhận định cũ "chỉ Flash" là sai. Cả hai client đã có bảng hàng đợi 8 phụ bản, nên chỉ cần sửa server.

### 2.4 Tóm tắt từng cụm mới

| Cụm | Đã có | Phải làm | Phải tự đặt |
|---|---|---|---|
| **`FIX_89`** Mật Đạo | Ba map 140104–140106, quái 448–452, NPC 61, 300, 1119, nhiệm vụ 1850 | Cửa vào 20 vàng, giờ 21–22h, ở tối đa 1 giờ, quái theo cấp, EXP 200%. Sách 128 và 2137 đang đưa thẳng vào map, chuyển sang tạo phiên có giờ | Số lượt mỗi ngày, thời gian ở lại của hai loại Sách (M1–M5 trong TASK). Tỉ lệ rơi sách đã có trong DB |
| **`FIX_90`** Quét | Bảng hàng đợi 8 phụ bản trên Flash và H5, các lệnh `autoTask*` ở server | Sửa thời gian, thứ tự hàng đợi, chạy khi offline, điều kiện, vé, thưởng. Không làm `autoTaskSweepSure`: Flash không bao giờ gọi tới | Q1–Q9 trong TASK |
| **`FIX_91`** Câu Cá | NPC 1572, 1595, map 102 | Chủ nhật 14–15h, mồi, điểm, đổi cá, bảng hạng, nhận bù 7 ngày | Số thiếu sẽ liệt kê trong TASK |
| **`FIX_92`** Chu Ma Điện | Map 2005, NPC 1776, 1778, quái 1240–1252 | Đủ các mốc 13:00–14:00, 5 đội, Thống Lĩnh từng đợt, Ma Vương, rương | Số Thống Lĩnh mỗi đợt, sức mạnh quái, ruột và tỉ lệ rương. Nhóm quái đã có trong tên 1240–1252 |
| **`FIX_93`** Thế Giới Số | Map 578–580, 25 cửa và 4 quái gợi ý, mẫu quái, nhiệm vụ 50332–50336, vé 5973 | Cấp 151, từ 2 người, 180 phút, 1 lần mỗi 24 giờ; bốn giai đoạn. Thay cửa hiện đang mở tự do từ cấp 60 | Cửa nào dẫn tới đâu, dựa trên câu đố có sẵn; độ khó; đội hình; thưởng |
| **`FIX_94`** Dê Con | Map 47 có quái và đồ rơi, NPC 242, 1094, 377, nhiệm vụ 3620, pet 728 | Hai lối vào, phiên 1 giờ, Buff Khuyết Dưỡng, mở nhiệm vụ ghép | Tỉ lệ rơi bốn linh kiện (đang là 0), cấp nhận nhiệm vụ |

### 2.5 Hệ thống đã có code

- **Thức Tỉnh:** đổi mức cộng khi thất bại từ 1% sang 5% trong `FIX_88` (U6). Điểm đã đúng.
- **Đấu Trường Pet:** khớp VPT, không sửa.
- **Sổ Tay Ma Thú:** theo U2.

### `FIX_87`: Không Gian Đa Chiều

**ĐÃ ĐÓNG** 29/12/2026 tại `8e1628fd`. Phần dưới là khảo sát trước khi làm. Khảo sát 29/12/2026: đọc code, DB cục bộ và bài VPT `4219` đã lưu. Chưa chạy thử trong game.

**Luật có nguồn:** cấp 50 trở lên, phiên 60 phút, hai tầng (VPT `4219`). Nhận Sách Không Gian Đa Chiều từ Reck, đưa cho Lão Ông Điêu Linh để vào, qua Vết Nứt Không Gian để xuống tầng 2.

| Cần | Trong DB |
|---|---|
| Nhiệm vụ nhận vé | 5001, mỗi ngày một lần, cấp 50–160, phí 50.000 bạc, thưởng 1 Sách (2352) hạn 1 ngày |
| NPC | Reck 1166 và Lão Ông 1172 ở map 55; Vết Nứt 2199, 2201 ở map 516; 2200 ở map 577 |
| Quái | Tầng 1: 4 loại cấp 50. Tầng 2: 4 loại cấp 97–100, và Quái Vật Thần Bí cấp 102 (1%) |
| Đồ rơi | Cả 9 loại quái có bảng rơi và tỉ lệ |

**Lỗi đang có:** theo code, người chơi trả 50.000 bạc để nhận Sách nhưng không có chỗ nào dùng nó. Lão Ông và các Vết Nứt chưa được nối.

**Việc phải làm:** khai báo một phó bản trong khung `dungeonrun` có sẵn, nối Lão Ông và ba Vết Nứt, và cho gặp Quái Vật Thần Bí. Vé thưởng từ nhiệm vụ vào túi thường, đúng chỗ khung đang tìm. Nên nhận cả vé người chơi đã tự chuyển sang túi nhiệm vụ. Chỉ sửa server. Độ phức tạp `M`.

**Điểm: 4,65, nhóm P1.** Chơi lại 5, người hưởng lợi 5, nguồn 4, client 5, rủi ro 4.

| # | Điểm | Đã chốt |
|---|---|---|
| **S1** | Đi nhóm thì vé tính sao? | Mỗi người một vé, như các phó bản khác |
| **S2** | Quái Vật Thần Bí | Cho gặp với tỉ lệ 1% theo DB. Hiện code bỏ mọi quái có cờ boss khỏi trận ngẫu nhiên |
| **S3** | Tầng 1 đòi thú cưỡi hoặc vật phẩm bay | Chỉ nhắc trong lời thoại, chưa chặn. Chưa thấy server kiểm việc bay ở đâu |
| **S4** | Phí và tỉ lệ rơi | Giữ số trong DB |

**Chưa rõ:** hình map 516 và 577 trên H5. Đường dẫn `assets/map/<id>.jpg` trả 404, nhưng map 500 của Kho Báu Đại Mạc cũng vậy, nên chưa kết luận được. Xem khi chơi thử.

**Làm kèm:** NPC Sứ Giả Bí Cảnh (2351), mục "Vào thám hiểm" mở bảng có sẵn trên H5. Flash không có hàm nhận lệnh mở bảng từ server, nên chỉ hiện lời chỉ dẫn bấm icon. Hai mục nhận thưởng xếp hạng giữ nguyên, vì chưa có nguồn phần thưởng.

### Việc đã ghi nhận: đợt đấu giá sau

Làm chung một cụm, chưa xếp lịch:
- **F1** trong `REVIEW_FIX85_R1.md`: mua ngay trùng lúc bộ quét hết giờ khi mất kết nối DB. Thêm `latest.CurrentBid == a.BuyoutPrice` trong `settle.go` và một test.
- Chờ một nhịp trước lần đọc lại đầu tiên; bổ sung các test ghi ở mục 3 của file đó.
- Rao bán pet.
- Đổi vật phẩm lấy vật phẩm (`auctionExchange`, hiện bị từ chối theo D10).

---

## 3. Việc tiếp theo

1. `FIX_87` và `FIX_88` đã đóng 29/12/2026.
2. Trứng Bạch Kim giá 1 vàng: người dùng chốt **giữ nguyên** trong giai đoạn test (29/12/2026). Sách Mật Đạo 4 Giờ (2137, 1 vàng) cũng giữ nguyên. Rà lại giá cả hai món trước khi mở chính thức.
3. `TASK_FIX89.md` (Mật Đạo) đã thi công và PASS 29/12/2026. Hai test bổ sung đã xong, đóng ở `8f4be4ae`. Người dùng đã chốt bỏ M7.
4. Nguồn B1–B5 **đã xong**, kết quả ở mục 7 của `REVIEW_RESEARCH_NEW_FEATURES.md`. Với `FIX_92` và `FIX_93`, Claude ghi rõ số nào tự đặt trong TASK để bạn duyệt trước khi thi công.

   **Cổng sandbox:** Postgres 55432, Studio 55433, vì Windows giữ dải chứa 54322 và 54323. Khi đưa về `MCG` gốc thì **bỏ qua** commit `1b0bd019` và `f077e6e8` (đổi `shadow_port` thành 55420 trong `supabase/config.toml`).
5. **Bạn, 16–25/01/2027, bắt buộc trước khi đưa về bản gốc:** chơi thử chung `FIX_85` đến `FIX_90` trên Flash và H5, gồm cả hình nền H5 của map 516 và 577. Danh sách: mục 3 của `REVIEW_FIX86_R1.md`, mục 5 của `TASK_FIX87.md`, `TASK_FIX88.md` và `TASK_FIX89.md`, mục 10 của `TASK_FIX90.md`. Cụm nào chưa xong đúng hạn thì `FIX_86` vẫn đi trước, vì event mở 30/01/2027.
6. **Claude:** viết TASK cho `FIX_91` trở đi, mỗi cụm một file.
