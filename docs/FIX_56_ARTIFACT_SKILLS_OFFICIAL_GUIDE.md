# FIX_56 — Skill thần khí theo cẩm nang chính thức

Thay phần suy luận của [FIX_55](FIX_55_STONESEAL_RELOGHP_STARSETS_SIGNSETS_ARTIFACTS.md) bằng dữ liệu của cẩm nang:
- [Kỹ Năng Thần Khí](https://vuaphapthuat.go.vn/bai-viet/ky-nang-than-khi/4312.html): kỹ năng của từng ô và từng món.
- [Thăng Cấp](https://vuaphapthuat.go.vn/bai-viet/thang-cap/4316.html): cấp thần khí mở kỹ năng trưởng thành.
- [Tái Thiết Kỹ Năng](https://vuaphapthuat.go.vn/bai-viet/tai-thiet-ky-nang/4317.html): kỹ năng mới ngẫu nhiên, cấp 1, có thể trùng kỹ năng cũ.

Cẩm nang chỉ có tên kỹ năng. ID và con số lấy từ `data_tbl_skill` và `data_tbl_buff`.

## Thần khí chính
Thiên phú (`t1`) giữ nguyên theo template.

| Ô | Mã pool | Mở ở cấp thần khí | Kỹ năng |
|---|---|---|---|
| `t2` | `7-2` | 3 | Đồ Sát, Tinh Diệu, Thần Hựu, Phong Ma, Thiên Mệnh, Thiền Tâm |
| `t3` | `7-3` | 4 | Tuyệt Mệnh, Khiên Chế, Trấn Áp, Phá Quân, Đoạn Không, Toái Không |
| `t4` | `7-4` | 4 | Thiên Phệ, Thiên Khiển, Độc Thần, Tiêu Lệ, Trục Tà, Quỷ Phược |

- Thăng lên cấp 3 và cấp 4 thì kỹ năng mới xuất hiện ngay; nếu đang mặc, bảng kỹ năng được đẩy lại.
- Tái thiết chỉ ra kỹ năng trong pool của đúng ô đó.

## Thần khí phụ
Mỗi món một kỹ năng. Bậc theo màu: trắng / Trung Cấp / Cao Cấp.

| Ô | Món (trắng / xanh lục / xanh dương) | Mã pool | Kỹ năng |
|---|---|---|---|
| 1 | Bàn Thạch / Tân Nguyệt / Diễm Dương Ấn Chương | `7-11..13` | Linh Khải, Kiên Bích, Hội Tâm |
| 2 | Hành Giả / Hiền Giả / Thánh Giả Tượng | `7-20..22` | Tu Hành, Tụ Tài; xanh dương thêm Thần Phúc |
| 3 | Mê Thất / Hư Không / Hỗn Độn Kính | `7-17..19` | Điên Ma, Linh Động; xanh dương thêm Thiên Phách |
| 4 | Thủy Tinh / Vô Tượng / Hỗn Thiên La Bàn | `7-14..16` | Cường Thân, Đoạn Hồn, Nộ Mục |
| 5 | Hư Không / Thiên Tinh / Quang Diệu Châm | `7-23..25` | Ảo Linh, Chiến Phách, Thần Quyết |

## Hiệu ứng mới của bị động
| Kỹ năng | Giá trị theo bậc | Cách chạy |
|---|---|---|
| Tu Hành | 3 / 5 / 8% | Cộng EXP nhân vật sau trận, chỉ cho người mặc |
| Tụ Tài | 3 / 5 / 8% | Cộng bạc khóa sau trận, chỉ cho người mặc |
| Thần Phúc | 6% | Cả EXP và bạc khóa |
| Nộ Mục | 3 / 5 / 7 | Hồi SP mỗi lượt, tối đa `MaxSP`, gửi bằng `rSp` |
| Chiến Phách | 3 / 5 / 7% | Xác suất chặn hoàn toàn đòn vật lý |
| Ảo Linh | 3 / 5 / 7% | Xác suất chặn hoàn toàn đòn ma pháp |

- Phần trăm EXP tính trên thưởng gốc, rồi cộng với phần của sách kinh nghiệm. Nguồn không nói thứ tự này.
- Cẩm nang ghi "Tăng % ngăn chặn sát thương". Chọn cách hiểu là xác suất vì mô tả Chiến Phách trong DB ghi "có xác suất ngăn chặn", và thuộc tính 41/42 cũng được dùng cho buff "Xác suất 10% hấp thu sát thương ma pháp".

## Còn tồn tại
- **Kỹ năng chủ động của nhân vật chưa chạy đủ hiệu ứng.** Engine chỉ đọc đủ mô tả kỹ năng cho Pet. Với nhân vật, các kỹ năng giảm chỉ số (Khiên Chế, Trấn Áp, Phá Quân, Thiên Khiển, Độc Thần, Trục Tà, Quỷ Phược) chưa đổi chỉ số; Tuyệt Mệnh, Thiên Phệ, Tiêu Lệ chưa có phần kết liễu, hút MP, trừ SP; SP cũng chưa bị trừ khi dùng. Lỗi này có từ trước FIX_55.
- SP trong trận và hoạt lực nông trại/câu cá đang dùng chung `CurrentSP`, nên Nộ Mục cũng làm đầy hoạt lực.
- Cẩm nang đổi màu thần khí chính ở cấp 4/7/10/13, server đang đổi ở 6/11/16. Chưa sửa.
- Món đã có kỹ năng từ FIX_55 giữ nguyên kỹ năng cũ. DB cục bộ không có món nào.

## Kiểm chứng
- 57 ID trong các pool đều có trong `data_tbl_skill`, đúng tên, cấp 1.
- Test `TestFIX56_*`: mốc mở ô, pool từng ô khi thăng cấp và tái thiết, 15 món phụ, thưởng EXP/bạc cộng cùng sách, SP mỗi lượt, chặn đúng loại đòn, tháo hoặc hỏng thì mất hiệu ứng.
- Chưa thử trong game.
