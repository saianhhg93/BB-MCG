# FIX_20 — Đợt 3 Audit: Đồng Bộ Protocol Flash/H5, Dispatcher, Cache Pet, Stats & H5 XML

> **Ngày thực hiện:** 2026-12-18  
> **Phạm vi:** Đợt 3 (`FIX_20`) theo [`docs/plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md`](plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md) và [`docs/research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md`](research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md)

---

## 1. Hiện tượng

1. **Trùng lặp RPC, stub `backlog_panels.go` & mock `shop/service.go` (`FIX_20.1`):**
   - `RPCDispatcher.Register()` cho phép ghi đè `last-wins` im lặng khiến 7 RPC bị đăng ký trùng (`getTodayOnlineTime`, `onGetMakeLimitTimes`, `clickNpc`, `clickBoss`, `repairAll`, `stoneSealGetData`, `initPRSPanel`), còn `onlinecompat/handler_test.go` chỉ quét `handlers/root` sai thư mục nên bỏ lọt trùng lặp.
   - `handlers/activity/backlog_panels.go` giữ 43 hàm stub trả rỗng dù các domain handler thật (`bloodybattle`, `sth`, `pk`, `sunken`, `floppass`, `lotto`, `maze`, `quest`, `crosspk`, `minigame`, `phase6events`) đã tồn tại hoặc sẵn sàng nhận wiring.
   - `application/shop/service.go` còn 4 mock (`SellItem`, `ExchangeItem`, `GetUpdateLimit`, `GetShopAwardStr`), trong đó đổi shop credit/courage không trừ đúng nguyên liệu item trong túi từ `data_tbl_credit`.
2. **Protocol Parity Flash/H5 & Admin DTO (`FIX_20.2`):**
   - `UpMedal` / `BreakMedal` vừa trả Responder vừa đẩy thừa callback `onUpMedal` / `onBreakMedal`.
   - `ws_notify_rpcs.go` chặn nhầm `_result` của 10 RPC Responder / Dual-mode (`resetTalentSlot`, `upTalentStone`, `mazeLeave`, `upTeacher`, `proposalToSomeOne`, `buySystemItemMulti`, `getPetGuardData`, `us`, `upMedal`, `buySystemItemClient`) khiến client H5 treo chờ đáp ứng.
   - `adminhttp/send_item.go` dựng DTO vật phẩm thủ công không khớp `display_contract.go` (thiếu `t1..t10=-1`, sai `color`/`colorCode`, `StarLevel`, Magic Weapon `q`, Wing `holeNum`, `tid` kiểu float/string).
3. **Stats Units, Cache Pet (`CachedPetRepository`) & Skill Gem H5 (`FIX_20.3`):**
   - `PropDebuffResist` chưa được định tuyến vào `FinalDebuffResiRate`; `applyFinalAdds` thiếu case `13` (`FinalCritical`) và `71` (`FinalCriticalDamage`); `NormalizeRatePropValue` có ngưỡng nhảy `< 1 => *100` làm lệch giá trị nhỏ; `effective.go` & `encounter.go` cắt nguyên thay vì `math.Round`; `statfeature` (WarSprite & MonsterHeart) lệch đơn vị `propID 13/71`.
   - `PlayerData` chia sẻ con trỏ `*Pet` sống; `RecalculateStats()` ghi đè tư chất bằng `CreatureData` và tự hồi đầy HP/MP về Max khi pet chết (`0` HP); `Offline ClearFollowing` không luôn xóa DB + đồng bộ `coldLoader`; nâng/thăng hoa trang bị pet & combat chưa dùng chung `EnrichPet` và không ghi ngược `CurrentHP`/`CurrentMP` sau trận.
   - Skill Gem thiếu cờ `"on"` trên mỗi slot (`"3"`, `"7"`), thiếu rollback item sách nếu ghi feature state lỗi, thiếu đẩy `onDelCharactorSlot`/`onUpChaSlotStackNum`, và `skill.Service` chưa kiểm tra `HasActiveGemSkill` khi thi triển skill khác hệ.
