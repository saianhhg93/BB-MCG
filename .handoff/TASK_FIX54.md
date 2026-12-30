# TASK FIX_54: Tinh Cung không lên cấp, Phó bản Sao bị khóa, `_result` thừa trên H5

**Người thực thi:** Gemini. **Trạng thái:** ĐÃ DUYỆT ngày 24/12/2026, gồm Bước 0 đến Bước 8, dựng lại server và commit cục bộ. **Chưa** được `git push`. Mục 7 không nằm trong phần duyệt.
**Điều kiện:** người dùng báo đã push `FIX_52` + `FIX_53`. Bước 0 vẫn phải kiểm tra lại.
**Nền:** `main` tại `8f745fe0`. Chỉ tạo commit mới. Không `git push`, không viết lại lịch sử.

## 1. Nguyên nhân

### 1A. Dòng `scene result for unknown txid` sau trận

- Log 24/12, 18:05:50: `conn_id 3` gọi `battlePlayEnd` với `txid 188`, server trả `{success, rewards}`.
- Trận thường: H5 gọi kiểu `notify`, không chờ trả lời, nên bản tin này thừa.
- Trận Sao thắng: H5 gọi kiểu `call` và chờ `{r, s}`. Flash cũng vậy (`StarBattleReport.as:775`).
- Vì vậy `battlePlayEnd` là **Dual-mode**. **Không** thêm vào `wsNotifyOnlyRPCList`.

### 1B. Sáu RPC cùng loại

`us`, `upMedal`, `mazeLeave`, `preySoul`, `resetTalentSlot`, `upTalentStone`: mọi lời gọi trong bundle H5 đều là `notify`. Tên của chúng cũng không nằm trong bảng chuỗi mã hóa của bundle. H5 đã bỏ qua `_result`, nên ngừng gửi không làm mất dữ liệu nào.

Flash vẫn dùng `Responder` cho phần lớn các RPC này, nên Flash phải nhận `_result` như cũ. `shouldSuppressWSResult` chỉ chặn trên WebSocket.

### 1C. Bảng tổng kết Phó bản Sao

Đọc mã thấy hai lỗi, **chưa xác nhận trong game**:

1. **Bảng không mở.** Cả hai client chỉ mở khi dấu kết thúc có `type` khác 0 và `result == 1` (`BattleStage.as`, hàm `exec` của H5). Server luôn gửi `type: 0`.
2. **Thời gian sai đơn vị.** Cả hai client chia `s.time` cho 1000 (`StarBattleReport.as:563`), tức là chờ mili giây. Server gửi giây, nên bảng sẽ hiện `00:00`.

`docs/memory/battle-combat.md` ghi `type=1` khi người chơi thắng. Điều đó sai với cả mã server lẫn client: `type` khác 0 nghĩa là mở bảng Sao.

### 1D. Tinh Cung hiện số âm và không lên cấp (Flash)

Log 24/12, `conn_id 8` (Flash), Cung Cự Giải (loại 4):

- 18:16:13 bắt đầu, 18:17:11 và 18:17:22 dùng Tinh Toái. Server nhận và trả lời cả hai lần.
- Sau đó **không có** `finishStarLvUp [4]` nào. DB vẫn là `level 0` với `finishDate` đã qua.

Chuỗi nguyên nhân:

1. Server chỉ tăng cấp khi client gọi `finishStarLvUp`. Dùng Tinh Toái chỉ đặt `finishDate = now - 1ms` (`application/star/speedup.go`).
2. Flash tính `_interval = (finishDate - giờ client) / 1000`, chỉ sửa thành 1 khi `<= 0`, rồi mới `Math.round` (`CharactorPanel.as:9133-9158`). Giờ client lệch vài chục mili giây thì `_interval` là khoảng `0.05`, làm tròn thành `0`.
3. `new Timer(1000, 0)` chạy vô hạn: số đếm xuống âm và `TIMER_COMPLETE` không bao giờ chạy, nên không có `finishStarLvUp`.

Lỗi phụ thuộc độ lệch giờ nên lúc bị lúc không: Cung Bạch Dương dùng Tinh Toái lúc 18:16:05 và hoàn tất bình thường. H5 không bị số âm vì dùng `Math.max(1, Math.round(...))`.

