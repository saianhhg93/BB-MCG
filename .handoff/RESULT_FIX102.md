# RESULT `FIX_102`: Sào Huyệt Cương Thi (Binh Đoàn Cương Thi, Lễ Vu Lan)

**Nhánh:** `sandbox/fix85` (trên nền `64fb7868`)
**Trạng thái:** Đã hoàn thành phần A, B, C, D, kiểm chứng đầy đủ bằng lệnh thật. **Chưa** `git push`, **chưa** `make game up`, chờ Claude review.

## 1. Mã commit từng phần

```
b4c08e10 docs(fix102): Sao Huyet Cuong Thi memory doc, knowledge base link and changelog
c1b6fb8a feat(fix102): part C zombie lair interior, battles, atomic rewards, floor timer and wiring
2624bb33 feat(fix102): part B gatekeeper NPC 1633, ticket, entry, coin exchange, quest lock, shop gate and seed
747f9b9f feat(fix102): part A zombie lair rules, state, schedule and M52 balance
64fb7868 docs(fix101): Dai Tiec Phap Thuat, changelog, deployed to the sandbox
```

## 2. Seed đã áp vào DB sandbox (`K5`)

File: `supabase/seeds/zzz_fix102_zombie_lair.sql` (đã thêm vào `supabase/seeds/auto_apply_seeds.txt`).
Kết quả áp trực tiếp vào `supabase-db`:

```
UPDATE 1
  id  |  name   |      t       
------+---------+--------------
 3901 | Cổ Đồng | 202708182359
(1 row)
```

## 3. Kết quả test 🔴 trước khi sửa

### Phần A (`internal/application/zombielair/lair_test.go`)
Đỏ do chưa tồn tại gói/hằng/hàm:
```
internal\application\zombielair\lair_test.go:17:27: undefined: MaxFloor
internal\application\zombielair\lair_test.go:18:27: undefined: RequiredCorrectPerFloor
internal\application\zombielair\lair_test.go:19:9: undefined: NewLair
internal\application\zombielair\lair_test.go:22:32: undefined: NameSets
...
FAIL	mcgame-server/internal/application/zombielair [build failed]
```

### Phần B
1. `TestSeed3901MatchesConfigEndAt` (đỏ thật do thiếu file seed):
   ```
   config_test.go:17: read seed ..\..\..\supabase\seeds\zzz_fix102_zombie_lair.sql: The system cannot find the file specified.
   FAIL	mcgame-server/internal/application/zombielair	0.321s
   ```
2. `TestFIX102_ZombieLairQuestsLockedYearRound` (đỏ do chưa có hằng `appquest.MsgZombieLairQuestLocked`):
   ```
   internal\presentation\rtmp\handlers\quest\zombie_lair_lock_fix102_test.go:45:53: undefined: appquest.MsgZombieLairQuestLocked
   FAIL	mcgame-server/internal/presentation/rtmp/handlers/quest [build failed]
   ```
3. `TestFIX102_Shop117GatedByEventWindow` (đỏ do chưa có `AddShopGate`):
   ```
   internal\application\shop\zombie_lair_shop_fix102_test.go:65:6: svc.AddShopGate undefined (type ShopService has no field or method AddShopGate)
   FAIL	mcgame-server/internal/application/shop [build failed]
   ```

### Phần C (`internal/presentation/rtmp/handlers/npc/fix102_zombielair_test.go`)
Đỏ do chưa có các hàm phần C trên `app/zombielair` và `h/zombielair`:
```
internal\presentation\rtmp\handlers\npc\fix102_zombielair_harness_test.go:73:50: ft.h.OnStageBattleEnd undefined
internal\presentation\rtmp\handlers\npc\fix102_zombielair_harness_test.go:78:50: cannot use ft.h ... missing method ClickSpawn
internal\presentation\rtmp\handlers\npc\fix102_zombielair_harness_test.go:81:8: ft.h.OnLeave undefined
internal\presentation\rtmp\handlers\npc\fix102_zombielair_harness_test.go:84:8: ft.h.AfterBattle undefined
internal\presentation\rtmp\handlers\npc\fix102_zombielair_harness_test.go:96:23: ft.svc.RunOf undefined
FAIL	mcgame-server/internal/presentation/rtmp/handlers/npc [build failed]
```

## 4. Kết quả kiểm chứng thực tế (Phần D)

### `go vet ./...` & `go build -o bin/gameserver ./cmd/gameserver` & kiểm tra comment trong thân code
```
=== go vet ===
vet_exit=0
=== go build ===
build_exit=0
=== inline comments check ===
No inline comments found.
```

