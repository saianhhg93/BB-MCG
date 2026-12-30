# Review `FIX_66`: Lõi nhiệm vụ và khoá thưởng miễn phí

**Kết luận cuối (vòng 3, commit `07e403a3`): `PASS` cho toàn bộ `FIX_66`** (gồm `R1` và `R2`). Còn lại là test trong game. Xem mục 8.

> Mục 1–6 là review vòng 1 trên `aa648682`, mục 7 là vòng 2 trên `47533026` (`NEED REVISION`), giữ nguyên để tra cứu.

**Kết luận vòng 1: `NEED REVISION`.** Có 1 lỗi hồi quy chặn duyệt (`N1`, PvP) và 4 lỗi vừa nên sửa cùng lượt (`N2`–`N5`). Phần còn lại đạt yêu cầu, không phải làm lại.

- Phạm vi: `2da79005..aa648682` (9 commit cục bộ). Không đụng `.as`, bundle H5, migration, `quietMethods`.
- Lượt sửa đặt tên `FIX_66_R1`: thêm commit mới trên `aa648682`, không amend, chưa `git push`.

## 1. Kết quả từng phần

| Phần | Kết quả | Ghi chú |
|---|---|---|
| D. Khoá thưởng miễn phí | Đạt, còn `N2`, `N3` | Treo máy, 5 lượt quét mỗi ngày, Thí Luyện, Kiếp Nạn, Dota, Mê Trận, kiểm map cổng, chặn cửa map trống trước khi trừ vé: đúng |
| A. Thông báo và nhận thưởng trận | **Chưa đạt** (`N1`) | `Q1`, `Q2` đúng. `Q12` chặn được nhận lặp nhưng chặn nhầm người chơi bị thách đấu |
| B1–B2. Nhận nhiệm vụ | Đạt | Phí `rt` 1–4, hoàn tiền khi lưu lỗi, `T1`/`T3`, `takeBuildQuest`, bảng treo thưởng: đúng |
| B3–B4. Trả nhiệm vụ | Đạt một phần (`N4`, `N5`, `N6`) | Chọn quà `at=2/3` và hoàn tác khi lỗi ghi DB: đúng. Còn hở khi túi đầy và ở nhiệm vụ vòng |
| C. NPC và boss | Đạt | 9 NPC, 23 nhiệm vụ boss, lọc `sub_type <= 0`: đúng |
| Tài liệu | Đạt, còn `N8` | 5 file `docs/memory/` và changelog khớp với code, trừ các điểm phải sửa dưới đây |

## 2. Đã kiểm chứng

- `go vet ./...` và `go test ./...` toàn repo (`GOARCH=amd64`): đạt.
- `go test -race` cho `application/{quest,combat}`, `domain/combat`, `handlers/{quest,combat,npc}`: đạt.
- Build `./cmd/gameserver` ra thư mục tạm: đạt.
- DB compose (chỉ đọc): không dòng quà nào thiếu mẫu vật phẩm, trang bị hoặc pet, nên bước kiểm trước không làm kẹt nhiệm vụ.
- `N1`, `N2` và phía server của `N3` đã tái hiện bằng test tạm ngoài repo. `N4`–`N7` và phần H5 của `N3` kết luận từ đọc code.
- Chưa chạy thử trong game.

## 3. Lỗi phải sửa trong `FIX_66_R1`

### N1. Người bị thách đấu PvP không được dọn trận (nghiêm trọng, hồi quy)

**Ở đâu:** `HasPlayerParticipant` tại `internal/domain/combat/battle.go:911`; `EndBattle` tại `internal/presentation/rtmp/handlers/combat/battle.go`.

**Nguyên nhân:** hàm chỉ nhận `p.Side == SidePlayer`. `StartPVPBattle` và `StartTeamPVPBattle` (`internal/application/combat/pvp.go`) đặt người bị thách và cả đội B ở `SideEnemy`, nên họ bị coi là người ngoài.

**Tái hiện:** trận PvP đã kết thúc, người ở `SideEnemy` gọi `battlePlayEnd`:

```
res = {success:false}   battleID vẫn = "b-review-pvp"   onSetCharState = không gửi
```

