# RESULT FIX_97: Đoạt Bảo Kỳ Binh

- Code và test: commit `5a3eb402`; tài liệu ở commit ngay sau (local, chưa push). Chi tiết: `docs/memory/treasure-hunt.md`.
- Kiểm tra: `go vet ./...` sạch; `go test ./...` 171 gói qua; `-race` 3 gói liên quan qua; lặp 15 lần gói handler qua; phá luật có chủ ý 82/83 bị test bắt, luật còn lại được SQL chặn thêm một lớp; build được `bin/gameserver`.
- 11 hàm SQL đã thử với DB sandbox thật (vào sân đua nhau, chia đội, hoàn phí và đào đúng số lần), dữ liệu thử đã xóa.
- Test bắt được một lỗi trước khi lên server: đánh thua Thủ Hộ Thú vẫn được tính điểm. Đã sửa.
- Đã `make game up` ở sandbox ngày 2026-12-30 07:23; migration `20261230002206_fix97_treasure_hunt.sql` đã áp (2 bảng, 11 hàm).
- Chưa chơi thử trên Flash và H5. Trận đầu tiên: thứ bảy 2027-01-02, 19:00. Cần ít nhất 2 người cùng nhóm cấp.
- Chờ duyệt: các số trong `internal/application/treasurehunt/balance_m50.go`.
