# FIX_54 — Tinh Cung, Phó Bản Sao & Kết Quả Trận (`battlePlayEnd` Dual-Mode)

Ngày thực hiện: `2026-12-24`  
Base commit: `8f745fe0` (sau `FIX_53`)

## 1. Tóm tắt thay đổi

`FIX_54` xử lý 8 hạng mục trên 3 nhóm commit cục bộ (không đổi DB schema, không đổi seed, không đổi asset H5/Flash):

1. **Kết quả trận & 6 RPC notify WS (Commit `3a7396dc` — Bước 1–4):**
   - Thêm helper `combat.EndMarkerType(battle, winner)` (`internal/domain/combat/star_end_marker.go`): trả `1` **chỉ khi** trận là `BattleTypeStarInstance` và phe người chơi thắng; mọi trường hợp khác (thua, bỏ chạy, trận thường thắng, `nil`) trả `0`.
   - Áp dụng `EndMarkerType` cho cả 3 đường kết thúc trận: lệnh thường (`commands.go`), nhóm/round support (`round_support.go`), và timeout (`timeout_rounds.go` qua `endPlaybackForBattle`, giữ nguyên `endPlayback(result)` cho `watchdog.go` trả `type: 0`).
   - `battlePlayEnd` (`handlers/combat/battle.go`):
     - Chuyển `s.time` sang mili giây (công thức tính điểm `ComputeScore` vẫn dùng giây).
     - Chế độ kép trên WebSocket (H5): trận thường và trận Sao thua trả `nil` (không gây `unknown txid`); trận Sao thắng trả `{r: 1, s: ...}` (hoặc fallback khác `nil` nếu `OnBattleEnd` lỗi). RTMP (Flash) giữ nguyên `{success, rewards}` cho trận thường và `{r: 1, s}` cho Sao thắng.
     - Vẫn đẩy đủ callback EXP, tiền, vật phẩm, `onSetCharState` cho trận thường trên WS.
   - Thêm 6 RPC vào `ws_notify_rpcs.go`: `us`, `upMedal`, `mazeLeave`, `preySoul`, `resetTalentSlot`, `upTalentStone` (giữ `battlePlayEnd` ngoài danh sách vì là Dual-mode).
   - **Ghi nhận nghi vấn (không sửa theo phạm vi):** `UpMedal` (`handlers/medal/actions.go`) hiện đẩy `pushStatRefresh` và trả `opResultWire(res)` qua `_result` thay vì đẩy `onUpMedal`, có thể khiến bảng huy chương trên H5 chưa tự cập nhật UI sau khi bị chặn `_result`.

2. **Tinh Cung & Phó Bản Sao (Commit `3af5a889` — Bước 5–7):**
   - Thêm `SettleExpiredSlots` / `SettleExpired` (`internal/application/star/settle.go`): tự chốt các cung quá hạn `finishDate` thành `level++`, `tid` tương ứng, `finishDate = 0`. Được gọi khi đăng nhập (`handlers/auth/login_payload.go`, trước `AggregateEquipmentStats`), khi `Begin`, và khi `ClickWarMap`.
   - `SpeedUp` (`internal/application/star/speedup.go` + `handlers/star/speedup.go`): mỗi viên Tinh Toái giảm 5 phút, kẹp trần còn `now + 2s`, kiểm tra quyền sở hữu và `templateID` vật phẩm, trả `n = 0` không trừ viên nào nếu cung đã quá hạn.
   - `Finish` (`internal/application/star/service.go`): dung sai sớm `2000ms` (`starFinishToleranceMs`), gọi lặp lại khi đã hoàn tất (`FinishDate <= 0 && Level > 0`) là idempotent.
   - Wire format (`encoding.go`, `login_snapshot.go`, `handlers/star/addition.go`): cung rảnh gửi `finishDate: -1` (DB vẫn lưu `0`); `tid` luôn là `templateID` của cấp hiện tại (`0` ở cấp 0 kể cả khi đang luyện).
   - `starinstance` (`application/starinstance/service.go`, `handlers/starinstance/click.go`): `ClickWarMap` trả `0` khi thiếu nhân vật, `-5` khi hết lượt, `-2` khi chưa đủ cấp sao; tạo trận trước khi gửi `updateWarMapStatus` và gọi `RefundWarMapAttempts` hoàn lượt + trả `{c: 0}` nếu tạo trận lỗi.

