# REVIEW `FIX_80A_R1`

**Kết luận:** **`PASS`**. Cả 6 mục R1–R6 của `REVIEW_FIX80A.md` đã sửa đúng.
**Người review:** Claude. **Ngày:** 27/12/2026. **Phạm vi:** `3af2a5e0..9406ce5b`, 1 commit.
**Cách làm:** đọc diff, chạy lại kiểm tra, và gỡ từng bản sửa trong một bản sao ngoài repo để xem test có bắt được lỗi không. Không sửa code, không ghi DB. **Chưa chơi thử trong game.**

## 1. Đối chiếu

| Mục | Kết quả | Khi gỡ bản sửa |
|---|---|---|
| R1. Ghi tiến độ đồng thời | Đạt. Khoá riêng theo phiên từ lúc đọc tới lúc cập nhật bộ nhớ, không giữ `s.mu` khi gọi DB, không có lời gọi lồng nhau gây kẹt khoá | Test đỏ: chỉ còn 1/5 người |
| R2. Mời ra giữa trận | Đạt. Đưa ra sau `ClearBattle()`, phần thưởng đã phát trước đó. Người đang ở trận khác không bị đưa ra nhầm | Test đỏ: vẫn ở map 504 |
| R3. Test đi trọn | Đạt. Vào, qua 4 cổng, trả nhiệm vụ, kết thúc trận và rời bằng NPC 194 đều qua handler thật | Không áp dụng |
| R4. Hoàn vé | Đạt. Giữ khoá, số lượng, ô; client nhận đúng ô đã đổi | Test đỏ: vé không về túi |
| R5. Trưởng nhóm hết máu | Đạt. Từ chối và báo lý do; chặn thêm khi đang trong trận hoặc tạm rời nhóm | Test đỏ: thành viên bị kéo vào |
| R6. Log, thông báo, `gofmt` | Đạt | Phần thông báo: test đỏ. Phần log chỉ đọc code, không có test |

## 2. Đã chạy lại

- `go vet ./...`, `go test ./...`: đạt. `gofmt`: sạch trên các file của commit.
- `-race`: đạt ở 15 gói liên quan.
- Container `mcgame-server` dựng sau commit, không có log lỗi.
- Không đổi DB, seed, `.as`, H5, `quietMethods`.

## 3. Ghi chú, không cần sửa ngay

- Ca "trưởng nhóm dùng phù ra ngoài" chuyển cảnh trực tiếp bằng `MoveToScene`, chưa qua handler dùng phù. Móc rời phiên vẫn là móc thật. Nên thử ca này trong game.
- `lockRun` tạo lại một khoá nhỏ nếu có lời gọi `MutateProgress` tới phiên đã kết thúc, và khoá đó không được dọn. Ảnh hưởng không đáng kể; có thể sửa kèm trong `FIX_80B`.
- Khi chơi thử, để ý màn hình của người bị mời ra: `onSceneEnter` tới client ngay trong lúc xử lý kết thúc trận.
