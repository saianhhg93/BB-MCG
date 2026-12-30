# TASK `FIX_66`: lõi nhiệm vụ và khoá thưởng miễn phí

**Trạng thái:** **ĐÃ DUYỆT** ngày 26/12/2026 (D1–D9 của `PLAN_DUNGEONS_AND_QUESTS.md`). Làm cả Phần A, B, C, D một lượt, commit cục bộ theo mục 9 rồi **dừng chờ review**.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 26/12/2026.
**Nền:** HEAD `2da79005`. **Báo cáo:** `.handoff/RESULT_FIX66.md`.
**Không cần đổi DB.** Nếu thấy phải đổi, dừng và ghi vào báo cáo.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 1. Kết luận kiểm toán

| # | Lỗi | Bằng chứng |
|---|---|---|
| **Q1** | Mua shop in lại "Nhận nhiệm vụ" cho mọi nhiệm vụ đang làm | `h/shop/handler.go` `checkQuestUpdates` → `h/quest/notify.go` `PushQuestProgress` gửi `onAddChaQuest` cho từng nhiệm vụ |
| **Q2** | Diệt 1 quái, bộ đếm giảm 2 | `h/combat/battle.go` `EndBattle` gửi `onAddChaQuest` (số mới) rồi `onUpdateQuestKill`; Flash `QuestGuide.as:673` và H5 đều trừ thêm lần nữa |
| **Q3** | Treo thưởng dùng mục tiêu giả | `h/quest/callboard.go` gọi `getDefaultObjectives` (`helpers.go`) |
| **Q4** | Treo thưởng nhận nhầm | `LoadCallBoard` lọc bỏ nhiệm vụ đang làm khi hiển thị, `GetCallBoardQuestID` tra trên danh sách chưa lọc |
| **Q7** | Quà mốc vòng sai và không hiện | `app/quest/loop_completion.go`: `lookupLoopMilestoneItem` trả 1624 (*Chìa Khóa Nữ Tỳ*); ép `notifiedItems` sang `[]interface{}` trong khi kiểu thật là `[]map[string]interface{}`, nên mất cả thông báo cũ; EXP cộng thẳng, không lên cấp |
| **Q8** | Quà "chọn 1" trả tất cả | Client gửi `s` = `id` của dòng quà (`QuestCanvas.as:787`); `FinishQuest` bỏ qua. 134 nhiệm vụ `at=2` |
| **Q9** | `takeBuildQuest` luôn lỗi, và tin mục tiêu client gửi | Client gửi 1 object `{"id","nid"}` (`QuestPanel.as:573`); server đòi 2 tham số và đọc mục tiêu từ `args[2]` |
| **Q10** | Không thu phí nhận | Không nơi nào đọc `rn/rt` |
| **Q11** | Trả nhiệm vụ lỗi giữa chừng thì mất đồ; thông báo lỗi rỗng | `CompleteQuest` trừ vật phẩm rồi mới phát quà, lỗi phát quà chỉ ghi log; `FinishQuest` gửi `msg`, client đọc `info` |
| **Q12** | Gọi lại `battlePlayEnd` được cộng thêm | `GetBattleForCleanup` vẫn trả trận cho tới khi **mọi** thành viên xác nhận xong |
| **Q13** | Treo máy, quét nhanh nhận thưởng vô hạn | `app/quest/autotask_sweep.go` `CompleteAutoTask`; `task_sweep.go` `FinishSweep` không kiểm gì |
| **N1** | 9 NPC che nhiệm vụ của chính mình | Menu viết cứng trong `h/npc/npc_click.go`, `instance_doors.go`. Xem Phần C |
| **N2** | 23 nhiệm vụ boss không đánh được | Xem Phần C |
| **K1** | Thí Luyện, Kiếp Nạn, Dota trả thưởng không cần đánh | `app/instance/trials_nine.go`, `hmt_dota_dxd.go` |
| **K2** | Nhảy thẳng tới cổng bất kỳ | `h/scene/login.go` `SceneChange` không so map của cổng với map đang đứng |
| **K3** | Mê Trận tin `rightNum` client gửi | `app/maze/service.go` `AnswerQuestion` |

## 2. Quyết định

**Người dùng đã chốt:** thu phí theo DB; quét nhanh 5 lượt mỗi ngày, giữ nguyên số thưởng (D7); hệ thống chưa làm thì ghi "chưa mở" và không dịch chuyển (D8).