**Hậu quả:** sau mỗi trận PK, người bị thách không được lưu HP/MP/SP, vẫn hiện "đang đánh" với người xung quanh, không xác nhận dọn trận (`AckBattleCleanup`) và bị loại khỏi PK ngẫu nhiên. Trước `FIX_66` họ được dọn bình thường.

**Cách sửa:**

1. `HasPlayerParticipant` nhận người chơi ở **cả hai phe**: bỏ điều kiện `Side`, giữ `!IsNPC`, loại `Character` và so `EntityID`.
2. `EmitBattleEnded` tính `won` theo phe của chính người gọi. Hiện `won` luôn so với `SidePlayer`, nên người bị thách thua lại tính là thắng (có từ trước). `EmitMonsterKilled` chỉ phát khi người gọi thật sự thắng.
3. Nhánh từ chối: nếu connection đang trỏ đúng trận đó thì `ClearBattle()` và gửi trạng thái bình thường cho riêng người gọi. Không phát thưởng, không đụng vào trận. Giữ `success:false`.
4. Nhánh gọi lặp (`!firstClaim`): chỉ `ClearBattle()` và đổi trạng thái khi `GetBattleID()` rỗng hoặc trùng `battleID` của lần gọi. Tránh xoá nhầm trận mới khi lời gọi cũ đến trễ.

**Test cần thêm:** PvP 1v1 và PvP đội, cả hai phe gọi `battlePlayEnd`: ID trận được xoá, có `onSetCharState`, HP được lưu, gọi lần hai không xử lý lại. Một ca lời gọi trễ của trận cũ khi đang ở trận mới. Một ca người ngoài có connection còn trỏ vào trận.

### N2. Mở lại bảng quét nhanh hiện sai số trận (vừa)

**Ở đâu:** `InitSweepPanelForChar`, `internal/application/quest/task_sweep.go:112`.

**Tái hiện:** bắt đầu quét loại 3 với 2 trận rồi mở lại bảng: `battleCount=5`, `gold=8`, trong khi `taskSweepLeftTimeCheck` trả `gold=3`.

**Hậu quả:** client đếm 15 phút thay vì 6 phút và hiện sai giá vàng.

**Cách sửa:** khi nhiệm vụ đang quét, lấy `sweepRounds` đã lưu cho cả `battleCount` và `gold`. Khi không quét, giữ như hiện tại.

**Test:** quét 2 trận, mở lại bảng, kỳ vọng `battleCount=2` và giá vàng của 2 trận.

### N3. Quét đã hết giờ khi offline thì kẹt trên H5 (vừa)

**Ở đâu:** trường `st` trong `InitSweepPanelForChar`.

**Nguyên nhân:** `st` không có giới hạn trên. Quét 1 giờ trước trả `st=3600000`. H5 tính thời gian còn lại bằng 0, mà bộ đếm chỉ gửi `taskSweepEnd` khi giảm từ số dương về 0, nên không bao giờ gửi. Người chơi không nhận được thưởng, cũng không quét tiếp được, trừ khi trả 1 vàng hoặc huỷ. Flash xử lý được số âm nhưng cũng kẹt khi đúng 0.

**Cách sửa:** giới hạn `st` tối đa bằng tổng thời gian trừ 2.000 ms, với tổng = thời gian mỗi trận × số trận đã lưu. Client sẽ đếm 2 giây rồi tự gửi `taskSweepEnd`. Không sửa bundle H5.

**Test:** quét xong từ lâu, `st` nhỏ hơn tổng thời gian ít nhất 1 giây, và `FinishSweep` sau đó phát thưởng.

### N4. Quà mốc vòng mất im lặng khi túi đầy (vừa)

**Ở đâu:** `applyLoopMilestoneBonus`, `internal/application/quest/loop_completion.go:341`.

**Nguyên nhân:** `AddItemWithBind` lỗi thì hàm `return` mà không báo. *Bảo Rương Thần Bí* (4837) không nằm trong bước kiểm chỗ trước. Lỗi có từ trước, nhưng TASK mục B3 yêu cầu kiểm chỗ cho nhiệm vụ vòng.

