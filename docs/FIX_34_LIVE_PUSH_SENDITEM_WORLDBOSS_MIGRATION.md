# FIX_34 — Live Push Stat (`5` Tính Năng), `send_item.go` Expiry, Audit Map WorldBoss `2015` & Migration `FIX_21–FIX_33`

**Ngày:** 2026-12-19  
**Phạm vi:** Đóng toàn bộ phần sót từ `FIX_33` và chốt schema migration `FIX_21`–`FIX_33` bằng Supabase CLI.

---

## 1. Hiện tượng

1. **5 tính năng cộng stat chưa đẩy cập nhật trực tiếp (`onUPP` / `onInitViewProp`):** Sau `FIX_33`, khi thao tác trên `stone_seal` (Ấn Thạch, `ID 39`), `events_phase6c`/`mytc` (Đồ Giám Ma Ấn, `ID 82`), `explorer_medal` (Huy Chương Thám Hiểm, `ID 72`), `medal` (Huy Chương Thánh Giả, `ID 26`), hoặc `title` (Danh Hiệu), chỉ số nhân vật không tự làm mới trên UI cho tới lần relog/sync kế tiếp.
2. **Admin gửi vật phẩm có thời hạn (`internal/infrastructure/adminhttp/send_item.go`):** Chưa tái sử dụng helper múi giờ ICT chuẩn của `FIX_33`, cho phép `options.RawProperties["t"]` ghi đè thành `"0"`, `0` hoặc số phút thô (như `10080`), và chưa tách riêng vật phẩm có hạn khi gộp stack.
3. **Map WorldBoss `2015` nhìn giống map `67` (*Vĩnh Dạ Cảng*):** Cần xác minh dứt điểm client có đang vào đúng `map_id = 2015` hay không và kiểm tra có asset map riêng hợp lệ trong `frontend/s/res/` hay không.
4. **Migration snapshot `FIX_21`–`FIX_33` còn treo `[~]`:** Nhiều thay đổi DDL (bảng, cột, CHECK constraint, indexes, functions, RLS/GRANT) đã áp dụng lên compose DB qua `supabase/seeds/zzz_fix*.sql` nhưng chưa được capture vào `supabase/migrations/` bằng Supabase CLI. Đồng thời cần làm rõ hành vi của `bb-update.exe` / `scripts/update_server.sh` trên server online hiện hữu.

---

## 2. Nguyên nhân gốc rễ

1. **Thiếu `SendStatRefreshUPP` + `SendInitViewProp` ở 5 handler:** `handlers/{stoneseal,phase6events,activity,medal,title}` chưa wire `rtmputils.StatRefreshService` / `characterLoader` (theo mẫu `handlers/magiccrystal` và `handlers/prabuff`).
2. **Admin `send_item.go` và `player_action_inventory.go`:**
   - `buildTemplateTimeValue` tự parse với `time.Local`/`time.Now()` thay vì `appitem.ComputeTemplateExpiryValue(..., gametime.Now())`.
   - `buildAdminEquipmentProperties` và `buildAdminItemProperties` không xác thực `RawProperties["t"]` sau khi merge.
   - `planAdminSendItemStacks` chỉ kiểm tra `MaxStack > 1` mà chưa loại trừ `TemplateT > 0`.
   - `executeUpdateItem` push `targetItem.ToDTO()` trực tiếp thay vì `BuildClientItemDTO(targetItem)`.
   - Ngoài ra phát hiện thêm lỗi không xác định thứ tự trong `UseOrConsumePreferredItem` (`internal/application/item/expiry.go`): `items` chưa được sắp xếp theo `(SlotIndex, ID)`, khiến test hồi quy `TestFIX33_TimedReusablePassNotConsumedBeforeExpiry` thỉnh thoảng duyệt vào slot `2` (đã hết hạn) trước slot `1` (còn hạn) khi chạy trên map repo trong bộ nhớ.
