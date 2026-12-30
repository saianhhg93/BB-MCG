# RESULT FIX_98: Ảo Cảnh Tầm Bảo

- Code và test: commit `9c5296d3`; tài liệu ở commit ngay sau (local, chưa push). Chi tiết: `docs/memory/mirage-maze.md`.
- Kiểm tra: `go vet ./...` sạch; `go test ./...` 173 gói qua; `-race` 3 gói liên quan qua; phá luật có chủ ý 97/101 bị test bắt, 4 luật còn lại có lớp chặn thứ hai.
- 8 hàm SQL đã thử với DB sandbox thật (nhiều nhóm về đích cùng lúc, hạng không trùng và không hụt, thưởng chỉ nhận một lần), dữ liệu thử đã xóa.
- Test bắt được một lỗi trước khi lên server: thành viên tạm rời nhóm đứng cạnh nhóm trưởng thì không tự đi được. Đoạt Bảo Kỳ Binh (`FIX_97`) có cùng lỗi, đã sửa cả hai.
- Túi thưởng hạng `4612`–`4616` trước đây trả nguyên liệu ngẫu nhiên, nay trả đúng danh sách gốc.
- Đã `make game up` ở sandbox ngày 2026-12-30 07:48; migration `20261230004657_fix98_mirage.sql` đã áp (1 bảng, 8 hàm).
- Chưa chơi thử trên Flash và H5. Lần đầu tiên: chủ nhật 2027-01-10, 15:00, ở kênh BB MCG 3.
- Chờ duyệt: các số trong `internal/application/mirage/balance_m51.go`.
