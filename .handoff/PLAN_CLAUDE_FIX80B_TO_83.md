# PLAN `FIX_80B` → `FIX_83`: Claude thi công trực tiếp

**Trạng thái:** **ĐÃ DUYỆT** (27/12/2026). Người dùng duyệt toàn bộ plan và M40–M45. M45 làm riêng sau `FIX_80B`, tuỳ kết quả thử tầng 1 Hành Lang.
**Người thiết kế và thi công:** Claude. **Nền:** `9406ce5b` (`FIX_80A` và `FIX_84` đã PASS).
**Cách khảo sát:** đọc code, client Flash và H5, DB ở chế độ chỉ đọc, và mô phỏng trận bằng công thức của server. Chưa sửa code hay DB. **Chưa chơi thử trong game.**

**Thứ tự ưu tiên khi tài liệu khác nhau:** file này → `TASK_FIX80B.md` → `PLAN_DUNGEONS_FIX80_TO_84.md` (plan gốc). Plan gốc vẫn dùng để tra bảng số liệu và nguồn.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`. "Phiên" = một lần vào phó bản của một nhóm.

## 0. Các điểm mới, đã duyệt 27/12/2026

**`FIX_80B` không có điểm mới nào.** Duyệt plan này là mình bắt đầu được ngay. Sáu điểm dưới thuộc các cụm sau; chốt cùng lúc hoặc trước khi tới cụm đó đều được.

| # | Cần trước | Vấn đề | Đề xuất |
|---|---|---|---|
| **M40** | `FIX_81` | Chỉ số boss ở M12 (15/30/50% của quái mẫu 2192, giữ nguyên thủ) không nhóm 5 người nào có đồ dưới khoảng ×4 thắng được | Thay M12 bằng bảng 0.1. Ba độ khó Hút Máu (M14) vẫn ×1 / ×1,5 / ×2, chỉ nhân máu và công |
| **M41** | `FIX_81` | Lang Huyệt, Liệt Diễm, Hút Máu cũng phát **5 vé mỗi ngày**, trong khi thưởng cuối tính theo phiên. Giống lỗi đã xử lý ở M39 | Áp dụng M39: thưởng boss cuối **một lần mỗi ngày** cho cả ba |
| **M42** | `FIX_82` | M18 (40–70%, Hải Vương 150%) cũng không thắng được, lại còn giới hạn 15–20 hiệp | Thay M18 bằng bảng 0.1 |
| **M43** | `FIX_83` | M22 (`20 + tầng`%) làm **tầng 1** đã cần đồ mạnh hơn khoảng ×4 | Thay bằng công thức ở bảng 0.1 |
| **M44** | `FIX_83` | Plan gốc chưa có chỉ số cho quái ô 11–14 Mê Trận | Bảng 0.1 |
| **M45** | Tuỳ bạn | Hành Lang, Cửu Tầng, Thử Luyện của `FIX_79` đang chạy dùng cùng cách tính. Theo mô phỏng, tầng 1 Hành Lang cần 5 người có đồ khoảng ×6 đến ×8 | Làm một bản sửa nhỏ riêng sau `FIX_80B`. Bạn vào thử tầng 1 Hành Lang trước để xác nhận |

### 0.1. Chỉ số đề xuất cho M40, M42, M43, M44

Phần trăm của quái mẫu 2192 cùng cấp, thứ tự **máu / công / thủ**. Công và thủ gồm cả phép. Quái kèm có 30% máu và 50% công của boss trong trận (tỉ lệ `FIX_79`), thủ như boss. Tất cả là hằng số có tên để chỉnh sau.

| Dùng cho | Chỉ số | Quái kèm |
|---|---|---|
| **M40** Tinh anh | 3 / 6 / 8 | 2 |
| **M40** Boss giữa | 4 / 7 / 8 | 4 |
| **M40** Boss cuối | 5 / 8 / 8 | 4 |
| **M42** Ải 1, 2, 3, 4 | 2/6/8, 3/6/8, 3/7/8, 4/7/8 | 3 |
| **M42** Hải Vương | 4 / 8 / 8, máu giữ lại giữa các trận | 4 |
| **M43** Ma Ảnh tầng N | (1 + N÷20) / (5 + N÷10) / (6 + N÷20) | 0 |
| **M44** Ô 11, 12, 13, 14 | 1/5/6, 1/7/8, 2/7/8, 3/8/10 | 0 |

Kết quả mô phỏng, 200 trận mỗi ô. Chỉ đánh thường, không pet, không kỹ năng, không tính hàng trước/sau. "×2" giả định đồ nhân đôi máu, công, thủ.

| Trận | 5 người, không đồ | 3 người | 1 người, ×2 |
|---|---|---|---|
| Tinh anh, cấp 90–120 | 100%, 6–7 hiệp | Hơn 20 cấp, không đồ: 100%, 8–9 | Hơn 20 cấp: 100%, 10–12 |
| Boss giữa | 100%, 16–18 | 100%, 19–22 | 98–100%, 24–27 |
| Boss cuối, cấp 90–100 | 100%, 20–22 | 100%, 23–25 | 99%, 26–28 |
| Boss cuối, cấp 120 | 100%, 21 | 88%, 28 | 33%, 29. Đồ ×3 cùng cấp: 100%, 23 |
| Hút Máu ×1,5 | 0%. Đồ ×2: 100%, 12 | Đồ ×2: 100%, 21 | Đồ ×4: 100%, 27 |
| Hút Máu ×2 | 0%. Đồ ×2: 100%, 18 | Đồ ×3: 100%, 18 | Đồ ×4: 0% |
| Chìm Đắm ải 1–3, tối đa 20 hiệp | 100%, 5–7 | Không đồ: 100%, 8–11 | Cần ít nhất 3 người |
| Chìm Đắm ải 4 | 100%, 14 | Không đồ: 0%. Đồ ×1,5: 100%, 13 | — |
| Hải Vương, 15 hiệp, **chưa tính** máu giữ lại | 0%. Đồ ×2: 100%, 6 | Đồ ×2: 100%, 11 | — |
| Mê Trận ô 11–13, cấp 120 | — | — | Không đồ: 100%, 9–21 |
| Mê Trận ô 14 | — | — | Không đồ: 0%. Đồ ×1,5: 100%, 19 |

Ảo Ma Tháp, một người cấp 100, tầng cao nhất trong các tầng đã thử mà vẫn thắng 100%:

| Không đồ | ×2 | ×3 | ×4 | ×6 | ×8 |
|---|---|---|---|---|---|
| 20 | 60 | 150 | 200 | 300 | 400 |

## 1. Quyết định đã hợp nhất

### 1.1. Chung cho mọi phó bản

| # | Chốt |
|---|---|
| **M1** | Phiên lưu bằng 2 bảng `player.instance_runs`, `player.instance_run_members` (đã có) |
| **M2** | 180 phút. Riêng Lục Tiên 120 phút, Mê Trận 60 phút, Chìm Đắm 120 phút |
| **M3** | Trưởng nhóm rời thì quyền sang người vào sớm nhất |
| **M4** | Số người tối thiểu là hằng số, hiện = 1. Riêng Chìm Đắm giữ 3–5 người theo client |
| **M5, M6** | EXP và bạc khoá boss cuối = 10 vòng Trị An cùng cấp × hệ số. Mê Huyễn, Kho Báu, Di Tích ×1; Lục Tiên, Liệt Diễm ×1,5; Lang Huyệt, Hút Máu ×2 |
| **M33** | Thứ tự cũ được thay bằng: **`80B` → `81` → `82` → `83`** |
| **T1** (gồm Q2–Q5, Q9) | Trưởng nhóm bấm, cả nhóm cùng trận. Boss đã hạ không đánh lại, trừ khi có người còn cần cho nhiệm vụ. Rời nhóm là ra khỏi phiên. Người AFK không vào. Trả nhiệm vụ phải ở trong phiên và cùng map với NPC |

**M7, đồ boss cuối** (mỗi người một phần, theo giới hạn ngày của M39, gồm cả ba phó bản `FIX_81` theo M41)

| Phó bản | Boss | Đồ |
|---|---|---|
| Kho Báu | 689 | 5122 ×1 (50%), 4673 ×1. Theo phiên, **không** giới hạn ngày |
| Lục Tiên | 984 | 5123 ×1 (50%), 4673 ×1, 4913 ×5 |
| Mê Huyễn | 1624 | 5121 ×1 (50%), 4673 ×1 |
| Di Tích | 2509 | 4673 ×2. Rương theo **M37**, không phát 6105–6114 |
| Liệt Diễm | 1581 | 5124 ×1 (50%), 4673 ×2, 4913 ×8 |
| Lang Huyệt | 1065 | 5125 ×1 (50%), 4673 ×2, 4913 ×10 |
| Hút Máu | 1741 | 5126 ×1 (50%), 4673 ×3, 4913 ×12 |

### 1.2. `FIX_80`

| # | Chốt | Trạng thái |
|---|---|---|
| **M8, M35** | Bồi Táng Phẩm cấp 60; chỉ số quái Kho Báu | Đã làm ở `FIX_80A` |
| ~~M9~~ → **M38** | 1998 rơi **30% từ quái 626** (tầng 1, 2), không cần đang làm 3818. Vẫn giữ từ M9: trả 3818 nhận 1 bông 1977 | Thay M9 |
| **M10** | Di Tích từ cấp 50 | |
| **M11** | Thắng 2 lần Vệ Sĩ mỗi cổng 583–587 | |
| **M36** | Chỉ số boss và quái của 3 phó bản: bảng M36 trong `TASK_FIX80B.md` | |
| **M37** | Rương Di Tích và Hộ Vệ 2511 cho bạc khoá = 1 vòng Trị An đầu cùng cấp | Thay phần rương Di Tích của M7 |
| **M39** | Thưởng boss cuối một lần mỗi ngày cho Lục Tiên, Mê Huyễn, Di Tích | Thay "theo phiên" của M7 |
| **T2** | Cổng Lục Tiên mở khi trưởng nhóm đã trả nhiệm vụ của cổng đó hôm nay | |
| **T3** | Khảo Quan: đúng nhận 2 Vỏ Sò, mỗi Khảo Quan một lần mỗi người mỗi phiên | |
| **T4** | 10 Khóm Hoa tầng 4, mỗi khóm 1 Cỏ Bốn Lá mỗi người mỗi phiên | |
| **T5** | Chìa 1996 dùng để qua thẳng cổng tầng 2 | |
| **T6** | Thủ Lĩnh giả chỉ đưa người bấm đi, tầng 1–4 ngẫu nhiên | |
| **T7** | Mỗi map 583–587 một Vệ Sĩ đứng gần cổng | |
| **T8** | Mê Huyễn chỉ mở mức Thường, không làm biến hình | |

### 1.3. `FIX_81`, `FIX_82`, `FIX_83`

| # | Chốt |
|---|---|
| ~~M12~~ | Thay bằng **M40**. Cấp quái giữ: Liệt Diễm 90, Lang Huyệt 100, Hút Máu 120 |
| **M13** | Trụ phong ấn: hạ số trụ bằng số người trong phiên, trong 5 phút. Một mình chỉ cần 1 |
| **M14** | Ba độ khó Hút Máu: chỉ số ×1 / ×1,5 / ×2, thưởng ×1 / ×1,25 / ×1,5, vé như nhau |
| **M15** | Tinh anh kèm 2 quái, boss kèm 4 |
| **M16** | Tách 82A / 82B / 82C. Mình làm trong cùng cụm, theo thứ tự A → C → B |
| **M17** | Chìm Đắm đổi tuần 10:00 thứ Năm |
| ~~M18~~ | Thay bằng **M42** |
| **M19** | Số mạng như hiện có (5). Giới hạn hiệp: thường 20, Hải Vương 15 |
| **M20** | Tinh Toái: thắng cung bậc L nhận L viên, kỷ lục mới thêm L viên |
| **M21** | 12 thủ vệ Tinh Cung dùng hình có sẵn. **Mình gửi danh sách để bạn xem trước khi làm phần này** |
| ~~M22~~ | Thay bằng **M43** |
| **M23** | Thưởng tu luyện × (1 + tầng ÷ 100), tối đa ×5 |
| **M24** | Nhiệm vụ vé 4702 từ cấp 60 đến 200 |
| **M25** | Chưa phát quà hạng tuần của tháp, chỉ hiện bảng hạng |
| **M26** | Thưởng ô 11–14: `BasicGetExp[cấp]` × 0,2 / 0,3 / 0,4 / 1. Ô 10: 0,1 mỗi câu đúng. Bỏ mức 10.000 mỗi bước |
| **M27** | EXP rương về đích theo script gốc |
| **M28** | Mê Trận giữ đi thẳng |

M29–M32 và M34 thuộc `FIX_84`, đã xong, không đụng tới.

## 2. Phát hiện mới từ khảo sát

| # | Phát hiện | Ảnh hưởng |
|---|---|---|
| 1 | **16 nhiệm vụ của `FIX_81` không có dòng mục tiêu nào** trong DB (3986–3992, 5185–5188, 5448–5452). Server coi nhiệm vụ không mục tiêu là đã xong | Hiện nhận xong trả được ngay. Server phải kiểm bằng tiến độ phiên |
| 2 | NPC mẫu 1052–1066, 1562–1582, 1732–1741 **không có đội hình** | Dựng đội hình trong code từ quái có sẵn: 707–718, 954–966, 1185–1192 |
| 3 | Gửi thêm và gỡ NPC khi đang ở map **đã có cách làm**: `onNpcOn` / `onNpcOff`, nông trại đang dùng. Mỗi NPC có mã bản sao riêng, nên đặt được 9–12 con cùng mẫu | Gỡ rủi ro lớn nhất của `FIX_81`. Không cần phương án đặt NPC bằng seed |
| 4 | H5 nghe `showMazeDiscPanel({type})`; nút Xác nhận gọi `mazeConfirm`, Bỏ qua gọi `mazeSkip` | Đã tìm ra thông điệp mở bảng ô mà plan gốc còn thiếu |
| 5 | Client H5 ghi `SUNKEN_BOSS_FLOOR = 25`, tức **map 645**; tầng N = map 620 + N | Hải Vương là NPC 2694, có sẵn 4 quái kèm |
| 6 | NPC Chìm Đắm 2651–2694 đều có toạ độ (0, 0) và map 0. 25 map chỉ dùng 5 hình nền | Phải tự đặt toạ độ; đặt theo 5 hình nền thay vì 25 lần |
| 7 | Bảng ô đi được (`data_tbl_map_cell`) **không có dòng nào** cho mọi map trong plan | Toạ độ tự đặt chỉ kiểm được bằng cách đi thử trong game |
| 8 | Hình của toàn bộ NPC và quái liên quan (235 mã) có trong kho Flash cục bộ | Không phải tải thêm hình quái |
| 9 | Chưa xác định được cách Flash đặt tên file hình nền map, nên **chưa kiểm được** 18 hình nền | Kiểm ở bước đầu mỗi cụm |
| 10 | Bản dịch ngược Flash thiếu phần nhận nhiều thông điệp, kể cả cái đang chạy tốt như `onCreateNpcs` | Không kết luận được Flash có nhận `showMazeDiscPanel`, `openStarInsMap` hay không. Phải thử trong game |

## 3. Quy trình cho mỗi cụm

1. **Kiểm trước:** làm hết mục "Kiểm trước" của cụm. Có gì làm sai thiết kế đã duyệt thì dừng và hỏi bạn.
2. **Thi công:** mỗi phần một commit cục bộ. Test 🔴 phải đỏ trước khi sửa; test nào đỏ chỉ vì chưa có hàm thì ghi rõ.
3. **Kiểm chứng**, `GOARCH=amd64` (máy đang mặc định `386`):
   - `gofmt -l`, `go vet ./...`, `go test -p 4 -count=1 ./...`, `make build`.
   - `CGO_ENABLED=1 go test -race -count=1` cho các gói đã sửa và các gói phiên, trận đánh, cảnh, nhóm, nhiệm vụ.
4. **DB:** seed chạy 2 lần, ghi số dòng mỗi lần, đăng ký vào `auto_apply_seeds.txt`. Migration sinh bằng `supabase db diff`; function chỉ cấp quyền cho `postgres` và `service_role`.
5. **Dựng lại `mcgame-server`**, xem log. Việc này ngắt kết nối người đang chơi, nên mình báo trước.
6. **Tự review diff:** callback gửi đủ cho mọi thành viên, khoá lồng nhau, hai yêu cầu cùng lúc, hoàn vé và vật phẩm khi lỗi giữa chừng, khởi động lại giữa phiên. Với mỗi bản sửa quan trọng, gỡ thử trong bản sao ngoài kho để xem test có đỏ không.
7. **Báo cáo** `.handoff/RESULT_FIXxx.md`, cập nhật `docs/memory/` và `docs/CHANGELOG_FIXES.md`, rồi **DỪNG** chờ bạn xác nhận.

**Giới hạn:** không `git push`, không `--amend`, không stage `.handoff/` hoặc `bin/`. Không sửa `.as`, bundle H5, `quietMethods`. File Go mới ≤ 400 dòng, không comment trong thân hàm. Không `make game reset`, không sửa dữ liệu người chơi thật.

**Hạn chế của việc tự review:** người viết và người review là một, nên dễ sót cùng một chỗ. Phần chơi thử của bạn sau mỗi cụm vì vậy quan trọng hơn trước.

## 4. `FIX_80B`: Lục Tiên, Mê Huyễn, Di Tích

Nội dung kỹ thuật: `TASK_FIX80B.md`, giữ nguyên.

**Commit**
1. **A** Khung: phó bản tự khai báo cổng, trận, nhiệm vụ, thưởng; cổng dạng NPC; ẩn hiện NPC theo phiên; thưởng một lần mỗi ngày.
2. **B** Lục Tiên Cảnh và seed (1998, 1977).
3. **C** Mê Huyễn Động chuyển từ RAM sang phiên.
4. **D** Di Tích và seed (vị trí Vệ Sĩ, Hộ Vệ, rương; đội hình).
5. **E** Xoá `app/instancerun`, tài liệu, bảng chỉ số.

**Kiểm trước**
- Bộ test Kho Báu xanh trên nền, làm mốc so sánh cho phần A.
- Tìm mọi nơi dùng Vệ Sĩ 2501–2505, 2511 và 7 rương ở map mẫu 200 trước khi đổi map bằng seed.
- Câu SQL thưởng ngày: kiểm và ghi trong một câu, không tách hai bước.
- Hình nền 505–509, 582–588, 2003–2004 trên Flash.

**Rủi ro chính:** phần A sửa khung mà Kho Báu đang dùng. Nên thử xong Kho Báu trên `9406ce5b` trước khi mình dựng lại server.

**Test tự động chính** (đủ danh sách ở `TASK_FIX80B.md`)
- 🔴 Hai trận kết thúc cùng lúc, hoặc hai phiên cùng ngày: chỉ một phần thưởng cuối. Hôm sau nhận lại được.
- 🔴 Hai nhóm cùng map 2003 và 582 không thấy nhau, tiến độ riêng.
- 🔴 Lục Tiên: cổng khoá đúng; đúng 1 trong 5 cổng tầng 2 đi được và không đổi sau khởi động lại; chuỗi 1998 → 3818 → 1977 thông; đáp án không lộ ra client.
- 🔴 Mê Huyễn: thắng 1621, dựng lại dịch vụ, chỉ còn phải hạ 1622. Nhóm 3 người vào cùng một trận.
- 🔴 Di Tích: thiếu vé thì không vào; mới thắng 0 hoặc 1 Vệ Sĩ thì cổng không mở; mở rương hai lần sát nhau chỉ nhận một lần.
- Mỗi phó bản một test đi trọn qua handler thật. Toàn bộ test Kho Báu xanh mà không sửa kỳ vọng.

**Test trong game**
1. Kho Báu: vào, qua một cổng, đánh một boss. Xác nhận không hỏng sau phần A.
2. Lục Tiên: đi trọn; bắt Phù Thủy 625; trả lời Khảo Quan; bấm nhầm Thủ Lĩnh giả.
3. Mê Huyễn: theo nhóm, tắt game giữa chừng rồi vào lại.
4. Di Tích: Vệ Sĩ, Hộ Vệ và 7 rương có đứng ở chỗ đi tới được không.
5. Vào lần hai trong ngày: có báo trước, không có thưởng cuối.
6. Mỗi boss: ghi cấp, số người, số hiệp, máu còn lại.

## 5. `FIX_81`: Liệt Diễm, Lang Huyệt, Hút Máu

**Cần trước:** `FIX_80B` được xác nhận; M40, M41.

**Commit**
1. **A** NPC theo phiên: sinh, gỡ, nhiều bản sao cùng mẫu, chỉ gửi cho người trong phiên, gửi lại khi vào map hoặc đăng nhập lại. Kiểm nhiệm vụ bằng tiến độ phiên. Bảng chỉ số M40.
2. **B** Liệt Diễm Thâm Uyên (517–520). Làm trước vì đi thẳng từng tầng, hợp để thử phần A.
3. **C** Quỷ Hút Máu (69), ba độ khó.
4. **D** Lang Huyệt (510–514). Làm cuối vì có trụ phong ấn, sói giả và lùa dê.
5. **E** Tài liệu, bảng chỉ số.

**Kiểm trước**
- `onNpcOn` / `onNpcOff` với NPC thường, không phải cây trồng, trên cả Flash và H5. Bấm vào bản sao thì client gửi mã bản sao hay mã mẫu.
- Hình nền 69, 510–514, 517–520.
- Toạ độ: dùng số trong script gốc nếu có. Hút Máu có đủ; Liệt Diễm có nhiều con cùng một điểm, phải rải ra.
- Nguồn vật phẩm nhiệm vụ: 2825 (cần 30), 3440, 3441, hạt giống, Bát Vị Kê, Nấm Dại.
- Nhiệm vụ tầng 3 Lang Huyệt không có NPC giao rõ ràng trong DB: đọc lại script của 1040 và 1071.

**Rủi ro chính**
- 16 nhiệm vụ đang trả được miễn phí. Phải chặn ở server, không chỉ ẩn ở client.
- Trụ phong ấn theo thời gian: người rời phiên giữa 5 phút, hai trụ gục cùng lúc.
- Độ khó Hút Máu phải lưu vào phiên. Hiện ba mức chạy cùng một đường code.

**Test tự động**
- 🔴 Trả từng nhiệm vụ trong 16 nhiệm vụ khi chưa làm: bị từ chối. Làm đủ thì trả được.
- 🔴 Hai phiên cùng map: không thấy NPC của nhau, bộ đếm riêng.
- 🔴 Bấm NPC đã gỡ, hoặc gửi mã NPC của phiên khác: bị từ chối.
- 🔴 Trụ: 1 người cần 1, 3 người cần 3 trong 5 phút; quá giờ thì trụ hồi lại; một người rời thì số cần giảm.
- Lang Huyệt: sói giả sinh thêm tối đa 9; Sói Yêu Quái thật phải hạ 2 lần.
- Hút Máu: không đánh được Tướng Quân và Quân Sư khi ấn chưa tắt; chỉ số và thưởng đúng theo ba mức.
- Khởi động lại giữa tầng: NPC hiện lại đúng theo tiến độ.
- Thưởng cuối một lần mỗi ngày (M41). Mỗi phó bản một test đi trọn, cả một mình lẫn 3 người.

**Test trong game**
1. NPC hiện và mất đúng lúc trên Flash và H5, kể cả cho thành viên không phải trưởng nhóm.
2. Đi trọn từng phó bản. Xem có NPC nào đứng ở chỗ không tới được.
3. Hút Máu cả ba mức, ghi số hiệp và máu còn lại.
4. Tắt game giữa tầng rồi vào lại.

## 6. `FIX_82`: Chìm Đắm và Thập Nhị Tinh Cung

**Cần trước:** `FIX_81` được xác nhận; M42. Chìm Đắm chỉ có ở H5.

**Commit**
1. **A1** Trận đánh: giới hạn hiệp theo từng trận, máu boss giữ lại giữa các trận. Mặc định vẫn 30 hiệp.
2. **A2** Chìm Đắm chuyển sang phiên: bốc lộ trình, lượt tuần từng người, mạng chung, hết giờ, rời, bảng hạng, quà tuần trước.
3. **A3** 8 tầng thiên về đánh (2, 4, 6, 9, 14, 15, 23, 24), Hải Vương ở 645, rương đậu, lời nguyền tuần.
4. **C** Tinh Cung: lượt và thông báo cho từng thành viên, Tinh Toái, NPC 1700, hình 12 thủ vệ.
5. **B1–B3** 16 tầng còn lại, chia 3 commit theo loại cơ chế: nhặt và mở khoá; đố và ghi nhớ; dòng nước và đợt quái.
6. **E** Tài liệu.

**Kiểm trước**
- Đọc đủ các hàm H5 về Chìm Đắm để lấy đúng tên trường của `onSunkenState`, `onSunkenResult`, và cơ chế từng tầng. Tầng nào client không mô tả đủ thì mình hỏi bạn, không tự đoán.
- Dò toạ độ trên 5 hình nền.
- Lượt chơi đang dở trong RAM khi đổi sang phiên: chọn lúc không có ai đang chơi để dựng lại server.
- Gửi bạn danh sách 12 hình thủ vệ (M21).

**Rủi ro chính**
- Đổi giới hạn hiệp chạm vào mọi trận trong game. Phải có test khẳng định trận thường vẫn 30 hiệp.
- Lời nguyền "giới hạn hiệp −2" cộng với M19 làm Hải Vương còn 13 hiệp. Phải tính lại tỉ lệ thắng có tính máu giữ lại, và báo bạn nếu quá khó.
- Đổi mốc tuần sang thứ Năm: tuần chuyển tiếp không được mất hoặc nhân đôi lượt và quà.

**Test tự động**
- 🔴 Một thành viên đã dùng lượt tuần: cả đội không vào, không ai mất lượt.
- 🔴 Lộ trình gồm 4 tầng khác nhau và tầng 25; không đổi sau khởi động lại.
- 🔴 Quà hạng: không nhận cho tuần hiện tại, chỉ nhận một lần, đúng 3 / 2 / 1 túi theo hạng.
- 🔴 Rương mỗi ải: mỗi người một lần, đúng 20, 30, 50, 100, 200 đậu; thêm 100 khi không mất mạng.
- 🔴 Tinh Cung: trừ lượt và báo trận cho mọi thành viên; lỗi mở trận thì hoàn lượt cho tất cả.
- Hết mạng hoặc hết giờ: cả đội ra. Mốc 10:00 thứ Năm, trước và sau một phút.
- Mỗi tầng trong 24 tầng một test hoàn thành và một test chưa đủ điều kiện.

**Test trong game**
1. H5: đi trọn một lượt 5 ải với 3 người; xem đồng hồ, mạng, kết quả sau trận.
2. Thua Hải Vương một lần rồi đánh lại: máu boss phải giữ nguyên.
3. Tinh Cung: nhóm 2 người, cả hai cùng vào trận và cùng nhận Tinh Toái. Thử NPC 1700 trên Flash.
4. Mỗi tầng trong 16 tầng cơ chế ít nhất một lần. Để thử được mà không phụ thuộc lộ trình ngẫu nhiên, mình sẽ đề xuất một cách chọn tầng chỉ dành cho máy cục bộ.

Đây là cụm lớn nhất. Nếu bạn muốn thử sớm, mình có thể dừng thêm một lần sau phần C, khi Chìm Đắm đã đi trọn được với 8 tầng.

## 7. `FIX_83`: Ảo Ma Tháp và Mê Trận

**Cần trước:** `FIX_82` được xác nhận; M43, M44.

**Commit**
1. **A1** Ảo Ma Tháp: vào tháp một mình (cấp 60, vé 2246, 200.000 bạc, chiến tích = cấp × 2), Ma Ảnh theo tầng, tầng cao nhất, cột mốc 252.
2. **A2** Đặt lại 999 vàng, chế độ Khiêu Chiến, thưởng tu luyện M23, bảng hạng tuần, seed nhiệm vụ 4702.
3. **B1** Mê Trận: bốc ô theo trọng số, mở bảng sự kiện, 25 bước, thắng trận mới nhận quà.
4. **B2** 14 loại ô, rương về đích, `mazeRecover`, hoạt động ngày ghi khi xong.
5. **E** Tài liệu.

**Kiểm trước**
- Mọi chỗ đang khoá Ảo Ma Tháp: menu `hmt_*`, `HMTResetOpen()`, và chặn map 515 trong `enterClassicInstance`.
- Dạng dữ liệu `showMazeDiscPanel`, câu hỏi, shop và bốc thưởng của Mê Trận. Thử bảng sự kiện trên Flash; nếu Flash không nhận thì báo kết quả ô bằng thông báo giữa màn hình.
- Hình nền 515 và 2007.
- Dữ liệu Mê Trận trong ngày của người đang chơi dở phải đọc được sau khi đổi cách lưu.

**Rủi ro chính**
- Trừ vé, bạc, chiến tích, vàng: lỗi giữa chừng phải hoàn đủ.
- M27 rất lớn: rương Cam cấp 120 khoảng 23,2 triệu EXP mỗi lượt. Bạn đã duyệt; mình để hằng số để giảm nhanh nếu cần.

**Test tự động**
- 🔴 Hai người trong tháp không thấy nhau. Thua không lên tầng. Đặt lại không làm mất tầng cao nhất.
- 🔴 Đặt lại: trừ đúng 999 vàng, gửi lại số vàng; thiếu vàng thì không đổi gì; bấm hai lần sát nhau chỉ trừ một lần.
- 🔴 Mỗi loại trong 14 ô đúng tác dụng, với số ngẫu nhiên cố định. Ô trận chỉ trả thưởng khi thắng.
- 🔴 Hết 25 bước chưa tới đích: bị đưa ra, không có rương. Tới đích: rương đúng theo 5 màu, chỉ nhận một lần.
- Cột mốc 252; Ma Ảnh xoay vòng 763 → 768; trần 400 tầng; bảng hạng đổi lúc 0 giờ thứ Hai.
- Gửi `mazeConfirm` liên tục hoặc khi đang trong trận: không nhảy ô, không nhận quà.

**Test trong game**
1. Tháp: leo vài tầng, thua một lần, đặt lại, xem bảng hạng và thưởng tu luyện.
2. Ghi tầng cao nhất đạt được cùng cấp và đồ, để chỉnh M43.
3. Mê Trận trên cả Flash và H5: bảng sự kiện có hiện không, đi trọn một lượt tới rương.