**Cách sửa:** tính trước quà mốc của vòng sắp hoàn thành (`state.Ft + 1`), gộp vào `grants` để kiểm chỗ cùng quà thường. Thiếu chỗ thì trả `MsgBagFull` và không đổi gì. Phát quà mốc qua `ledger` để hoàn tác được.

**Test:** túi đầy ở đúng mốc: báo túi đầy, vật phẩm nộp còn nguyên, nhiệm vụ còn active. Dọn một ô rồi trả lại thì nhận đủ.

### N5. Hoàn vật phẩm khi túi đầy làm client giữ ID cũ (vừa)

**Ở đâu:** `CompleteQuestWithChoice` (`complete_quest.go:334-343`) và `completeLoopChildQuestUnlocked` (`loop_completion.go:214-223`).

**Nguyên nhân:** code trừ vật phẩm nộp trước rồi mới gọi `ledger.Room`. Nếu một chồng đã bị trừ hết, `Undo` tạo lại nó bằng `ItemRepository.Create`, hàm này luôn cấp **ID mới**. Client không được báo nên vẫn giữ ID cũ, món đó không dùng được cho tới khi đăng nhập lại.

**Cách sửa:** khi thất bại sau khi đã `Undo`, gửi thay đổi từ `ledger.Drain()` cho client. Đã có sẵn hàm đẩy trong `internal/presentation/rtmp/utils/ledger_push.go`; service cần trả ledger hoặc danh sách thay đổi kèm lỗi để handler dùng. Cách này phủ mọi nhánh lỗi, kể cả lỗi DB. Giữ thứ tự trừ rồi kiểm chỗ, vì ô vừa trống được tính là chỗ cho quà.

**Test:** nộp hết một chồng khi túi không đủ chỗ cho quà: vật phẩm còn đủ số lượng và client nhận được ID mới. Repo giả trong test phải luôn cấp ID mới khi `Create`; `b3ItemRepo` hiện giữ ID cũ nên không bắt được lỗi này.

## 4. Lỗi nhẹ

| Mã | Vấn đề | Yêu cầu |
|---|---|---|
| `N6` | Nhiệm vụ vòng: lỗi `Upsert`, `grantLoopChild` hoặc `Deactivate` xảy ra sau khi đã phát quà và xoá nhiệm vụ, nên vòng bị kẹt. Lỗi xoá tiến độ (`questRepo.Delete`) chỉ ghi log | Sửa trong `R1`: hoàn tác vật phẩm, pet thưởng, nhân vật và khôi phục nhiệm vụ khi các bước này lỗi. Đẩy việc xoá pet nộp và thưởng bang xuống sau khi trạng thái vòng đã lưu |
| `N7` | Nhiệm vụ 2570 vừa nộp pet vừa thưởng pet. Bước kiểm trước đã trừ pet nộp, nhưng `pet/contract.go` kiểm lại sức chứa khi pet nộp chưa bị xoá. Kho pet đầy thì không trả được | Sửa trong `R1` nếu gọn; nếu không, báo rõ "kho pet đầy" và ghi vào tài liệu |
| `N8` | `complete_quest.go` thật **413 dòng** (báo cáo ghi 394), vượt mức 400 của TASK. `service.go` thật 1.688 dòng (báo 1.497), `npc_click.go` thật 927 (báo 801) | Tách `complete_quest.go`. Đếm bằng `wc -l` và sửa số trong báo cáo |
| `N9` | Code không còn dùng: `PushQuestProgress`, `AddQuestPayloads`, `MsgNotEnoughBindSil`, `MsgNotEnoughBindGld`, `MsgNotEnoughGold` | Xoá sau khi `grep` xác nhận không còn nơi gọi |
| `N10` | `quest` và `autotask` có khoá nhân vật riêng, không chung với `item.Service.LockCharacter`. Mỗi kết nối chạy tuần tự nên rủi ro thấp | Không cần sửa trong `R1`; ghi vào `docs/memory/npc-quest-system.md` |

## 5. Điều kiện để `PASS`

