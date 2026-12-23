# Báo Cáo Kỹ Thuật - FIX_44 (2026-12-23)

Cấu hình đúng phần thưởng cho 6 nhóm túi quà tân thủ, học bổng, vũ khí và trang bị theo nghề, cho Flash và H5. Không đổi schema.

**Phạm vi kiểm tra:** unit test, race test, seed chạy 2 lần trên database thật và khởi động container. Chưa bấm thử trên client Flash/H5 thật.

## 1. Hiện tượng

| Nhóm | ID túi | Tên túi | Phần thưởng sau khi sửa |
|---:|---:|---|---|
| 1 | 996 | Túi Quà Vũ Khí Trác Việt | 1 vũ khí cấp 10: 90% Trác Việt Tím, 10% Trác Việt Cam |
| 2 | 997 | Túi Quà Vật Phẩm Thăng Cấp Nhanh | Đủ 3 sách `1140`, `329`, `2056`, mỗi loại 1 cuốn |
| 3 | 845 | Túi Quà Học Bổng | 1000 Kim Phiếu |
| 4 | 1068 / 1069 | Túi Quà Ta Muốn Cấp 20 / Cấp 30 | Trọn bộ 12 món theo nghề, màu Cam, mỗi món quay phẩm chất riêng |
| 5 | 1106 | Tặng Phẩm Tân Thủ | 1000 Kim Phiếu |
| 5 | 1107 | Tặng Phẩm Thành Viên Mới Cấp 5 | 1000 Kim Phiếu |
| 6 | 1108 / 1109 / 1110 | Tặng Phẩm Thành Viên Mới Cấp 10 / 20 / 30 | Trọn bộ 12 món theo nghề, Trác Việt Tím |

Trước khi sửa, 9 túi (tất cả trừ `996`) dùng nội dung mặc định của FIX_43. Túi `996` phát trang bị màu trắng, lẫn cả trang sức và vũ khí cấp 110, không phải vũ khí cấp 10. Ngoài ra, ba cuốn sách của nhóm 2 dùng xong là mất mà không có tác dụng gì.

## 2. Nguyên nhân gốc rễ

1. **Dữ liệu:** mô tả của các túi này không ghi rõ vật phẩm nên tool FIX_43 xếp chúng vào nhóm mặc định.
2. **Bộ quay thưởng** không biết quay phẩm chất riêng cho từng món, cũng không biết từ chối nhân vật chưa có nghề.
3. **Cột `quality` của trang bị lệch một bậc màu:** đường phát thưởng cũ hiện chất lượng 16 thành tím thay vì cam, và không quay chỉ số cho món đồ.
4. **Sách loại 500** chỉ có nhánh dịch chuyển (Mật Đạo). Server cũng chưa đọc buff nhân EXP, gặp địch liên tục và đầy quái ở bất kỳ đâu.
5. Hai thuộc tính 24 và 25 của buff X3 trùng số với Máu tối đa và Nội lực tối đa ở server. Bật buff mà không loại trừ thì nhân vật được cộng 300% máu thay vì EXP.

## 3. Giải pháp

### 3.1 Mã phẩm chất và màu

Theo client: màu = `ceil(q/5)`, tiền tố = `((q-1) % 5) + 1`.

| `q` | Tên hiển thị | `color` gửi client | `preNameType` | `ColorCode` trong DB |
|---:|---|---:|---:|---:|
| 15 | Trác Việt Tím | 3 | 5 | 4 |
| 16 | Bình Thường Cam | 4 | 1 | 5 |
| 17 | Cường Hóa Cam | 4 | 2 | 5 |
| 18 | Tinh Xảo Cam | 4 | 3 | 5 |
| 19 | Hoàn Mỹ Cam | 4 | 4 | 5 |
| 20 | Trác Việt Cam | 4 | 5 | 5 |

Kim Phiếu là `goldBind`: `type = 30`, `award_id = 4`, cùng cách túi `1277` "Túi Quà 1000 Kim Phiếu" đang dùng.

### 3.2 Quy tắc phát thưởng mới (`award_tier.go`)

