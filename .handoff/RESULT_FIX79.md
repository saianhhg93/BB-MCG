# RESULT_FIX79

Hoàn tất trọn bộ cụm **`FIX_79`** (`A → B → C → D → E`) trên nền `9caad3ab` theo `.handoff/TASK_FIX79.md` (**ĐÃ DUYỆT**, `K1–K7`). **Không `git push`**, không amend, không stage `.handoff/`, không sửa `.as`, bundle H5 hay `quietMethods`, không chạy `make game reset`, không đụng dữ liệu người chơi thật.

## 1. Danh sách commit cục bộ (trên nền `9caad3ab`)

| # | Commit | Phần | Nội dung |
|---|---|---|---|
| 1 | `a58ea191` | **A** | `feat(stagerun,combat): add shared stage framework, K1/K2 constants table, and EndBattle hook (FIX_79 A)` |
| 2 | `a796b79a` | **B** | `feat(stagerun,npc): implement real Endless Corridor combat, group progress, and daily/first rewards (FIX_79 B)` |
| 3 | `cea68f93` | **C** | `feat(instance): implement real Nine Floor Boss combat, K3 rewards, and D9 v=2 migration (FIX_79 C)` |
| 4 | `094326e2` | **D** | `feat(instance,npc,events,gameserver): implement real Trials combat, K6 maps, timer, and stage wiring (FIX_79 D)` |
| 5 | `111928da` | **E** | `feat(db,item,docs): seed 24 FIX_79 stage reward items, push immediate currency onUPP, and update docs (FIX_79 E)` |

Tổng: `57` file thay đổi; `0` `.as`, `0` `frontend/h5/`, `0` `.handoff/`, `0` `dispatcher.go` (`quietMethods`).

## 2. Kiểm tra hình ảnh E2 (trước khi làm Thí Luyện)

- **5 map Thí Luyện (`data_tbl_map.type = 2`, ảnh đơn `MAP_0_0.jpg`):** tất cả đều tồn tại trong Flash (`frontend/s/res/<md5>`) **và** trả `HTTP 200` trên H5 (`/assets/res/resource/scene/SCENE_FOLDER_<6d>/MAP_0_0.jpg`):
  - `558` (*Không Gian Luân Hồi*, `140115`): Flash=`True` (`9df9341077a085aace0ed70e60886328`), H5 tile=`200`
  - `559` (*Không Gian Tín Niệm*, `000043`): Flash=`True` (`22977b79ef9716e5632f52df350cb576`), H5 tile=`200`
  - `560` (*Không Gian Vận Mệnh*, `140122`): Flash=`True` (`ce68fd3aab14dea71550d20e9b578c49`), H5 tile=`200`
  - `561` (*Không Gian Dũng Khí*, `000058`): Flash=`True` (`cdf5087784fc8e843ee1dc6d77381794`), H5 tile=`200`
  - `576` (*Tầng 15 Không Gian Mê Đồ*, `140008`): Flash=`True` (`8bb9ab8b43c2c607208fbdfab6e4d8e0`), H5 tile=`200`
- **41 `res_code` quái duy nhất (toàn bộ `K1a` & `K1b`):** **41/41** có đủ cả `base` lẫn `_NEW.swf` trong Flash (`MISSING FLASH RES: `) và trả `200` trên H5 `plain/model.json` (`NPC_CRE_200078` có thêm `new/model.json = 200`, `MISSING H5 RES: `).
- **40 `icon_code` duy nhất:** **40/40** tồn tại trong Flash (`3050080000001` = `icon/creature/PC_FEMALE_000001.jpg`, MD5 `ed877c4737d8fd6727a4ce1e03a18c08` = `True`).

## 3. Chứng minh đỏ → xanh & kiểm thử bắt buộc

