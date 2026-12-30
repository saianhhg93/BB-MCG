# Review `FIX_79`: Hành Lang Vô Tận, Kiếp Nạn Vô Ưu, Thí Luyện

**Kết luận: `NEED REVISION`.** Phần luật chơi, tiến độ, chỉ số boss và dữ liệu quà đúng TASK. Còn **1 lỗi phải sửa (R1)**: quà vào túi trong DB nhưng client không hiện cho tới khi đăng nhập lại. Sửa bằng một commit nhỏ `FIX_79_R1`, kèm R2–R6.

- **Phạm vi:** `9caad3ab..111928da`, 5 commit, 57 file. Không có `.as`, H5, `.handoff/` hay `dispatcher.go` (`quietMethods`).
- **Test mình tự chạy (`GOARCH=amd64`):** `go test ./...`, `go vet ./...` và `gofmt` sạch. `-race` xanh ở 8 gói: `stagerun`, `instance`, `combat`, `events`, và handler `npc`, `instance`, `combat`, `item`.
- **Chưa kiểm:** chưa ai thử trong game. Mình không chạy lại seed vì chỉ được đọc DB, và không dựng lại các test đỏ trên nền cũ.

## 1. Kết quả theo 6 điểm

| Điểm | Kết quả | Ghi chú |
|---|---|---|
| 1. Phần A, khung chung | **Đạt, trừ R2, R4** | Hằng số K1a, K1b, K2, K6 khớp TASK. Lỗi đọc không ghi đè; khoá theo nhân vật bao trọn đọc, sửa, ghi. Mỗi trận ghi một lần, không cần `battlePlayEnd`. Rớt mạng khi còn đồng đội vẫn được tính thắng; người cuối rớt mạng thì tính thua |
| 2. Phần B, Hành Lang | **Đạt, trừ R1** | Tầng lấy theo map đang đứng, kiểm lại lúc vào trận. Hết chữ cứng "Tầng 11/12", hết quái thay thế |
| 3. Phần C, Kiếp Nạn | **Đạt, trừ R1, R5** | 9 NPC đúng. Nhận thường và trực tiếp dùng chung một lượt mỗi ngày. Lỗi giữa chừng thì hoàn vàng và vật phẩm |
| 4. Phần D, Thí Luyện | **Đạt, trừ R1, R3, R6** | 5 map và NPC khớp DB. Lượt đặt lại theo ngày, giữ `kt`. Thắng sau giờ không tính. Bộ hẹn giờ bỏ qua người đang đánh |
| 5. Phần E, seed và tài liệu | **Đạt** | DB có đúng 24 vật phẩm, 86 dòng, số lượng khớp K4, K5, K7 và bảng túi Hành Lang. `onUPP` đủ ba loại điểm. Tài liệu còn vài chỗ nhỏ ở mục 3 |
| 6. Chốt | `NEED REVISION` | Vì R1 |

## 2. Phải sửa trong `FIX_79_R1`

### R1. Quà không hiện trong túi (chặn PASS)

**Chỗ lỗi:** `SendLedgerBagUpdates` trong `internal/presentation/rtmp/utils/ledger_callbacks.go`. Đây là đường gửi túi của **mọi** món quà do ba hệ phát.

| Trường hợp | Đang gửi | Client H5 hiểu là |
|---|---|---|
| Món mới | `onAddItem` với dữ liệu ô túi | Chỉ là **dòng thông báo** "nhận được…", không thêm ô túi. Hàm này cần dạng `{t, i, s, n, q, c, tt}`, nên thông báo cũng sai |
| Cộng vào ô có sẵn | `onUpdateCharactorSlot` | **Không có** trong H5, bị bỏ qua |
| Túi tạm | `onUpdateTempBag` | **Không có** trong H5 |

- H5 dùng `onAddCharactorSlot` để thêm ô và `onUpChaSlotStackNum` để đổi số lượng. Server gọi hai tên này ở 65 và 12 dòng khác; hai tên sai chỉ có ở file mới.
- Bản Flash đã dịch ngược thiếu phần định nghĩa các callback này, nên mình chỉ đối chiếu trực tiếp được với H5.

**Người chơi thấy:** thắng tầng 1 Hành Lang nhưng không thấy túi 4926. Nhận Linh Vũ nhưng số trong túi không đổi. Đăng nhập lại mới thấy. Đồ không mất.

**Sửa:** repo đã có sẵn cách đúng.
- Ô thay đổi: `SendInventoryChanges` (`utils/inventory_changes.go`).
- Món mới: `onAddCharactorSlot` với `BuildClientItemDTO`, giống `SendLedger` (`utils/ledger_push.go`).
- Bỏ `onUpdateTempBag`: `Ledger.Room` đã từ chối khi túi đầy.
- Muốn có dòng thông báo thì gửi thêm `onAddItem` đúng dạng như `h/combat/reward_callbacks.go`.

**Test:** 🔴 một món mới gửi đúng một `onAddCharactorSlot`; cộng dồn gửi đúng một `onUpChaSlotStackNum` với thứ tự `(id, số lượng, sid)`; không còn hai tên callback sai.

### R2. Lưu tiến độ thất bại mà không để lại dấu vết

