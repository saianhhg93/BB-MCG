# Báo Cáo Kỹ Thuật - FIX_43 (2026-12-23)

Rà soát và chuẩn hóa nội dung toàn bộ túi quà theo mô tả và tên vật phẩm, cho Flash và H5. **2709 túi: 2173 túi được ghi lại nội dung, 536 túi giữ nguyên.** Không đổi schema.

Danh sách từng túi nằm trong [`reports/FIX_43_GIFT_BOX_AUDIT.md`](reports/FIX_43_GIFT_BOX_AUDIT.md), do tool sinh ra.

**Phạm vi kiểm tra:** unit test, race test, seed chạy 2 lần trên database thật và khởi động container. Chưa bấm thử trên client Flash/H5 thật.

## 1. Hiện tượng

- Mở túi nhận vật phẩm không liên quan tới tên hoặc mô tả.
- Túi "chọn 1 trong N" phát ngẫu nhiên thay vì mở bảng chọn. Khi có bảng chọn, thứ tự các món đổi sau mỗi lần mở.
- Quà phụ "có cơ hội nhận" nằm chung bể với pet chính, nên có lúc mất pet chính.
- Túi trả phí mở miễn phí.
- Thời trang ghi "(1 Ngày)" không mang đúng thời hạn.

## 2. Nguyên nhân gốc rễ

1. **Dữ liệu:** phần lớn dòng trong `data.data_tbl_item_award` là nội dung chung chung, không được đối chiếu với mô tả.
2. **Bộ quay thưởng** chỉ biết "chắc chắn" và "rút 1 theo trọng số". Nó không diễn đạt được tỷ lệ quay riêng, rút theo loại, hay số lượng trong khoảng.
3. **Trả phí:** server không đọc giá "Cần dùng N Vàng để mở" và chưa có RPC `onUsePackageByMoney`.
4. **Thứ tự bảng chọn:** cache duyệt một map hơn 56 nghìn dòng mỗi lần mở túi. Map của Go không có thứ tự cố định, nên vừa chậm vừa làm bảng chọn bị xáo.

## 3. Giải pháp

### 3.1 Tool sinh dữ liệu

`scripts/gen_gift_box_awards/` đọc `supabase-db`, khớp tên thật và sinh ra hai file cố định: seed `supabase/seeds/zzz_fix43_gift_boxes_auto_match.sql` và báo cáo kiểm toán. Tool không ghi vào database. Tên nào không khớp thì được liệt kê trong báo cáo, không đoán ID.

| Nhóm | Nội dung | Ghi lại | Giữ nguyên |
|---:|---|---:|---:|
| 1 | Thời trang, phi hành, cánh có thời hạn | 119 | 0 |
| 2 | Chọn 1 trong N | 67 | 6 |
| 3 | Túi pet và quà phụ | 117 | 0 |
| 4 | Danh sách trong mô tả | 444 | 0 |
| 5 | Khớp theo tên túi | 20 | 6 |
| 6 | Túi lồng túi | 28 | 0 |
| 7 | Túi trả phí | 61 | 5 |
| 8 | Không ghi vật phẩm: 1 trong 4 loại mặc định | 1317 | 0 |
| – | Đã đúng từ các bản sửa trước | 0 | 519 |

648 vật phẩm có bảng thưởng nhưng không phải túi được để nguyên.

### 3.2 Quy tắc mới trong cột `payload`

| Khóa | Ý nghĩa |
|---|---|
| `guaranteed` | Luôn nhận |
| `choose` | Người chơi chọn 1 trên `MultiItemPanel` |
| `chance` | Quay riêng, tính theo phần vạn (500 = 5%) |
| `group` | Rút đều một nhóm, sau đó rút một dòng trong nhóm |
| `min`, `max` | Số lượng quay đều trong khoảng |
| `expire_minutes` | Thời hạn của trang bị, tính từ lúc nhận |

### 3.3 Túi trả phí

- Giá lấy từ "Cần dùng N Vàng để mở". "Giá gốc" không bao giờ được dùng.
- Túi có nội dung cố định: server gửi `usePackageByMoney`, client xác nhận bằng `onUsePackageByMoney`, lúc đó mới trừ vàng.
- Túi vừa chọn vừa trả phí: chỉ trừ vàng khi đã chọn món. Đóng bảng thì không mất gì.
- Vàng và chỗ trống được kiểm tra trước khi trừ, trong khóa theo nhân vật. Bấm nhiều lần cùng lúc chỉ bị trừ một lần.
- Sau khi trừ, server gửi `onMinusMoney`. Mở hàng loạt bị từ chối với túi trả phí và túi chọn.

### 3.4 Cần người vận hành quyết định

- **Quà phụ không có tỷ lệ** trong dữ liệu, đang dùng 5% (mục 5 của báo cáo).
- **Túi trả phí có nội dung mặc định:** `5708` Túi Quà Cánh Pet Tím (2250 vàng) và `5883` Thời Trang Hiếm (208 vàng). Mô tả không nêu tên món cụ thể.
- **Túi trả phí mở ra một túi dùng nội dung mặc định:** `5702` → `4878`, `6665` → `4720`, `5857` → `4602`, `5862` → `4857`.
- **Bảng ánh xạ tên viết lệch** (mục 3 của báo cáo) do người viết tool lập, ví dụ "Chìa Khóa Pha Lê" → "Chìa Khóa Thủy Tinh". Nên xem lại.
- **Mệnh hồn, phù văn và các loại điểm** không có template vật phẩm, nên túi chỉ chứa chúng đang dùng nhóm 8 (mục 8 của báo cáo).
- Tên pet `2074` trong `data_tbl_creature` bị hỏng ký tự ("Ma Nh?n"). Chưa sửa vì nằm ngoài phạm vi.

## 4. Cách kiểm tra

```bash
GOARCH=amd64 go build -o bin/gen_gift_box_awards.exe ./scripts/gen_gift_box_awards
bin/gen_gift_box_awards.exe
docker exec -i supabase-db psql -U postgres -d postgres -v ON_ERROR_STOP=1 < supabase/seeds/zzz_fix43_gift_boxes_auto_match.sql
GOARCH=amd64 go test ./internal/application/item ./internal/presentation/rtmp/handlers/item ./internal/gamedata ./scripts/gen_gift_box_awards
```

Chạy lại tool hoặc seed phải cho cùng kết quả.

| Túi mẫu | Kết quả đúng |
|---|---|
| `5331`, `5330` | Trang bị `2065`, hết hạn sau đúng 1 ngày |
| `3846` | Bảng chọn 3 cánh `1676`, `1677`, `1678` màu Cam |
| `4190` | Luôn có pet Hắc Nhân Mã phẩm chất 1.5; 5% có thêm Đôi Cánh Thần Kỳ |
| `3981` | Đúng 1 trong 7 món ghi ở mô tả |
| `3000` | Cánh nhân vật màu Trắng |
| `5036` | 1 túi `3428`; mở `3428` ra bảng chọn lông vũ cấp 4 |
| `6672` | Dưới 2550 vàng bị từ chối; chọn xong trừ đúng 2550; đóng bảng không mất gì |
| `6`, `194`, `847` | Nguyên liệu cấp 4 ×1–10, bảo thạch cấp 4 ×1–10, Kim Cương Cấp 4 ×5, hoặc Tẩy Tủy Đan Tím ×1 |

Các mẫu có luồng RPC (`3846`, `4190`, `5036`, `3428`, `6672`) được test qua cả phiên `rtmp` và `ws`. Các mẫu còn lại được test ở tầng service, phần mà hai client dùng chung.
