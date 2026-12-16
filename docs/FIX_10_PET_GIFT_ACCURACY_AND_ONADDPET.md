# FIX_10: Sửa lỗi Túi Quà Pet (Khớp tên ưu tiên, Phẩm chất màu sắc, `onAddPet` #1009) & Lọc quái Map/Phụ bản khỏi ID `6050`

## 1. Hiện tượng / Vấn đề
1. **Sai phẩm chất (ra Pet Trắng) & giải thích cơ chế tên pet của các gói tặng pet trực tiếp:**
   - Khi mở *Gói Thần Thú Sinh Nhật* (`7028`, mô tả: *"Chứa 3 Bạch Hổ và 3 Kim Dực Chu Linh, phẩm chất xanh dương"*) và các gói tương tự (`7244`, `6882`, `4604`, `1813`...), toàn bộ pet nhận được có phẩm chất **Trắng** (`growRate = 0.8`) thay vì **Xanh dương / Tím / Cam**.
   - Đồng thời, logic tìm pet theo tên cần đảm bảo ưu tiên khớp chính xác 100% tên gốc trong `data_tbl_creature` trước khi dùng bảng alias. (Ghi chú dữ liệu gốc: trong 2,045 dòng `data_tbl_creature` của `data.xml` không có creature nào tên nguyên văn `"Bạch Hổ"` hay `"Kim Dực Chu Linh"`; 2 mẫu Tứ Thần Thú chính thức là `2290 Bạch Hổ Cuồng Nộ` và `2279 Kim Tước`).
2. **Lỗi `TypeError #1009` tại `CallBack.onAddPet` khi mở `Túi Kim Lan Tinh Trạch Tím` (`7316` / `7317`):**
   - Flash projector báo `Error #2095: NetConnection was unable to invoke callback onAddPet. error=TypeError: Error #1009: Cannot access a property or method of a null object reference`.
3. **Quái ngoài Map & quái Phụ bản lọt vào `Túi Quà Pet Siêu Cấp` (`6050`):**
   - `buildSuperPetChoices()` trước đó lấy cả quái bắt được ngoài map (`catchable > 0`) và quái có mặt trong `data_tbl_map_creature` / `data_tbl_npc_creature`.

## 2. Nguyên nhân gốc rễ
1. **Thiếu parser màu sắc ở `pet_bags.go` & chưa tách exact-match trước alias:**
   - `pet_bags.go` chỉ parse dạng số (`phẩm chất 1.5`), bỏ qua dạng chữ màu sắc (`phẩm chất xanh dương`, `màu cam`, `màu tím`, `màu lục`, `Lam`, `Cam`, `Tím`...) và `tpl.Color`, khiến `quality = 0` và `ContractPets` dùng mặc định `GrowBase = 0.80` (Trắng).
2. **`PetManagerPanel.onAddPet` crash với creature `tid > 2330` không có sẵn trong SWF (`2331 Kim Lan Tinh Trạch`):**
   - Qua đọc `docs/client/view/view/compDragable/PetManagerPanel.as:11424-11427`, `onAddPet` gọi `_core.data.getGameData(GamePredef.TBL_CREATURE, _arg_1.data.tid)` và truy cập ngay `_arg_1.creatureData.name`.
   - Bộ SWF `frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027` chỉ nhúng sẵn `GameData.d[TBL_CREATURE]` tới `id = 2330`. Creature `2331` (`Kim Lan Tinh Trạch`) được bổ sung từ XML `2026-12-14` (`z_vietnamese_deep_sync.sql`), nên khi `onAddPet` chạy, `getGameData(12, 2331)` chỉ kịp phát RPC `gdc(12, 2331)` bất đồng bộ và trả về `null` ngay lập tức -> dòng 11427 văng `TypeError #1009`.
3. **Lọc `6050`:** Chưa trừ `data.data_tbl_map_creature` (`282` cid) và `data.data_tbl_npc_creature` (`585` cid) và vẫn giữ quái `show_able = -1`.

