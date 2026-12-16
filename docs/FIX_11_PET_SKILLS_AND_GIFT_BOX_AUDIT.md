# FIX_11 — Preload Pet/Skill Mới (`2331`), Full Vật Phẩm Pet (`sid=67`), Việt Hóa Shop & Rà Soát Toàn Bộ Túi Quà

- **Ngày thực hiện:** 2026-12-16
- **Phạm vi:** `internal/infrastructure/rtmp/`, `internal/domain/pet/`, `internal/application/item/`, `internal/presentation/rtmp/handlers/{auth,gamedata,item,pet}/`, `scripts/{gen_test_gold_shop,gen_gift_box_awards}/`, `supabase/seeds/`

---

## 1. Hiện tượng / Vấn đề

1. **Lỗi `TypeError #1009` tại `PetManagerPanel/drawSkillSlots()`, `CallBack.onUpdatePet` & mất hình ảnh/icon của Pet mới (`tid > 2330`, cụ thể `2331 Kim Lan Tinh Trạch`):**
   - Khi bấm vào pet `Kim Lan Tinh Trạch` (`tid = 2331`) trong `PetManagerPanel`, Flash Debug Projector văng `TypeError #1009` tại `PetManagerPanel/drawSkillSlots()`, khung hình ảnh pet trống và 2 skill (`7065`, `7074`) bị mất icon.
   - Khi gọi pet ra xuất chiến (`ChangePetState` -> `onUpdatePet`), client cũng văng `TypeError #1009` và Nginx ghi nhận 404 tại `/s/res/` đối với `18743ca1...`, `fa773ce8...`, `a61d2a7e...`, `083ad476...`.
2. **Thiếu vật liệu nâng cấp Pet & kỹ năng đặc biệt của Pet trong Tab Pet (`sid = 67`):**
   - Nhiều vật phẩm đặc thù của pet như `Vạn Linh Bội` (`6859`), `Cà Rốt Thần Kỳ` (`2793`), `Bá Thể Vô Song` (`5945`), `Tuệ Nguyên Đan` (`7325`), `Thuốc Tăng Trưởng Pet` (`961`, `962`, `1836`, `3339`), `Nội Đơn` (`406..408`, `3014`), `Linh Giáp Tinh Thạch` (`2809`), hộp sách kỹ năng pet (`3239`, `6831`) đang bị bộ lọc `-exclude` loại bỏ hoặc bị xếp nhầm sang tab `Quý` (`65`) / `Bảo Thạch` (`36`).
3. **Còn sót vật phẩm ngoại ngữ / lỗi encoding trong Shop Vàng:**
   - Có `55` bản ghi trong `data.data_tbl_item_template` đang bán ở Shop Vàng còn chứa chữ Trung, Nhật, Đức, Bồ Đào Nha hoặc mojibake (như `2109`, `2572`, `2573`, `3197–3199`, `3243`, `3302`, `3409`, `3411–3420`, `6279–6281`, `6483–6499`, `6758–6764`).
4. **Nhiều túi quà mô tả chung chung bị lỗi `ErrCannotUseItem` khi mở:**
   - Bảng `data.data_tbl_item_award` ban đầu trống (`0` bản ghi), nên hàng nghìn túi quà/rương báu/VIP không thuộc nhóm túi pet hoặc chọn 1 vật phẩm không thể mở được.

---

## 2. Nguyên nhân gốc rễ

1. **Giới hạn dữ liệu nhúng trong Flash SWF (`GameData.d` & `frontend/s/res/`):**
   - Flash SWF chỉ nhúng sẵn `TBL_CREATURE` tới ID `2330` và `TBL_SKILL` nhóm `7000..7099` tới ID `7056`. Các skill `7059..7080` & `72005` được thêm ở Phase 2 (`z_vietnamese_deep_sync.sql`), nên `PetManagerPanel.as:8026-8031` (`drawSkillSlots`) gọi `_core.data.getGameData(GamePredef.TBL_SKILL, skillID)` trả về `null` đồng bộ và crash `#1009` khi đọc `_local_4.kind` / `_local_4.level`.
   - Đồng thời, các `icon_code`/`res_code` mới của `2331`/`2332` (`3060100500011`, `2060100100061`) và `7065`/`7074` (`4140200100555`, `4140200100553`) cũng chưa có file SWF tương ứng trên `mcgame.beyonderluu.com`.
   - Ngoài ra, `InitViewPetMngP`, `ChangePetState`, `sendUpdatedPetCallbacks`, và đăng nhập (`sendLoginStateCallbacks`) chưa preload trước `TBL_CREATURE > 2330` qua `onSay` (`type: 12`) + `gdc(12, tid)`.
2. **Phân loại & loại trừ Shop Vàng (`scripts/gen_test_gold_shop/main.go`):**
   - Chưa đọc cột `use_type` và `info` nên `type = 550, use_type = 2` (23 kỹ năng/thức ăn đặc biệt của pet) không được bảo vệ khỏi `-exclude` và rơi vào `sid = 65`.
3. **Thiếu dữ liệu `data_tbl_item_award` & seed Việt hóa:**
   - Nhiều túi quà mô tả chung chung (ví dụ `192 Túi Quà Năm Mới`, `6483..6499 Gói Quà VIP...`) hoặc mô tả liệt kê item (`Mở nhận 20 Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp`) chưa có bản ghi trong `data.data_tbl_item_award` và chưa có fallback an toàn ở `questItemEffectHandler`.

