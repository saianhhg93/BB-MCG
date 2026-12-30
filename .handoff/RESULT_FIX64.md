# RESULT `FIX_64` — Phần 0 (`G9`, `G10`)

- **Commit cục bộ:** `c5965269` (`fix(guild): FIX_64 part 0 - scan 19 guild cols and rebuild building flow`, **KHÔNG `git push`**).
- **Phạm vi:** Chỉ thực thi **Phần 0** theo `.handoff/TASK_FIX64.md`. Chưa làm Phần A, B, C, D, E; không nạp SQL vào bang `Test`.
- **Trạng thái bang ID `1` (`Test`):** Giữ nguyên (`level=1, experience=0, funds=0, population=1, buildings='{}'`).

## 1. Thay đổi chính

1. **Sửa `scanGuild` đọc đủ 19 cột (`G9`):**
   - `internal/infrastructure/persistence/postgres/guild_repository.go`: thêm hằng `guildSelectColumns` liệt kê đủ 19 cột, đổi 3 truy vấn `get_guild_by_*` từ `select *` sang danh sách cột cố định, `scanGuild` quét cột thứ 19 (`buildings`) qua hàm dùng chung `decodeGuildBuildings`.
   - `internal/infrastructure/persistence/postgres/guild_building_repository.go` (56 dòng): chứa `decodeGuildBuildings` và `CompleteGuildBuilding`.
   - `internal/infrastructure/persistence/postgres/guild_repository_extra.go`: dùng lại `decodeGuildBuildings` trong `GetGuildBuildings`.
   - `internal/application/guild/service_guild_helpers.go`: bỏ lượt gọi trùng `GetGuildBuildings` trong `enrichGuild`, đảm bảo `guildItem.Buildings` không `nil`.

2. **Hàm SQL nguyên tử & migration (`G10`):**
   - `supabase/migrations/20261225162737_fix64_complete_guild_building.sql`: thêm `player.complete_guild_building(...)` khoá dòng `player.guilds` và `player.guild_warehouse` (`FOR UPDATE`), kiểm tra `expected_tid` (chống bấm hoàn thành 2 lần), kiểm tra tiền/EXP/nguyên liệu `2026, 2027, 2039`, trừ kho (xoá ô hết hoặc giảm `stack_count`) và cập nhật `buildings`/`level` trong một bước duy nhất.
   - Đã chạy `supabase db diff` và cắt bỏ 4 hàm `public.*` lệch sẵn không liên quan để file migration chỉ chứa `player.complete_guild_building`.
   - Đã smoke-test trong `BEGIN ... ROLLBACK` trên `supabase-db` (đạt cả 5 kịch bản: xây miễn phí, gọi lặp `slot_state_changed`, thiếu tiền `insufficient_funds`, thiếu nguyên liệu `insufficient_materials`, trừ đa ô kho `2026`+`2039`); `ROLLBACK` giữ nguyên bang `1`.

3. **Viết lại luồng công trình bang (`G10`):**
   - `internal/gamedata/cache.go`, `internal/gamedata/manager.go`: thêm `GetAllBuildings()`.
   - `internal/domain/guild/extras.go`, `internal/application/guild/service.go`, `internal/application/guild/service_guild_management.go`: thêm `BuildingSlotChange`, `CompleteBuildingRequest`, `CompleteBuildingResult`, `ErrInsufficientMaterials`, `ErrInvalidBuildingState`, `CompleteGuildBuilding`.
   - `internal/presentation/rtmp/handlers/guild/buildings.go` (73 dòng): bỏ `guildBuildingAssignments`; bản đồ chỉ hiện `g.Buildings` và công trình đang xây, thống nhất `id = 160 + extendId`.
   - `internal/presentation/rtmp/handlers/guild/build_rpc.go` (255 dòng): `clickBuild` bỏ qua `type` client gửi, đẩy `onExtBuildFuncList` (ô trống) hoặc `onGuildBuildFuncList` (công trình), trả `Xây dựng`/`Nâng cấp`/`Tiến độ` cho `Rank <= 2`; `execBuildFunc` đẩy `onShowNewBuildManager`, `onShowUpgradeManager`, `onShowBuildProgress`, `onShowBuildInfo`, cùng `showGuildWarehouse`/`showDonatePanel`/`showGuildSkillPanel`.
   - `internal/presentation/rtmp/handlers/guild/build_validation.go` (213 dòng): kiểm tra đất trống chỉ xây cấp 1, nâng cấp đúng cấp kế tiếp cùng `code_name`, `num_limit`, `pre_building` (cấp cao hơn cùng họ được tính là đủ), và kiểm tra tài nguyên (EXP, tiền, nguyên liệu `2026/2027/2039`).
   - `internal/presentation/rtmp/handlers/guild/construction_rpc.go` (399 dòng) & `construction_helpers.go` (65 dòng): tách `buildStates` theo `(GuildID, ExtendID)`; phát sóng chỉ trong bang sở hữu; `onCreateBuild` (`tid=10`, `buildState=targetTID`) khi xây mới, `reloadBuild` (giữ `tid` cũ, `buildState=targetTID`) khi nâng cấp; `onCancelCreate` (`{bid, ext}`) / `onCancelUpgrade` (`{bid}`) khi huỷ; khoá `Finishing` chống double-complete; đẩy lại `onDelGuildSlot` / `onUpGuildSlotStackNum` khi trừ kho.
   - `internal/presentation/rtmp/handlers/guild/helpers.go`: bổ sung map lỗi `ErrInsufficientPermission`, `ErrInsufficientMaterials`, `ErrInvalidBuildingState`.
   - Ghi chú thiết kế: `ConstructBuild` chỉ kiểm tra điều kiện cấu trúc (quyền, cấp, `num_limit`, `pre_building`), còn tài nguyên (EXP, tiền, nguyên liệu) kiểm tra tại `FinishCreate`/`FinishUpgrade` để đúng với `GuildBuildProcess.as` và bước test 4 trong §4b (mở bảng tiến độ Nhà cấp 1 khi bang `Test` chưa có tài nguyên rồi bấm huỷ).