4. **Preload `onAddPet`, `SWFSafeSkillID`, Túi Pet, `xmlPet` 23 Slots & H5 XML (`FIX_20.4`):**
   - Nhiều điểm gọi `onAddPet` (`item/use.go` có spam world chat `channelId: 1` + goroutine `680ms`, `combat/battle.go`, `quest/lifecycle.go`, `adminhttp`, `itemMultitoSel`) không qua helper preload thống nhất và chưa skip WebSocket H5; `login_callbacks.go` đặt timeout `0`.
   - `SWFSafeSkillID` bị lọt ở `Pet.ToDTO()["property"]["skill1..15"]`, `ToDetailDTO()["skills"]`, và `handlers/pet/fusion.go`.
   - `creatureSummonAliases` cắt ngoặc sau khi đã mất dấu ngoặc `【】`; `parseExactPetQuality` xóa dấu tiếng Việt làm `"cấm"` (item `7018`) khớp nhầm `"cam"` (`2.5`); `isPetItem` thiếu sách kỹ năng pet `type == 506`.
   - `zz_test_gold_shop.sql` chỉ mở 14/23 slot `xmlPet` gốc (`st = 0, id < 2000000`); DB còn `skill_id1=5916` ở `creature_handbook=65`, 4 `buff_id` mồ côi, 19 dòng `creature_skill` mồ côi, 22 skill `icon_code <= 0`; và `frontend/h5/data/skill.xml(.gz)` thiếu 12 skill so với Postgres.

---

## 2. Nguyên nhân gốc rễ

1. **Đăng ký handler phân tán không kiểm tra trùng:** `RPCDispatcher.Register()` dùng map gán trực tiếp, còn `backlog_panels.go` được giữ lại từ trước Phase 5–6 mà chưa dọn sau khi domain handlers tách riêng; `onlinecompat/handler_test.go` đọc đường dẫn `"handlers"` thay vì `".."`.
2. **Chưa thống nhất ranh giới Flash Callback vs H5 Responder & DTO Contract:** Một số RPC Responder/Dual-mode bị xếp vào `ws_notify_rpcs.go`, và `send_item.go` tự build map DTO thay vì dùng `itemDTOBuilder.BuildClientItemDTO`.
3. **Thiếu defensive clone cho Pet, thiếu thống nhất chuẩn đơn vị Stats & trạng thái Skill Gem:** `PlayerData` trả con trỏ trực tiếp, `EnrichPet` chưa được chuẩn hóa thành một đường duy nhất giữa UI–Upgrade–Combat, và Skill Gem chưa nối tới `skill.Service`.
4. **Phân mảnh đường truyền Pet/Skill giữa DB – Go Server – Flash SWF – H5 XML:** Thiếu helper `rtmp.SendOnAddPet`, `SWFSafeSkillID` chỉ mới bọc ở root `dto`, `gen_test_gold_shop` chưa giữ đủ 23 `xmlPetIDs`, và static XML H5 chưa có công cụ đồng bộ sau các đợt vá SQL.

---

## 3. Giải pháp

1. **Dispatcher Deduplication & Dọn Stub/Mock (`FIX_20.1`):**
   - Bật `panic` ngay khi `RPCDispatcher.Register()` gặp tên RPC trùng; sửa `onlinecompat/handler_test.go` (`handlersRoot = ".."`, `\bregister\(`).
   - Gỡ 7 đăng ký trùng (`auth`, `craft`, `combat`, `scene`, `shop`, `backlog_panels.go`); xóa sạch 43 stub khỏi `activity/backlog_panels.go` (chỉ giữ `getStartingActList`, `getWorldCupGoldPoint`) và chuyển toàn bộ sang domain handlers thật (`bloodybattle`, `sth` + wire `SetGroupService`, `pk`, `sunken`, `floppass`, `lotto`, `maze`, `quest`, `crosspk`, `minigame/panels.go`, `phase6events/panel_inits.go`).
   - Thêm `GetCredit` ở `gamedata/{cache,manager}.go` và thay 4 mock trong `application/shop/{service,types}.go` + `handlers/shop/purchase.go`.
2. **Protocol Parity & Admin DTO Sync (`FIX_20.2`):**
   - Sửa `UpMedal`/`BreakMedal` (`handlers/medal/actions.go`) chỉ trả Responder; gỡ 10 RPC Responder/Dual-mode khỏi `ws_notify_rpcs.go`.
   - Đồng bộ toàn bộ 6 điểm của `internal/infrastructure/adminhttp/send_item.go` với `display_contract.go` và đẩy qua `itemDTOBuilder.BuildClientItemDTO`.
3. **Stats Units, Pet Cache Isolation & Skill Gem (`FIX_20.3`):**
   - Bổ sung `FinalDebuffResiRate`, sửa `applyFinalAdds` (`13`, `71`), bỏ ngưỡng `< 1 => *100` ở `NormalizeRatePropValue` (chuyển fraction scaling tường minh vào `application/dress/bonuses.go`), dùng `math.Round` ở `effective.go` & `combat/encounter.go`, và chuẩn hóa WarSprite / MonsterHeart trong `application/statfeature/{character,monster_heart_bonus}.go`.
   - Tạo `domain/pet/clone.go` (`Pet.Clone()`), bổ sung clone & `UpdatePet`/`ClearFollowingPets` trong `cache/player_data.go`, ép offline `ClearFollowing` gọi `delegate.ClearFollowing` + sync `coldLoader` trong `cached_pet_repo.go`.
   - Cập nhật `RecalculateStats()`, export `apppet.Service.EnrichPet`, gọi `syncPetByEquippedItem` khi nâng/thăng hoa trang bị pet, xác thực HP > 0 + `persistBattlePetVitals` + `applyPetRewards` trong `application/combat/`.
   - Thêm `annotateGemEntries` (`"on": bool` giữ `"data": stoneSealData`), `SetWithSlotUpdate` + rollback, đẩy `onDelCharactorSlot`/`onUpChaSlotStackNum` ở `handlers/skillgem/handler.go`, và wire `skillService.SetSkillGemChecker(skillGemService)`.
