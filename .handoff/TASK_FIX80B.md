# TASK `FIX_80B`: Lục Tiên Cảnh, Mê Huyễn Động, Thám Hiểm Di Tích

**Trạng thái:** **ĐÃ DUYỆT** (27/12/2026). Người dùng đã duyệt M36–M39 (thay phần tương ứng của M7 và M9) và T1–T8. Claude thi công trọn bộ A–E sau khi `PLAN_CLAUDE_FIX80B_TO_83.md` được duyệt.
**Người thiết kế và thi công:** Claude (đổi từ Gemini, 27/12/2026).
**Nền:** `9406ce5b` (cuối `FIX_80A_R1`, đã PASS).
**Báo cáo:** `.handoff/RESULT_FIX80B.md`. **Thiết kế gốc:** mục 3.2–3.4 của `PLAN_DUNGEONS_FIX80_TO_84.md`; chỗ nào khác nhau thì theo file này.
**Có đổi DB:** 1 seed. Có thể thêm 1 function cho M39.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.
"Phiên" = một lần vào phó bản của một nhóm.

## 0. Các điểm chốt

### Đã duyệt từ trước

M1–M7, M9, M10, M11 trong plan. Tóm tắt phần dùng ở đây:

| | Lục Tiên | Mê Huyễn | Di Tích |
|---|---|---|---|
| Map | 505–509 | 2003, 2004 | 582–588 |
| Cửa vào | NPC 969 và 199 | NPC 1616 và 199 | NPC 2513 |
| Cấp tối thiểu | 80 | 50 | 50 (M10) |
| Vé mỗi người | 1973 | 3018 | 6104 |
| Thời gian (M2) | 120 phút | 180 phút | 180 phút |
| EXP và bạc khoá boss cuối, so với 10 vòng Trị An (M5, M6) | ×1,5 | ×1 | ×1 |
| Đồ boss cuối (M7) | NPC 984: 5123 ×1 (50%), 4673 ×1, 4913 ×5 | NPC 1624: 5121 ×1 (50%), 4673 ×1 | NPC 2509: 4673 ×2 |
| Số người tối thiểu (M4) | 1 | 1 | 1 |

### Người dùng duyệt 27/12/2026

| # | Vấn đề | Đã chốt |
|---|---|---|
| **M36** | Với chỉ số gốc, không nhóm nào thắng được boss của cả ba phó bản. Ví dụ Cự Ma Mê Huyễn cấp 60 có 676.294 máu và 20.816 công; người chơi cấp 60 không đồ có khoảng 5.200 máu | Giảm theo bảng M36 bên dưới, để thành hằng số |
| **M37** | Quà rương Di Tích đã duyệt ở M7 là một món 6105–6114. Mười món này **không dùng được vào việc gì** trong DB: không nhiệm vụ nào cần, không mở được | Rương cho **bạc khoá** bằng 1 vòng Trị An đầu cùng cấp. Không phát 6105–6114, kể cả từ Hộ Vệ 2511 |
| **M38** | M9 cho Khoáng Thạch 1998 rơi từ quái 629 "khi đang làm 3818". Nhưng DB đòi **có sẵn 1998 mới nhận được 3818**, nên sẽ kẹt. Quái 629 lại chỉ có ở tầng 4–5, còn NPC giao 3818 ở tầng 1 và không có cổng quay lại | Rơi từ quái **626** (tầng 1 và 2), vẫn 30%, không cần đang làm nhiệm vụ |
| **M39** | Nhiệm vụ ngày 5239 và 50378 phát **5 vé mỗi ngày**. Theo M7, thưởng boss cuối tính theo phiên, nên một người nhận được 5 phần mỗi ngày. Hướng dẫn VPT của Mê Huyễn và Lục Tiên ghi mỗi người chỉ hoàn thành một lần trong 24 giờ | Mỗi phó bản trong ba phó bản này: thưởng boss cuối **một lần mỗi ngày**. Vẫn vào thêm được, và báo trước khi vào |

**Bảng M36** (phần trăm của số thật)

