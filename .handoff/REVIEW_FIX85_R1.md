# REVIEW `FIX_85_R1`: sửa đấu giá

**Kết luận: PASS**

- Phạm vi: `d0ad93ed..8d9cb47d` (1 commit, 15 file), đối chiếu `REVIEW_FIX85.md`. Ngày 2026-12-28.
- R1–R5, N1, N2 đều đã sửa đúng. `FIX_85` có thể đóng.
- Còn một ca nhân đôi rất hẹp ở mua ngay (F1), sửa bằng một điều kiện. Lỗi này có từ trước lượt sửa và lượt review đầu đã bỏ sót. Không chặn `FIX_85`, nên làm ở FIX kế tiếp có đụng đấu giá.

---

## 1. Kết quả từng mục

| Mã | Kết quả | Đã kiểm |
|---|---|---|
| R1 | Đạt | Thư chỉ gửi `wantQty - added`. Lỗi giữa chừng vẫn trả đúng số đã thêm. `TakeMail` vẫn gỡ bằng `beforeBag`. Khi giao một phần vào túi, một phần qua thư, handler báo cả hai cho client. |
| R2 | Đạt | So `ResolveItemExpiryMs` hai bên trước khi gộp. Khác hạn ra hai chồng, cùng hạn hoặc cùng không hạn thì gộp. `TakeMail` vốn đòi mỗi món đính kèm một ô trống nên không bị thiếu ô. |
| R3 | Đạt | Lỗi chắc chắn chưa ghi: hoàn một lần. Lỗi không rõ: đọc lại tối đa 3 lần. Không đọc được: không hoàn, có log `Error` đủ thông tin đối soát. |
| R4 | Đạt | Mọi nhánh chỉ còn đúng một bản của món (bảng ở mục 2). Trả vào túi lỗi thì gửi thư, ở cả `auction` và `mail/service.go`. |
| R5 | Đạt | Thứ tự xoá đúng khoá ngoại, lỗi dọn làm test đỏ. Chạy hai lượt, sau mỗi lượt DB còn đúng 2 nhân vật, 0 tài khoản `fix85*`, 0 phiên đấu giá, 0 thư. |
| N1 | Đạt | Thư cũ giữ `upgradeNum` và `endureLeft`. Món có metadata vẫn được ghi đè đúng. |
| N2 | Đạt | Cánh giữ nguyên `color`. |

Không có migration mới, không đụng `.as`, SWF, H5 hay `quietMethods`.

---

## 2. Kiểm chạy độc lập

| Lệnh | Kết quả |
|---|---|
| `gofmt -l` trên file thay đổi, `go vet ./...` | Đạt |
| `go test ./...` (không đặt `MCGAME_TEST_DB_URL`) | Đạt |
| `-race` 10 gói liên quan | Đạt |
| `-race -run FIX85` trên DB sandbox, 2 lượt | 3/3 đạt mỗi lượt, chạy thật |

Test tạm viết thêm, không để lại file trong repo. Mỗi ca rao bán dùng 5 món:

| Ca rao bán | Túi | Thư | Phiên mở | Phí |
|---|---|---|---|---|
| Lỗi chắc chắn chưa ghi | 5 | 0 | 0 | Hoàn |
| Như trên, trả vào túi cũng lỗi | 0 | 5 | 0 | Hoàn |
| Mất kết nối, chưa ghi | 5 | 0 | 0 | Hoàn |
| Như trên, trả vào túi cũng lỗi | 0 | 5 | 0 | Hoàn |
| Mất kết nối, đã ghi | 0 | 0 | 5 | Giữ, báo thành công |
| Mã vượt giới hạn | 0 | 5 | 0 | Hoàn |
| Mã vượt giới hạn và mất kết nối | 0 | 5 | 0 | Hoàn |

Ra giá và mua ngay: đã ghi hoặc chưa ghi, đọc được sau vài lần hoặc không đọc được, đều đúng tiền và đúng số món. Ngoại lệ duy nhất là F1.

---

## 3. Việc để lại, không chặn

### F1. Mua ngay có thể nhầm "thắng khi hết giờ" thành "mua ngay thành công"

**Ở đâu:** `settle.go`, `Buyout`, nhánh đọc lại sau lỗi không rõ: chỉ so `Status == StatusSold && BidderID == buyerID`.

**Tái hiện bằng test tạm:** người đang dẫn đầu (giá 200) bấm mua ngay (500). Lệnh mua mất kết nối và chưa ghi, đúng lúc đó phiên hết giờ và bộ quét chốt cho chính người này. Người mua nhận **10 món thay vì 5** (5 trong túi, 5 trong thư) và bị trừ thêm 300 mà người bán không nhận được.

**Vì sao không chặn:** phải trùng ba việc trong khoảng rất ngắn: mất kết nối, phiên hết giờ, bộ quét 5 phút chạy đúng lúc.

**Sửa:** thêm `&& latest.CurrentBid == a.BuyoutPrice`. Theo D5, giá đặt luôn thấp hơn giá mua ngay, nên điều kiện này phân biệt chắc chắn hai trường hợp. Không khớp thì hoàn phần chênh như hiện nay.

🔴 Test: đúng ca trên, người mua có 5 món và được hoàn 300.

### Rủi ro nhỏ khác (chỉ đọc code, chưa tái hiện)

- **Đọc lại quá sớm:** lần đọc đầu chạy ngay sau lỗi. Nếu DB vẫn đang xử lý lệnh cũ, code thấy trạng thái chưa ghi và hoàn tiền, rồi lệnh cũ mới ghi. Khi sửa F1 nên chờ một nhịp trước lần đọc đầu.
- **Huỷ phiên vượt giới hạn mà lỗi:** vẫn hoàn phí và vẫn báo "đã hoàn trả qua thư", dù món còn trong phiên. Không nhân đôi, có log. Thực tế gần như không thể tới mã này.
- **Gửi thư người chơi mất kết nối lúc ghi:** `SendMail` vẫn trả món và tiền ngay cả khi thư có thể đã ghi. Lỗi có từ trước `FIX_85`, cùng loại với R3/R4, nên tách việc riêng.
- **Test nên bổ sung vào repo:** rao bán "đã ghi mà báo lỗi" thì coi là thành công; trả vào túi lỗi thì gửi thư ở `auction`; mua ngay gặp `PgError` thì hoàn. Mình đã chạy tạm và đều đúng, nhưng repo chưa có test giữ.
- `SortBag`/`MoveItem` gộp chồng không so hạn dùng: vẫn là việc riêng như lượt trước đã ghi.

**Chưa kiểm:** đấu giá bằng client Flash/H5 thật; `docker compose` build lại (chỉ xác nhận container đang chạy, tạo sau commit).
