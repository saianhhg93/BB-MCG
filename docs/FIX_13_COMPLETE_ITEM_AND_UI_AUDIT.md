# FIX_13 — Rà Soát Toàn Diện Vật Phẩm, Túi Quà, Ma Tâm, Danh Hiệu, Mật Đạo, UI Hồn Khí/Hồi Phục & Xuất Excel Đối Soát

- **Ngày thực hiện:** 2026-12-16
- **Phạm vi:** `internal/application/{dress,item,monsterheart}/`, `internal/gamedata/`, `internal/presentation/rtmp/handlers/{activity,item}/`, `cmd/gameserver/main.go`, `scripts/{gen_gift_box_awards,export_items_excel}/`, `supabase/seeds/{zz_vi_shop_item_fixes,zz_gift_box_loot_accurate}.sql`, `docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx`

---

## 1. Hiện tượng / Vấn đề

1. **Vật phẩm còn sót tiếng Trung/mojibake & túi thời trang/cánh/huy chương chưa chuẩn:**
   - Toàn bảng `data.data_tbl_item_template` (`6,568` bản ghi) vẫn còn `9` bản ghi tiếng Trung/mojibake/`fortest` (`1320`, `1841`, `1842`, `2090`, `2091`, `2248`, `2249`, `4050`, `5991`).
   - *Túi Quà Thời Trang Vô Ưu* (`4601`) mở nhầm sang `Thời Trang Black Rock Shooter (1 Ngày)` thay vì *Thời Trang Quản Gia* / *Cô Bé Quàng Khăn Đỏ*; các gói *Thời Trang 1 Ngày* (`5324`, `5334`) báo `cannot use item`; *Huy Chương "Thời Trang Siêu Cool"* (`5349`) chưa cấp danh hiệu thực tế.
2. **Vật phẩm đặc biệt báo `cannot use item`:**
   - `Ma Tâm (...)` (ví dụ `5649 Ma Tâm (Khoáng Thạch Tử Tức)`), `Mảnh Dũng Khí Chiến Hồn` (`5353`), `Mảnh vỡ Festival` (`6918..6929`), và `Sách Dịch Chuyển Mật Đạo` (`128`, `2137`) chưa được nối với service tương ứng (`monsterheart`, `warSprite`, `onSystemSay`, `performTransport`).
3. **2 lỗi UI Client nghiêm trọng:**
   - Mở Hồn Khí (`DecoratePanel`) báo `TypeError #1034: cannot convert Object to Array at DecoratePanel/onUpdateSuitProp()`.
   - Mở bảng *Phần thưởng Hồi phục* (`FindBackPanel`) báo `[Connection] method not found` cho `getFindBackData` và các hàm `findBack*`.
4. **Nhu cầu đối soát toàn bộ vật phẩm & túi quà ra Excel (`.xlsx`).**

---

## 2. Nguyên nhân gốc rễ

1. `scripts/gen_gift_box_awards/main.go` chưa tách riêng nhóm thời trang (`type = 1100` trong `data_tbl_equipt_template`), huy chương danh hiệu (`type = 33` trong `data_tbl_title`), và mảnh dũng khí (`type = 35, award_id = 229`).
2. `internal/application/item/` chưa có handler cho `Ma Tâm` (`MonsterHeartGranter`), `Mảnh vỡ Festival`, `Mảnh Dũng Khí`, `Huy Chương Danh Hiệu`, `Thời Trang 1 Ngày`, và `scrollEffectHandler` chưa trả `TeleportMapID` cho sách dịch chuyển Mật Đạo. Ngoài ra `petBagHandler` từng chặn `Mảnh vỡ Festival` vì tên chứa chữ `"thần thú"`.
3. `internal/application/dress/deco_suit.go` trả `SuitProp`, `ActArr` và `LinkProp` dưới dạng `map[string]interface{}` (AMF0 Object) thay vì `[]interface{}` (AMF0 Array) như `DecoratePanel.as` yêu cầu.
4. `internal/presentation/rtmp/handlers/activity/` chưa đăng ký `getFindBackData`, `findBackXiuXing`, `findBackXueYuan`, `findBackChongWu`, `findBackPanJun`, `findBackFeiMo`, `findBackXuanShangFree`, `findBackXuanShangByBanner`.

---