| Trận | Boss: máu / công / thủ | Quái kèm: máu / công / thủ |
|---|---|---|
| 967 Phù Thủy Phương Đông | 100 / 100 / 60 | 653: 35 / 15 / 10. 654: 25 / 25 / 20 |
| 984 Thủ Lĩnh Phù Thủy | 200 / 100 / 60 | 653: 40 / 15 / 10. 654: 35 / 28 / 20 |
| 1619 Vong Hồn | 7 / 10 / 10 | 1009: 1 / 4 / 5 |
| 1621, 1622 Cự Ma Chiến Tướng | 2 / 5 / 6 | 1007: 10 / 10 / 12 |
| 1624 Cự Ma Mê Huyễn | 3 / 4 / 6 | 1007: 10 / 12 / 12 |
| 2481–2485 Quái Nguyên Tố | 7 / 10 / 12 | — |
| 2508 Thủ Lĩnh Hỏa Diệm | 4 / 8 / 8 | 2208: 60 / 60 / 50 |
| 2509 Viêm Ma Tử | 2 / 4 / 5 | 2212: 60 / 60 / 50 |
| 2511 Hộ Vệ Hành Lang | 5 / 9 / 10 | — |
| 2501–2505 Vệ Sĩ | 100 / 100 / 100 | 2208: 60 / 80 / 80 |

Tỉ lệ thắng ước tính, 200 trận mỗi ô, dùng công thức chỉ số và sát thương thật của server. Chỉ đánh thường, không pet, không kỹ năng, không tính hàng trước/sau. "×2" là giả định trang bị nhân đôi máu, công, thủ. "Cấp cao" là 100 ở Lục Tiên, 70 ở hai phó bản kia.

| Trận | 5 người, cấp tối thiểu, không đồ | 3 người, cấp cao, không đồ | 1 người, cấp cao, không đồ | 1 người, cấp cao, ×2 |
|---|---|---|---|---|
| 967 | 100%, 9 hiệp | 100%, 11 | 0% | 100%, 18 |
| 984 | 100%, 13 | 100%, 16 | 0% | 97%, 24 |
| 1619 | 100%, 16 | 100%, 16 | 0% | 99%, 19 |
| 1621, 1622 | 100%, 17 | 100%, 16 | 0% | 99%, 19 |
| 1624 | 91%, 23 | 90%, 23 | 0% | 72%, 25 |
| 2481–2485 | 100%, 8 | 100%, 8 | 0% | 100%, 9 |
| 2508 | 100%, 15 | 100%, 15 | 0% | 100%, 17 |
| 2509 | 87%, 23 | 90%, 23 | 0% | 77%, 25 |
| 2511 | 100%, 11 | 100%, 10 | 0% | 100%, 11 |
| Vệ Sĩ | 100%, 9–10 | 100%, 9–10 | 0% | 100%, 11–12 |

Số này chưa đo bằng trận thật. Phải chỉnh lại sau khi chơi thử.

### Architect chốt thêm sau khi khảo sát

| # | Chốt | Lý do |
|---|---|---|
| **T1** | Luật Q2, Q3, Q4, Q5, Q9 của `TASK_FIX80A` áp dụng cho cả ba: boss đánh cả nhóm do trưởng nhóm bấm; đã hạ thì không đánh lại trừ khi có người còn cần cho nhiệm vụ; rời nhóm là ra khỏi phiên; người AFK không vào; trả nhiệm vụ phải ở trong phiên và cùng map với NPC | Giữ một luật chung |
| **T2** | Cổng Lục Tiên mở khi trưởng nhóm đã trả nhiệm vụ của cổng đó **hôm nay**, kể cả ở phiên trước | Khác Kho Báu vì các cổng này không gắn với boss để đánh lại. M39 đã chặn cày thưởng |
| **T3** | Khảo Quan: trả lời đúng nhận **2** Vỏ Sò. Mỗi Khảo Quan trả thưởng một lần mỗi người mỗi phiên. Sai thì bấm lại, nhận câu khác | Nhiệm vụ 3816 cần 10 Vỏ Sò, có 5 Khảo Quan. Cách này không kẹt |
| **T4** | 10 Khóm Hoa tầng 4: mỗi khóm cho mỗi người **1** Cỏ Bốn Lá mỗi phiên | Nhiệm vụ 3817 cần đúng 10 |
| **T5** | Chìa Khóa Vạn Năng 1996 (bán ở NPC 1037, 100.000 bạc): bấm bất kỳ cổng tầng 2 nào khi có chìa thì được hỏi dùng 1 chìa để qua thẳng | Vật phẩm đang bán mà chưa có tác dụng |
| **T6** | Thủ Lĩnh giả đưa **một mình người bấm** tới tầng 1–4 ngẫu nhiên. Cổng đã mở vẫn mở | Theo VPT. Không kéo cả nhóm |
| **T7** | Mỗi map 583–587 đặt một Vệ Sĩ đứng gần cổng. Phải thắng 2 lần (M11) | DB để cả 5 Vệ Sĩ ở map mẫu 200 |
| **T8** | Chỉ mở mức Thường ở Mê Huyễn. Không làm phần biến hình 180 giây | Như plan |