3. **WorldBoss `2015` vs `67`:**
   - Truy vấn `data.data_tbl_map`: cả 3 map `67` (*Vĩnh Dạ Cảng*, 3 NPC thường `1656, 1759, 1606`), `554` (*Ào Cảnh Tầng 17*), và `2015` (*Chiến Trường Vĩnh Dạ*, `level=50, t=-1, flyable=-1`, 5 NPC chiến trường/WorldBoss `941, 1493, 1948, 1950, 1959`) đều dùng chung `res_code = 1015015000066` trong dữ liệu gốc (`frontend/h5/data/map.xml:69,147,232`).
   - `worldboss.Handler.CanEnterWbMap` gọi `TransportPlayer(charID, 2015, 1460, 220)` / `onSceneEnter(2015, 1460, 220, -1)` → **client vào đúng `map_id = 2015`**, không vào nhầm map `67`.
   - Kiểm tra hash Flash `md5("resource/scene/SCENE_FOLDER_<6-digit>/MAP_0_0.jpg")` (theo `MapContainer.as:202,283` + `GamePredef.as`) trong `frontend/s/res/`:
     - `SCENE_FOLDER_000066/MAP_0_0.jpg` (`60251e72b4d8f7ac11df807fcbb4eba3`, `446,198` bytes) **TỒN TẠI**.
     - `SCENE_FOLDER_002015/MAP_0_0.jpg` (`364f1096df235076295ec8f3e3685ca4`) **KHÔNG TỒN TẠI**.
     - `8` scene folder không được `data_tbl_map.sql` tham chiếu (`000046, 140003, 140004, 140006, 140015, 140116, 140117, 140118`) đều chỉ có 1 tile `MAP_0_0.jpg`, không có metadata/bằng chứng nào dành cho Boss Thế Giới.
4. **Migration & Online Updater:**
   - 5 file seed đang chứa DDL kèm DML: `zzz_fix21_activity_84_85.sql` (`2` dòng DDL), `zzz_fix22_schema_and_data.sql` (`14`), `zzz_fix23_shop_tabs_and_security.sql` (`26`), `zzz_fix25_auth_id_or_email_and_indexes.sql` (`5`), `zzz_fix28_p1_activities.sql` (`3`).
   - `cmd/bbupdate/main.go` (`bb-update.exe`) và `scripts/update_server.sh` chỉ chạy `git pull --ff-only`, render `config.xml`, tùy chọn tải assets và rebuild `mcgame-server`/`dashboard`/`rtmp-edge` — **không chạy `BootstrapDatabase`, `psql`, hay Supabase CLI**.

---

## 3. Giải pháp

### Hạng mục 1 — Live push `onUPP` / `onInitViewProp` cho 5 tính năng stat
Đối chiếu Flash `CallBack` và H5 `frontend/h5/assets/main/index.0323f.js` (`bY('onInitViewProp', ...)`, `bY('onUPP', ...)`): cả hai đều là push callback chuẩn, không gây `#1069` và không chặn `_result` Responder.

| Tính năng | Handler đã sửa | Wiring (`cmd/gameserver/main.go`) | RPC đẩy stat refresh |
|---|---|---|---|
| `stone_seal` (`ID 39`) | `handlers/stoneseal/{handler,actions}.go` | `SetItemService(itemService)`, `SetCharacterService(charService)` | `SetStone`, `RemoveStone`, `RemoveAllStone`, `SwapStone`, `Bore`, `Succinct` |
| `events_phase6c`/`mytc` (`ID 82`) | `handlers/phase6events/{handler,mytc_txkc_mczd}.go` | `SetItemService(itemService)`, `SetCharacterService(charService)` | `ActiveMYTCItem` (khi `activated`), `UpdateMYTCItem` (khi `upgraded`) |
| `explorer_medal` (`ID 72`) | `handlers/activity/{handler,explorer_medal}.go` | Dùng `itemService` + `characterRepo` sẵn có (+ `SetStatRefreshService` cho test) | `LevelUpEMedal`, `LevelUpEMedalByGold` (khi `res.LeveledUp`) |
| `medal` (`ID 26`) | `handlers/medal/{handler,actions}.go` | `SetItemService(itemService)`, `SetCharacterService(charService)` | `MoveMedal`, `UpMedal`, `BreakMedal` |
| `title` (Danh Hiệu) | `handlers/title/{handler,activation}.go` | `SetItemService(itemService)` (dùng `charRepo` sẵn có) | `SetTitle`, `SetActTitle` (cả trang bị/đổi/tháo khi `f == true`) |

