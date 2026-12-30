# Nghiệm thu: Điều tra 4 nguồn chính thức

**Trạng thái: `NEED REVISION`**

- Phần thu thập và dịch ngược client: dùng được.
- Phần website và Phase 1 của kế hoạch: phải sửa. Trong 4 hạng mục Phase 1, chỉ `P1-02` giữ được như đề xuất.
- Việc sửa tài liệu không chặn đợt triển khai đầu tiên, vì đợt đó dựa trên các điểm đã được kiểm lại dưới đây.

**Ngày:** 2026-12-24. **HEAD:** `1331adad`, không đổi. `git status` chỉ có `.handoff/` và 2 tài liệu mới; không có code server nào bị sửa.

## 1. Đối chiếu tiêu chí nghiệm thu

| Tiêu chí | Kết quả | Ghi chú |
|---|---|---|
| 4 nguồn có trạng thái và bằng chứng | Đạt | |
| Manifest kèm hash | Đạt | |
| Hiệu chuẩn 40/40 | Đạt | Chỉ kiểm RPC và ID của client `490`. Không kiểm phần đọc website. |
| Tài liệu đủ mục | Đạt về hình thức | Mục 5 gần như trống |
| Không gán ID từ bài viết web | Không đạt | Xem 3.4 |
| Phase 1 chỉ gồm mục có căn cứ | Không đạt | Xem mục 2 |
| Q1–Q11 có câu trả lời | Đạt một phần | Q1 chỉ xét 442 trên 1.287 túi; bảng bằng chứng tự mâu thuẫn |
| Tự kiểm tra 30 khẳng định | Yếu | Đa số chỉ kiểm "file có tồn tại", không kiểm kết luận |
| Phạm vi ghi và HEAD | Đạt | |

## 2. Kiểm lại 4 hạng mục Phase 1

| Mã | Kết luận | Bằng chứng |
|---|---|---|
| `P1-01` `skillLearnByClient` | **Loại bỏ** | H5 gọi hàm này bằng `net.notify`, không chờ `_result` (`index.0323f.js`, quanh vị trí 4804485; `FIX_40` cũng ghi như vậy). Kiểu Responder chỉ đúng với Flash, mà danh sách `ws_notify_rpcs.go` không áp dụng cho Flash. Gỡ ra có thể gây lại lỗi `unknown txid` trên H5. |
| `P1-02` `setWingHide` | **Giữ** | Flash và H5 đều gọi và chờ kết quả; server chưa có handler. Đã có mẫu để theo: `SetDressHide` trong `handlers/item/misc.go`. |
| `P1-03` icon Kim Lan | **Hoãn** | Chép file không làm thay đổi gì: `FIX_49` đã đổi pet `2331`/`2332` sang icon `3060100500010`. Muốn thấy icon mới phải đổi cả DB, trong khi model `061`/`062` vẫn thiếu nên hình pet và icon sẽ lệch nhau. |
| `P1-04` buff 41/42 | **Hoãn, viết lại** | Code đã xử lý: `internal/domain/combat/buff_effects.go:176-179` cộng 41/42 vào giảm sát thương. Ghi chú "chưa áp dụng" trong `FIX_47` đã cũ. Câu hỏi thật là nên giảm % hay là *xác suất* miễn sát thương, vì mô tả `1386` ghi "Xác suất 7%" và `2846` ghi "Có 7% không chịu sát thương". Đây là thay đổi cân bằng trận. |

## 3. Lỗi và thiếu sót khác

### 3.1. SWF Việt Nam đã tải nhưng không được phân tích

Bản kiểm nhanh cho thấy đây là nguồn quý nhất đợt này:

- SWF của Vua Pháp Thuật cùng phiên bản `0.9.9a33.490` với Flash của BB-MCG. Chỉ khoảng 150 chuỗi khác nhau.
- Tên túi phù văn trên Flash cục bộ bị đảo so với bản VN. Ví dụ `5187`: Flash ghi "Tăng Sát Thương MP Tím", bản VN và DB ghi "Giảm STVL Tím". Đã kiểm theo ID: đúng 4 túi bị đảo là `5187`/`5188` và `5193`/`5194`. Các túi cam chỉ khác cách viết tắt.
- Bản VN đã dịch các chuỗi còn sót tiếng Trung, ví dụ "Tăng免死" thành "Tăng Miễn Tử".

### 3.2. Bỏ sót lịch sự kiện 2026

Lezi có mốc 2026 cho nhiều NPC sự kiện, còn DB phần lớn vẫn ghi mốc 2024–2025. Giáng Sinh 24–27/12/2026 được cả Lezi, bản VN và 4399 xác nhận, nhưng NPC `924` trong DB vẫn ghi năm 2024 nên đang ẩn.

