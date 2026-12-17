# FEAT_08B — Phase 6B: Hệ Thống Mini-Games Giải Trí (52 RPC)

- **Ngày hoàn thành:** 2026-12-17
- **Phạm vi:** Phase 6B trong [Master Plan 6 Phase](plans/2026-12-16_02_FULL_FEATURES_IMPLEMENTATION_PLAN.md)
- **Tổng số RPC chuyển sang logic thật:** **52 RPC** (`onlinecompat/minigames.go` đã xóa hoàn toàn)
- **Migration DB mới:** [`supabase/migrations/20261216172059_feat_08b_minigames.sql`](../supabase/migrations/20261216172059_feat_08b_minigames.sql)
- **Log kiểm thử, build & audit:** [`logs/build_test_phase6b_20261216.log`](../logs/build_test_phase6b_20261216.log)
- **Memory notes liên quan:** [`docs/memory/minigames.md`](memory/minigames.md), [`docs/memory/online-rpc-compat.md`](memory/online-rpc-compat.md)

---

## 1. Tóm Tắt Thực Hiện

Phase 6B chuyển toàn bộ **52 RPC** mini-game từ `onlinecompat/minigames.go` sang package `internal/application/minigame` và `internal/presentation/rtmp/handlers/minigame`, lưu trạng thái theo ngày qua `statfeature` (`FeatureMinigame`), lưu bảng xếp hạng mùa (`duiduipeng`, `sudoku`, `horserace`, `monopoly`, `diabetes`, `wasteland`, `xcds`, `tripletown`, `hula`, `questioning`) cùng phiếu hỗ trợ GM vào PostgreSQL (`player.minigame_rankings`, `player.quiz_tickets` và `5` hàm `SET search_path TO ''`), và đọc bộ câu hỏi `3,627` dòng từ `data_tbl_answer` (`internal/gamedata/phase6_getters.go`).

Tình trạng gói compat & stub sau Phase 6B:
- `internal/presentation/rtmp/handlers/onlinecompat/`: còn **90 RPC** trên 1 file duy nhất (`events_lottery.go`).
- `internal/presentation/rtmp/handlers/stub/handler.go`: còn **3 RPC** (`product`, `getDailyOnlineAct`, `getActivityInfo`).

---

## 2. Danh Sách 52 RPC Đã Chuyển Sang Logic Thật

- **Duiduipeng (`5` RPC — `duiduipeng_sudoku.go`, `puzzle_racing.go`):** `getDuiduipengGameInfo`, `buyTimesDuiduipengGame` (`20` Gold), `minusDuiduipengGame` (**luôn đẩy `onMinusTimeDuiduipengGame` với `flag: false` đúng hợp đồng AS3/H5**), `checkMatchDuiduipengGame`, `getDuiduipengGameAward`.
- **Sudoku 3x3 (`4` RPC — `duiduipeng_sudoku.go`, `puzzle_racing.go`):** `getSudokuGameInfo` (`0..8`, ô `8` là ô trống), `buyTimesSudokuGame` (`10` Gold / +5 lượt), `moveTileSudokuGame`, `getSudokuGameAward`.
- **SmallGame (`4` RPC — `smallgame_horserace_monopoly.go`, `puzzle_racing.go`):** `addSmallGameTime`, `saveSmallGame` (trả cả `state` cho H5 và `flag` cho AS3), `getSmallGameAward`, `getSmallGameStepAward` (`exp`/`money`/`goods`/`step`).
- **HorseRace (`4` RPC) & Monopoly (`3` RPC):** `horseCrash`, `horseRaceGo` (đường đua 102 ô / 3 làn / chướng ngại & củ cải + `steps`), `horseRaceGetAward`, `horseRaceGetRankAward`; `monopolyGo` (`itemNum`), `monopolyBoxAward`, `monopolyStartAward`.
- **SummerGames — Diabetes (`6` RPC), Wasteland (`5` RPC) & XCDS (`7` RPC):**
  - `summerGameDiabetes`, `diabetesMoveBox` (match-3 `6×12` với gravity cascade `steps`), `diabetesRefresh`, `diabetesBuy`, `diaBetesGetAward`, `diabetesGetRankAward`.
  - `summerGameWasteland`, `wastelandSetBox`, `wastelandChangeBox` (`20` Gold, trừ nguồn nước ô `3`), `wastelandGetAward`, `wastelandGetRankAward`.
  - `XCDSMoveBox` (match-3 `9×18` + `onXCDSRoundEnd`), `XCDSRefresh`, `xcdsDiabetesBuy`, `xcdsEndThisRound` (`CurrencyXcds2403p`), `XCDSStartNewRound`, `XCDSGetAward` (đẩy `onXCDSGetAward(true)` cho H5 + `{flag:true}` + vật phẩm `6637..6642`), `XCDSOpenShop`.
- **TripleTown (`4` RPC) & Hula (`1` RPC) (`tripletown_hula.go`, `tripletown_quiz.go`):** `tripleTownEnter` (chuyển map `87`, đẩy `tripleTwonSync`), `tripleTownChangeTurn`, `tripleTownSyncTrunInfo` (đẩy `tripleTwonTurnInfo`), `tripleTownTakeAward`; `hulaEntraHole` (chuyển map `76`, đẩy `onGetHulaData` với `npcId 2092..2097`).
- **Quiz / Questioning Contest / GM Tickets / MQDT / CardGamePoker (`9` RPC — `quiz_card.go`, `tripletown_quiz.go`):** `selAnswer` (`1..4`), `subQuestionApply` (`30` câu `data_tbl_answer` + `onShowQuestion` + `onQuestionRank`), `subAnswer` (`1/-1/3`), `dropQuestion`, `getQuestionList` + `submitQuestion` (`player.quiz_tickets`), `answerMQDT`, `completeMQDT`, `startGame` (`CardGamePanel`, chia 5 lá `s1..s5`).

---

## 3. DB Schema, Kiểm Chứng & Runtime

- **Migration:** `supabase/migrations/20261216172059_feat_08b_minigames.sql` (`5,967` bytes, `DROP_COUNT=0`), gồm `player.minigame_rankings`, `player.quiz_tickets` và `5` Postgres functions (`SET search_path TO ''`: `upsert_minigame_ranking`, `list_minigame_ranks`, `claim_minigame_rank_award`, `upsert_quiz_ticket`, `list_quiz_tickets`).
- **Kiểm tra 16 file Go Phase 6B:** **PASS** (`AUDIT_FILES=16 AUDIT_FAIL=0`, toàn bộ `<= 387` dòng, `0` inline comment sau `package`), `TARGET_6B=52 FOUND_EXACT_1=52 ISSUES=0`.
- `go vet ./...`: **PASS** (`VET_EXIT=0`).
- `go build -o bin/gameserver.exe ./cmd/gameserver`: **PASS** (`BUILD_EXIT=0`).
- `go test -p 4 -count=1 ./...` (gồm `application/minigame` & `handlers/minigame` + `onlinecompat` + toàn bộ package): **100% PASS** (`TEST_EXIT=0`).
- Docker `mcgame-server`: Rebuild & khởi động sạch (`DOCKER_EXIT=0`, `Up`, nạp `92` bảng / `179,810` bản ghi, RTMP `0.0.0.0:1935`, Admin HTTP `0.0.0.0:8080`).
