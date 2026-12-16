# FIX_06 — Chế độ Test Sandbox (1 Tỷ Vàng & Shop Vàng Full Item)

## 1. Hiện tượng / Vấn đề

Để phục vụ việc kiểm thử toàn diện tính năng in-game trên server local (`D:\MCG`), cần thiết lập gói tùy chỉnh **Test Sandbox** với 2 yêu cầu chính nhưng vẫn đảm bảo khả năng hoàn nguyên sạch sẽ trước khi đưa lên Online:
1. Mỗi nhân vật mới tạo được cấp sẵn **`1,000,000,000` Vàng (`gold`)** (1 tỷ Vàng không khóa) để mua sắm và nâng cấp không giới hạn.
2. Toàn bộ vật phẩm hợp lệ trong `data.data_tbl_item_template` (loại trừ vật phẩm nhiệm vụ `type = 508`, item test `is_test = 1` và item rỗng tên) được đưa vào **8 tab Shop Vàng chính thức** (`SystemShopPanel`) với giá `1` Vàng/món, không giới hạn số lượng mua (`amount = -1`), đồng thời không làm ảnh hưởng các shop NPC nhiệm vụ.

## 2. Nguyên nhân gốc rễ

1. **Khởi tạo Vàng nhân vật mới:** `NewCharacter(...)` trong `internal/domain/character/character.go` khởi tạo `Gold: 0` (kiểu `int64`, cột DB `player.character_wallet.gold` là `bigint`).
2. **Hiển thị danh mục Shop Vàng trên Flash Client:**
   - Flash client (`docs/client/view/view/compDragable/SystemShopPanel.as`) ánh xạ 8 tab Shop Vàng qua tên trong `TBL_SHOP`: `35` (Quyển Trục / `Sách`), `36` (Bảo Thạch / `B.thạch`), `65` (Bảo Vật / `Quý`), `66` (Nguyên Liệu / `Ng.liệu`), `67` (Pet / `Pet`), `81` (Sách Kỹ Năng / `Skill`), `88` (Thời Trang / `Thời trang`), `89` (Phi Hành / `Vật phẩm bay`).
   - Dữ liệu tĩnh trong SWF chỉ chứa ~369 slot cũ; khi login Flash client gọi RPC `getShopConfig` và xử lý `onGetShopConfig` qua `CallBackGlobal.parseAndSetShopSlot` để cập nhật động `gameDataIndex[TBL_SHOP_SLOT][sid]` và `gameDataIndex2[TBL_SHOP_SLOT][st]`. Trước đây `GetShopConfig` trong Go chỉ trả về mảng rỗng `[]interface{}{}`.
   - Ngoài ra, `NewCharacter` đặt `SelectedGoldType = 3` (`GoldBind`), nên các slot test cần `gt = 1` để `BuySystemItem` trừ trực tiếp vào `char.Gold` (1 tỷ Vàng không khóa) mà không cần người chơi đổi radio button.

## 3. Giải pháp đã áp dụng

### 3.1. Cơ chế Backup & Rollback an toàn (`backups/pre_test_sandbox/`)
- Thêm `backups/` vào `.gitignore` và `backups/go.mod` để tách khỏi `go vet ./...` của repo chính.
- Sao lưu nguyên trạng 8 file code/seed bị tác động + dump trực tiếp `data.data_tbl_shop` & `data.data_tbl_shop_slot` (`pre_test_shop_tables.sql`) kèm `backups/pre_test_sandbox/MANIFEST.txt` (SHA-256).
- Tạo script hoàn nguyên tự động `scripts/rollback_test_mode.ps1` (hỗ trợ cả chế độ khôi phục từ `backups/pre_test_sandbox/` và `-UseGitRevert`, tự động nạp lại `pre_test_shop_tables.sql` và rebuild `mcgame-server`).

### 3.2. Cấp 1,000,000,000 Vàng cho nhân vật mới
- Cập nhật `internal/domain/character/character.go` (`NewCharacter`): `Gold: 1_000_000_000` (`int64`, khớp `bigint` của `player.character_wallet.gold` và `player.create_character_full`).
- Thêm unit test `TestNewCharacter_DefaultGoldIsOneBillion` trong `internal/domain/character/character_dto_test.go`.

