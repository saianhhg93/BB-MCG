# FIX_12 — Rà Soát & Chuẩn Hóa Vật Phẩm Rơi Ra Cho Toàn Bộ Túi Quà

- **Ngày thực hiện:** 2026-12-16
- **Phạm vi:** `internal/application/item/{effect_gift_box,pet_bags,gift_box_audit_test}.go`, `internal/presentation/rtmp/handlers/item/use.go`, `scripts/gen_gift_box_awards/main.go`, `supabase/seeds/zz_gift_box_loot_accurate.sql`

---

## 1. Hiện tượng / Vấn đề

1. **Túi quà mở ra sai vật phẩm không liên quan:**
   - Một số túi quà như `846` (*Túi Quà Ma Thú Yếu Quyết*) và `847` (*Túi Quà Bảo Vật Thần Kỳ*) sau `FIX_11` mở ra *Thăng Tinh Thạch* (`5`) hoặc *Thuốc Tăng Trưởng Pet Loại C* (`964`) do dữ liệu fallback chung sinh tự động.
2. **Lỗi `Internal error: cannot use item` trên túi tự chọn theo nhóm (`3239`, `4890`, `4891`, `5885`, `6438`...):**
   - Các túi tự chọn như `3239` (*Túi Quà Ma Thú Yếu Quyết Siêu Cấp*: *"Chứa 11 Sách Kỹ Năng Pet Cao Cấp, có thể chọn 1 trong 11 cái để nhận"*) không liệt kê tên từng cuốn sách trong `description` nên `giftBoxEffectHandler` không tìm được lựa chọn và trả `ErrCannotUseItem`.
   - Ngược lại, một số túi gói nhiều món cố định (như `6740`, `6826`, `6047`) có chứa tên một túi con mang chữ `"tự chọn"` trong `description` lại bị `giftBoxEffectHandler.CanHandle` nhận nhầm.

---

## 2. Nguyên nhân gốc rễ

1. **Chưa đối chiếu `data.data_tbl_plan` khi sinh `data_tbl_item_award`:**
   - Trong dữ liệu gốc của `luthebao/mcgame`, `data.data_tbl_plan` đã định nghĩa sẵn bảng rơi đồ chuẩn xác của *Magic Campus / 魔力学堂*: `st = '3-25'` (19 sách *Ma Thú Yếu Quyết* cho `846`), `st = '3-35'` (28 bảo vật cho `847` và `4837`), `st = '3-19'` (quà Tết cho `192..194`), `st = '3-23'` (`6 Hộp Tình Duyên`), `st = '3-631'` (11 sách *Siêu Cấp* cho `3239`), `st = '3-5417'` (6 sách *Sơ Cấp* cho `6831`).
2. **Thiếu bộ phân giải theo nhóm trong `giftBoxEffectHandler` & lỗi `ToLower` chữ hoa tiếng Việt:**
   - `effect_gift_box.go` chỉ tìm khớp tên từng vật phẩm trong `description` mà chưa hỗ trợ phân giải theo nhóm (`Ma Thú Yếu Quyết`, `Tẩy Tủy Đan`, `Bảo Thạch Thượng Hạng`, `Đá Kháng`, `Bí Điển`, `Ma Tâm Đỏ`, `Cánh`, `Thời Trang`, `Huy Chương`...).
   - `normalizePetSummonText` trong `pet_bags.go` gọi `vietnameseSummonReplacer.Replace(value)` trước `strings.ToLower(value)`, khiến chữ hoa `"Đ"` trong `"Tẩy Tủy Đan"` không được chuyển thành `"d"`.
   - `SelMultiItemByIdx` trong `handlers/item/use.go` luôn dùng `ItemTypeConsumable` ngay cả khi `choice.TableType == 19` (trang bị/cánh).

---

## 3. Giải pháp đã áp dụng

