# RESULT `FIX_80B`: Lục Tiên Cảnh, Mê Huyễn Động, Thám Hiểm Di Tích

**Nền:** `9406ce5b`. **HEAD:** `78b0facd`. Chưa `git push`. `git status` chỉ còn `.handoff/`.
**Trạng thái:** xong A → E, `mcgame-server` đã dựng lại lúc 22:18 ngày 27/12/2026. Chờ bạn xác nhận trước khi sang `FIX_81`.

## 1. Commit

| Phần | Commit | Nội dung |
|---|---|---|
| A | `1e9c59ef` | Khung khai báo phó bản (cổng, trận, thao tác, NPC ẩn hiện, thưởng), thưởng boss cuối một lần mỗi ngày, migration `player.instance_daily_rewards` |
| B | `4cb2d5d6` | Lục Tiên Cảnh |
| C | `7a5907fb` | Mê Huyễn Động |
| D | `be01d925` | Thám Hiểm Di Tích, xoá `app/instancerun` |
| E | `78b0facd` | Test trên DB thật, bảng chỉ số, tài liệu, bỏ một chỗ gửi trùng danh sách NPC |

## 2. Test đỏ trước, xanh sau

- **Chạy trên bản sao của nền cũ:** 19 trong 21 test handler đầu tiên của ba phó bản đỏ. Ví dụ: không vé vẫn vào được 582, cổng 2492 cho qua khi chưa thắng Vệ Sĩ nào, rương trả 0 bạc, đánh được 967 và 984 khi chưa nhận nhiệm vụ.
- **Hai test không đỏ trên nền cũ:**
  - `TestMeHuyen_BossChangesReachEveryMemberOnBothClients`: hành vi vốn đã đúng, test để giữ.
  - `TestMeHuyen_ReloadKeepsBeatenGeneral`: lớp giả lập trên bản sao không lưu phiên nên không chứng minh được gì. Không tính là bằng chứng.
- **Test khung trong `app/dungeonrun`:** đỏ trên nền cũ chỉ vì chưa có hàm.
- **Bốn test thêm ở phần E** không chạy trên nền cũ. Ba test được kiểm bằng cách gỡ thử dưới đây; `TestLucTien_CollectedItemsFinishTheirQuests` thì chưa.

Gỡ thử từng luật trong một bản sao ngoài kho. Lần đầu, ba luật gỡ ra mà test vẫn xanh, nên mình viết thêm test. Giờ cả 10 đều đỏ khi gỡ:

| Luật bị gỡ | Test bắt được |
|---|---|
| Nhiệm vụ phải xong trong hôm nay | `TestLucTien_GatesWaitForLeaderQuests` và 2 test khác |
| Vệ Sĩ cần 2 lần thắng | `TestDiTich_GuardGateNeedsTwoWins`, `TestDiTich_FullTrip` |
| Thưởng cuối một lần mỗi ngày | `TestFix80B_FinalRewardOncePerDay`, `TestLucTien_LeaderQuestMenuFightAndDailyReward` |
| Hoàn bảo thạch khi khảm lỗi | `TestDiTich_SteleGivesTheStoneBackWhenNotSaved` (mới) |
| Rương chỉ trả một lần | `TestDiTich_ChestPaysEachMemberOnce` |
| Mỗi câu hỏi nhận một câu trả lời | `TestQuizDesk_EachQuestionTakesOneAnswer` (mới) |
| Danh sách NPC chờ hết trận | `TestMeHuyen_MemberStillInBattleGetsTheNPCListAtPlayEnd` (mới) |
| Giữ lại phần nợ khi túi đầy | `TestDiTich_FullBagGetsTheStoneInARematch` |
| Chỉ trưởng nhóm phát động trận | `TestMeHuyen_WholeGroupFightsAndGetsTheKill` |
| Chọn sai cổng thì về đầu tầng | `TestLucTien_OneRandomGateAndItSurvivesReload` |

## 3. Kiểm chứng