## 3. Giải pháp đã áp dụng

1. **Việt hóa 100% `data.data_tbl_item_template`:**
   - Cập nhật và nạp `supabase/seeds/zz_vi_shop_item_fixes.sql` (`cjk_items = 0`, `other_foreign = 0` trên toàn bộ `6,568` bản ghi).
2. **Nâng cấp `scripts/gen_gift_box_awards/main.go` & `supabase/seeds/zz_gift_box_loot_accurate.sql`:**
   - Hỗ trợ `titles.tsv` (`data_tbl_title`) và `parseFashionBox` (`type = 1100`), `parseTitleMedalBox` (`award_type = 33`), `5353` (`award_type = 35, award_id = 229, count = 50`), chuẩn hóa nhóm `Túi Phi Hành` (`type IN (1401..1404)`), `Túi Nguyên Liệu` (`type IN (600..612)`), `Túi Cánh`.
   - `4601` chỉ trả `1969` (*Thời Trang Quản Gia*) hoặc `1970` (*Cô Bé Quàng Khăn Đỏ*); `5324` trả `2059`; `5334` trả `2069`; `5231` trả `2029`; `5349` cấp danh hiệu `362` (*Thời Trang Siêu Cool*).
3. **Xử lý runtime các vật phẩm đặc biệt (`effect_special_items.go`, `effect_scroll.go`, `effect_quest_item.go`, `handlers/item/use.go`):**
   - `monsterheart.Service.AddToBag` + `AddHeartToBag` được wire vào `appitem.Service` tại `cmd/gameserver/main.go`, gửi callback `updateMonsterHeartPanel`.
   - `tryApplySpecialItem` (chạy trước `petBagHandler`) xử lý `Mảnh vỡ Festival` (`onSystemSay` thân thiện, không trừ vật phẩm), `Ma Tâm (...)`, `Mảnh Dũng Khí` (`CurrencyWarSprite = 229`), `Huy Chương Danh Hiệu` (`GrantTitle`), và `Thời Trang 1 Ngày`.
   - `scrollEffectHandler` trả `TeleportMapID = 140106` (*Mật Đạo 1*) cho `128`, `2137` và `use.go` gọi `performTransport`.
4. **Sửa UI `DecoratePanel/onUpdateSuitProp` (#1034) & `FindBackPanel`:**
   - Đổi `SuitProp`, `ActArr`, `LinkProp` trong `internal/application/dress/deco_suit.go` sang `[]interface{}` (AMF0 Array).
   - Tạo `internal/presentation/rtmp/handlers/activity/findback.go` và đăng ký đủ 8 RPC `FindBackPanel` vào `handler.go`.
5. **Xuất Excel đối soát toàn diện (`scripts/export_items_excel/main.go` -> `bin\export_items_excel.exe`):**
   - Xuất `docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx` (`586,951` bytes) gồm 2 Sheet có định dạng header, freeze pane, autoFilter:
     - `Tui_Qua_Va_Phan_Thuong` (`4,229` dòng liên kết `data_tbl_item_award` + item/equipt/title/currency).
     - `Danh_Sach_Vat_Pham_Server` (`6,568` dòng toàn bộ vật phẩm + giá Shop Vàng + cơ chế xử lý).

---

## 4. Cách kiểm tra (Verification)

1. **Build & Vet & Unit Tests (`$env:GOARCH = "amd64"`):**
   - `go build -o bin\gameserver.exe ./cmd/gameserver` và `go build -o bin\export_items_excel.exe ./scripts/export_items_excel`: **PASS**.
   - `go vet ./...`: **PASS**.
   - `go test -count=1 ./internal/application/item/... ./internal/application/dress/... ./internal/application/monsterheart/... ./internal/presentation/rtmp/handlers/item/... ./internal/presentation/rtmp/handlers/dress/... ./internal/presentation/rtmp/handlers/activity/... ./internal/gamedata/...`: **7/7 packages PASS**.
2. **Kiểm tra DB & Container:**
   - `total_items = 6,568`, `cjk_items = 0`, `other_foreign = 0`.
   - `4601`, `5231`, `5324`, `5334`, `5349`, `5353` đã xác minh đúng 100% trong `data.data_tbl_item_award`.
   - `mcgame-server` rebuild & khởi động sạch.