Hai điểm yếu đi kèm:

- `Finish` không có dung sai. Client làm tròn xuống có thể gọi sớm tối đa 0,5 giây, bị từ chối, rồi không gọi lại.
- Server trừ 1 Tinh Toái và xóa **toàn bộ** thời gian. Cả hai client hiển thị 5 phút mỗi viên (`MINUS_TIME_PER_ITEM = 300000`) và gửi số lượng. Server cũng không kiểm tra `itemID` có đúng là Tinh Toái của cung đó không, nên vật phẩm nào cũng dùng được.

### 1E. Cung đã luyện xong vẫn bị khóa trong Phó bản Sao (cả hai client)

- Cả hai client chỉ đọc cấp cung khi `finishDate == -1` (`StarInstanceMap.as:571`, `starBattleLevels` của H5). Server gửi `0` cho cung đang rảnh, nên client coi cấp là 0 và khóa.
- Khớp với log: Bạch Dương đã cấp 1 nhưng người dùng chỉ gọi được `clickWarMap [4,1]`, tức cung **đang luyện**. Server trả `-2` vì cung đó chưa xong.
- `Begin` lưu `tid` của cấp **sắp đạt**. Client hiểu `tid` là cấp **hiện tại** (`CharactorPanel.as:9138`), nên khi đang luyện hiện sai hình, sai tổng cấp và mở thừa một cấp trong bản đồ.

### 1F. Các lỗi khác khi vào phó bản và bắt đầu luyện

1. **Sai mã trả lời.** Với client, `-3` là "Chưa khiêu chiến cấp trước đó" và `-5` là "Số lần khiêu chiến đã hết". Server dùng `-3` cho hết lượt và `-5` cho không tìm thấy nhân vật.
2. **Mất lượt khi không tạo được trận.** `ClickWarMap` trừ lượt trước; tạo trận lỗi thì chỉ ghi log và vẫn trả `{c:1}`.
3. **Trừ sai loại tiền.** `Begin` trừ `char.Gold` (vàng). Client ghi "Số **bạc** thăng cấp yêu cầu" (`STAR_REQ_TIP_U[3]`) và kiểm tra `money`/`moneyBind`. Server cũng không báo client số dư mới.

## 2. Quy tắc

- Tuân theo `CLAUDE.md`. File `.go` mới dưới 300 dòng, không comment trong thân hàm.
- Không đổi công thức điểm, phần thưởng, chỉ số, schema DB, seed, bundle H5 hay SWF. Không sửa tay dữ liệu người chơi.
- Trong DB, cung rảnh vẫn lưu `finishDate: 0`. Chỉ đổi thành `-1` khi gửi cho client.
- Không đụng `.handoff/` (trừ `RESULT.md`), `docs/plans/UPGRADE_TO_OFFICIAL_PARITY_PLAN.md`, `docs/research/OFFICIAL_CLIENTS_ANALYSIS.md`.
- Mã khác với mô tả ở đây thì dừng phần đó và ghi vào `RESULT.md`, không tự đoán.

## 3. Các bước

### Bước 0: Chuẩn bị

Ghi `git rev-parse HEAD`, `git status --short` và `git rev-list --count origin/main..HEAD`. Kết quả lệnh cuối phải là `0` (đã push). Khác `0` thì dừng và hỏi người dùng.

### Bước 1: Một quy tắc chung cho trận Sao

Thêm vào `internal/domain/combat` (file mới, vì `battle.go` đã hơn 1.100 dòng) một method, ví dụ `(b *Battle) EndMarkerType(result int) int`:

- Trả `1` khi `b` khác `nil`, `BattleType == BattleTypeStarInstance` và `result == 1`.
- Còn lại trả `0`.

### Bước 2: Dấu kết thúc trận

Dùng method trên ở ba nơi có thể kết thúc trận Sao:

| File | Vị trí |
|---|---|
| `handlers/combat/commands.go` | `endAction` |
| `application/battle/timeout_rounds.go` | `endPlayback`, gọi từ `sendTimeoutBattlePlayList` |
| `handlers/combat/round_support.go` | `releaseOrphanedBattleClient` (`ended` có thể là `nil`) |