## 1. Quy định

Giữ nguyên mục 1 của `TASK_FIX80A.md`, thêm:
- **Kho Báu không được đổi hành vi.** Toàn bộ test `FIX_80A` phải xanh mà không sửa kỳ vọng. Chỉ được sửa test khi hàm đổi tên.
- Test luồng chính phải đi qua handler thật, dùng lại khung `newDTHarness`. Tách khung thành phần chung nếu cần.
- Mọi lần ghi tiến độ đi qua `MutateProgress`. Không gọi `MutateProgress` lồng nhau: khoá phiên không vào lại được.

## 2. Kết quả khảo sát

| # | Hiện trạng | Bằng chứng |
|---|---|---|
| 1 | Nhiều chỗ của khung phiên còn viết riêng cho Kho Báu: vào cửa, cổng, trả nhiệm vụ, bấm boss, nhận kết quả trận, câu báo thưởng | `h/npc/dungeon_entry.go`, `dungeon_battle.go`; `CheckAndUnlockGate`; `h/quest/dungeon_quest.go`; `h/instance/stage_playend.go`, `dungeon_rewards.go` |
| 2 | Cổng Lục Tiên và Mê Huyễn, Di Tích là **NPC bấm**, không phải cổng `SceneChange` | DB; `instancerun.Portals` |
| 3 | Tiến độ Mê Huyễn và Di Tích nằm trong RAM, theo từng nhân vật; trận đánh một mình | `app/instancerun/run.go`, `h/npc/instance_run.go` |
| 4 | Cửa 2513 không thu vé, đòi cấp 60 | `h/npc/instance_doors.go` |
| 5 | Vệ Sĩ 2501–2505, Hộ Vệ 2511 và 7 rương đang ở map mẫu 200, không có đội hình | DB |
| 6 | Trận 967 và 984 có cấp quái = 0, nên lấy cấp map là 60 | `BuildNPCTemplatesForCharacter` |
| 7 | Tỉ lệ rơi tính trên 50.000, nên 30% = 15.000 | `app/combat/rewards.go` |
| 8 | Bảng câu hỏi có 3.627 dòng, trong đó 99 dòng thiếu phương án C hoặc D và 3 dòng đáp án không phải A–D | DB |
| 9 | Flash không gỡ được NPC cho tới lần tải cảnh sau; H5 nhận cả danh sách | `h/scene/npc_filter.go` |

**Chuỗi Lục Tiên** (cấp 80–160, mỗi ngày một lần). Vé 1973 lấy từ nhiệm vụ 3812.

| Nhiệm vụ | Nhận → trả | Tầng trả | Cần | Nhận được |
|---|---|---|---|---|
| 3813 | 966 → 966 | 1 | Hạ 626 ×10, bắt 625 ×1, 1965 ×5 | Hoa 1981 |
| 3818 | 967 → 967 | 1 | Có 1998 mới nhận được; hạ 634 | Hoa 1977 (thêm bằng seed) |
| 3814 | 971 → 971 | 2 | Xong 3813 | — |
| 3815 | 971 → 977 | 3 | Xong 3814 | Hoa 1978 |
| 3816 | 977 → 977 | 3 | 1984 ×10 | Hoa 1982 |
| 3817 | 981 → 981 | 4 | 1985 ×10 | Hoa 1979 |
| 3820 | 983 → 983 | 5 | Đủ 5 hoa | Hoa 1997 |
| 3821 | 984 → 984 | 5 | 1997, hạ 633 | — |

