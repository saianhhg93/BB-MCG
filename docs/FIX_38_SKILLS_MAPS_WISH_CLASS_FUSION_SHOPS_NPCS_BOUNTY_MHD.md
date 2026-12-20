# FIX_38 — Sửa 11 Lỗi In-Game (Sách Kỹ Năng Nhân Vật, Map Lưu Hỏa, Cây Ước Nguyện, Bậc Nghề, Dung Hợp Pet, Shop Dũng Khí, NPC Đông Huyền, Tiền Tệ Shop Công Chúa Mùa Hạ, Treo Thưởng/Lệnh Kỳ, Nghiên Cứu Gia XX, Mê Huyễn Động) — Flash & H5

## 1. Hiện tượng

1. **Sách kỹ năng nhân vật (`type = 505`)**: mua và dùng `Sách Kỹ Năng - Trọng Kim Chi Hồn` (`153`) và `Sách Kỹ Năng - Thôi Miên Khúc` (`147`) hiện chat `"Đã học kỹ năng từ ..."` nhưng bảng Kỹ năng vẫn xám với nút `Học`.
2. **Map `Lưu Hỏa` (`id = 25`)**: chuyển sang map trên Flash Client báo `Error #2044 / Error #2035: URL Not Found`.
3. **NPC `Cây Ước Nguyện` (`387`)**: trên Flash Client click NPC chỉ mở `Túi ước nguyện`, chưa có tính năng ước nguyện.
4. **Thăng cấp bậc nghề nhân vật**: chat lặp `[Thông báo] Bạn đã phổ cập thành: Kiến Tập Nhạc Công` và `[Thông báo] Nhận 0 điểm kinh nghiệm`, không thăng được `Kiến Tập → Sơ Cấp → Trung Cấp → Cao Cấp → Chuyên Gia → Tông Sư`.
5. **Dung Hợp Pet**: 5 pet Xanh Dương xóa đủ 4 pet phụ nhưng ra 1 pet Xanh Dương `P.Chất +0` và không hiện thông báo thành công/thất bại trong khung chat.
6. **Shop `Dũng Khí` (`2318`, Đông Huyền Thành)**: không mở được shop.
7. **NPC `Túc Cầu Tiên Sinh` (`1727`) và `Ác Linh` (`2525`)** tại Đông Huyền Thành: click không phản hồi.
8. **Shop `Công Chúa Mùa Hạ` (`2543`, `shop_id = 114`)**: hiển thị tiền tệ `null:6888` (và các ô cuối trang có giá kép `+ Vàng`).
9. **NPC `Nhiệm Vụ Treo Thưởng` (`568`/`569`) & `Đông Huyền Lệnh Kỳ`**: chỉ giao nhiệm vụ màu Trắng; dùng lệnh kỳ màu không ra đúng phẩm chất.
10. **NPC `Nghiên Cứu Gia XX` (`377`, Đông Huyền Thành)**: Flash văng `Error #2095 / TypeError #1009` tại `npcFuncInit`.
11. **Phụ bản `Mê Huyễn Động`**: vào phụ bản trên Flash văng `Error #2095 / TypeError #1009` tại `onDelCharactorSlot`.

## 2. Nguyên nhân gốc rễ

1. **Sách kỹ năng nhân vật**: `internal/application/item/effect_skill_book.go` là stub không phụ thuộc `skillService`/`gameData`, không gọi `LearnSkill` lưu `character_skills` và không điền `result.GrantedSkillIDs` (nên `reward_callbacks.go` không gửi `onSkillUpdate` / `onMWeaponSkillUpdate`).
2. **Map `Lưu Hỏa` (`id = 25`, `res_code = 1015015000025`, `type = 2`)**: trên bản local đã xác minh đầy đủ `MAP_0_0.jpg` (`02cb5f7fa4c6525fb2a2f6e629f7df7b`), `MAP_HIT_NEW.swf` (`7a6b13c44d3fc7ebcf010de617ada947`), toàn bộ `8` SWF vật thể cảnh (`SITEM_*`), `6` SWF NPC và `NPC_FUNC_000009.jpg` đều trả `HTTP 200 OK` qua `mcgame-rtmp-edge`. Nguyên nhân `#2035` trên server online là thiếu gói asset/cache chưa đồng bộ hoặc file `bb-mcg-assets.zip` cũ; không chèn file rỗng hay bịa `res_code`.
3. **Cây Ước Nguyện (`387`) — Bằng chứng Khả năng B cho Flash / Khả năng A cho H5**:
   - Trong SWF Flash gốc (`CallBack.as:12324`), `showLottoPanel()` gọi trực tiếp `_core.view.changeVisible(ViewManager.PANEL_LOTTO_BAG)` (`792` = `Túi ước nguyện`), và `GamePredef.FORBID_OPEN_BY_LINK_EVENT_PANEL` khóa cứng `791` (`PANEL_LOTTO`). Không tồn tại callback Flash nào mở `791`.
   - Ngược lại, H5 (`index.0323f.js`) ánh xạ `showLottoPanel` tới `gp.lottoPanel().showPanel()` (đủ cả 5 tab).
