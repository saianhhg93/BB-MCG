# RESULT `FIX_102 R1`: Sào Huyệt Cương Thi

**Nhánh:** `sandbox/fix85`
**Commit cục bộ:** `e5d40aa7` (`fix(fix102): R1 pre-login debt handoff, zero-write quiet ticks, shuffled spawn IDs and 11 rule tests`)
**Nền:** `b4c08e10`. **Chưa** `git push`, **chưa** deploy.

## 1. Test chứng minh lỗi trước và sau khi sửa

File: `internal/presentation/rtmp/handlers/npc/fix102_r1_proof_test.go` (chép từ `.handoff/REVIEW_FIX102_proof_test.go.txt`, đổi tên theo `FIX_102 R1`).

**Trước khi sửa (3 FAIL, 1 PASS):**
- `TestFix102R1_TickQuietWritesZero`: **FAIL** — `30 quiet ticks wrote 30 times`
- `TestFix102R1_SpawnIDsDoNotLeakAnswer`: **FAIL** — `lowest five ids are the right ones in 50 of 50 rolls`
- `TestFix102R1_ExpiryWithLifecycleTickMidBattle`: **PASS**
- `TestFix102R1_OtherChannelOrExpiredLoginKeepsDebt`: **FAIL** — `debt lost at login: 0`

**Sau khi sửa:** cả 4/4 đều **PASS**.

## 2. Những gì đã sửa

### Lỗi phải sửa
- **B1 (mất nợ thưởng khi đăng nhập kênh khác / quá giờ):**
  - Thêm móc riêng `SetPreLoginCloseHook` / `tellPreLoginClose` trong `internal/presentation/rtmp/handlers/instance/{dungeon_lifecycle,dungeon_rejoin}.go`, gọi ngay trước `MarkLeft` trong `HandlePreLogin` (không gọi `tellLeave`, không trả thưởng lúc `char` đăng nhập đang giữ bản cũ, không kích hoạt `mazeHandler.OnLeave`).
  - Thêm `OnPreLoginClose` trong `internal/presentation/rtmp/handlers/zombielair/rewards.go` chỉ gọi `handOffUnpaid`.
  - `handOffUnpaid` kiểm cả `ok` và `err` của `SetPendingReward`; nếu `err != nil || !ok` thì ghi log `Error` và **không** xoá `Pending`.
  - Đã nối `dungeonLifecycle.SetPreLoginCloseHook(zombieLairHandler.OnPreLoginClose)` trong `cmd/gameserver/main.go` và `fix102_zombielair_harness_test.go`.
- **B2 (tick 2s ghi DB vô ích):**
  - Thêm lỗi nội bộ `errNoChange` trong `internal/application/zombielair/play.go`. `mutate` trả `false` cho `MutateProgress` khi gặp `errNoChange` và vẫn trả `(lair, nil)` cho nơi gọi.
  - `ExpireFloor`, `WarnFloor`, `CancelFight` trả `errNoChange` khi không đổi trạng thái. Giữ nguyên chữ ký hàm.
- **B3 (mã quái lộ con đúng):**
  - Trong `internal/application/zombielair/lair.go` (`StartFloor`), dựng danh sách đủ `total = needRight + WrongPerFloor` con, xáo cả `slotOrder` lẫn `posOrder` rồi mới gán `Slot` theo thứ tự đã xáo. Vị trí vẫn không trùng.

### Sửa nhỏ
- **N1:** `outcomeMessage` trong `handlers/zombielair/rewards.go` nhắc thêm `" và 1 Túi Quà Tết Trung Nguyên"` cho con đúng thứ 5 ở tầng 3.
- **N2:** `flushOwed` và `settleGain` trả `(allPaid, bagFull)`; `leaveLair` bỏ câu `"Không thể xử lý yêu cầu, vui lòng thử lại."` khi lỗi do túi đầy.
- **N3:** Đã xoá hằng `scriptPrefix` không dùng trong `handlers/zombielair/handler.go` và phương thức `SetPets` (kèm import `apppet`) không dùng trong `app/zombielair/service.go`.

## 3. 11 test luật còn thiếu và kết quả kiểm tra đột biến

File: `internal/presentation/rtmp/handlers/npc/fix102_r1_missing_a_test.go` (`M1–M6`) và `fix102_r1_missing_b_test.go` (`M7–M11`).