**Architect bổ sung khi viết TASK** (lý do đi kèm, đổi được ở một chỗ):

- **T1. Chiến tích (`rt=10`) và Điểm Năng Nổ (`rt=13`) chưa thu được.** Không có dòng code nào cộng `Chivalry`, và server không có số dư Điểm Năng Nổ. Nếu vẫn thu, 18 nhiệm vụ thăng cấp nghề sẽ khoá vĩnh viễn. Cách xử lý ở B1.
- **T2. Đặt lại Ảo Ma Tháp:** tháp đóng cửa tới `FIX_72`, nên trong lúc đó từ chối và **không thu** 999 vàng. Viết sẵn đường thu tiền để mở lại là đúng ngay.
- **T3. Không bán vé vào nơi đang đóng:** từ chối nhận 3 nhiệm vụ 3979 (*Trấn Ma Tháp*), 4702 (*Ảo Ma Tháp*), 50332 (*Thế Giới Số*).

## 3. Phần A: callback

1. **Mua, bán, đổi ở shop (Q1).** `checkQuestUpdates` không gửi `onAddChaQuest` nữa. Thay bằng hàm mới trong `QuestNotifyHelper`:
   - Chỉ xét NPC trả của các nhiệm vụ đang làm có mục tiêu thu thập.
   - Đếm theo **túi hiện tại**. `qp.Objectives` trong DB chỉ được đồng bộ lúc trả nhiệm vụ, dùng nó sẽ ra trạng thái cũ. Chỉ tính trong bộ nhớ, không ghi DB.
   - Gửi `onSetNpcState` chỉ khi trạng thái khác lần gửi trước trên cùng kết nối. Xoá bộ nhớ này khi đổi map và khi ngắt kết nối.
2. Tìm mọi nơi khác gọi `PushQuestProgress` và chuyển sang hàm mới. `onAddChaQuest` từ nay **chỉ** gửi khi thật sự nhận nhiệm vụ, gồm cả vòng kế tiếp của nhiệm vụ vòng.
3. **Sau trận (Q2).** Bỏ đoạn gửi `onAddChaQuest` trong `EndBattle`. Giữ `onUpdateQuestKill` và `PushNpcQuestStates` cho NPC trả khi đã đủ.
4. **Mỗi người nhận kết quả một trận đúng một lần (Q12).** Thêm dấu "đã nhận" theo nhân vật trên chính đối tượng `Battle`, có khoá.
   - Người gọi phải là người chơi thuộc trận, và trận đã kết thúc, thì mới được ghi nhận.
   - Lần đầu: chạy toàn bộ như cũ. Từ lần thứ hai: vẫn dọn trạng thái trận của kết nối và trả phần thưởng rỗng, nhưng **không** cộng quái, không gọi `OnInstanceBattleWon`, `starInstanceService.OnBattleEnd`, `EmitBattleEnded`, `EmitMonsterKilled`, và không gửi lại EXP, vật phẩm, pet.
   - Người ngoài trận: không nhận được gì và không ảnh hưởng trận.

## 4. Phần B: nhận và trả nhiệm vụ

### B1. Phí nhận (Q10)

Thu trong `AcceptQuest`, nên mọi đường nhận đều đi qua. Vòng kế tiếp của nhiệm vụ vòng dùng `grantLoopChild`, không thu.

| `rt` | Loại | Số nhiệm vụ có `rn>0` | Xử lý |
|---|---|---:|---|
| 1 | Ngân phiếu (`MoneyBind`) | 16 | Thu |
| 2 | Bạc (`Money`) | 95 | Thu |
| 3 | Kim phiếu (`GoldBind`) | 0 | Thu, để sẵn |
| 4 | Vàng (`Gold`) | 21 | Thu |
| 10 | Chiến tích | 18 (type 1), 1 (type 4), 6 (type 10) | Cho nhận, **chưa thu**, ghi log |
| 10 | Chiến tích | 7 (type 6) | Từ chối: "chưa mở" |
| 13 | Điểm Năng Nổ | 20 (type 6) | Từ chối: "chưa mở" |
| 0 | Không có loại | 2 (260, 3620) | Không thu; client cũng không hiện |