Đã có sẵn, giữ nguyên: NPC 975 bán Vỏ Sò 1.000 bạc; NPC 1036 đổi 2 Nấm 1986 lấy 1 Vỏ Sò (3976) hoặc 1 Cỏ Bốn Lá (3978).

## A. Mở rộng khung phiên

**A1.** Bỏ phần viết cứng ở mục 2 dòng 1: mỗi phó bản khai báo cổng, trận, nhiệm vụ, thưởng; handler chỉ đọc khai báo. `FIX_81` phải thêm được phó bản mà không sửa handler chung. Đăng ký phó bản nào thì phó bản đó dùng ngay mọi chặn đã có (`ToMovable`, hồi nhóm, theo dấu, đổi kênh, hết giờ).

**A2. Cổng dạng NPC.** Kiểm phiên, đúng map, điều kiện, rồi dịch chuyển. Trưởng nhóm bấm thì kéo thành viên cùng phiên như cổng thường; thành viên bấm thì đi một mình.

**A3. Ẩn hiện NPC** theo tiến độ của **phiên**, thay cho bộ lọc theo nhân vật. Khi tiến độ đổi, đẩy danh sách cho mọi thành viên đang ở map đó.

**A4. Thưởng một lần mỗi ngày (M39).** Kiểm và ghi trong cùng một câu SQL khi đặt thưởng chờ, theo ngày của server. Người đã nhận hôm nay thì không có thưởng boss cuối, vẫn có thưởng thường của trận. Trước khi vào, báo tên người đã nhận hôm nay. Kho Báu không áp dụng.

**A5.** Dọn khoá thừa: `lockRun` không giữ lại khoá cho phiên đã kết thúc.

**Test A**
- 🔴 Hai phiên cùng một ngày: lần hai không có thưởng boss cuối. Hai trận kết thúc cùng lúc cũng chỉ một phần. Sang ngày mới thì nhận lại được.
- 🔴 Hai nhóm vào cùng lúc map 2003, và map 582: không thấy nhau, tiến độ riêng.
- Vào Lục Tiên và Di Tích: một người thiếu vé thì không ai mất vé.
- Toàn bộ test Kho Báu xanh.

## B. Lục Tiên Cảnh

**B1. Cổng**

| NPC | Đi tới | Điều kiện (T2) |
|---|---|---|
| 968 | 506 | 3813 |
| 970, 972, 994, 995, 1038 | 507 | Đã trả 3814, và là cổng đúng. Hoặc dùng chìa 1996 (T5) |
| 1039 | 508 | 3816 |
| 819 | 509 | 3817 |

- Cổng đúng bốc khi tạo phiên và lưu vào tiến độ. Bấm sai thì về điểm an toàn của map 506, cả nhóm cùng về nếu trưởng nhóm bấm. Tìm ra rồi thì cổng đó báo rõ là cổng đúng.
- Dùng chìa: trừ 1 chìa của người bấm rồi mới đi. Lỗi thì trả lại chìa.

**B2. Khảo Quan** 973, 996, 997, 1002, 1003 (T3). Chỉ hỏi người đang làm 3816.
- Dùng `onList` với 4 lựa chọn. Câu hỏi lưu ở server; **không gửi đáp án** trong nhãn hay mã hàm. Mỗi câu chỉ trả lời một lần.
- Bỏ các dòng thiếu phương án hoặc đáp án sai.
- Đã thưởng ở cả 5 Khảo Quan mà vẫn thiếu Vỏ Sò (do làm mất) thì cho trả lời tiếp.

**B3. Khóm Hoa** 976, 978, 979, 980, 982, 998, 1004, 1005, 1045, 1046 (T4). Chỉ cho người đang làm 3817 và còn thiếu. Không cần găng, không tốn MP. `OnProductReady` phải từ chối 10 NPC này. Làm mất cỏ thì cho hái lại.

