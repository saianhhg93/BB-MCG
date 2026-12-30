# PLAN `FIX_80` → `FIX_84`: phó bản thường, Chìm Đắm, Tinh Cung, Ảo Ma Tháp, Mê Trận, nhiệm vụ gia tộc

**Trạng thái:** **ĐÃ DUYỆT** (27/12/2026): người dùng đồng ý cả M1–M33 theo đề xuất. `FIX_79` đã PASS tại `0424776b`. `FIX_84` đã PASS tại `007c1a34`. `FIX_80A` đã PASS tại `9406ce5b`. `TASK_FIX80B.md` đã duyệt cùng M36–M39 và T1–T8; M37 và M39 sửa M7, M38 sửa M9 cho ba phó bản của `FIX_80B`. Các TASK còn lại viết lần lượt theo M33.
**Từ `FIX_80B` trở đi:** `PLAN_CLAUDE_FIX80B_TO_83.md` thay file này nếu hai bên khác nhau.
**Người lập:** Claude (Architect). **Người thi công:** Gemini. **Ngày:** 27/12/2026. **Nền khảo sát:** `9caad3ab` (cuối `FIX_78`, đã PASS).
**Bổ sung cho:** `PLAN_DUNGEONS_AND_QUESTS.md`. Quyết định D1–D9 của file đó vẫn giữ nguyên.
**Cách làm:** chỉ đọc code, client Flash và H5, hướng dẫn VPT, và DB cục bộ ở chế độ chỉ đọc. **Chưa chơi thử trong game**, chưa chạy test hay build. Hiện tượng trên màn hình là suy ra từ code.