### 3.3. Đưa 5,467 vật phẩm (0 đồ nhiệm vụ) vào 8 Tab Shop Vàng & đồng bộ `GetShopConfig`
- Tạo công cụ `scripts/gen_test_gold_shop/main.go` (build thành `bin/gen_test_gold_shop.exe`), lọc toàn bộ `data.data_tbl_item_template` với điều kiện `type <> 508 AND coalesce(is_test, -1) <> 1 AND name IS NOT NULL AND btrim(name) <> ''`.
- Xuất `supabase/seeds/zz_test_gold_shop.sql` (UTF-8 without BOM):
  - Ẩn các slot cũ của 8 shop hệ thống (`st = 5` với `id < 2000000`) và giữ nguyên toàn bộ shop NPC/sự kiện khác (`2,198` slots).
  - Chèn `5,467` slot test (`id` từ `2000001` đến `2005467`, `type = 29`, `gold = 1`, `money = 0`, `point = 0`, `gt = 1`, `amount = -1`, `st = 0`) vào 8 tab:

| `sid` | Tên Shop (`data_tbl_shop`) | Tab Flash UI | Số lượng vật phẩm |
|---|---|---|---:|
| `35` | Shop Quyển Trục | Sách | 349 |
| `36` | Shop Bảo Thạch | B.thạch | 227 |
| `65` | Shop Bảo Vật | Quý | 2,927 |
| `66` | Shop Nguyên Liệu | Ng.liệu | 116 |
| `67` | Shop Pet | Pet | 889 |
| `81` | Shop Sách Kỹ Năng | Skill | 420 |
| `88` | Shop Thời Trang | Thời trang | 525 |
| `89` | Shop Phi Hành | Vật phẩm bay | 14 |
| **Tổng** | **8 Tab Shop Vàng** | | **5,467** |

- Nối `shopHandler.SetGameDataManager(gameDataManager)` trong `cmd/gameserver/main.go` và cập nhật `internal/presentation/rtmp/handlers/shop/handler.go` + `config.go` (`buildSystemShopConfigEntries`) để `GetShopConfig` gửi theo lô (`400` dòng/gói) các slot ẩn (`st=5`) và slot test (`id >= 2000000`) khi tồn tại dữ liệu test, kèm unit test `internal/presentation/rtmp/handlers/shop/config_test.go`.

## 4. Cách kiểm tra (Verification)

1. **Go Build, Vet & Unit Tests (`GOARCH=amd64`):**
   - `go build -o bin\gameserver.exe ./cmd/gameserver`: Exit `0`.
   - `go vet ./...`: Exit `0`.
   - `go test -count=1 ./internal/domain/character/... ./internal/application/character/... ./internal/application/shop/... ./internal/presentation/rtmp/handlers/shop/...`: 4/4 package PASS (`TestNewCharacter_DefaultGoldIsOneBillion`, `TestBuildSystemShopConfigEntries_*` PASS).
2. **Kiểm toán PostgreSQL (`supabase-db`):**
   - Tổng slot test `st = 0` trên 8 tab: `5,467` (khớp 100% `5,467` vật phẩm hợp lệ trong `data.data_tbl_item_template`).
   - Số vật phẩm nhiệm vụ (`type = 508`), item test (`is_test = 1`) hoặc rỗng tên lọt vào shop test: **`0`**.
   - Số slot shop NPC & shop khác giữ nguyên: **`2,198`**.
   - Kiểu cột `player.character_wallet.gold`: **`bigint`**.
3. **Container `mcgame-server`:**
   - Rebuild & khởi động lại `mcgame-server`, xác nhận log nạp bảng `TBL_SHOP` & `TBL_SHOP_SLOT` thành công, không có lỗi parse/validation.
4. **Cách hoàn nguyên (Rollback trước khi lên Online):**
   - Chạy `powershell -ExecutionPolicy Bypass -File D:\MCG\scripts\rollback_test_mode.ps1` (hoặc `.\scripts\rollback_test_mode.ps1 -UseGitRevert` nếu muốn revert bằng Git commit + khôi phục DB).