4. **Thăng cấp bậc nghề & spam `onUPP`**:
   - `noisyUPPFields` (`view_properties.go`) và `exp_helper.go` quên loại bỏ `"cl"` khỏi `onUPP` thường → mỗi lần cập nhật chỉ số Flash/H5 lại in `"Bạn đã phổ cập thành: Kiến Tập ..."`.
   - `exp_helper.go` luôn gửi `"expSkill"` kể cả khi `expGained == 0` → in `"Nhận 0 điểm kinh nghiệm"`.
   - `application/quest/service.go` chỉ tăng `ClassRank` khi `questType == QuestTypeClass (3)` (nhiệm vụ sư môn lặp), trong khi **10 nhiệm vụ thăng bậc thật** trong `data_tbl_quest` đều có `type = 1` và ghi bậc ở `a_script_text`: `686..691` (`Sơ cấp nghề` → `1`), `677` (`Trung cấp nghề` → `2`), `2471` (`Cao cấp nghề` → `3`), `4045` (`Chuyên gia` → `4`), `5414` (`Tông sư` → `5`).
5. **Dung Hợp Pet**:
   - Dung hợp pet Xanh Dương (`color = 2`) có tỉ lệ thành công `50%` (`PET_JOIN_SUCCESS = [100, 80, 50, 30]`). Khi trượt, 4 pet phụ bị xóa và pet chính giữ nguyên (`growRate = 1.5`, `growRateAdd = 0` nên hiển thị `P.Chất +0` là đúng thiết kế).
   - Flash `PetFuncPanel.as:4638` chỉ hiện toast thoáng qua `sysMidNote` và server chưa đẩy `onBlueMsg` nên người chơi không rõ thắng hay thua.
6. **Shop `Dũng Khí` (`2318`, Đông Huyền Thành)**:
   - `2318` mở Credit Shop `2` (`PANEL_NPC_SHOP`, `27` món trong `data_tbl_credit` với `c_type1 = 34` `couragePoint`) qua callback `openShopById("2")`, nhưng `npc_click.go` chưa xử lý `2318`.
   - `application/shop/service.go` (`ExchangeItem`) đọc `c_type1` như vật phẩm trong túi thay vì trừ `char.CouragePoint` (`34`) / `char.WisdomCrystal` (`32`), và `handlers/shop/purchase.go` luôn đẩy `"cbM"` thay vì key tiền tệ thật.
7. **NPC `Túc Cầu Tiên Sinh` (`1727`) & `Ác Linh` (`2525`)**:
   - Cả 2 có `type = 1, shop_id = 0, onServiceText = ""` và chưa có case trong `npc_click.go` → click im lặng.
8. **Shop `Công Chúa Mùa Hạ` (`2543`, `shop_id = 114` — `Cửa Hàng Đậu Ma Lực`)**:
   - **Loại tiền tệ chính thức:** `p_type1 = 64` = **`Đậu Ma Lực`** (key DB/client: **`mcbeans`**, kiếm từ hoạt động **Ma Vương / MagicKing**). Các ô cuối trang (`44886..44893`) có thêm giá kép `p_type2 = 61` = **`Vàng`** (`gold`).
   - Lý do hiển thị `null:6888`: cả Flash (`Language.as:2923`) và H5 (`index.0323f.js`) đều bỏ trống `GAMEPREDEF_S[604]` trong khi `CURRENCY_TIP[64]` trỏ tới `GAMEPREDEF_S[604]`.
