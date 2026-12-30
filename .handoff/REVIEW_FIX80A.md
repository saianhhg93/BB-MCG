# REVIEW `FIX_80A`

**Kết luận:** **`NEED REVISION`**. Khung phiên, tách cảnh, luật cổng, chỉ số M35 và phần thưởng đúng thiết kế. Còn 2 lỗi chức năng, 1 phần test chưa đúng yêu cầu và 3 sửa nhỏ, gom thành `FIX_80A_R1`.
**Người review:** Claude. **Ngày:** 27/12/2026. **Phạm vi:** `007c1a34..3af2a5e0`, 6 commit.
**Cách làm:** đọc diff và test, chạy lại kiểm tra, đọc DB cục bộ ở chế độ chỉ đọc, chạy một test thăm dò ngoài repo. Không sửa code, không ghi DB. **Chưa chơi thử trong game.**

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 1. Đối chiếu yêu cầu

| Phần | Kết quả |
|---|---|
| A. Bảng phiên, tách cảnh | **Đạt, trừ R1.** RLS bật, 10 function chỉ `service_role` và `postgres` gọi được. Mỗi nhân vật chỉ có một dòng `in`. Báo rời được gọi sau khi nhả khoá `SceneManager`. Mã phiên 0 vẫn dùng chung một phòng như cũ |
| B. Vào, rời, hết giờ | **Đạt, trừ R2, R4, R6.** Kiểm đủ từng người trước khi trừ vé. Đã chặn cả ba đường `ToMovable`, hồi nhóm, theo dấu; hai đường sau chặn trước khi trừ vật phẩm |
| C. Cổng, rương, nhiệm vụ | **Đạt.** Cổng phải thuộc map đang đứng (`GetTeleportDestinationFromMap`), nên không gửi mã cổng tầng khác để nhảy tầng được |
| D. Boss, M35, thưởng | **Đạt, trừ R5, R6.** Bảng E3 khớp số mình tự tính từ DB. Mỗi người chỉ có một phần thưởng Pharaoh mỗi phiên, kể cả khi đánh lại; chặn ngay trong câu SQL (`reward_state = 'none'`) |
| E. Test đi trọn, tài liệu | **Chưa đạt test (R3).** Tài liệu đủ |

## 2. Việc phải sửa (`FIX_80A_R1`)

### R1. Hai người ghi tiến độ cùng lúc thì mất dữ liệu (lỗi)

`MutateProgress` ([service.go](../internal/application/dungeonrun/service.go)) chép tiến độ, nhả khoá, ghi cả khối vào DB, rồi đè lại bộ nhớ. Hai lời gọi chồng nhau thì lời gọi sau xoá mất phần của lời gọi trước.

**Đã tái hiện:** 5 người cùng trả 1457, mỗi lần ghi DB giả lập 3 ms. Cả 20/20 lượt đều mất dữ liệu. Lượt đầu chỉ ghi được 1/5 người và cổng 1418 không mở. `-race` không bắt được lỗi này.

Trong game, có thể mất: ghi nhận trả nhiệm vụ, boss hoặc Bồi Táng Phẩm đã hạ, rương đã mở, mốc đã báo giờ. Cổng thường vẫn cứu được nhờ luật Q1. Nhưng boss và Bồi Táng Phẩm đã hạ có thể đánh lại được, và `FIX_80B` sẽ dùng chung hàm này.

**Sửa:** cho các lần ghi tiến độ của **cùng một phiên** chạy lần lượt, từ lúc đọc tới lúc cập nhật bộ nhớ, bằng khoá riêng theo phiên. Không giữ `s.mu` khi gọi DB. Không gọi callback khi đang giữ khoá phiên.
**Test 🔴:** 5 người trả cùng lúc với kho dữ liệu giả ghi chậm, đủ 5/5 và cổng mở. Thêm ca hạ boss trùng lúc báo giờ, còn đủ cả hai.

### R2. Bị mời ra giữa trận: không được đưa ra ngay khi hết trận (lỗi)

`OnStageBattlePlayEnd` gọi `FlushPendingEvictAfterBattle`, nhưng handler `EndBattle` chạy bước này ở `h/combat/battle.go:433`, còn `ClearBattle()` mãi ở dòng 601. Lúc đó `IsInBattle()` vẫn đúng nên hàm luôn thoát sớm. Người chơi phải đợi lượt quét, tối đa 30 giây. Trong lúc chờ, họ vẫn là thành viên phiên và có thể bị kéo vào trận tiếp theo.

**Sửa:** đưa ra sau `ClearBattle()`. Không chuyển `ClearBattle()` lên trước phần phát thưởng.
**Test 🔴:** mời ra khi đang đánh, chạy handler `EndBattle` thật, kiểm ngay: map 9, mã phiên 0, `left`, vẫn nhận thưởng của trận đó.

### R3. Test đi trọn chưa dùng handler thật (E1)

