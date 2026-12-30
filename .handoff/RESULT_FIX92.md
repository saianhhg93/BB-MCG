# RESULT FIX_92 — Chu Ma Điện

Trạng thái: xong mã ở sandbox, chờ bạn duyệt số tự đặt. Không có TASK riêng; bảng số cần duyệt nằm ở `docs/memory/demon-hall.md`, mục "Số tự đặt", và trong mã ở `internal/application/demonhall/balance_m45.go`.

## Khác với dự kiến ban đầu
- Có script gốc của các NPC 1771–1777 trong `data_tbl_npc.script_off`, nên tỉ lệ EXP, bạc, ấn chương và 25 rương là có nguồn.
- Script cho thấy đây là một sảnh chung, nên không dùng khung phó bản.
- Ruột gói 883, 884 và rương không có nguồn: Claude tự đặt.

## Đã kiểm
- `go vet ./...` 0; `go test ./...` 164 gói qua; `-race` gói sảnh qua.
- Test hàm SQL trên DB sandbox: 8 nhóm vào cùng lúc thì đúng 5 nhóm được vào.
- Cố ý phá 12 luật, test đều bắt được (luật chờ đổi kênh phải siết thêm test).

## Chưa làm
- (Đã làm 29/12/2026 22:17) Migration đã áp vào DB sandbox bằng `make game up`, server sandbox chạy bản mới.
- Chưa chơi thử trên Flash và H5. Cần xem: quái và rương hiện đúng chỗ, độ khó Ma Vương, thông báo sau trận, đổi kênh sau khi rớt mạng.
