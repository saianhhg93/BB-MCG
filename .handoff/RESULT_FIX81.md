# RESULT `FIX_81`: Lang Huyệt, Liệt Diễm Thâm Uyên, Quỷ Hút Máu

**Nền:** `78b0facd`. **HEAD:** `971e9d9b`. Chưa `git push`. `git status` chỉ còn `.handoff/`.
**Trạng thái:** xong A → E, `mcgame-server` đã dựng lại lúc 22:49 ngày 27/12/2026. Chờ bạn xác nhận trước khi sang `FIX_82`.

## 1. Đồng bộ lịch sử migration

- Dựng một DB tạm từ các file migration rồi so với DB đang chạy. Chỉ có 6 hàm khác nhau, và khác duy nhất ở ký tự xuống dòng CR.
- Cả 11 file đã có đủ trong DB, nên đã chạy `migration repair --status applied` cho đúng 11 phiên bản, từ `20261220013820` tới `20261227150148`. Bảng lịch sử giờ có 108 dòng. Không đụng dữ liệu game.
- **Vẫn chưa dùng được `make game up`.** `supabase db push --dry-run` còn báo 4 file cũ hơn chưa ghi lịch sử, nằm ngoài phạm vi bạn giao nên mình chưa động vào:

| Phiên bản | File |
|---|---|
| `20261216032011` | `add_admin_email_connithg` |
| `20261216121750` | `list_gift_boxes_fn` |
| `20261216142703` | `feat_03_mail_auction_functions` |
| `20261217044404` | `feat_12_login_by_id_or_email` |

Phép so ở trên không thấy lệch nào thuộc 4 file này.

## 2. Commit

| Phần | Commit | Nội dung |
|---|---|---|
| A | `3adb4191` | NPC riêng từng phiên, kiểm việc trước khi trả nhiệm vụ, bảng `M40` |
| B | `4d397ebb` | Liệt Diễm Thâm Uyên |
| C | `84fe1ae3` | Quỷ Hút Máu, ba độ khó |
| C, sửa test | `ee5c3283` | Xem ghi chú dưới bảng |
| D | `4bb85367` | Lang Huyệt |
| E, tự review | `e5b7d7a3` | Giữ thưởng theo độ khó khi lưu tiến độ lỗi |
| E, test | `c653f64a` | Test cho các luật gỡ ra mà chưa test nào bắt được |
| E, tài liệu | `971e9d9b` | `dungeon-runs.md`, `PROJECT_KNOWLEDGE_BASE.md`, `CHANGELOG_FIXES.md` |

Phần C đã commit khi còn một test đỏ vì mình không chặn commit theo kết quả test. Lỗi chủ yếu ở cách test dựng túi đồ. `ee5c3283` sửa test đó.

Tự review tìm ra một lỗi thật: ở Quỷ Hút Máu, nếu DB lỗi đúng lúc lưu trận boss cuối thì người chơi mức Khó chỉ nhận thưởng mức Dễ. Đã có test đỏ trước, sửa xong thì xanh.

## 3. Test đỏ trước, xanh sau

- **Trên bản sao của `78b0facd`:** cả 16 nhiệm vụ (`3986–3992`, `5185–5188`, `5448–5452`) đều trả được ngay khi chưa làm gì. Bây giờ đều bị chặn tới khi phiên làm xong việc.
- **Các test còn lại của `FIX_81`** không biên dịch được trên nền cũ vì chưa có hàm, nên không tính là bằng chứng đỏ. Mình kiểm chúng bằng cách gỡ thử.

**Gỡ thử 31 luật** trong bản sao ngoài kho. Lần đầu có 8 luật gỡ ra mà test vẫn xanh, mình thêm hoặc siết test cho cả 8. Một lần gỡ khác bị lỗi biên dịch nên viết lại cách gỡ. Giờ cả 31 đều đỏ khi gỡ:

| Nhóm | Luật đã gỡ thử |
|---|---|
| Nhiệm vụ | Phải làm xong việc mới trả được |
| Bấm NPC | Từ chối mã gốc; từ chối script đánh và script mở cổng từ xa; mã NPC gắn với phiên |
| NPC nhiều bản sao | Mỗi bản sao tính một lần; không hái hai lần |
| Totem | Hạn 5 phút; số cần theo số người (gỡ hai kiểu); có người rời nhóm thì tính lại |
| Ảo ảnh | Tối đa thêm 9; biến mất khi hạ con thật |
| Trận | Sói Yêu Quái phải hạ 2 lần; chỉ trả thưởng ở lần cuối; hai phong ấn của Quỷ Hút Máu; cổng 1071 cần cả hai phía |
| Độ khó | Chỉ số; thưởng; giữ mức đã chọn qua bước xác nhận |
| Dê Sói | Đúng bản đồ; một lần mỗi trận; thua hoặc bỏ chạy không tính |
| Thưởng cuối | Một lần mỗi ngày, cả ba phó bản |
| Hiển thị | Chờ hết trận; gửi bù sau trận; không báo người ở tầng khác |
| Túi đầy | Bấm phong ấn thì nhận vật phẩm còn nợ |

## 4. Kiểm chứng

| Việc | Kết quả |
|---|---|
| `gofmt` các file đã đổi, `go vet ./...` | Sạch |
| `go test ./...` | 160 gói đạt, 0 lỗi, chạy thành hai nửa song song |
| `-race -count=1`, 13 gói liên quan | Đạt |
| `make build` | Đạt |
| `supabase db diff --schema player` | `FIX_81` không có migration. Còn lệch CR ở hai hàm cũ `consume_item_daily_use`, `refund_item_daily_use` |
| Dựng lại `mcgame-server` | Chạy. Log khởi động không có lỗi, chỉ có cảnh báo `ADMIN_DASHBOARD_SECRET` đang để giá trị mặc định, có từ trước |
| File Go mới | Đều ≤ 400 dòng, không comment trong thân hàm |

**Seed `zzz_fix81_dungeons.sql`:** đã đăng ký trong `auto_apply_seeds.txt`.

| Việc | Lần đầu | Chạy lại (2 lần) |
|---|---|---|
| Xoá dòng rơi vật phẩm 2825 của nhiệm vụ 5185 | 2 dòng | 0 |
| Tỉ lệ gặp quái ở map 512 | 6 dòng | 0 |

## 5. Bảng chỉ số `M40`

Tính từ DB thật. Chỉnh số ở một file: `internal/application/dungeonrun/balance_m40.go`. Mức 1, 2, 3 là Dễ, Thường, Khó.

