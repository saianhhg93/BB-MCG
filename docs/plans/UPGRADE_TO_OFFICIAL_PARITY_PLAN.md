# Kế hoạch Nâng cấp Server `BB-MCG` Tiến Sát Bản Gốc (`OFFICIAL PARITY PLAN`)

> **Ngày lập kế hoạch:** 2026-12-20  
> **Cơ sở dữ liệu:** [`docs/research/OFFICIAL_CLIENTS_ANALYSIS.md`](../research/OFFICIAL_CLIENTS_ANALYSIS.md) (đối chiếu Lezi CN `0.9.9a33.531`, 4399 CN 12/2026, Funmily TW/HK, `BB-MCG` Flash `0.9.9a33.490`, H5 `index.0323f.js`, Go server sau `FIX_35`).  
> **Trạng thái:** **CHỜ DUYỆT** — chưa chỉnh sửa bất kỳ dòng code/DB nào của server hiện tại.  
> **Nguyên tắc an toàn:** Tách làm 3 Phase tăng dần rủi ro + danh sách không khuyến nghị; **không làm hỏng bản Việt hóa**, **không làm crash Flash `490` hay H5 `mch5`**, và **mọi thay đổi DB tuân thủ workflow `CLAUDE.md`** (DDL vào `supabase/migrations/` qua `supabase db diff`, dữ liệu tĩnh vào `supabase/seeds/`).

---

## Tổng quan lộ trình

| Phase | Trọng tâm | Mức rủi ro | Yêu cầu đổi SWF / Việt hóa lại? | Tương thích Flash `490` & H5 `0323f` |
| --- | --- | :---: | :---: | :---: |
| **Phase 1** | Đồng bộ Data/XML an toàn, sửa parity nội bộ còn thiếu & tiền tệ/callback nền | **Thấp (An toàn cao)** | Không | **100% cả 2 client** |
| **Phase 2** | Backend + DB + Admin Editor cho tính năng mới (sẵn sàng cho SWF `531` / H5) | **Trung bình** | Không (bật UI sau ở Phase 3) | **100% (cô lập bằng feature flag)** |
| **Phase 3** | Nâng cấp Flash SWF `490 → 531`, đồng bộ asset hash & Việt hóa lại | **Cao** | **Có (bắt buộc)** | **Cần test hồi quy toàn diện cả 2** |
| **Tạm hoãn / Bỏ** | Tính năng quảng cáo CN, nguồn login-gated không trích xuất được, xung đột ID | — | — | Không triển khai |

---

## Phase 1 (An toàn cao — Data/XML & Backend logic)

**Mục tiêu:** Đưa server `BB-MCG` sát bản gốc nhất có thể **ngay trên client Flash `490` và H5 `0323f` hiện có**, không đổi SWF, không ảnh hưởng bản Việt hóa.

### Hạng mục công việc
1. **Đồng bộ delta dữ liệu tĩnh an toàn (`supabase/seeds/` + `frontend/h5/data/`):**
   - Bổ sung (dưới dạng `INSERT ... ON CONFLICT (id) DO NOTHING/UPDATE` trong `supabase/seeds/zzz_official_lezi_data_sync.sql`, **việt hóa trước khi nạp**):
     - `TBL_ITEM_TEMPLATE`: `7333` (*Huy Chương Thú Vương Vinh Quang*) và rà soát 66 item `7248..7332` chưa có trong `data.data_tbl_item_template` (đặc biệt gói quà/rương lễ hội & thưởng top).
     - `TBL_BUFF`: `3457` (*Thú Vương Vinh Quang*) & các buff kỹ năng pet `3432..3442`.
     - `TBL_SKILL`: đối chiếu và bổ sung các skill hợp lệ (`7059..7068`, `72005`; **bỏ qua** `7057/7058` `newSTest`!).
     - `TBL_QUEST`, `TBL_QUEST_AWARD`, `TBL_QUEST_REQUIRE`: nhập nhóm quest sự kiện năm 2026 (`50771..50816`, chọn lọc bỏ các quest lặp trùng ID hoặc thiếu NPC/item đích).
     - `TBL_FEAST`: bổ sung 6 lễ hội mới (`8, 16, 34, 36, 37, 38`) vào `data.data_tbl_feast` và rà soát lịch âm/dương ICT trong `feast_lunar.go`.
     - `TBL_ACHIEVEMENT` + `TBL_ACHIEVEMENT_REQUIRE`: bổ sung 5 thành tựu (`6440..6444` & `769..773`).
     - `TBL_FAIRY_TEMPALTE`: đồng bộ Tinh Linh `23` (*Đường Bức Thiết Hỉ*) sau khi xác nhận có asset trên H5/res.
     - `TBL_SCENEITEM_TEMPLATE`: đồng bộ `480..483` (*Đại Mạc Bảo Khố 01..04*).
     - `TBL_CREDIT`: bổ sung 2 slot đổi điểm còn thiếu (`381..382`).
     - `TBL_RECIPE_PLAN`: bổ sung 34 dòng thiếu trong H5 XML (`372..405`) để khớp công thức thời trang.
   - **Kiểm tra an toàn trước khi nạp:** Bỏ qua mọi dòng `newSTest`/`test`, không ghi đè các chuỗi đã Việt hóa trong `z_vietnamese_deep_sync.sql`, không giảm số dòng `TBL_SHOP_SLOT` (`7,091` của BB-MCG) hay `TBL_MAP` (`239` của BB-MCG).
