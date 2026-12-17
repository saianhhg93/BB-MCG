# Master Plan — Hoàn Thiện Toàn Bộ Logic Server MCGame (6 Phases)

- **Ngày lập:** 2026-12-16
- **Git Baseline:** `0dccf6d4706ab20101baabe2ea5d785f8d4907a8` (`FIX_17`) + bản đồng bộ compat `FEAT_02` (`onlinecompat`: 392 RPC)
- **Thư mục sao lưu an toàn:** `backups/pre_full_features_20261216/` (xem [`BACKUP_MANIFEST.txt`](../../backups/pre_full_features_20261216/BACKUP_MANIFEST.txt))
- **Tài liệu đối chiếu:**
  - [`CLAUDE.md`](../../CLAUDE.md)
  - [`2026-12-16_01_ONLINE_CLIENT_RPC_AUDIT.md`](../research/2026-12-16_01_ONLINE_CLIENT_RPC_AUDIT.md)
  - [`online-rpc-compat.md`](../memory/online-rpc-compat.md)
  - [`0000-00-00_00_CURRENCY_FEATURE_MAPPING_RESEARCH.md`](../research/0000-00-00_00_CURRENCY_FEATURE_MAPPING_RESEARCH.md)

---

## 1. Hiện Trạng Kiểm Toán Baseline (2026-12-16)

### 1.1. Tổng quan RPC Compat / Stub cần chuyển sang logic thật (`415` RPC)
- `internal/presentation/rtmp/handlers/onlinecompat/`: **`392` RPC** (gồm `54` RPC mới trên `mch5.beyonderluu.com` v0.16.7 + `338` RPC legacy đang hoạt động trên `mch5`).
- `internal/presentation/rtmp/handlers/stub/handler.go`: **`23` RPC** (`getRepeatSysMsg`, `getHeadline`, `closeAuction`, `getCharStateClient`, `fixFlyState`, `addMail`, `getMail`, `auctionSearch`, `submitAddict`, `callGm`, `shopClosePanel`, `getLimitTimeShop`, `product`, `uc`, `gtg`, `ex`, `gg`, `getGuildInfo`, `getGuildList`, `getDailyOnlineAct`, `getActivityInfo`, `inInstanceMap`, `onlineReport`).
- **Tổng phạm vi chuyển đổi:** **`415` RPC** + hoàn thiện phần `STAT_FEATURE` / tiền tệ `F01–F22` còn thiếu.

### 1.2. Kiểm toán thực tế `STAT_FEATURE` (F01–F22) & Database hiện có
So với tài liệu nghiên cứu tháng 05/2026 (`0000-00-00_00_CURRENCY_FEATURE_MAPPING_RESEARCH.md`), codebase hiện tại đã hoàn thiện nhiều cụm `STAT_FEATURE`, nhưng vẫn còn các khoảng trống cần xử lý trong Master Plan này:

