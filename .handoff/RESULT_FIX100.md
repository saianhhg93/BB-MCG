# RESULT FIX_100: Đấu Trường Tu La

- Code và test: commit `d073c593`; tài liệu ở commit ngay sau (local, chưa push). Chi tiết: `docs/memory/asura-arena.md`.
- Kiểm tra: `go vet ./...` sạch; `go test ./...` qua; `-race` gói `handlers/asura` qua; phá luật có chủ ý 137 kiểu: 125 bị bắt, 11 chưa bị bắt (hầu hết là chốt chặn thứ hai), 1 không biên dịch được.
- 7 hàm SQL đã thử với DB sandbox thật trước và sau khi áp migration.
- Đã gỡ bản giả cũ: bảng số cố định và nút luôn báo "chưa mở".
- Đã `make game up` ở sandbox ngày 2026-12-30 12:44; migration `20261230053635_fix100_asura.sql` đã áp (2 bảng, 7 hàm).
- Chưa chơi thử trên Flash và H5. Lần đầu tiên: thứ bảy 2027-01-02, vào chờ 15:30, đánh 16:00, ở kênh BB MCG 2 và 3. Cần ít nhất 2 nhân vật cấp 80 trên cùng một kênh.
- Chờ duyệt: mục "Cách làm tự đặt" trong tài liệu, nhất là số trận để phá tháp và thành, và 10% máu khi tháp bắn trợ chiến.