3. **Tiền luyện cung (Commit `532094ac` — Bước 8):**
   - Thêm `ErrInsufficientSilver`, `BeginResult`, `BeginWithReceipt` (`internal/application/star/service.go`). `Begin` bọc `BeginWithReceipt`.
   - Trừ **bạc** theo `char.SelectedMoneyType`: `2` → `char.Money` (`"money"`), mặc định → `char.MoneyBind` (`"moneyBind"`). Không bao giờ trừ `char.Gold`. Thiếu bạc từ chối bằng `ErrInsufficientSilver` không sửa nhân vật hay state.
   - `handlers/star/handler.go`: đẩy `onMinusMoney(charID, currencyKey, spent, newBalance)` khi `spent > 0`; thêm thông báo `"Không đủ bạc"` vào `starErrorMessages`.

## 2. File đã sửa / thêm mới

- **Commit `3a7396dc`:**
  - `internal/domain/combat/star_end_marker.go` (mới), `star_end_marker_test.go` (mới)
  - `internal/application/battle/timeout_rounds.go`, `timeout_star_fix54_test.go` (mới)
  - `internal/infrastructure/rtmp/ws_notify_rpcs.go`, `ws_notify_rpcs_test.go`
  - `internal/presentation/rtmp/handlers/combat/{battle,commands,round_support}.go`, `battle_end_fix54_test.go` (mới)
- **Commit `3af5a889`:**
  - `internal/application/star/{encoding,login_snapshot,service,service_test,speedup}.go`, `settle.go` (mới), `fix54_test.go` (mới)
  - `internal/application/starinstance/{service,service_test}.go`
  - `internal/presentation/rtmp/handlers/auth/login_payload.go`
  - `internal/presentation/rtmp/handlers/star/{addition,speedup}.go`
  - `internal/presentation/rtmp/handlers/starinstance/click.go`, `click_fix54_test.go` (mới)
- **Commit `532094ac`:**
  - `internal/application/star/{service,service_test}.go`
  - `internal/presentation/rtmp/handlers/star/handler.go`, `begin_fix54_test.go` (mới)

## 3. Kiểm chứng

Log đầy đủ: `logs/build_test_fix54_20261224.log` (`GOARCH=amd64 CGO_ENABLED=1`).

- `gofmt -l`: sạch (0 file lệch)
- `go vet ./...`: exit `0`
- `go build -o bin/gameserver.exe ./cmd/gameserver`: exit `0`
- `go test -p 4 -count=1 ./...`: exit `0`
- `go test -race -count=1` (9 package):
  - `internal/domain/combat`: PASS (`1.572s`)
  - `internal/application/battle`: PASS (`2.224s`)
  - `internal/application/star`: PASS (`1.616s`)
  - `internal/application/starinstance`: PASS (`1.489s`)
  - `internal/infrastructure/rtmp`: PASS (`8.203s`)
  - `internal/presentation/rtmp/handlers/combat`: PASS (`1.723s`)
  - `internal/presentation/rtmp/handlers/auth`: PASS (`3.713s`)
  - `internal/presentation/rtmp/handlers/star`: PASS (`1.331s`)
  - `internal/presentation/rtmp/handlers/starinstance`: PASS (`1.331s`)

## 4. Rollback

`git revert` các commit `FIX_54` (`532094ac`, `3af5a889`, `3a7396dc`), sau đó dựng lại `mcgame-server` (`docker compose -f docker/docker-compose.yml up -d --build mcgame-server`). Không có thay đổi DB schema; dữ liệu cung đã lưu vẫn đọc được bằng mã cũ.
