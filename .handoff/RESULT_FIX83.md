# RESULT `FIX_83`: Ảo Ma Tháp, Mê Trận

**Nền:** `441116d1`. **HEAD:** `288cec13`. Chưa `git push`. `git status` chỉ còn `.handoff/`.
**Trạng thái:** xong A1, A2, B1, B2, E. `mcgame-server` đã dựng lại lúc 07:46 ngày 28/12/2026. Dừng ở đây chờ bạn.

## 1. Commit

| Phần | Commit | Nội dung |
|---|---|---|
| A1 | `9a15f64b` | Tháp: leo tầng, bảng Ma Ảnh `M43`, migration `player.tower_records` |
| A2 | `6390c3d4` | Đặt lại 999 vàng mỗi tuần, thưởng tu luyện theo tầng, seed vé 4702 |
| A | `e3088c62` | Mở tháp cho người chơi: menu NPC, vé, chiến tích, đăng nhập lại |
| B1 | `29c83854` | Luật tăng sức cho người chơi trong một trận, đổi máu ngoài trận, bỏ `mazeRecover` cũ |
| B2 | `1a6c73fc` | Mê Trận: 14 ô, trận đánh, cửa hàng, rút thưởng, đố, rương cuối |
| Test | `7a744a21`, `2f123c9f` | Test cho các luật gỡ ra mà chưa test nào bắt được |
| Tài liệu | `288cec13` | `ao-ma-thap.md` (mới), `maze-sth-autotask.md`, 2 file memory liên quan, `CHANGELOG_FIXES.md` |

## 2. Lỗ hổng cũ đã đóng

- **`mazeRecover` hồi máu theo số client gửi**, ở mọi bản đồ, không tốn gì. Giờ chỉ dùng được trong Mê Trận, ngoài trận, và trừ 1 lượt Hồi phục.
- **Mỗi lần bấm trong Mê Trận được 10.000 EXP và 5.000 bạc** mà không có trận nào.
- **Lệnh lên tầng của tháp** dịch chuyển được người chơi từ bất kỳ bản đồ nào.

## 3. Chỉ số

Hai bảng nằm trong file hằng số riêng: `tower/balance_m43.go` và `maze/balance_m44.go`.

Mô phỏng 200 trận mỗi ô, chỉ đòn thường, không hồi máu, không pet, không kỹ năng. "Đồ ×N" là chỉ số cơ bản nhân N.

**`M43`, tỉ lệ thắng của tháp:**

| Cấp | Đồ ×1 | Đồ ×2 | Đồ ×3 | Đồ ×5 |
|---|---|---|---|---|
| 60 | Tầng 1: 100%; tầng 50: 0% | Tầng 50: 98%; tầng 100: 0% | Tầng 100: 97%; tầng 150: 3% | Tầng 200: 97%; tầng 252: 41% |
| 100 | Chỉ tầng 1 | Tầng 50: 100%; tầng 100: 31% | Tầng 150: 100%; tầng 200: 0% | Tầng 300: 97%; tầng 400: 0% |
| 150 | Chưa ghi | Tầng 100: 39% | Tầng 150: 100% | Tầng 300: 89% |
| 200 | Chưa ghi | Tầng 50: 100%; tầng 100: 0% | Tầng 150: 45% | Tầng 252: 99%; tầng 300: 0% |

**`M44`, quái Mê Trận quá dễ:** ở cấp 120, 150 và 200, người không có đồ vẫn thắng 100% cả bốn ô, lâu nhất 6 hiệp. Mình giữ đúng số bạn duyệt. Muốn khó hơn thì tăng trong `cellFights`.

**Về đích Mê Trận:** 25 lượt cho đường 13 bước, khoảng 97% lượt tới đích nếu xác nhận mọi ô.

## 4. Test

- **Đỏ thật trên bản sao `441116d1`:** 6 test. Mê Trận 3 (trả thưởng không cần đánh, tính hoạt động 36 ngay khi vào, kẹt ở ô 25/53), tháp 2 (còn báo "chưa mở", lệnh dịch chuyển dùng được ngoài tháp), `mazeRecover` 1.
- **Phần còn lại** dùng hàm chưa có trên nền cũ nên không tính là bằng chứng đỏ. Mình kiểm bằng gỡ thử.
- **Gỡ thử 44 luật:** 41 luật bị test bắt. Ba luật còn lại có hai lớp chặn nên gỡ một lớp vẫn an toàn: mua trùng, mua ngoài ô cửa hàng, kết quả trận gửi lại.