---

## 3. Giải pháp đã áp dụng

1. **Preload Pet/Skill & Tương thích Tài nguyên SWF:**
   - Mở rộng `internal/infrastructure/rtmp/connection.go` & `internal/infrastructure/rtmp/connection_creature_cache.go`: thêm theo dõi cache `TBL_SKILL` (`IsEmbeddedSWFSkillID`, `HasLoadedSkillTemplate`, `MarkSkillTemplateLoaded`, `WaitForSkillTemplateLoaded`) và hàm `PreloadCreatureTemplates`.
   - Cập nhật `internal/presentation/rtmp/handlers/gamedata/config.go` (`GetDataConfig`): gọi `MarkSkillTemplateLoaded(recordID)` khi `tableType == 52`.
   - Thêm preload `tid > 2330` tại `internal/presentation/rtmp/handlers/auth/login_callbacks.go` (`preloadLoginPets`), `internal/presentation/rtmp/handlers/pet/management.go` (`InitViewPetMngP`, `ChangePetState`), và `internal/presentation/rtmp/handlers/item/effect_pet_callbacks.go` (`sendUpdatedPetCallbacks`).
   - Thêm `SWFSafeSkillID` trong `internal/domain/pet/pet.go` (`ToDTO()`) ánh xạ các skill hậu-SWF (`7059..7080`, `72005`) sang các skill tương ứng đã nhúng trong SWF (`7044..7056`).
   - Tạo và nạp `supabase/seeds/zz_flash_asset_compat.sql`: ánh xạ `2331`/`2332` sang `icon_code = 3060100500010` / `res_code = 2060100100059`, `2060100100060` (đã có sẵn trong `frontend/s/res/`), cập nhật `icon_code` của `7059..7080` về `4140200100550`/`4140200100551`, và cập nhật `data_tbl_creature_skill` + `player.pet_skills` cho `2331` (`7065 -> 7050`, `7074 -> 7054`).
2. **Đưa đầy đủ vật liệu nâng cấp & kỹ năng đặc biệt Pet vào Tab Pet (`sid = 67`):**
   - Cập nhật `scripts/gen_test_gold_shop/main.go` + `scripts/gen_test_gold_shop/main_test.go`: thêm `isPetUpgradeOrSpecialSkillItem`, bảo vệ khỏi `excludeIDs`, định tuyến vào `sidPet = 67` (giữ nguyên các vật phẩm thú cưỡi ở `sid = 89` và 15 slot gốc `xmlPet`).
   - Tái sinh và nạp `supabase/seeds/zz_test_gold_shop.sql` (`4,860` slot, riêng `sid = 67` tăng lên `691` vật phẩm).
3. **Việt hóa nốt 55 vật phẩm Shop Vàng:**
   - Tạo và nạp `supabase/seeds/zz_vi_shop_item_fixes.sql` dịch hoàn chỉnh `name`, `info`, `description` cho toàn bộ 55 vật phẩm tiếng Trung/Nhật/Đức/Bồ Đào Nha/mojibake.
4. **Rà soát & Bơm phần thưởng cho 100% Túi Quà:**
   - Tạo `scripts/gen_gift_box_awards/main.go` (có chống khớp trùng chuỗi con bằng `remaining` buffer) sinh `supabase/seeds/zz_generic_gift_box_awards.sql` với `7,388` dòng trong `data.data_tbl_item_award` cho `2,651` túi quà (`263` túi parse trực tiếp từ mô tả + `2,388` túi mô tả chung chung theo chủ đề/phẩm chất), hoàn toàn không đè lên các túi pet (`giftBoxEffectHandler`/`petBagEffectHandler`).
   - Thêm `genericGiftBoxFallback` vào `internal/application/item/effect_quest_item.go` (vẫn giữ loại trừ túi thú cưỡi không có award để đảm bảo unit test `TestUseItem_NonPetWordDirectBagsAndMountExclusion`).

---

## 4. Cách kiểm tra (Verification)

1. **Build & Vet & Unit Tests (`$env:GOARCH = "amd64"`):**
   - `go build -o bin\gameserver.exe ./cmd/gameserver`: PASS.
   - `go vet ./...`: PASS (0 warnings/errors).
   - `go test -count=1 ./internal/infrastructure/rtmp/... ./internal/domain/pet/... ./internal/application/item/... ./internal/presentation/rtmp/handlers/item/... ./internal/presentation/rtmp/handlers/pet/... ./internal/presentation/rtmp/handlers/auth/... ./internal/presentation/rtmp/handlers/gamedata/... ./scripts/gen_test_gold_shop/...`: **8/8 packages PASS**.
2. **Kiểm tra Container & DB:**
   - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: khởi động sạch, nạp `92` bảng / `131,502` bản ghi, `itemAwards: 7388`, `items: 6568`, `skills: 4934`.
   - Kiểm tra SQL: `remaining_foreign_items = 0`; `6859, 2793, 5945, 7325, 961, 406, 2809, 3239, 6831, 6050` đều có mặt trong `sid = 67` (`691` món); `data_tbl_item_award` có `7,388` dòng cho `2,651` túi quà.