### `go test ./...`
Exit code: `0` (toàn bộ gói có test đều `ok`). Các gói trọng tâm:
```
ok  	mcgame-server/internal/application/zombielair	0.392s
ok  	mcgame-server/internal/application/dungeonrun	0.970s
ok  	mcgame-server/internal/application/quest	(cached)
ok  	mcgame-server/internal/application/shop	(cached)
ok  	mcgame-server/internal/presentation/rtmp/handlers/npc	3.171s
ok  	mcgame-server/internal/presentation/rtmp/handlers/quest	(cached)
ok  	mcgame-server/internal/presentation/rtmp/handlers/shop	0.389s
ok  	mcgame-server/internal/presentation/rtmp/handlers/scene	0.715s
?   	mcgame-server/internal/presentation/rtmp/handlers/zombielair	[no test files]
```

### `CGO_ENABLED=1 go test -race` (các gói đã đụng)
Exit code: `0`
```
ok  	mcgame-server/internal/application/zombielair	1.797s
?   	mcgame-server/internal/presentation/rtmp/handlers/zombielair	[no test files]
ok  	mcgame-server/internal/presentation/rtmp/handlers/npc	12.381s
ok  	mcgame-server/internal/application/quest	2.098s
ok  	mcgame-server/internal/presentation/rtmp/handlers/quest	1.740s
ok  	mcgame-server/internal/application/shop	1.644s
```

### Kiểm tra số dòng các file `.go` mới (quy định < 400 dòng)
```
 115 internal/application/zombielair/balance_m52.go
  41 internal/application/zombielair/config.go
  39 internal/application/zombielair/config_test.go
 184 internal/application/zombielair/exchange.go
 353 internal/application/zombielair/lair.go
 265 internal/application/zombielair/lair_test.go
  40 internal/application/zombielair/names.go
 172 internal/application/zombielair/play.go
 335 internal/application/zombielair/service.go
 102 internal/application/zombielair/spec.go
 185 internal/presentation/rtmp/handlers/zombielair/handler.go
 228 internal/presentation/rtmp/handlers/zombielair/inside.go
 200 internal/presentation/rtmp/handlers/zombielair/outside.go
 269 internal/presentation/rtmp/handlers/zombielair/rewards.go
  66 internal/presentation/rtmp/handlers/zombielair/tick.go
  15 internal/application/quest/zombie_lair_lock.go
  23 internal/application/shop/event_gate.go
  12 internal/presentation/rtmp/handlers/npc/zombie_lair.go
 388 internal/presentation/rtmp/handlers/npc/fix102_part_b_test.go
 168 internal/presentation/rtmp/handlers/npc/fix102_zombielair_harness_test.go
 327 internal/presentation/rtmp/handlers/npc/fix102_zombielair_test.go
 114 internal/presentation/rtmp/handlers/quest/zombie_lair_lock_fix102_test.go
  94 internal/application/shop/zombie_lair_shop_fix102_test.go
```

## 5. Bốn chốt dễ sai đã kiểm tra
1. Cả 10 cương thi đều gửi với NPC mẫu `1927` (`resCode = 2060100000027`, `type = 19`), cùng tập khóa payload, thông báo túi đầy trước trận giống hệt giữa con đúng và con sai. Đã kiểm qua `TestFix102_TenZombiePayloadsDoNotLeakAnswer`.
2. `dungeonLifecycle.SetLeaveHook` trong `cmd/gameserver/main.go` gọi cả `mazeHandler.OnLeave` và `zombieLairHandler.OnLeave`. Đã kiểm qua `TestFix102_MazeLeaveHookStillRuns`.
3. `stageDispatcher.Register(appzombielair.StageKey, zombieLairHandler.OnStageBattleEnd)` đặt sau vòng lặp `for _, spec := range appdungeonrun.AllSpecs()`.
4. `OnStageBattleEnd` ghi cờ đã hạ và khoản nợ thưởng `PendingOutcome` vào `Progress.Ext` trong **cùng một** `MutateProgress`. Trả thưởng có rollback đầy đủ (`ledger.Undo` + hoàn lại nhân vật) nếu lỗi. Đã kiểm qua `TestFix102_RewardRetryAndServiceRestart` và `TestFix102_BossSummonRefightAndNoDoubleGift`.

## 6. Chỗ khác TASK / điều chưa chắc
- Không có sai lệch luật chơi nào so với `TASK_FIX102.md`.
- Đã chỉnh nhẹ `ApplyBattleResult` trong `internal/application/zombielair/lair.go`: bỏ điều kiện `&& l.Phase == PhaseHunt` khi tính `cleared` để trận thắng con đúng thứ 5 bắt đầu trước hạn 10 phút nhưng xong sau hạn vẫn chuyển pha sang `cleared`.
- Chưa chơi thử trên client thật (Flash và H5): cần kiểm tra hiển thị tên tiếng Việt có dấu của 10 cương thi, 10 tọa độ có đi tới được không, độ khó Vua Cương Thi và nhạc/hình trận đấu.
- Chưa triển khai (`make game up` theo lệnh cấm); khi Claude triển khai cần chạy kèm biến `ZOMBIE_LAIR_TEST_OPEN=1` nếu muốn chơi thử ngoài lịch `2027-08-16`..`2027-08-18`.