| Việc | Kết quả |
|---|---|
| `gofmt` các file đã đổi, `go vet ./...` | Sạch |
| `go test -count=1 ./...` | 160 gói đạt, 0 lỗi. Chạy thành hai nửa song song (`-p 2` và `-p 3`) thay cho một lệnh `-p 4` |
| `-race`, 12 gói phiên, trận, cảnh, nhóm, nhiệm vụ, DB | Đạt. Các gói đổi ở phần E chạy lại lần nữa |
| `make build` | Đạt |
| `supabase db diff --schema player` | Không lệch gì của `FIX_80B`. Còn hai hàm của `FIX_78` (`consume_item_daily_use`, `refund_item_daily_use`), có từ trước |
| Dựng lại `mcgame-server` | Chạy. Log khởi động không có lỗi, chỉ có cảnh báo `ADMIN_DASHBOARD_SECRET` đang để giá trị mặc định |
| File Go mới | Đều ≤ 400 dòng, không comment trong thân hàm |

**Seed `zzz_fix80b_dungeons.sql`**, số dòng trước → lần 1 → lần 2:

| Bảng | Trước | Lần 1 | Lần 2 |
|---|---|---|---|
| `data_tbl_npc_creature` | 2085 | 2101 | 2101 |
| Bảng rơi đồ | | 1679 | 1679 |
| Bảng thưởng nhiệm vụ | | 1443 | 1443 |
| `data_tbl_npc` | | 2015 | 2015 (`UPDATE 0`) |

Không có code Go nào dùng NPC 2488–2511 ở map 200, nên đổi map bằng seed là an toàn.

## 4. Bảng chỉ số M36

Tính từ DB thật bằng `TestFix80B_RealDBStatsTable`. SL là số quái trong đội hình. 967 và 984 theo cấp nhân vật, bảng lấy cấp 80.