- 27 nhiệm vụ type 6 bị từ chối là loại đổi điểm lấy danh hiệu, huy chương, kim phiếu; cho nhận không thu là phát miễn phí.
- `rn <= 0` là không có phí.
- Thứ tự: khoá nhân vật → kiểm điều kiện → kiểm số dư → trừ → lưu nhiệm vụ. Lưu lỗi thì hoàn tiền. Bấm hai lần liên tiếp chỉ thu một lần.
- Thu xong gửi `onUPP` với đúng khoá tiền. Huỷ nhiệm vụ không hoàn phí.
- Thiếu tiền: `Không đủ {loại tiền}, cần {số}.`

### B2. Đường nhận

1. **`takeBuildQuest` (Q9):** đọc `args[0]` là object `{"id","nid"}`. Mục tiêu luôn lấy từ `GetInitialObjectives`; xoá `parseObjectives`. Thành công trả `nil`, vì cả hai client chỉ đóng bảng khi nhận `nil`.
2. **Lỗi khi nhận:** `takeQuest` và `takeBuildQuest` trả `{"flag": false, "info": "<câu tiếng Việt>"}`, không dùng `ErrorToResponse`. `onTakeQuest` in thẳng `info` nên không để rỗng, không để mã lỗi tiếng Anh. `CanAcceptQuest` đã trả lý do: ánh xạ sang câu tiếng Việt.
3. **Treo thưởng (Q3, Q4):**
   - Dùng `GetInitialObjectives`; xoá `getDefaultObjectives`.
   - Bảng tra vị trí phải là **đúng danh sách vừa gửi** cho client. `LoadCallBoard` khi lọc bớt thì lưu lại danh sách đã lọc.
   - Sau khi nhận **không** đánh lại vị trí: client chỉ xoá phần tử `i`, các phần tử khác giữ chỉ số cũ cho tới lần `initCB` sau.
   - Giữ phép `sIndex + 1`; giữ phản hồi `{"f": true, "i": sIndex}`.
   - Bỏ đoạn "tự nạp lại rồi đoán" khi mất bảng tra: trả `{"f": false}` kèm `onSystemMidMsg` "Bảng treo thưởng đã đổi, hãy mở lại."
4. Nhiệm vụ type 9 chỉ nhận qua bảng treo thưởng; type 7 chỉ qua hệ thống vòng. `takeQuest` với hai loại này phải bị từ chối. Kiểm xem đã có chưa, thiếu thì thêm.

### B3. Trả nhiệm vụ (Q8, Q11)

1. **Chọn quà.** `FinishQuest` đọc `s` và truyền xuống `CompleteQuest`.

   | `at` | Phát quà |
   |---|---|
   | 1 | Tất cả dòng quà |
   | 2 | Đúng **một** dòng có `id = s`. `s` thiếu, hoặc không thuộc nhiệm vụ này: từ chối, "Hãy chọn 1 phần thưởng." |
   | 3 | Chỉ các dòng có `reqClass` chứa lớp của người chơi (677, 2471, 4045), như client hiển thị (`QuestCanvas.as:1279`) |

   Đối chiếu `id` dòng quà trong DB với dữ liệu của cả hai client cho đủ 134 nhiệm vụ và ghi kết quả vào báo cáo. Nếu lệch, dừng phần này và báo.
2. **Không mất đồ.** Khoá nhân vật suốt quá trình. Kiểm mục tiêu, lựa chọn, mẫu quà tồn tại, chỗ trong túi và chỗ pet **trước khi trừ bất cứ thứ gì**. Sau đó trừ, phát quà, đánh dấu xong. Lỗi ở bất kỳ bước nào thì hoàn lại như chưa trả: vật phẩm nộp, pet nộp, quà đã phát, trạng thái nhiệm vụ. Có sẵn `LockCharacter`, `EnsureBagRoom`, `OpenLedger` trong `app/item/`, và mẫu hoàn tác ở `FIX_64`.
   - `LockCharacter` không khoá lồng được. Kiểm các hàm gọi bên trong có tự khoá không, để tránh treo.
   - Pet nộp không khôi phục được thì xoá pet ở bước cuối cùng.
3. Áp dụng cho cả `CompleteQuest` lẫn `completeLoopChildQuest`.
4. **Lỗi khi trả:** `{"flag": false, "info": "..."}`. Tối thiểu có câu riêng cho: chưa xong mục tiêu, chưa chọn quà, túi đầy, pet đầy.
5. **Không chặn theo NPC.** Client không gửi mã NPC khi `at=2` và gửi `-1` khi trả từ sổ nhiệm vụ, nên chặn sẽ hỏng đường hợp lệ.

