# REVIEW `FIX_85`: đấu giá

**Kết luận: NEED REVISION**

- Phạm vi: `b592708a..d0ad93ed` (5 commit A→E, 42 file) trên `sandbox/fix85`, cùng `.handoff/RESULT_FIX85.md`. Ngày 2026-12-28.
- Phần khó nhất đã đúng: hai function SQL, hợp đồng với client, nhánh `gdc`. Không cần làm lại phần nào.
- Phải sửa 5 lỗi (R1–R5) trong code Go và test. Bốn lỗi đầu đã tái hiện bằng test tạm, không để lại file nào trong repo. Không lỗi nào cần migration mới.

---

## 1. Phải sửa

### R1. Mua ngay có thể nhân đôi vật phẩm xếp chồng

**Ở đâu:** `internal/application/item/transfer_grant.go` (`GrantTransferredItem`), `internal/application/auction/settle.go` (`deliverBoughtItem`).

**Lỗi:** `GrantTransferredItem` gộp một phần vào chồng có sẵn, rồi tạo ô mới bị lỗi thì trả lỗi, nhưng phần đã gộp vẫn nằm trong túi. `deliverBoughtItem` thấy lỗi liền gửi thư **đủ số lượng gốc**.

**Tái hiện:** bán 5, người mua có sẵn chồng 96/99, lệnh tạo ô mới lỗi. Người mua nhận **8** (3 trong túi, 5 trong thư).

**Khi nào xảy ra:** DB lỗi, hoặc túi đầy lên giữa lúc đếm ô và lúc giao. Báo cáo nói `LockCharacter` chặn mọi thao tác túi đồng thời, điều này chưa đúng: cửa hàng, giao dịch và `TakeMail` không dùng khoá này.

**Sửa:** cho hàm trả về số lượng đã thêm được (hoặc số còn thiếu), thư chỉ gửi phần còn thiếu. `TakeMail` đang tự gỡ phần đã gộp bằng `beforeBag`, phải giữ nguyên hành vi đó.

🔴 Test: đúng ca trên, tổng nhận phải bằng 5. Thêm ca lỗi ngay từ đầu: thư đủ 5, túi không đổi.

### R2. Món có hạn dùng được gia hạn khi gộp chồng

**Ở đâu:** vòng gộp chồng trong `GrantTransferredItem`.

**Lỗi:** điều kiện gộp không so hạn dùng. TASK phần B yêu cầu hạn dùng không được tính lại từ đầu.

**Tái hiện:** 5 món còn 1 giờ, người mua có sẵn 1 món còn 24 giờ. Mua xong có chồng 6 món, tất cả còn **24 giờ**. Chiều ngược lại thì món còn lâu bị rút ngắn hạn.

**Phạm vi:** 1.356 mẫu vật phẩm trong `data` vừa có hạn dùng vừa xếp chồng được. Test hiện có không bắt được vì người nhận chưa có sẵn chồng nào.

**Sửa:** chỉ gộp khi hai bên cùng hạn dùng, tính bằng `ResolveItemExpiryMs` cho cả hai. Khác hạn thì tạo ô mới.

**Không sửa trong FIX này:** `SortBag` và `MoveItem` (qua `CanStack`) cũng gộp mà không so hạn dùng. Đó là lỗi có từ trước, nên tách thành việc riêng.

🔴 Test: khác hạn (cả hai chiều) thì ra hai chồng, mỗi chồng giữ hạn của mình; cùng hạn hoặc cùng không có hạn thì vẫn gộp.

### R3. Hoàn tiền khi chưa biết giao dịch đã ghi hay chưa

**Ở đâu:** `bid.go` (`PlaceBid`) và `settle.go` (`Buyout`), nhánh `sqlErr != nil`.

**Lỗi:** khi SQL lỗi, code đọc lại dòng đấu giá. Nếu **lần đọc lại cũng lỗi** thì code vẫn hoàn tiền. Mất kết nối DB thường làm cả hai cùng lỗi.

**Tái hiện:** lượt ra giá 200 đã ghi, đọc lại lỗi. Người chơi vẫn dẫn đầu với giá 200 và được **hoàn đủ 200**. Với mua ngay, tiền được hoàn trong khi phiên đã bán: người mua mất món, còn người bán vẫn nhận tiền.

