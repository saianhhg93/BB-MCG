# FEAT_08A — Phase 6A: Mê Cung, Tầm Bảo Bí Mật & Tự Động Nhiệm Vụ (44 RPC)

- **Ngày hoàn thành:** 2026-12-17
- **Phạm vi:** Phase 6A trong [Master Plan 6 Phase](plans/2026-12-16_02_FULL_FEATURES_IMPLEMENTATION_PLAN.md)
- **Tổng số RPC chuyển sang logic thật:** **44 RPC** (`onlinecompat/maze_sth_task.go` đã xóa hoàn toàn)
- **Migration DB mới:** [`supabase/migrations/20261216170841_feat_08a_maze_sth_autotask.sql`](../supabase/migrations/20261216170841_feat_08a_maze_sth_autotask.sql)
- **Log kiểm thử, build & audit:** [`logs/build_test_phase6a_20261216.log`](../logs/build_test_phase6a_20261216.log)
- **Memory notes liên quan:** [`docs/memory/maze-sth-autotask.md`](memory/maze-sth-autotask.md), [`docs/memory/online-rpc-compat.md`](memory/online-rpc-compat.md)

---

## 1. Tóm Tắt Thực Hiện

Phase 6A chuyển toàn bộ **44 RPC** của 3 cụm **Mê Cung (`Maze` — 14 RPC)**, **Tầm Bảo Bí Mật (`Secret Treasure Hunt / STH` — 18 RPC)** và **Tự Động Nhiệm Vụ & Quét Nhiệm Vụ (`AutoTask & Sweep` — 12 RPC)** sang logic server-side bền vững qua `statfeature` (`FeatureMaze`, `FeatureSTH`, `FeatureAutoTask`) kết hợp bảng xếp hạng `player.sth_rankings` (migration `20261216170841_feat_08a_maze_sth_autotask.sql`) và bộ getters `internal/gamedata/phase6_getters.go` đọc trực tiếp `data_tbl_maze`, `data_tbl_mevent_map`, `data_tbl_mevent_type`.

Tình trạng gói compat & stub sau Phase 6A:
- `internal/presentation/rtmp/handlers/onlinecompat/`: còn **142 RPC** trên 2 file (`minigames.go` `52`, `events_lottery.go` `90`).
- `internal/presentation/rtmp/handlers/stub/handler.go`: còn **3 RPC** (`product`, `getDailyOnlineAct`, `getActivityInfo`).

---

## 2. Danh Sách 44 RPC Đã Chuyển Sang Logic Thật

### 2.1. Mê Cung — `Maze` (`14` RPC)

- **Package:** `internal/application/maze/{service,shop_lottery}.go`, `internal/presentation/rtmp/handlers/maze/handler.go`
- **RPC:** `mazeEnter`, `mazeOut`, `mazeBegin`, `mazeAgain`, `mazeRefresh`, `mazeOpenBox`, `mazeOpenBoxAuto`, `mazeOpenBoxBatch`, `mazeChooseWay`, `mazeGetBoxInfo`, `mazeGetReward`, `mazeLottery`, `mazeShopBuy`, `mazeShopInfo`.
- **Điểm chính:** Khởi tạo bản đồ Mê Cung theo `data_tbl_mevent_map` / `data_tbl_mevent_type` và tầng `data_tbl_maze`, quản lý lượt miễn phí hằng ngày và tiêu Gold làm mới/chọn đường/mở rương đơn & hàng loạt (`mazeOpenBoxBatch`), cấp thưởng trực tiếp qua `Character.AddBasicCurrency` / túi vật phẩm, và mở shop/vòng quay Mê Cung.

### 2.2. Tầm Bảo Bí Mật — `Secret Treasure Hunt / STH` (`18` RPC)

- **Package:** `internal/application/sth/{service,board}.go`, `internal/presentation/rtmp/handlers/sth/{handler,actions}.go`, `internal/infrastructure/persistence/postgres/phase6a_sth_repository.go`
- **RPC:** `getSTHInfo`, `openSTHPanel`, `joinSTH`, `rollSTH`, `moveSTH`, `sthTriggerEvent`, `sthBattleWin`, `sthFriendHelp`, `sthHelpFriend`, `sthQuickFinish`, `sthAddStep`, `sthRefreshMap`, `sthResetCD`, `sthBuyKey`, `sthGetAward`, `sthGetChestAward`, `sthGetRank`, `sthGetSpeedRank`.
- **Điểm chính:** Lưu tiến trình bàn cờ STH, lượt tung xúc xắc, khóa rương, hỗ trợ bạn bè và BXH điểm/tốc độ theo mùa vào `player.sth_rankings` thông qua 3 hàm Postgres `SET search_path TO ''` (`upsert_sth_ranking`, `list_sth_score_ranks`, `list_sth_speed_ranks`).

### 2.3. Tự Động Nhiệm Vụ & Quét — `AutoTask & Sweep` (`12` RPC)

- **Package:** `internal/application/quest/{autotask_sweep,task_sweep}.go`, `internal/presentation/rtmp/handlers/quest/autotask_sweep.go`
- **RPC:** `autoTaskStart`, `autoTaskQuick`, `autoTaskCancel`, `autoTaskGetInfo`, `autoTaskFinish`, `autoTaskRefresh`, `taskSweepStart`, `taskSweepFinish`, `taskSweepCancel`, `taskSweepGetInfo`, `taskSweepAddTimes`, `taskSweepGetAward`.
- **Điểm chính:** Hỗ trợ treo tự động/hoàn thành nhanh (`autoTask*`) và quét phụ bản/nhiệm vụ (`taskSweep*`) với mốc thời gian Unix, giới hạn lượt ngày, hoàn thành ngay bằng Gold, và cộng thưởng EXP/Bạc/tiền tệ an toàn qua `Character`.

---

## 3. DB Schema, Kiểm Chứng & Runtime

- **Migration:** `supabase/migrations/20261216170841_feat_08a_maze_sth_autotask.sql` (`2,771` bytes, `DROP_COUNT=0`), gồm `player.sth_rankings` + `3` hàm Postgres `SET search_path TO ''`.
- **Kiểm tra 15 file Go Phase 6A:** **PASS** (`AUDIT_FILES=15 AUDIT_FAIL=0`, toàn bộ `<= 392` dòng, `0` inline comment sau `package`).
- `go vet ./...`: **PASS** (`VET_EXIT=0`).
- `go build -o bin/gameserver.exe ./cmd/gameserver`: **PASS** (`BUILD_EXIT=0`).
- `go test -p 4 -count=1 ./...` (gồm 3 unit test mới `maze`, `sth`, `quest/autotask_sweep` + `onlinecompat` + toàn bộ package): **100% PASS** (`TEST_EXIT=0`).
- Docker `mcgame-server`: Rebuild & khởi động sạch (`DOCKER_EXIT=0`, `Up`, nạp `92` bảng / `179,810` bản ghi, RTMP `0.0.0.0:1935`, Admin HTTP `0.0.0.0:8080`).
