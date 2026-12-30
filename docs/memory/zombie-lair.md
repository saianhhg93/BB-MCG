# Sào Huyệt Cương Thi (Binh Đoàn Cương Thi, Lễ Vu Lan — `FIX_102`)

Phó bản sự kiện Vu Lan **một người chơi** trên khung `dungeonrun`: cấp 50+, 3 tầng (map `2010`, `2011`, `2012`), trả về Đông Huyền Thành (`9`).

## 1. Lịch mở & Chế độ chơi thử

Cấu hình duy nhất tại [`internal/application/zombielair/config.go`](../../internal/application/zombielair/config.go):

- **Mở:** `2027-08-16 00:00:00` giờ Việt Nam (`gametime.ICT`).
- **Kết thúc (không gồm mốc):** `2027-08-19 00:00:00` ICT (chơi được đến hết `2027-08-18 23:59:59`).
- **Hạn Cổ Đồng (`3901`):** `supabase/seeds/zzz_fix102_zombie_lair.sql` đặt `t = 202708182359` (có test `TestSeed3901MatchesConfigEndAt` khoá đồng bộ với `EndAt`).
- **Chơi thử ngoài lịch:** đặt biến môi trường `ZOMBIE_LAIR_TEST_OPEN=1` (đã khai báo trong `docker/docker-compose.yml`). Server sẽ ghi log `Warn` khi bật.

### Cách mở lại cho năm sau

1. Cập nhật `DefaultStartAt`, `DefaultEndAt` trong [`internal/application/zombielair/config.go`](../../internal/application/zombielair/config.go).
2. Cập nhật `t` trong [`supabase/seeds/zzz_fix102_zombie_lair.sql`](../../supabase/seeds/zzz_fix102_zombie_lair.sql) bằng `EndAt - 1 phút` dạng `YYYYMMDDHHmm`, áp vào DB.
3. Chạy `go test ./internal/application/zombielair/...` để kiểm `TestSeed3901MatchesConfigEndAt` và `TestScheduleBoundariesICT`.

## 2. Luật chơi & Số liệu tự đặt (`balance_m52.go`)

Mọi hằng số tự đặt nằm tại [`internal/application/zombielair/balance_m52.go`](../../internal/application/zombielair/balance_m52.go):

- **Q1 (lịch):** `2027-08-16` đến hết `2027-08-18` (giờ Việt Nam). Ngoài lịch ẩn NPC `1633` và đóng shop `117`.
- **Q2 (gợi ý):** Tiểu Cương Thi nêu đúng tên mục tiêu (*"Cương Thi <tên đúng>"*); 5 con đúng mang tên đó, 5 con sai mang tên lệch 1 dấu/chữ. Gửi cả 10 con bằng cùng NPC mẫu `1927` (`resCode = 2060100000027`, `type = 19`) để không lộ đáp án.
- **Q3 (thời gian):** mỗi phiên tối đa `60` phút; mỗi tầng `10` phút (cảnh báo khi còn `5` và `1` phút qua vòng `Tick` 2 giây). Hết 10 phút quái biến mất, pha về `idle`, giữ nguyên số con đúng đã tìm.
- **Q4 (quà tầng 3):** chỉ con đúng thứ 5 ở tầng 3 cho 1 `Túi Quà Tết Trung Nguyên` (`291`).
- **Q5 (Vua Cương Thi):** mỗi phiên gọi Vua `1` lần bằng `12` Cổ Đồng (xuất hiện ở `(900, 530)` với mẫu `1942`). Thua Vua được đánh lại trong phiên không mất thêm Cổ Đồng. Hạ Vua xong vẫn ở tầng 3 cho tới khi bấm Rời Sào Huyệt.
- **Q6 (đổi Cổ Đồng):** mỗi Cổ Đồng đổi `0,3 × BasicGetExp` theo cấp nhân vật cho nhân vật hoặc pet đang theo.
- **Q7 (M52 — % creature `2192`):**
  - Tầng 1 (`1405`): HP `2%`, Công `5%`, Thủ `8%`.
  - Tầng 2 (`1406`): HP `2%`, Công `6%`, Thủ `8%`.
  - Tầng 3 (`1430`): HP `3%`, Công `6%`, Thủ `8%`.
  - Vua (`1431`, kèm 2 × `1430`): HP `4%`, Công `7%`, Thủ `8%`.

