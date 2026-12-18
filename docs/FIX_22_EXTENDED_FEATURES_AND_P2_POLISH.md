# FIX_22 — Hoàn Thiện Tính Năng Mở Rộng (P2) & 8 Mục Lỗi Nhẹ

> **Ngày hoàn thành:** 2026-12-18  
> **Phạm vi:** Đợt 5 trong [`docs/plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md`](file:///d:/MCG/docs/plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md) (`2.3`–`2.4`, `2.7`–`2.9`, `2.12b`, `2.13`–`2.15`, `Heiyaoshi`, `1.21`).  
> **Bảo toàn kiểm toán:**
> - **Overkill `hHp` (`turn_builder.go`):** Giữ nguyên theo thiết kế client Flash ([`BattleCreatureView.as`](file:///d:/MCG/docs/client/view/view/compGameStage/BattleCreatureView.as#L1363-L1370) tính sát thương hiển thị bằng `Math.round(hp - Number(value))`).
> - **`PlayerCache` write-behind:** Giữ nguyên trong suốt quá trình sửa (`TransferOwner` chuyển pet dùng `RemovePetWithoutDelete` để không kích hoạt `SQL DELETE` khi flush).

---

## 1. Hiện tượng

Sau 4 đợt xử lý P0/P1 (`FIX_18`–`FIX_21`), báo cáo đối chiếu [`2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md`](file:///d:/MCG/docs/research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md) vẫn ghi nhận nhóm tính năng P2 mở rộng còn ở trạng thái stub hoặc thiếu đồng bộ dữ liệu, cùng 8 điểm lỗi nhẹ (`1.21` + `Heiyaoshi`):

1. **Hệ thống tiến trình & chỉ số phụ (`Achievement`, `DailyAct`, `Title`, `Guild`, `Marriage`):**
   - `Achievement` & `DailyAct` thiếu listener/emitter qua `EventBus`, thiếu tính giây online thực (`sessionStarts`), và `data_tbl_achievement` còn `47` dòng chưa cấu hình `is_award > 0`.
   - `TitleService` chưa được gắn vào `itemService.AddCharacterBonusProvider`; `resolveTitleBuffID` bỏ qua fallback `tpl.B`; `SetActiveTitle` phát broadcast ngay cả khi bật thất bại.
   - `Guild` chưa có nâng cấp level cho skill (`upsert_guild_skill` thiếu mức cấp), thiếu `buildings` JSONB & kiểm tra `Rank <= 2` / quỹ bang hội.
   - `Marriage` (`getCoupleRank`) trả thiếu cấu trúc `{data, num, start}` với trường `type`/`time`; thiếu `AddIntimacy`/`Divorce`/`UpgradeRing`; vật phẩm tăng thân mật chưa cộng vào hôn nhân.
2. **Hoạt động & Vật phẩm (`QuestLoop`, `Pet Guard`, `Pet PVE`, `phase4Stubs`, `MysteryTreasure`/`MysteryExchange`):**
   - `QuestLoop` thiếu 12 quest boss `lid=9` (`14001..14012`), thiếu nhân EXP theo vòng và thưởng mốc; `LoopBossSceneEntry` thiếu trường `v`, không dọn summon đã hoàn thành và thiếu kẹp tọa độ `>= 0`.
   - `Pet Guard` chặn `costType=1` (vàng) & khóa giới hạn cấp 5 (dù DB tới cấp 30), nhầm `sid+1` khi nâng tầng.
   - `Pet PVE` (`challengeNextFloor`) tự thắng không tính lực chiến pet & không đồng bộ `goldClgTime` / giới hạn đổi KP 20 lượt/ngày.
   - `phase4Stubs` còn thiếu loại `515/517/525`; `MysteryTreasure`/`MysteryExchange` trả `{}` ở `getMysTreBuffByKind`/`SimpleData` và dùng tỉ lệ `1:1` thay vì `TBL_RECYCLING`.
3. **Các phân hệ khác (`Tutor`, `Ranking`, `Star`, `StarInstance`, `Trade Pet`, `GiftCode`, `Login cData`, `Heiyaoshi`):**
   - `handleNpcTutor` là no-op; `ranking` chưa truy vấn Postgres; `star.Cancel` chưa hoàn 50%; `starinstance` chưa mở trận PvE `BattleTypeStarInstance`; `trade` chưa chuyển chủ sở hữu pet an toàn qua cache+DB; `RedeemGiftCodeRPC` trả dữ liệu cứng & test không kiểm DB; `login_payload.go` thiếu `cData["guid"]` & `monsterHeartBag`; `Heiyaoshi` lưu state trước trừ tiền nhân vật và thiếu khóa theo `charID`.
4. **8 mục `1.21` P2 nhỏ:**
   - `boss_daily.go` dùng `context.Background()`, cố định `"bossFlag": false`, thiếu `"currentMp"` và lọc `OwnerID` pet.
   - `LoopBossSummon` thiếu `v` & không dọn summon đã xong; `phase5ItemAdapter` gán cứng `ItemTypeMaterial`, thiếu rollback stack và thiếu callback túi.
   - `SelMultiItemByIdx` giải phóng `pendingGiftBoxesMu` trước khi nhận phần thưởng tạo race double-pick.
   - `ActivatePSV`/`ChangePSVVisible` tin `petTid` client, thiếu cap `psvMaxUnlock`, thiếu hoàn trả thẻ `7329` khi lỗi DB, và `onDelCharactorSlot` thiếu `SID`.
   - `adminhttp` `update_pet` không kẹp `CurrentHP`/`CurrentMP <= Max` và gọi `onUpdatePet(dto)` sai hợp đồng 3 tham số.
   - `docker/nginx/rtmp.conf` tại `location /assets/` bỏ qua `/h5$uri` trước `/h5/media$uri`.
   - `TurnBuilder` `hHp` overkill (xác nhận chủ đích giữ nguyên cho Flash client).

---

## 2. Nguyên nhân gốc rễ

1. **Thiếu schema/function SQL và dây nối `cmd/gameserver/main.go`:** Các package con đã có cấu trúc miền nhưng thiếu hàm SQL atomic (`player.transfer_character_pet`, `player.list_character_rankings`, `player.gift_codes` + `redeem_gift_code_v2`, `player.upsert_guild_skill` 3 tham số, `guilds.buildings`, `ppve_challenge_next_floor` sync `goldClgTime`) hoặc chưa gọi `Set*` / `AddCharacterBonusProvider` / `EventBus.Emit*` tại `main.go` và handlers.
2. **Thứ tự khóa & rollback không đồng bộ:** `SelMultiItemByIdx`, `ActivatePSV`, `heiyaoshi.Service`, và `phase5ItemAdapter` thực hiện mutation/I/O ngoài lock hoặc trước bước ghi dữ liệu phụ thuộc mà thiếu nhánh rollback khi bước sau lỗi.
3. **Sai hợp đồng gói tin Flash:** `onUpdatePet` dùng 1 tham số thay vì `(petID, propName, propValue)`, `onDelCharactorSlot` thiếu `SID`, `boss_daily` thiếu `currentMp`/`bossFlag`, `world.go` thiếu `"v"` ở `onCreateBoss`, `nginx` tìm `/h5/media$uri` trước `/h5$uri`.

---

## 3. Giải pháp

1. **SQL Schema, Functions & Backfill (`supabase/seeds/zzz_fix22_schema_and_data.sql`):**
   - Áp dụng trực tiếp lên `supabase-db` (schema-qualified `SECURITY INVOKER SET search_path TO ''`):
     - `player.add_character_daily_act_online_seconds`
     - `player.upsert_guild_skill(bigint, int, int)` & cột `player.guilds.buildings` + `get_guild_buildings` / `set_guild_buildings`
     - `player.add_marriage_intimacy`, `player.divorce_marriage`, `player.upgrade_marriage_ring`
     - Cập nhật `player.ppve_challenge_next_floor` đồng bộ `goldClgTime`
     - `player.list_character_rankings`, `player.transfer_character_pet` (trên `"player"."character_pets"`)
     - Bảng `player.gift_codes` (`BBMCGVIP`, `WELCOME2026`) + `player.redeem_gift_code_v2`
     - Backfill `47` dòng `data.data_tbl_achievement` (`9` danh hiệu `is_award=2`, `38` mục `is_award=1`).
2. **Nhóm A (`Title`, `DailyAct`, `Achievement`, `Guild`):**
   - `title`: fallback `tpl.B`, triển khai `AggregateCharacterStatBonuses`, gắn vào `itemService.AddCharacterBonusProvider(titleService)`, truyền `ctx.Context` và chỉ broadcast khi bật danh hiệu thành công.
   - `dailyact`: theo dõi phiên đăng nhập trong `sessionStarts`, flush khi disconnect (`OnDisconnect`), tự chốt task `"33"` ở mốc `1800s`, kích hoạt `OnMonsterKilled`/`OnBattleEnded`/`OnQuestFinished`/`OnGearStrengthened`/`OnItemUsed`.
   - `achievement`: bổ sung `CharacterStore` + `CallbackPusher` (`rtmpCallbackPusher`), đẩy `updateAchieveLog` qua `EventBus`.
   - `guild`: nâng cấp thật cho guild skill, kiểm tra `Rank <= 2` và chi phí/exp, lưu `buildings` JSONB xuống Postgres, giữ `UpgradeGuildLevel` cho Hall.
3. **Nhóm B (`QuestLoop`, `Marriage`, `Pet Guard`, `Pet PVE`, `phase4Stubs`, `MysteryTreasure`/`MysteryExchange`):**
   - `quest/loop_boss.go` & `loop_completion.go`: thêm `14001..14012` (`lid=9`), cộng thưởng mốc & scale EXP vòng bằng phép chia nguyên `(expVal * int64((round-1)%10)) / 10`.
   - `marriage` & `item/special.go`: trả đúng `{data, num, start}` cho `getCoupleRank`, thêm `AddIntimacy`/`Divorce`/`UpgradeRing`, `UseIntimacyItem` dùng `GetCharacterIDByName(ctx, name) (int64, string, error)` cộng điểm cho cả bạn bè & bạn đời kèm callback slot.
   - `pet_guard.go` & `ppve_service.go`: chuẩn hóa `PetGuardCostTypeGold=1` / `Token=2`, mở giới hạn nội công lv30/ngoại công lv5, đồng bộ `onAddMoney`/`onUPP`; đánh giá lực chiến pet trong `ChallengeNextFloor`, giới hạn đổi KP 20 lần/ngày.
   - `item/effect_phase4_fix22.go`, `gamedata/deferred_mys.go`, `mysterytreasure/*`, `mysteryexchange/*`: xử lý `515/517/525`, điền dữ liệu thật cho `getMysTreBuffByKind`/`SimpleData`, dùng `TBL_RECYCLING` và đẩy `onAddMoney` / `onDelCharactorSlot`.
4. **Nhóm C (`Tutor`, `Ranking`, `Star`, `StarInstance`, `Trade Pet`, `GiftCode`, `Login cData`, `Heiyaoshi`) & Dây nối `main.go` + `1.21`:**
   - `npc_func_other.go`, `ranking/*`, `star/*`, `starinstance/*`, `trade/*` (`RemovePetWithoutDelete` giữ an toàn write-behind cache), `combat/phase5_stub_misc.go`, `auth/login_payload.go` (`guid`, `monsterHeartBag`).
   - `heiyaoshi/service.go`: khóa `sync.Map` theo `charID`, lưu `char` trước `saveState` và rollback ví nếu `saveState` lỗi.
   - `1.21`: sửa `boss_daily.go`, `loop_boss.go` + `scene/world.go` (`v`), `item/use.go` (`SelMultiItemByIdx` atomic lock+rollback), `pet/psv.go` + `handlers/pet/psv.go` (`petTid == p.TemplateID`, cap `psvMaxUnlock`, hoàn `7329`, `SID`), `adminhttp/player_action_pets.go` (clamp HP/MP, `onUpdatePet` 3 tham số + `onRefreshPetProp`), `docker/nginx/rtmp.conf` (`try_files /h5$uri /h5/media$uri @h5_assets_upstream;` — đánh dấu `[~]` do media chưa gom cục bộ vẫn dự phòng proxy ngoài).
   - `cmd/gameserver/main.go` & handlers: nâng cấp `phase5ItemAdapter` (phân loại item đúng template, rollback stack, đẩy slot callback), gắn toàn bộ setter/provider/disconnect cleanup và phát sự kiện `EventBus` (`EmitBattleEnded`, `EmitMonsterKilled`, `EmitQuestFinished`, `EmitItemUsed`, `EmitGearStrengthened`).

---

## 4. Cách kiểm tra

1. **Static analysis, Build, Full Test & Race Detector:**
   - `GOARCH=amd64 go vet ./...` → `exit 0`
   - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → `exit 0`
   - `GOARCH=amd64 go test -p 4 -count=1 ./...` → **100% PASS** (`exit 0`)
   - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` cho toàn bộ 26 package `FIX_22` → **100% PASS (`0` data race, `exit 0`)**
   - Kiểm tra `git diff --unified=0 -- "*.go"` xác nhận không có inline comment nào được thêm.
   - Toàn bộ log lưu tại [`logs/build_test_fix22_20261218.log`](file:///d:/MCG/logs/build_test_fix22_20261218.log).
2. **Docker Compose & DB thực tế:**
   - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server rtmp-edge` → `exit 0`.
   - `mcgame-server` khởi động sạch (`92` bảng / `179,782` bản ghi, `boss loot loaded` `30`/`10`, cổng `1935` RTMP + `8080` Public WS + `8081` Admin HTTP).
   - Postgres xác nhận: `player.gift_codes` có `BBMCGVIP` và `WELCOME2026`, `player.list_character_rankings('level', 5)` chạy sạch, và `data.data_tbl_achievement` có `51` dòng `is_award > 0` (gồm `47` dòng vừa backfill).
   - *Lưu ý vận hành:* File migration `supabase/migrations/` chỉ tạo qua `supabase db diff --db-url "$DB_URL" -f fix21_fix22_schema` khi máy chủ có Supabase CLI (`[~]`).