- `tier_weights`: trọng số theo `q`, mỗi món quay riêng. Nhóm 1 là `15:9000, 20:1000`. Nhóm 4 là `16–19: 2250` mỗi bậc và `20: 1000`. Nhóm 6 luôn là 15.
- `class_only`: túi trang bị nhóm 4 và 6 từ chối nhân vật chưa chọn nghề, báo "Bạn cần chọn nghề trước khi mở túi quà này!" và giữ lại túi.
- `notice`: câu báo sau khi nhận thưởng.
- Món đồ đi qua đường phát thưởng nhiệm vụ, nên đúng màu và có quay chỉ số cùng 1–3 lỗ khảm.
- Kiểm tra đủ chỗ cho toàn bộ phần thưởng trước khi trừ túi: 3 ô với túi sách, 12 ô với bộ trang bị. Thiếu thì báo và giữ túi. Sách cộng dồn được vào chồng đang có thì không tính thêm ô.
- `charLocks` sẵn có chặn mở trùng; test bắn 16 yêu cầu song song chỉ nhận đúng một phần thưởng.

**Quy tắc chọn vũ khí cấp 10 (nhóm 1):** nhận vũ khí của nghề hiện tại. Nhân vật chưa có nghề nhận ngẫu nhiên 1 trong 6.

| Nghề | Vũ khí cấp 10 |
|---|---|
| Chiến Binh | Bát Lãng Trống `29` |
| Nhạc Công | Thực Mộc Cầm `143` |
| Danh Y | Bảo Thạch Trượng `35` |
| Xạ Thủ | Đơn Quản Cổ Hỏa Súng `41` |
| Thợ Săn | Thạch Đầu Bổng `14` |
| Hiệp Sĩ | Trường Đao `134` |

### 3.3 Ba cuốn sách 1 giờ

| ID | Tên | Buff | Tác dụng trên server |
|---:|---|---:|---|
| 1140 | Sách Tăng 3 Lần EXP (1 Giờ) | 762 X3 Exp | EXP sau trận của người đọc và pet của họ ×3, không ảnh hưởng đồng đội |
| 329 | Sách Gặp Địch Điên Cuồng (1 giờ) | 314 Gặp Địch | Mỗi lần kiểm tra khi di chuyển đều gặp quái; thắng cả buff tránh quái 313 |
| 2056 | Sách Gặp Đầy Quái (1 Giờ) | 1365 Mãn Quái | Trận gặp quái ngẫu nhiên có đủ 10 quái |

Đọc thêm sách cùng loại thì cộng dồn thời gian còn lại. Khi buff bật, client nhận `upLongBuff`.

### 3.4 Bộ trang bị theo nghề

Dữ liệu chia đồ theo bậc 10 cấp, không đặt cả bộ ở đúng một cấp: đai và ngọc trái ở cấp x5, mũ x6, giày x7, áo quần x8, nhẫn và vai x9, vũ khí x0. "Bộ cấp 20" vì vậy gồm các món cấp 15–20. Mỗi bộ có 12 món ở 12 vị trí, chỉ lấy đồ vĩnh viễn, không lấy "Trang Bị Ngắn Hạn". Trang sức dùng chung giữa các nghề: bản tấn công vật lý cho Chiến Binh, Thợ Săn, Hiệp Sĩ; bản phép cho Nhạc Công, Danh Y, Xạ Thủ.