| Phần | RED (trước khi sửa) | GREEN (sau khi sửa, `-race`) |
|---|---|---|
| **A** (`stagerun` / `combat`) | `app/instance/service.go` `loadFeatureMap` trả map rỗng khi lỗi DB (S1) & không khoá (S2), không có hook `OnStageBattleEnd` | PASS (`TestStateStore_ReadErrorNeverOverwrites`, `TestStateStore_ConcurrentClaimsOnlyOneSucceeds` 1/20, `TestPendingRewards_BagFullUndoAndRestartPersistence`, `TestDispatcher_DeduplicatesByBattleID`, `TestEndBattle_RecordsStageWinWithoutPlayEndAndDeduplicates`, `TestBuildFormation_All22FormationsFromLiveDB` 22/22 từ `supabase-db`) |
| **B** (Hành Lang) | `hlvt_next_floor_*` không kiểm tiến độ; chữ cứng "Tầng 11/12"; `hlvt_daily_reward` luôn báo đã nhận; `corridorFallbackCreatures` | PASS (`TestCorridorService_ProgressRewardsAndDailyReset`, `TestCorridorHandlers_PortalLabelsGroupAndGuards`: cổng tầng 2 bị chặn khi chưa thắng tầng 1, chữ 0/3/8 tầng đúng, nhóm `(5,2)` chặn tầng 4 nêu tên `Mate140`, nhóm `(90,140)` boss cấp `140`, `hlvt_kick_out_2308` ở map 79 bị chặn, không trưởng nhóm bị chặn, tầng 8 báo `"Hiện chỉ mở 8 tầng"`) |
| **C** (Kiếp Nạn) | `go test ./internal/application/instance -run TestFIX79C` -> FAIL (`SetItemService`/`ValidateNineFloorChallenge`/`OnNineFloorBattleEnd`/`ClaimNineFloorAward` undefined; `NineFloorOpen()`=`false`, `NineFloorDailyMax`=`3`) | PASS (`TestFIX79C_NineFloorRealCombatAndRewards`, `TestFIX79C_NineFloorD9MigrationWipesLegacyStateOnce`: thua không tăng `f`, `f=0` từ chối trực tiếp nhận không mất vàng, nhận thường & trực tiếp dùng chung 1 lượt/ngày, `f=9` `digits="2"` nhận thường `2/0` trực tiếp `9/3` -20g, lỗi lưu hoàn vàng, cấp 129 & tầng 5 khi `f=3` bị chặn, D9 `v=2` xoá 1 lần) |
| **D** (Thí Luyện) | `go test ./internal/application/instance -run TestFIX79D` -> FAIL (`OnTrialsBattleEnd`/`EnterTrialsFloor` undefined; `TrialsOpen()`=`false`, `TrialsStart` ghi `kt` lúc vào, reset tuần) | PASS (`TestFIX79D_TrialsEnterExitDailyResetAndStars`, `TestFIX79D_TrialsD9MigrationRestartAndPartyAtomicity`, `TestFIX79D_TrialsAwardTakeByGoldClosed`, `TestFIX79D_TrialsRestartResumeAndExpirySkipsActiveBattle`: vào+thoát `kt` rỗng tốn 1 lượt, 0 ải tuần từ chối quà tuần, reset 5 lượt/ngày ICT giữ `kt` trong tuần, thua 1 thắng = 60đ nâng lên 70đ, thua 3 lần xoá `run`, thắng sau `endAt` không tính, D9 giữ `a`/`at`, restart giữ giờ/mạng, tick 30s bỏ qua người đang đánh, `trialsAwardTakeByGold` báo chưa mở) |
| **E** (Quà & Shop) | `reward_callbacks.go` chưa đẩy `onUPP` cho `couragePoint`, `pvePoint`, `stoneSealPoint` | PASS (`TestFIX79E_RewardCallbacksImmediateCurrencyUPP`, `TestCreditCurrency` shop Dũng Khí `c_type1=34` trong `internal/application/shop`) |

## 4. Seed DB & Kiểm chứng tính lặp lại (Idempotent)

- **File:** `supabase/seeds/zzz_fix79_stage_rewards.sql` (đã đăng ký `apply zzz_fix79_stage_rewards.sql` cuối `supabase/seeds/auto_apply_seeds.txt`).
- **ID mới (đã kiểm `0` dòng trước khi dùng):** `4591` -> `356137`, `4673` -> `356138`, `4674` -> `356139`. `4592` dùng lại `131228`.
- **Không sửa:** `4936–4938, 5276–5278, 5999, 6001, 6282, 4837`.
- **Chạy 2 lần trên `supabase-db`:**
  ```
  RUN1=86|20a037ef5d8447643b2138667145153e
  RUN2=86|20a037ef5d8447643b2138667145153e
  IDEMPOTENT=True
  ```