**B4. Boss**
- 967: đánh khi có người trong đội đang làm 3818.
- 984: đánh khi trưởng nhóm đang làm hoặc đã trả 3821 hôm nay. NPC 984 vẫn phải nhận và trả được nhiệm vụ 3821.
- 993, 999, 1000, 1001: theo T6.

**B5. Rời:** NPC 966 (tầng 1) và 983 (tầng 5) thêm "Rời phó bản", về map 35. Vẫn vào được phần nhiệm vụ.

**B6. Seed**
- Bảng rơi: quái 626 rơi 1998 ×1, khoá, `rate` 15.000, `qid` −1.
- Thưởng nhiệm vụ: 3818 nhận 1977 ×1, khoá.

**Test B**
- 🔴 Bấm 968 khi chưa trả 3813: vẫn ở 505. Tương tự 1039 và 819.
- 🔴 Trong 5 cổng tầng 2 đúng một cổng đi được; nạp lại phiên từ DB thì cổng đúng không đổi. Hai phiên có thể khác nhau.
- 🔴 Có 1998 thì nhận được 3818, thắng 967, trả nhiệm vụ nhận 1977.
- 🔴 Hái đủ 10 khóm được 10 cỏ, không ra Xuất Vân Hồi Phù; hái lại khóm cũ thì không được.
- Trả lời đúng, sai, gửi lại câu cũ, gửi mã lựa chọn lạ. Nội dung gửi client không chứa đáp án.
- Bấm Thủ Lĩnh giả: chỉ người bấm bị đưa đi, vẫn trong phiên.
- Đi trọn từ NPC 969 tới khi nhận thưởng 984.

## C. Mê Huyễn Động

- Chuyển toàn bộ sang phiên. Thứ tự: 1619 → cổng 1620; 1621 và 1622 → 1624 → NPC ra 1626.
- Trận dùng `StartStageBattle`, cả nhóm cùng đánh, chỉ số theo M36.
- Quái 1008 rơi 10 Hoa Linh Hồn cho **một** người, mà nhiệm vụ 5242 cần 20 mỗi người. Vì vậy 1621 và 1622 được đánh lại khi có người trong đội đang làm 5242 và còn thiếu hoa.
- NPC ra 1617, 1618, 1626 về map 33 như hiện nay.

**Test C**
- 🔴 Thắng 1621, dựng lại dịch vụ từ DB, vào lại: chỉ còn phải hạ 1622.
- 🔴 Nhóm 3 người bấm 1619: cả 3 vào cùng trận và được tính quái 1005.
- Nhóm 2 người cùng làm 5242: đánh lại tới khi cả hai đủ 20 hoa, sau đó bị từ chối.
- Thắng 1624: thưởng đúng một phần.

## D. Thám Hiểm Di Tích

**D1. Vào:** 1 vé 6104 mỗi người, cấp 50. Sửa luôn câu giới thiệu đang ghi cấp 60. NPC ra 2486 và 2512 về map 42.

**D2. Tầng 582:** giữ 5 Quái Nguyên Tố, 5 bia, cổng 2487. Tiến độ và bia theo phiên. Mỗi quái cho **mỗi người trong đội** 1 viên đá như hiện nay; người vào trận mà túi đầy thì được đánh lại.

**D3. Vệ Sĩ và cổng (T7, M11)**

| Map | Cổng | Vệ Sĩ | Đặt tại | Quái chính, cấp | Quái kèm 2208 ×2, cấp |
|---|---|---|---|---|---|
| 583 | 2492 | 2501 | 911, 245 | 2197, 65 | 63 |
| 584 | 2493 | 2502 | 1702, 1232 | 2198, 66 | 64 |
| 585 | 2496 | 2503 | 603, 1411 | 2199, 67 | 65 |
| 586 | 2499 | 2504 | 649, 291 | 2200, 68 | 66 |
| 587 | 2507 | 2505 | 965, 510 | 2201, 69 | 67 |

- Đếm số lần thắng theo phiên. Lần đầu báo "Còn 1 Vệ Sĩ nữa". Đủ 2 thì cổng mở, không đánh lại.
- Toạ độ này mình tính trên đường thẳng từ điểm an toàn tới cổng. DB không có dữ liệu ô đi được của các map này, nên **chưa chắc đi tới được**; phải kiểm khi chơi thử.