9. **NPC `Nhiệm Vụ Treo Thưởng` (`568`/`569`) & `Đông Huyền Lệnh Kỳ`**:
   - Toàn bộ `712` nhiệm vụ `type = 9` trong DB có `color = 0` tĩnh. `InitCB` gửi thẳng `q.Color` (`0`).
   - `RefreshCallBoard` ánh xạ sai `refreshType = 0` (`731` random) sang `1330` (Trắng) và lọc `q.Color != targetColor` làm các màu Lục/Lam/Tím/Cam trả rỗng `0` nhiệm vụ.
10. **NPC `Nghiên Cứu Gia XX` (`377`) `npcFuncInit` `#1009`**:
    - `npc_interaction.go` đặt mặc định `funcNpcType = 0` thay vì `-1` và đẩy cả các nhiệm vụ hậu-SWF (`id >= 50400`, như `50430..50435`, `50771..50772`) không có trong `TBL_QUEST` cục bộ của Flash → `getChaQuestFullData` trả `null` → `NpcFuncPanel.as:834` văng `#1009`.
11. **Phụ bản `Mê Huyễn Động` `onDelCharactorSlot` `#1009`**:
    - Flash `onDelCharactorSlot(itemID, slotSID)` bắt buộc nhận `slotSID = item.CalculateSID()` ở tham số thứ 2. `instance_doors.go:211` (và `pet/fusion.go:274`) truyền `float64(0)` làm Flash tra slot `null` → `#1009`.

## 3. Giải pháp

1. **Sách kỹ năng nhân vật (`type = 505`)**:
   - Viết lại `internal/application/item/effect_skill_book.go` (nối `skillService` + `gameData` từ `item/service.go`): resolve kỹ năng theo `SkillID` hoặc tên sau khi cắt tiền tố `"Sách Kỹ Năng - "` / `"Sách Kỹ Năng Tình Nhân - "` + cấp số đuôi; kiểm tra `req_class`, `req_level`, `HasSkill`; gọi `LearnSkill` và ghi `result.GrantedSkillIDs` để `reward_callbacks.go` đẩy `onSkillUpdate` + `onMWeaponSkillUpdate`.
2. **Map `Lưu Hỏa` (`25`)**:
   - Đã kiểm tra và xác nhận toàn bộ asset lõi của Map `25` tại `frontend/s/res/` trả `HTTP 200 OK` qua `mcgame-rtmp-edge` (ghi chú đồng bộ `bb-mcg-assets.zip` nếu triển khai online bị thiếu file).
3. **Cây Ước Nguyện (`387`)**:
   - Tạo `internal/presentation/rtmp/handlers/npc/wish_tree.go`, nối `lottoService` vào `npc.Handler` (`cmd/gameserver/main.go`).
   - H5 (`IsWebSocket()`): giữ `showLottoPanel` mở đủ 5 tab `LottoPanel`.
   - Flash (`!IsWebSocket()`): mở menu `onList` với 5 tùy chọn ước nguyện thật (`Thành tâm` miễn phí 5 lượt/ngày ICT, `Thắp nến x1/x10`, `Gấp hạc giấy x1`, `Sao băng x1`) gọi `lottoService.DrawWithResult` + tùy chọn mở `Túi ước nguyện` (`showLottoPanel`).
4. **Thăng cấp bậc nghề & `onUPP`**:
   - Thêm `"cl"` vào `noisyUPPFields` (`internal/domain/character/view_properties.go`) và `exp_helper.go`; chỉ gửi `"expSkill"` khi `expGained > 0 || leveledUp`.
   - Tạo `internal/application/quest/class_rank.go` ánh xạ chính xác 5 bậc (`686..691` → `1`, `677` → `2`, `2471` → `3`, `4045` → `4`, `5414` → `5` và theo `a_script_text`) và cập nhật `application/quest/service.go`.
5. **Dung Hợp Pet**:
   - Cập nhật `pushPetFusionCallbacks` trong `internal/presentation/rtmp/handlers/pet/fusion.go`: định dạng chuỗi cho `onUpdatePet` và gửi thông báo tiếng Việt rõ ràng qua `onBlueMsg` + `onSystemMidMsgOrNote` cho cả hai nhánh thành công (màu cũ → màu mới + hệ số) và thất bại (mất 4 pet phụ, giữ nguyên pet chính).
