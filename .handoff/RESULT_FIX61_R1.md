# BÁO CÁO KẾT QUẢ `FIX_61` (`R1`, `N1`, `N5`)

**Ngày thực hiện:** 2026-12-25  
**Nền (`HEAD`):** `62ca1074431340e492520ecc25b786a5aa2f7570`  
**Trạng thái:** Đã hoàn tất & kiểm chứng tự động, `mcgame-server` rebuild & `Up`; **KHÔNG `git commit`, KHÔNG `git push`** (chờ Claude nghiệm thu lại và người dùng thử trong game).

## 1. Kết quả rà soát `"onBattleStart"` toàn repo

Chạy `Select-String '"onBattleStart"'` trên toàn bộ `internal/**/*.go` → đúng **6** chỗ, không có đường vào trận nào khác:

1. `internal/presentation/rtmp/handlers/combat/group_battle.go:117` (đã có `sendBattleStartCallbacks`)
2. `internal/presentation/rtmp/handlers/combat/phase5_combat.go:114` (đã có `sendBattleStartCallbacks`)
3. `internal/presentation/rtmp/handlers/pk/pvp_start.go:130` (đã thêm `SendBattleStartCharacterSP`)
4. `internal/presentation/rtmp/handlers/activity/boss_daily.go:151` (đã thêm `SendBattleStartCharacterSP`)
5. `internal/presentation/rtmp/handlers/npc/quest_battle.go:183` (đã thêm `SendBattleStartCharacterSP`)
6. `internal/presentation/rtmp/handlers/starinstance/click.go:114` (đã thêm `SendBattleStartCharacterSP`)

## 2. File đã sửa / tạo theo mục

- **`R1` (đồng bộ SP):**
  - Tạo `internal/presentation/rtmp/utils/battle_sp_push.go` (`SendBattleStartCharacterSP`, `SendBattleEndCharacterSP`, khớp đúng `characterID` và `ParticipantTypeCharacter`, không fallback sang nhân vật đầu tiên).
  - Sửa `internal/presentation/rtmp/handlers/combat/battle_start_callback.go` (tái sử dụng helper, bỏ bản sao cục bộ).
  - Sửa `internal/presentation/rtmp/handlers/pk/pvp_start.go` (`dispatchPVPBattleStart`).
  - Sửa `internal/presentation/rtmp/handlers/activity/boss_daily.go` (trước `onBattleStart`).
  - Sửa `internal/presentation/rtmp/handlers/npc/quest_battle.go` (`notifyQuestBattleStarted`).
  - Sửa `internal/presentation/rtmp/handlers/starinstance/click.go` (trước `onBattleStart`).
  - Sửa `internal/presentation/rtmp/handlers/combat/battle.go` (`EndBattle` / `battlePlayEnd`: gọi `SendBattleEndCharacterSP` sau block tải/lưu nhân vật — chạy cả khi tải/lưu lỗi và trước nhánh `return` WebSocket; giữ nguyên `sendBattleEndCallbacks`).
  - Test handler thật: `handlers/pk/pvp_sp_fix61_test.go`, `handlers/activity/boss_daily_sp_fix61_test.go`, `handlers/npc/quest_battle_sp_fix61_test.go`, `handlers/starinstance/click_sp_fix61_test.go`, cập nhật `handlers/combat/battle_sp_fix61_test.go`.
- **`N1` (Họa Địa Vi Lao miễn sát thương độc/DoT):**
  - Sửa `internal/domain/combat/buff_effects.go` (thêm `hasDamageImmune`).
  - Sửa `internal/domain/combat/turn_start.go` (kiểm tra `hasDamageImmune(actor.ID)` **trước** `ProcessTurnStart`, đặt `DamageTaken = 0` và `HPChange = 0` nếu âm; giữ nguyên hồi máu, MP, SP và bộ đếm lượt).
  - Test: `TestFIX61_N1_BindBlocksDoTThroughFinalTurn` trong `internal/domain/combat/artifact_skill_fix61_test.go`.
- **`N5` (`canPaySkill` xét SP thần khí):**
  - Sửa `internal/domain/combat/skill_override.go` (`TurnProcessor.canPaySkill` kiểm tra `info.Artifact.canPay(actor, tp.spCostReducePct(actor))` cho nhân vật).
  - Test: `TestFIX61_N5_CanPaySkillChecksArtifactSP` trong `internal/domain/combat/artifact_skill_fix61_test.go`.