| Phó bản | Mức | NPC | Tên quái | Cấp | HP | Công | Công phép | Thủ | Thủ phép | Kèm (SL × HP / công) |
|---|---|---|---|---|---|---|---|---|---|---|
| Trở Về Lang Huyệt | 1 | 1052 | Binh Lính Tộc Sói 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1053 | Tư Tế Sói 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1054 | Binh Lính Tộc Sói 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1055 | Tư Tế Sói 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1058 | Totem Hỏa Cận Vệ 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1059 | Totem Thủy Cận Vệ 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1060 | Totem Quang Cận Vệ 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1061 | Totem Địa Cận Vệ 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1062 | Totem Phong Cận Vệ 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1063 | Sói Phù Thủy 【Lang Động】 | 100 | 47903 | 1102 | 818 | 1483 | 1544 | 4 × 14370 / 551 |
| Trở Về Lang Huyệt | 1 | 1064 | Sói Phù Thủy 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Trở Về Lang Huyệt | 1 | 1065 | Sói Yêu Quái 【Lang Động】 | 100 | 59878 | 1259 | 935 | 1483 | 1544 | 4 × 17963 / 629 |
| Trở Về Lang Huyệt | 1 | 1066 | Sói Yêu Quái 【Lang Động】 | 100 | 35927 | 944 | 701 | 1483 | 1544 | 2 × 10778 / 472 |
| Liệt Diễm Thâm Uyên | 1 | 1562 | Lính Hộ Vệ 【Liệt Diễm Tầng 1】 | 90 | 30316 | 874 | 642 | 1384 | 1443 | 2 × 9094 / 437 |
| Liệt Diễm Thâm Uyên | 1 | 1565 | Lính Tuần Tra 【Liệt Diễm Tầng 2】 | 90 | 30316 | 874 | 642 | 1384 | 1443 | 2 × 9094 / 437 |
| Liệt Diễm Thâm Uyên | 1 | 1566 | Carl 【BOSS Liệt Diễm 2】 | 90 | 40422 | 1020 | 749 | 1384 | 1443 | 4 × 12126 / 510 |
| Liệt Diễm Thâm Uyên | 1 | 1569 | Cuồng Ma Liệt Diễm 【Liệt Diễm Tầng 3】 | 90 | 30316 | 874 | 642 | 1384 | 1443 | 2 × 9094 / 437 |
| Liệt Diễm Thâm Uyên | 1 | 1578 | Mamun 【BOSS Liệt Diễm 3】 | 90 | 40422 | 1020 | 749 | 1384 | 1443 | 4 × 12126 / 510 |
| Liệt Diễm Thâm Uyên | 1 | 1581 | Abate 【BOSS Liệt Diễm 4】 | 90 | 50528 | 1166 | 856 | 1384 | 1443 | 4 × 15158 / 583 |
| Liệt Diễm Thâm Uyên | 1 | 1582 | Phù Thủy Liệt Diễm 【Liệt Diễm Tầng 4】 | 90 | 30316 | 874 | 642 | 1384 | 1443 | 2 × 9094 / 437 |
| Quỷ Hút Máu | 1 | 1732 | Muỗi Tiểu Binh (Giáp) | 120 | 48442 | 1084 | 819 | 1683 | 1746 | 2 × 14532 / 542 |
| Quỷ Hút Máu | 2 | 1732 | Muỗi Tiểu Binh (Giáp) | 120 | 72663 | 1626 | 1228 | 1683 | 1746 | 2 × 21798 / 813 |
| Quỷ Hút Máu | 3 | 1732 | Muỗi Tiểu Binh (Giáp) | 120 | 96884 | 2168 | 1638 | 1683 | 1746 | 2 × 29065 / 1084 |
| Quỷ Hút Máu | 1 | 1733 | Muỗi Tiểu Binh (Ất) | 120 | 48442 | 1084 | 819 | 1683 | 1746 | 2 × 14532 / 542 |
| Quỷ Hút Máu | 2 | 1733 | Muỗi Tiểu Binh (Ất) | 120 | 72663 | 1626 | 1228 | 1683 | 1746 | 2 × 21798 / 813 |
| Quỷ Hút Máu | 3 | 1733 | Muỗi Tiểu Binh (Ất) | 120 | 96884 | 2168 | 1638 | 1683 | 1746 | 2 × 29065 / 1084 |
| Quỷ Hút Máu | 1 | 1734 | Muỗi Tiểu Binh (Bính) | 120 | 48442 | 1084 | 819 | 1683 | 1746 | 2 × 14532 / 542 |
| Quỷ Hút Máu | 2 | 1734 | Muỗi Tiểu Binh (Bính) | 120 | 72663 | 1626 | 1228 | 1683 | 1746 | 2 × 21798 / 813 |
| Quỷ Hút Máu | 3 | 1734 | Muỗi Tiểu Binh (Bính) | 120 | 96884 | 2168 | 1638 | 1683 | 1746 | 2 × 29065 / 1084 |
| Quỷ Hút Máu | 1 | 1735 | Muỗi Tiểu Binh (Đinh) | 120 | 48442 | 1084 | 819 | 1683 | 1746 | 2 × 14532 / 542 |
| Quỷ Hút Máu | 2 | 1735 | Muỗi Tiểu Binh (Đinh) | 120 | 72663 | 1626 | 1228 | 1683 | 1746 | 2 × 21798 / 813 |
| Quỷ Hút Máu | 3 | 1735 | Muỗi Tiểu Binh (Đinh) | 120 | 96884 | 2168 | 1638 | 1683 | 1746 | 2 × 29065 / 1084 |
| Quỷ Hút Máu | 1 | 1736 | Muỗi Tướng Quân | 120 | 64589 | 1265 | 955 | 1683 | 1746 | 4 × 19376 / 632 |
| Quỷ Hút Máu | 2 | 1736 | Muỗi Tướng Quân | 120 | 96883 | 1897 | 1432 | 1683 | 1746 | 4 × 29064 / 948 |
| Quỷ Hút Máu | 3 | 1736 | Muỗi Tướng Quân | 120 | 129178 | 2530 | 1910 | 1683 | 1746 | 4 × 38753 / 1265 |
| Quỷ Hút Máu | 1 | 1737 | Muỗi Quân Sư | 120 | 64589 | 1265 | 955 | 1683 | 1746 | 4 × 19376 / 632 |
| Quỷ Hút Máu | 2 | 1737 | Muỗi Quân Sư | 120 | 96883 | 1897 | 1432 | 1683 | 1746 | 4 × 29064 / 948 |
| Quỷ Hút Máu | 3 | 1737 | Muỗi Quân Sư | 120 | 129178 | 2530 | 1910 | 1683 | 1746 | 4 × 38753 / 1265 |
| Quỷ Hút Máu | 1 | 1740 | Muỗi Đại Vương | 120 | 64589 | 1265 | 955 | 1683 | 1746 | 4 × 19376 / 632 |
| Quỷ Hút Máu | 2 | 1740 | Muỗi Đại Vương | 120 | 96883 | 1897 | 1432 | 1683 | 1746 | 4 × 29064 / 948 |
| Quỷ Hút Máu | 3 | 1740 | Muỗi Đại Vương | 120 | 129178 | 2530 | 1910 | 1683 | 1746 | 4 × 38753 / 1265 |
| Quỷ Hút Máu | 1 | 1741 | Muỗi Đại Vương | 120 | 80737 | 1446 | 1092 | 1683 | 1746 | 4 × 24221 / 723 |
| Quỷ Hút Máu | 2 | 1741 | Muỗi Đại Vương | 120 | 121105 | 2169 | 1638 | 1683 | 1746 | 4 × 36331 / 1084 |
| Quỷ Hút Máu | 3 | 1741 | Muỗi Đại Vương | 120 | 161474 | 2892 | 2184 | 1683 | 1746 | 4 × 48442 / 1446 |