1. **Nâng cấp `giftBoxEffectHandler`, `normalizePetSummonText` & `SelMultiItemByIdx`:**
   - Cập nhật `CanHandle` trong `internal/application/item/effect_gift_box.go`: hỗ trợ `type IN (508, 509, 550)` (`use_type = 1`), loại bỏ các túi quay ngẫu nhiên (`ngẫu nhiên`, `xác suất`, `có cơ hội`) và các túi gói nhiều món cố định (`mở nhận ...*...`) để không bị chiếm quyền khỏi `awardEffectHandler`.
   - Thêm `resolveCategoryGiftBoxChoices` phân giải chính xác lựa chọn từ `data_tbl_plan` (`3-631` cho `3239` gồm 11 sách `3216..3226`; `3-5417` cho `6831` gồm 6 sách `434..437, 802, 804`) và từ `TBL_ITEM_TEMPLATE` / `TBL_EQUIPT_TEMPLATE` theo đúng từng nhóm vật phẩm (`Tẩy Tủy Đan`, `Bảo Thạch Thượng Hạng`, `Đá Kháng`, `Bí Điển`, `Ma Tâm`, `Mệnh Hồn`, `Thú Thạch`, `Đá Thiên Phú`, `Phù Văn`, `Cánh`, `Thời Trang`, `Công Thức`, `Huy Chương`...).
   - Sửa `normalizePetSummonText` trong `internal/application/item/pet_bags.go` thành `vietnameseSummonReplacer.Replace(strings.ToLower(value))` để chuẩn hóa đúng mọi chữ hoa tiếng Việt (`Đ` -> `d`).
   - Sửa `SelMultiItemByIdx` trong `internal/presentation/rtmp/handlers/item/use.go`: dùng `domainitem.ItemTypeEquipment` khi `choice.TableType == 19`.
2. **Thay thế `zz_generic_gift_box_awards.sql` bằng `supabase/seeds/zz_gift_box_loot_accurate.sql`:**
   - Gỡ bỏ `supabase/seeds/zz_generic_gift_box_awards.sql` (dữ liệu fallback chung chứa *Thăng Tinh Thạch* / *Thuốc Pet*).
   - Nâng cấp `scripts/gen_gift_box_awards/main.go` kết hợp 3 nguồn:
     - **Nguồn 1 (`data.data_tbl_plan` & gói tiền/EXP):** ánh xạ chính xác `846` (`st = '3-25'`), `847` & `4837` (`st = '3-35'`), `192..194` (`st = '3-19'`), `6` (`st = '3-23'`), và các gói *Hoàng Kim Lễ* / *Ngân Phiếu Lễ* / *Bạch Ngân Lễ* / *Bảo Rương Kinh Nghiệm*.
     - **Nguồn 2 (Parse mô tả chi tiết):** phân biệt rõ gói nhận đủ (`payload = '{"guaranteed": true}'::jsonb`) và gói quay ngẫu nhiên 1 món (`payload = '{}'::jsonb`).
     - **Nguồn 3 (Pool chuẩn theo chủ đề):** chỉ ghép đúng vật phẩm cùng loại trong `data_tbl_item_template` / `data_tbl_equipt_template`, tuyệt đối không trộn *Thăng Tinh Thạch* hay *Thuốc Pet* vào các túi không liên quan.
   - Tổng cộng sinh `60,041` dòng phần thưởng cho `2,710` túi quà (`27` tiền/EXP, `314` mô tả chi tiết, `2,369` plan/chủ đề).

---

## 4. Cách kiểm tra (Verification)

1. **Unit Tests & Build (`$env:GOARCH = "amd64"`):**
   - `go build -o bin\gameserver.exe ./cmd/gameserver`: **PASS**.
   - `go vet ./...`: **PASS**.
   - `go test -count=1 ./internal/application/item/... ./internal/presentation/rtmp/handlers/item/...`: **PASS** (bao gồm `gift_box_audit_test.go` kiểm tra `846`, `847`, `3239`, `6831`, `4890`, `4891`, `5885`, `6438`, `3846`, `4887`, `6740`).
2. **Kiểm toán 100% túi quà trong Shop Vàng (PostgreSQL):**
   - Tổng số túi quà `use_type = 1` đang bán trong Shop Vàng: `2,339` túi (`2,053` túi xử lý qua `data_tbl_item_award`, `107` túi tự chọn qua `giftBoxEffectHandler`, `179` túi pet/Thần Binh qua `petBagEffectHandler` & `giftBoxEffectHandler`) → **`0` túi bị `ErrCannotUseItem`**.
   - Mẫu kiểm tra thực tế:
     - `846` (*Túi Quà Ma Thú Yếu Quyết*): `19` sách *Yếu Quyết Ma Thú* (`434..437, 802, 804, 868..873, 875..880, 889`).
     - `847` (*Túi Quà Bảo Vật Thần Kỳ*): `28` bảo vật từ `st = '3-35'` (*Thượng Hạng Mệnh/Trí/Lực/Thần/Xảo Thạch*, *Loa*, nguyên liệu cao cấp...).
     - `3239` (*Túi Quà Ma Thú Yếu Quyết Siêu Cấp*): mở `MultiItemPanel` chọn 1 trong `11` sách Siêu Cấp (`3216..3226`).