**D4. Hộ Vệ Hành Lang 2511:** đặt ở 584 (1638, 614), quái 2214 cấp 70. Đánh một lần mỗi phiên. Thắng thì mỗi người có 30% nhận phần bạc khoá như một rương (M37).

**D5. Rương:** mỗi người mở mỗi rương một lần mỗi phiên, nhận bạc khoá `CalcClassQuestMoney(cấp, 0)`. Ghi dấu đã mở trước rồi mới cộng bạc; cộng lỗi thì gỡ dấu.

| Rương | Map | Toạ độ | Điều kiện |
|---|---|---|---|
| 2488 | 583 | 724, 233 | — |
| 2491 | 584 | 1501, 633 | — |
| 2489 | 585 | 480, 1431 | — |
| 2497 | 585 | 560, 1510 | — |
| 2490 | 586 | 920, 243 | — |
| 2506 | 587 | 728, 1523 | — |
| 2510 | 588 | 960, 630 | Đã hạ 2508 và 2509 |

Toạ độ 2491, 2511 và 2497 là số gốc trong DB; map và các toạ độ khác là mình đặt.

**D6. Tầng 588:** 2508 và 2509 đánh theo thứ tự nào cũng được, đủ cả hai thì hiện 2512. Thưởng cuối phát khi thắng 2509.

**D7. Seed:** đổi `pos_map_id` và toạ độ cho 5 Vệ Sĩ, 2511 và 7 rương; thêm đội hình cho 2501–2505 và 2511. Trước khi đổi, tìm trong code xem có chỗ nào dùng các NPC này ở map 200 không và ghi kết quả vào báo cáo.

**Test D**
- 🔴 Không có vé thì không vào.
- 🔴 Bấm cổng 2492 khi mới thắng Vệ Sĩ 0 hoặc 1 lần: vẫn ở 583. Thắng 2 lần thì qua.
- 🔴 Mở một rương hai lần, kể cả hai lần sát nhau: chỉ nhận một lần.
- Thắng Quái Nguyên Tố khi một người đầy túi. Đi trọn từ 2513 tới 2512.

## E. Dọn và tài liệu

- Xoá `app/instancerun` khi không còn nơi nào dùng. Nếu còn thì ghi rõ ai dùng.
- Seed `zzz_fix80b_dungeons.sql`, thêm vào `auto_apply_seeds.txt`, chạy lại nhiều lần được. Mã dòng mới cố định và không trùng dòng có sẵn.
- Cập nhật `docs/memory/dungeon-runs.md`; `docs/memory/instance-runs.md` chuyển phần còn đúng sang file kia rồi trỏ link; thêm một dòng ở `docs/CHANGELOG_FIXES.md`.
- In vào báo cáo bảng chỉ số trước và sau M36 của mọi trận, tính từ dữ liệu thật.

## 3. Không làm trong đợt này

- Mức Dễ, Khó và biến hình của Mê Huyễn. Đồng hồ đếm ngược. Shop 110 bán 6105–6114 giữ nguyên.
- Các phó bản của `FIX_81`.

## 4. Kiểm trước khi nộp

Như mục 4 của `TASK_FIX80A.md`. Phần A, B, C, D, E mỗi phần một commit cục bộ, không `git push`. Tự review, ghi báo cáo, rồi dừng chờ người dùng xác nhận.

## 5. Người dùng chơi thử sau khi PASS

1. Lục Tiên: bắt Phù Thủy Hắc Ám 625, xem tỉ lệ rơi Nhẫn 1965; trả lời Khảo Quan; tìm cổng tầng 2; bấm nhầm Thủ Lĩnh giả.
2. Mê Huyễn: đi trọn theo nhóm, tắt game giữa chừng rồi vào lại.
3. Di Tích: xem Vệ Sĩ, Hộ Vệ và 7 rương có đứng ở chỗ đi tới được không.
4. Mỗi boss: ghi cấp, số người, số hiệp, máu còn lại để chỉnh M36.
5. Vào lần hai trong ngày: không có thưởng boss cuối, có báo trước.
