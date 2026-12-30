# RESULT FIX_95: Viễn Chinh Vô Ưu, trận thật

- Code và test: commit `623699cf` (local, chưa push). Chi tiết: `docs/memory/expedition.md`.
- Kiểm tra: `go vet ./...` sạch; `go test ./...` 167 gói qua; `-race` 3 gói liên quan qua; lặp 20 lần gói handler qua; phá luật có chủ ý 42/42 bị test bắt; build được `bin/gameserver`.
- Đối chiếu DB sandbox: đủ quái, đồ và Thiên Phú Thạch mà code dùng.
- Đã `make game up` ở sandbox ngày 2026-12-29 23:19; migration `20261229160724_fix95_expedition.sql` đã áp (3 bảng, 7 hàm). Ghi dữ liệu qua Go chưa được thử với DB thật, phải chờ sự kiện mở.
- Chưa chơi thử trên Flash và H5.
- Chờ duyệt: các số trong `internal/application/expedition/balance_m48.go`.