Trong ba hàm `OnStageBattleEnd` (Hành Lang), `OnNineFloorBattleEnd` và `OnTrialsBattleEnd`, lỗi từ `Update` bị bỏ qua. Trận đã đánh dấu là đã ghi nên không thử lại. DB lỗi đúng lúc đó thì mất trận thắng và log không có gì.

**Sửa:** ghi log lỗi kèm nhân vật, hệ, tầng, mã trận. Thử lại một lần.
**Test:** repo lỗi lần đầu, thành công lần hai: tiến độ vẫn có.

### R3. Vào Thí Luyện lỗi giữa chừng làm mất lượt của người đứng trước

`EnterTrialsFloor` kiểm cả nhóm trước, đúng TASK. Nhưng khi trừ lượt, nó lưu từng người và đổi luôn vị trí trong DB. Người thứ hai lưu lỗi thì hàm thoát: người thứ nhất đã mất lượt, và vị trí trong DB là map Thí Luyện dù chưa được đưa đi.

**Sửa:** lưu xong cho cả nhóm rồi mới đổi vị trí. Có người lỗi thì trả lại trạng thái của những người đã lưu.
**Test:** 🔴 nhóm 2 người, người thứ hai lưu lỗi: người thứ nhất giữ nguyên lượt và vị trí.

### R4. Trả nhiều gói quà chờ, gói sau lỗi thì gói trước không báo client

`FlushPending` trả cả kết quả lẫn lỗi, nhưng các handler thấy lỗi là thoát. Gói đã vào túi không được gửi về client.

**Sửa:** vẫn gửi `res.Changes` khi `GrantedCount > 0`, kể cả khi có lỗi, và ghi log lỗi. Đang có 4 chỗ lặp cùng đoạn code này; nên gộp thành một hàm.

### R5. Vẫn vào được Kiếp Nạn khi đang ở phó bản Quỷ Hút Máu

C1 cấm bắt đầu trong map phó bản. `isRestrictedNineFloorMap` dựa vào `copy_flag` và vài dải số. Map 69 có `copy_flag = 0` và không nằm trong dải nào, nên lọt.

**Sửa:** thêm map 69 và một dòng test.

### R6. Thắng Thí Luyện lại hoàn thành nhật ký của Kiếp Nạn

Mục nhật ký `38` trong `data.data_tbl_diary` là "Hoàn thành Kiếp Nạn Vô Ưu", tối đa 1 lần, 30 điểm năng nổ. `OnTrialsBattleEnd` cũng ghi mục này. Người chơi thắng ải 1 Thí Luyện là được 30 điểm mà không cần đánh Kiếp Nạn. DB không có mục nhật ký nào cho Thí Luyện.

Lỗi có từ code cũ (`TrialsStart` đã ghi `38`), nhưng trước đây Thí Luyện đóng nên không ai gặp. `FIX_79` mở hệ này ra nên lỗi mới có tác dụng.

**Sửa:** bỏ lời gọi ghi `38` trong `OnTrialsBattleEnd`, giữ ở `OnNineFloorBattleEnd`.
**Test:** 🔴 thắng Thí Luyện không ghi `38`; thắng Kiếp Nạn ghi đúng một lần cho mỗi người.

## 3. Nên dọn cùng lúc, không chặn

- `Dispatcher.seen` lưu mã trận mãi, không bao giờ xoá. `Battle.MarkStageRecorded` đã chống trùng, nên bỏ `seen` hoặc giới hạn kích thước.
- `AttachNineFloorBoss` ở tầng service không còn ai gọi ngoài test. Xoá.
- `docs/memory/stage-runs.md` nhắc `party.go`, file này không tồn tại.
- **Test nói rộng hơn thực tế:**
  - Test 20 lần song song chỉ kiểm khoá của `StateStore`, chưa gọi hàm nhận quà thật.
  - Đầu file `stage_rewards_fix79_test.go` ghi có kiểm 3012 ×3 cần 3 ô, nhưng không có test đó.
  - Nên thêm cả hai.

## 4. Đã kiểm, không có vấn đề

- **Bỏ chạy và rớt mạng:** rớt mạng dùng lệnh rời riêng, không bật cờ bỏ chạy, nên không làm cả nhóm mất trận thắng.
- **Lách mất mạng Thí Luyện:** ngắt kết nối giữa trận vẫn đi qua `EndBattle` và bị trừ mạng.
- **Đăng nhập khi hết giờ ở map Thí Luyện:** vị trí trong DB được đổi trước khi client gọi `sceneLogin`, nên vào đúng map 9. Còn giờ thì H5 tự hỏi lại đồng hồ khi vào map.
- **Hai boss, quái phụ, cấp boss:** công thức khớp K2. Test dựng đủ 22 đội hình từ DB thật.
- **Điểm xuất hiện:** cả 5 map Thí Luyện có điểm an toàn trong DB, không rơi về (100, 100).
- **Server:** container đang chạy, log 6 giờ gần nhất không có dòng `error`, `panic` hay `fatal`.

## 5. Sau `FIX_79_R1`

1. Gemini nộp 1 commit và `RESULT_FIX79_R1.md`. Không cần đổi seed hay DB.
2. Claude review lại phần sửa.
3. Người dùng chơi thử 4 mục ở mục 5 của `TASK_FIX79.md`. Mục 1 (nhận túi, mở ra đủ món) là chỗ R1 làm hỏng, nên **thử sau khi có R1**.