1. `N1`–`N6` và `N8` đã sửa. `N1`–`N6` có test, test mới của `N1`–`N5` phải **đỏ** trên `aa648682` và **xanh** sau khi sửa.
2. `go vet`, `go test ./...`, `-race` cho các gói đã đụng và `make build` đều đạt.
3. Changelog và `docs/memory/` (`quest-battle-rules`, `quest-loop-system`, `maze-sth-autotask`, `npc-quest-system`) được cập nhật.
4. Kết quả ghi vào `.handoff/RESULT_FIX66_R1.md`. Commit cục bộ, không `git push`.

## 6. Test trong game cần thêm vào §8 của TASK

- [ ] PK 1v1: sau trận cả hai người đi lại, đánh quái và PK tiếp được; HP của **người bị thách** đúng sau khi đăng nhập lại.
- [ ] Quét nhanh loại 3 với 2 trận: đóng rồi mở lại bảng, vẫn hiện 2 trận và đúng thời gian.
- [ ] H5: bắt đầu quét, thoát game quá thời gian quét, vào lại mở bảng: tự nhận thưởng sau vài giây.
- [ ] Trả nhiệm vụ nộp hết một chồng vật phẩm khi túi đầy: món được hoàn vẫn dùng được ngay.
- [ ] Trả nhiệm vụ vòng ở mốc có *Bảo Rương Thần Bí* khi túi đầy: có câu báo, dọn túi rồi trả lại thì nhận được rương.

## 7. Review vòng 2: `FIX_66_R1` (`aa648682..47533026`)

### 7.1. Kết quả từng mục

| Mục | Kết quả | Ghi chú |
|---|---|---|
| `N1` PvP | Đạt | Nhận người chơi cả hai phe, `won` tính theo phe người gọi, lời gọi trễ không xoá trận mới, người ngoài được gỡ trạng thái. Đủ 4 ca test |
| `N2`, `N3` Quét nhanh | Đạt | Dùng `sweepRounds` đã lưu cho số trận và giá vàng; `st` bị chặn ở tổng thời gian trừ 2.000 ms |
| `N4` Quà mốc vòng | Đạt | Kiểm chỗ trước, phát qua `ledger` |
| `N5` Hoàn vật phẩm | Đạt | `FinishQuest` gửi `ledger.Drain()` cho client khi lỗi. Test mới chỉ kiểm có `onAddCharactorSlot`, chưa kiểm ID trong gói tin |
| `N6` Hoàn tác nhiệm vụ vòng | **Chưa đạt** | Vật phẩm, nhân vật, trạng thái vòng: đúng. Tiến độ nhiệm vụ: không giữ được, xem 7.3 |
| `N7` Nhiệm vụ 2570 | Đạt | Cần 1 chỗ trống trong kho pet, có câu báo và đã ghi tài liệu |
| `N8` Tách file | Đạt | `complete_quest.go` 156 dòng, `complete_precheck.go` 262. `task_sweep.go` tăng từ 396 lên 404, gom lại khi tiện |
| `N9`, `N10`, tài liệu | Đạt | Đã xoá 5 hàm/hằng thừa; changelog và 4 file memory đã cập nhật. Riêng câu về `N6` trong `quest-loop-system.md` phải sửa theo `R2` |

### 7.2. Đã kiểm chứng

HEAD của repo đã đi tiếp tới `736a9729`, nên mình xuất riêng hai commit ra thư mục tạm để chạy.

- 7 test `FIX66R1` (gồm cả `N6`): **đỏ** trên `aa648682`, **xanh** trên `47533026`.
- Trên `47533026`: `go vet ./...` đạt; `go test ./...` đạt (3 gói cần `supabase/` và một file trong `docs/reports/` được chạy lại sau khi thêm file); `-race` cho 4 gói đã đụng đạt; build `./cmd/gameserver` đạt.
- Trên HEAD `736a9729`: `go vet`, `go test ./...` và build đạt. Các commit sau không đổi `application/quest` và `handlers/combat/battle.go`, nên 7.3 và 7.4 vẫn còn ở HEAD.
- Chưa chạy thử trong game.

### 7.3. `N6`: nhiệm vụ được khôi phục rồi lại bị xoá (nhẹ, nhưng là tiêu chí §5)

