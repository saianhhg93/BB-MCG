# FIX_07 — Sửa 4 Lỗi In-Game Phát Hiện Khi Test

## 1. Hiện tượng / Vấn đề

Khi đăng nhập vào game kiểm thử thực tế sau `FIX_06`, phát hiện 4 lỗi sau:
1. **Mã bảo vệ mở khóa Vàng mặc định `123456` không hoạt động:** Flash client hiển thị thông báo *"Mã bảo vệ (Mặc định: 123456)"* nhưng khi nhập `123456` thì server từ chối (`UnlockMoney: secondary password verification failed`) vì tài khoản mới tạo qua `/api/register` có `secondary_password = ''`.
2. **Lỗi mở Túi quà Pet siêu cấp (ID `6050`):** Khi dùng `Túi Quà Pet Siêu Cấp`, server trả về `Internal error: no creature choices found in gift box description`.
3. **Lỗi `[Connection] method not found` trong Sự kiện Kinh Hỷ & Phúc lợi tháng:** Log `mcgame-server` ghi nhận `getJXHDAward` (96 lần) và `getMonthlyWelfare` (2 lần) chưa có handler, đồng thời `data_tbl_activity` bật toàn bộ `84/84` hoạt động kể cả các sự kiện chưa có backend.
4. **Lỗi `RangeError: Index '0' specified is out of bounds` tại `GameIntroPanel/initDefaultViews()`:** Khi `FIX_06` ẩn toàn bộ slot cũ (`id < 2000000`) sang `st = 5`, `GameData.d[TBL_SHOP_SLOT]` mất các slot `sid = 67` khớp `xmlPet`, làm `petItemList` rỗng và `petItemList.getItemAt(0)` ném lỗi `RangeError`.

## 2. Nguyên nhân gốc rễ

1. **Lỗi 1:** `NewAccount` (`internal/domain/auth/account.go`), `/api/register` và `/api/accounts` đều để trống `secondary_password`, trong khi Phase 3 đã gỡ fallback toàn cục `DefaultSecondaryPasswordMD5` trong `CheckSecondaryPassword` (đúng nguyên tắc bảo mật).
2. **Lỗi 2:** `effect_gift_box.go` chỉ tìm tên từng pet cụ thể trong `description`, nên các túi quà mô tả tổng quát bằng tiếng Việt như ID `6050` (`"Chứa 12 pet lam (tự chọn 1 loại) và 1 Nội Đơn Tinh Linh"`) hoặc túi quà chọn vật phẩm (`TableType = 29`) không khớp được lựa chọn nào.
3. **Lỗi 3:** `JXHD.as` gọi `getJXHDAward(activityKey)` và `MonthWelfarePanel` gọi `getMonthlyWelfare`, cả hai chưa được đăng ký trong `handlers/activity/`; đồng thời Phase 2 import toàn bộ `84` dòng `data_tbl_activity` với `enable = true`.
4. **Lỗi 4:** `GameIntroPanel.initPets()` duyệt mảng tĩnh `GameData.d[TBL_SHOP_SLOT]` (không qua `gameDataIndex`) kiểm tra `st != 5 && sid == 67`; khi toàn bộ slot gốc trong SWF bị set `st = 5`, `petItemList` trở nên rỗng.

## 3. Giải pháp đã áp dụng

### 3.1. Gán mật khẩu cấp 2 khởi tạo `md5("123456")` cho tài khoản mới (giữ nguyên F4 bảo mật)
- `internal/domain/auth/account.go`: thêm hằng `InitialSecondaryPasswordMD5 = "e10adc3949ba59abbe56e057f20f883e"` và khởi tạo trong `NewAccount`; **giữ nguyên** `CheckSecondaryPassword` từ chối chuỗi rỗng.
- `internal/domain/auth/account_test.go`: cập nhật `TestNewAccount_StartsWithInitialSecondaryPassword`.
- `dashboard/src/app/api/register/route.ts` & `dashboard/src/app/api/accounts/route.ts`: gán `secondary_password = md5("123456")` khi tạo tài khoản mới.
- Cập nhật DB local: `UPDATE public.accounts SET secondary_password = md5('123456') WHERE coalesce(secondary_password, '') = '';`.