| Cấp | Nghề | 12 món (ID) |
|---:|---|---|
| 10 | Chiến Binh | Thanh Đồng Khôi `2`, Thanh Đồng Đai `646`, Bát Lãng Trống `29`, Thanh Đồng Giáp `7`, Thanh Đồng Khố `6`, Kim Cương Khuyên `527`, Viên Thuẫn `8`, Thiết Quyền Hạng Liên `515`, Minh Thiền Giới Chỉ `521`, Thanh Đồng Hộ Kiên `681`, Long Mang `533`, Thanh Đồng Ngoa `711` |
| 10 | Nhạc Công | Khinh Bì Mão `545`, Khinh Bì Đai `640`, Thực Mộc Cầm `143`, Khinh Bì Y `576`, Khinh Bì Khố `606`, Tố Ngọc Hoàn `12`, Ni Cầm Cung `154`, Linh Long Hạng Liên `9`, Ngân Tiêu Giới Chỉ `4`, Khinh Bì Hộ Kiên `675`, Long Nha Tỏa `535`, Khinh Bì Ngoa `717` |
| 10 | Danh Y | Miên Bố Mão `551`, Miên Bố Đai `655`, Bảo Thạch Trượng `35`, Miên Bố Bào `588`, Miên Bố Khố `618`, Tố Ngọc Hoàn `12`, Kỳ Đảo Y Thư `55`, Linh Long Hạng Liên `9`, Ngân Tiêu Giới Chỉ `4`, Miên Bố Hộ Kiên `687`, Long Nha Tỏa `535`, Miên Bố Ngoa `729` |
| 10 | Xạ Thủ | Sa Nhung Khôi `557`, Sa Nhung Đai `649`, Đơn Quản Cổ Hỏa Súng `41`, Sa Nhung Y `582`, Sa Nhung Khố `612`, Tố Ngọc Hoàn `12`, Năng Lượng Hộ Uyển `3`, Linh Long Hạng Liên `9`, Ngân Tiêu Giới Chỉ `4`, Sa Nhung Hộ Kiên `693`, Long Nha Tỏa `535`, Sa Nhung Ngoa `723` |
| 10 | Thợ Săn | Tử Đằng Mão `570`, Tử Đằng Đai `667`, Thạch Đầu Bổng `14`, Tử Đẳng Y `600`, Tử Đằng Khố `630`, Kim Cương Khuyên `527`, Phân Chỉ Thủ `160`, Thiết Quyền Hạng Liên `515`, Minh Thiền Giới Chỉ `521`, Tử Đằng Hộ Kiên `705`, Long Mang `533`, Tử Đằng Ngoa `741` |
| 10 | Hiệp Sĩ | Hắc Đào Khôi `563`, Hắc Đào Đai `661`, Trường Đao `134`, Hắc Đào Giáp `594`, Hắc Đào Khố `624`, Kim Cương Khuyên `527`, Tinh Cương Chủy Thủ `10`, Thiết Quyền Hạng Liên `515`, Minh Thiền Giới Chỉ `521`, Hắc Đào Hộ Kiên `699`, Long Mang `533`, Hắc Đào Chiến Ngoa `735` |
| 20 | Chiến Binh | Tinh Thiết Khôi `72`, Tinh Thiết Đai `645`, Tây Qua Chuỳ `31`, Tinh Thiết Giáp `78`, Tinh Thiết Khố `91`, Long Ngân `528`, Ngạnh Mộc Thuẫn `50`, Nguyệt Chiến Hạng Liên `516`, Long Huyết Giới Chỉ `522`, Tinh Thiết Hộ Kiên `676`, Võ Sĩ Tâm `536`, Tinh Thiết Ngoa `712` |
| 20 | Nhạc Công | Nhạn Linh Mão `546`, Nhạn Linh Đai `639`, D Âm Cầm `144`, Nhạn Linh Y `577`, Nhạn Linh Khố `607`, Bàn Long Trụy `122`, Mã Vĩ Cầm Cung `155`, Lam Nha Hạng Liên `110`, Đan Tâm Giới Chỉ `117`, Nhạn Linh Hộ Kiên `682`, Si Tâm Thạch `128`, Nhạn Linh Ngoa `718` |
| 20 | Danh Y | Dương Bì Mão `552`, Dương Bì Đai `656`, Thất Sắc Trượng `36`, Dương Bì Bào `589`, Dương Bì Khố `619`, Bàn Long Trụy `122`, Học Giả Y Thư `56`, Lam Nha Hạng Liên `110`, Đan Tâm Giới Chỉ `117`, Dương Bì Hộ Kiên `688`, Si Tâm Thạch `128`, Dương Bì Ngoa `730` |
| 20 | Xạ Thủ | Tằm Tơ Khôi `558`, Tằm Tơ Đai `650`, Song Quản Hỏa Súng `42`, Tằm Tơ Y `583`, Tằm Tơ Khố `613`, Bàn Long Trụy `122`, Điện Từ Hộ Uyển `67`, Lam Nha Hạng Liên `110`, Đan Tâm Giới Chỉ `117`, Tằm Tơ Hộ Kiên `694`, Si Tâm Thạch `128`, Tằm Tơ Ngoa `724` |
| 20 | Thợ Săn | Hổ Bì Mão `571`, Hổ Bì Đai `668`, Kinh Cúc Bổng `15`, Hổ Bì Y `601`, Hổ Bì Khố `631`, Long Ngân `528`, Động Năng Thủ `161`, Nguyệt Chiến Hạng Liên `516`, Long Huyết Giới Chỉ `522`, Hổ Bì Hộ Kiên `706`, Võ Sĩ Tâm `536`, Hổ Bì Ngoa `742` |
| 20 | Hiệp Sĩ | Vân Thiết Khôi `564`, Vân Thiết Đai `662`, Thanh Phong Kiếm `49`, Vân Thiết Giáp `595`, Vân Thiết Khố `625`, Long Ngân `528`, Tam Lăng Chùy `149`, Nguyệt Chiến Hạng Liên `516`, Long Huyết Giới Chỉ `522`, Vân Thiết Hộ Kiên `700`, Võ Sĩ Tâm `536`, Vân Thiết Chiến Ngoa `736` |
| 30 | Chiến Binh | Hợp Kim Khôi `73`, Hợp Kim Đai `644`, Đại Mộc Chuỳ `30`, Hợp Kim Giáp `80`, Hợp Kim Khố `92`, Lãnh Thúy Linh `529`, Cường Kích Thuẫn `51`, Ngưng Huyết Hạng Liên `517`, Tử Tinh Giới Chỉ `523`, Hợp Kim Hộ Kiên `680`, Ngưng Lam Quyết `537`, Hợp Kim Ngoa `713` |
| 30 | Nhạc Công | Tinh Linh Mão `547`, Tinh Linh Đai `638`, Giả Âm Cầm `145`, Tinh Linh Y `578`, Tinh Linh Khố `608`, Bích Ngọc Linh `123`, Loan Mộc Cầm Cung `156`, Linh Uy Hạng Liên `111`, Tử Nguyệt Giới Chỉ `116`, Tinh Linh Hộ Kiên `683`, Bích Thủy Thái Cực `539`, Tinh Linh Ngoa `719` |
| 30 | Danh Y | Kim Ty Mão `553`, Kim Ty Đai `657`, Linh Cầu Pháp Trượng `37`, Kim Ty Bào `590`, Kim Ty Khố `620`, Bích Ngọc Linh `123`, Linh Vũ Y Kinh `64`, Linh Uy Hạng Liên `111`, Tử Nguyệt Giới Chỉ `116`, Kim Ty Hộ Kiên `689`, Bích Thủy Thái Cực `539`, Kim Ty Ngoa `731` |
| 30 | Xạ Thủ | Nộ Đào Khôi `559`, Nộ Đào Đai `651`, Tụ Năng Lôi Xạ Súng `47`, Nộ Đào Y `584`, Nộ Đào Khố `614`, Bích Ngọc Linh `123`, Phù Ma Hộ Uyển `68`, Linh Uy Hạng Liên `111`, Tử Nguyệt Giới Chỉ `116`, Nộ Đào Hộ Kiên `695`, Bích Thủy Thái Cực `539`, Nộ Đào Ngoa `725` |
| 30 | Thợ Săn | Đại Địa Mão `572`, Đại Địa Đai `669`, Lang Nha Bổng `139`, Đại Địa Y `602`, Đại Địa Khố `632`, Lãnh Thúy Linh `529`, Thiểm Linh Thủ `162`, Ngưng Huyết Hạng Liên `517`, Tử Tinh Giới Chỉ `523`, Đại Địa Hộ Kiên `707`, Ngưng Lam Quyết `537`, Đại Địa Ngoa `743` |
| 30 | Hiệp Sĩ | Phá Ma Khôi `565`, Phá Ma Đai `663`, Trảm Yêu Kiếm `135`, Phá Ma Giáp `596`, Phá Ma Khố `626`, Lãnh Thúy Linh `529`, Mai Hoa Chủy Thủ `150`, Ngưng Huyết Hạng Liên `517`, Tử Tinh Giới Chỉ `523`, Phá Ma Hộ Kiên `701`, Ngưng Lam Quyết `537`, Phá Ma Chiến Ngoa `737` |