2. **Hoàn thiện parity các hoạt động hiện có trên `BB-MCG` (thuần backend Go):**
   - Chuyển đổi các hệ thống đang auto-clear / thiếu hook theo `ACTIVITIES_AUDIT.md` (chọn lọc những mục còn tồn đọng sau `FIX_35`):
     - Hook `RecordTask` cho phần còn lại trong `37/44` task `data_tbl_diary` (`daily_act_events.go`) + tính badge thật ở `GetDailyPanelAwardState`.
     - Kiểm tra & phát quà tổng kết qua thư hệ thống (`SendSystemMail`) cho **ID `60` Huyết Chiến** và bổ sung rương item top cho **ID `15` Boss Thế Giới II**.
     - Nối combat PvE/PvP thật (theo `combat.Service`) cho **ID `13` Cửu Tầng Boss**, **ID `34` Viễn Chinh Vô Ưu**, và **ID `43` Thí Luyện** nếu chưa hoàn tất sau `FIX_26–FIX_35`.
     - Khóa kiểm tra ngày thực tế ở `ASISignIn` (`anniversary_signin.go`), kiểm tra sức chứa túi trước khi trừ vàng ở `lotto/phase6c_draws.go`, và thêm whitelist catalog cho `BuyRebateEverydayItem` (chống exploit).
3. **Đồng bộ & kiểm chứng 2 tính năng `BB-MCG` đã có sẵn (khớp Lezi `531`):**
   - Đối chiếu `PET_SPECIAL_VIEW_LIST` (12 pet ID: `2277..2282`, `2290..2293`, `2331..2332`) trong `application/pet/` và chữ ký `startEmployeProcess` / `onOpenEmployePanel` trong `handlers/activity/employe.go`.
4. **Cập nhật nhẹ tài liệu hướng dẫn (`help.xml`) & hằng số nền:**
   - **Chỉ bổ sung bản dịch tiếng Việt** cho các mục hữu ích trong `+83` node mới của `help.xml` (nghề mới, danh hiệu, bang hội, thần khí) — không chép nguyên văn tiếng Trung.

### Phạm vi file / bảng DB dự kiến
- **Seeds & XML:** `supabase/seeds/zzz_official_lezi_data_sync.sql`, `frontend/h5/data/*.xml` (đồng bộ qua `scripts/sync_h5_xml/` hoặc export tool hiện có), `frontend/s/sv/profile/help.xml` (chỉ sau khi dịch VI).
- **Bảng DB (`data` schema — không đổi DDL):** `data.data_tbl_item_template`, `data.data_tbl_buff`, `data.data_tbl_skill`, `data.data_tbl_quest`, `data.data_tbl_quest_award`, `data.data_tbl_quest_require`, `data.data_tbl_feast`, `data.data_tbl_achievement`, `data.data_tbl_achievement_require`, `data.data_tbl_fairy_tempalte`, `data.data_tbl_sceneitem_template`, `data.data_tbl_credit`, `data.data_tbl_recipe_plan`.
- **Go backend:** `internal/application/activity/daily_act_events.go`, `internal/application/worldboss/service.go`, `internal/application/bloodybattle/service.go`, `internal/application/lotto/`, `internal/application/phase6events/`, `internal/application/pet/`, `internal/presentation/rtmp/handlers/activity/employe.go`.