### B4. Quà mốc vòng (Q7)

- Đổi 1624 thành **4837** (*Bảo Rương Thần Bí*), giữ nguyên các mốc và số lượng hiện có.
- Nối vào đúng kiểu `[]map[string]interface{}`; `items` dùng `BuildClientItemDTO` như quà thường. Vật phẩm phải hiện trong túi ngay.
- EXP thưởng thêm đi qua `GainExperience`, và lên cấp phải gửi callback như bình thường.
- Quà riêng cho từng loại vòng, EXP và bạc của vòng, danh sách đồ trong rương 4837: để `FIX_67`.

## 5. Phần C: NPC che nhiệm vụ và boss kẹt

### C1. Chín NPC phải hiện nhiệm vụ

| NPC | Số nhiệm vụ nhận/trả | Sửa |
|---|---:|---|
| 280 *Tiệm Pet Tôn Lệ* | 172 | `related_quests_280` đang trả câu cứng: mở bảng nhiệm vụ thật |
| 421 *Fetocci* | 67 | Thêm mục "Nhiệm vụ" vào menu Công Viên |
| 489 *Đạo Sư Thiên Khung* | 35 | Có nhiệm vụ thì mở `npcFuncInit`, không có thì giữ câu cũ |
| 929 *Quyến Cố* | 28 | `quest_spirit_929`: mở bảng nhiệm vụ thật. `auto_spirit_929` giữ nguyên |
| 1227 *John* | 7 | `farm_quests_`: như trên |
| 1742 *Thợ Săn Muỗi* | 6 | `KeepQuests: true` trong `instanceExitSpecs` |
| 937 *Dần* | 2 | `view_quest_937`: mở bảng nhiệm vụ thật |
| 2412 *Huyền Nội* | 2 | `KeepQuests: true` |
| 1637 *Kết Bái* | 1 | Thêm mục "Nhiệm vụ" |

Dùng `npcInteractionFuncID(npcID)` có sẵn. Mục "Nhiệm vụ" ở 421 và 1637 chỉ hiện khi `buildNPCInteractionData` báo có nhiệm vụ.

### C2. 23 nhiệm vụ boss

Nguyên nhân: 19 nhiệm vụ có quái mục tiêu không xuất hiện ở đâu; 2 nhiệm vụ (4740, 31526) có quái chỉ nằm ở map mẫu 200; 2 nhiệm vụ (4549, 4606) có NPC với `sub_type` gắn cho nhiệm vụ khác.

```
1940 1943 1945 1947 4549 4589 4595 4606 4618 4635 4740 4772
5315 31526 31592 31593 31595 31607 31609 50329 50330 50331 50376
```

1. Đặt danh sách mã nhiệm vụ này ở một file riêng. NPC và quái **đọc từ DB** (`start_npc`, `finish_npc`, `quest_require` kind 2), không chép tay.
2. Khi người chơi đang làm một nhiệm vụ trong danh sách, còn thiếu mục tiêu quái, và bấm NPC nhận hoặc trả của nó:
   - NPC type 10, 19, 20: vào trận ngay.
   - NPC loại khác (1, 11): hiện menu "Khiêu chiến: {tên nhiệm vụ}" cho từng nhiệm vụ đủ điều kiện, và "Nhiệm vụ". Nếu vào trận ngay, người thua sẽ không nói chuyện được với NPC nữa; NPC 272 và 2400 còn có nhiều nhiệm vụ khác.
   - Lựa chọn trong menu phải kiểm lại ở server: nhiệm vụ đang làm, còn thiếu mục tiêu, đúng NPC, NPC ở map người chơi đang đứng.
3. Đủ mục tiêu rồi thì bấm NPC là nói chuyện và trả bình thường.
4. Trận dùng đúng đường của `tryHandleQuestBattleNPCClick`: cấp quái = `min_level / 2`, tối thiểu 1 (`docs/memory/quest-battle-rules.md`), mỗi mục tiêu 1 quái mỗi trận. 4618 cần 2 con nên phải đánh 2 trận.
5. `sub_type` không có mã dương nào (`"-1"`, rỗng) nghĩa là **không gắn nhiệm vụ**: lọc bỏ trước khi so trong `questBattleMatchesNPC`. NPC có `sub_type` thật giữ hành vi cũ.

