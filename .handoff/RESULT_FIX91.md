# RESULT_FIX91: Thi Câu Cá

Claude tự làm theo yêu cầu của chủ dự án, trên `sandbox/fix85`, nền `2ef7a5b9`. Không push. Commit `6a438c00`, `a04a975e`, `c03ccb71` và commit bổ sung repository ngay sau đó (ba commit đầu chưa build được nếu đứng riêng, chỉ dùng cả bốn).

Luật có nguồn và bảng số tự đặt: `docs/memory/fishing-contest.md`. Không có `TASK_FIX91.md` riêng.

## Đã kiểm

- `go vet ./...` 0 lỗi; `go test ./...` 163 gói ok, 0 fail; `-race` ba gói câu cá, shop, thành tựu ok; `bin/gameserver` build được.
- Hàm SQL chạy trên DB sandbox thật: hoà điểm, chốt một lần, nhận một lần, quá hạn, danh hiệu có hạn được cấp lại.

## Chưa xong hoặc còn hở

1. (Đã xong) Migration `20261229140253` đã được đánh dấu là đã chạy trên DB sandbox, chủ dự án đồng ý.
2. Chưa bấm thử trên client Flash/H5.
3. Mỹ Nhân Ngư và Cua Yêu chưa có hiệu ứng biến thân (server chưa hỗ trợ).
4. Lỗi chung có sẵn: `BuyItem` nhận mã vật phẩm thay cho mã ô shop, nên món có giá trong bảng vật phẩm mua được bằng bạc. FIX_91 chỉ chặn đồ thi câu cá. Đã sửa ở FIX_91B.
5. Lỗi chung có sẵn: mua bằng điểm khác (ngoài điểm câu cá) có thể gửi `money = 0` về client.