### Tiêu chí kiểm thử
- `go vet ./...` (`exit=0`)
- `go build -o bin/gameserver.exe ./cmd/gameserver` (`exit=0`)
- `go test -p 4 -count=1 ./...` và `go test -race ./internal/application/activity/... ./internal/application/lotto/... ./internal/application/worldboss/...`
- `onlinecompat/handler_test.go` xác nhận `0` RPC trùng lặp.
- Chạy seed **2 lần liên tiếp** (`idempotent`) trên Postgres local (`127.0.0.1:54322`), kiểm tra không mất chuỗi tiếng Việt và không xuất hiện `newSTest`.
- Smoke-test **Flash RTMPE `:1935`**: đăng nhập, mở túi, dùng item mới (an toàn res), mở Daily Act, Boss Daily, Boss Thế Giới, Pet Special (H5), đảm bảo không có lỗi `#1009`/`#1069`.
- Smoke-test **H5 WebSocket `/h5/`**: xác nhận tải XML mới sạch lỗi, `0` popup `method not found`, `0` `unknown txid`.

### Phương án Rollback
- **Git:** `git revert` commit Phase 1 (do giữ commit theo từng mốc nhỏ).
- **DB:** Sao lưu `pg_dump` schema `data` trước khi apply seed; nếu có sự cố, khôi phục bảng liên quan từ backup `.sql.gz` (`scripts/backup_db.ps1`) hoặc `DELETE` theo danh sách ID mới trong script rollback riêng.
- **H5 XML:** Giữ bản sao `frontend/h5/data/*.xml` trước khi sync (và tái tạo `.gz` nếu rollback).

---

## Phase 2 (Trung bình — Tính năng & RPC mới tương thích client)

**Mục tiêu:** Xây dựng đầy đủ DB schema (Postgres functions), Go service, RPC handler và Admin Editor cho các tính năng mới phát hiện từ Lezi `0.9.9a33.531`, **nhưng giữ tắt công tắc hiển thị (`enable=false` / flag)** để không gây lỗi cho client Flash `490` và H5 `0323f` cho đến khi Phase 3 hoàn tất.

### Hạng mục công việc
1. **Hệ thống Khóa Trang Bị / Trân Tàng (`changeLock`):**
   - Thêm cột `is_locked boolean not null default false` trên `player.character_items` (hoặc tái sử dụng cờ lock sẵn có nếu đã tồn tại), chụp migration bằng `supabase db diff`.
   - Thêm RPC `changeLock(slotID)` (Responder-based) và chặn bán/phân giải/giao dịch/vứt bỏ item khi `is_locked = true`.
   - Thêm `"changeLock"` vào đúng danh sách (không suppress `_result` trên `ws_notify_rpcs.go` vì là Responder!).
2. **Nhật ký nhận quà JuHuaSuan (`getJuhuaSuanLogData`):**
   - Thêm RPC `getJuhuaSuanLogData` (Responder-based) trong `handlers/phase6events/` trả `{jhsConf, jhsData, nowZero}` từ state `juhuasuan` hiện có (không đổi DB schema).
3. **2 Mini-game Mùa Hè mới (`handlers/minigame/`):**
   - **`AABBGuess` (*Đoán Động Vật*, 6 RPC):** `summerGameAABBGuess`, `getAABBGuessData`, `getAABBGuessScore`, `submitAABBGuess`, `buyTimesAABBGuess`, `buyTimesAABBGuessAndStart` + callback `onGetAABBGuessData`. Lưu state JSONB trong `player.character_stat_features` (`feature_key='aabb_guess'`), reset ngày ICT.
   - **`GHDS` (*Đại Hội Bắt Hải Sản*, 5 RPC):** `summerGameGHDS`, `getGHDSData`, `getGHDSScore`, `clickGHDS`, `buyTimesGHDS` + callback `onGetGHDSData` (`feature_key='ghds'`).