Giữ `type: 0` ở `watchdog.go` (trận bị hủy) và `pet_duel.go`.

### Bước 3: Trả lời của `battlePlayEnd`

File: `internal/presentation/rtmp/handlers/combat/battle.go`, hàm `EndBattle`.

1. `s.time` gửi mili giây. `OnBattleEnd` vẫn nhận **giây**, để điểm không đổi.
2. Ở **cuối hàm**, nếu là WebSocket và `EndMarkerType` bằng `0` thì trả `nil, nil`. Dispatcher không gửi `_result` khi kết quả là `nil`.
3. Trận Sao thắng luôn phải có trả lời trên cả hai client, kể cả khi `OnBattleEnd` lỗi. Nếu thiếu, H5 chờ 10 giây rồi báo lỗi.
4. Hai nhánh trả sớm (không có `battleID`, không tìm thấy trận) giữ nguyên, vì lúc đó không biết loại trận.
5. RTMP (Flash) giữ nguyên, trừ đơn vị của `s.time`.

### Bước 4: Danh sách notify

1. Thêm 6 RPC ở mục 1B vào `wsNotifyOnlyRPCList`.
2. Trong `ws_notify_rpcs_test.go`, chuyển các tên này từ `awaitedRPCs` sang `notifyRPCs`; `preySoul` chưa có thì thêm mới.
3. Giữ `battlePlayEnd` và các RPC còn lại trong `awaitedRPCs`.

Trước khi thêm, mở từng handler và xác nhận dữ liệu H5 cần đã được đẩy bằng callback riêng. RPC nào chỉ trả dữ liệu qua `_result` thì vẫn thêm vào danh sách (H5 vốn không đọc), nhưng ghi vào `RESULT.md` là nghi vấn H5 không cập nhật giao diện. **Không sửa thêm** trong task này.

### Bước 5: Tinh Cung hoàn tất đúng (`internal/application/star/`)

1. **Tăng tốc** (`speedup.go`), thêm hằng `5 phút/viên`:
   - Số viên muốn dùng: `useItem == true` thì lấy cả chồng (client có thể gửi `num = 0`), ngược lại lấy `num`. `num <= 0` thì từ chối.
   - Chỉ dùng tối đa số viên cần thiết, tức thời gian còn lại chia 5 phút, làm tròn lên. Trả `n` bằng số viên thật sự đã trừ.
   - Vật phẩm phải thuộc nhân vật và có `TemplateID` bằng `starSpeedUpItemIDs[starType]`. Sai thì từ chối và không trừ.
   - `finishDate` mới = `finishDate - n × 5 phút`, nhưng không nhỏ hơn `now + 2000ms`. Mức 2 giây giúp Flash làm tròn ra ít nhất 1 và tự gọi `finishStarLvUp`.
   - Cung đã hết giờ, hoặc còn không quá 2 giây: **không trừ viên nào**, trả `n: 0` và `finishDate = now + 2000ms`. Đây cũng là cách gỡ cung đang kẹt.
2. **Hoàn tất** (`Finish`): chấp nhận sớm tối đa 2 giây. Cung đang rảnh và đã có cấp thì trả trạng thái hiện tại thay vì lỗi, để client thoát khỏi màn hình đang luyện. Không tăng cấp lần hai.
3. **Chốt cung quá giờ:** tách vòng lặp có sẵn trong `Begin` thành một hàm dùng chung (file mới). Gọi hàm này ở `Begin`, khi đăng nhập (trước khi tính chỉ số) và trong `ClickWarMap` trước khi kiểm tra cấp cung.

### Bước 6: Dữ liệu cung gửi cho client

1. Dùng một hàm chung tạo bản ghi cung cho `StateToWire`, `StarFlagLoginJSON` và callback `onAddStarAddition`: `finishDate <= 0` thì gửi `-1`.
2. `tid` luôn là mẫu của **cấp hiện tại**, kể cả khi đang luyện; cấp 0 thì `tid = 0`. `Begin` không đổi `tid`; mọi chỗ tăng cấp phải cập nhật `tid`. `Load` tính lại `tid` theo `level` để tự sửa dữ liệu cũ. Không tìm thấy mẫu thì giữ `tid` đang có.
3. Cập nhật các test cũ đang mong `finishDate: 0` trong dữ liệu gửi client.