## 2. Kiểm chứng

- `gofmt -w`: sạch trên toàn bộ file Phần 0.
- Độ dài file mới/viết lại: tất cả `<= 400` dòng (`guild_building_repository.go`: 56, `guild_repository_test.go`: 122, `build_validation.go`: 213, `build_rpc.go`: 255, `buildings.go`: 73, `construction_rpc.go`: 399, `construction_helpers.go`: 65, `buildings_fix64_helpers_test.go`: 339, `buildings_fix64_test.go`: 221).
- `GOARCH=amd64 go vet ./...`: **PASS** (0 lỗi).
- `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1 ./internal/gamedata ./internal/domain/guild ./internal/application/guild ./internal/infrastructure/persistence/postgres ./internal/presentation/rtmp/handlers/guild` (kèm `MCGAME_TEST_DB_URL` đọc trực tiếp bang `1` `Test`): **PASS** toàn bộ (`TestScanGuild_All19Columns`, `TestGuildRepository_LiveScanGuild1`, `TestFIX64Part0_EmptyMapMenusAndRules`, `TestFIX64Part0_IsolationCancelResourcesAndConcurrentFinish`).
- `GOARCH=amd64 go test -p 4 -count=1 ./...`: **PASS** toàn bộ repo.
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: build & start thành công (92 bảng / 177.912 bản ghi, lắng nghe `1935/8080/8081`, không có lỗi khởi động).

## 3. Bước tiếp theo (dừng chờ test trong game)

Mời bạn vào game (cả Flash và H5) với bang `Test` kiểm tra 4 mục trong §4b:
1. Đăng nhập, mở được bảng bang.
2. Vào lãnh địa bang (NPC `949`): đủ 11 ô đất trống. Xây **Đại sảnh cấp 1** rồi **Kho cấp 1** (miễn phí). Thoát ra vào lại bản đồ vẫn còn.
3. Bấm NPC `1069` kiểm tra nhận/trả 1 vòng **Nhiệm Vụ Bang Hội**.
4. Bấm xây **Nhà cấp 1**: bảng tiến độ hiện đúng tên và giá (`192.000` EXP, `60.000` tiền, `300` thường, `100` đặc biệt), nút hoàn thành bị khoá; bấm huỷ thì ô trở lại đất trống.

## 4. Đợt sửa 3 lỗi khi test Phần 0 trên Flash

- **Commit cục bộ:** `646ee875` (`fix(guild): FIX_64 part 0 - wire build NPCs, restore SWF anchors, fix onDelCharactorSlot`, **KHÔNG `git push`**).
- **Trạng thái bang ID `1` (`Test`):** Vẫn giữ nguyên (`level=1, experience=0, funds=0, population=1, buildings='{}'`).

### 4.1. Nguyên nhân & cách sửa