| Nhóm / Feature | Trạng thái Go hiện tại (`0dccf6d`) | Khoảng trống cần hoàn thiện |
|---|---|---|
| **F06 · PRS (Chân Hồn Pet)** | Đã có `handlers/prs` (14 RPC), `bonus_ready=1` | Kiểm toán đồng bộ `realSoulStone`/`realSoulCrystal`/`realSoulWater` + test E2E |
| **F07 · War Sprite (Chiến Hồn)** | Đã có `handlers/warsprite` (6 RPC), `bonus_ready=1` | Kiểm toán đồng bộ `warSprite`/`battleSprite` + test E2E |
| **F09 · Heiyaoshi (Hắc Diệu Thạch)** | Đã có `handlers/heiyaoshi` (4 RPC), `bonus_ready=1` | Kiểm toán đồng bộ `heiyaoshiPoint`/`heiyaoshiPoint2` |
| **F10 · Magic Crystal (Pháp Tinh)** | Đã có `handlers/magiccrystal` (5 RPC), `bonus_ready=1` | Hoàn chỉnh (dùng làm mẫu chuẩn) |
| **F11 · Pet Talent** | Đã có `handlers/pettalent` (9 RPC), `bonus_ready=1` | Kiểm toán chi tiêu `pvePoint` & cấp từ PVE |
| **F12 · Pet Stone** | Đã có `handlers/petstone` (8 RPC), `bonus_ready=1` | Kiểm toán chi tiêu `energyStone` |
| **F14 · Magic Array (`astrology`)** | Đã có `handlers/astrology` (3 RPC), `bonus_ready=1` | Hoàn chỉnh |
| **F15 · Rune** | Đã có `handlers/rune` (8 RPC) | Kiểm toán tích hợp với `Decoration` (`decoSilver`, `runeExp`) |
| **F17 · Train Soul (`soultrain`)** | Đã có `handlers/soultrain` (`trainSoul`), `bonus_ready=1` | Bổ sung luồng đổi/tiêu `mysteryCrystal` |
| **F08 · Monster Heart (Ma Vật Tâm)** | Mới có 3 RPC (`handlers/monsterheart`), `bonus_ready=0` | **Thiếu 5 RPC** trong `onlinecompat` (`openHoleMonsterHeart`, `openHoleMonsterHeartJingang`, `resolveMonsterHeart`, `upgradeMonsterHeartBox`, `upgradeMonsterHeartItem`) + bật công thức cộng chỉ số (`bonus_ready=1`) |
| **F13 · Stone Seal (Ấn Thạch)** | Đã có 7 RPC (`handlers/stoneseal`), `bonus_ready=0` | Bật công thức cộng chỉ số (`bonus_ready=1`) & kiểm toán tiêu `stoneSealPoint` |
| **F14 · Stars (Tinh Bàn)** | Đã có 6 RPC (`handlers/star`), `bonus_ready=0` | Bật công thức cộng chỉ số (`bonus_ready=1`) & kiểm toán luồng `npPnt`/`elementPnt`/`starPnt` |
| **F15 · Decoration (Thời trang/Trang trí)** | `handlers/dress` (19 RPC) | **Thiếu 5 RPC** trong `onlinecompat` (`initDecoratePanel`, `activeDecoShow`, `updateActiveDecoShow`, `addDecoHoleLevelTenTimes`, `changeShowLvl`) + tiêu `decoSilver` |
| **ID 12/13 · Active Pet & Contract Pet** | `bonus_ready=0` | Bổ sung `ensureBuyContractPet` + công thức bonus nếu cần |
| **F02 · Arena PVP / Achilles / 3v3** | `handlers/pk` (7 RPC) | Bổ sung cấp `cbM`, `act`, `threePvpPnt` & cụm PVP Room / Cross PK |
| **F03 · Pet Arena (`petPK_202504`)** | `handlers/petarena` (18 RPC) | Kiểm tra dual-emit `petPK` + `petArenaActPoint` và shop đổi `petPK_202504` |
| **F18 / F19 · Yijie & Rebate/ExPoint** | Wallet only | Gắn nguồn nhận/tiêu khi triển khai Phase 5 & Phase 6 |
| **Baseline Unit Tests đang lỗi sẵn** | 2 package fail khi chạy `go test ./...` | `internal/application/pet` (4 tests stats/skill) và `internal/presentation/rtmp/handlers/chat` (2 tests `onUPP` HP) — sửa đồng bộ ở Phase 2 |

### 1.3. Hạ tầng DB có sẵn (tái sử dụng trực tiếp, không tạo trùng)
- **Schema `player` (`67` bảng):** Đã có sẵn `player.mails`, `player.mail_attachments`, `player.auctions`, `player.auction_bids`, `player.character_items`, `player.character_stat_features`, `player.pet_stat_features`, `player.friends`, `player.friend_requests`, `player.blocks`, `player.marriages`, `player.guilds`, `player.guild_members`, `player.guild_skills`, `player.guild_warehouse`, `player.character_shop_limits`, `player.character_decorations`, `player.character_runes`, `player.character_flyers`, `player.trade_sessions`, `player.trade_items`, `player.trade_logs`...
- **Schema `data` (`99` bảng):** Đã có sẵn `data_tbl_sublimation`, `data_tbl_sublimation_pet`, `data_tbl_creatureh_*`, `data_tbl_deco_*`, `data_tbl_pet_*`, `data_tbl_maze`, `data_tbl_mevent_*`, `data_tbl_answer`, `data_tbl_mytc_*`, `data_tbl_feast`, `data_tbl_plan`, `data_tbl_war_map`, `data_tbl_boss_loot`, `data_tbl_schedule_boss`, `data_tbl_explorer_medal`, `data_tbl_pm_right`, `data_tbl_stat_feature`...

---