## 6. Phần D: khoá thưởng miễn phí

### D1. Treo máy (`autoTask*`)

- `StartAutoTask`: từ chối nếu `tid` đang chạy, đang chờ, hoặc đã xong mà chưa nhận thưởng. Kiểm **trước** khi trừ thẻ và bạc; thiếu bạc thì không mất thẻ.
- `CompleteAutoTask`: chỉ khi `activeId == tid` và đã đủ `DurationMs`, dung sai 3 giây vì client tự đếm. Chưa đủ thì gửi lại trạng thái hiện tại.
- `CompleteByGold`: chỉ khi `tid` đang chạy. Không đủ điều kiện thì không trừ vàng.
- `GetAutoTaskAward`: như cũ, có khoá để gọi song song chỉ nhận một lần.
- Sang ngày chỉ đặt lại số lượt; giữ nhiệm vụ đang chạy, đang chờ, đã xong, vì người chơi đã trả bạc.

### D2. Quét nhanh (`taskSweep*`)

- **5 lượt mỗi ngày, chung cho mọi loại**, đặt lại 0 giờ. Trừ lượt lúc bắt đầu; huỷ không hoàn lượt.
- Mã không có trong `autoTaskCatalog`: từ chối (hiện `LookupTaskSpec` tự tạo mã bất kỳ).
- `battleCount`: loại 3 (Tinh Cung) client cho chọn, nhận 1 tới số lượt còn lại, **mỗi trận tốn 1 lượt**, thưởng = thưởng danh mục × số trận / `BattleCount`. Loại khác luôn dùng `BattleCount` của danh mục và tốn 1 lượt.
- Lưu giờ bắt đầu, số trận. Mỗi lúc chỉ quét một nhiệm vụ.
- `FinishSweep`: đúng nhiệm vụ đang quét và đủ `số trận × DurationMs`, dung sai 3 giây.
- `initTaskSweepPanel`: `snum` là **số lượt đã dùng** (client tính `smax − snum`, đang gửi cứng 5 nên client hiểu là hết lượt). Nếu đang quét thì `st` = số mili giây đã chạy.
- **Trả vàng.** `taskFinishByGold` gửi `[id, chế độ, số trận, vị trí, dùng sách]`:
  - Chế độ 1 (đang quét): giá theo thời gian còn lại. `taskSweepLeftTimeCheck` phải trả đúng giá này trong `gold`; hiện trả 0 nên nút bấm trên Flash không có tác dụng.
  - Chế độ 2 (chưa quét): tốn lượt và vàng, không thu thêm bạc vì hộp thoại chỉ báo vàng.
  - Giá đủ thời gian: loại 3 là `max(1, ceil(phút × 0,5))` như `TaskSweepPanel.as:2055`; loại khác là `gold` của danh mục. Còn lại một phần thì nhân theo tỉ lệ, làm tròn lên, tối thiểu 1.
  - Số vàng trừ phải bằng số client hiển thị. Kiểm cả H5 (`onBt1Click`); nếu H5 tính khác thì ghi vào báo cáo.
- `useBook = true` mà không có Sách 3630: từ chối, không trừ gì.

### D3. Thí Luyện, Kiếp Nạn, Dota: đóng tới khi có trận thật

- Thêm một file khai báo hệ nào đang mở, để `FIX_68` và `FIX_72` chỉ cần đổi ở đó.
- Khi đóng, các hàm sau trả "chưa mở" và **không đổi gì**: không trừ lượt, không trừ vàng, không ghi tiến độ, không ghi "đã nhận", không dịch chuyển, không ghi nhận hoạt động ngày:
  `TrialsStart`, `TrialsAwardTake`, `TrialsFirstKillAwardTake`, `AttachNineFloorBoss`, `GetNineBossAward` (cả kiểu trực tiếp 20 vàng), `DotaGotoMap`, `DotaAttackNPC`, `ClaimDotaAward`.
- Mở bảng xem thông tin, `TrialsOut` và các đường đi ra vẫn chạy, để người đang đứng trong map thoát được.
- Không xoá tiến độ cũ; việc đó thuộc `FIX_68` (D9).

### D4. Cổng, Mê Trận, Ảo Ma Tháp