- **Migration:** Không có (không đổi bảng, cột, function).

## 5. Giới hạn dòng file Go mới (`<= 400` dòng) & `gofmt`

- `internal/application/stagerun/constants.go`: `138` (bảng hằng số K1a/K1b/K2/K6 tách riêng)
- `internal/application/stagerun/formation.go`: `177`
- `internal/application/stagerun/store.go`: `190`
- `internal/application/stagerun/pending.go`: `189`
- `internal/application/stagerun/recorder.go`: `84`
- `internal/application/stagerun/corridor.go`: `166`
- `internal/application/stagerun/corridor_test.go`: `67`
- `internal/application/stagerun/formation_fix79_test.go`: `102`
- `internal/application/stagerun/stagerun_fix79_test.go`: `343`
- `internal/presentation/rtmp/handlers/combat/stage_bridge.go`: `85`
- `internal/presentation/rtmp/utils/ledger_callbacks.go`: `49`
- `internal/presentation/rtmp/handlers/npc/corridor.go`: `377`
- `internal/presentation/rtmp/handlers/npc/corridor_fix79_test.go`: `258`
- `internal/presentation/rtmp/handlers/npc/trials.go`: `57`
- `internal/application/instance/nine_floor.go`: `359`
- `internal/application/instance/nine_floor_fix79_test.go`: `273`
- `internal/application/instance/trials_run.go`: `396`
- `internal/application/instance/trials_fix79_test.go`: `229`
- `internal/presentation/rtmp/handlers/instance/nine_floor.go`: `170`
- `internal/presentation/rtmp/handlers/instance/stage_playend.go`: `138`
- `internal/presentation/rtmp/handlers/instance/trials_fix79_test.go`: `74`
- `internal/presentation/rtmp/handlers/item/stage_rewards_fix79_test.go`: `65`
- `cmd/gameserver/trials_timeout_adapter.go`: `38`
- **`gofmt -l`:** sạch (trống).

## 6. Kết quả kiểm chứng cuối (`GOARCH=amd64`)

- `go vet ./...` -> `VET_EXIT=0`
- `go build -o bin/gameserver ./cmd/gameserver` -> `BUILD_EXIT=0`
- `CGO_ENABLED=1 go test -race -count=1 ./internal/application/stagerun ./internal/application/instance ./internal/application/combat ./internal/application/events ./internal/application/item ./internal/presentation/rtmp/handlers/npc ./internal/presentation/rtmp/handlers/instance ./internal/presentation/rtmp/handlers/combat ./internal/presentation/rtmp/handlers/item` -> `RACE_EXIT=0` (9/9 gói PASS)
- `go test -p 4 -count=1 ./...` -> `TEST_EXIT=0` (đã hoàn tất, 0 test hỏng trên toàn repo)
- `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` -> `COMPOSE_EXIT=0`; container `mcgame-server` Up, log sạch: nạp đủ `92` bảng / `177339` bản ghi gamedata (`itemAwards: 53159`), kết nối DB/Redis/config listener OK, RTMP `0.0.0.0:1935`, Public HTTP/WS `0.0.0.0:8080`, Admin HTTP `0.0.0.0:8081`.

## 7. Tài liệu đã cập nhật (E4) & Ghi chú

- Tạo mới: `docs/memory/stage-runs.md` (đã thêm link vào `docs/PROJECT_KNOWLEDGE_BASE.md`).
- Đã cập nhật: `docs/memory/instance-runs.md`, `docs/research/SYSTEMS_DUNGEONS_BOSSES_REFERENCE.md`, `docs/CHANGELOG_FIXES.md`.
- Đã sửa test cũ E3 (không xoá): `feature_gate_fix66_test.go`, `fix26_test.go`, `service_test.go`, `dxd_ninefloor_fix27_test.go`, `classic_instances_fix36_test.go`.
- **Chưa làm:** chưa chơi thử trực tiếp trên client Flash/H5 thật (mục 5 của `TASK_FIX79.md`); chưa `git push`.