**Sửa:**
1. Lỗi là `*pgconn.PgError`, hoặc `pgconn.SafeToRetry(err)` đúng: chắc chắn chưa ghi, hoàn tiền ngay.
2. Còn lại: đọc lại vài lần, cách nhau ngắn. Đọc được thì xử lý như hiện nay.
3. Vẫn không đọc được: **không hoàn**. Ghi log `Error` đủ `char_id`, `auction_id`, loại tiền, số tiền để đối soát, và báo người chơi rằng giao dịch đang được kiểm tra.

🔴 Test cho cả ra giá và mua ngay: đã ghi mà đọc lại lỗi thì không hoàn; lỗi chắc chắn chưa ghi thì hoàn đúng một lần.

### R4. Rao bán lỗi có thể vừa trả món vừa để phiên còn mở

**Ở đâu:** `create.go`, sau `s.repo.Create`.

**Lỗi:** có hai đường dẫn tới cùng kết quả.
- **Mã vượt giới hạn:** kiểm tra chạy **sau** khi dòng đã ghi. Món về túi, phí được hoàn, phiên vẫn mở. Đã tái hiện. Trên thực tế gần như không thể tới mã 1.147.483.648, nhưng chốt chặn này hiện gây ra đúng lỗi mà nó phải ngăn.
- **Mất kết nối lúc ghi:** `Create` báo lỗi dù dòng đã ghi, code cũng trả món. TASK phần C đã yêu cầu xử lý ca này. Mình thấy ca này qua đọc code, chưa chạy thử.

Ngoài ra, lỗi của `RestoreItemAtSlot` bị bỏ qua (`_ =`). Trả món thất bại, chẳng hạn vì ô cũ vừa có món khác, là mất món mà không có dòng log nào.

**Sửa:**
1. Mã vượt giới hạn: gọi `Settle` chế độ `cancel` để món về qua thư, không trả thêm vào túi.
2. Lỗi không chắc chắn: đọc danh sách phiên của người bán trước khi ghi và so lại sau khi lỗi (đang giữ khoá nhân vật). Thấy phiên mới khớp món thì coi là thành công. Không đọc được thì làm như R3 bước 3.
3. `RestoreItemAtSlot` lỗi: gửi món qua thư kèm metadata. Vẫn lỗi thì log `Error` đủ thông tin món. Áp dụng cả cho chỗ gọi trong `mail/service.go:183`.

🔴 Test: mỗi nhánh chỉ còn đúng một bản của món.

### R5. Test DB thật để lại dữ liệu rác

**Ở đâu:** `seedFIX85Chars` trong `fix85_auction_db_test.go`.

**Lỗi:** phần dọn xoá từng nhân vật và bỏ qua lỗi. Người ra giá bị xoá trước phiên đấu giá, nên khoá ngoại `auction_bids.bidder_id` và `auctions.bidder_id` chặn lại. Test vẫn PASS.

**Hiện trạng:** sau các lượt chạy của Gemini còn **20 tài khoản và 20 nhân vật** `fix85_*` (tạo từ 19:23 đến 19:25). Lượt chạy của mình tạo thêm 17, mình đã xoá đúng 17 dòng đó. 20 dòng còn lại mình để nguyên.

**Sửa:** xoá `auctions` của cả nhóm trước, rồi mới xoá nhân vật và tài khoản. Lỗi khi dọn phải làm test báo đỏ. Dọn luôn 20 dòng cũ: DB phải về đúng 2 nhân vật.

---

## 2. Nên sửa cùng lượt

| # | Vấn đề | Chi tiết |
|---|---|---|
| N1 | Thư cũ không có metadata bị xử lý khác trước | Trang bị có `upgradeNum: 7`, `endureLeft: "35"` trong thư cũ, nhận ra thành sao **0**, độ bền **100**. TASK phần B mục 5 yêu cầu giữ nguyên. `populateTransferredItem` chỉ nên ghi đè khi `HasStarLevel` hoặc `Durability` có thật. Đã tái hiện. Sandbox không còn thư nào chưa nhận, nên chưa ai bị ảnh hưởng. |
| N2 | Thuộc tính `color` của cánh bị lưu sai | Cánh màu 3 sau khi mua ngay lưu `color = "2"`, vì dùng công thức màu của trang bị thường. Client **vẫn hiện đúng**, vì DTO tính lại từ `ColorCode`. Nên bỏ qua cánh ở bước này để dữ liệu không lệch. |