Thưởng boss cuối, mỗi ngày một lần, 10 vòng EXP và bạc khoá:

| Phó bản | EXP và bạc | 4673 (khoá) | 4913 | 50% nhận |
|---|---|---|---|---|
| Liệt Diễm | 150% | 2 | 8 | 5124 |
| Lang Huyệt | 200% | 2 | 10 | 5125 |
| Quỷ Hút Máu, mức Dễ | 200% | 3 | 12 | 5126 |

Mức Thường và Khó của Quỷ Hút Máu nhân thưởng với 125% và 150%, số lượng vật phẩm làm tròn xuống. Vì vậy 5126 vẫn là 1 viên ở mọi mức.

## 6. Tự chọn hoặc khác kế hoạch, và vì sao

1. **Cổng mở theo việc đã làm trong phiên,** không theo việc trả nhiệm vụ. Người đã làm nhiệm vụ trong ngày không bị kẹt.
2. **Nhiệm vụ 5185 đếm chung cả nhóm tới 30,** không gom vật phẩm vào túi. 10 khối pha lê cho 3 mỗi khối, hạ quái 954 hoặc 955 được thêm 1. Vì vậy mới xoá hai dòng rơi đồ.
3. **Lang Huyệt tầng 1 làm lần lượt:** Cận Vệ → 5 cây (4 hạt mỗi cây) → 15 gà → 10 nấm (3 mỗi khóm) → cổng.
4. **Dê Sói tăng từ 20% lên 80% lượt gặp ở map 512.** Giữ 20% thì đi một mình cần khoảng 80 trận, giờ còn khoảng 21. Nhóm ba người khoảng 8.
5. **Cổng xuống tầng 4 Lang Huyệt cần xong cả hai phía,** Đông (Sói Phù Thủy) và Tây (25 Dê Sói).
6. **Vật phẩm giải phong ấn không có nguồn trong dữ liệu.** Mình cho Muỗi Tiểu Binh Bính phát 3440, Đinh phát 3441, mỗi người một cái.
7. **Rương 1564, 1583, 1744, 1068** trả một vòng bạc Trị An, mỗi người một lần mỗi phiên.
8. **Quái đi kèm** trong mọi trận là mình chọn từ quái cùng phó bản.
9. **Totem hết hạn** được xét mỗi 30 giây, nên có thể hồi lại trễ tới 30 giây.
10. **Vị trí tự đặt** nằm ở mục 8, phần đường đi. Cổng 1070 trùng 1067 nên không dùng.