1. **Lỗi 1 — Flash crash `onShowBuildInfo` `Error #1009` & không xây được qua NPC biển báo:**
   - **Nguyên nhân:** `BuildingView.as:112` để rỗng `mouseDownHandler`, nên trên Flash người chơi tương tác bằng 11 NPC `type=18` (`1095..1105`, mỗi NPC có `qid=extendId` `1..11`). Code cũ ở `npc/guild_building.go` + `npc_script.go:473-489` chỉ hardcode 3 NPC (`1098`, `1099`, `1102`), làm `startConstruction` chỉ return `10` mà không đẩy `onShowNewBuildManager`, và đẩy `onShowBuildInfo(169)` cho ô trống số 9 (`view._bDict[169] == null`).
   - **Sửa:**
     - Thêm `internal/presentation/rtmp/handlers/guild/build_npc_bridge.go` (215 dòng): xử lý động `BuildNPCMenu`, `ExecBuildNPCScript`, `ActiveBuildExtIDs` theo đúng trạng thái từng ô đất và quyền (`Rank <= 2`). Không bao giờ đẩy `onShowBuildInfo`/`onShowUpgradeManager`/`onShowBuildProgress` nếu ô đất chưa ở trạng thái hợp lệ (báo `"a"` tiếng Việt thay thế).
     - Cập nhật `internal/presentation/rtmp/handlers/npc/{handler,guild_building,npc_click,npc_script}.go` để nhận mọi NPC `type=18` theo `npcTpl.Qid` và bỏ các nhánh hardcode cũ.
     - Cập nhật `internal/presentation/rtmp/handlers/scene/{handler,world}.go` gửi kèm `bState` (`0`/`1`) và `resCode` (`2060090000100`/`2060090000101`) cho NPC `type=18` trên map `49`.
     - Nối `npcHandler.SetGuildBuildingBridge(guildHandler)` và `sceneHandler.SetGuildBuildStateProvider(guildHandler)` trong `cmd/gameserver/main.go`.

2. **Lỗi 2 — Lệch hình NPC *Công Trình Bang Hội* trên map `49`:**
   - **Nguyên nhân:** Hai file SWF `NPC_FUNC_000100.swf` (`25582dea19a2f87000e3792966a25a7f`) và `NPC_FUNC_000101.swf` (`c387eb850b7b200e088d7ad93264ab0b`) chỉ có tag `DoABC` stub `287` byte thiếu `midX`, `headY`, `footY`, `dir`, khiến `CreatureView.setPosSprite()` tính `-undefined = 0` và lệch biển báo so với nhãn tên.
   - **Sửa:** Phục hồi tag `DoABC` `5.202` byte từ `NPC_FUNC_000057.swf` (giữ nguyên bitmap `DefineBitsLossless2` `106×121` và `SymbolClass` `GameResInst`), vá đúng tọa độ neo theo `DefineShape`:
     - `NPC_FUNC_000100.swf`: `midX=98, headY=35, footY=156` (`5e0c2462680c5e15242368155e19259c016819`).
     - `NPC_FUNC_000101.swf`: `midX=98, headY=38, footY=159` (`5e0c2462680c5e15242668155e19259f016819`).
     - Đã kiểm tra giải nén, duyệt đủ `783` tag tới `End` (`0`). *(Lưu ý khi test: xoá cache trình duyệt/Flash để tải lại 2 file SWF mới.)*

3. **Lỗi 3 — Flash crash `onDelCharactorSlot` `Error #1010` khi trả Nhiệm Vụ Bang Hội:**
   - **Nguyên nhân:** `consumeCollectObjectiveItems` (`internal/application/quest/service.go`) không gắn `"id": change.Item.ID`, và `internal/presentation/rtmp/handlers/quest/lifecycle.go:245` chỉ gửi **1** tham số `sid` thay vì **2** tham số `(float64(itemID), float64(sid))` — là điểm gọi 1 tham số duy nhất trong toàn bộ codebase.
   - **Sửa:** Bổ sung `"id": change.Item.ID` trong `internal/application/quest/service.go`; tách helper `sendConsumedItemCallbacks` trong `internal/presentation/rtmp/handlers/quest/lifecycle.go` kiểm tra `itemID > 0 && sid > 0` và gửi đủ 2 tham số `(float64(itemID), float64(sid))`.

### 4.2. Kiểm chứng đợt sửa

