# FIX_09: Sửa hiển thị danh sách Pet trong `MultiItemPanel`, Bổ sung Full Túi Quà Pet & Đưa toàn bộ Pet chưa có túi riêng vào ID `6050`

## 1. Hiện tượng / Vấn đề
Sau `FIX_08`, khi kiểm thử thực tế trong game:
1. Mở **Túi Quà Pet Siêu Cấp** (ID `6050`), bảng `MultiItemPanel` đã nhận được item túi quà ở `slotBag` nhưng **3 ô danh sách pet ở bảng dưới (`slotItem1..3`) vẫn trống trơn**; hoặc trên các túi chọn nhiều lần, chỉ số lựa chọn có nguy cơ bị lệch khi phần tử bị xóa.
2. Nhiều túi quà pet trong `data.data_tbl_item_template` không chứa chữ `"pet"` trong tên/mô tả (như `Túi Quà Lôi Lân Ảnh Tím` `7035`, `Túi Quà Bạch Hổ Cuồng Nộ` `6973/6974`, `Túi Quà Ma Mị` `3314`, `Túi Quà Thần Thú Mới` `6984`, `Túi Quà Thú Ảo Hóa Cam` `4786`, `Túi Quà Võ Sĩ Shiba` `6296/6297`...) nên chưa được đưa đầy đủ vào Tab Pet (`sid = 67`) của Shop Vàng hoặc gặp lỗi phân giải tên pet do biến thể chính tả/quái sự kiện trùng tên.
3. **Túi Quà Pet Siêu Cấp** (ID `6050`) chỉ hiển thị 12 pet mặc định thay vì gom **toàn bộ các pet hợp lệ chưa có túi quà riêng**.

## 2. Nguyên nhân gốc rễ
1. **Lỗi trống danh sách pet của ID `6050` (`effect_gift_box.go` & `use.go`):**
   - Trong `internal/application/item/effect_gift_box.go`, mô tả của `6050` là `"Chứa 12 pet lam (tự chọn 1 loại) và 1 Nội Đơn Tinh Linh"`. Khi quét tên creature không khớp tên cụ thể, hàm `Apply` rơi vào nhánh quét `GetAllItems()` **trước khi** kiểm tra `isPetBox`, nên khớp nhầm item `3014` (`Nội Đơn Tinh Linh`, `TableType = 29`) làm `len(choices) == 1` và bỏ qua nhánh chọn pet!
   - Trong `internal/presentation/rtmp/handlers/item/use.go`, `packItemList` được serialize dạng `map[string]interface{}` (thứ tự khóa ngẫu nhiên trong Go map khi encode AMF0) thay vì `[]interface{}` (AMF0 Strict Array giữ nguyên thứ tự `0, 1, 2...` khi `MultiItemPanel.as` duyệt và phân trang `<` `>`). Ngoài ra `SelMultiItemByIdx` cắt slice `pending.Choices` làm dịch index so với `delete itemList[selectedIdx]` của Flash client.
2. **Bỏ sót túi quà pet & lệch alias creature:**
   - `pet_bags.go` và `scripts/gen_test_gold_shop/main.go` lọc theo từ khóa `"pet"`/`"trứng"`, bỏ sót hàng loạt túi quà pet dùng tên trực tiếp của pet hoặc chữ `"thần thú"`.
   - Việc phân giải tên pet chưa ưu tiên pet playable (`show_able = 1` / `data_tbl_creature_handbook.relate_id` / `catchable > 0`) và thiếu các alias tiếng Việt thực tế (`Bàng Thạch Long` -> `Bàn Thạch Long` `1115`, `Bạch Hổ` -> `Bạch Hổ Cuồng Nộ` `2290`, `Huyền Minh Linh Võ` -> `Huyền Minh Linh Vũ` `2281`, `Chuột Jery` -> `Jery` `2273`, `Kim Ngưu` -> `Tân Niên Kim Ngưu` `367`, `Kim Dực Chu Linh` -> `Kim Tước` `2279`, `Bách Biến Chí Tôn` -> `Đại Thánh Chí Tôn` `2145`).