## 7. Chưa kiểm được

- **Chưa chơi thật.** Test kết thúc trận bằng lệnh, nên độ khó chưa được đo.
- **NPC xuất hiện và biến mất ngay trên màn hình:** server gửi đúng lệnh `onNpcOn`, `onNpcOff`, nhưng chưa thấy Flash và H5 vẽ nhiều bản sao của cùng một NPC.
- **Đường đi tới các vị trí tự đặt và hình nền các map.**
- **Trên Flash, thành viên đang theo nhóm không bấm được NPC** (client chặn). Mở rương và trả nhiệm vụ thì phải tạm rời nhóm, như `FIX_80B`.
- **Chưa làm:** lựa chọn "Tự động hoàn thành phụ bản" vẫn báo đang phát triển.

## 8. Mời bạn chơi thử

1. **Đi theo nhóm, một máy Flash và một máy H5:** hạ một Lính Hộ Vệ, xem nó có biến mất và cổng có hiện ra trên cả hai máy không.
2. **Đường đi:** thử tới các điểm mình tự đặt.

   | Map | Điểm (x, y) |
   |---|---|
   | 517 | Rương 1564 (1753, 481) |
   | 519 | 9 Cuồng Ma quanh (3095, 2034) |
   | 520 | Rương 1583 (2560, 1100) |
   | 510 | Cổng 1067 (2150, 310); cây, gà, nấm rải khắp map |
   | 511 | Cổng 1043 (2250, 570), cổng 1044 (600, 2330) |
   | 512 | Cổng về 926 (2050, 1290), cổng xuống 1071 (2320, 880) |
   | 514 | Rương 1068 (1210, 890) |

3. **Quỷ Hút Máu cả ba mức:** ghi cấp, số người, số hiệp, máu còn lại để chỉnh `M40`.
4. **Totem Lang Huyệt với 2–3 người:** hạ một con, chờ hơn 5 phút xem có hồi lại không.
5. **Tắt game giữa tầng rồi vào lại:** NPC đã hạ không được hiện lại.
6. **Vào lần hai trong ngày:** có báo trước, không có thưởng boss cuối.

## 9. Cần bạn quyết

Có cho mình đối chiếu từng file rồi ghi 4 migration cũ ở mục 1 là đã áp dụng không? Lệnh chỉ ghi vào bảng lịch sử, không đụng dữ liệu game.