| NPC | CID | Tên quái | Cấp | SL | HP | Công | Công phép | Thủ | Thủ phép |
|---|---|---|---|---|---|---|---|---|---|
| 967 | 634 | Phù Thủy Phương Đông 【Lục Tiên Cảnh】 | 80 | 1 | 20529→20529 | 974→974 | 1415→1415 | 2200→1320 | 2658→1594 |
| 967 | 653 | Thực Nhân Hoa Vương 【Lục Tiên Cảnh】 | 80 | 4 | 17785→6224 | 1544→231 | 6611→991 | 2160→216 | 18611→1861 |
| 967 | 654 | Sư Tử Vương Lục Châu 【Lục Tiên Cảnh】 | 80 | 5 | 28788→7197 | 1544→386 | 3367→841 | 2862→572 | 9331→1866 |
| 984 | 633 | Phù Thủy Tà Ác 【Lục Tiên Cảnh】 | 80 | 1 | 20529→41058 | 974→974 | 1415→1415 | 2200→1320 | 2658→1594 |
| 984 | 653 | Thực Nhân Hoa Vương 【Lục Tiên Cảnh】 | 80 | 4 | 17785→7114 | 1544→231 | 6611→991 | 2160→216 | 18611→1861 |
| 984 | 654 | Sư Tử Vương Lục Châu 【Lục Tiên Cảnh】 | 80 | 5 | 28788→10075 | 1544→432 | 3367→942 | 2862→572 | 9331→1866 |
| 1619 | 1005 | Vong Hồn Lởn Vởn 【3 BOSS chính Mê Huyễn】 | 55 | 1 | 222575→15580 | 7023→702 | 7589→758 | 10902→1090 | 15065→1506 |
| 1619 | 1009 | Mê Ảo Thụ Yêu 【3 BOSS đi theo Mê Huyễn】 | 53 | 2 | 560008→5600 | 12537→501 | 17649→705 | 20745→1037 | 26710→1335 |
| 1621 | 1008 | Cự Ma Chiến Tướng 【4 BOSS nhỏ Mê Huyễn】 | 58 | 1 | 642162→12843 | 16928→846 | 19455→972 | 21426→1285 | 35820→2149 |
| 1621 | 1007 | Cự Ma Tiểu Tướng 【4 BOSS đi theo Mê Huyễn】 | 56 | 2 | 64079→6407 | 4618→461 | 5803→580 | 5877→705 | 11426→1371 |
| 1622 | 1008 | Cự Ma Chiến Tướng 【4 BOSS nhỏ Mê Huyễn】 | 58 | 1 | 642162→12843 | 16928→846 | 19455→972 | 21426→1285 | 35820→2149 |
| 1622 | 1007 | Cự Ma Tiểu Tướng 【4 BOSS đi theo Mê Huyễn】 | 56 | 2 | 64079→6407 | 4618→461 | 5803→580 | 5877→705 | 11426→1371 |
| 1624 | 1006 | Cự Ma Mê Huyễn 【4 BOSS chính Mê Huyễn】 | 60 | 1 | 676294→20288 | 20816→832 | 20102→804 | 21699→1301 | 38897→2333 |
| 1624 | 1007 | Cự Ma Tiểu Tướng 【4 BOSS đi theo Mê Huyễn】 | 58 | 2 | 67596→6759 | 4760→571 | 5971→716 | 6048→725 | 11665→1399 |
| 2481 | 2213 | Quái Nguyên Tố | 60 | 1 | 254127→17788 | 9275→927 | 11841→1184 | 11258→1350 | 31990→3838 |
| 2482 | 2213 | Quái Nguyên Tố | 60 | 1 | 254127→17788 | 9275→927 | 11841→1184 | 11258→1350 | 31990→3838 |
| 2483 | 2213 | Quái Nguyên Tố | 60 | 1 | 254127→17788 | 9275→927 | 11841→1184 | 11258→1350 | 31990→3838 |
| 2484 | 2213 | Quái Nguyên Tố | 60 | 1 | 254127→17788 | 9275→927 | 11841→1184 | 11258→1350 | 31990→3838 |
| 2485 | 2213 | Quái Nguyên Tố | 60 | 1 | 254127→17788 | 9275→927 | 11841→1184 | 11258→1350 | 31990→3838 |
| 2501 | 2197 | Linh Trảo Thú | 65 | 1 | 7301→7301 | 509→509 | 603→603 | 866→866 | 1408→1408 |
| 2501 | 2208 | Hỏa Diệm Vệ | 63 | 2 | 10598→6358 | 947→757 | 904→723 | 1822→1457 | 3135→2508 |
| 2502 | 2198 | Hổ Hư Không | 66 | 1 | 7475→7475 | 517→517 | 613→613 | 879→879 | 1429→1429 |
| 2502 | 2208 | Hỏa Diệm Vệ | 64 | 2 | 10858→6514 | 962→769 | 919→735 | 1850→1480 | 3181→2544 |
| 2503 | 2199 | Lục Dị Linh Hỏa | 67 | 1 | 7651→7651 | 525→525 | 622→622 | 892→892 | 1450→1450 |
| 2503 | 2208 | Hỏa Diệm Vệ | 65 | 2 | 11121→6672 | 977→781 | 933→746 | 1878→1502 | 3228→2582 |
| 2504 | 2200 | Gấu Đại Địa | 68 | 1 | 7829→7829 | 532→532 | 631→631 | 906→906 | 1471→1471 |
| 2504 | 2208 | Hỏa Diệm Vệ | 66 | 2 | 11386→6831 | 991→792 | 947→757 | 1906→1524 | 3274→2619 |
| 2505 | 2201 | Ma Linh Tử | 69 | 1 | 8008→8008 | 540→540 | 640→640 | 919→919 | 1492→1492 |
| 2505 | 2208 | Hỏa Diệm Vệ | 67 | 2 | 11654→6992 | 1006→804 | 961→768 | 1934→1547 | 3321→2656 |
| 2508 | 2203 | Hỏa Diệm Lãnh Chúa | 75 | 1 | 478302→19132 | 12714→1017 | 14787→1182 | 15254→1220 | 41247→3299 |
| 2508 | 2208 | Hỏa Diệm Vệ | 72 | 2 | 13033→7819 | 1080→648 | 1032→619 | 2073→1036 | 3553→1776 |
| 2509 | 2209 | Viêm Ma Tử | 75 | 1 | 955436→19108 | 22848→913 | 27415→1096 | 23743→1187 | 79921→3996 |
| 2509 | 2212 | Viêm Ma Vệ | 72 | 2 | 13033→7819 | 1080→648 | 1032→619 | 2073→1036 | 3553→1776 |
| 2511 | 2214 | Bảo Vệ Hành Lang | 70 | 1 | 429450→21472 | 12132→1091 | 14173→1275 | 14634→1463 | 40531→4053 |

## 5. Khác với TASK và vì sao