### Phần thưởng theo script gốc

- Tầng 1 (con đúng): `1 × BasicGetExp`, `0,4 × BasicGetMoney` bạc khoá, `1` Cổ Đồng (`3901`).
- Tầng 2 (con đúng): `1,5 × BasicGetExp`, `0,75 × BasicGetMoney` bạc khoá, `1` Cổ Đồng.
- Tầng 3 (con đúng): `3 × BasicGetExp`, `1,5 × BasicGetMoney` bạc khoá, `1` Cổ Đồng (con thứ 5 thêm `291` ×1).
- Con sai: trừ `1` Cổ Đồng khi thắng trận (nếu còn `0` thì chỉ báo). Thua trận không mất gì.
- Vua Cương Thi: `6 × BasicGetExp`, `2 × BasicGetMoney` bạc khoá, `6741` ×1.

## 3. Khoá bảo mật & Nối dây (`main.go`)

- **K3:** 4 nhiệm vụ `5468, 5469, 5471, 5472` bị khoá quanh năm ở tầng service (`internal/application/quest/zombie_lair_lock.go`).
- **K4:** nhận vé miễn phí `3902` (khoá, `stack_max = 1`, hạn 24 giờ) bằng `ConsumeDailyUse` khoá `-5468`.
- **K6:** shop `117` (`3902`, `6741`) bị chặn qua `shopService.AddShopGate(117, zombieLairService.IsOpen)`.
- **Ghi nợ thưởng:** `OnStageBattleEnd` ghi cờ đã hạ và `PendingOutcome` vào `Progress.Ext` trong **cùng một** `MutateProgress`. `AfterBattle` / click NPC / `OnPreLogin` / `OnLogin` / `OnLeave` mới trả và hoàn tác đầy đủ nếu lỗi.
- **Bốn chốt dễ sai đã giữ trong `cmd/gameserver/main.go`:**
  1. Cả 10 cương thi dùng NPC mẫu `1927` và **xáo cả `Slot` lẫn toạ độ** (`FIX_102_R1`, `B3`) để mã bản sao gửi client không lộ con đúng.
  2. `dungeonLifecycle.SetLeaveHook` gọi cả `mazeHandler.OnLeave` và `zombieLairHandler.OnLeave`.
  3. `stageDispatcher.Register(appzombielair.StageKey, ...)` đặt **sau** vòng lặp `AllSpecs()`.
  4. Kiểm chỗ trống túi trước trận dùng cùng thông báo cho con đúng và con sai.
- **Sửa sau review (`FIX_102_R1`):**
  - `DungeonLifecycle.SetPreLoginCloseHook` gọi `zombieLairHandler.OnPreLoginClose` ngay trước `MarkLeft` trong `HandlePreLogin`, **chỉ** chuyển nợ `Ext.Pending` sang `SetPendingReward` (không gọi `tellLeave`, không trả thưởng lúc `char` đang giữ bản cũ, không xoá `Pending` khi `SetPendingReward` trả `ok=false`).
  - `app/zombielair/play.go` dùng lỗi nội bộ `errNoChange` để các tick yên tĩnh và `CancelFight` không ghi `UpdateProgress` vô ích.
- **Sửa sau review (`FIX_102_R2`):**
  - Nhánh `errNoChange` trong `mutate` kiểm `err != nil` và `run == nil` trước khi đọc `&run.Progress` (tránh panic khi phiên đóng đúng lúc tick kiểm tầng). `Tick` bỏ qua `dungeonrun.ErrRunNotFound`, không ghi log `Error`.
