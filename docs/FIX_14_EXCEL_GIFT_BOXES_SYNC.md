# FIX_14: Đối Chiếu & Đồng Bộ Cấu Hình Túi Quà Từ Excel (`Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx`)

## 1. Hiện tượng / Vấn đề
- File `docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx` (sheet `Tui_Qua_Va_Phan_Thuong`, `3,389` dòng cho `212` túi quà `ID 6..1474`) được chỉnh sửa thủ công và cần đối chiếu chéo chặt chẽ với PostgreSQL trước khi đồng bộ để tránh nhầm lẫn ID/Tên.
- Khi đối chiếu, có 4 nhóm cần xử lý ở cả seed SQL lẫn logic Go:
  1. **Tiền tệ khóa & Chiến tích:** `Ngân Phiếu (Bạc khóa)` (`moneyBind`), `Kim Phiếu (Vàng khóa)` (`goldBind`) chưa có `BasicCurrency` type ID trong `awardEffectHandler` (`type = 30`); `Chiến tích` (`1083..1086, 1453`) cần cộng `CurrencyBattlePoint` (`type = 35, award_id = 1`).
  2. **Huy chương danh hiệu & Rương trang bị theo tộc:** `21` huy chương danh hiệu (`39, 210, 795..799, 959, 960, 1088..1103, 1362`) và `6` rương trang bị theo tộc (`1429..1434`) chưa có ID số trong cột `D` của Excel.
  3. **Nhận theo tộc tương ứng (`749, 788, 791, 792, 793`):** `awardEffectHandler.resolveAwards` chưa lọc theo `payload.class_id` của nhân vật.
  4. **Shop Vàng & Excel đồng bộ:** Đảm bảo toàn bộ `212` túi quà đều có trong Shop Vàng (`st = 0`), giữ nguyên toàn bộ `2,539` túi `ID > 1474`, và xuất lại file Excel khớp DB.

## 2. Quyết định đã chốt khi đối chiếu
1. **Phạm vi đồng bộ:** Chỉ ghi đè `data.data_tbl_item_award` cho `212` túi trong Sheet 1 (`ID <= 1474`), xóa 4 vật phẩm không có trong Excel (`783` *Trứng Gà*, `1302` *Chocolate*, `1315` *Hộp Chocolate*, `1404` *Thẻ Ma Rương*), **giữ nguyên** toàn bộ `2,539` túi `ID > 1474` (`52,588` dòng).
2. **Dòng `1462` (`1200 Túi Nói Chuyện Vui Vẻ`):** Giữ `award_id = 719` (*Loa*).
3. **Dòng `3380` (`1453 Huy Chương Thiếu Tướng`):** Dùng số lượng `1000` và cộng tất cả `Chiến tích` vào `CurrencyBattlePoint` (`type = 35, award_id = 1`).
4. **Dòng `848` (`959 Huy Chương Tân Thủ Vô Địch`):** Map sang danh hiệu `15` (*Vô Địch Tân Vương*).
5. **Nhóm `792` (*Đặc Cấp*) & `793` (*Chuyên Gia*):** Giữ nguyên `2006..2011`; ánh xạ huy chương hồn `1088..1103` (`Cấp 1/2/3`) sang danh hiệu `19..30`.

## 3. Giải pháp đã áp dụng
1. **Công cụ kiểm tra chéo & sinh seed (`scripts/sync_excel_gift_boxes/`):**
   - `xlsx_reader.go`, `audit.go`, `sync.go`, `main.go` → `bin/sync_excel_gift_boxes.exe` (`-mode audit` và `-mode sync`).
   - Sinh `supabase/seeds/zz_excel_gift_boxes_override.sql` (`3,731` dòng thưởng cho `212` túi `ID <= 1474`, `1` cập nhật thời hạn `t`, mỗi rương `1429..1434` bung `58` trang bị `is_test = -1, quality = 16`) và nạp vào `supabase-db`.
2. **Tiền tệ khóa & Lọc thưởng theo tộc trong Go:**
   - `internal/domain/character/currency_keys.go`: thêm `BasicCurrencyMoneyBind = 3` (`moneyBind`) và `BasicCurrencyGoldBind = 4` (`goldBind`) vào `basicCurrencyDescriptors`, `GetBasicCurrencyTotal`, `AddBasicCurrency`.
   - `internal/application/item/effect_award.go`: bổ sung `filterAwardsByClass` lọc theo `payload.class_id` trước khi gọi `awardPicker.Pick`.
3. **Shop Vàng & Xuất lại Excel:**
   - `scripts/gen_test_gold_shop/main.go`: thêm cờ `-include` để ép đưa toàn bộ `212` túi (kể cả `type = 508`) vào `supabase/seeds/zz_test_gold_shop.sql` (`4,893` slot, `0` túi thiếu).
   - `scripts/export_items_excel/main.go`: hỗ trợ `moneyBind`/`goldBind`/`btPnt`, chất lượng `a.quality`, `Nhận theo tộc tương ứng (100%)`, đọc DSN từ `docker/.env` và dùng `int64` cho cột thời gian/số lượng lớn; xuất lại `docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx` (`56,319` dòng thưởng + `6,568` vật phẩm).

## 4. Kiểm tra (Verification)
- `go build -o bin/gameserver.exe ./cmd/gameserver` và `go vet ./...` (`GOARCH=amd64`): exit `0`.
- `go test -count=1 ./internal/domain/character/... ./internal/application/item/... ./internal/presentation/rtmp/handlers/item/...`: **3/3 packages PASS**, bao gồm `TestBasicCurrency_BoundMoneyAndGold`, `TestExcelGiftBoxes_BoundCurrency_BattlePoint_Titles_ClassFilter_Grades`, và `TestExcelGiftBoxes_All212SeededBoxesOpenCleanly` (kiểm tra mở toàn bộ `212/212` túi).
- SQL trên `supabase-db`: `item_id <= 1474` có `3,731` dòng / `212` túi (`0` dòng cho `783, 1302, 1315, 1404`); `item_id > 1474` giữ nguyên `52,588` dòng / `2,539` túi; `missing_from_gold_shop = 0`.
- Container `mcgame-server` đã rebuild và khởi động sạch (`tables: 92`, `total_records: 180467`, `itemAwards: 56319`, RTMP `0.0.0.0:1935`).