6. **Shop `Dũng Khí` (`2318`)**:
   - Thêm case `npcID == 2318` gửi `openShopById("2")` trong `npc_click.go`.
   - Tạo `internal/application/shop/credit_currency.go` (`32` → `wisdonCrystal`, `34` → `couragePoint`), cập nhật `ExchangeItem` (`application/shop/service.go`, `types.go`) trừ tiền tệ nhân vật (có hoàn tiền khi lỗi) và đẩy `onUPP` đúng key trong `handlers/shop/purchase.go`.
7. **NPC `1727` (`Túc Cầu Tiên Sinh`) & `2525` (`Ác Linh`)**:
   - Thêm handler trong `npc_click.go` & `npc_script.go`: `1727` mở menu Shop World Cup (`107`/`108`) + thông tin sự kiện; `2525` mở `npcFuncInit` nếu có nhiệm vụ hoặc thông báo sự kiện Tết Trùng Dương bằng tiếng Việt.
8. **Shop `Công Chúa Mùa Hạ` (`114`)**:
   - Vá `CURRENCY_TIP[0x40]` → `'Đậu Ma Lực'` trong `frontend/h5/assets/main/index.0323f.js` và nén lại `index.0323f.js.gz` (Flash SWF gốc thiếu `GAMEPREDEF_S[604]` trong file biên dịch, đã ghi rõ tiền tệ là **Đậu Ma Lực** `mcbeans` + **Vàng**).
9. **Nhiệm Vụ Treo Thưởng (`568`/`569`) & `Đông Huyền Lệnh Kỳ`**:
   - Tạo `internal/application/quest/callboard_colors.go`: random màu trong `{0 Trắng (50%), 1 Lục (35%), 2 Lam (15%)}` cho NPC và lệnh kỳ thường `731` (`refreshType=0`); khóa 100% đúng màu cho `1330→Trắng(0)`, `1331→Lục(1)`, `1332→Lam(2)`, `1333→Tím(3)`, `1335→Cam(4)`.
   - Cập nhật `application/quest/service.go` (bỏ lọc cứng `q.Color != targetColor`, lưu màu động và dùng màu động cho hệ số thưởng) và `handlers/quest/callboard.go`.
10. **NPC `Nghiên Cứu Gia XX` (`377`)**:
    - Đổi mặc định `funcNpcType = -1` và lọc bỏ quest hậu-SWF (`id >= 50400`) trong `internal/presentation/rtmp/handlers/npc/npc_interaction.go`.
11. **Phụ bản `Mê Huyễn Động` (`onDelCharactorSlot`)**:
    - Cập nhật `internal/presentation/rtmp/handlers/npc/instance_doors.go` (và `internal/application/pet/skill_books.go` + `handlers/pet/fusion.go`) lưu `CalculateSID()` và chỉ gửi `onDelCharactorSlot(float64(itemID), float64(slotSID))` với `slotSID > 0` trước khi `teleportToMap`.

## 4. Cách kiểm tra

- **Inline comments**: `git diff --unified=0 -- "*.go"` → **`0` inline comment mới** (chỉ 1 dòng header đầu file).
- **Build & Test** (`logs/build_test_fix38_20261220.log`):
  - `GOARCH=amd64 go vet ./cmd/... ./internal/... ./pkg/...` → `exit 0`.
  - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → `exit 0`.
  - `GOARCH=amd64 go test -p 4 -count=1 ./cmd/... ./internal/... ./pkg/...` → **100% PASS** (`142` package, gồm `fix38_skill_books_test.go`, `quest/fix38_test.go`, `shop/credit_currency_test.go`, `deploytool`).
  - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `10` package đã chạm → **`0` data race**.
- **Map `Lưu Hỏa` HTTP Verify**: `curl -sI http://localhost:8888/s/res/02cb5f7fa4c6525fb2a2f6e629f7df7b` và `7a6b13c44d3fc7ebcf010de617ada947` → `HTTP/1.1 200 OK`.
- **Docker**: `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` → container `Up`, nạp sạch, `0` panic / duplicate RPC; `public.gateway_config` giữ nguyên.
