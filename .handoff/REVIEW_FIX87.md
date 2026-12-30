# REVIEW `FIX_87`: Không Gian Đa Chiều và NPC Bí Cảnh

**Người review:** Claude (Architect). **Ngày:** 29/12/2026.
**Phạm vi:** `33448bb7..8e1628fd`, 4 commit, 15 file, trên `sandbox/fix85`.
**Kết luận:** **PASS.** Không có lỗi phải sửa. `FIX_87` đóng ở sandbox; **chưa chơi thử** trên Flash và H5.

## 1. Đối chiếu TASK

| Phần | Kết quả |
|---|---|
| **A** Phó bản | Đạt. Vào, xuống tầng, lên tầng, rời, đi nhóm, tách phiên đều đúng. Cửa chỉ chạy khi đứng đúng map |
| **A** Vé | Đạt. Kiểm và trừ dùng chung một hàm chọn vé. Trả lại đúng túi, ô, trạng thái khoá và hạn khi lỗi. Phó bản cũ không bị kiểm hạn |
| **B** Quái 591 | Đạt. Chỉ cặp map 577 và quái 591 được qua. Khoảng quay khớp DB: 99–100 |
| **C** NPC 2351 | Đạt. H5 mở bảng, Flash có lời chỉ dẫn, ba mục kia giữ nguyên |
| **D** Tài liệu | Đạt |
| Quy định | Không đụng DB, seed, client, `quietMethods`. Không file mới nào quá 400 dòng |

## 2. Hết 60 phút về map 9

TASK A.3 ghi "về map 55", còn code đưa về map 9 (Đông Huyền Thành). **Chấp nhận bản của Gemini.** Mình viết TASK sai: khung hiện đưa mọi phó bản không cho vào lại về map 9 khi hết giờ. Rời bằng Vết Nứt vẫn về Điêu Linh Thôn. Sửa riêng cho phó bản này sẽ lệch với các phó bản khác.

## 3. Mình đã tự chạy

| Kiểm | Kết quả |
|---|---|
| `go vet ./...` | Sạch |
| `go test ./...` (`amd64`) | 161 gói đạt, không gói nào lỗi |
| `-race` cho 6 gói trong TASK | Đạt |
| Test DB thật `TestFix80*`, `TestFix81*` | Đạt hai lượt, không bỏ qua. Sau đó còn 2 nhân vật, 0 phiên phó bản |
| `gofmt` trên nội dung đã commit | Sạch. `gofmt -l` trên bản làm việc hiện 3 file chỉ vì Windows đổi xuống dòng thành CRLF |
| Server đang chạy | Dựng sau commit cuối, khởi động không lỗi |

**Gỡ bỏ từng phần:** 8 phép, lần nào cũng có test đỏ: kiểm hạn vé, kiểm map cửa vào, kiểm map cửa ra, chỉ map 577, cho 591 qua lọc, nhận vé túi nhiệm vụ, ưu tiên túi thường, trả vé khi lỗi.

Chưa kiểm: hình nền map 516 và 577 trên H5, việc bay ở tầng 1, bảng Bí Cảnh trên hai client. Cả ba nằm trong danh sách chơi thử.

## 4. Ghi nhận, không chặn

- **Cổng DB 54322 và Studio 54323 của sandbox không mở ra máy.** Windows đang giữ dải 54315–54414 cho riêng nó, nên Docker không gắn được. Không do `FIX_87`. `make game up` cần cổng DB để chạy migration, nên **lần chạy sau sẽ dừng ở bước này**. Đề xuất: đặt `POSTGRES_DIRECT_PORT=55432` và `STUDIO_LOCAL_PORT=55433` trong `docker/.env`, ngoài các dải bị giữ. Nếu dùng Supabase MCP thì sửa cả cổng trong `.mcp.json`. Chờ người dùng quyết định.
- Test của `FIX_87` chạy từ xa cho cửa vào chỉ thử ở map 9. Đủ cho quy tắc hiện tại.
- Cửa của các phó bản cũ vẫn chưa kiểm map người gọi, đúng như TASK để lại.

## 5. Tiếp theo

Gemini làm `FIX_88` theo `TASK_FIX88.md`, nền `8e1628fd`. Danh sách chơi thử của `FIX_87` là mục 5 của `TASK_FIX87.md`, thêm một dòng: hết 60 phút thì về Đông Huyền Thành.