## 3. Giải pháp đã áp dụng
1. **Ưu tiên khớp tên chính xác & Parser phẩm chất đầy đủ (`internal/application/item/`):**
   - [`pet_gift_catalog.go`](file:///D:/MCG/internal/application/item/pet_gift_catalog.go):
     - Tách `exactEntries` (khớp tên chuẩn hóa từ `data_tbl_creature.name`) chạy trước và chiếm span văn bản trước khi xét `aliasEntries` (`Bạch Hổ` -> `2290`, `Kim Dực Chu Linh` -> `2279`...), đồng thời hỗ trợ lấy trực tiếp `I1/I2/I3` nếu template có cấu hình ID creature.
     - Thêm `parseExactPetQuality(tpl)` nhận diện đầy đủ cả phẩm chất số (`1.63`, `1.9`, `2.5`...) lẫn từ khóa màu sắc (`cam` = `2.5`, `tím` = `1.9`, `xanh dương` / `xanh lam` / `lam` = `1.5`, `xanh` = `1.4`, `lục` = `1.3`) trong mô tả, tên item, và fallback `tpl.Color`.
   - [`pet_bags.go`](file:///D:/MCG/internal/application/item/pet_bags.go) & [`effect_gift_box.go`](file:///D:/MCG/internal/application/item/effect_gift_box.go): Áp dụng `parseExactPetQuality` và gọi `ContractPetsWithAwardQuality` / `ContractPetsWithQuality` để pet nhận đúng phẩm chất xanh dương / tím / cam thay vì trắng.
2. **Sửa triệt để `onAddPet` `#1009` cho pet ngoài SWF (`tid > 2330`):**
   - [`internal/domain/pet/pet.go`](file:///D:/MCG/internal/domain/pet/pet.go): Harden `normalizePetCreatureData` luôn trả map non-nil.
   - [`internal/infrastructure/rtmp/connection.go`](file:///D:/MCG/internal/infrastructure/rtmp/connection.go) & [`connection_creature_cache.go`](file:///D:/MCG/internal/infrastructure/rtmp/connection_creature_cache.go): Theo dõi các `TBL_CREATURE` ID đã nạp trên mỗi kết nối (`maxEmbeddedSWFCreatureID = 2330`).
   - [`internal/presentation/rtmp/handlers/gamedata/config.go`](file:///D:/MCG/internal/presentation/rtmp/handlers/gamedata/config.go): Gọi `MarkCreatureTemplateLoaded(recordID)` khi `gdc(12, recordID)` trả dữ liệu cho client.
   - [`internal/presentation/rtmp/handlers/item/use.go`](file:///D:/MCG/internal/presentation/rtmp/handlers/item/use.go): Thêm `sendOnAddPetSafe`: nếu `tid > 2330` chưa được cache ở Flash client, gửi trước `onSay` (`channelId: 1, type: 12, id: tid`) để nhánh null-safe `TextUtil.decodeChatMsg` tự động kích hoạt `gdc(12, tid)` mà không crash, chờ `WaitForCreatureTemplateLoaded` + `80ms` cho Flash `addNewData(12, data)` rồi mới gửi `onAddPet`.
3. **Lọc quái Map & Phụ bản khỏi ID `6050`:**
   - [`internal/gamedata/cache.go`](file:///D:/MCG/internal/gamedata/cache.go) & [`manager.go`](file:///D:/MCG/internal/gamedata/manager.go): Expose `GetAllMapCreatures()` và `GetAllNpcCreatures()`.
   - `buildSuperPetChoices()` trong [`pet_gift_catalog.go`](file:///D:/MCG/internal/application/item/pet_gift_catalog.go): Loại bỏ toàn bộ creature trong `TBL_MAP_CREATURE` và `TBL_NPC_CREATURE`, chỉ giữ pet đặc biệt `show_able == 1` chưa có túi riêng (`85` special `show_able = 1` non-map/non-npc pets trong DB trước khi trừ tập đã có túi riêng).

## 4. Cách kiểm tra (Verification)
- Build & Lint (`GOARCH=amd64`):
  - `go build -o bin\gameserver.exe ./cmd/gameserver` — Exit 0.
  - `go vet ./...` — Exit 0.
- Unit Tests (`go test -count=1`):
  - `internal/domain/pet/...` — PASS.
  - `internal/infrastructure/rtmp/...` — PASS.
  - `internal/application/item/...` — PASS (`TestUseItem_BirthdayPetBox7028_AppliesBlueQuality`, `TestUseItem_ExactCreatureNameBeatsAliasAndColorWords`, `TestGiftBoxEffectHandler_SuperBox6050ExcludesMapAndDungeonCreatures`, v.v.).
  - `internal/presentation/rtmp/handlers/item/...` — PASS (`TestPetDTO_AndCreatureCacheTrackerFor2331`).
  - `internal/presentation/rtmp/handlers/gamedata/...` — PASS.
- Container `mcgame-server`:
  - `docker compose -f D:\MCG\docker\docker-compose.yml up -d --build mcgame-server` — chạy sạch, nạp `92` bảng / `123,943` bản ghi, RTMP `1935` & Admin HTTP `8080` sẵn sàng.