---

## 3. Đã kiểm và đạt

**A.2 và `gdc`**
- Nhánh đấu giá đứng đầu trong `getSingleDataConfig`, `GetDataPackageClient` và `GetItemInstF`. Mã trong dải luôn trả kết quả ngay, không rơi xuống túi.
- `gdc` trả `data: nil` khi hết hàng, sai loại hoặc lỗi đọc.
- Không lộ người bán, người ra giá, `wants` hay metadata.
- `onAddAuction` gửi hai lần, mã gốc trước, mã tổng hợp sau. Cánh màu 3 ra màu 3 ở cả dòng đấu giá và dữ liệu món.

**Phần B**
- Loại, màu, sao, cường hoá, độ bền giữ đủ qua đấu giá và thư người chơi. Metadata không lọt vào thuộc tính món. Ngoại lệ là R2, N1, N2.

**SQL**
- Cả hai function khoá dòng bằng `for update` rồi kiểm lại toàn bộ điều kiện. Tiền, trạng thái và thư nằm trong cùng một transaction.
- Trả giá cao hơn chính mình chỉ trừ phần chênh, có so lại giá cũ. Phí sàn 5% đúng D8.
- D6 chặn ngay trong SQL, nên không có khe hở giữa ra giá và hủy.
- `anon` và `authenticated` không gọi được. Thân function trong DB khớp file migration.

**Đồng thời**
- Tiền được lưu xuống DB trước khi gọi SQL. Hoàn tiền bằng cách cộng đúng số đã trừ, không đè bản cũ.
- Không khoá nhân vật thứ hai. Không thấy đường nào tự khoá chết.

**Rủi ro server sập giữa lúc chốt và lúc giao món**
- Chấp nhận được trong `FIX_85`: TASK yêu cầu giao vào túi và báo cáo đã nêu rõ. Muốn hết hẳn thì mua ngay luôn giao qua thư, vì thư nằm trong cùng transaction. Đây là lựa chọn về trải nghiệm, để người dùng quyết.

**Giới hạn**
- Không đụng `.as`, SWF, H5 hay `quietMethods`.

---

## 4. Kết quả chạy độc lập

| Lệnh | Kết quả |
|---|---|
| `go vet ./...` | Đạt |
| `go test ./...` (không đặt `MCGAME_TEST_DB_URL`) | Đạt |
| `-race` 10 gói liên quan | Đạt, không có data race |
| `-race -count=3 -run FIX85` trên DB sandbox | 9/9 đạt, chạy thật, không bị bỏ qua |
| `-race` cả gói `postgres` trên DB sandbox | Chỉ `TestGuildRepository_LiveScanGuild1` đỏ |

`TestGuildRepository_LiveScanGuild1` không phải do `FIX_85`: test cũ đòi guild 1 chưa có công trình, còn sandbox có `4:5, 10:2`. Code guild không nằm trong diff.

**Chưa kiểm:** đăng nhập và bấm thử bằng client Flash/H5 thật; chạy lại `supabase db diff` (mình chỉ so thân hai function).

---

## 5. Việc cho lượt sửa

1. Viết test đỏ cho R1–R4 và N1 trước, rồi mới sửa. R5 sửa phần dọn của test.
2. Chạy lại toàn bộ bảng ở mục 4. Chạy test DB hai lần liên tiếp, rồi đếm lại nhân vật: phải còn 2.
3. Cập nhật `docs/memory/economy-mail-auction-bank.md`, `docs/CHANGELOG_FIXES.md`, và sửa câu về `LockCharacter` trong `RESULT_FIX85.md` mục 4.
4. Commit cục bộ trên `sandbox/fix85`, không push. Build lại `mcgame-server`.

Lượt review sau chỉ xem phần sửa này, không xem lại từ đầu.