### 3.5 Bảo vệ khỏi lần chạy tool sau

`scripts/gen_gift_box_awards/scope.go` khóa 10 ID này. Seed FIX_43 đã sinh lại: chỉ bớt 9 túi mặc định và đánh số lại, nội dung các túi khác không đổi. Seed FIX_44 dùng ID dòng 290000–290371 và đứng sau FIX_43 trong `auto_apply_seeds.txt`.

### 3.6 Ngoài phạm vi, chưa sửa

- Khoảng 348 dòng trang bị trong 8 túi của FIX_43 dùng chất lượng 16 (dự định là cam) nhưng hiện màu tím và không có chỉ số quay.
- Các sách cùng loại nhưng thời lượng khác (ví dụ `328`, `2055`, `1141`) vẫn chưa có tác dụng.

## 4. Cách kiểm tra

Trên client:

1. Nhân vật Nhạc Công mở `1108`: nhận 12 món Trác Việt Tím. Mặc cả bộ, chỉ số tăng.
2. Mở `1068` khi túi còn 11 ô trống: có thông báo và túi vẫn còn. Dọn thêm 1 ô rồi mở lại: nhận 12 món cam.
3. Mở `845`: Kim Phiếu tăng 1000 ngay trên giao diện và còn nguyên sau khi đăng nhập lại.
4. Mở `997`, đọc cả ba sách: có 3 biểu tượng buff 1 giờ. Đi ở bản đồ có quái là vào trận với 10 quái, EXP gấp 3.

