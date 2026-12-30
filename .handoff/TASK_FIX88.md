# TASK `FIX_88`: quà trả nhầm pet, số lượt Sổ Tay Ma Thú, và Thức Tỉnh

**Trạng thái:** **ĐÃ DUYỆT** (29/12/2026). Người dùng chốt U2, U3 theo đề xuất, và U6 (thêm phần D).
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `1b0bd019` (`FIX_87` đã PASS, cộng một commit đổi cổng Studio trong `.mcp.json`), trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`. Khảo sát dưới đây làm trên `33448bb7`; `FIX_87` không đụng các file liên quan.
**Báo cáo:** `.handoff/RESULT_FIX88.md`.
**Cổng DB sandbox:** Postgres `55432`, Studio/MCP `55433`, đọc từ `docker/.env`. `CLAUDE.md` còn ghi 54322 và 54323, không dùng ở sandbox.
**DB:** một file seed mới. **Không** migration. **Client:** không sửa.
**Hạn:** nếu kịp thì nộp trước 16/01/2027 để chơi thử chung. Không kịp thì `FIX_85`–`FIX_87` vẫn đi trước.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Các điểm đã chốt

**Người dùng chốt:**

| # | Chốt |
|---|---|
| **U2** | Sổ Tay Ma Thú: **10 lượt/ngày** |
| **U3** | Chìa Khóa Long Hồn (1540): **ngừng bán và tạm khoá mở** |
| **U6** | Thức Tỉnh: mỗi lần thất bại cộng **5%** (đang là 1%), thành công thì về 0 |

**Architect chốt khi khảo sát:**

| # | Chốt | Lý do |
|---|---|---|
| **K1** | Chặn 11 món Chân Hồn và món 1540 bằng bảng `usageHints` có sẵn trong `app/item/usage_hint.go` | Bảng này chạy trước mọi bước mở quà, không trừ món và có sẵn lời nhắc. Chỉ xóa dòng thưởng thì chưa đủ, vì các bước sau còn dò pet theo tên và mô tả |
| **K2** | Vẫn xóa dòng thưởng sai trong DB | Để dữ liệu đúng, không phụ thuộc một lớp chặn |
| **K3** | Sửa thêm món **1444** Chứng Nhận Nuôi Pet Cực Phẩm: quái 331 → pet **32** | Cùng loại lỗi. Bảng tên trong `pet_gift_catalog.go` và test `FIX_19` đã chọn 32 cho món này, nhưng dòng thưởng trong DB được ưu tiên hơn nên bảng tên không có tác dụng. Quái 331 có tiềm năng sức mạnh 100, pet 32 có 1900 |
| **K4** | Giữ nguyên Túi Quà Ngọc Rồng (1541) | Túi trả 1 Chìa Khóa Long Hồn đúng như mô tả. Chìa nằm yên trong túi đồ và có lời nhắc khi bấm |
| **K5** | Không đụng món 2087, 2088, 100011 và các túi pet Ảo Hóa | Đã kiểm, trả đúng pet theo mô tả |

## 1. Quy định

- Mỗi phần A–E một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không dùng worktree.
- **Không sửa** `.as`, SWF, bundle H5, `quietMethods`. **Không** `make game reset`. Không in mật khẩu DB.
- **Không sửa** các seed cũ, kể cả `zz_fix15_complete_boxes_and_medals.sql`. Chỉ thêm file mới chạy sau.
- Không comment trong thân hàm Go. File dưới 400 dòng.
- Test 🔴 phải đỏ trên nền cũ trước khi sửa. Đỏ chỉ vì chưa có hàm hay file thì ghi rõ như vậy.
- Thấy hiện trạng khác mục 2 thì dừng và ghi vào báo cáo.

## 2. Kết quả khảo sát

Đọc code và DB (chỉ đọc), chưa bấm thử trong game. Các dòng sai của cả 15 món đều đến từ seed `zz_fix15_complete_boxes_and_medals.sql`.

| Món | Dòng thưởng hiện tại (`id` → quái) | Cần thành |
|---|---|---|
| **1169** Chìa Khoá Kim Ngưu | 160577 → 455 | Pet **367**, giữ phẩm chất 15 |
| **1444** Chứng Nhận Nuôi Pet Cực Phẩm | 160670 → 331, phẩm chất 19 | Pet **32**, giữ phẩm chất 19 |
| **1540** Chìa Khóa Long Hồn | 160732 → 496 | Xóa dòng, khoá mở, tắt bán |
| **5303** Hồn Người Rơm | 161501 → 797, 161502 → 825 | Xóa dòng, nhắc chỗ dùng |
| **5304** Hồn Thỏ Peter | 161503 → 797 | Như trên |
| **5305** Hồn Kagemusha | 161504 → 797, 161505 → 1344 | Như trên |
| **5342** Hồn Ngự Lâm Thiết Vệ | 161507 → 797 | Như trên |
| **5351** Mảnh Pasar | 161508 → 797 | Như trên, cần 30 mảnh |
| **6187**, **6196**, **6201** | 161778, 161779, 161780 → 797 | Như trên |
| **6295**, **6527**, **6528** | 161806, 161841, 161842 → 797 | Như trên |
| **6983** Trứng Bạch Kim | 161975 → 531, 161976 → 798 | 7 dòng vật phẩm, mục A.3 |

Các điểm khác:

1. 11 món Chân Hồn dùng được qua `ActiveShowSpe` trong `app/prs/forms.go`. Hàm này trừ món theo mã, không đọc bảng thưởng. `data_tbl_prs_show` có đủ 11 món.
2. Món 1540 bán ở shop 67, ô **2000745**. Các hàm mua trong `app/shop` có gọi `SlotIsEnabled`.
3. Quái 2074 tên là `Ma Nh?n`, đúng là `Ma Nhãn`. Đây là quái duy nhất có dấu `?` trong tên.
4. DB sandbox chưa có nhân vật nào giữ pet 331, 455, 496, 531, 797, 1344 hay món nào trong 15 món trên. Không cần bồi thường ở sandbox.
5. `make game up` **chỉ nạp seed khi DB trống**. DB đang chạy phải nạp tay. Bản cập nhật cho server thật đọc `supabase/seeds/auto_apply_seeds.txt`.
6. Số 16 nằm ở **hai** hằng số cùng tên `bossDailyDefaultTotal`: `app/activity/boss_daily_service.go:20` và `h/activity/boss_daily.go:21`.
7. Client nhận tổng số lượt từ trường `total` của server; mặc định của Flash là 10.
8. Thức Tỉnh: `AwakenPityStepPercent = 1` ở `app/awaken/gacha.go:40`, ghi là giả định. Trang gốc 4399 (`S31`) và Lezi (`S32`) cùng ghi: thất bại cộng 5%, tối đa 100%, thành công thì về 0. Client hiện số `awakenAdd` do server gửi nên không phải sửa.

---

## A. Dữ liệu

File mới: `supabase/seeds/zzz_fix88_wrong_pet_gifts.sql`. Có `BEGIN` / `COMMIT`, chạy lại nhiều lần cho cùng kết quả. Thêm dòng `apply` vào cuối `auto_apply_seeds.txt`.

**A.1. Đổi pet.** 1169 từ 455 sang 367; 1444 từ 331 sang 32. Điều kiện `where` gồm cả mã món và mã quái sai, để không ghi đè dòng người quản trị đã sửa.

**A.2. Xóa dòng sai.** Xóa dòng thưởng loại pet (`type = 12`) của 1540 và 11 món Chân Hồn.

**A.3. Trứng Bạch Kim (6983).** Xóa hai dòng pet, thêm 7 dòng `type = 29`, tất cả `"guaranteed": true`:

| Vật phẩm | Mã | Số lượng |
|---|---|---:|
| Tinh Hồn Linh Giáp | 2335 | 26 |
| Ấn Chương Đấu Pet | 4162 | 1 |
| Túi Quà Mộng Mơ | 3836 | 1 |
| Túi Thiên Phú Thạch Lam | 4595 | 2 |
| Bảo Rương Tụ Linh Thạch | 6769 | 16 |
| Hoàng Kim Lễ (Lớn) | 653 | 4 |
| Huy Chương Xuân Nhật Hoa Khai (24 Ngày) | 6883 | 1 |

Dùng mã dòng 357001–357007. Mã lớn nhất hiện tại là 356139; kiểm lại trước khi dùng.

**A.4. Ngừng bán 1540.** Đặt `is_enabled = false` cho ô 2000745, có kiểm `item_id = 1540`. Không xóa ô.

**A.5. Tên quái 2074** thành `Ma Nhãn`. File lưu UTF-8 không BOM.

**Nạp vào DB đang chạy của sandbox:**

```
docker exec -i supabase-db psql -U postgres -d postgres -v ON_ERROR_STOP=1 < supabase/seeds/zzz_fix88_wrong_pet_gifts.sql
```

Chạy **hai lần**, ghi kết quả truy vấn trước, sau lần một và sau lần hai vào báo cáo. Sau đó nạp lại dữ liệu game cho server. Không chạy công cụ cập nhật toàn bộ manifest trên sandbox.

**Test, theo kiểu `gift_box_fix46_seed_test.go`:**
- 🔴 Seed mới có đúng 7 dòng cho 6983, đủ mã và số lượng; mã dòng không trùng.
- 🔴 Manifest có dòng `apply` cho file mới và đứng sau các seed quà cũ.
- 🔴 Test DB thật (bỏ qua khi không có DB, theo các test trong `internal/infrastructure/persistence/postgres/`): không còn dòng thưởng `type = 12` nào trỏ tới quái có `use_lv = 0`, hoặc tới 496, 531; 797 không còn là thưởng của món nào.
- Món 1178 và 1806 vẫn trả 367.

## B. Khoá mở và lời nhắc

Thêm 12 món vào `usageHints`:

| Món | Lời nhắc |
|---|---|
| 10 món Chân Hồn, trừ 5351 | `Hãy mở bảng Chân Hồn Thần Thú, mục Thần Hóa để kích hoạt hình dạng này. Vật phẩm được giữ nguyên trong túi.` |
| 5351 | `Thu thập đủ 30 Mảnh Pasar rồi mở bảng Chân Hồn Thần Thú, mục Thần Hóa để kích hoạt. Vật phẩm được giữ nguyên trong túi.` |
| 1540 | `Chìa Khóa Long Hồn tạm chưa mở sử dụng, vật phẩm được giữ nguyên trong túi.` |

Cập nhật ghi chú đầu file. Kiểm mọi đường mở quà khác trong `h/item/` (mở nhiều, gói trả phí, bảng chọn quà): đường nào không đi qua `applyItemEffect` thì báo lại và chặn luôn.

**Test:**
- 🔴 Với từng món trong 12 món, **kể cả khi DB còn dòng thưởng cũ**: dùng món thì số lượng không đổi, không có pet, có đúng lời nhắc.
- 🔴 1169 với dòng thưởng mới: nhận đúng một pet 367 và mất đúng một chìa.
- 🔴 6983 với 7 dòng mới: nhận đủ 7 loại, đúng số lượng, không có pet. Túi không đủ chỗ thì không mất trứng và không nhận gì.
- Kích hoạt hình Chân Hồn bằng 5303 và 30 mảnh 5351 vẫn chạy như cũ (test sẵn có trong `app/prs`).
- Món ở ô 2000745 không mua được qua RPC mua, dù client gửi thẳng mã ô.

## C. Sổ Tay Ma Thú 10 lượt

- Chỉ giữ **một** hằng số, bằng 10. Handler dùng lại hằng số của `app/activity`.
- Cả đánh thật và hoàn thành bằng thẻ đều tính chung 10 lượt, như hiện nay.
- Người đã dùng hơn 10 lượt trong ngày cập nhật: bị chặn tới lần đặt lại kế tiếp, không trừ hay thu hồi gì. Không cần chuyển đổi dữ liệu.
- Sửa test cũ: `boss_daily_vip_fix21_test.go` đang kiểm mốc 16 và 17, đổi thành 10 và 11. Đây là thay đổi theo quyết định U2, không phải nới test.
- Tìm mọi chỗ khác ghi 16 lượt trong code Go và dashboard. Có thì sửa, và liệt kê trong báo cáo.

**Test:**
- 🔴 Lượt thứ 10 được, lượt thứ 11 bị chặn, ở cả hai đường.
- 🔴 `bossDailyGetData` trả `total = 10`, cả khi service trả dữ liệu lẫn khi dùng dữ liệu mặc định.
- Trạng thái cũ có `n = 13`: bị chặn, không lỗi, sang ngày mới thì đánh được.

## D. Thức Tỉnh cộng 5%

- Đổi `AwakenPityStepPercent` thành **5**. Sửa ghi chú đầu file: hằng số này không còn là giả định, ghi nguồn `S31`, `S32`. `AwakenBuyGoldPerItem` vẫn là giả định.
- **Không** thêm trần cho `awakenAdd`. Khi tổng đạt 100% thì lần đó chắc chắn thành công và số cộng về 0, nên đúng luật "tối đa 100%".
- Số cộng dồn đã lưu của nhân vật cũ giữ nguyên, lần thất bại sau cộng thêm 5. Không chuyển đổi dữ liệu.
- Không đổi tỉ lệ gốc, bạc, số Hỗn Độn Ma Tinh hay điểm.

**Test:**
- 🔴 Thất bại một lần: `awakenAdd` là **5**, hai lần là **10**. Viết thẳng số, không dùng hằng số, vì test hiện có dùng hằng số nên không phát hiện giá trị sai.
- 🔴 Bậc có tỉ lệ gốc 30%, luôn tung số xấu nhất (0,999…): thất bại đúng 14 lần, lần 15 thành công và `awakenAdd` về 0.
- Số cũ không chia hết cho 5, ví dụ 3: thất bại thì thành 8.

## E. Tài liệu

- `docs/memory/boss-daily.md`: `total = 10`, nguồn VPT `6127`.
- `docs/memory/events-lottery-floppass.md`: đang ghi trần 16 lượt, sửa thành 10.
- `docs/memory/item-inventory.md`: 12 món có lời nhắc, và cảnh báo dò tên tự động từng nhầm "Chân Hồn" với "Chấn Hồn".
- `docs/memory/stat-feature-foundation.md`, dòng Awakening: `AwakenPityStepPercent=5`, có nguồn, không còn là giả định.
- `docs/CHANGELOG_FIXES.md`: một dòng cho `FIX_88`.

---

## 3. Không làm trong đợt này

- Không đổi giá shop. Trứng Bạch Kim đang bán 1 vàng ở shop 67; sau khi sửa, nó đáng giá hơn nhiều. Giá này đến từ seed shop thử nghiệm `zz_test_gold_shop.sql`, xem lại khi định giá cả shop.
- Không tự chọn thưởng cho Chìa Khóa Long Hồn. Chỉ mở lại khi có nguồn.
- Không sửa bộ dò pet theo tên. Không kiểm lại các món thưởng khác ngoài mục 2.
- Không sửa cách dùng của bảy vật phẩm trong Trứng Bạch Kim.

## 4. Kiểm trước khi nộp

- `gofmt`, `make vet`, `go test` toàn bộ với `GOARCH=amd64`. Chạy `-race` (`CGO_ENABLED=1`) cho `app/item`, `app/activity`, `app/prs`, `app/awaken`, `h/item`, `h/activity`. Chia thành nhiều lệnh chạy song song.
- Test DB thật phải **chạy**, không được ở trạng thái bỏ qua. Ghi rõ trong báo cáo. Chạy thẳng từ máy qua cổng 55432, không cần container tạm: các test này tự đọc cổng trong `docker/.env`. Test mới cũng đọc cổng từ đó, không ghi cứng.
- `git status` sạch, trừ `.handoff/`. Báo cáo có: mã commit, bằng chứng test 🔴 đỏ trước khi sửa, kết quả nạp seed hai lần, các chỗ khác TASK.

## 5. Người dùng chơi thử sau khi PASS

Thử trên cả Flash và H5:

1. Mở Chìa Khoá Kim Ngưu: ra pet Tân Niên Kim Ngưu, không phải boss.
2. Nhấp đôi một món Chân Hồn, ví dụ Hồn Người Rơm: hiện lời nhắc, món còn nguyên. Vào bảng Chân Hồn Thần Thú, mục Thần Hóa: kích hoạt được.
3. Mở Trứng Bạch Kim: nhận đủ 7 loại vật phẩm.
4. Shop Pet không còn bán Chìa Khóa Long Hồn. Nhấp đôi chìa đang có: hiện lời nhắc, chìa còn nguyên.
5. Sổ Tay Ma Thú hiện tổng 10 lượt.
6. Thức Tỉnh thất bại một lần: dòng tỉ lệ hiện thêm `+5%`. Thành công thì phần cộng mất.