## 2. Kiến Trúc Chuẩn & Quy Trình Thực Thi Bắt Buộc

1. **Clean Architecture (`CLAUDE.md`):**
   - `internal/presentation/rtmp/handlers/<feature>/` → `internal/application/<feature>/` → `internal/domain/<feature>/` → `internal/infrastructure/persistence/postgres/`.
   - Đăng ký tại `cmd/gameserver/main.go`.
   - File `.go` **tối đa 300–400 dòng**, **tuyệt đối không có inline comment** (mọi ghi chú/TODO chỉ đặt ở comment đầu file).
   - AMF0 number parse qua `float64`; `iconCode`/`resCode`/`imgCode`/`portraitCode`/`colorCode` ép kiểu `int64`; giữ nguyên tên field/typo của client (`pmJewelExchage`, `serchForGift`, `diaBetesGetAward`, `tripleTownSyncTrunInfo`, `guwushiqiByDenfencer`, `openMWSJEmpolyePanel`, `autoSecretTeasureHuntComplete`, `surepetEquModBind`, ...).
2. **An toàn tiền tệ, vật phẩm & SQL:**
   - Mọi thao tác cộng/trừ tiền tệ đi qua `Character.AddCurrency` / `DeductCurrency` và push `onAddMoney` / `onMinusMoneyNew`.
   - Mọi thao tác vật phẩm đi qua `itemService`; giao dịch đấu giá/mail COD dùng transaction PostgreSQL với `SELECT ... FOR UPDATE`.
   - SQL dài đi qua schema-qualified Postgres functions (`language sql` hoặc `plpgsql`, `security invoker`, `set search_path to ''`) → áp dụng lên `supabase-db` → capture migration bằng `supabase db diff --db-url "$DB_URL" -f <name>` (không viết tay migration, không đặt `INSERT` trong migration).
   - **Đối chiếu dữ liệu `temp/online_client/`:** Khi triển khai các tính năng mới của bản `mch5` (`PSV`, `Skill Gems`, `Magic King`, `Sunken`, `Flop Pass`) nếu schema `data` chưa có bảng tĩnh tương ứng, bắt buộc đối chiếu cấu hình từ `temp/online_client/index.0323b.js` để đảm bảo đúng cấu trúc dữ liệu.
3. **Di chuyển sạch từ `onlinecompat` & `stub`:**
   - Khi một RPC được triển khai thật trong package domain mới (`mail`, `auction`, `wing`, ...), xóa RPC đó khỏi `onlinecompat/*.go` hoặc `stub/handler.go`.
   - `TestOnlineCompatNoDuplicateWithExistingHandlers` bảo đảm 0 trùng lặp giữa `onlinecompat` và các handler khác.
   - Không thêm method mới vào `quietMethods` trong `internal/infrastructure/rtmp/dispatcher.go` khi chưa xác nhận hoạt động thực tế.