Trên máy chủ:

```
GOARCH=amd64 go test -count=1 -run Fix44 ./internal/application/item ./internal/presentation/rtmp/handlers/item ./internal/presentation/rtmp/handlers/combat
docker exec -i supabase-db psql -v ON_ERROR_STOP=1 -U postgres -d postgres < supabase/seeds/zzz_fix44_newbie_and_equip_gift_boxes.sql
```

**Kết quả ngày 2026-12-23** (log: `logs/build_test_fix44_20261223.log`):

| Hạng mục | Kết quả |
|---|---|
| `go vet`, build `gameserver.exe` | exit 0 |
| Full test (`-p 4 -count=1`) | 145 package PASS, 0 lỗi, gồm test manifest của `deploytool`. Không tính `temp/cn_research/tools`, thư mục nháp bị gitignore |
| Race test | 7 package có test đều PASS, 0 race |
| Inline comment mới trong `.go` | 0 |
| Seed FIX_44 chạy 2 lần, `ON_ERROR_STOP=1` | exit 0, checksum hai lần giống nhau |
| Các dòng thưởng khác có ID dưới 300000 | 14561 dòng, checksum trước và sau giống nhau |
| `mcgame-server` | Up, nạp 56789 dòng thưởng, 0 panic, 0 RPC trùng |

| Xác suất đo được | Mẫu | Kết quả |
|---|---:|---|
| Túi 996, Trác Việt Cam (Nhạc Công / Thợ Săn / chưa có nghề) | 4000 lượt mỗi loại | 10,00% / 10,08% / 9,47%; còn lại đều là Trác Việt Tím |
| Túi 1068, Trác Việt Cam (Nhạc Công / Thợ Săn) | 12000 món mỗi nghề | 9,88% / 9,49% |
| Túi 1069, Trác Việt Cam (Nhạc Công / Thợ Săn) | 12000 món mỗi nghề | 10,16% / 10,26% |