### Bước 7: Vào Phó bản Sao (`starinstance`)

1. Hết lượt trả `-5`. Không tìm thấy nhân vật trả `{c:0}`. Giữ `-2` cho chưa đủ cấp cung. Không dùng `-3` trong task này.
2. Tạo trận lỗi thì hoàn lại lượt đã trừ cho mọi thành viên, không gửi `updateWarMapStatus`, trả `{c:0}`.

### Bước 8: Tiền luyện cung

`Begin` trừ **bạc** theo `SelectedMoneyType`, cùng quy tắc với `charHasMoney`/`charDeductMoney` trong `handlers/item/handler.go`. Thiếu bạc thì từ chối và không trừ. Thành công thì gửi `onMinusMoney` theo mẫu có sẵn, với `money` hoặc `moneyBind`. Giữ nguyên `req_money`. Không hoàn lại vàng đã trừ trước đây.

## 4. Test bắt buộc

| Phần | Trường hợp |
|---|---|
| `EndMarkerType` | Sao thắng = 1; Sao thua, Sao bỏ chạy, trận thường thắng, `nil` = 0 |
| Dấu kết thúc | Kết thúc bằng lệnh và bằng hết giờ: Sao thắng có `type 1`, trận thường có `type 0` |
| `battlePlayEnd` trên WS | Trận thường trả `nil`; Sao thua trả `nil`; Sao thắng trả `{r:1, s}`; Sao thắng mà `OnBattleEnd` lỗi vẫn khác `nil` |
| `battlePlayEnd` trên RTMP | Trận thường vẫn trả `{success, rewards}`; Sao thắng trả `{r:1, s}` |
| Phần thưởng | Trận thường trên WS vẫn gửi đủ callback EXP, tiền, vật phẩm, `onSetCharState` |
| Đơn vị thời gian | Trận 65 giây: `s.time` khoảng 65000, điểm giống trước khi sửa |
| Tăng tốc | Còn 68 phút, có 98 viên, chọn dùng hết: trừ 14, `n = 14`, `finishDate = now + 2000`; dùng 3 viên: giảm đúng 15 phút |
| Tăng tốc | Cung đã quá giờ: không trừ viên nào, `n = 0`; sai loại vật phẩm hoặc vật phẩm của người khác: từ chối, không trừ |
| Hoàn tất | Sớm 1,5 giây: được; sớm 3 giây: từ chối; gọi hai lần: chỉ tăng một cấp |
| Chốt quá giờ | Dữ liệu `{tid:37, level:0, finishDate đã qua}` thành `level 1, tid 37` khi đăng nhập và khi `clickWarMap [4,1]` |
| Dữ liệu cung | Cung rảnh gửi `-1`; cung cấp 0 đang luyện gửi `tid 0`; cung cấp 1 đang luyện lên 2 gửi `tid` cấp 1; sau `addStarAddition` vẫn là `-1` |
| Vào phó bản | Hết lượt = `-5`; chưa đủ cấp = `-2`; tạo trận lỗi = `0` và lượt không đổi |
| Tiền | Trừ đúng `money` hoặc `moneyBind`, `Gold` không đổi, có `onMinusMoney`; thiếu bạc thì không trừ gì |
| Notify | 6 RPC bị chặn `_result` trên WS và vẫn được trả trên RTMP; `battlePlayEnd` không bị chặn |

Chạy với `GOARCH=amd64` và ghi kết quả thật vào `RESULT.md`:

```text
gofmt -l (các file đã sửa)
go vet ./...
make build
go test ./...
go test -race (các package đã sửa)
```

## 5. Triển khai và tài liệu