1. **EXP đội hình mới do mình chọn:** Vệ Sĩ và 2511 là 6000, quái phụ 3000. TASK không ghi số và dữ liệu gốc không có.
2. **Migration chỉ giữ phần của `FIX_80B`.** `supabase db diff` kéo theo 6 hàm cũ không liên quan nên mình cắt ra.
3. **Dựng lại bằng `docker compose up -d --build mcgame-server`** như `FIX_80A`, không dùng `make game up`. Lý do ở mục 6.
4. **Chìa Khóa Vạn Năng** cho qua cổng đúng lần đó, không đánh dấu cổng đã mở.
5. **Bảo thạch nguyên tố** phát ra không khoá, giữ như cũ.

Một sự cố khi làm: mình chạy `gofmt -w` lên cả thư mục và đổi khoảng 266 file ngoài phạm vi. Các file đó đều sạch theo git trước đó, đã trả lại nguyên trạng và không vào commit nào.

## 6. Cần bạn quyết: lịch sử migration

DB đang chạy chỉ ghi nhận migration tới `20261219163613`. 11 file sau đó đã có trong DB nhưng chưa được ghi vào lịch sử, từ `20261220013820` tới bản của `FIX_80B`. `make game up` sẽ thử chạy lại chúng và nhiều khả năng dừng ở file tạo bảng đã có sẵn. Mình chưa chạy thử và chưa sửa.

Cách sửa: `supabase migration repair --status applied` cho 11 phiên bản đó. Lệnh chỉ ghi vào bảng lịch sử, không đụng dữ liệu game. Trước khi ghi, mình sẽ đối chiếu từng file xem nội dung đã có đủ trong DB chưa.

## 7. Chưa kiểm được và giới hạn

- **Chưa chơi thật.** Test dùng handler thật và dữ liệu thật nhưng kết thúc trận bằng lệnh, nên độ khó của boss chưa được đo.
- **Toạ độ NPC ở Di Tích** là mình đặt. Chưa biết có đi tới được không.
- **Hình nền 505–509, 582–588, 2003–2004:** chưa xác nhận được. Tên file đã băm, và cách tra của mình không tìm ra cả map 33 đang chạy bình thường.
- **Thành viên không phải trưởng nhóm trên Flash** không bấm được NPC khi đang theo nhóm (client chặn). Trả lời Khảo Quan, hái hoa, mở rương, trả nhiệm vụ thì phải tạm rời nhóm trước.
- **Quái đã hạ trên Flash** vẫn hiện tới khi tải lại cảnh. Bấm vào chỉ có thông báo.
- **Cửa vào không kiểm nhân vật có đứng cạnh NPC không.** Cửa nào trong game cũng vậy từ trước. Client bị sửa có thể vào từ xa, nhưng vẫn phải đủ cấp và mất vé.
- **Lỗi hiếm có từ trước:** nếu câu đọc nhiệm vụ theo ngày bị lỗi DB, hệ thống dùng danh sách không có ngày, nên cổng có thể mở nhờ nhiệm vụ của hôm trước. Chưa sửa.
- **Chưa làm:** rương 1625, NPC 1623 (Mê Huyễn), NPC 2494 (Di Tích).

## 8. Mời bạn chơi thử

1. **Kho Báu:** vào, qua một cổng, đánh một boss, để chắc phần A không làm hỏng.
2. **Lục Tiên:** bắt Phù Thủy Hắc Ám 625, xem tỉ lệ rơi Nhẫn 1965. Trả lời Khảo Quan, tìm cổng tầng 2, bấm nhầm Thủ Lĩnh giả.
3. **Mê Huyễn:** đi theo nhóm, tắt game giữa chừng rồi vào lại.
4. **Di Tích:** xem Vệ Sĩ, Hộ Vệ và 7 rương có đi tới được không.

   | Map | NPC (x, y) |
   |---|---|
   | 583 | Rương 2488 (724, 233), Vệ Sĩ 2501 (911, 245) |
   | 584 | Rương 2491 (1501, 633), Vệ Sĩ 2502 (1702, 1232), Hộ Vệ 2511 (1638, 614) |
   | 585 | Rương 2489 (480, 1431), rương 2497 (560, 1510), Vệ Sĩ 2503 (603, 1411) |
   | 586 | Rương 2490 (920, 243), Vệ Sĩ 2504 (649, 291) |
   | 587 | Vệ Sĩ 2505 (965, 510), rương 2506 (728, 1523) |
   | 588 | Rương 2510 (960, 630) |

5. **Mỗi boss:** ghi cấp, số người, số hiệp, máu còn lại để chỉnh M36.
6. **Vào lần hai trong ngày:** có báo trước, không có thưởng boss cuối.