- `gofmt -w`: sạch trên toàn bộ file sửa/thêm.
- Test mới: `TestFIX64Part0_BuildNPCBridge` (`build_npc_bridge_test.go`, 95 dòng) và `TestFinishQuest_OnDelCharactorSlotSendsTwoArgs` (`lifecycle_del_slot_test.go`, 56 dòng).
- `GOARCH=amd64 go vet ./...`: **PASS**.
- `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1 ./internal/presentation/rtmp/handlers/guild ./internal/presentation/rtmp/handlers/npc ./internal/presentation/rtmp/handlers/scene ./internal/presentation/rtmp/handlers/quest ./internal/application/quest`: **PASS**.
- `GOARCH=amd64 go test -p 4 -count=1 ./...`: **PASS** toàn bộ repo.
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`: build & khởi động sạch.


---

## 5. Đợt 1 — Phần A, B, C (`G1–G7`, `N1`, `N2`)

- **Ngày hoàn thành:** 2026-12-26
- **Nền:** `6490b14f` (`FIX_65` PASS) → **HEAD:** `09a4bbdc` (**KHÔNG `git push`**)
- **Phạm vi:** Đúng Đợt 1 (Phần A, B, C + `N1`, `N2`). Không làm Đợt 2 (`D`, `E`). Không nạp SQL vào bang `1` (`Test`).
- **Trạng thái bang ID `1` (`Test`) sau hoàn tất:** `1|Test|1|0|0|{"4": 5, "10": 2}` (nguyên vẹn).

### 5.1. Commit cục bộ (`6490b14f..09a4bbdc`)

| Phần | Commit | Nội dung |
|---|---|---|
| **A** | `a6e54195` | `feat(guild): FIX_64 part A - guild EXP loop rewards, unified contribution sync, and main hall levelup` |
| **B** | `73c121dd` | `feat(guild): FIX_64 part B - guild skill development rules, private skill payload, and N1/N2` |
| **C** | `09a4bbdc` | `feat(skill): FIX_64 part C - addGuildSkill/improveGuildSkill RPCs and block G3 bypass` |

### 5.2. Thay đổi chính

#### Phần A — EXP bang, cống hiến thống nhất, cấp bang (`G1`, `G6`, `G7`)
- **Migration:** `supabase/migrations/20261226121500_fix64_guild_resources_and_skills.sql`
  - `player.add_guild_resources(p_guild_id, p_exp_delta, p_funds_delta)` — cộng/trừ nguyên tử (đã alias `g` tránh xung đột cột `experience`/`funds` trong `RETURNING`).
  - `player.develop_guild_skill(p_guild_id, p_skill_id, p_skill_level, p_family_skill_ids, p_money_cost, p_exp_cost)` — khoá dòng `player.guilds FOR UPDATE`, kiểm cấp bang, thứ tự cấp kế tiếp trong họ, số dư, trừ tài nguyên và lưu `player.guild_skills` cùng 1 bước.
  - Đã smoke-test cả 2 hàm trong `BEGIN ... ROLLBACK` (đạt: `add_res_1`, `add_res_2`, `dev_skip_lv2`, `dev_lv1_ok`, `dev_lv1_dup`, `dev_lv2_low_glv`, `dev_lv2_ok`), **và** `supabase db diff --schema player` trả **`No schema changes found`**.
- **Repository & Service:** thêm `internal/infrastructure/persistence/postgres/guild_skill_repository.go` (`39` dòng) và `internal/application/guild/contribution.go` (`168` dòng) chứa hàm chuẩn duy nhất `AdjustMemberContribution` / `SpendMemberContribution` (có khoá `contribLocks sync.Map` theo từng nhân vật chống race khi cộng song song), cùng `SyncMemberContributionDelta` cho đường cộng tiền tệ `20`/`21` in-memory ở `quest`/`item` không bị cộng đôi. Khi trừ luôn truyền `p_total = 0` và số âm vào `player.add_guild_member_contribution` (không dùng `set_guild_member_contribution`).
- **Thưởng Nhiệm Vụ Bang Hội (Loop 2):** thêm `internal/application/quest/guild_loop_rewards.go` (`38` dòng: `4.000×k` EXP bang, `2.500×k` tiền bang, `200×k` cống hiến cá nhân; tổng 15 vòng `480.000 / 300.000 / 24.000`), nối trong `loop_completion.go` qua `GuildMembership.GrantGuildLoopReward`; `handlers/quest/lifecycle.go` đẩy `onUpdateGuildNumProp` (`type` `4`/`3`) cho cả bang, `onUpdatePerNumProp` (`type` `2`) và `onUPP` cho người trả nhiệm vụ.
- **Chặn `guildLevelUp` giá rẻ (`G7`, Q6):** `UpgradeGuildLevel` trả `ErrGuildLevelUpViaMainHall` (`"Hãy nâng cấp Đại sảnh trong lãnh địa bang"`), handler gửi qua callback `"a"` và không trừ tiền. `finishUpgrade` Đại sảnh giữ nguyên đường `CompleteGuildBuilding` (đặt cấp bang = cấp Đại sảnh, không thu 2 lần).

#### Phần B — Bang mở kỹ năng (`G4`, `G5`) + `N1`, `N2`
- Thêm `internal/domain/guild/skills.go` (`35` dòng: `use_env = 4`, cấp `1..6`, Học viện `BUILD100004`, khoá 4 họ `SKILL534701..535001` theo Q4).
- Thêm `internal/application/guild/service_guild_skill_dev.go` (`132` dòng) kiểm đủ điều kiện: thuộc bang, `Rank <= 2`, `use_env = 4`, cấp `1..6`, không hậu tố `NO`, không thuộc 4 họ khoá, đã có Học viện (`BUILD100004`), `guild.Level >= skill.Level`, đúng cấp kế tiếp, đủ EXP/tiền bang; trừ & lưu nguyên tử qua `player.develop_guild_skill`.
- `DevelopSkill` handler gửi thông báo tiếng Việt qua `"a"` khi lỗi; khi thành công phát sóng `onGuildSkillDeveloped` và `onGuildPropertyRefresh`.
- **Tách payload (`G4`):** `getGuildPrivateSkillData` trả thẳng `{id: 1}`; `buildGuildSkillPanelPayload` giữ `{gid, skillDevData}` cho `onShowGuildSkillPanel`.
- **`N1`:** `ExecBuildFunc` (`build_rpc.go`) kiểm tra `bid > 160` và `buildingHasFunc` trước khi mở Kho, Quyên góp, Kỹ năng bang.
- **`N2`:** Đã xoá `SaveGuildBuilding` (`service_guild_management.go`), `GetGuildBuildings` và `SetGuildBuildings` (`service.go`, `guild_repository_extra.go` và các mock repo).

#### Phần C — Học & nâng cấp kỹ năng bang (`G2`, `G3`)
- **Chặn `G3`:** `validateNormalSkillRequest` (`internal/application/skill/service.go`) từ chối `int(template.UseEnv) == 4` với `pkgerrors.ErrInvalidInput` (chặn đủ 130 ID kỹ năng bang trên cả `LearnSkill` và `UpgradeSkill`).
- Thêm `internal/application/skill/guild_skill.go` (`231` dòng): `AddGuildSkill` (chỉ cấp 1), `ImproveGuildSkill` (chỉ cấp kế tiếp, thay dòng `character_skills` cũ), kiểm đủ điều kiện trên server, dùng `int64` cho EXP (`5.107.360.307` ở *Pet Nhanh Nhẹn* cấp 6), trừ rồi mới ghi (lỗi hoàn đủ cả cống hiến ở 2 nơi với `countInTotal = false`), khoá `guildSkillLocks sync.Map` theo nhân vật.
- Thêm `internal/presentation/rtmp/handlers/combat/guild_skill.go` (`83` dòng), đăng ký `addGuildSkill` và `improveGuildSkill` ở `handlers/combat/handler.go` (trả `true`/`false`, tái sử dụng `sendSkillStateUpdate` + `pushSkillCharacterRefresh`), cập nhật `skill_callbacks.go` đẩy kèm `guildContrib`/`donateContrib` trong `onUPP`, nối `guildSkillAdapter` trong `cmd/gameserver/main.go`.
- **Xác nhận `quietMethods` / `ws_notify_rpcs.go`:** không có `addGuildSkill` hay `improveGuildSkill`.
- Bổ sung `Update` cho `internal/testsupport/memrepo/skills.go`.

### 5.3. Kiểm chứng & build

- **`gofmt` (các file `FIX_64` Đợt 1):** sạch.
- **Độ dài file mới (`<= 400` dòng):**
  - `guild_skill_repository.go`: `39` | `contribution.go`: `168` | `fix64_part_a_test.go`: `192`
  - `guild_loop_rewards.go`: `38` | `guild_loop_fix64_test.go`: `26` | `skills.go`: `35`
  - `service_guild_skill_dev.go`: `132` | `skills_fix64_part_b_test.go`: `170`
  - `guild_skill.go` (app): `231` | `guild_skill_fix64_part_c_test.go` (app): `379`
  - `guild_skill.go` (handler): `83` | `guild_skill_fix64_part_c_test.go` (handler): `116`
- **`GOARCH=amd64 go vet ./...`:** **PASS** (`VET ALL OK`).
- **`GOARCH=amd64 go test -p 4 -count=1 ./...`:** **PASS** toàn bộ repo (gồm `FIX_63`: `domain/classpassive`, `application/classpassive`, `application/skillgem`).
- **`GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1` (9 gói đã sửa):** **PASS** toàn bộ:
  - `internal/application/guild`, `internal/application/quest`, `internal/application/skill`, `internal/application/item`, `internal/infrastructure/persistence/postgres`, `internal/presentation/rtmp/handlers/guild`, `internal/presentation/rtmp/handlers/quest`, `internal/presentation/rtmp/handlers/combat` (`internal/domain/guild`: no test files).
- **`mcgame-server` rebuild:** `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` thành công, khởi động sạch, bang `1` (`Test`) giữ nguyên `1|Test|1|0|0|{"4": 5, "10": 2}`.


---

## Mục 9.1 — Công thức bắt pet mới & 4 khóa `rate_tuning` (2026-12-26)

- **Commit cục bộ:** `27409984` (`feat(combat): FIX_64 9.1 - new pet catch formula, 4 tuning keys, N3 cleanup`) — **không** `git push`.
- **Phạm vi:** Chỉ làm mục `9.1` (chưa làm `N10`, `N5–N7`, Phần D, hay phần còn lại của Phần E). Không nối *Thuật Bắt Thú* — chỉ chuẩn bị sẵn tham số `guildRateBonusPct` trong `calculateCatchRateDetailed` (hiện truyền `0`).

### Thay đổi chính
1. **Công thức mới (`internal/application/combat/catch.go`):**
   - `base = BaseHigher (50)` khi `charLv > creLv`, `BaseEqual (36)` khi `charLv == creLv`, `BaseLower (5)` khi `charLv < creLv` (ngưỡng `<= 5` cấp; `> 5` cấp vẫn chặn `rate = -1`).
   - `points = PhucPhap(0..10) + maxActiveProp27(0..10)`, `deficit = max(0, difficulty - points)`.
   - `rate = clamp(base + round((1 - hpRatio) * missingHPBonus(65)) + itemRateBonusPct + guildRateBonusPct - deficit * deficitPenalty(2), 5, 95)`.
   - Giữ nguyên toàn bộ kiểm tra chặn (`difficulty <= 0`, `creLv > charLv+5`, đầy túi pet, lỗi lưu), `SelfCatch = totalPoints`, không thưởng điểm dư.
   - **Dọn `N3` (`REVIEW_FIX65.md`):** Xóa `calculateCatchRateWithParams`, `calculateCatchRateWithBonus`, `calculateCatchRate`, `minCatchRateBonus`, `maxCatchDisplayValue`, hằng `catchDeficitPenaltyPct`.
2. **4 khóa `rate_tuning` mới (bỏ đọc `pet_catch_base_rate`):**
   - `internal/infrastructure/config/store/rate_tuning.go`: thay `PetCatchBaseRate` bằng `PetCatchBaseHigher` (`50`, `0..100`), `PetCatchBaseEqual` (`36`, `0..100`), `PetCatchBaseLower` (`5`, `0..100`), `PetCatchDeficitPenalty` (`2`, `0..20`); giữ `PetCatchMissingHPBonus` (`65`, `0..100`).
   - Thêm struct `PetCatchRateConfig` + `DefaultPetCatchRateConfig()` trong `catch.go`; cập nhật `RateProvider.PetCatchRates()` (`service.go`), `cmd/gameserver/rate_adapter.go`, `double_exp_fix27_test.go`.
   - Cập nhật `dashboard/src/lib/server/rate-registry.ts`, `supabase/seeds/zz_game_tuning_rates_defaults.sql`, `docs/FEAT_13_GAME_RATES_EDITOR_TAB.md`, `docs/memory/battle-combat.md`, `docs/memory/class-passive-skills.md`.
   - DB giữ nguyên dòng cũ `pet_catch_base_rate = 20` (không đọc nữa) và bang `1` (`Test`, `1|Test|1|0|0|{"4": 5, "10": 2}`).
3. **Unit test:**
   - `internal/infrastructure/config/store/rate_tuning_test.go`: kiểm tra mặc định 5 khóa + `TestDecodeRateTuningPetCatchKeysAndIgnoreLegacy` xác nhận `pet_catch_base_rate = 20` bị bỏ qua và 4 khóa mới giải mã/kẹp đúng.
   - `internal/application/combat/catch_fix65_part_a_test.go`: kiểm tra đủ **36 ô** bảng độ khó 10 (`TestFIX64_9_1_Difficulty10TableAll36Cells`), biên độ khó `1..12` & điểm dư & `itemRateBonusPct` & `guildRateBonusPct`, biên cấp (`+1 / 0 / -1 / -5 / -6` chặn `rate = -1` không gọi RNG), và ghi đè qua `RateProvider`.
   - `internal/application/combat/class_passive_fix63_f_test.go`: cập nhật *Phục Pháp Thuật* 10 cấp theo công thức mới (tại 50% HP: `65..83`, trừ `2%` mỗi điểm thiếu).
   - `catch_fix65_part_c_test.go` giữ nguyên và pass.

### Kết quả kiểm chứng
- `gofmt -l`: sạch (0 file lệch định dạng); các file Go sửa/mới đều `<= 400` dòng (trừ `service.go` có sẵn), không có inline comment trong thân hàm.
- `GOARCH=amd64 go vet ./...`: pass (`exit 0`).
- `GOARCH=amd64 go test -p 4 -count=1 ./...`: pass toàn bộ (`exit 0`).
- `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1 ./internal/infrastructure/config/store/... ./internal/application/combat/... ./internal/domain/combat/... ./internal/presentation/rtmp/handlers/combat/... ./cmd/gameserver/...`: pass (`exit 0`).
- Dashboard (`dashboard/src/lib/server/rate-registry.ts`): **chưa chạy typecheck/build được trên host** vì môi trường Windows không cài sẵn `pnpm` và `dashboard/node_modules`. Cần xác minh khi rebuild `mcgame-dashboard` nếu muốn xem 4 khóa mới trên giao diện Dashboard.
- `mcgame-server` rebuild: `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` thành công, khởi động sạch (`12:40:43`).


---

## Đợt 2 (phần còn lại): `N10`, `N5–N7`, Phần D, Phần E + Tài liệu (2026-12-26)

### Danh sách commit cục bộ (KHÔNG `git push`)
| Phần | Commit | Nội dung |
|---|---|---|
| Mục `9.1` | `27409984` | Công thức bắt pet mới (`50/36/5`, `missingHPBonus=65`, `deficit*2`), 4 khóa `rate_tuning`, dọn `N3` |
| `N10` | `317eda06` | Sửa `player.upsert_guild_warehouse_material` (khóa dòng bang + bí danh `w`) & hoàn trả `ContribMaterial` |
| `N5–N7` | `8d8484a0` | Hoàn trả đầy đủ `life_skill.go`, xét lại + hoàn cộng `guild_skill.go`, Warn log & sync shop `20`/`21` |
| Phần D | `4fa29eea` | Package `internal/domain/guildpassive/` & `internal/application/guildpassive/` (6 họ chỉ số nhân vật, `G8`) |
| Phần E + Docs | `db6616cf` | *Pet Nhanh Nhẹn*, *Thuật Bắt Thú*, *Sức Lực Tràn Trề* (`player.set_character_max_vigor`) + tài liệu `FIX_64` |

### Chi tiết từng phần
1. **`N10` (`317eda06`):**
   - Migration `supabase/migrations/20261226104847_fix64_n10_upsert_guild_warehouse_material.sql`: thêm `PERFORM 1 FROM player.guilds g WHERE g.id = p_guild_id FOR UPDATE;` và bí danh `AS w` cho câu `UPDATE` (chỉ giữ đúng hàm này, đã cắt phần lệch sẵn của 4 hàm `public.*` trên shadow DB).
   - Smoke test trên DB thật bang `1` trong `BEGIN; ... ROLLBACK;`: lần đầu `slot_index=0, stack_count=100`, lần hai `stack_count=150`, sau `ROLLBACK` về `0`.
   - Thêm `RestoreConsumedStack` (`internal/application/item/create_at_slot.go`) và hoàn trả vật phẩm / ô kho trong `ContribMaterial` (`internal/presentation/rtmp/handlers/guild/contrib_material.go`).
   - Test `contrib_material_fix64_n10_test.go`: lỗi kho với stack dở, lỗi kho với stack đã xóa, lỗi cộng cống hiến (hoàn cả kho lẫn vật phẩm), và đường thành công.
2. **`N5–N7` (`8d8484a0`):**
   - Thêm `RefundMemberContribution` ở `guild/contribution.go` và `skill.GuildContributionSync`.
   - `life_skill.go` (`N5`): trừ cống hiến trước, đọc lại nhân vật, xét lại chi phí, lưu `charRepo.Update` trước `skillRepo.Update`; nếu lỗi thì hoàn cống hiến và cộng hoàn `EXP`/`MoneyBind`/`Money`/`Gold`.
   - `guild_skill.go` (`N6`): xét lại `EXP`/bạc sau khi trừ cống hiến và hoàn bằng phép cộng (giữ nguyên phần thay đổi đồng thời).
   - `quest/service.go`, `item/effect_award_special.go` (`N7`): thêm `Warn` khi `SyncMemberContributionDelta` lỗi.
   - `shop/service.go` + `cmd/gameserver/main.go` (`N7`): thêm `SetGuildContributionSync` và đồng bộ trừ loại tiền `20`/`21` (DB có 2 slot: `3449`, `4130`) sau khi `charRepo.Update` thành công.
   - Test: `life_skill_fix64_n5_test.go`, `guild_skill_fix64_n6_test.go`, `contrib_sync_fix64_n7_test.go`.
3. **Phần D (`4fa29eea`):**
   - Tạo `internal/domain/guildpassive/table.go` (allow-list đúng 54 ID cấp `1..6`, tách biệt hoàn toàn khỏi `classpassive`).
   - Tạo `internal/application/guildpassive/service.go` (`AggregateCharacterStatBonuses`, không kiểm tra bang hiện tại theo `Q1`), đăng ký qua `itemService.AddCharacterBonusProvider` trong `cmd/gameserver/main.go`.
   - Test với dữ liệu thật xuất từ DB `internal/application/guildpassive/testdata/guild_stat_skills_36.json` (`service_fix64_part_d_test.go`): đủ 36 ID khớp §4.1, mỗi họ chỉ lấy cấp cao nhất, rời bang vẫn còn, cấp `7..10` và 4 họ khóa trả `0`.
   - Test tích hợp RPC & trận đấu `guild_skill_stats_fix64_part_d_test.go`: `onInitViewProp["finalAttack"]` tăng `+100` rồi `+150`, vào trận PvE/PvP khớp số.
4. **Phần E + Tài liệu (`db6616cf`):**
   - Migration `supabase/migrations/20261226105425_fix64_part_e_set_character_max_vigor.sql`: `player.set_character_max_vigor(bigint, integer)` kèm `REVOKE`/`GRANT`. Smoke test trên nhân vật `1` trong `BEGIN; ... ROLLBACK;`: `100 -> 340`, `vigor` giữ nguyên `100`, giả lập sang ngày mới gọi `spend_vigor(1, 0)` hồi đầy `340/340`, sau `ROLLBACK` về `100/100`.
   - *Pet Nhanh Nhẹn* (`5187–5192`): `AggregatePetGuildBonuses` cộng thẳng prop `11` (`+40..450`) trong `pet.Service.enrichPet` (cả pet đầu trận lẫn pet gọi giữa trận); đẩy `onRefreshPetProp` khi học/nâng cấp.
   - *Thuật Bắt Thú* (`5298..5293`): `PetCatchRateBonus` (`+3..18%` prop `39`) nối vào tham số `guildRateBonusPct` của `calculateCatchRateDetailed` trong `catch.go`.
   - *Sức Lực Tràn Trề* (`5338..5333`): interface `MaxVigorWriter` triển khai trên postgres/cache/memrepo; đặt tuyệt đối `max_vigor = 100 + bonus` trong `skill/guild_skill.go` (giữ nguyên `vigor`), đẩy `"maxVigor"` trong `onUPP` (`skill_callbacks.go`).
   - Test: `part_e_fix64_test.go`, `catch_fix64_part_e_test.go`, `guild_skill_part_e_fix64_test.go`.
   - Tài liệu đã cập nhật: `docs/memory/guild-system.md`, `docs/memory/class-passive-skills.md`, `docs/CHANGELOG_FIXES.md`.

### Kết quả kiểm chứng cuối cùng
- `gofmt -l` (11 file Go mới): sạch. Tất cả file Go mới đều `<= 400` dòng (lớn nhất `205` dòng), không có inline comment trong thân hàm.
- `GOARCH=amd64 go vet ./...`: **pass** (`exit 0`).
- `GOARCH=amd64 go test -p 4 -count=1 ./...`: **pass** toàn bộ (`exit 0`, gồm `FIX_63` `classpassive` 112 ID / 199 sách và `FIX_65`).
- `GOARCH=amd64 CGO_ENABLED=1 go test -race -count=1`:
  - Nhóm 1 (`domain/guildpassive`, `application/{guildpassive,guild,skill,shop,item,quest}`): **pass**.
  - Nhóm 2 (`application/{pet,combat}`, `infrastructure/cache`, `handlers/{guild,combat}`): **pass**.
- `mcgame-server`: rebuild & khởi động sạch (`17:56:32`).
- Trạng thái DB giữ nguyên: bang `1` (`Test|1|0|0|{"4": 5, "10": 2}`), sức lực nhân vật `1` (`100/100`), kho bang `0` ô.