1. `make game up` để dựng lại server. Không cần khởi động lại edge vì không đổi file tĩnh.
2. Tạo `docs/FIX_54_STAR_PALACE_AND_BATTLE_RESULT.md`. Cập nhật `docs/CHANGELOG_FIXES.md` (dòng mới liền bảng), `docs/memory/battle-combat.md` (sửa ý nghĩa của `type`), `docs/memory/star-instance-system.md` (`time` là mili giây, mã `-2`/`-3`/`-5`), `docs/memory/star-system.md` (`finishDate: -1`, ý nghĩa `tid`, 5 phút mỗi viên, trừ bạc; bỏ câu `FIX_22` nói `Cancel` hoàn 50% `starPnt` vì mã không làm vậy) và `docs/memory/online-rpc-compat.md` (6 RPC notify, `battlePlayEnd` Dual-mode).
3. Commit cục bộ, tách: kết quả trận (Bước 1–4), Tinh Cung và Phó bản Sao (Bước 5–7), tiền luyện cung (Bước 8), tài liệu. Chỉ `git add` đúng file của task.
4. Viết `.handoff/RESULT.md` rồi dừng, chờ nghiệm thu.

**Rollback:** `git revert` các commit `FIX_54`, rồi `make game up`. Không có thay đổi schema; dữ liệu cung đã lưu vẫn đọc được bằng mã cũ.

## 6. Người dùng test lại

| # | Client | Thao tác | Kết quả mong đợi |
|---:|---|---|---|
| 1 | H5 | Đánh thắng, thua và bỏ chạy một trận thường | Thưởng đúng, đi lại được, console không có `unknown txid` |
| 2 | Cả hai | Thắng một trận Phó bản Sao | Mở bảng tổng kết, đúng thời gian, số lần chết và số sao |
| 3 | Cả hai | Đóng bảng tổng kết | Rời trận và đi lại được |
| 4 | Cả hai | Thua một trận Phó bản Sao | Không mở bảng, rời trận bình thường |
| 5 | H5 | Lưu Cài đặt; nâng huy chương; rời mê cung; săn linh hồn pet; nâng và đặt lại thiên phú pet | Chạy như trước, console không có `unknown txid` |
| 6 | Flash | Lặp lại mục 5 | Chạy như trước |
| 7 | Flash | Đăng nhập, mở tab Tinh Cung | Cung Cự Giải đang kẹt đã là Lv.1 |
| 8 | Cả hai | Luyện một cung, dùng Tinh Toái đủ thời gian | Khoảng 2 giây sau lên cấp, không có số âm, trừ đúng số viên |
| 9 | Cả hai | Luyện một cung ngắn và chờ hết giờ | Tự lên cấp |
| 10 | Cả hai | Bắt đầu luyện | Trừ bạc, không trừ vàng, số dư cập nhật ngay |
| 11 | Cả hai | Mở bản đồ Phó bản Sao, chọn cấp 1 | Bạch Dương và Cự Giải mở, vào trận được, thấy hình đối thủ |

## 7. Ngoài phạm vi, cần người dùng quyết định

Khi **thua** trận Sao, `OnBattleEnd` trả `NewStarPnt = 0` và `EndBattle` vẫn gửi `setStarPoint(0)`. Điểm sao trên màn hình có thể về 0 cho tới khi đăng nhập lại; DB không bị trừ. Không sửa trong task này nếu chưa được duyệt thêm.

Các điểm khác của Tinh Cung và Phó bản Sao, cũng không sửa trong task này:

- **Vào phó bản khi cung đang luyện.** Client mở sẵn cấp sắp đạt, server từ chối bằng `-2`. Giữ cách của server.
- **Phải thắng cấp trước mới được đánh cấp sau.** Client có sẵn thông báo (`-3`) nhưng server chưa kiểm tra.
- **Đi theo nhóm.** Mọi thành viên bị trừ lượt nhưng chỉ trưởng nhóm được đưa vào trận. Cần một task riêng.
- **Hủy luyện trên Flash.** Đồng hồ cũ không dừng nên chữ đếm có thể xuống âm, rồi client gọi `finishStarLvUp [0]`. Lỗi nằm trong SWF, không ảnh hưởng dữ liệu.
- **Nâng tư chất** (`addStarAddition`) luôn trừ `Money` và không gửi số dư mới.