**Đường dẫn rút gọn:** `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.
**Nhãn nguồn:** **[DB]** bảng `data.*`. **[VPT]** hướng dẫn đã lưu ở `temp/cn_research/web_data/vpt_guides`. **[Client]** chữ hoặc code Flash/H5. **[Tự đặt]** số do mình đề xuất, không có nguồn.

## 0. Tóm tắt

1. **Phần lớn kịch bản có nguồn thật.** Nhiều NPC mà PLAN cũ ghi "không có" vẫn nằm ở các map mẫu 100, 200, 0, kèm script gốc trong cột `data_tbl_npc.script_off`. Server Go chưa dùng cột này.
2. **Thiếu nền quan trọng nhất là phiên riêng.** Server chỉ phân cảnh theo (kênh, map), nên hai nhóm vào cùng phó bản sẽ thấy nhau. Mọi phó bản ở `FIX_80`, `FIX_81` và `FIX_82` đều cần phần này trước.
3. **Kho Báu Đại Mạc chưa đi hết chuỗi nhiệm vụ được**, khác với PLAN cũ. Rương 195 đưa nhầm Dược Thủy Tân Thủ thay vì Mảnh Vỡ Chìa Khóa, nên nhiệm vụ 1462 kẹt.
4. **Mọi nhiệm vụ phó bản đang trả 0 EXP, 0 bạc** trong DB. Cần chốt thưởng (M5, M6).
5. **Chìm Đắm có thiết kế đầy đủ trong H5 và DB**, nhưng lộ trình trong server sai: đúng ra là 4 ải ngẫu nhiên trong 24 tầng, ải 5 luôn là Hải Vương.
6. **Nhiệm vụ gia tộc có 6 Đạo Sư, mỗi gia tộc một người.** NPC 489 chỉ là của Thiên Khung.
7. **`FIX_84` nên chạy ngay sau `FIX_79`**, trước `FIX_80`. Không nên chạy song song trong cùng thư mục (mục 6).
8. Đề xuất tách `FIX_80` thành 2 đợt và `FIX_82` thành 3 đợt. Có **33 điểm cần chốt** ở mục 7.

## 1. Đính chính PLAN cũ

| PLAN cũ ghi | Thực tế | Ảnh hưởng |
|---|---|---|
| Lang Huyệt, Liệt Diễm, Quỷ Hút Máu thiếu NPC và phải tự dựng | NPC mẫu 1041–1072, 1561–1584, 1732–1745 có script gốc. Phần lớn **không có đội hình** trong `data_tbl_npc_creature` | Dựng theo script, chỉ tự đặt chỉ số và số quái phụ |
| Kho Báu đủ boss, nhiệm vụ có mục tiêu thật, đi hết được | Đi hết map được, nhưng 1462 cần vật phẩm 295 mà không nguồn nào cho | Sửa rương 195 |
| Chìm Đắm cần thêm quái cho 25 map | NPC 2650–2694 và quái 2340–2366 có sẵn, kèm đội hình | Nối luật, không phải tạo quái |
| Lộ trình Chìm Đắm `[1,6,13,21,25]` | [Client] 4 ải ngẫu nhiên từ 24 tầng, ải 5 cố định | Phải đổi cách lưu lượt chơi |
| Nhiệm vụ gia tộc ở NPC 489 | 6 Đạo Sư: 310 Bàn Địa, 311 Linh Vũ, 312 Liêu Vân, 427 Huyền Lâm, 489 Thiên Khung, 639 Lưu Hỏa | Xử lý theo loại NPC 11 |
| 18 nhiệm vụ hằng ngày thiếu NPC trả | 11 nhiệm vụ Tết không có NPC giao. 7 nhiệm vụ Hành Lang Thuận Phong đòi cấp từ 500 đến 200 nên không ai nhận được | Không gây lỗi cho người chơi |

## 2. Nền chung

### 2.1 Dùng lại từ `FIX_79`

`FIX_79` đã xong và PASS tại `0424776b`. Bảng dưới lập khi `FIX_79` còn đang làm, nên TASK sau phải đối chiếu lại tên hàm với code ở `0424776b`.

- `app/stagerun`: bộ nhận kết quả trận theo `StageKey`, hàng quà chờ, phát quà trọn gói (`GrantAtomic`), khoá theo nhân vật, bảng đội hình và chỉ số theo quái mẫu.
- `combat.StartStageBattle` và `BossContext{StageKey, StageFloor, Source:"stage"}`.
- Nguyên tắc giữ nguyên: **thắng trận mới ghi tiến độ**; trong lúc kết thúc trận chỉ ghi tiến độ và quà chờ; phát quà sau khi trận chiếu xong.

### 2.2 Phiên phó bản (mới, làm ở `FIX_80A`)

**Lưu ở đâu:** hai bảng mới. Tiến độ thuộc về cả nhóm, nên không hợp với kiểu lưu riêng từng nhân vật của `FIX_79`.

| Bảng | Cột chính |
|---|---|
| `player.instance_runs` | mã phiên, loại phó bản, trưởng nhóm, kênh, độ khó, giờ bắt đầu, `end_at`, trạng thái, `progress` (jsonb) |
| `player.instance_run_members` | mã phiên, nhân vật, trạng thái (trong, đã rời, xong), đã nhận thưởng chưa |

Migration tạo bằng `supabase db diff`. Truy vấn dài đi qua function theo quy định của repo.

**Tách cảnh:** mỗi kết nối mang mã phiên. `SceneManager` chỉ cho hai người thấy nhau khi cùng kênh, cùng map **và cùng mã phiên**; ngoài phó bản mã phiên là 0.
- Lọc ngay trong `SceneManager`, vì có khoảng 96 dòng gọi tới nó và sửa từng chỗ dễ sót.
- Lời gọi không có người gửi (`excludeConnID = 0`) phải dùng hàm phát theo phiên riêng.
- Chat gần và danh sách người xung quanh cũng phải theo phiên.

**Vào phó bản:**
1. Chỉ trưởng nhóm bấm được. Đi một mình cũng được (D4), số người tối thiểu là hằng số.
2. Kiểm **từng người** trước khi thay đổi gì: online, cùng kênh, không trong trận, đủ cấp, có vé (D3).
3. Thiếu một người thì cả nhóm không vào, thông báo nêu tên và lý do.
4. Trừ vé, tạo phiên rồi mới dịch chuyển. Lỗi giữa chừng thì trả lại vé.

**Trong phó bản:**
- `SceneChange` kiểm thêm: người chơi có phiên này không, tầng sau đã mở chưa. Hiện chỉ kiểm cổng thuộc map đang đứng.
- `FollowLeaderToMap` chỉ kéo thành viên **cùng phiên**. Hiện nó kéo mọi thành viên online, từ bất kỳ map nào, không kiểm gì.
- Đồng hồ theo `end_at` trong DB, dùng bộ hẹn 30 giây sẵn có. Đang đánh khi hết giờ thì đợi hết trận mới đưa ra.
- Khởi động lại server: phiên còn hạn vẫn chơi tiếp.

**Rời phó bản:**

| Cách rời | Xử lý | Nguồn |
|---|---|---|
| NPC thoát, phù, bay hoặc cách dịch chuyển khác | Cho ra, đánh dấu đã rời, **không vào lại phiên cũ** | [VPT] |
| Hết giờ | Đưa về Đông Huyền Thành (map 9) | [VPT] |
| Đổi kênh | Đưa ra, tính là đã rời | [VPT], [Client] |
| Mất mạng, đăng nhập lại cùng kênh | Về đúng chỗ, chơi tiếp | [VPT], [Client] |
| Chết, chọn hồi sinh | Hồi sinh ở đầu tầng đang đứng, không ra ngoài | [Tự đặt] |

- Có khoảng 17 file tự đổi map. Vì vậy **bắt tại một chỗ chung** khi kết nối đổi map, thay vì sửa từng đường.
- Phù không đưa thẳng **vào** phó bản được: `isTeleportableMap` đòi `t > 0`, còn các map phó bản mình kiểm (69, 500, 505, 510, 515, 517, 520, 582, 586, 621, 625, 2003, 2004, 2007) đều `-1`.
- Map 520 và 584, 585 cho phép bay trong DB. Bay trong map không sao; bay sang map khác tính là rời.

**Trưởng nhóm rời:** hướng dẫn trong game ghi nhiệm vụ không làm tiếp được. Đề xuất nhẹ hơn: quyền mở cổng chuyển cho người còn lại vào nhóm sớm nhất (M3).

## 3. `FIX_80`: khung phiên và 4 phó bản đầu

**Tách:** `FIX_80A` = mục 2.2, áp dụng cho Kho Báu. `FIX_80B` = Lục Tiên, Mê Huyễn, Di Tích. Kho Báu có đủ cổng, boss và đội hình nên hợp để thử khung.

### 3.1 Kho Báu Đại Mạc (500–504)

**Hiện trạng**
- Không cổng nào kiểm nhiệm vụ.
- Rương 195 (`h/npc/gathering.go`) đọc cột `sub_type = 2` thành mã vật phẩm 2. Nó còn đòi găng tay và 30 MP như điểm khai thác.
- Cổng nguyên tố tầng 3 đi theo cặp (1427–1442), nhưng `app/scene/teleport_fallback.go` đưa tất cả về cùng một điểm.
- Cả 11 Bồi Táng Phẩm (NPC 898–908) gọi quái 204 **cấp 150** trong phó bản cấp 60.
- Boss 684–689 không có dòng nào trong bảng rơi đồ.

**Sửa**

| Cổng | Mở khi trưởng nhóm đã |
|---|---|
| 1418 → tầng 2 | Trả 1457 (hạ hai boss tầng 1) |
| 1420 → tầng 3 | Trả 1459 (hạ Xác Ướp Hồi Sinh) |
| 1422 → tầng 4 | Trả 5418 (hạ Hướng Dẫn Vong Hồn) |
| 1425 → tầng 5 | Trả 1462 (ghép chìa khóa) |

- Cổng ngược về tầng dưới luôn mở. Cổng giả 1423 và 1779 về tầng 1. Mỗi cổng nguyên tố đưa tới cổng cùng cặp.
- Rương 195: người đang làm 1462 nhận 1 Mảnh Vỡ Chìa Khóa (295), không cần găng, mỗi phiên một lần.
- Bồi Táng Phẩm về cấp 60 (M8).
- Pharaoh rơi theo M7.

**Test:** chưa trả 1457 thì không lên tầng 2, kể cả khi client tự gửi mã cổng. Hai nhóm vào cùng lúc không thấy nhau. Làm trọn 1457 → 1463.

### 3.2 Lục Tiên Cảnh (505–509)

**Hiện trạng:** server chưa xử lý các NPC cổng, nên kẹt ở tầng 1. Hoa 1977 và Khoáng Thạch 1998 chỉ có trong hộp 1313 và 4846, không có nguồn trong phó bản, nên 3820 và 3818 kẹt. Khóm Hoa 976 đọc nhầm `sub_type = 3`, sẽ đưa Xuất Vân Hồi Phù thay vì Cỏ Bốn Lá (1985).

| NPC cổng | Xử lý |
|---|---|
| 968 | Tầng 1 → 2 khi xong 3813 |
| 970, 972, 994, 995, 1038 | Tầng 2 → 3. Mỗi phiên bốc **một** cổng đúng; cổng sai đưa về đầu tầng 2 |
| 1039 | Tầng 3 → 4 khi xong 3816 |
| 819 | Tầng 4 → 5 khi xong 3817 |

- Khảo Quan (973, 996, 997, 1002, 1003): trả lời đúng nhận Vỏ Sò 1984 [VPT]. Câu hỏi lấy từ `data_tbl_answer` (3.627 dòng), **server chấm**.
- Khóm Hoa 976: nhận 1985 [VPT], không cần găng.
- Thủ Lĩnh Phù Thủy: 984 là thật. 993, 999, 1000, 1001 là giả, đưa về tầng ngẫu nhiên ở trên [VPT].
- 1998 và 1977: xem M9.

**Test:** đi hết 5 tầng. Đủ 5 hoa thì trả được 3820 rồi 3821. Cổng đúng khác nhau giữa các phiên.

### 3.3 Mê Huyễn Động (2003, 2004)

**Hiện trạng:** đội hình đủ ở 1619, 1621, 1622, 1624. Tiến độ chỉ nằm trong RAM (`app/instancerun`). Cự Ma không có thưởng cuối.

**Sửa:** chuyển tiến độ sang phiên. Giữ thứ tự 1619 → 1620; 1621 và 1622 → 1624 → cổng ra 1626. Thưởng Cự Ma theo M7. Script gốc biến cả nhóm thành ma trong 180 giây sau khi thắng 1619; phần này để sau, không ảnh hưởng luật chơi.

VPT có 3 mức Dễ, Thường, Khó, nhưng DB chỉ có một đội hình. Đề xuất chỉ mở mức Thường.

**Test:** thắng 1621, khởi động lại server, vào lại vẫn chỉ còn phải hạ 1622.

### 3.4 Thám Hiểm Di Tích (582–588)

**Hiện trạng:** cửa 2513 đặt `TicketID = 0`, trong khi nhiệm vụ 50378 đã phát 5 vé 6104. Cấp tối thiểu lệch: server 60, nhiệm vụ 50. Rương và Vệ Sĩ chưa làm gì, Vệ Sĩ không có đội hình.

**Sửa**
- Lấy 1 vé 6104 mỗi người. Cấp theo M10.
- Vệ Sĩ 2501–2505 giữ cổng 583–587. Script gốc: thắng một con thì hiện con khác ngẫu nhiên; đề xuất hạ đủ số con ở M11 thì mở cổng.
- Hộ Vệ Hành Lang 2511: 30% cho mỗi người một món ngẫu nhiên 6105–6114 [DB script].
- Rương 2488–2491, 2497, 2506, 2510: mỗi người mở một lần mỗi phiên, quà theo M7.
- Giữ 5 bia nguyên tố, hai Tháp và boss 2508, 2509.

**Test:** không có vé thì không vào. Chưa hạ Vệ Sĩ thì cổng không mở. Mở rương hai lần chỉ nhận một lần.

## 4. `FIX_81`: ba phó bản có kịch bản

Dùng lại phiên của `FIX_80A`. **NPC mẫu không đưa sang map thật bằng cách sửa DB**; server tạo chúng theo phiên và chỉ gửi cho người trong phiên, vì chúng hiện, biến mất và di chuyển theo tiến độ.

**Phải thử sớm:** client có hiện được NPC do server gửi thêm hay không. Nếu không, phương án dự phòng là đặt NPC cố định trên map bằng seed và chỉ đổi phản hồi khi bấm.

### 4.1 Trở Về Lang Huyệt (510–514)

| Tầng | Nhiệm vụ | Mục tiêu | Mở tầng sau |
|---|---|---|---|
| 1 | 3986–3989 (Sơn Dân 1056) | 20 hạt giống từ Cây 1048, 15 Bát Vị Kê 1041, 30 Nấm Dại 1042, hạ bốn Cận Vệ 1052–1055 | Cổng 1067/1070 |
| 2 | 3990, 3991 (952) | Hạ 5 trụ phong ấn 1058–1062, hạ Sói Phù Thủy thật 1063 | Cổng 921, 1043, 1044 |
| 3 | (1040) | Lùa 25 Dê Sói 718 | Cổng 1071 |
| 4–5 | 3992 (Sơn Thần 1072) | Tìm Sói Yêu Quái thật 1065 và hạ 2 lần | Rương 1068 |

- Số 20, 15, 30, 25 có ở VPT; 20 và 15 còn có trong mô tả nhiệm vụ. Sói giả 1064 sinh thêm tối đa 9 con, giả 1066 biến mất [DB script].
- **Trụ phong ấn:** script gốc đòi số trụ cùng gục theo số người trong nhóm. Đi một mình không làm được, nên đề xuất M13.

### 4.2 Liệt Diễm Thâm Uyên (517–520)

| Tầng | Nhiệm vụ | Mục tiêu |
|---|---|---|
| 1 | 5185 | 30 Pha Lê (2825), rơi từ quái 954, 955 hoặc nhặt ở 1561; hạ 10 Lính Hộ Vệ 1562 |
| 2 | 5186 | Hạ 12 Lính Tuần Tra 1565, rồi Carl 1566 xuất hiện |
| 3 | 5187 | Hạ 9 Cuồng Ma 1569, rồi Mamun 1578 xuất hiện ở (2000, 1250) |
| 4 | 5188 | Hạ Phù Thủy 1582, rồi Abate 1581. Ra bằng 1584 |

Cổng 1563, 1567, 1579 mở sau mỗi tầng. Số 30 và 12 theo VPT; 9 và 10 theo script. Quái: 957–966 [DB].

### 4.3 Quỷ Hút Máu (69)

Thứ tự theo script, toạ độ có sẵn:
1. 1732–1735, bốn Tiểu Binh.
2. 1736 Tướng Quân, cần tắt ấn 1738 bằng vật phẩm 3440.
3. 1737 Quân Sư, cần tắt ấn 1739 bằng 3441.
4. 1740 Đại Vương.
5. 1741 Quân Đoàn, rồi cổng 1743, rương 1744, lối ra 1745.

Quái 1185–1192. Mục tiêu 5448–5452 đếm theo từng boss. Map đang có 21 dòng quái thường (992–996); giữ lại. **Ba độ khó** hiện chạy cùng một đường code; đề xuất M14.

**Test chung `FIX_81`:** đi trọn từng phó bản. Không trả được nhiệm vụ khi chưa làm. Đi một mình vẫn xong được. Hai phiên không dùng chung bộ đếm.

## 5. `FIX_82` và `FIX_83`

### 5.1 Thành Phố Chìm Đắm (621–645), chỉ có ở H5

**Luật [Client]:** 5 ải trong 120 phút. Cả đội dùng chung mạng, thua một trận mất 1, hết mạng thì bị đưa ra. Vào ải 1 là dùng lượt tuần. Đậu nhận ở rương cuối ải: 20, 30, 50, 100, 200; không mất mạng nào thì thêm 100. Lời nguyền tuần: giới hạn hiệp −2; còn 4 mạng; quái +20% công; quái +25% máu.

**Sai trong server (`app/sunken/service.go`)**

| Chỗ | Hiện tại | Sửa |
|---|---|---|
| Lộ trình | Cố định `[1,6,13,21,25]` | Bốc 4 tầng, lưu theo phiên |
| Lượt tuần | Chỉ trừ của trưởng nhóm | Kiểm và trừ từng người |
| Sau trận | Không gửi gì | Gửi `onSunkenState`, `onSunkenResult` cho cả đội |
| Đậu | Không trả theo ải | Trả khi mở rương 2669, mỗi người một lần mỗi ải |
| Hết giờ, rời | Chỉ xử lý trưởng nhóm | Cả đội |
| Quà top | Nhận ngay trong tuần, luôn 1 món và 100 đậu | Chỉ nhận cho **tuần trước**: hạng 1 = 3, hạng 2–5 = 2, hạng 6–20 = 1 Túi 4753 |
| Đổi tuần | 0 giờ thứ Hai | [Client] ghi 10:00 thứ Năm (M17) |
| Lượt đang chơi | RAM | Phiên trong DB |

**Tách ba đợt**
- **`FIX_82A`:** toàn bộ bảng trên và boss cuối. Bốc 4 ải từ 8 tầng chủ yếu cần đánh: 2, 4, 6, 9, 14, 15, 23, 24.
- **`FIX_82B`:** 16 tầng còn lại, mỗi tầng có cơ chế riêng (rương chìa khóa, đố, đền ngọc, mực và xúc tu, vò gió, triều nước...).
- **`FIX_82C`:** Tinh Cung.

Lý do tách: 82A đã cho người chơi đi trọn một lượt và nhận đúng thưởng, không phải chờ đủ 24 cơ chế. Hai việc cần thêm vào combat: **giới hạn hiệp theo trận** (hiện cố định 30) và **máu boss giữ lại giữa các trận**.

**Test:** thành viên đã dùng lượt thì cả đội không vào. Thua hết mạng thì mọi người bị đưa ra. Quà top không nhận được cho tuần hiện tại, và chỉ nhận một lần.

### 5.2 Thập Nhị Tinh Cung (`FIX_82C`)

**Hiện trạng (`h/starinstance/click.go`):** 12 cung dùng chung hình `2001`. Chỉ trưởng nhóm nhận `updateWarMapStatus` và `onBattleStart`. Không trả Tinh Toái.

**Sửa**
- Mọi thành viên phải đủ cấp 80 và còn lượt [VPT]; trừ lượt và báo trận cho từng người.
- Trả Tinh Toái của cung: vật phẩm 3316–3327, theo thứ tự cung 1–12. Số lượng ở M20.
- NPC 1700 gửi `openStarInsMap`; H5 đã nghe tên này. Ở Flash mình không tìm thấy nơi nhận, nên phải thử.
- Hình quái: DB không có quái riêng cho 12 cung (M21).

### 5.3 Ảo Ma Tháp (515) — `FIX_83A`

**Hiện trạng:** chỉ có phòng tu luyện. Khiêu chiến bị khoá từ `FIX_66`. Hàm đặt lại 999 vàng đã viết, đang tắt bằng `HMTResetOpen()`.

**Sửa**
- Mở lại ba menu `hmt_*`, bật đặt lại, và gửi lại số vàng cho client sau khi trừ (hiện thiếu).
- Vào tháp: cấp 60, đi một mình, vé 2246, 200.000 bạc và chiến tích = cấp × 2, 180 phút [VPT].
- Mỗi tầng một Ma Ảnh, xoay vòng 763 → 768, tối đa 400 tầng [Client]. Tầng cao nhất lưu vĩnh viễn và không mất khi đặt lại; đặt lại chỉ đưa tầng đang đánh về 1.
- Cột mốc 252 mở sau khi đã qua 252.
- Bảng hạng tuần theo tầng cao nhất đạt **trong tuần**, đổi lúc 0 giờ thứ Hai [Client].
- Nhiệm vụ vé 4702 đang đòi đúng cấp 200 (M24).
- Chế độ Khiêu Chiến (số tầng yêu cầu = cấp − 50, EXP gấp đôi) có trong VPT; làm cùng đợt vì chỉ thêm một điều kiện.

**Phụ thuộc:** chỉ cần `FIX_79`. Đi một mình nên không cần nhóm, nhưng vẫn cần tách cảnh ở 2.2 để hai người không thấy nhau.

### 5.4 Mê Trận (2007) — `FIX_83B`

**Hiện trạng (`app/maze/service.go`, `h/maze/handler.go`):** đi thẳng từng ô. Loại ô được tính rồi **bỏ đi**. Ô nào cũng trả 10.000 EXP và 5.000 bạc khoá. Hoạt động ngày số 36 ghi khi vào thay vì khi xong. Client gọi `mazeRecover` nhưng server chưa có.

**14 loại ô** (trọng số [DB], tác dụng [DB] và [Client])

| # | Ô | Trọng số | Tác dụng |
|---|---|---|---|
| 1 | Tâm Khiêu Ma Pháp | 50 | Chuyển ngẫu nhiên 1–2 ô |
| 2 | Không Gian Mộng Ảo | 50 | Về ô đầu **hoặc** ô cuối |
| 3 | Giảm Hành Động | 50 | Trừ 1–3 bước |
| 4 | Tăng Hành Động | 50 | Cộng 1–3 bước |
| 5 | Tuyền Thủy Sinh Mệnh | 40 | Hồi 20% HP người và pet |
| 6 | Cạm Bẫy Chí Mạng | 20 | Mất 20% HP |
| 7 | Nữ Thần May Mắn | 40 | Tăng 20% công, thủ, tốc độ, HP |
| 8 | Giảm Giá Tinh Phẩm | 75 | Mở shop giảm giá |
| 9 | Khai Mở Bảo Rương | 75 | Mở lượt bốc thưởng |
| 10 | Đáp Án Trí Tuệ | 50 | 5 câu hỏi |
| 11 | Quái Vật Làm Loạn | 160 | Đánh quái 1389 |
| 12 | Tiểu Đội Tinh Anh | 200 | Đánh quái 1390 |
| 13 | Mật Lâm Ngộ Tập | 100 | Đánh quái 1391 |
| 14 | Khiêu Chiến BOSS | 40 | Đánh quái 1392 |

- Thua ở ô 11–14 mất 20% HP. Chữ trong DB ghi mất một nửa; lấy theo client vì đó là chữ người chơi thấy.
- 25 bước, 60 phút, cấp 120, đi một mình [VPT]. Hết bước mà chưa tới đích là thất bại, không có rương.
- Tới đích mở rương theo màu. EXP theo script gốc: `BasicGetExp[cấp] × hệ số × 5` (M27). Rương theo chữ client, từ Trắng tới Cam: 3804 = 1, 2, 3, 4, 9; 3805 = 0, 1, 2, 5, 10; 3816 = 1, 1, 2, 3, 4.
- Đường đi: VPT ghi được chọn ô xung quanh, còn server đi thẳng. Đề xuất giữ đường thẳng (M28).

**Chưa tìm thấy:** thông điệp để server mở bảng "gặp sự kiện" (`MazeDiscPanel`) ở client. Có bảng này trong cả Flash và H5. TASK phải tìm ra trước khi viết phần ô; nếu không có thì báo kết quả ô bằng thông báo giữa màn hình.

**Test:** từng loại ô chạy đúng tác dụng, bằng số ngẫu nhiên cố định. Thắng trận mới nhận quà. Hết 25 bước thì bị đưa ra, không có rương.

## 6. `FIX_84`: nhiệm vụ gia tộc và dọn dữ liệu

### 6.1 Dữ liệu: 285 nhiệm vụ `type 3`

| Tên | Số | Cấp | Mục tiêu | Làm được chưa |
|---|---|---|---|---|
| Thăm Hỏi | 18 | 20–49 | Tới gặp NPC | Được, cả 18 NPC có trên map |
| Thu Thập Đặc Sản | 6 | 20–160 | 3 loại × 2 Dược Liệu Quý (3260–3265) | **Chưa.** NPC 1681–1686 có ở 6 làng gia tộc nhưng bấm không cho gì |
| Tìm Vật Tư | 84 | 30–160 | 1 loại × 2 | Được. 71 loại: 26 loại quái rơi, 44 loại có trong bảng shop, Cá Bống (2361) câu được |
| Bắt Pet | 157 | 20–200 | 1 pet | Được, mọi pet đều có trên map |
| Tuần Tra Gia Tộc | 14 | 20–160 | Hạ quái 1068–1081, 2 con | **Chưa.** Quái không có trên map hay đội hình nào |
| Truy Bắt Phản Đồ | 6 | 80–160 | Hạ quái 635–640 | **Chưa**, như trên |

Cấp 161–199 không có nhiệm vụ nào. Chưa nhân vật nào từng nhận nhiệm vụ loại này trên DB cục bộ.

### 6.2 Sửa

1. **Nhận:** bấm Đạo Sư **của gia tộc mình** thì server bốc một nhiệm vụ hợp cấp, gửi `onClassQuest({flag:1, data}, npcId)`. Flash và H5 đều có hàm này. `flag 2` = đang có nhiệm vụ gia tộc, `flag 3` = không có nhiệm vụ phù hợp.
2. **Trả:** DB ghi NPC trả là −1. Server hiểu là "Đạo Sư của gia tộc người chơi" ở mọi chỗ kiểm NPC, nhưng **vẫn gửi −1 cho client** vì Flash và H5 đã tự xử lý −1 theo gia tộc. Riêng Thăm Hỏi trả tại NPC được thăm.
3. **Làm lại:** nhiệm vụ đã xong hiện bị chặn vĩnh viễn. Loại 3 phải nhận lại được theo ngày.
4. **Dược Liệu Quý:** bấm 1681–1686 khi đang có nhiệm vụ thì nhận món cùng tên gia tộc (3260–3265), không vượt số cần.
5. **Tuần Tra, Phản Đồ:** đang có nhiệm vụ thì bấm Đạo Sư để vào trận với đúng quái mục tiêu, dùng cách `FIX_66` đã làm cho 23 nhiệm vụ boss.
6. **Thưởng:** công thức có sẵn (`CalcClassQuestExp`, `CalcClassQuestMoney`), hệ số 0,6 → 1,5 qua 10 vòng. Nhưng vòng đang tính theo `QuestN`, là tổng **mọi** nhiệm vụ từng làm, nên hệ số nhảy lung tung. Sửa thành số nhiệm vụ gia tộc đã xong trong ngày.
7. **Bỏ nhiệm vụ:** được, nhưng vẫn tính một lượt để không bốc lại tới khi ra việc dễ.

**Test:** đủ 6 gia tộc nhận và trả ở đúng Đạo Sư, bị từ chối ở Đạo Sư khác. Đi hết mỗi loại trong 6 loại. Vòng 1 và 10 cho EXP hệ số 0,6 và 1,5. Hôm sau nhận lại được. Chỉ một `onAddQuest` cho mỗi lần nhận.

### 6.3 Mười tám nhiệm vụ và dòng mồ côi

- **1686–1689, 1691–1693, 1762–1765:** sự kiện Tết, không có NPC giao (−2).
- **5004–5010:** Hành Lang Thuận Phong. Có Totem 1177–1181 trong DB nhưng thiếu NPC 1175 và điều kiện cấp bất khả thi; 5009 và 5010 không có cả mô tả.
- Không ai đang giữ các nhiệm vụ này. Đề xuất **để ẩn** (M31).
- Mồ côi: 120 dòng yêu cầu, 2 dòng thưởng, 1 dòng điều kiện trỏ tới nhiệm vụ không tồn tại. Vô hại (M32).

### 6.4 `FIX_84` có độc lập không?

**Độc lập về logic, và tách được file code với `FIX_79`. Nhưng không nên chạy cùng lúc trong một thư mục.**

| | Kết quả |
|---|---|
| Với `FIX_78` | Đã xong và PASS, không vướng |
| Với `FIX_79`, code | Không trùng nếu chỉ sửa gói `quest`, `h/quest`, `h/npc/quest_boss_override.go`, `npc_interaction.go`, `gathering.go`. **Không cần sửa `npc_click.go`** (file của `FIX_79`): nó đã gọi `tryHandleNPC489` cho mọi NPC, chỉ cần đổi điều kiện bên trong hàm |
| File chung còn lại | `auto_apply_seeds.txt` (chỉ khi làm M32), `docs/CHANGELOG_FIXES.md`. Đều là thêm dòng |
| Vì sao không chạy song song | (Lúc lập plan) `FIX_79` đang sửa dở trong cùng thư mục. Test của `FIX_84` sẽ chạy trên code dở, và commit dễ lẫn file |

**Kết quả:** `FIX_79` đã commit và PASS, nên `FIX_84` chạy bình thường trên nền `0424776b`. Chi tiết và các chỗ chỉnh so với mục này nằm ở `TASK_FIX84.md`.

## 7. Bảng cần chốt

Trả lời "đồng ý hết" hoặc nêu số muốn đổi. Cột Nguồn ghi "Tự đặt" nghĩa là **không có số gốc để đối chiếu**.

### Chung cho phó bản

| # | Câu hỏi | Đề xuất | Nguồn |
|---|---|---|---|
| **M1** | Lưu phiên bằng 2 bảng mới? | **Có.** Tiến độ của cả nhóm và phải sống qua khởi động lại | Kỹ thuật |
| **M2** | Thời gian mỗi phó bản | **180 phút** cho tất cả, Lục Tiên **120** | VPT. Bài Kho Báu ghi lẫn cả 2 giờ và 180 phút |
| **M3** | Trưởng nhóm rời giữa chừng | **Chuyển quyền** cho người vào nhóm sớm nhất. Hướng dẫn game: nhiệm vụ dừng luôn | Tự đặt, dễ thở hơn bản gốc |
| **M4** | Số người tối thiểu (D4) | Hằng số riêng từng phó bản, **đều = 1**. Khi đông đổi về VPT: Mê Huyễn 2, Hút Máu 2, Lang Huyệt 3, Liệt Diễm 3 | VPT |
| **M5** | EXP khi hạ boss cuối (DB = 0) | Tính theo EXP của trọn 10 vòng Trị An cùng cấp (cấp 100 ≈ 1,31 triệu). Mê Huyễn, Kho Báu, Di Tích **×1**; Lục Tiên, Liệt Diễm **×1,5**; Lang Huyệt, Hút Máu **×2** | Tự đặt, dựa công thức `FIX_77` |
| **M6** | Bạc | Bạc khoá theo cùng cách và cùng hệ số M5 | Tự đặt |

### `FIX_80`

| # | Câu hỏi | Đề xuất | Nguồn |
|---|---|---|---|
| **M7** | Đồ rơi của boss cuối, mỗi người một phần mỗi phiên. **M39: Lục Tiên, Mê Huyễn, Di Tích một lần mỗi ngày** | Bảng M7 bên dưới | Món: VPT. Số lượng, tỉ lệ: tự đặt |
| **M8** | Bồi Táng Phẩm cấp 150 trong phó bản cấp 60 | Hạ về **cấp 60** | Tự đặt |
| **M9** | Hoa 1977 và Khoáng Thạch 1998 không có nguồn | **M38:** 1998 rơi **30%** từ quái 626, không cần đang làm 3818. Trả 3818 nhận **1 bông 1977** | Tự đặt |
| **M10** | Cấp vào Di Tích | **50**, theo nhiệm vụ phát vé | DB |
| **M11** | Vệ Sĩ giữ cổng 583–587 | Hạ **2 Vệ Sĩ** mỗi cổng, dùng quái Di Tích có sẵn ở cấp 65–70 | Tự đặt. DB không có đội hình |

**Bảng M7**

| Phó bản | Boss | Rơi |
|---|---|---|
| Mê Huyễn | 1624 | 5121 ×1 (50%), 4673 ×1 |
| Kho Báu | 689 | 5122 ×1 (50%), 4673 ×1 |
| Lục Tiên | 984 | 5123 ×1 (50%), 4673 ×1, Hỗn Độn Ma Tinh 4913 ×5 |
| Di Tích | 2509 | 4673 ×2. Rương: bạc khoá theo **M37** (bỏ 6105–6114) |
| Liệt Diễm | 1581 | 5124 ×1 (50%), 4673 ×2, 4913 ×8 |
| Lang Huyệt | 1065 | 5125 ×1 (50%), 4673 ×2, 4913 ×10 |
| Quỷ Hút Máu | 1741 | 5126 ×1 (50%), 4673 ×3, 4913 ×12 |

- 5121–5126 mở ra **một** công thức Mật Bảo cấp 1–6, sáu cấp ngang tỉ lệ.
- 4673 chỉ có quà sau khi seed của `FIX_79` được áp dụng.
- Chưa đưa Túi Thần Khí Phụ 4905–4907 và 4873 vào: chúng còn dùng danh sách 30 món mặc định (D6).
- VPT nhắc Ấn Chương riêng của Lục Tiên, Lang Huyệt, Liệt Diễm, Lạc Viên. Mình tìm theo tên "Ấn Chương…" trong bảng vật phẩm mà không thấy, nên không đưa vào.

### `FIX_81`

| # | Câu hỏi | Đề xuất | Nguồn |
|---|---|---|---|
| **M12** | Chỉ số boss (đa số trong DB là số mẫu) | Cách `FIX_79`: quái mẫu 2192 cùng cấp × %. Tinh anh **15%**, boss giữa **30%**, boss cuối **50%**. Cấp quái = 90, 100, 120 theo phó bản | Tự đặt |
| **M13** | Trụ phong ấn Lang Huyệt | Cần hạ số trụ **bằng số người trong phiên**, trong vòng 5 phút; đi một mình chỉ cần 1 | Ý theo script, số tự đặt |
| **M14** | Ba độ khó Hút Máu | Chỉ số boss **×1 / ×1,5 / ×2**. Thưởng M5–M7 **×1 / ×1,25 / ×1,5**, vé như nhau | Tự đặt |
| **M15** | Số quái phụ | Tinh anh kèm **2**, boss kèm **4** | Tự đặt |

### `FIX_82`

| # | Câu hỏi | Đề xuất | Nguồn |
|---|---|---|---|
| **M16** | Tách 82A / 82B / 82C? | **Tách.** Trong lúc chờ 82B chỉ bốc từ 8 tầng | Kỹ thuật |
| **M17** | Đổi tuần Chìm Đắm | **10:00 thứ Năm** | Client |
| **M18** | Chỉ số quái Chìm Đắm | Quái mẫu 2192 theo cấp cao nhất đội. Ải 1–4: **40, 50, 60, 70%**. Hải Vương **150%** máu, 100% công | Tự đặt |
| **M19** | Số mạng, giới hạn hiệp | Mạng giữ mức server đang đặt. Hiệp: thường **20**, Hải Vương **15** | 15: client. 20: tự đặt |
| **M20** | Tinh Toái mỗi lần thắng cung bậc L | **L viên**. Kỷ lục mới thêm **L viên** | Tự đặt. VPT chỉ nói bậc cao nhiều hơn |
| **M21** | Hình 12 thủ vệ Tinh Cung | Dùng lại hình 12 boss có sẵn hợp với từng cung. Mình lập danh sách trong TASK để bạn xem trước | Tự chọn |

### `FIX_83`

| # | Câu hỏi | Đề xuất | Nguồn |
|---|---|---|---|
| **M22** | Độ khó Ảo Ma Tháp | Ma Ảnh cùng cấp người chơi, chỉ số = quái mẫu 2192 × **(20 + tầng)%** | Tự đặt |
| **M23** | Thưởng tu luyện theo tầng cao nhất | Mức hiện tại × **(1 + tầng ÷ 100)**, tối đa ×5 ở tầng 400 | Tự đặt. Client chỉ nói tầng cao nhiều hơn |
| **M24** | Cấp nhiệm vụ vé 4702 | **60 đến 200** | 60: VPT. 200: giữ trần hiện có |
| **M25** | Quà hạng tuần của tháp | **Chưa phát**, chỉ hiện bảng hạng. Chưa thấy nguồn | — |
| **M26** | Thưởng trận ô 11–14 Mê Trận | `BasicGetExp[cấp]` × **0,2 / 0,3 / 0,4 / 1**. Bỏ mức 10.000 mỗi bước. Ô không có trận không trả EXP, riêng ô 10 trả **0,1 mỗi câu đúng** | Tự đặt |
| **M27** | EXP rương về đích | Theo **script gốc**. Cảnh báo: ở cấp 120, rương Trắng ≈ 3,3 triệu, rương Cam ≈ **23,2 triệu** mỗi lượt, khoảng 10 lần trọn 10 vòng Trị An cùng cấp. Nếu thấy cao thì giảm còn 1/3 | DB, client |
| **M28** | Đường đi Mê Trận | **Giữ đi thẳng**. Rẽ nhánh cần sửa cả cách client chọn ô | VPT có rẽ nhánh |

### `FIX_84`

| # | Câu hỏi | Đề xuất | Nguồn |
|---|---|---|---|
| **M29** | Số nhiệm vụ gia tộc mỗi ngày | **10**, đúng một chu kỳ hệ số | 10 vòng: công thức. Giới hạn ngày: tự đặt |
| **M30** | Tỉ lệ bốc | Bốc **loại** trước, ngang nhau, rồi mới bốc nhiệm vụ. Bốc thẳng thì Bắt Pet chiếm hơn nửa | Tự đặt |
| **M31** | 18 nhiệm vụ thiếu NPC | **Để ẩn.** Nhiệm vụ Tết xét lại khi mở sự kiện | — |
| **M32** | 123 dòng mồ côi | **Xoá bằng seed**, thêm test canh dữ liệu | — |
| **M33** | Thứ tự | `FIX_79` → **`FIX_84`** → `80A` → `80B` → `83A` → `83B` → `81` → `82A` → `82C` → `82B` | Mục 8 |
| **M34** | Chỉ số quái Tuần Tra, Phản Đồ (thêm sau review `FIX_84`, đã duyệt 27/12/2026) | Tuần Tra: máu 20%, công 15%, thủ 25%. Phản Đồ: máu 20%, công 25%, thủ 25%. Để thành hằng số | Tự đặt |
| **M35** | Chỉ số quái Kho Báu Đại Mạc (thêm khi viết `TASK_FIX80A`, đã duyệt 27/12/2026) | Máu / công / thủ: boss chính 4 / 8 / 10%, quái nhỏ 12 / 15 / 20%, 7 tướng kèm Pharaoh 1 / 4 / 8%, Bồi Táng Phẩm 2 / 4 / 5%. Để thành hằng số | Tự đặt |

## 8. Thứ tự và phụ thuộc

| Đợt | Cỡ | Cần trước | Đổi DB |
|---|---|---|---|
| `FIX_84` | Vừa | `FIX_79` đã commit (chỉ để không lẫn file) | 1 seed (M32) |
| `FIX_80A` khung phiên, Kho Báu | Lớn | `FIX_79` PASS | Migration 2 bảng, seed |
| `FIX_80B` Lục Tiên, Mê Huyễn, Di Tích | Vừa | 80A | Seed |
| `FIX_83A` Ảo Ma Tháp | Vừa | 80A | Seed 4702 |
| `FIX_83B` Mê Trận | Vừa | `FIX_79` PASS | Không |
| `FIX_81` ba phó bản kịch bản | Lớn | 80A | Không, trừ khi phải dùng phương án dự phòng ở mục 4 |
| `FIX_82A` Chìm Đắm, luật và 8 tầng | Lớn | 80A | Tuỳ TASK |
| `FIX_82C` Tinh Cung | Nhỏ | `FIX_79` PASS | Không |
| `FIX_82B` 16 tầng còn lại | Lớn | 82A | Không |

`FIX_83` đưa lên trước `FIX_81` vì chơi một mình, có ích ngay khi server còn ít người.

## 9. Rủi ro và phần chưa kiểm

1. **Tách phiên chạm mọi cảnh trong game.** Sai là người chơi không thấy nhau ở thành. `FIX_80A` phải có test: mã phiên 0 cho kết quả y hệt hiện nay.
2. **NPC hiện theo tiến độ ở `FIX_81`:** chưa kiểm client có nhận NPC do server gửi thêm hay không.
3. **Mê Trận:** chưa tìm ra thông điệp mở bảng sự kiện ô.
4. **Chỉ số boss:** mọi phần trăm ở M12, M18, M22 chưa đo bằng trận thật. TASK phải in bảng máu và công như K2 của `FIX_79`.
5. **Tìm Vật Tư:** khảo sát thêm cho thấy 12 nhiệm vụ (6139, 6174–6184) gần như không có nguồn vật phẩm. `TASK_FIX84` không cho bốc 12 nhiệm vụ này. Từng shop có mở được trong game không thì vẫn chưa chơi thử.
6. **Hồi sinh trong phó bản:** chưa đọc hết `relive.go`; mục 2.2 là hướng đề xuất.
7. **`FIX_79` đã PASS** tại `0424776b`, sau hai vòng sửa. Mục 2.1 phải đối chiếu lại trước khi viết TASK `FIX_80A`.
8. Không thêm gì vào `quietMethods` cho tới khi người dùng xác nhận từng tính năng chạy đúng.