4. **Hệ thống 兽王争霸 — Đấu Trường Thú Vương 8v8 (`petarenaking`, 10 RPC + 11 callback):**
   - Thiết kế bảng mới `player.pet_arena_king_entries` (cấu hình đội hình tối đa 8 pet, AI config, vé `300` vàng khóa, lượt đánh/CD/streak/point) & `player.pet_arena_king_logs` + Postgres functions (`list_`, `upsert_`, `record_`, có index & TTL cleanup theo chuẩn `FEAT_10`).
   - Triển khai `internal/application/petarenaking/` (dùng engine combat pet sẵn có, hàng đợi an toàn, chống double-claim `getPetRankAwardKing`, scheduler mùa giải ICT, phát thưởng item `7328..7330` & danh hiệu `539..542`).
   - Đăng ký đủ 10 RPC (`getPetArenaKingConf`, `petArenaKingTicket`, `getPetArenaKingData`, `getPetArenaKingInfo`, `getPetArenaKingRank`, `getPetRankAwardKing`, `petArenaKingFight`, `addPetFightNumKing`, `payKingTicket`, `clearKingArenaCD`).
5. **Hệ thống 魔力淘金 — Ma Lực Đào Kim (6 RPC):**
   - Triển khai `internal/application/treasuretaojin/` (4 ô item ưu đãi, 3 lần làm mới miễn phí/ngày ICT, mua lẻ / mua trọn gói giảm giá, lưu JSONB `feature_key='treasure_taojin'`, kiểm tra đầy túi **trước** khi trừ tiền).
   - Đăng ký 6 RPC (`initTreasureTaojin`, `initTreasureTaojinWithList`, `freshCharTreasureTaojin`, `freshCharTreasureTaojinSingle`, `buyTreasureTaojinItem`, `buyTreasureTaojinItemWithDiscount`) + callback `onFreshCharTreasurTaojin` (giữ đúng typo của client!).
6. **Bổ sung alias RPC Kết bái & Tiền tệ/Combat mở rộng:**
   - Thêm 3 RPC alias/handler kết bái (`acceptNewMemToBrother`, `becomeBrother`, `disbandBrothers`) nối vào `application/social/` hiện có.
   - Bổ sung hỗ trợ thuộc tính sát thương chia sẻ `hSh2` / `hSh3` trong `application/combat/` (nếu có buff dùng) và chuẩn bị ánh xạ tiền tệ dùng chung (dải `200+` trong `currency_keys.go` + `dashboard/src/types/player-management.ts`, **không tạo ID trùng theo từng năm**).
7. **Cô lập an toàn `ActivityCanvas` ID `84–86` & Đồng bộ Admin Dashboard:**
   - **Không ghi đè** `id=84` (`magicking`) / `id=85` (`sunken`) trong `data.data_tbl_activity`! Dùng cột/cấu hình ánh xạ phiên bản client trong `callback_activity_flash.go` (chỉ gửi slot mới cho client tương thích) và mở rộng `dashboard/src/app/dashboard/game-editor/` + `player-management.ts` cho các tính năng mới.

### Phạm vi file / bảng DB dự kiến
- **Migrations (`supabase/migrations/`, qua `supabase db diff`):** `player.character_items` (cột `is_locked`), `player.pet_arena_king_entries`, `player.pet_arena_king_logs` + các hàm Postgres `security invoker`, `set search_path to ''`.
- **Go domain/application:** `internal/domain/petarenaking/`, `internal/application/{petarenaking,treasuretaojin,minigame,social,item}/`.
- **Go presentation:** `internal/presentation/rtmp/handlers/{petarenaking,treasuretaojin,minigame,phase6events,item,social}/`, `internal/infrastructure/rtmp/{ws_notify_rpcs,callback_activity_flash,dispatcher}.go`, `cmd/gameserver/main.go`.
- **Currency & Dashboard:** `internal/domain/character/{character,currency_keys}.go`, `dashboard/src/types/player-management.ts`, `dashboard/src/app/dashboard/game-editor/` (TypeScript + `pnpm`).

### Tiêu chí kiểm thử
- `go vet ./...`, `go build -o bin/gameserver.exe ./cmd/gameserver`, `go test -race ./internal/application/petarenaking/... ./internal/application/treasuretaojin/... ./internal/application/minigame/... ./internal/presentation/rtmp/handlers/...`
- `onlinecompat/handler_test.go` xác nhận `0` duplicate RPC, `0` leftover compat/stub.
- Unit test kiểm tra **chống dupe / concurrency** (mua lượt, trừ vé 300 vàng khóa, đầy túi khi mua Taojin, `changeLock` chặn bán/giao dịch/phân giải).
- `pnpm build` (TypeScript check) cho `dashboard/`.
- **Kiểm chứng hồi quy Flash `490` & H5 `0323f`:** xác nhận khi các slot mới đang tắt/cô lập, đăng nhập & chơi bình thường cả 2 client **không có bất kỳ icon trống 48×48 hay popup lỗi nào**.
- Giữ log RPC mới bật (chưa thêm vào `quietMethods`) cho đến khi test live xác nhận ổn định.