### 3.2. Nâng cấp parser Túi quà chọn Pet / Vật phẩm
- `internal/gamedata/cache.go` & `manager.go`: bổ sung `GetAllItems()`.
- `internal/application/item/effect_gift_box.go`:
  - Khớp tên pet qua `creatureSummonAliases(...)` (sắp xếp theo `ID`, loại trùng).
  - Nếu chưa khớp creature cụ thể, kiểm tra khớp tên vật phẩm (`TableType: 29`) qua `GetAllItems()`.
  - Với túi quà pet mô tả tổng quát theo phẩm chất (như ID `6050` `"12 pet lam"`), tự động chọn `12` pet kinh điển theo thứ tự ưu tiên `preferredPetGiftBoxCIDs` với phẩm chất chuẩn (`parsePetTierQuality`: cam `25`, tím `19`, lam `15`, lục `12`).
  - Trả về `pkgerrors.ErrCannotUseItem` nếu vẫn không có lựa chọn hợp lệ (thay vì lỗi `Internal error`).
- `internal/application/item/effect_gift_box_test.go`: 4 unit test bao phủ ID `6050`, túi pet nêu tên tiếng Việt, túi chọn vật phẩm và case không hợp lệ.

### 3.3. Bổ sung `getJXHDAward`, `getMonthlyWelfare` & chuẩn hóa `data_tbl_activity`
- `internal/presentation/rtmp/handlers/activity/handler.go` & `panel.go`: đăng ký `getJXHDAward` trả về `[]interface{}{activityKey, []interface{}{}}` + callback `onGetJXHDAward`.
- `internal/presentation/rtmp/handlers/activity/backlog_panels.go`: đăng ký `getMonthlyWelfare` trả payload chuẩn và callback `onGetMonthlyWelfare`.
- `supabase/seeds/zz_activity_enable_defaults.sql`: tắt `enable = false` cho `37` hoạt động chưa có backend (giữ nguyên tên Tiếng Việt và `47` hoạt động đã hỗ trợ).

### 3.4. Giữ lại slot gốc đang hoạt động cho `GameIntroPanel.initPets()`
- `scripts/gen_test_gold_shop/main.go`: thêm cờ `-existing` giữ lại mỗi item tối đa `1` slot gốc (`id < 2000000`, `210` slot, bao gồm `15` pet trong `GameIntroPanel.xmlPet` tại `sid = 67`), cập nhật giá về `gold = 1, gt = 1, amount = -1, st = 0`; chỉ ẩn các slot trùng/không hợp lệ (`159` slot) và sinh `5,257` slot mới (`id >= 2000001`).
- `internal/presentation/rtmp/handlers/shop/config.go` & `config_test.go`: `buildSystemShopConfigEntries` gửi đồng bộ cả các slot gốc đang bật (`st = 0`, `gold = 1`, `gt = 1`) lẫn slot ẩn (`st = 5`) và slot test mới (`id >= 2000000`).

## 4. Cách kiểm tra (Verification)

1. **Go Build, Vet & Tests (`GOARCH=amd64`):**
   - `go build -o bin\gameserver.exe ./cmd/gameserver`: Exit `0`.
   - `go vet ./...`: Exit `0`.
   - `go test -count=1 ./internal/domain/auth/... ./internal/application/item/... ./internal/presentation/rtmp/handlers/shop/... ./internal/presentation/rtmp/handlers/activity/...`: 4/4 package **PASS**.
2. **PostgreSQL Audit (`supabase-db`):**
   - `empty_sec_pass = 0` (`3/3` tài khoản có `secondary_password = md5('123456')`).
   - `data.data_tbl_activity`: `47` enabled (`t`), `37` disabled (`f`).
   - `active_xmlpet_slots = 15` (giữ nguyên `sid = 67, st = 0` cho `GameIntroPanel.initPets()`).
   - `active_distinct_items = 5,467`, `total_active_slots = 5,467` (0 trùng lặp), `quest_leaks = 0`.
3. **Containers:** Rebuild & khởi động lại `mcgame-server` và `mcgame-dashboard`, kiểm tra logs khởi động sạch lỗi.