`desert_treasure_e2e_fix80a_test.go` gọi thẳng `OnQuestFinished`, `OnStageBattleEnd`, `CheckAndUnlockGate`, và đổi tầng bằng `SetSceneInfo`. Trước khi bấm rời ở NPC 194, test tự gọi `MarkLeft` cho cả hai người, nên việc rời bằng NPC **chưa được kiểm**. Test này cũng không nối `SetInstanceHooks`.

Không test nào của `FIX_80A` gọi `SceneChange`, `ChangeLine`, `GroupLeave`, `GroupKick`, `FinishQuest`, `UseTrack` hay handler `EndBattle`. Đây là các chỗ nối chính của đợt này, và TASK có yêu cầu.

**Sửa:**
1. Test đi trọn: vào bằng NPC 198, qua 4 cổng bằng `SceneChange`, trả nhiệm vụ bằng `FinishQuest` qua event bus, kết thúc trận bằng handler `EndBattle` (gói `battlePlayEnd` của client), rời bằng NPC 194. Nối móc như `main.go`. Bỏ hai lời gọi `MarkLeft`. Nếu vướng import vòng thì đặt test ở gói riêng.
2. Thêm các ca còn thiếu:
   - `SceneChange(1418)` khi chưa trả 1457: vẫn ở map 500.
   - Trưởng nhóm dùng phù ra ngoài: thành viên ở lại, người vào sớm nhất lên thay.
   - Nhóm 2 người, một người `GroupLeave`: người kia ở lại, mở được cổng.
   - `GroupKick`; `ChangeLine` sang kênh khác và về đúng kênh đang ở.
   - Theo dấu người trong phó bản: không mất vật phẩm.
   - Nhóm 3 người thắng 684: cả 3 được tính quái 324.

### R4. Hoàn vé trả sai món (nhỏ)

`rollbackTickets` ([dungeon_entry.go](../internal/presentation/rtmp/handlers/npc/dungeon_entry.go)):
- Luôn trả vé **không khoá**. Vé 293 là thưởng nhiệm vụ nên vốn bị khoá.
- Khi ô vé cũ đã bị xoá, server có thể đặt vé vào ô khác mà không báo client xoá ô cũ, nên có thể hiện thừa một vé.

**Sửa:** trả đúng trạng thái khoá và đẩy đúng các ô đã đổi. Nên dùng `OpenLedger` và `Undo` như ở rương. Test: vé khoá, chồng 1 và chồng 2, tạo phiên lỗi, túi giống hệt lúc đầu.

### R5. Trưởng nhóm hết máu vẫn mở được trận (nhỏ)

`tryHandleDesertTreasureBattleClick` loại người hết máu khỏi đội, kể cả trưởng nhóm. Khi đó thành viên bị kéo vào trận, còn trưởng nhóm nhận dữ liệu của trận mình không tham gia.
**Sửa:** trưởng nhóm không đủ điều kiện vào trận thì từ chối và báo lý do. Có test.

### R6. Dọn nhỏ

- `OnStageBattleEnd` bỏ qua mọi lỗi của `MutateProgress` và `SetPendingReward`. DB lỗi thì mất thưởng Pharaoh mà không có dấu vết. Ghi log lỗi kèm mã phiên, NPC, nhân vật.
- `expireRun` cho từng người rời một, nên khi hết giờ, người còn lại nhận liên tiếp thông báo "đã trở thành trưởng nhóm mới". Không báo đổi trưởng khi phiên đang hết giờ.
- `h/instance/stage_playend.go`: thứ tự import sai `gofmt`. RESULT ghi file cũ chỉ lệch do CRLF, nhưng file này sạch ở `007c1a34` và lệch vì dòng import mới.

## 3. Đã chạy lại

- `go vet ./...` và `go test ./...`: đạt.
- `-race`: đạt ở 16 gói (`infra/rtmp`, utils, 5 gói `app/`, 9 gói handler).
- DB: 2 bảng có RLS; quyền 10 function đúng; 11 dòng id 48–58 đều cấp 60.
- Container dựng sau commit cuối, nạp 177.216 bản ghi, không có log lỗi.
- File Go mới dài nhất 391 dòng. Không đụng `.as`, H5, `quietMethods`. `git status` chỉ còn `.handoff/`.

## 4. Ghi chú, không cần sửa

- Migration kèm 2 function của `FIX_78` (`consume_item_daily_use`, `refund_item_daily_use`) do `db diff` in lại.
- Thưởng Pharaoh: 4673 đang phát **khoá**, 5122 **không khoá**. TASK không quy định điểm này.
- Trưởng nhóm mất mạng thì phiên chưa đổi trưởng, đúng B6. Người còn lại không mở được trận cho tới khi người đó vào lại, rời phiên hoặc phiên hết giờ. Nên để ý khi chơi thử.

**Sau khi R1–R6 đạt:** chơi thử theo mục 5 của `TASK_FIX80A.md`, rồi tới `TASK_FIX80B.md` theo M33.
