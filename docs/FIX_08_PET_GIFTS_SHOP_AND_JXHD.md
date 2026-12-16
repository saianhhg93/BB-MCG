# FIX_08 — Sửa Callback `onGetJXHDAward`, Hiển Thị `MultiItemPanel` Túi Quà Pet & Sắp Xếp Lại Shop Vàng

## 1. Hiện tượng / Vấn đề

Khi kiểm thử in-game sau `FIX_07`, phát sinh 3 vấn đề:
1. **Lỗi Flash `ReferenceError #1069: Property onGetJXHDAward not found on com.qeedoo.game.system.CallBack`:** Khi mở bảng *Sự kiện Kinh Hỷ*, server gửi callback `onGetJXHDAward` nhưng class `CallBack` trong SWF không có method này.
2. **Mở `Túi Quà Pet Siêu Cấp` (ID `6050`) bị trống (`0 / 0`):** Bảng chọn quà `MultiItemPanel` bật lên nhưng toàn bộ ô chọn đều trống.
3. **Sắp xếp lại Shop Vàng đúng 8 Tab & loại trùng Shop thường:** Cần loại bỏ các vật phẩm đang bán ở shop NPC (`data_tbl_shop_slot`) và shop đổi điểm (`data_tbl_credit`), đồng thời phân loại lại chính xác từng món (đưa toàn bộ túi quà pet vào tab Pet `67`, phù văn vào Bảo Thạch `36`, cánh/thú cưỡi vào Vật Phẩm Bay `89`, giữ nguyên `15` slot `xmlPet` gốc).

## 2. Nguyên nhân gốc rễ

1. **Lỗi 1 (`onGetJXHDAward`):** `JXHD.as:1121` gọi `_core.remote.call("getJXHDAward", new Responder(onGetJXHDAward), _arg_1)` — nhận kết quả trực tiếp qua `Responder` của `NetConnection.call`, không phải callback server đẩy qua `CallBack.onGetJXHDAward`.
2. **Lỗi 2 (`MultiItemPanel` trống):** `DataManager.as:390` đánh chỉ mục túi đồ `_core.data.sList[_arg_1.id]` theo **`item.id`** (`usedItem.ID`). `MultiItemPanel.as:503` tra `var _local_3:Object = _core.data.sList[_arg_2];` và chỉ render `packItemList` khi `_local_3 != null`. Trong `internal/presentation/rtmp/handlers/item/use.go:157`, server lại truyền `slotSID` (`usedItem.CalculateSID()`, vd `2101`) thay vì `usedItem.ID`, làm `_core.data.sList[2101]` là `null` và toàn bộ danh sách pet bị bỏ qua.
3. **Lỗi 3 (Phân loại Shop Vàng):** Bản sinh seed trước đây chưa lọc trừ `696` vật phẩm đã bán ở shop NPC/credit, và một số nhóm item (phù văn pet `550`, cánh/lông vũ `1401–1404`, sách kỹ năng pet `506`, kỹ năng tinh linh `521`) bị xếp lệch tab.

## 3. Giải pháp đã áp dụng

### 3.1. Sửa `GetJXHDAward` không phát callback `onGetJXHDAward`
- `internal/presentation/rtmp/handlers/activity/panel.go`: xóa lời gọi `ctx.Connection.SendCallback("onGetJXHDAward", result)`, chỉ trả về trực tiếp `[]interface{}{activityKey, []interface{}{}}` cho `Responder`.
- `internal/presentation/rtmp/handlers/activity/jxhd_test.go`: thêm unit test `TestGetJXHDAward_ReturnsEmptyAwardListWithoutCallback` xác nhận không phát callback.

### 3.2. Sửa `itemMultitoSel` truyền `usedItem.ID` & xử lý tiêu hao stack trong `SelMultiItemByIdx`
- `internal/presentation/rtmp/handlers/item/use.go`:
  - Đổi `ctx.Connection.SendCallback("itemMultitoSel", data, slotSID)` thành `ctx.Connection.SendCallback("itemMultitoSel", data, usedItem.ID)`.
  - Trong `SelMultiItemByIdx`, sau `ConsumeItemByID`, kiểm tra nếu item còn `StackCount > 0` thì gửi `onAddCharactorSlot`, hết stack mới gửi `onDelCharactorSlot`.
- `internal/presentation/rtmp/handlers/item/use_pet_gift_test.go`: thêm test `TestItemHandler_UseItem_MultiPetGiftSendsItemIDInItemMultitoSel` kiểm tra cả luồng `UseItem` (ID `6050`) và `SelMultiItemByIdx`.

### 3.3. Sắp xếp lại 8 Tab Shop Vàng & loại trừ Shop thường (`scripts/gen_test_gold_shop/main.go`)
- Thêm cờ `-exclude` loại bỏ **`696`** vật phẩm trùng với shop NPC (`sid NOT IN (35,36,65,66,67,81,88,89)`) và shop điểm (`data_tbl_credit`), nhưng **bảo vệ** toàn bộ `19` pet `GameIntroPanel.xmlPet` và toàn bộ túi quà pet (`isPetGiftBox`).
- Phân loại chuẩn `4,771` vật phẩm hợp lệ (`96` slot gốc giữ lại + `4,675` slot mới, `gold = 1, gt = 1, amount = -1, st = 0`):

| `sid` | Tên Shop (`data_tbl_shop`) | Tab Flash UI | Số lượng vật phẩm |
|---|---|---|---:|
| `35` | Shop Quyển Trục | Sách | 399 |
| `36` | Shop Bảo Thạch | B.thạch | 599 |
| `65` | Shop Bảo Vật | Quý | 2,910 |
| `66` | Shop Nguyên Liệu | Ng.liệu | 159 |
| `67` | Shop Pet | Pet | 267 |
| `81` | Shop Sách Kỹ Năng | Skill | 146 |
| `88` | Shop Thời Trang | Thời trang | 111 |
| `89` | Shop Phi Hành | Vật phẩm bay | 180 |
| **Tổng** | **8 Tab Shop Vàng** | | **4,771** |

## 4. Cách kiểm tra (Verification)

1. **Go Build, Vet & Tests (`GOARCH=amd64`):**
   - `go build -o bin\gameserver.exe ./cmd/gameserver`: Exit `0`.
   - `go vet ./...`: Exit `0`.
   - `go test -count=1 ./internal/presentation/rtmp/handlers/activity/... ./internal/application/item/... ./internal/presentation/rtmp/handlers/item/... ./internal/presentation/rtmp/handlers/shop/...`: 4/4 package **PASS**.
2. **PostgreSQL Audit (`supabase-db`):**
   - `distinct_items = 4,771`, `total_active_slots = 4,771` (`0` trùng lặp), `quest_or_test_leaks = 0`.
   - `active_xmlpet_slots = 15` (`id < 2000000, sid = 67, st = 0`).
   - Túi Quà Pet Siêu Cấp (`item_id = 6050`): `sid = 67, gold = 1, gt = 1, amount = -1, st = 0`.
3. **Container `mcgame-server`:** Đã rebuild & khởi động lại sạch lỗi.