- **`sceneChange`:** `pos_map_id` của cổng phải bằng map đang đứng, sai thì từ chối và không dịch chuyển. Cả 1.094 cổng trong DB đều có `pos_map_id`. Kiểm các map có mã riêng khi chạy (bang, nông trường, nhà) để không chặn nhầm.
- **Mê Trận:** `AnswerQuestion` không trả thưởng nữa, vì server chưa giữ câu hỏi nên không biết đúng sai. Vẫn xoá trạng thái chờ để đi tiếp được. Làm thật ở `FIX_72`.
- **Đặt lại Ảo Ma Tháp:** tháp đóng thì trả "chưa mở", không trừ vàng; mục `hmt_reset_confirm_` cũng vậy. Khi mở: trừ 999 vàng, mỗi tuần 1 lần, từ chối nếu đang tu luyện hoặc còn thưởng chưa nhận (đang xoá mất thưởng chờ). Phòng tu luyện giữ nguyên.

### D5. Cửa vào map trống

Câu chung: `Tính năng này chưa mở.` Từ chối **trước** khi trừ vé, áp dụng cả khi đi theo nhóm.

| Cửa | Map | Nơi sửa |
|---|---|---|
| `hmt_challenge_start_`, `hmt_tele_515_` | 515 | `npc_script.go` |
| `ao_ma_thap` | 515 | `classic_instances.go` |
| `park_enter_`, `park_status_` | 515; tiến độ là câu giả | `npc_script.go` |
| `the_gioi_so` (NPC 2411) | 578 | `instance_doors.go` |
| `chu_ma_dien_enter_` | 2005 | `npc_script.go` |

Rà mọi đường vào khác tới 515, 578, 2005. **Không** chặn theo mã map 78 và 558–562: trong DB đó là *Chiến Trường Tula* và *Không Gian Luân Hồi* / *Mê Đồ*, có thể có hệ khác dùng; chỉ đóng `DotaGotoMap` và `TrialsStart`. Lang Huyệt, Liệt Diễm, Quỷ Hút Máu vẫn mở; `FIX_70` sẽ dựng nội dung.

## 7. Test bắt buộc

**A**
1. Mua 10 món khi đang có 5 nhiệm vụ: 0 lần `onAddChaQuest`. Mua đủ món cuối cho nhiệm vụ thu thập: đúng 1 `onSetNpcState` = 104; mua thêm không gửi lại.
2. Diệt 1 quái: 0 `onAddChaQuest`, 1 `onUpdateQuestKill`, tiến độ DB +1.
3. Nhóm 2 người: A gọi `battlePlayEnd` 5 lần trước khi B gọi. A cộng đúng 1 lần, B vẫn nhận đủ. Người ngoài trận gọi không được gì. Gọi song song với `-race`.

**B**

4. Phí: mỗi `rt` 1, 2, 4 đúng loại tiền; thiếu 1 đơn vị thì từ chối và không đổi gì; lưu lỗi thì hoàn tiền; hai lần nhận song song chỉ thu một lần. Nhiệm vụ 1464 trừ đúng **200.000 bạc**. 2465 nhận được dù Chiến tích 0. 5193, 2771, 4702 bị từ chối.
5. Treo thưởng: nhận 3 nhiệm vụ liên tiếp, giữa chừng đóng mở lại bảng, luôn đúng nhiệm vụ đã chọn và đúng mục tiêu trong `quest_require`.
6. `takeBuildQuest` với object thật của client; mục tiêu giả ở `args[1]`, `args[2]` bị bỏ qua.
7. Quà: `at=2` nhận đúng 1 dòng; `s` thiếu, bằng -1, hoặc của nhiệm vụ khác bị từ chối và không mất đồ; `at=3` đúng lớp.
8. Giả lập lỗi ở từng bước khi trả: túi đồ, pet, tiền, trạng thái nhiệm vụ như lúc đầu. Trả song song hai lần chỉ nhận một lần.
9. Mốc vòng: 4837 xuất hiện trong `items` và `notifiedItems`, thông báo của quà khác không mất, EXP đủ thì lên cấp.

**C**

10. Chín NPC: có nhiệm vụ thì tới được bảng nhiệm vụ; các mục menu cũ còn đủ.
11. Đủ 23 nhiệm vụ, dùng dữ liệu chép từ DB vào `testdata/`: bấm NPC mở trận với đúng quái và đúng cấp; thắng thì đủ mục tiêu; bấm lại thì trả được, không mở trận nữa.
12. NPC `sub_type` thật (nhiệm vụ 50, 645, 3165) không đổi hành vi.