4. **Preload `onAddPet`, `SWFSafeSkillID`, Túi Pet, `xmlPet` 23 Slots & Sync H5 XML (`FIX_20.4`):**
   - Thêm `Connection.IsWebSocket()` & `rtmp.SendOnAddPet` trong `connection_creature_cache.go`; định tuyến `item/use.go` (xóa world-chat `channelId: 1` & goroutine 680ms, bổ sung preload `itemMultitoSel` cho Flash pet `> 2330`), `combat/battle.go`, `quest/lifecycle.go`, `adminhttp/player_action_grants.go`, và `auth/login_callbacks.go` (`150ms`).
   - Áp `SWFSafeSkillID` đồng nhất cho `dto["property"]["skill1..15"]`, `ToDetailDTO()["skills"]`, và `handlers/pet/fusion.go` (`!ctx.Connection.IsWebSocket()`).
   - Sửa `creatureSummonAliases` (`【...】` trước normalize), `parseExactPetQuality` (so khớp màu giữ nguyên dấu tiếng Việt để `"cấm"` không khớp `"cam"`), `isPetItem` (`type == 506`).
   - Khôi phục đủ 23 slot `xmlPet` (`id < 2000000, sid = 67, st = 0`) trong `scripts/gen_test_gold_shop/main.go` & `supabase/seeds/zz_test_gold_shop.sql` (xóa 9 bản sao `>= 2000000`).
   - Tạo `supabase/seeds/zzz_fix20_pet_skill_data_cleanup.sql` và Go tool `scripts/sync_h5_xml/main.go` (`bin/sync_h5_xml.exe`) để dọn sạch DB + xuất 12 skill thiếu và nén lại `frontend/h5/data/{skill,creature_handbook,creature_skill}.xml(.gz)`.

---

## 4. Cách kiểm tra

1. **Go Vet, Build, Toàn bộ Unit Test & Race Detector:**
   - Log đầy đủ tại [`logs/build_test_fix20_20261218.log`](../logs/build_test_fix20_20261218.log):
     - `GOARCH=amd64 go vet ./...` — **PASS** (`0` cảnh báo).
     - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver`, `bin/gen_test_gold_shop.exe`, `bin/sync_h5_xml.exe` — **PASS**.
     - `GOARCH=amd64 go test -p 4 -count=1 ./...` — **100% PASS** toàn bộ repository (bao gồm các test mới `service_fix20_test.go`, `send_item_fix20_test.go`, `equip_stats_fix20_test.go`, `cached_pet_repo_fix20_test.go`, `skillgem_fix20_test.go`, `connection_creature_cache_fix20_test.go`, `swf_safe_skill_fix20_test.go`, `pet_bags_fix20_test.go`, `bag_fix20_test.go`).
     - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên **22 package** đã chạm — **`FIX20_TEST_RACE_EXIT=0` (`0` data race)**.
2. **H5 XML & `.xml.gz` Validation:**
   - `.\bin\sync_h5_xml.exe` xuất và giải mã kiểm tra XML + byte-for-byte gzip:
     - `SYNC_H5_XML_OK skill_rows=4934 handbook_rows=93 creature_skill_rows=1873 creature_skill_removed=19`.
3. **Docker Rebuild & Live DB Verification:**
   - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` — container `mcgame-server` và `supabase-db` đều `Up`.
   - Log khởi động `mcgame-server`: nạp đủ `92` bảng / `179,782` bản ghi (`skills: 4934`), `0` duplicate-RPC panic, RTMP `0.0.0.0:1935`, Public WS `0.0.0.0:8080`, Admin HTTP `0.0.0.0:8081`.
   - Truy vấn DB trực tiếp: `active_xmlpet_slots = 23`, `dup_xmlpet_slots = 0`, `handbook65_skill1 = NULL`, `orphan_creature_skill = 0`, `zero_icon_skills = 0`, `buff_id` cho `3155->656`, `3741->-1`, `5973->-1`, `5977->2487`.