**Ở đâu:** `completeLoopChildQuestUnlocked`, `internal/application/quest/loop_completion.go`.

**Nguyên nhân:** code xoá tiến độ nhiệm vụ trước, rồi mới lưu trạng thái vòng. Khi bước sau lỗi, `rollbackAll` gọi `questRepo.Save` với **ID cũ**. Server thật dùng `CachedQuestRepository`:

- `Delete` đưa ID vào danh sách chờ xoá; `Save` đưa nhiệm vụ trở lại bộ nhớ nhưng không gỡ ID khỏi danh sách đó.
- Lần ghi xuống DB kế tiếp chạy `update` rồi `delete`, nên dòng bị xoá.

**Tái hiện** với `CachedQuestRepository` thật và DB giả:

```
in memory: true
flush err=<nil> log=[update delete] rowInDB=false
```

Nếu người chơi không nằm trong cache, `Save` với ID cũ chỉ là `update` trên dòng đã xoá, nên cũng không khôi phục được. Repo giả trong test `N6` luôn ghi được, vì vậy test vẫn xanh.

**Hậu quả:** chỉ xảy ra khi DB lỗi đúng lúc lưu vòng. Người chơi vẫn thấy nhiệm vụ, nhưng sau khi đăng nhập lại thì mất, còn vòng vẫn đang chạy. Nút "Sửa chữa" (`loopRepaire`) tạo lại được nhiệm vụ nhưng mất tiến độ.

**Cách sửa: bỏ việc phải khôi phục.** Chỉ xoá nhiệm vụ cũ **sau khi** trạng thái vòng và nhiệm vụ kế tiếp đã lưu xong. Khi đó mọi lỗi trước bước xoá đều để nhiệm vụ cũ nguyên vẹn, và bỏ được `restoreQP`.

- **Không** sửa bằng cách đặt `ID = 0` rồi `Save`. Dòng cũ còn trong DB tới lần ghi kế tiếp, mà bảng có khoá duy nhất `(character_id, quest_id)`, nên lệnh thêm sẽ lỗi.
- Nếu nhiệm vụ kế tiếp trùng nhiệm vụ vừa xong (vòng chỉ có một lựa chọn): đặt lại tiến độ trên dòng cũ bằng `Update`, không xoá rồi tạo mới, và bỏ qua bước xoá cuối. Lý do cũng là khoá duy nhất trên.
- Nếu bước xoá cuối lỗi: hoàn tác trạng thái vòng, xoá nhiệm vụ kế tiếp vừa tạo, hoàn tác quà.

**Test:** lỗi `Upsert`, `grantLoopChild`, `Deactivate`, `Delete`. Repo giả phải giống thật: `Save` với ID khác 0 trả lỗi nếu dòng không còn, thêm trùng `(character_id, quest_id)` thì lỗi. Thêm ca vòng chỉ có một nhiệm vụ. Test hiện chưa có ca lỗi `grantLoopChild`.

### 7.4. `N11`: người bị thách thắng ngay khi gọi `battlePlayEnd` giữa trận (vừa)

**Ở đâu:** `closeActiveBattle`, `internal/presentation/rtmp/handlers/combat/round_support.go:139`.

**Nguyên nhân:** khi trận chưa phân thắng bại, hàm luôn cho `SideEnemy` thắng. Với đánh quái thì đúng, vì người bỏ trận thua. Với PvP, `SideEnemy` là người chơi, nên người bị thách hoặc đội B chỉ cần gửi `battlePlayEnd` là thắng.

**Tái hiện:** trận PvP đang diễn ra, cả hai còn sống:

```
người 7 (SidePlayer) gọi: winner=SideEnemy, won=false
người 8 (SideEnemy)  gọi: winner=SideEnemy, won=true
```

**Hậu quả:** client bị sửa có thể lấy kết quả thắng ở PK, PK đội có quyết toán và Huyết Chiến (map 110), cùng tiến độ thành tựu. Lỗ này có từ trước `FIX_66`; bản `FIX_66` đầu vô tình bịt lại, `R1` mở lại theo đúng cách sửa mình đề nghị ở vòng 1. Đây là thiếu sót của review vòng 1, không phải Gemini làm sai.