**Không nên chỉ sửa ngày.** Nhiệm vụ `5540` cần vật phẩm `5908` và `5909`. Không tìm thấy nguồn rơi của `5909`, và server chưa có code sinh NPC `2369`, `2370`, `2371` trên các map sự kiện. Bật NPC lúc này sẽ cho người chơi nhận nhiệm vụ không làm xong được.

### 3.3. Phần website

- Trang cẩm nang của Vua Pháp Thuật có 832 liên kết, chỉ 57 đã được tải. Giới hạn cho phép là 400 trang.
- Bỏ sót nhiều bài hệ thống: Phù Văn, Mật Bảo, Khế Ước Chiến Thú, Không Gian Điêu Khắc, Cây Ước Nguyện, Cẩm Nang Nhiệm Vụ.
- 42 trên 85 trang đã tải gần như không có nội dung riêng.
- Cả 85 trang bị xếp chung vào chủ đề "Túi quà". `facts` chủ yếu lấy từ menu, không phải thân bài.
- Bài Tân Thủ (`4266`), Chân Hồn (`7469`) và Hồn Khí (`6335`) có nội dung thật nhưng không được trích.

### 3.4. Kết luận chưa đúng

- **`TBL_PLAN st=3-<id>`** không phải "bẫy" mới: `docs/database/details/TBL_PLAN.md` đã ghi `t=3` là đồ rơi từ quái.
- **`gift_box_evidence.tsv`** vẫn chấm mức `A` cho 162 dòng dựa trên `st=3`, trái với lệnh cấm trong chính tài liệu. Không được dùng 162 dòng này.
- **"狂欢的雪人" gán cho item `2129`** là sai loại. Đây là quái sự kiện, đúng tên NPC `2371`. Trong DB, `2129` là Túi Mỹ Thực Cuồng Chiến.
- **3 RPC kết nghĩa** được liệt kê là tính năng chưa có, nhưng Go đã đăng ký cả ba. Số RPC mới thật là 26, không phải 29.

## 4. Sàng lọc kế hoạch

| Hạng mục | Quyết định | Lý do |
|---|---|---|
| `P2-01`–`P2-04` | Tạm hoãn | Không client nào hiện có gọi các RPC này. Làm trước chỉ tạo code không kiểm thử được. |
| `P3-01` nhập dữ liệu mới | Tạm hoãn | Cần chọn từng ID, kiểm asset và có bản dịch. |
| `P3-02`, `P3-03` nâng SWF | Tạm hoãn | Rủi ro mất Việt hóa cao. Hai mục còn phụ thuộc vòng vào nhau. |
| Sự kiện Giáng Sinh và lịch 2026 | Đợt riêng | Phải làm phần sinh quái và vật phẩm trước khi bật NPC. |

**Đối chiếu ràng buộc:**

- **Flash và H5:** `P1-01` có thể làm hỏng H5. Các mục còn lại không ghi đè ID hoạt động `84`/`85`.
- **Việt hóa:** chỉ `P3-03` có nguy cơ làm mất.
- **Tiền tệ:** không mục nào sửa ví chính hay `character_currencies`. `P2-03` và `P2-04` chưa nói rõ mua lượt trừ loại tiền nào, phải bổ sung nếu làm sau này.
- **Preload:** `P3-01` có nêu đúng yêu cầu cho pet có ID trên `2330`.
- **RAM:** không mục nào có dấu hiệu tăng đáng kể. Chưa đo thực tế.

## 5. Điểm làm tốt

- Tìm và tải được SWF Việt Nam chính thức.
- Tách tool nháp thành module riêng, không ảnh hưởng `go vet ./...`.
- Ghi `KHÔNG CÓ NGUỒN` thay vì bịa số liệu cho Q2, Q3, Q4 và Q6.
- Xác nhận đúng xung đột ID hoạt động `84`/`85`.
- Tuân thủ phạm vi: không sửa code, không commit, không vượt đăng nhập.

## 6. Việc Gemini cần sửa trong tài liệu

1. Bỏ `P1-01`; chuyển `P1-03`, `P1-04` và toàn bộ Phase 2 sang Tạm hoãn.
2. Phân tích SWF Việt Nam theo từng ID, thêm vào mục 4 và 5.7.
3. Thêm mục lịch sự kiện 2026, kèm tình trạng chuỗi nhiệm vụ.
4. Tải tiếp các bài hệ thống còn thiếu và trích từ thân bài.
5. Hạ mức 162 dòng `st=3`, sửa `2129` thành NPC `2371`, sửa số RPC mới.
6. Gỡ phụ thuộc vòng giữa `P3-02` và `P3-03`.

## 7. Giới hạn của lần nghiệm thu này

Kiểm bằng cách đọc code, client và truy vấn DB chỉ đọc. Chưa chạy `go test`, chưa mở game trên Flash hay H5. Con số 150 chuỗi ở mục 3.1 đến từ so sánh chuỗi nhanh, chưa phải bảng đối chiếu theo ID; riêng 4 túi phù văn đã kiểm theo ID giữa Flash và DB.