**D**

13. Treo máy và quét: chưa bắt đầu, sớm 10 giây, sai mã, mã lạ, lượt thứ 6, gọi song song đều không có thưởng. Đủ giờ thì đúng số thưởng cũ. Qua nửa đêm vẫn nhận được phần đã trả tiền. Giá vàng khớp ba loại.
14. Mỗi hàm ở D3: trạng thái, vàng, túi, map không đổi. Người đang trong map 558 thoát ra được.
15. `sceneChange`: cổng map khác bị từ chối; mọi cổng có `from` trong DB vẫn đi được khi đứng đúng map.
16. Mỗi cửa ở D5: không dịch chuyển, không mất vé, cho cả đi lẻ và đi nhóm.

Các test cũ khẳng định hành vi miễn phí phải **sửa theo luật mới**, không xoá: `instance/fix26_test.go`, `fix31b_test.go`, `service_test.go`, `h/instance/handler_fix26_test.go`, `quest/autotask_sweep_test.go`. Liệt kê từng chỗ đã đổi trong báo cáo.

Go trên máy này mặc định 32-bit và nhiều gói không build được, nên chạy với `GOARCH=amd64`: `go vet ./...`, `go test ./...`, `-race` cho các gói đã sửa, và `make build`. Ghi kết quả thật vào báo cáo.

## 8. Test trong game (Flash và H5)

- [ ] Mua 10 món: chat không có dòng "Nhận nhiệm vụ".
- [ ] Diệt 1 quái nhiệm vụ: bộ đếm tăng đúng 1.
- [ ] Bảng treo thưởng: nhận 3 cái liên tiếp, đúng cái đã chọn.
- [ ] Nhiệm vụ chọn quà: chọn món thứ hai, chỉ nhận món đó.
- [ ] Lấy vé Kho Báu ở *Sứ Giả Mở Phụ Bản*: mất 200.000 bạc, số bạc đổi ngay. Thiếu bạc thì có câu báo rõ.
- [ ] Trả nhiệm vụ khi túi đầy: có câu báo, không mất đồ.
- [ ] NPC 421, 280, 489: thấy nhiệm vụ. Một nhiệm vụ boss trong danh sách 23: đánh và trả được.
- [ ] Thí Luyện, Kiếp Nạn, Dota, Ảo Ma Tháp: báo "chưa mở", không bị kẹt màn hình.
- [ ] Quét nhanh: hiện đúng số lượt còn lại, lượt thứ 6 bị từ chối.

## 9. Thứ tự và ràng buộc

**Commit cục bộ, mỗi phần một commit có test riêng đạt:** D (lỗ hổng trước) → A → B1+B2 → B3+B4 → C → tài liệu. **Không `git push`.** Xong thì dừng chờ review.

- Không sửa `.as`, không sửa bundle H5. Không dùng DB nào ngoài DB compose cục bộ; không ghi dữ liệu người chơi thật để test.
- Không chú thích trong thân file `.go`. File mới dưới 400 dòng. `app/quest/service.go` (1.775 dòng) và `npc_click.go` không được dài thêm: code mới đặt ở file riêng, phần nhận và trả nên tách ra khỏi `service.go`.
- Không thêm hàm nào vào `quietMethods`.
- Cập nhật `docs/memory/`: `npc-quest-system.md`, `quest-battle-rules.md`, `quest-loop-system.md`, `maze-sth-autotask.md`, `instance-runs.md`; kiểm chỉ mục `docs/PROJECT_KNOWLEDGE_BASE.md`; thêm mục vào `docs/CHANGELOG_FIXES.md`.

## 10. Ngoài phạm vi

- EXP, bạc nhiệm vụ vòng; thưởng treo thưởng; vòng theo ngày; giới hạn `lm`: `FIX_67`.
- Trận thật cho Thí Luyện, Kiếp Nạn, Hành Lang: `FIX_68`. Vé từng người và phiên riêng: `FIX_69`.
- Cách kiếm Chiến tích và Điểm Năng Nổ. Cần có trước khi thu phí `rt=10`, `rt=13`; Phòng Tu Luyện Cao Cấp cũng đang cần Chiến tích. Chưa xếp cụm.