## 3. Giải pháp đã áp dụng
1. **Sửa `itemMultitoSel` & `SelMultiItemByIdx` (`internal/presentation/rtmp/handlers/item/`):**
   - [`handler.go`](file:///D:/MCG/internal/presentation/rtmp/handlers/item/handler.go): Thêm `ChoicesByIdx map[int]*appitem.GiftBoxChoice` vào `pendingGiftBox`.
   - [`use.go`](file:///D:/MCG/internal/presentation/rtmp/handlers/item/use.go): Đổi `packItemList` sang `[]interface{}` (giữ đúng thứ tự cho `MultiItemPanel` và phân trang `<` `>`); `SelMultiItemByIdx` tra cứu theo `ChoicesByIdx[idx]` và xóa đúng khóa đã nhận, giữ nguyên index các ô còn lại.
2. **Nâng cấp bộ phân giải túi quà pet & danh sách `6050` (`internal/application/item/`):**
   - Tạo [`pet_gift_catalog.go`](file:///D:/MCG/internal/application/item/pet_gift_catalog.go): Xây dựng `creatureCatalog` xếp hạng ưu tiên pet playable (`ShowAble == 1` -> `handbook.RelateID` -> `Catchable > 0`), loại trừ quái test/boss/event/tiến hóa, hỗ trợ bảng alias tiếng Việt, sửa lỗi boundary khoảng trắng khi khớp nhiều tên liên tiếp (`matchCreaturesInText`), và bổ sung `buildSuperPetChoices()` tự động lấy **toàn bộ pet playable chưa được bao phủ bởi bất kỳ túi quà pet riêng nào** đưa vào ID `6050` (sắp xếp theo tier -> `QLevel DESC` -> `ID ASC`).
   - Cập nhật [`effect_gift_box.go`](file:///D:/MCG/internal/application/item/effect_gift_box.go): Xử lý riêng `tpl.ID == 6050` bằng `buildSuperPetChoices()`, không rơi nhầm sang match item `Nội Đơn Tinh Linh`, đồng thời hỗ trợ đầy đủ túi chọn pet và túi chọn item (`3836`, `3962`, `7031`).
   - Cập nhật [`pet_bags.go`](file:///D:/MCG/internal/application/item/pet_bags.go): Hỗ trợ mở trực tiếp các túi quà pet không có chữ `"pet"` (loại trừ rõ túi thú cưỡi `6492`, cánh, thời trang, phù văn, sách kỹ năng) và truyền đúng phẩm chất từ mô tả qua `ContractPetsWithQuality`.
3. **Cập nhật Shop Vàng Tab Pet (`sid = 67`):**
   - Cập nhật [`scripts/gen_test_gold_shop/main.go`](file:///D:/MCG/scripts/gen_test_gold_shop/main.go) nhận thêm `-creatures` để nhận diện toàn bộ túi quà pet và bảo vệ khỏi danh sách loại trừ NPC/credit shop, giữ nguyên `16` legacy slots (`15` slot `xmlPet` của `GameIntroPanel`).
   - Xuất lại [`supabase/seeds/zz_test_gold_shop.sql`](file:///D:/MCG/supabase/seeds/zz_test_gold_shop.sql) và nạp vào PostgreSQL: tổng cộng **`4,690` slots** đang bật (`st = 0`), trong đó Tab Pet (`sid = 67`) tăng từ `267` lên **`337` items** (gồm đầy đủ `2019`, `2087`, `2088`, `2959–2964`, `3314`, `3691`, `3723`, `3731–3735`, `3751–3752`, `3847`, `4598–4599`, `4604–4607`, `4645–4661`, `4786`, `4817`, `6048–6050`, `6081`, `6296–6297`, `6797–6798`, `6860–6882`, `6973–6984`, `7028`, `7035–7036`, `7244`, `7299`, `7316–7317`), `0` đồ nhiệm vụ lọt vào shop.

## 4. Cách kiểm tra (Verification)
- Build & Lint (`GOARCH=amd64`):
  - `go build -o bin\gameserver.exe ./cmd/gameserver` — Exit 0.
  - `go vet ./...` — Exit 0.
- Unit Tests (`go test -count=1`):
  - `internal/application/item/...` — PASS (`TestGiftBoxEffectHandler_GenericPetBox6050`, `TestUseItem_NonPetWordDirectBagsAndMountExclusion`, v.v.).
  - `internal/presentation/rtmp/handlers/item/...` — PASS (`TestItemHandler_UseItem_MultiPetGiftSendsItemIDInItemMultitoSel`, `TestItemHandler_UseItem_ItemMultitoSelPackItemListIsOrderedArray`).
  - `internal/presentation/rtmp/handlers/shop/...` — PASS.
- PostgreSQL & Container:
  - Nạp `supabase/seeds/zz_test_gold_shop.sql` thành công (`4,690` active slots across 8 tabs; `337` items in `sid = 67`; `0` quest item leaks; `286` playable pets tracked).
  - `docker compose -f D:\MCG\docker\docker-compose.yml up -d --build mcgame-server` — container chạy sạch, nạp `92` bảng / `123,943` bản ghi không lỗi.