## 5. Kiểm chứng

| Việc | Kết quả |
|---|---|
| `gofmt -l` các file đổi | Sạch |
| `go vet ./...` | 0 lỗi |
| `go test ./...` | 159 gói đạt, 0 lỗi |
| `-race` 10 gói liên quan, `make build` | Đạt |
| Seed chạy 2 lần | Lần đầu sửa 1 dòng, lần hai 0 dòng |
| Quyền bảng tháp | Chỉ `postgres`, `service_role`; đã bật RLS; test không để lại dòng nào |
| `db push --dry-run` | Đã cập nhật đủ |
| `db diff --schema player` | Không lệch gì của `FIX_83`. Còn hai hàm cũ của `FIX_78` lệch ký tự xuống dòng |
| Log sau khi dựng lại | Chỉ còn cảnh báo cũ `ADMIN_DASHBOARD_SECRET` |

## 6. Khác plan, hoặc plan không ghi rõ

**Ảo Ma Tháp**
- 200.000 bạc là phí nhận nhiệm vụ 4702 nên không thu lần nữa ở cửa tháp.
- Mỗi tầng trả 5% `BasicGetExp`. Plan không có số này, mình tự đặt.
- Thử thách: rời sớm hoặc hết giờ thì không có EXP tầng, nhưng tầng vẫn được lưu.
- Rời tháp là hết lượt vào, lần sau cần vé mới.
- Bậc phòng tu luyện tính theo tầng cao nhất, trước đây tính theo cấp nhân vật.

**Mê Trận**
- **Đường đi 13 bước, không phải 53.** Bản đồ nhỏ là bảng 6 × 9, đi sang phải và xuống dưới. Đi từng ô một thì 25 lượt không bao giờ tới đích.
- **Câu đố hiện bằng menu và server chấm.** Bảng đố của H5 tự báo số câu đúng nên không tin được.
- **Flash dùng menu NPC cho mọi ô**, vì client Flash không nghe lệnh mở bảng của Mê Trận.
- Thua trận mất 20% máu rồi đi tiếp ô sau. Dữ liệu gốc ghi "giảm 1 nửa HP", mình theo số 20% của plan.
- Túi phải đủ chỗ cho mọi vật phẩm còn lại mới rút thưởng được, để không ai dùng túi đầy mà rút lại.
- Lượt vào dở dang từ bản cũ được hoàn lại một lần.
- Nhân vật chuyển sinh nhận EXP như thường, vì không có bảng EXP riêng trong dữ liệu.
- Rương có tỉ lệ ra huy chương 122, theo script gốc. Không có thông báo toàn server khi về đích.

## 7. Chưa kiểm được

- Vị trí Ma Ảnh và Người Dẫn Đường so với hình nền thật.
- H5 không có dữ liệu biểu tượng tăng sức của Mê Trận, nên hiệu ứng có thật nhưng biểu tượng không hiện.
- Bảng thông tin Mê Trận trên Flash chỉ cập nhật khi chính nó gọi server, nên số có thể cũ. Số đúng nằm trong menu.
- Độ khó với kỹ năng và pet thật.

## 8. Nhờ bạn chơi thử

1. **Tháp:** leo vài tầng, thua một lần, thoát game giữa tầng rồi vào lại, xem bảng hạng. Ghi giúp mình cấp, đồ và tầng cao nhất để chỉnh `M43`.
2. **Tháp:** đặt lại 999 vàng, rồi nhận thưởng tu luyện.
3. **Mê Trận trên H5:** đi trọn một lượt. Xem các bảng có mở đúng không, nhất là cửa hàng (xong thì gặp Người Dẫn Đường để đi tiếp).
4. **Mê Trận trên Flash:** vào và đi vài ô bằng menu.
5. **Mê Trận:** thua một trận, xem máu nhân vật và pet.
6. Rương Cam cấp 120 trả khoảng 23,2 triệu EXP. Xem có quá nhiều không.