### Phương án Rollback
- **Feature Flag / Runtime:** Tắt ngay qua `data.data_tbl_activity` (`enable=false`) + broadcast `updateActivityList` từ Admin Dashboard (không cần restart server).
- **Code:** `git revert` commit Phase 2, rebuild `bin/gameserver.exe` & `mcgame-server`.
- **DB:** Tạo down-migration tương ứng để drop các bảng `player.pet_arena_king_*` và cột `is_locked` (chỉ khi thật sự cần gỡ bỏ hoàn toàn; nếu không giữ nguyên bảng rỗng không ảnh hưởng gì).

---

## Phase 3 (Nâng cao — Nâng cấp SWF / UI / Asset & Việt hóa lại)

**Mục tiêu:** Mở khóa toàn bộ UI mới (`PetArenaKing`, `TreasureTaojin`, `AABBGuess`, `GHDS`, `EquipLock`, `JuHuaSuanLog`, `PetSpecialView` trên Flash, `EmployePanel` trên Flash) trên client thực tế.

### Hạng mục công việc
1. **Quy trình nâng cấp Flash SWF (`0.9.9a33.490` → `0.9.9a33.531`):**
   - Lập script Go/FFDec đối chiếu & re-inject **100% bảng chuỗi tiếng Việt** từ `Language.as` bản `490` sang `531`, đồng thời dịch mới các mảng chuỗi thêm (`PET_ARENA_KING_U`, `PET_ARENA_KING_CONF_U`, `TREASURE_TAOJIN_PANEL_U`, `SUMMER_GAME_PANEL[81..106]`, `JUHUASUAN_PANEL[18]`, `BAGPANEL_S[27]`).
   - Gỡ/ẩn nút `ADPanel` (`id=85` `mcadpanel`) để không dẫn người chơi tới trang nạp `lezi.com`.
   - **Giải quyết triệt để xung đột Activity ID `84–86`:**
     - Trên Flash SWF `531`: `84` = Đào Kim, `85` = ẩn, `86` = Thú Vương.
     - Trên H5 `0323f`: `84` = Ma Pháp Chi Vương (`magicking`), `85` = Thành Phố Chìm Đắm (`sunken`).
     - Dùng adapter theo `ClientVersion` / `IsWebSocket()` tại `callback_activity_flash.go` (không dùng chung bảng ID cứng cho 2 bản UI khác nhau).
   - **Chú ý mã hóa `BUS\x08`:** Khi đóng gói SWF `531` đã Việt hóa cho `GameLoaders.swf`, mã hóa lại bằng đúng phép đảo của `DisplayLoader.as`: `out[i] = in[i] ^ ((i+1) % 3)`.
2. **Đồng bộ tài nguyên hình ảnh / SWF (`res/` & H5 `/assets/`):**
   - Tải và xác minh công thức MD5 hash cho các asset mới (`2060100100061..68`, `2060100300018..23`, `2070380000045`, `2020020600001..4`, `4070200600398..404`, `4140200100552..555`).
   - Bổ sung cơ chế `PreloadCreatureTemplates` cho pet `2331..2332` (`> 2330`) nếu cần trên Flash.
   - Đảm bảo không bị thiếu font tiếng Việt UTF-8 (`_embed__font_GameNumber_medium_normal` & font hệ thống Flash).
3. **Phương án song song cho H5 (`mch5`):**
   - Hiện tại `frontend/h5/assets/main/index.0323f.js` chưa có mã nguồn mở để build lại UI `PetArenaKing`/`AABBGuess`/`GHDS`/`Taojin`/`EquipLock`. Chỉ mở cho Flash `531` trước và cô lập sạch trên H5, **trừ khi** có bản cập nhật H5 mới từ upstream hoặc tự bổ sung UI overlay web/Cocos tách rời.

### Phạm vi file / bảng DB dự kiến
- **Client Flash (triển khai ngoài Git repo hoặc bản release riêng, không sửa `docs/client/` gốc):** `frontend/s/6a41a5ba5c0006ab4e0c1321a2b05027` (giữ bản backup `490`), `frontend/s/res/*`.
- **Go adapter:** `internal/infrastructure/rtmp/callback_activity_flash.go` (phân nhánh version Flash `490` / `531` / H5 `ws`).