4. **Quy trình nghiệm thu mỗi Phase:**
   - `GOARCH=amd64 go vet ./...`
   - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver`
   - `GOARCH=amd64 go test ./...` (và test chuyên sâu package mới) → xuất log vào `logs/build_test_phase<N>_20261216.log`.
   - Rebuild & khởi động lại `mcgame-server` (`docker compose -f docker/docker-compose.yml up -d --build mcgame-server`), kiểm tra health & log sạch lỗi.
   - Xuất báo cáo `docs/FEAT_03_*.md` → `docs/FEAT_08_*.md`, cập nhật `docs/CHANGELOG_FIXES.md`, `docs/PROJECT_KNOWLEDGE_BASE.md` và `docs/memory/*.md`.

---

## 3. Lộ Trình Chi Tiết 6 Phase

### Phase 1 (`FEAT_03`) — Kinh tế, Giao dịch & Túi/Kho cốt lõi (`35` RPC)
- **Mục tiêu:** Hoàn thiện hoàn toàn các dòng lưu chuyển vật phẩm & tiền tệ cơ bản giữa người chơi và hệ thống.
- **RPC chuyển từ `onlinecompat` / `stub`:**
  - **Hòm thư (`handlers/mail` — `9` RPC):** `showMailP`, `addMail` *(stub)*, `getMail` *(stub)*, `checkMailReceiver`, `closeMail`, `delMail`, `delMails`, `setReadDate`, `takeMail`.
  - **Đấu giá (`handlers/auction` — `6` RPC):** `auctionSearch` *(stub)*, `addAuction`, `addAuctionMoreByPM`, `cancelAuction`, `auctionExchange`, `closeAuction` *(stub)*.
  - **Ngân hàng & Túi tạm (`handlers/item` — `5` RPC):** `bagToBank`, `bankSort`, `addAllToBag`, `addSingleItemToBag`, `setTbagDire`.
  - **Shop giới hạn, Đổi thưởng & Vật phẩm tiện ích (`handlers/shop` & `handlers/item` — `15` RPC):** `clickShop`, `shopClosePanel` *(stub)*, `getLimitTimeShop` *(stub)*, `buyLimitTimeItem`, `buyTreasureItemSer`, `buyCritItem`, `exchangeAwardToGoldBind`, `pmCertExchange`, `pmJewelExchage`, `lookFormula`, `treasureTake`, `useFDJ`, `useXLY`, `useXYX`, `onUsePackageByMoney`.
- **Database & Migration:**
  - Tái sử dụng `player.mails`, `player.mail_attachments`, `player.auctions`, `player.auction_bids`, `player.character_items`, `player.character_shop_limits`.
  - Bổ sung Postgres functions cho Mail CRUD/claim COD atomic và Auction create/bid/buyout/cancel với `SELECT ... FOR UPDATE`.
- **Nghiệm thu:** Test unit + concurrency race test (`-race`) cho Mail COD claim và Auction buyout/cancel không nhân đôi vật phẩm hoặc âm tiền.

### Phase 2 (`FEAT_04`) — Nâng cấp Nhân vật, Trang bị & Hoàn thiện `STAT_FEATURE` (`24` RPC + Bonus/Baseline)
- **Mục tiêu:** Hoàn thiện toàn bộ cơ chế nâng cấp trang bị và đóng nốt các khoảng trống của `STAT_FEATURE` (`F06–F17`).
- **RPC chuyển từ `onlinecompat`:**
  - **Trang bị Restrain / Sublime / ChongZhu / QiLing (`handlers/item` — `8` RPC):** `onValidateRestrain`, `onValidateSublime`, `restrainEquip`, `sublimeEquip`, `getChongZhuProp`, `updateChongZhu`, `getQiLingProp`, `updateQiLingProp` (đọc `data_tbl_sublimation`).
  - **Ma Vật Tâm (`handlers/monsterheart` — `5` RPC):** `openHoleMonsterHeart`, `openHoleMonsterHeartJingang`, `resolveMonsterHeart`, `upgradeMonsterHeartBox`, `upgradeMonsterHeartItem` (nối với `monsterheart.Service` từ `FIX_15` + `data_tbl_creatureh_*`).
  - **Trang trí / Deco Show (`handlers/dress` — `5` RPC):** `initDecoratePanel`, `activeDecoShow`, `updateActiveDecoShow`, `addDecoHoleLevelTenTimes`, `changeShowLvl` (nối `data_tbl_deco_*` & `decoSilver`).
  - **Thần Khí / Huy Chương / Tu Luyện (`handlers/magicweapon`, `handlers/medal`, `handlers/character` — `6` RPC):** `magicWeaponAutoRepair`, `levelUpEMedalByGold`, `addPracticeExpBatch`, `transformExpInPanel`, `openMWSJEmpolyePanel`, `startEmployeProcess`.
- **Hoàn thiện `STAT_FEATURE` & Baseline:**
  - Nối công thức cộng chỉ số thực (`bonus_ready=1`) cho `monster_heart`, `stone_seal`, `stars` trong `internal/application/statfeature` và đồng bộ `data.data_tbl_stat_feature`.
  - Bổ sung luồng đổi/tiêu `mysteryCrystal` cho `soultrain` (F17).
  - Sửa 2 bộ unit test đang lỗi nền ở `internal/application/pet` và `internal/presentation/rtmp/handlers/chat`.
- **Nghiệm thu:** Toàn bộ `go test ./...` đạt 100% PASS; nhân vật tăng đúng chỉ số chiến đấu sau khi khảm Ma Vật Tâm / Ấn Thạch / Tinh Bàn / Trang bị Thăng Hoa.

### Phase 3 (`FEAT_05`) — Hệ thống Pet nâng cao, PSV, Cánh/Lông vũ & Ngọc Kỹ Năng (`38` RPC)
- **Mục tiêu:** Hoàn thiện vòng đời Pet nâng cao (`PSV`, `Pet Equip`, `Pet Slots`, `Contract Pet`), hệ thống Cánh/Lông vũ và Ngọc Kỹ Năng.
- **RPC chuyển từ `onlinecompat`:**
  - **PSV Huyết Mạch / Hình Thái (`handlers/pet` — `2` RPC):** `activatePSV`, `changePSVVisible` (lưu `pet_stat_features`/`character_stat_features`, phát broadcast đổi ngoại hình trong scene).
  - **Pet Slots, Trang bị Pet & Khế Ước (`handlers/pet` — `14` RPC):** `petOpenSlots`, `petEquLevelUp`, `petEquModBind`, `petEquModColor`, `petEquModPre`, `restrainPetEquip`, `sublimePetEquip`, `surePetEquModPre`, `surepetEquModBind`, `onValidateRestrainPet`, `onValidateSublimePet`, `elementPet`, `ensureBuyContractPet`, `ppLevelUpPetIcon` (dùng `data_tbl_sublimation_pet`, `data_tbl_pet_contract`).
  - **Cánh & Lông vũ (`handlers/wing` — `19` RPC):** `addWingFeather`, `addWingHole`, `addWingStar`, `changeWingBind`, `changeWingColor`, `changeRMBWingColor`, `changeWingPrefix`, `changeWingRes`, `sureChangeWingBind`, `sureChangeWingPrefix`, `onSureChangeWingColor`, `newWingAdvanced`, `showNewWingPro`, `wingJoin`, `wingSeniorJoin`, `featherDel`, `featherMix`, `featherUpdate`, `getFeatherData`.
  - **Ngọc Kỹ Năng (`handlers/skillgem` hoặc `handlers/item` — `3` RPC):** `skillGemInit`, `skillGemSet`, `skillGemRemove`.
- **Kiểm toán phụ trợ:** Kiểm tra `bonus_ready` cho `active_pet`/`contract_pet` và dual-emit `petPK` (`F03` Pet Arena).
- **Database & Migration:** Nếu bảng cánh/lông vũ và ngọc kỹ năng lưu trong `character_stat_features` hoặc bảng chuyên biệt (`player.character_wings`, `player.character_skill_gems`), tạo migration chuẩn via `supabase db diff`.

### Phase 4 (`FEAT_06`) — Xã hội, Bang hội, Hôn nhân, Sư đồ & Voice Metadata (`48` RPC)
- **Mục tiêu:** Hoàn thiện tương tác cộng đồng, quan hệ nhân vật, kiểm duyệt chat và kênh thoại tổ đội.
- **RPC chuyển từ `onlinecompat` / `stub`:**
  - **Kết bái (`handlers/social` — `2` RPC):** `beginBrother`, `updateBrotherTitle`.
  - **Sư đồ (`handlers/social` — `5` RPC):** `acceptStudent`, `acceptTeacher`, `delTeacher`, `upTeacher`, `confirmTutor`.
  - **Hôn nhân & Lễ đường (`handlers/marriage` — `6` RPC):** `bookWeddingHall`, `cancelWeddingHall`, `enterWeddingHall`, `proposalToSomeOne`, `getMyProposals`, `getProposalsRank`.
  - **Bạn bè, Bang hội, Tặng quà & Kiểm duyệt (`handlers/social`, `handlers/guild`, `handlers/chat`, `handlers/character`, `handlers/stub` — `32` RPC):** `refuseToAddFriend`, `getFriendOnlList`, `changeCard`, `inviteToMyGuild`, `getGuildInfo` *(stub)*, `getGuildList` *(stub)*, `inviteReturned`, `quickInvite`, `sureInvite`, `submitInviter`, `sendGiftTo`, `serchForGift`, `assassinate`, `voteForShowTime`, `guwushiqiByDenfencer`, `updateDefencerMobai`, `banChatByPlayer`, `releaseChat`, `checkPlayerIsBaned`, `setCustomTitle`, `changeNameFree`, `changeColor`, `npcScriptSend`, `updateTeamFlyState`, `verifyAuthentication`, `callGm` *(stub)*, `submitAddict` *(stub)*, `getCharStateClient` *(stub)*, `fixFlyState` *(stub)*, `getRepeatSysMsg` *(stub)*, `getHeadline` *(stub)*, `onlineReport` *(stub)*.
  - **Voice Chat (`handlers/voice` hoặc `handlers/chat` — `3` RPC):** `voiceJoin`, `voiceLeave`, `voiceMsgUpload` (lưu metadata/blob tạm trên Redis/memory theo group ID và broadcast `onVoiceMembers`).
- **Database & Migration:** Bổ sung bảng `player.brotherhoods`, `player.wedding_bookings` (hoặc mở rộng `player.marriages`), `player.chat_mutes` qua Postgres functions + `supabase db diff`.

### Phase 5 (`FEAT_07`) — Phụ bản, Boss, PvP, Sunken & Magic King (`84` RPC)
- **Mục tiêu:** Hoàn thiện toàn bộ luồng chiến đấu nhóm/liên server, Boss Thế Giới, Huyết Chiến, Đảo Chìm (`Sunken`) và Ma Vương (`Magic King`).
- **RPC chuyển từ `onlinecompat` / `stub`:**
  - **Combat, Túi máu & Buff (`handlers/combat`, `handlers/buff`, `handlers/stub` — `11` RPC):** `battleRoundReady`, `battleEscaped`, `autoBattleByRandom`, `bloodBagInfo`, `buyBloodBag`, `coverLongBuff`, `inInstanceMap` *(stub)*, `ex` *(stub)*, `gg` *(stub)*, `gtg` *(stub)*, `uc` *(stub)*.
  - **World Boss (`handlers/worldboss` — `6` RPC):** `wbAutoBattle`, `wbBattleCheck`, `wbLeaveMap`, `wbReliveNow`, `wbStrongBattle`, `takeWbAward`.
  - **Bloody Battle (`handlers/bloodybattle` — `4` RPC):** `getBloodyBattleInfo`, `getBBPersonalScore`, `bbLeaveScene`, `bbTransToSafe`.
  - **Dota & Trials & Nine Floor / HMT / Adv (`handlers/instance` — `15` RPC):** `dotaGotoMap`, `dotaPlayerVSNPC`, `trialsStart`, `trialsOut`, `trialsAwardTake`, `trialsFirstKillAwardTake`, `trialsTimerAward`, `attachThisFloorBoss`, `getNineBossAward`, `endHMTXLRoom`, `getHMTAward`, `enterAdvRoom`, `onResetHMTProgress`, `startWatch`, `dxdRegister`.
  - **PVP Room, Cross PK & Cross Contention (`handlers/pk`, `handlers/crosspk` — `35` RPC):** `initPVPRoom`, `createPVPRoom`, `leavePVPRoom`, `leftPVPGroup`, `addPVPGroup`, `PVPKickByLeader`, `readyOrStartPVP`, `quickEnterRoom`, `updatePVPGroupLimit`, `updatePVPGroupPass`, `getLastPVPRank`, `getCrossBattleRank`, `applyReplayInfoByBid`, cụm `crossPK*`, `teamCrossPK*`, cụm `crossContention*`, `getCrossContention*`, `minusMoneyForCrossContention` + cấp `cbM`, `act`, `threePvpPnt` (`F02`).
  - **Sunken (`handlers/sunken` — `4` RPC):** `sunkenGetData`, `sunkenEnter`, `sunkenLeave`, `sunkenTopAwardTake`.
  - **Magic King (`handlers/magicking` — `9` RPC):** `magicKingGetData`, `magicKingEnroll`, `magicKingGetAward`, `magicKingMobai`, `magicKingPractice`, `magicKingPracticeQuit`, `magicKingReplay`, `magicKingSaveFormation`, `magicKingTransport`.
- **Database & Migration:** Lưu BXH & replay vào `player.magicking_entries`, `player.sunken_seasons` (hoặc state table chuẩn); lưu ý test phòng chống SQLi với các bộ lọc tìm phòng/BXH.

### Phase 6 (`FEAT_08A` / `FEAT_08B` / `FEAT_08C`) — Hoạt động, Mini-games, Mê cung, Tầm bảo & Nhiệm vụ tự động (`~186` RPC, chia 3 đợt)
- **Mục tiêu:** Chuyển đổi nốt toàn bộ hệ thống giải trí, mê cung, tầm bảo, tự động hóa nhiệm vụ và chuỗi sự kiện định kỳ ra khỏi `onlinecompat`/`stub`, chia làm 3 đợt để dễ kiểm soát:
  - **Phase 6A (`FEAT_08A`) — Mê cung, Tầm Bảo & Tự Động Nhiệm Vụ (`44` RPC):**
    - **Mê cung (`handlers/maze` — `14` RPC):** `enterMaze`, `mazeLeave`, `getMazeData`, `getMazeLottery`, `getMazePreDate`, `getMazeShopItem`, `answerMazeQuestion`, `buyMazeShopItem`, `mazeBuyRecoverNum`, `mazeBuySkipNum`, `mazeConfirm`, `mazeDrop`, `mazeSkip`, `refreshMaze` (đọc `data_tbl_maze`, `data_tbl_mevent_*`).
    - **Tầm Bảo Bí Ẩn (`handlers/sth` — `18` RPC):** `SecretTreasureHuntGo`, `SecretTreasureHuntGoXY`, `autoPlaySecretTreasureHunt`, `AutoPlaySecretTreasureHuntLiJi`, `autoSecretTeasureHuntComplete`, `stopAutoPlaySecretTreasureHunt`, `afterSTHPlayerStop`, `getSecretTreasureHuntData`, `getSecretTreasureHuntLiJiGold`, `getSTHScoreRank`, `getSTHSpeedRank`, `STHCancelTrip`, `STHForHelp`, `setSTHIfCheck`, `buySecTreaHuntSZ`, `friendSecTreaHuntJiechu`, `getTreaHuntJiechuGold`, `SecTreaHuntGoldJiechu`.
    - **Auto Task & Task Sweep (`handlers/quest` — `12` RPC):** `autoTaskStart`, `autoTaskCancel`, `autoTaskComplete`, `autoTaskCompleteByGold`, `autoTaskGetAward`, `initTaskSweepPanelByClient`, `taskFinishByGold`, `taskSweepCancel`, `taskSweepEnd`, `taskSweepLeftTimeCheck`, `taskSweepSure`, `getTaskBattleTime`.
  - **Phase 6B (`FEAT_08B`) — Mini-games (`46` RPC):**
    - **Mini-games (`handlers/minigame` — `46` RPC):** Duiduipeng (`5`), Sudoku (`4`), SmallGame (`4`), HorseRace (`4`), Monopoly (`3`), Diabetes (`5`), Wasteland (`4`), XCDS (`7`), TripleTown (`4`), Hula (`1`), Quiz/MQDT (`8`, dùng `data_tbl_answer`), `startGame`.
  - **Phase 6C (`FEAT_08C`) — Flop Pass, Sự kiện, Vòng quay & Phúc lợi (`~96` RPC):**
    - **Flop Pass (`handlers/activity` — `6` RPC):** `getFlopPassConf`, `flopCard`, `flopDelBoss`, `flopReborn`, `freshCharFlopPassItemByClient`, `takeFlopRankAward` (đối chiếu cấu hình trong `temp/online_client/`).
    - **Sự kiện, Vòng quay, Phúc lợi & Tiện ích (`handlers/activity`, `handlers/lotto`, `handlers/stub` — `~90` RPC):** Lottery/LuckDraw/WaWa/Anniversary (`15`), JuHuaSuan (`3`), ManagePlan (`2`), ManJiuJian (`4`), MonthWelfare (`9`), RebateEveryday (`2`), MoJin (`3`), Groupon (`2`), Wishes (`3`), MYTC (`3`), TXKC (`6`), MCZD (`5`), Consume/Feast/Return/RedEnvelope/TreasureBowl/ExtractCard/HappyFrontLine/PPCHES/DragonBall (`25`), `getDailyOnlineAct` *(stub)*, `getActivityInfo` *(stub)*, `product` *(stub)*.
- **Nghiệm thu cuối cùng:** `onlinecompat/` và `stub/` trống, toàn bộ 415 RPC chạy logic thật có persistence + unit test.

---

## 4. Bảng Theo Dõi Tiến Độ Tổng Thể (Master Checklist)

| Giai đoạn | Tên Phase | Số RPC mục tiêu | Báo cáo | Trạng thái |
|---|---|---|---|---|
| **Giai đoạn 0** | Backup toàn diện & Master Plan | Baseline (`415` compat/stub) | `BACKUP_MANIFEST.txt` + Plan này | **Hoàn thành** |
| **Phase 1** | Kinh tế, Giao dịch & Túi/Kho cốt lõi | `35` RPC | [`docs/FEAT_03_ECONOMY_MAIL_AUCTION_BANK.md`](../FEAT_03_ECONOMY_MAIL_AUCTION_BANK.md) & [`build_test_phase1_20261216.log`](../../logs/build_test_phase1_20261216.log) | **Hoàn thành** |
| **Phase 2** | Nâng cấp Nhân vật, Trang bị & `STAT_FEATURE` | `24` RPC + bonus + fix 2 tests | [`docs/FEAT_04_EQUIP_AND_STAT_FEATURES.md`](../FEAT_04_EQUIP_AND_STAT_FEATURES.md) & [`build_test_phase2_20261216.log`](../../logs/build_test_phase2_20261216.log) | **Hoàn thành** |
| **Phase 3** | Pet nâng cao, PSV, Cánh & Ngọc Kỹ Năng | `38` RPC + `bonus_ready` + F03 | [`docs/FEAT_05_PET_PSV_WING_SKILLGEM.md`](../FEAT_05_PET_PSV_WING_SKILLGEM.md) & [`build_test_phase3_20261216.log`](../../logs/build_test_phase3_20261216.log) | **Hoàn thành** |
| **Phase 4** | Xã hội, Bang hội, Hôn nhân, Sư đồ & Voice | `48` RPC | [`docs/FEAT_06_SOCIAL_MARRIAGE_VOICE.md`](../FEAT_06_SOCIAL_MARRIAGE_VOICE.md) & [`build_test_phase4_20261216.log`](../../logs/build_test_phase4_20261216.log) | **Hoàn thành** |
| **Phase 5** | Phụ bản, Boss, PvP, Sunken & Magic King | `85` RPC | [`docs/FEAT_07_PVE_BOSS_PVP_SUNKEN_MAGICKING.md`](../FEAT_07_PVE_BOSS_PVP_SUNKEN_MAGICKING.md) & [`build_test_phase5_20261216.log`](../../logs/build_test_phase5_20261216.log) | **Hoàn thành** |
| **Phase 6A** | Mê cung, Tầm bảo & Tự động nhiệm vụ | `44` RPC | [`docs/FEAT_08A_MAZE_STH_AUTOTASK.md`](../FEAT_08A_MAZE_STH_AUTOTASK.md) & [`build_test_phase6a_20261216.log`](../../logs/build_test_phase6a_20261216.log) | **Hoàn thành** |
| **Phase 6B** | Mini-games giải trí | `52` RPC *(46 gốc + 6)* | [`docs/FEAT_08B_MINIGAMES.md`](../FEAT_08B_MINIGAMES.md) & [`build_test_phase6b_20261216.log`](../../logs/build_test_phase6b_20261216.log) | **Hoàn thành** |
| **Phase 6C** | Flop Pass, Sự kiện, Vòng quay & Phúc lợi | `93` RPC *(90 compat + 3 stub)* | [`docs/FEAT_08C_EVENTS_LOTTERY_WELFARE.md`](../FEAT_08C_EVENTS_LOTTERY_WELFARE.md) & [`build_test_phase6c_20261216.log`](../../logs/build_test_phase6c_20261216.log) | **Hoàn thành** |
| **Giai đoạn 3–6** | Kiểm toán Stub/RateLimit, `data_tbl_*`, Asset H5, E2E & `-race` | `0` compat / `0` stub + `17` pkg `-race` | [`docs/FEAT_09_FINAL_AUDIT_STUBS_GAMEDATA_AND_E2E.md`](../FEAT_09_FINAL_AUDIT_STUBS_GAMEDATA_AND_E2E.md) & [`final_audit_phase5_6_20261216.log`](../../logs/final_audit_phase5_6_20261216.log) | **Hoàn thành** |
| **Giai đoạn 7** | Tối ưu Hiệu năng, Bộ nhớ & Dung lượng (`FEAT_10`) | `GOMEMLIMIT` + Pool + Index/TTL + Gzip + `.sql.gz` | [`docs/FEAT_10_PERFORMANCE_AND_STORAGE_OPTIMIZATION.md`](../FEAT_10_PERFORMANCE_AND_STORAGE_OPTIMIZATION.md) & [`build_test_feat10_20261216.log`](../../logs/build_test_feat10_20261216.log) | **Hoàn thành** |
