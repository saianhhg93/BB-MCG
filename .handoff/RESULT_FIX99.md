# RESULT FIX_99: Trận Chiến Achilles

- Code và test: commit `7dacbba5`; tài liệu ở commit ngay sau (local, chưa push). Chi tiết: `docs/memory/achilles-arena.md`.
- Kiểm tra: `go vet ./...` sạch; `go test ./...` 176 gói qua; `-race` gói `handlers/achilles` qua; phá luật có chủ ý 84 kiểu, tất cả bị test bắt sau khi bổ sung test.
- 4 hàm SQL đã thử với DB sandbox thật trước và sau khi áp migration, kể cả nhiều lượt ghi cùng lúc.
- Trước đây lệnh `assassinate` chỉ hiện một dòng chữ và Anh Hùng Bảng luôn trống. Hai hàm cũ không ai gọi đã được gỡ.
- Đã `make game up` ở sandbox ngày 2026-12-30 08:04; migration `20261230010258_fix99_achilles.sql` đã áp (2 bảng, 4 hàm).
- Chưa chơi thử trên Flash và H5. Lần đầu tiên: thứ bảy 2027-01-02, 19:00, ở kênh BB MCG 1. Đoạt Bảo Kỳ Binh cũng mở lúc 19:00 hôm đó.
- Chờ duyệt: mục "Cách làm tự đặt" trong tài liệu, nhất là việc bỏ ba tuyến cấp.
