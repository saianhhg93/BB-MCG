# Báo Cáo Kỹ Thuật - FIX_45 (2026-12-24)

Sửa treo combat, lỗi `lottoBlueMsg`, dung hợp cánh, chỉ số cánh và nhóm vật phẩm đặc biệt, cho Flash và H5. Không đổi schema.

**Phạm vi kiểm tra:** unit test, race test, seed chạy 2 lần trên database thật và khởi động container. Chưa bấm thử trên client Flash/H5 thật.

## 1. Treo combat

**Nguyên nhân:** khi pet không có hành động, server gửi behaviour `11500` (`BH_NOTHING`). Cả hai client không bao giờ tự kết thúc behaviour này, nên chuỗi diễn hoạt dừng và lượt mới không mở. Trận trong báo cáo của người chơi không để lại log, nên đây là nguyên nhân tìm được qua đối chiếu mã client, chưa phải qua tái hiện trận đó.

Các lỗ hổng khác cùng dẫn tới kẹt lượt, đã sửa:

- Hạn lượt có thể bị mất hoặc không được đặt lại; phía khách trong PvP không bao giờ được đặt lại.
- Không có khóa theo lượt, nên timeout và lệnh của người chơi có thể xử lý cùng một lượt.
- Dọn trận cũ tính theo giờ bắt đầu và không báo cho client.
- Kỹ năng không sở hữu làm mất lệnh; nay đổi thành đánh thường.

**Giải pháp:** hành động rỗng dùng behaviour đứng yên; nhân vật chết vì sát thương theo thời gian hoặc bị khống chế đầu lượt có diễn hoạt riêng; mỗi trận có khóa lượt. Watchdog (`internal/application/battle/watchdog.go`) đặt lại hạn lượt bị mất, xử lý lượt khi mất `battlePlayOver`, và kết thúc trận có báo client sau 3 lần xử lý lỗi.

## 2. `lottoBlueMsg`

Hai nơi gửi chuỗi (`wish_tree.go`, `lotto/handler.go`) trong khi client đọc `ti`, `ii`, `cl`, `q`, `n` từ một Object. Nay mỗi phần thưởng gửi một Object (`internal/application/lotto/blue_msg.go`).

## 3. Dung hợp cánh

- Thành công hay thất bại đều xóa đúng 4 cánh phụ, dưới khóa theo nhân vật. Lỗi lưu trữ thì khôi phục toàn bộ cánh.
- Dung hợp cao cấp dùng số cánh phụ theo luật riêng (4-10 cánh Lam, 4-16 cánh Tím) và cũng xóa hết số cánh đã đặt.
- Đẩy `onDelCharactorSlot` cho từng cánh phụ, `onChangeEquiptInst` cho cánh chính. Không client nào có `onUpdateItem`, nên không dùng tên đó.

## 4. Chỉ số cánh cố định

Client in ra khoảng chỉ số khi vật phẩm còn khóa `q`/`quality`. Mọi đường tạo cánh (túi, shop, chế tạo, GM, dung hợp, đổi màu) nay quay một giá trị trong khoảng cho phép, lưu vào vật phẩm và không gửi `q`/`quality`. Cánh cũ cũng hiện số cố định, theo chỉ số đang lưu.

Hệ số theo màu (0-4): `1`, `1.05-1.25`, `1.3-1.5`, `1.6-2.1`, `2.3-3.5`.

## 5. Vật phẩm đặc biệt

| ID | Vật phẩm | Sau khi sửa |
|---:|---|---|
| 1578 | Chìa Khóa Kỹ Năng Cao Cấp Hệ Thực Vật | 1 trong 5 sách cao cấp hệ Thực Vật, tỷ lệ bằng nhau |
| 1564 | Chìa Khóa Yếu Quyết Hệ Long | 1 trong 17 sách kỹ năng hệ Rồng, tỷ lệ bằng nhau |
| 4724 | Mảnh Vụn Tinh Hồn | 100 điểm Anh Linh (`pvePoint`) |
| 4059 | Triệu Hồn Thạch | Đánh Quái Vật Thần Bí (creature `591`); chỉ trừ 1 viên khi trận đã mở |
| 7329 | Thẻ Kích Hoạt Dị Tướng | Bấm dùng thì hướng dẫn mở bảng Dị Tướng, không trừ thẻ. Bảng trừ 5 thẻ, có khóa chống bấm đôi và báo lý do khi thất bại |
| 7281 | Túi Chứng Nhận Cánh Du Hành Vũ Trụ | Cho 1 vật phẩm `7280` |
| 7280 | Chứng Nhận Cánh Du Hành Vũ Trụ | Báo chưa mở sử dụng, không trừ vật phẩm |

Database chỉ có hai chìa khóa sách kỹ năng là `1578` và `1564`. Túi đầy thì chìa khóa được giữ lại. Lỗi `ErrCannotUseItem` nay trả mã 400 kèm lời giải thích, không còn là lỗi nội bộ.

## 6. Giới hạn đã biết

- **Triệu Hồn Thạch:** không dữ liệu nào ghi ID quái. Creature `591` được suy ra từ tên. Đổi hằng `mysteriousCreatureID` trong `summon_stone.go` nếu server gốc dùng quái khác.
- **Cánh Du Hành Vũ Trụ:** không client nào có ngoại hình cánh này, và mô tả `7280` ghi "chưa mở sử dụng".
- **Bảng Dị Tướng:** chỉ H5 có. Mã nguồn Flash trong `docs/client` không có bảng này.
- **Chưa sửa, cùng loại với 4724:** `4591` (500), `4592` (1500), `5307` (3500), `5907` (12000-50000) và `4167`-`4171` cũng hứa điểm Anh Linh nhưng đang phát nguyên liệu.

## 7. Dữ liệu

`supabase/seeds/zzz_fix45_skill_keys_and_spirit_shard.sql`: dòng `291000`-`291022`, chạy 2 lần cho cùng kết quả, đã thêm vào `auto_apply_seeds.txt`.

## 8. Kiểm chứng

- `go build` sạch; `go vet` và test đạt trên 146 package. Ngoại lệ duy nhất là thư mục nháp `temp/cn_research/tools`, bị gitignore và có hai hàm `main` trùng nhau từ trước.
- Race test các package đã sửa: 0 race. 0 inline comment mới.
- `mcgame-server` Up, log khởi động không có lỗi.
- Log: `logs/build_test_fix45_20261223.log`.