### Hạng mục 2 — Sửa hạn dùng trong `adminhttp/send_item.go` & sắp xếp túi ổn định
- [send_item.go](file:///d:/MCG/internal/infrastructure/adminhttp/send_item.go):
  - Đổi `buildTemplateTimeValue` sang `appitem.ComputeTemplateExpiryValue(float64(templateValue), gametime.Now())` (chuẩn `gametime.ICT`).
  - Thêm `normalizeAdminItemExpiry(raw, templateT)`: giữ timestamp Unix ms hợp lệ nếu `raw` hợp lệ; với vật phẩm vĩnh viễn (`templateT <= 0`) giữ `"-1"`; với vật phẩm có thời hạn (`templateT > 0`) mà `raw` bị đặt `0`, `""` hoặc phút thô (`10080`) sẽ ép tính lại timestamp Unix ms tương lai.
  - Áp dụng `normalizeAdminItemExpiry` sau khi merge `options.RawProperties` trên cả `buildAdminEquipmentProperties` và `buildAdminItemProperties`.
  - Trong `planAdminSendItemStacks`: chỉ gộp stack khi `templateData.MaxStack > 1 && templateData.TemplateT <= 0`.
- [player_action_inventory.go](file:///d:/MCG/internal/infrastructure/adminhttp/player_action_inventory.go): `executeUpdateItem` dùng `builder.BuildClientItemDTO(targetItem)` khi `templateProvider` implement `itemDTOBuilder`.
- [expiry.go](file:///d:/MCG/internal/application/item/expiry.go): `UseOrConsumePreferredItem` sắp xếp `items` theo `(SlotIndex, ID)` tăng dần để luôn ưu tiên slot thấp trước và loại bỏ flake do map-iteration ngẫu nhiên.

### Hạng mục 3 — WorldBoss Map `2015`
- **Giữ nguyên `res_code = 1015015000066`** cho map `2015` (*Chiến Trường Vĩnh Dạ*), tuyệt đối không bịa `res_code` mới gây lỗi tải map, không tạo `zzz_fix34_worldboss_map_rescode.sql`.

### Hạng mục 4 — Migration snapshot & Phân tích `bb-update` online
- Chạy `supabase db diff --db-url "$DB_URL" -f fix21_fix33_schema` (CLI `3.7.0`, engine `pg-delta`) sinh [20261219163613_fix21_fix33_schema.sql](file:///d:/MCG/supabase/migrations/20261219163613_fix21_fix33_schema.sql) (`668` dòng).
- Đã kiểm tra toàn bộ file: **100% DDL** (các lệnh `INSERT`/`UPDATE` chỉ nằm trong thân `CREATE OR REPLACE FUNCTION`, `0` DML top-level, `0` secret, `0` `DROP TABLE`/`DROP COLUMN`).
- Đã phủ đầy đủ:
  - `data_tbl_activity_id_range` CHECK `0..85` (`FIX_21`)
  - `player.gift_codes` + RLS + `player.redeem_gift_code_v2` (`FIX_22`/`FIX_23`)
  - `player.guild_war_ranks` + `list_guild_war_ranks` + `record_guild_war_result` (`FIX_28`)
  - `player.guilds.buildings` + `get_guild_buildings` + `set_guild_buildings` (`FIX_22`)
  - `player.upsert_guild_skill` (3 tham số) (`FIX_22`)
  - `player.add_character_daily_act_online_seconds`, `add_marriage_intimacy`, `divorce_marriage`, `upgrade_marriage_ring`, `ppve_challenge_next_floor`, `list_character_rankings`, `transfer_character_pet` (`FIX_22`)
  - `public.get_account_by_username`, `verify_account_password`, `account_exists_by_username`, `idx_accounts_username_lower`, `idx_accounts_email_lower` (`FIX_25`)
  - `public.list_gift_boxes` + `REVOKE`/`GRANT` cho `service_role` (`FIX_23`)
- Đã chạy `supabase migration repair --status applied 20261219163613 --db-url "$DB_URL"` để đồng bộ lịch sử trên compose DB.
- Giữ nguyên 5 file `supabase/seeds/zzz_fix*.sql` chứa DDL kèm DML để bảo toàn tính idempotent khi chạy lại script seed cũ.
- **Kết luận vận hành online (`bb-update.exe` / `scripts/update_server.sh`):**
  - **Không cần Supabase CLI** để áp migration hoặc seed trên server online (áp trực tiếp bằng `docker exec -i supabase-db psql -U postgres -d postgres -v ON_ERROR_STOP=1`).
  - `bb-update.exe` và `scripts/update_server.sh` **KHÔNG tự chạy** migration mới hay seed mới (`zzz_fix31a`, `zzz_fix31c`, `zzz_fix32`, `zzz_fix33`) trên DB online hiện hữu → **cần chạy tay** bằng `psql` (trên Windows dùng `cmd /c "docker exec -i supabase-db psql ... < file.sql"` để tránh lỗi encoding UTF-8 của PowerShell pipe).
  - **Nguy cơ ghi đè `public.gateway_config`:** 4 file `zzz_fix31a`, `zzz_fix31c`, `zzz_fix32`, `zzz_fix33` **không chạm** `public.gateway_config`. Riêng `supabase/seeds/zzz_fix26_channel_names_bb_mcg.sql` có `UPDATE public.gateway_config` (đổi tên kênh `id IN (0,1,2)`, không đổi `url`) — cần lưu ý nếu chạy lại toàn bộ `zzz_*.sql`.

---

## 4. Cách kiểm tra

- **Unit test hồi quy mới (không inline comment):**
  - `internal/presentation/rtmp/handlers/stoneseal/stat_refresh_fix34_test.go`
  - `internal/presentation/rtmp/handlers/phase6events/mytc_stat_refresh_fix34_test.go`
  - `internal/presentation/rtmp/handlers/activity/explorer_medal_stat_refresh_fix34_test.go`
  - `internal/presentation/rtmp/handlers/medal/stat_refresh_fix34_test.go`
  - `internal/presentation/rtmp/handlers/title/stat_refresh_fix34_test.go`
  - `internal/infrastructure/adminhttp/send_item_expiry_fix34_test.go`
- **Quality Gate (log đầy đủ tại `logs/build_test_fix34_20261219.log`):**
  - `git diff --unified=0 -- "*.go"` → `0` inline comment mới.
  - `GOARCH=amd64 go vet ./...` → `VET_EXIT=0`.
  - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → `BUILD_EXIT=0`.
  - `GOARCH=amd64 go test -p 4 -count=1 ./...` → `TEST_EXIT=0` (**`141` PASS / `0` FAIL**).
  - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `9` package đã chạm (`stoneseal`, `phase6events`, `activity`, `medal`, `title`, `adminhttp`, `worldboss`, `item`, `statfeature`) → `RACE_EXIT=0` (**`9/9` PASS, `0` data race**).
- **Docker Live Verify:**
  - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` → `Up`, nạp `92` bảng / `179,291` bản ghi, `3` line, `boss_loot` `30/10`, `0` panic / duplicate RPC.
- **Migration Check:**
  - `supabase/migrations/20261219163613_fix21_fix33_schema.sql` kiểm tra DDL-only và đánh dấu `applied` thành công (`20261219163613`).
