# RESULT FIX_101: Khối Ma Thuật, Cân Đá, Nông Trại (Đại Tiệc Pháp Thuật)

- Code và test: commit `e3242a13`; tài liệu ở commit ngay sau (local, chưa push). Chi tiết: `docs/memory/magic-party.md`.
- Kiểm tra: `go vet ./...` sạch; `go test ./...` qua; `-race` hai gói mới qua; phá luật có chủ ý 103 kiểu: 95 bị bắt, 7 chưa bị bắt (chốt chặn thứ hai hoặc không đổi kết quả), 1 không biên dịch được.
- 5 hàm SQL đã thử với DB sandbox thật trước và sau khi áp migration.
- Đã gỡ hai bản giả cũ: `getWeightMasterData` và `updateAnniversaryCrossRank`.
- Đã `make game up` ở sandbox ngày 2026-12-30 13:21; migration `20261230061803_fix101_magic_party.sql` đã áp (2 bảng, 5 hàm).
- Chưa chơi thử trên Flash và H5. Chơi được ngay mỗi ngày.
- Chờ duyệt: mục "Cách làm tự đặt" trong tài liệu, nhất là bảng điểm, tỉ lệ 1 điểm = 1 Điểm Chu Niên và mốc 60/300 điểm.