### Tiêu chí kiểm thử
- Test đầy đủ trên **Flash Player / Launcher `cmd/launcher` (RTMPE `:1935`)**:
  - Không có lỗi font tiếng Việt, không bị quay về chữ Trung Quốc ở các panel lõi.
  - Mở & thao tác thật toàn bộ panel mới: `PetArenaKing` (cấu hình 8 pet, mua vé, đánh, xem replay, xếp hạng, nhận thưởng), `TreasureTaojin` (refresh/mua lẻ/mua combo), `AABBGuess`, `GHDS`, `EquipLock`, `JuHuaSuanLog`, `PetSpecialView`, `EmployePanel`.
  - Xác nhận không có lỗi `#1009`/`#1069`/missing icon `48×48`.
- Test hồi quy trên **H5 WebSocket `/h5/`**: *Ma Pháp Chi Vương* (`84`) & *Thành Phố Chìm Đắm* (`85`) vẫn hiển thị và hoạt động đúng, không bị lẫn icon *Đào Kim* hay *Quảng Cáo*.
- Kiểm tra `go test -race ./...` và theo dõi log Docker `mcgame-server` trong 24h đầu không có spam `method not found` hoặc `txid` lỗi.

### Phương án Rollback
- **Cực nhanh (< 1 phút):** Giữ bản `6a41a5ba5c0006ab4e0c1321a2b05027.v490.bak` ngay cạnh file mới và đổi version query trên `GameLoaders` / Nginx edge để người chơi quay về SWF `490` tiếng Việt ổn định.
- **Phía server:** Tắt `enable=false` cho các activity ID mới trên `data.data_tbl_activity` và giữ backward-compat RPC cho cả `490` lẫn `531`.

---

## 4. Danh sách KHÔNG khuyến nghị / Tạm hoãn

| Hạng mục | Lý do không khuyến nghị / Tạm hoãn |
| --- | --- |
| **`ADPanel` (`ActivityCanvas` ID `85` trên Lezi)** | Chỉ là popup quảng cáo cứng trỏ tới `https://www.lezi.com/campaign/mc/2026/202607libao/`, không có gameplay/RPC. |
| **Ghi đè trực tiếp `data.data_tbl_activity` ID `84`/`85` theo Lezi** | Gây **đụng độ nghiêm trọng** với *Ma Pháp Chi Vương* (`84`) và *Thành Phố Chìm Đắm* (`85`) đang chạy ổn định trên H5 `BB-MCG`. |
| **Trích xuất/giải mã client từ `4399` & `Funmily`** | Cả 2 đều bị khóa đăng nhập (`HTTP 302` → trang login); Funmily còn dừng tin tức từ `2015-12-10` nên không có giá trị vượt trội so với Lezi `0.9.9a33.531`. |
| **Chép nguyên file `Language.as` / `help.xml` / `GameData` tiếng Trung vào `BB-MCG`** | Phá vỡ quy tắc bắt buộc về Việt hóa UTF-8 trong `CLAUDE.md` và làm mất toàn bộ công sức bản địa hóa hiện tại. |
| **Các RPC test/nền tảng riêng của SDO/Lezi CN** | `sdoPay`, `crossDFPayIn`, `getTgInfo`, `getLoginInfo`, `setCharWaitToAccept`, `setCookiesAndLocation`, `setFocus`, skill test `7057`/`7058` (`newSTest`), buff test `3431` (`xshareBuffTest`) — không phục vụ server `BB-MCG`. |
| **Tạo `currency_type` mới cho từng năm (`xmCandy24`/`25`, `txkc2508p`/`2612p`, `dmbk2509p`/`2610p`)** | Vi phạm bất biến `docs/memory/currencies.md` (phân mảnh số dư người chơi). Nếu cần dùng, ánh xạ về **1 `currency_type` ổn định** cho mỗi họ sự kiện. |
| **Thay thế thẳng SWF `531` khi chưa có script re-inject tiếng Việt & backup `490`** | Rủi ro làm lỗi toàn bộ UI Flash đang chạy cho người chơi thực. Chỉ triển khai ở Phase 3 sau khi có bản backup và test kín. |
