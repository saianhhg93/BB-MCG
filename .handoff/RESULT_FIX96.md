# RESULT FIX_96: Bang Hội Chiến

- Code và test: commit `0f26e037`; tài liệu: `84453a17` (local, chưa push). Chi tiết: `docs/memory/guild-war.md`.
- Kiểm tra: `go vet ./...` sạch; `go test ./...` 169 gói qua; `-race` 3 gói liên quan qua; lặp 20 lần gói handler qua; phá luật có chủ ý 67/67 bị test bắt; build được `bin/gameserver`.
- 16 hàm SQL đã thử với DB sandbox thật (báo danh và ghép cặp đua nhau, hoàn phí, phân thắng bại một lần), dữ liệu thử đã xóa.
- Đã `make game up` ở sandbox ngày 2026-12-30 07:02; migration `20261229235929_fix96_guild_war.sql` đã áp (4 bảng, 16 hàm).
- Chưa chơi thử trên Flash và H5. Cần ít nhất 2 bang cấp 2 trở lên, ngân sách trên 20.000.000. Bang duy nhất trong sandbox đang cấp 1, ngân sách 0.
- Chờ duyệt: các số trong `internal/application/guildwar/balance_m49.go`.