| Mục | Test | Luật đột biến đã gỡ thử | Kết quả khi đột biến |
|---|---|---|---|
| 1 | `TestFix102R1_M1_LeaveWithOwedBagRoomVsFullAndSetPendingFalse` | (a) Bỏ `!ok` trong `handOffUnpaid`; (b) Bỏ `flushOwed` trong `OnLeave` | Cả 2 **RED** (`Pending, got 0`; `exp=0 money=0 coins=0 pending=1`) |
| 2 | `TestFix102R1_M2_PreLoginPaysOnceAndUpdatesChar` | Vô hiệu `*charOut = *next` trong `settleGain` | **RED** (`exp=0 money=0 coins=1`) |
| 3 | `TestFix102R1_M3_SixtyMinExpiryWithLifeTickMidBattle` | Bỏ `if conn != nil && conn.IsInBattle() { continue }` trong `expireRun` | **RED** (`life.Tick closed run during battle`) |
| 4 | `TestFix102R1_M4_FifthZombieWonAfterTenMinExpiryClearsFloor` | Thêm lại `&& l.Phase == PhaseHunt` khi tính `cleared` | **RED** (`found=5 phase="idle" gift=1`) |
| 5 | `TestFix102R1_M5_FailureRollbacksBattleSummonTransport` | (a) Bỏ `CancelFight`; (b) Bỏ `UndoLedger` khi `SummonBoss` lỗi; (c) Bỏ `RollbackEnter` khi chuyển map lỗi | Cả 3 **RED** (`failed StartStageBattle must clear ActiveFight`; `must refund 12 coins, got 0`; `transport failure must end run`) |
| 6 | `TestFix102R1_M6_InBattleRejectsInsideAndZeroHPBlocked` | (a) Vô hiệu `h.inBattle` trong `insideCaller`; (b) Vô hiệu `char.CurrentHP <= 0` | Cả 2 **RED** (`in-battle must not open guide menu`; `0 HP player must not start battle or set ActiveFight`) |
| 7 | `TestFix102R1_M7_Level49TicketErrorRefundAndBoundTicket` | (a) Bỏ kiểm `char.Level < MinLevel`; (b) Bỏ `RefundDailyUse`; (c) Đổi `IsBound: false` | Cả 3 **RED** (`level 49 must not consume daily quota, got 1`; `failed ticket grant must refund daily quota, got 1`; `ticket 3902 must be bound`) |
| 8 | `TestFix102R1_M8_Floor3FifthRequiresRoomForCoinAndGift291SameMsg` | Bỏ cộng `Floor3GiftItemID` trong `battleBagGrants` | **RED** (`right=[] wrong=[Hãy kết thúc trận đấu trước.]`) |
| 9 | `TestFix102R1_M9_BossGuardsAndN1N2Messages` | (a) Bỏ `l.BossSummoned` ở cả `inside.go` lẫn `lair.go` (chỉ gỡ ở `inside.go` vẫn được `lair.go` chặn); (b) Bỏ chuỗi túi 291 (`N1`); (c) Đổi `if !bagFull` thành `if !bagFull \|\| bagFull` (`N2`) | Cả 3 **RED** (nổ đúng câu kiểm tương ứng) |
| 10 | `TestFix102R1_M10_WrongSlotOrWrongBossNIDIgnored` | (a) Bỏ `af.Slot != slot`; (b) Bỏ kiểm `af.IsBoss != (bossNID == BossSpawnNPC)` | Cả 2 **RED** (`mismatched slot/bossNID must be ignored: pending=1 active=<nil>`) |
| 11 | `TestFix102R1_M11_FiveAndOneMinWarnOnceAndNPC1633OnlyMap9` | (a) Bỏ `l.Warned[mark]` ở cả `tick.go` và `lair.go` (chỉ gỡ 1 chỗ vẫn được chỗ kia chặn); (b) Bỏ `mapID != appzombielair.EntryMapOutside` trong `AddTo` | Cả 2 **RED** (`expected exactly one 5-min warning, got 5`; `NPC 1633 must not appear on map 14`) |

Tất cả file sản xuất đã được hoàn nguyên ngay sau khi đột biến; bộ test chính thức chạy lại xanh toàn bộ.

## 4. Kết quả kiểm tra thực tế

- `go vet ./...`: **exit 0**
- `go test ./...`: **exit 0** (tất cả gói có test đều `ok`)
- `CGO_ENABLED=1 go test -race` (`app/zombielair`, `h/zombielair`, `h/instance`, `h/npc`, `app/quest`, `h/quest`, `app/shop`): **exit 0**
  - `ok mcgame-server/internal/application/zombielair 1.589s`
  - `ok mcgame-server/internal/presentation/rtmp/handlers/instance 1.899s`
  - `ok mcgame-server/internal/presentation/rtmp/handlers/npc 12.639s`
- `go build -o bin/gameserver ./cmd/gameserver`: **exit 0**
- Kiểm tra comment trong thân file `.go`: `No inline comments found.`
- Số dòng file đã sửa/tạo: tất cả `<= 400` dòng (`dungeon_lifecycle.go` = `400`, `lair.go` = `358`, `service.go` = `330`, `fix102_r1_missing_a_test.go` = `301`, `rewards.go` = `286`, `fix102_r1_missing_b_test.go` = `285`, `inside.go` = `230`, `play.go` = `179`, `fix102_r1_proof_test.go` = `132`).

## 5. Tài liệu đã cập nhật
- `docs/memory/zombie-lair.md`
- `docs/CHANGELOG_FIXES.md`

## 6. Điều chưa làm
- Chưa `git push`, chưa `make game up` (deploy), chưa chơi thử trên client Flash/H5.
- Không có migration hay seed mới (theo yêu cầu R1).