**Cách sửa:** truyền ID người gọi vào `closeActiveBattle`. Khi trận chưa phân thắng bại, phe thua là phe của người gọi (`ParticipantSide`). Đánh quái giữ nguyên kết quả như hiện tại.

**Test:** PvP đang diễn ra, lần lượt từng phe gọi `battlePlayEnd`: phe gọi thua, phe kia thắng. PvE gọi sớm: vẫn thua. Trận đã phân thắng bại: giữ kết quả thật.

### 7.5. Điều kiện để `PASS` (`FIX_66_R2`)

1. Sửa `N6` và `N11` kèm test. Test phải đỏ trên code trước khi sửa và xanh sau khi sửa.
2. Bổ sung kiểm ID mới trong gói `onAddCharactorSlot` ở test `N5`.
3. `go vet`, `go test ./...`, `-race` cho gói đã đụng và `make build` đạt.
4. Sửa câu về `N6` trong `docs/memory/quest-loop-system.md`, thêm `N11` vào `quest-battle-rules.md` và changelog.
5. Commit mới trên HEAD hiện tại, không amend, chưa `git push`. Báo cáo ở `.handoff/RESULT_FIX66_R2.md`.

Test trong game theo §8 của TASK và mục 6 ở trên có thể làm ngay, vì hai lỗi còn lại không ảnh hưởng luồng chơi bình thường.

### 7.6. Lưu ý trước khi `git push`

- `main` đang hơn `origin/main` 27 commit, gồm cả `FIX_67`, `FIX_68`, `FIX_69` (pet, Hồn Khí, phù văn) làm sau `R1`. Ba bản này không nằm trong review này, và trong `.handoff/` chưa có file review nào cho chúng.
- Số `FIX_67` đã dùng cho phần pet. Phần nhiệm vụ tiếp theo (dự kiến là `TASK_FIX67.md`) cần số khác để không lẫn.

## 8. Review vòng 3: `FIX_66_R2` (`dc34597a..07e403a3`)

**Kết luận: `PASS`.** Đủ 5 điều kiện ở mục 7.5.

| Mục | Kết quả | Ghi chú |
|---|---|---|
| `N6` Hoàn tác nhiệm vụ vòng | Đạt | Nhiệm vụ cũ chỉ bị xoá sau khi trạng thái vòng và nhiệm vụ kế tiếp đã lưu. Vòng chỉ có một nhiệm vụ thì đặt lại tiến độ trên cùng dòng. Lỗi ở bước xoá cuối: hoàn tác vòng, nhiệm vụ mới, quà và nhân vật |
| `N11` Thắng sớm PvP | Đạt | Trận chưa phân thắng bại thì phe của người gọi thua. PvE và trận đã có kết quả giữ nguyên |
| `N5` Test ID mới | Đạt | Test kiểm đúng ID mới trong gói `onAddCharactorSlot` |
| Tài liệu | Đạt | `quest-loop-system.md`, `quest-battle-rules.md`, changelog khớp với code |

**Đã kiểm chứng:**

- Test `R2` của `N6` và `N11` **đỏ** trên `dc34597a`, **xanh** trên `07e403a3`. Test `N6` đi qua `PlayerCache`, `CachedQuestRepository` và `SavePlayer` thật; repo DB giả có khoá duy nhất và báo lỗi khi sửa dòng không tồn tại.
- Test `N5` siết lại xanh trên cả hai commit, đúng như mong đợi, vì `N5` đã sửa từ `R1`.
- `go vet ./...`, `go test ./...`, `-race` cho 3 gói đã đụng và build `./cmd/gameserver`: đạt.
- Chưa chạy thử trong game.

**Giới hạn đã biết, không chặn duyệt:** ca "lỗi ở bước xoá cuối" được test với repo DB giả, không qua cache. Khi người chơi đang online, bước xoá chỉ ghi vào bộ nhớ nên không thể lỗi tại đây.

**Việc tiếp theo:** test trong game theo §8 của `TASK_FIX66.md` và mục 6 ở trên, rồi mới `git push`. Lưu ý ở 7.6 vẫn áp dụng: `main` còn chứa các bản khác ngoài `FIX_66`.