- **Tài liệu:** `docs/FIX_61_ARTIFACT_SKILLS_AND_ORPHANS.md`, `docs/CHANGELOG_FIXES.md`, `docs/memory/battle-combat.md`.

## 3. Bằng chứng bẫy `N1` (§4.5)

Khi tạm dời `damageImmune := tp.hasDamageImmune(actor.ID)` xuống **sau** `ProcessTurnStart` trong `turn_start.go` và chạy `go test -v -count=1 -run TestFIX61_N1_BindBlocksDoTThroughFinalTurn ./internal/domain/combat`:

```text
=== RUN   TestFIX61_N1_BindBlocksDoTThroughFinalTurn
=== RUN   TestFIX61_N1_BindBlocksDoTThroughFinalTurn/legacy_poison
    artifact_skill_fix61_test.go:455: bindRounds=2 turn=2: bound target lost HP (10000 -> 9500)
=== RUN   TestFIX61_N1_BindBlocksDoTThroughFinalTurn/buff_dot
    artifact_skill_fix61_test.go:477: bindRounds=2 turn=2: bound target lost buff DoT HP (10000 -> 9800)
=== RUN   TestFIX61_N1_BindBlocksDoTThroughFinalTurn/legacy_poison#01
    artifact_skill_fix61_test.go:455: bindRounds=3 turn=3: bound target lost HP (10000 -> 9500)
=== RUN   TestFIX61_N1_BindBlocksDoTThroughFinalTurn/buff_dot#01
    artifact_skill_fix61_test.go:477: bindRounds=3 turn=3: bound target lost buff DoT HP (10000 -> 9800)
=== RUN   TestFIX61_N1_BindBlocksDoTThroughFinalTurn/legacy_poison#02
    artifact_skill_fix61_test.go:455: bindRounds=4 turn=4: bound target lost HP (10000 -> 9500)
=== RUN   TestFIX61_N1_BindBlocksDoTThroughFinalTurn/buff_dot#02
    artifact_skill_fix61_test.go:477: bindRounds=4 turn=4: bound target lost buff DoT HP (10000 -> 9800)
--- FAIL: TestFIX61_N1_BindBlocksDoTThroughFinalTurn (0.00s)
FAIL	mcgame-server/internal/domain/combat	0.310s
```

Sau khi khôi phục thứ tự **trước** `ProcessTurnStart`, cả 6 subtest đều **PASS**.

## 4. Kết quả kiểm chứng (`GOARCH=amd64`, `CGO_ENABLED=1`)

| Kiểm tra | Kết quả | Chi tiết |
|---|---|---|
| `gofmt -l` (16 file Go đã sửa/tạo) | **ĐẠT** | `GOFMT_OK` (0 diff) |
| `go vet ./...` | **ĐẠT** | `GOVET_OK` (exit 0) |
| `go test -p 4 -count=1 ./...` | **ĐẠT** | `GOTEST_OK` (toàn bộ 148 package PASS) |
| `go test -race -count=1` (8 package) | **ĐẠT** | `domain/combat` (1.554s), `application/combat` (12.413s), `rtmp/utils` (1.370s), `handlers/combat` (1.752s), `handlers/pk` (1.420s), `handlers/activity` (1.721s), `handlers/npc` (1.407s), `handlers/starinstance` (1.329s) — `GORACE_OK`, `0` data race |
| Active battle check & rebuild | **ĐẠT** | `room_players_after: 0` (nhân vật `1` đã lưu & thoát). `mcgame-server` rebuild & `Up`. |
| `git status --short` | **ĐẠT** | Chỉ có file ở mục 5 của `TASK_FIX61_R1.md` (+ `.handoff/` và 2 file `docs/research/` có sẵn). Chưa commit/push. |

## 5. Checklist thử trong game (chưa đánh dấu)

Không đụng tới đồ thử của nhân vật `1` Tiểu Bảo (`logs/fix61_test_grant*.sql`).

| Hạng mục | Flash | H5 |
|---|---|---|
| Dùng kỹ năng ở lượt kết liễu, rồi vào PvP thách đấu hoặc boss ngày: dùng được ngay | ☐ | ☐ |
| Câu cá/trồng cây tới khi hoạt lực < 50, rồi vào PvP/boss ngày: dùng được; ra trận hoạt lực giữ nguyên số cũ | ☐ | ☐ |
| Họa Địa Vi Lao trói mục tiêu đang trúng độc: không mất máu trong mọi lượt bị trói (kể cả lượt cuối) | ☐ | ☐ |
