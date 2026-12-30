# RESULT FIX_93 — Thế Giới Số

Trạng thái: xong mã ở sandbox, chờ bạn duyệt số tự đặt. Bảng số và bảng cổng nằm ở `docs/memory/digital-world.md`, trong mã ở `internal/application/dungeonrun/balance_m46.go`.

## Đã làm
- Thay cửa mở tự do từ cấp 60 bằng phụ bản đủ bốn giai đoạn; mở nhiệm vụ `50332` (trước đây bị FIX_66 khóa).
- Không có migration, không đổi dữ liệu trong DB.

## Đã kiểm
- `go vet ./...` 0; `go test ./...` 164 gói qua; `-race` hai gói phụ bản và NPC qua (nhóm test phụ bản); build server qua.
- Test đi trọn phụ bản bằng dữ liệu xuất từ DB sandbox; test cũ của FIX_81 đối chiếu quái, NPC, tọa độ, nhiệm vụ, vật phẩm với DB thật cũng qua. Test này được nới cho phụ bản có `FixedLeader`: nhiệm vụ được phép có mục tiêu hạ đúng boss của phụ bản.
- Cố ý phá 25 luật, test bắt được cả 25 (luật "thành viên không được mở trận boss" phải siết thêm test).

## Chưa làm
- (Đã xong 2026-12-29 22:38) `make game up`: server sandbox đang chạy bản này.
- Chưa chơi thử trên Flash và H5. Cần xem: điểm đáp của 24 cổng ở map 579 có đi lại được không, vị trí NPC ở 578 và 580, độ khó, chia nhóm tìm Tiểu Q, trưởng phiên rời đi.
