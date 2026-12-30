# TASK `FIX_77`: thưởng nhiệm vụ vòng, treo thưởng, Chiến tích và Điểm Năng Nổ

**Trạng thái:** **ĐÃ DUYỆT** ngày 26/12/2026: cả C1–C7 theo cột "Đề xuất" ở mục 0, và bịt hai lỗ hổng M3 (Huy Chương), N1 (Điểm Năng Nổ từ quái). Phần còn lại theo D1, D2 trong `PLAN_DUNGEONS_AND_QUESTS.md`.
**ĐÃ GIAO THI CÔNG:** `FIX_75` đã PASS ở `4e867b57`. Người dùng đã chốt **C7 = a** và giao thi công ngày 26/12/2026.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 26/12/2026.
**Nền:** `4e867b57`. Bản kiểm toán đọc code ở `07e403a3`; từ đó tới nền chỉ có file combat và tài liệu thay đổi, các gói `quest`, `activity`, `instance`, `item` và `supabase/` giữ nguyên. Đối chiếu lại ngày 26/12/2026 có bổ sung T4–T6 (mục 2) và C7.
**Báo cáo:** `.handoff/RESULT_FIX77.md`. **Tương ứng cụm `FIX_67` cũ trong PLAN.**
**Có đổi DB:** 2 function mới và sửa dữ liệu quà của 10 vật phẩm và 2 nhiệm vụ (mục 7). Không thêm bảng, không thêm cột.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Các điểm người dùng đã chốt

**Làm đúng cột "Đề xuất".** Các con số này không có nguồn trong DB hay VPT, trừ chỗ ghi rõ.

| # | Câu hỏi | Đề xuất |
|---|---|---|
| **C1** | Kiếm Chiến tích ở đâu, và có thu phí 25 nhiệm vụ đang miễn phí không? | 3 vòng Trị An đầu mỗi ngày, **50 điểm mỗi vòng** (số của VPT). Sửa 5 Huy Chương về đúng số ghi trên vật phẩm. **Thu phí lại đủ theo DB.** Ai đã qua khi còn miễn phí thì giữ |
| **C2** | Mở 20 nhiệm vụ đổi Năng Nổ lấy kim phiếu? | **Mở**, mỗi nhiệm vụ 1 lần mỗi ngày. Làm hết cả 20 tốn 360 điểm và 20 nguyên liệu, được **420 kim phiếu mỗi ngày**. Tiêu điểm không làm tụt mốc rương ngày. Bắt buộc làm cùng D3: ngừng cộng 2 điểm cho mỗi con quái bất kỳ |
| **C3** | Mỗi vòng Thần Tu trả bao nhiêu điểm thần tu? | **cấp × 100 × hệ số D1**. Cấp 100: 6.000 → 15.000 mỗi vòng, 105.000 cho 10 vòng. Thần khí cấp 1 cần 100.000; đủ 50 cấp cần 127,5 triệu |
| **C4** | 200 Vòng: phí nhận và mức tăng? | Phí **cấp × 1.000 bạc** (cấp 100: 100.000). Nền EXP **+5% sau mỗi 10 vòng**. Cấp 100 làm đủ 200 vòng được khoảng 38,7 triệu EXP |
| **C5** | Treo thưởng trả nguyên liệu cấp mấy? | Bảng ở B3: trắng cấp 1, cam cấp 4–5 |
| **C6** | Tỉ lệ các quà "có cơ hội nhận" của vòng | Bảng ở A4 |
| **C7** | **ĐÃ CHỐT = a.** *Kết Tinh Thần Tu* cho bao nhiêu điểm? Bản duyệt đầu ghi 2336 = 20.000, nhưng vật phẩm ghi "Tăng 400000 điểm thần tu" | Theo đúng chữ trên vật phẩm: **2336 = 400.000**; 2992 / 2993 / 2994 (A / B / C) = 20.000 / 50.000 / 100.000, vì hiện chúng đang cộng nhầm vào **EXP nhân vật** (type 31). 2795 không ghi số: giữ 20.000 |

**Thời gian kiếm đủ theo C1:** một nhiệm vụ thăng cấp nghề cần 5.000 Chiến tích và 500 *Lệnh Bài Treo Thưởng*. Nguồn miễn phí là 150 điểm từ Trị An và 100 từ *Khiêu Chiến Khảo Quan* (1665) mỗi ngày, tức khoảng 20 ngày. Đổi vàng ở Khảo Quan nhanh hơn: 10 điểm mỗi vàng. Lệnh bài cần ít nhất 10 ngày nếu làm đủ 50 nhiệm vụ mỗi ngày. Mức đã chốt là 50 mỗi vòng Trị An; để thành hằng số cho dễ chỉnh sau này.

## 1. Kết luận kiểm toán

| # | Lỗi | Bằng chứng |
|---|---|---|
| **Q6** | 1.395 nhiệm vụ vòng không trả EXP, bạc | Cả 1.395 dòng type 7 có `award_exp_re=0`, `money_num=0`, không có dòng quà. `complete_rewards.go` chỉ dùng công thức cho type 3 |
| **Q14** | 5 loại vòng nhận lại sau 10 phút thay vì hôm sau | `loop_service.go` `CanTakeLoop` chỉ xét `refresh=600` |
| **V1** | Quà mốc giống nhau cho mọi loại; 200 Vòng trả rương thay vì quà đã ghi | `loop_milestone.go` `lookupLoopMilestoneItem` |
| **V2** | *Kết Tinh Thần Tu* (2336, 2795) cho 100.000 ngân phiếu hoặc 100 kim phiếu, không cho điểm thần tu | `data_tbl_item_award` type 30 |
| **Q5** | Treo thưởng không trả 2 nguyên liệu và 1 *Lệnh Bài Treo Thưởng* (1407) | Mô tả trong `a_script_text`; không có dòng quà. Lệnh bài chặn cả 18 nhiệm vụ thăng cấp nghề |
| **B-a** | Nhiệm vụ treo thưởng làm xong là mất vĩnh viễn | `daily_quest.go` `GetCompletedQuestIDs` chỉ mở lại type 6 |
| **B-b** | Làm mới bảng thì nhiệm vụ đang làm mất màu, thưởng về hệ số trắng | `callboard_colors.go` `SaveCallBoardColors` ghi đè cả map |
| **B-c** | Bảng, màu, số lần làm mới mất khi khởi động lại; lách được giới hạn 4 lần | `callBoardCache`, `defaultCallBoardColors`, `refreshCounts` chỉ ở RAM |
| **B-d** | Dùng cờ ra nhiệm vụ sai cấp; mất cờ nếu có lỗi sau đó | `RefreshCallBoard`: đoạn kiểm cấp bị tắt, trừ cờ trước khi chọn nhiệm vụ |
| **M1** | **Server không có trường Chiến tích** | Client đọc `player.expBattle`; `login_payload.go` gửi cứng `"0"`. `Chivalry` / `chival` là *Danh tiếng* |
| **M2** | Huy Chương cộng nhầm sang *Điểm Đấu Trường*, và sai số | `data_tbl_item_award` type 35, `award_id=1` |
| **M3** | Mở nhiệm vụ 5191–5193 ngay bây giờ sẽ **nhân điểm vô hạn** | 100 điểm đổi 1 Huy Chương Vàng, Huy Chương Vàng đang trả 500 |
| **N1** | Mọi con quái giết ở bất kỳ đâu đều cộng 2 Điểm Năng Nổ, không giới hạn | `daily_act_events.go` `OnMonsterKilled` ghi cả mục 30 và 31, vốn là của hai sự kiện |
| **N2** | Vòng và treo thưởng không được tính, hoặc tính nhầm mục | `classifyQuestDiaryTask` nhận diện theo tên. Ví dụ *Bắt Gấu Đen* của Rèn Luyện Pet bị tính là *Nhiệm vụ Hồ Đông Huyền* |

**Đã xong, không làm lại:** 712 nhiệm vụ treo thưởng sai mục tiêu (Q3) và nhận nhầm nhiệm vụ (Q4) đã sửa ở `FIX_66` phần B2 và đã PASS. Cả 712 nhiệm vụ đều có mục tiêu thật trong DB: 454 diệt quái, 161 thu thập, 132 nộp pet; một số có nhiều loại.

**Đính chính `TASK_FIX66` mục T1:** Chiến tích là `expBattle`, không phải `Chivalry`. Điểm Năng Nổ **có** số dư theo ngày ở `player.character_daily_act`.

## 2. Quyết định đã có

- **D1:** công thức nhiệm vụ gia tộc, hệ số 0,6 → 1,5 qua 10 vòng, trả theo mô tả từng loại.
- **D2:** Bang Hội, Trị An, Rèn Luyện Pet, Tu Luyện, Trừ Ma nhận lại vào ngày mới. Thần Tu 10 phút và 200 Vòng 72 giờ giữ nguyên.

**Architect bổ sung:**

- **T1.** Chiến tích lưu bằng cơ chế tiền tệ sẵn có (`player.character_currencies`), nên không cần cột mới.
- **T2.** Trạng thái bảng treo thưởng lưu ở `player.character_feature_states`, nên không cần bảng mới.
- **T3.** `lm = -1`, `0`, `999` giữ như hiện tại là 1 lần mỗi ngày, vì chưa có nguồn cho ý nghĩa của chúng. Chỉ `lm` từ 1 đến 10 được dùng làm số lần mỗi ngày.

- **T4.** `Character.AddCurrency` và `DeductCurrency` **chưa nhận mã 241**, trả lỗi `unsupported currency type`. Quà type 35 đi qua `AddCurrency`, nên thiếu bước này thì *Kết Tinh Thần Tu* và Huy Chương dùng sẽ lỗi. Thêm 241 và 242 vào cả hai hàm.
- **T5.** File seed mới phải có một dòng `apply` trong `supabase/seeds/auto_apply_seeds.txt`, nếu không công cụ cập nhật server sẽ không nạp.
- **T6.** `BuildUPPPayload` cố ý bỏ khoá `expBattle` (`noisyUPPFields`), nên phải gửi `onUPP {"expBattle"}` riêng. Đường dùng vật phẩm đã có thông báo tiền tệ riêng: Chiến tích từ Huy Chương chỉ báo **một** lần.

## 3. Phần A: nhiệm vụ vòng

### A1. EXP, bạc, điểm thần tu (Q6)

Thêm hàm tính thưởng vòng vào file mới. Dùng lại `CalcClassQuestExp` và `CalcClassQuestMoney` trong `predef/quest_reward.go`. Cấp là cấp người chơi lúc trả. `k` là số vòng vừa xong, bắt đầu từ 1.

| Loại | EXP nhân vật | EXP pet tham chiến | Khác |
|---|---|---|---|
| 2 Bang Hội, 6 Tu Luyện, 16 Trừ Ma | có | có, như mọi nhiệm vụ | |
| 4 Trị An | có | có | Bạc (`money`); Chiến tích ở C3 |
| 5 Rèn Luyện Pet | **không** | có | Không có pet tham chiến, hoặc pet hơn người chơi **từ 5 cấp**: vẫn xong vòng, không có EXP, báo một câu |
| 7 Thần Tu | **không** | **không** | Điểm thần tu theo C3 mục 0, cộng vào `CurrencySpirituality` (241) |
| 9 200 Vòng | có | có | Công thức riêng bên dưới |

- Chỉ số hệ số là `(k-1) % 10`. Loại có 15 hoặc 20 vòng thì lặp lại chu kỳ.
- **200 Vòng dùng `k % 10`**, rồi nhân `1 + 0,05 × (k / 10 lấy phần nguyên)`. Như vậy vòng 20 thấp hơn 19 nhưng cao hơn 10, đúng mô tả trong DB.
- **Bỏ** đoạn nhân thêm EXP `(round-1)%10/10` trong `applyLoopMilestoneBonusWithLedger`; giữ lại sẽ cộng hai lần.
- EXP bang, tiền bang, cống hiến của loại 2 giữ nguyên.
- Thưởng nằm trong cùng giao dịch hoàn tác của `completeLoopChildQuestUnlocked`. EXP của pet và mọi loại tiền mới cũng phải hoàn lại khi bước sau lỗi. Hiện `rollbackAll` chưa hoàn EXP pet.

Số để đối chiếu (vòng 1 → vòng 10):

| Cấp | EXP | Bạc Trị An |
|---|---|---|
| 30 | 11.657 → 29.143 | 616 → 1.540 |
| 70 | 42.743 → 106.857 | 7.474 → 18.686 |
| 100 | 74.800 → 187.000 | 27.496 → 68.740 |
| 160 | 1.080.602 → 2.701.505 | 157.650 → 394.125 |

200 Vòng, cấp 100: vòng 10 = 78.540; vòng 19 = 196.350; vòng 20 = 82.280; vòng 200 = 149.600.

### A2. Nhận lại theo ngày (Q14)

- Loại 2, 4, 5, 6, 16: chặn nếu `TakeDateMs` nằm trong hôm nay theo `pkg/gametime`. Áp dụng cho cả làm xong lẫn bỏ giữa chừng.
- Đặt danh sách loại theo ngày ở một chỗ trong code. Không sửa `data_tbl_quest_loop`.
- Nhận hôm qua, làm xong hôm nay: được nhận lại ngay hôm nay, vì mốc là lúc **nhận**.
- `canTake` gửi client phải ra cùng kết quả. Câu báo: `Hôm nay bạn đã nhận nhiệm vụ này, hãy quay lại vào ngày mai.`
- `RepairLoop` không được mở thêm lượt.

### A3. Phí nhận 200 Vòng (C4)

- Thu một lần trong `TakeLoop`, sau khi đã qua mọi điều kiện. Thiếu bạc thì từ chối và nói số cần. Tạo vòng lỗi thì hoàn bạc.
- Vòng kế tiếp và `RepairLoop` không thu.
- Bảng xác nhận của client không hiện phí, nên sau khi thu gửi một câu ghi số bạc đã trừ.

### A4. Quà mốc theo loại (V1, C6)

Quà không ghi tỉ lệ là chắc chắn. Mọi quà đều khoá.

| Loại | Vòng | Quà | Nguồn |
|---|---|---|---|
| 2 | 5, 10, 15 | 4837 *Bảo Rương Thần Bí* | DB |
| 4 | 5, 10 | 4837 | DB |
| 4 | mỗi vòng | 41 *Bản Đồ Kho Báu* 10%; 42 *Cao Cấp* 2% | DB ghi "có cơ hội"; tỉ lệ tự đặt |
| 4 | 10, cấp ≥ 80 | 1 *Ấn Chương Bất Khuất* | DB, VPT |
| 5, 6 | 10, 20 | 4837 | DB |
| 7 | 10 | 2336 *Kết Tinh Thần Tu* 50%. **Bỏ** 2 rương 4837 hiện tại | DB ghi "có cơ hội"; tỉ lệ tự đặt |
| 9 | 50 | 6997 *Hộp Nguyên Liệu Cấp 5* | DB: "1 Nguyên Liệu Cấp 5" |
| 9 | 100 | 1662 *Linh Hồn Thạch Đặc Cấp* | DB |
| 9 | 150 | 408 *Nội Đơn Huyền Thú* | DB, VPT |
| 9 | 200 | 2582 *Báo Chi Tấn Tiệp Cao Cấp* + 1 *Công Thức Dung Hợp Lông Vũ* ngẫu nhiên (3162–3177) | DB |
| 16 | 5, 10 | 4837 | DB |
| 16 | 10 | 2331 *Thâm Hồng Tinh* 20%; 2356 *Hoán Thần Thạch* 20%; 7249 *Xu Kết Tinh Trí Thạch* 20% | DB ghi "xác suất"; tỉ lệ tự đặt |
| 16 | 10, cấp ≥ 80 | 1 *Ấn Chương Bất Khuất* | DB |

- *Ấn Chương Bất Khuất* là ấn chương (`data_tbl_medal` 339–349), không phải vật phẩm túi. Chọn dòng có `clevel` lớn nhất không vượt cấp người chơi. Phát bằng đường của `grantMedalAward`. Phải hoàn tác được khi bước sau lỗi.
- Kết quả ngẫu nhiên phải bốc **một lần, trước** bước kiểm chỗ trống. `Room` nhận đúng danh sách sẽ phát. Hàm bốc truyền vào được để test.
- Bảng này đặt ở một file riêng, dạng dữ liệu.

**Chưa phát, ghi vào báo cáo:** quà "vòng 30" của Bang Hội (vòng chỉ có 15), *Thuộc Tính Lông Vũ* ở vòng 50, thần khí chính cao cấp và *Ấn Chương Huy Nguyệt* của Trừ Ma. Thiếu mã hoặc thiếu tỉ lệ có nguồn.

## 4. Phần B: treo thưởng

### B1. Lưu trạng thái (B-b, B-c)

Khoá mới `callboard` trong `internal/domain/statfeature`, một JSON mỗi nhân vật:

- `day`; danh sách 10 nhiệm vụ gồm mã, màu, đã nhận hay chưa; số lần làm mới hôm nay.
- `active`: màu của từng nhiệm vụ **đang làm**, độc lập với bảng.

Quy tắc:

- Ngày mới: bảng mới, số lần làm mới về 0, `active` giữ nguyên.
- Màu ghi vào `active` khi nhận, xoá khi trả hoặc bỏ. Làm mới bảng không đụng tới `active`.
- Phần thưởng và màu hiện trong nhật ký đọc từ `active`. Nhiệm vụ nhận trước bản này không có màu thì coi là trắng.
- Bỏ `callBoardCache`, `defaultCallBoardColors`, `refreshCounts`. Mọi thao tác đọc rồi ghi nằm dưới khoá theo nhân vật.
- Lưu lỗi thì không nhận nhiệm vụ và không mất cờ.

### B2. Bảng và làm mới (B-d)

- Bảng miễn phí và bảng từ cờ dùng chung một hàm chọn: type 9, đúng cấp, đúng nghề, không đang làm, chưa hoàn thành **hôm nay**, trộn ngẫu nhiên, lấy tối đa 10.
- Thứ tự khi dùng cờ: kiểm lượt → chọn nhiệm vụ → trừ cờ → lưu. Không còn nhiệm vụ hợp lệ thì từ chối và không trừ. Lưu lỗi thì trả cờ.
- Giữ giới hạn 4 lần mỗi ngày (client và VPT) và tỉ lệ màu ngẫu nhiên 50/35/15.
- Client cho tối đa 4 nhiệm vụ treo thưởng cùng lúc (`MAX_CALLBOARD_QUEST_NUM`). Server phải kiểm điều này; câu báo `Nhiệm vụ nhận đã đạt đến giới hạn!`

### B3. Thưởng (Q5, C5)

EXP nhân hệ số màu 1/2/8/12/20 như hiện tại. Không trả bạc, vì DB ghi 0. Thêm, đều khoá:

- 1 *Lệnh Bài Treo Thưởng* (1407), mọi màu.
- 2 nguyên liệu, mỗi cái bốc độc lập trong 10 loại 7, 18, 21–28. Cấp theo bảng:

| Màu | Cấp 1 | Cấp 2 | Cấp 3 | Cấp 4 | Cấp 5 |
|---|---|---|---|---|---|
| Trắng | 100% | | | | |
| Lục | 60% | 40% | | | |
| Lam | | 60% | 35% | 5% | |
| Tím | | | 60% | 35% | 5% |
| Cam | | | | 80% | 20% |

Cấp nguyên liệu = `colorCode + 1` (`craftMaterialLevelFromColorCode`), nên phát với `colorCode` 0 tới 4 cho cấp 1 tới 5. Nhiệm vụ đòi đúng màu theo `EquipmentColorCodeFromQuality`: `q=0, 1, 6, 11, 16` ứng với cấp 1, 2, 3, 4, 5. Vì vậy cấp 4 nộp được cho 2769 (`q=11`), cấp 5 cho 3155 (`q=16`). **Không** dùng `QuestRewardEquipmentColorCodeFromQuality` cho nguyên liệu, hàm đó lệch lên một bậc.

Bốc trước bước kiểm chỗ trống như A4. Túi đầy thì từ chối, không mất gì.

### B4. Nhận lại vào hôm sau (B-a)

- `GetCompletedQuestIDs` xử lý type 9 giống type 6: chỉ chặn khi đã xong **hôm nay**. Nhiệm vụ đã xong từ trước tự mở lại.
- Dòng cũ trong `character_quests` không được làm lỗi lần nhận sau: bảng có unique `(character_id, quest_id)`, còn `CachedQuestRepository` chỉ xếp hàng chờ khi xoá. Nếu dòng cũ còn thì `Update` lại chính dòng đó. Test phải dùng `cache.CachedQuestRepository`, gồm ca trả lúc 23:59:59 rồi nhận lại lúc 00:00:01.

### B5. Giới hạn `lm`

Nhiệm vụ type 6 có `lm` từ 1 đến 10 làm được đúng số lần đó mỗi ngày (191 nhiệm vụ). Đếm từ `player.quest_history` bằng function mới ở mục 7. Hôm nay còn lượt thì NPC vẫn hiện nhiệm vụ sau khi trả.

## 5. Phần C: Chiến tích

### C1. Trường thật (M1)

- Thêm loại tiền server `CurrencyExpBattle = 242`, `ClientKey: "expBattle"`, nhãn "Chiến tích", **`AlwaysPersist: true`**. Thiếu cờ này thì khi tiêu về đúng 0, số cũ vẫn nằm trong DB và quay lại sau khi đăng nhập.
- `login_payload.go` gửi số thật. Mỗi lần đổi, gửi `onUPP {"expBattle": <tổng>}` và một câu `Nhận {n} chiến tích` hoặc `Mất {n} chiến tích`.
- Phòng Tu Luyện Cao Cấp (`hmt_rooms.go` `EnterHMTAdvRoom` và handler) chuyển từ `Chivalry` sang loại tiền này. Mức `cấp × 2` giữ nguyên, khớp client.
- `Chivalry` giữ nguyên là *Danh tiếng*. Không chuyển số dư: cả hai nhân vật trong DB đều có 0.

### C2. Huy Chương (M2, M3)

Sửa `award_id` 1 → 242 và số lượng theo mô tả vật phẩm:

| Vật phẩm | Hiện tại | Đúng |
|---|---|---|
| 1084 Đồng | 100 | 10 |
| 1083 Bạc | 200 | 50 |
| 1085 Vàng | 500 | 100 |
| 1453 Thiếu Tướng | 1.000 | 500 |
| 1086 Tướng Quân | 2.000 | 1.000 |

### C3. Nguồn

- **Trị An:** vòng 1, 2, 3 mỗi lượt trả 50 điểm. Vì mỗi ngày chỉ nhận một lượt nên trần là 150.
- **Khảo Quan:** 1672 (10 vàng), 1673 (50), 1674 (100) hiện đều trả một Huy Chương Vàng, dù giá chênh 10 lần. Sửa quà 1673 → 1453 và 1674 → 1086, để cả ba đều là 10 điểm mỗi vàng.
- **Chưa nối:** PvP, *Bảo Vệ Vô Ưu*, *Xà Thần Hydra*. VPT ghi có Chiến tích nhưng không ghi số lượng, và điểm từ PvP dễ bị hai người đánh qua lại để cày. Xem mục 10.

### C4. Phí `rt = 10`

Bật trong `accept_fee.go`, trừ `CurrencyExpBattle`, có hoàn tác như `rt` 1–4:

- 25 nhiệm vụ tạm miễn phí: 18 thăng cấp nghề (5.000), 1952 (15.000), 6 nhiệm vụ *Chuyển Sinh Lộ 8-1* (15.000).
- 7 nhiệm vụ type 6 đang đóng: 1669, 1670, 1671, 1662, 5191, 5192, 5193.

Thiếu điểm: `Không đủ Chiến tích, cần {n}.` Nhiệm vụ đã nhận miễn phí trước bản này vẫn trả được bình thường. **C2 phải có mặt trong DB trước khi C4 chạy**, nếu không sẽ gặp lỗi M3.

## 6. Phần D: Điểm Năng Nổ

### D1. Phí `rt = 13`

- Số dư = điểm hôm nay − đã tiêu hôm nay. Lưu phần đã tiêu trong `task_counts` với khoá `spent`. `vitality_points` không giảm, nên mốc rương ngày không tụt.
- Trừ bằng function mới, khoá dòng và kiểm đủ trong cùng một lệnh. Nhận nhiệm vụ lỗi thì hoàn lại vào **đúng ngày đã trừ**.
- `GetState` không gửi khoá `spent` xuống client như một mục nhật ký.
- Sau khi trừ báo `Đã dùng {n} điểm năng nổ, hôm nay còn {m}.` Thiếu thì `Không đủ điểm năng nổ, cần {n}, hôm nay còn {m}.`
- Mở 20 nhiệm vụ 2769–2778 và 3155–3164. Nguyên liệu phải đúng cấp: nộp *Ngọc* cấp 1 cho 2769 phải bị từ chối.

### D2. Đếm đúng việc (N2)

`classifyQuestDiaryTask` xét `type` và `sub_type` trước, chỉ dùng tên và NPC cho các mục 6, 7, 8:

| Nhiệm vụ | Mục | Nhiệm vụ | Mục |
|---|---|---|---|
| type 3 | 1 | 7-4 | 19 |
| type 9 | 2 | 7-5 | 20 |
| 7-6 | 3 | 7-16 | 17 |
| 7-7 | 4 | 7-9 | 13, 14, 15, 16 khi xong vòng 50, 100, 150, 200 |
| 7-2 | 5 | 7-khác | không tính |

Sự kiện hiện chỉ mang mã nhiệm vụ, nên cần truyền thêm số vòng cho 7-9. Mức điểm và trần lấy từ `data_tbl_diary` như hiện tại.

### D3. Chặn cày quái (N1), bắt buộc đi cùng D1

`OnMonsterKilled` không ghi mục 30 và 31 nữa. Hai mục này chỉ dành cho quái của sự kiện *Bảo Vệ Vô Ưu* và *Ác Linh Hiện Thế*, mà server chưa có dấu hiệu nhận biết. Giữ một điểm nối rõ ràng để cụm sự kiện gọi sau.

### D4. Vật phẩm

214 *Nguồn Hoạt Lực* (+100) và 5374 *Thuốc Hoạt Dược* (+10) cộng vào điểm hôm nay, theo đúng mô tả. Hiện hai vật phẩm không có tác dụng. Cộng lỗi thì không mất vật phẩm.

## 7. Thay đổi DB

Theo quy trình function trong `CLAUDE.md`: nháp `.sql` → áp vào DB compose → thử → `supabase db diff`. Không dùng tool migration của MCP, không viết tay migration.

1. `player.spend_character_daily_act(character, day, amount)`: khoá dòng, kiểm đủ, tăng `spent`, trả thành công và số còn lại. Số âm bị từ chối; hoàn điểm dùng tham số hoặc function riêng, không để `spent` xuống dưới 0.
2. `player.count_quest_completions_since(character, since)`: trả `quest_id` và số lần.
3. Dữ liệu, trong một file seed mới theo cách các file `supabase/seeds/zzz_fix*.sql` đang được nạp, chạy lại nhiều lần vẫn ra cùng kết quả:
   - 5 Huy Chương (C2) và quà của 1673, 1674 (C3).
   - 2336 và 2795: bỏ hai dòng tiền, thay bằng type 35, `award_id=241`: 2336 = **400.000**, 2795 = **20.000** điểm thần tu.
   - 2992, 2993, 2994: đổi dòng type 31 thành type 35, `award_id=241`, giữ số 20.000, 50.000, 100.000 (C7).
   - Ghi tên file vào `auto_apply_seeds.txt` (T5).

Kiểm bằng cách nạp seed lên một DB thử riêng. **Không** chạy `make game reset` trên DB đang có nhân vật.

## 8. Test bắt buộc

**A**
1. Bảng số ở A1 cho cấp 30, 70, 100, 160; 200 Vòng ở vòng 1, 9, 10, 19, 20, 200.
2. Mười vòng Trị An qua `CompleteQuest` thật: EXP tăng dần, bạc vào `money`, vòng 5 và 10 có 4837 trong túi và trong thông báo, vòng 1–3 mỗi vòng +50 Chiến tích, vòng 4 thì không.
3. Rèn Luyện Pet: nhân vật +0 EXP; pet hơn 4 cấp được EXP, hơn 5 cấp không được; không có pet vẫn xong vòng.
4. Thần Tu: nhân vật và pet +0 EXP, điểm thần tu đúng, còn nguyên sau khi tải lại.
5. Theo ngày, đồng hồ giả: xong lúc 23:59 rồi nhận lúc 00:00; nhận hôm qua xong hôm nay; bỏ giữa chừng; Thần Tu vẫn 10 phút; 200 Vòng vẫn 72 giờ.
6. Phí 200 Vòng: thiếu 1 bạc, lưu lỗi, hai lần nhận song song.
7. Giả lập lỗi ở từng bước sau khi trả thưởng: túi, ấn chương, tiền, Chiến tích, điểm thần tu, EXP nhân vật và **EXP pet** về như cũ.

**B**

8. Nhận nhiệm vụ cam, làm mới bảng, dựng lại service từ DB, trả: vẫn hệ số 20.
9. Làm mới 4 lần, khởi động lại, lần 5 bị từ chối và cờ còn nguyên.
10. Bảng từ cờ: không có nhiệm vụ sai cấp, đang làm, hoặc đã xong hôm nay.
11. Mỗi màu: 1 lệnh bài và 2 nguyên liệu đúng cấp. Nguyên liệu cấp 4 và 5 nộp được cho 2769 và 3155.
12. Túi đầy: không mất vật phẩm, pet, nhiệm vụ.
13. Nhận lại hôm sau với `CachedQuestRepository`, gồm ca qua nửa đêm.
14. `lm=3`: ba lần được, lần bốn bị chặn, hôm sau lại được. `lm=-1`: một lần.

**C**

15. Chiến tích: 100 → tiêu 100 → tải lại → vẫn 0.
16. Đổi 1.000 điểm qua 5191–5193 rồi dùng Huy Chương: tổng không tăng.
17. 25 + 7 nhiệm vụ: thiếu 1 điểm bị từ chối; đủ thì trừ đúng; lỗi thì hoàn. Nhiệm vụ đã nhận miễn phí vẫn trả được.
18. Phòng Tu Luyện Cao Cấp trừ Chiến tích; `Chivalry` không đổi.

**D**

19. Có 360 điểm, tiêu hết: vẫn nhận được rương mốc 360. Hai lần tiêu song song không vượt số dư. Hôm sau `spent` về 0. Trừ trước nửa đêm, lỗi sau nửa đêm: hoàn vào ngày cũ.
20. Giết 100 quái thường: +0 điểm.
21. Mỗi dòng ở bảng D2 tính đúng một mục. *Bắt Gấu Đen* ra mục 20, không phải 6.

Test cũ khẳng định hành vi miễn phí hoặc rương mốc của 200 Vòng và Thần Tu phải **sửa theo luật mới**, không xoá; liệt kê trong báo cáo. Chạy với `GOARCH=amd64`: `go vet ./...`, `go test ./...`, `-race` cho các gói đã sửa, `make build`. Ghi kết quả thật.

22. Dùng thật từng Huy Chương và từng *Kết Tinh Thần Tu* qua đường dùng vật phẩm: không lỗi, đúng số, EXP nhân vật không đổi, còn nguyên sau khi tải lại.

## 9. Test trong game (Flash và H5)

- [ ] Trị An 3 vòng: thấy EXP, bạc, và bảng nhân vật hiện Chiến tích 150. Đăng nhập lại vẫn 150.
- [ ] Làm xong 10 vòng Trị An: nhận lại báo "quay lại vào ngày mai".
- [ ] Rèn Luyện Pet: chỉ pet lên EXP.
- [ ] Thần Tu: điểm thần tu ở bảng Thần Khí tăng.
- [ ] Trả một nhiệm vụ treo thưởng: có EXP, 1 lệnh bài, 2 nguyên liệu.
- [ ] Nhận nhiệm vụ rồi dùng cờ làm mới: màu trong nhật ký không đổi.
- [ ] Dùng Huy Chương Vàng: +100 Chiến tích.
- [ ] Đổi *Ngọc Cấp 4* lấy kim phiếu: trừ 6 điểm, +6 kim phiếu, thanh năng nổ không tụt.
- [ ] Đánh 10 quái thường: Điểm Năng Nổ không tăng.

## 10. Thứ tự, ràng buộc, ngoài phạm vi

**Commit cục bộ, mỗi phần một commit có test riêng đạt:** DB và Huy Chương (mục 7, C1, C2) → A → B → C3 và C4 → D3, D2, D4 → D1 → tài liệu. **Không `git push`.** Xong thì dừng chờ review.

- C4 chỉ bật sau C2; D1 chỉ bật sau D3. Đảo thứ tự sẽ mở lỗ hổng nhân điểm.
- Không sửa `.as`, không sửa bundle H5. Chỉ dùng DB compose cục bộ, không ghi dữ liệu người chơi thật để test.
- Không chú thích trong thân file `.go`. File mới dưới 400 dòng. `app/quest/service.go` không được dài thêm: chuyển phần treo thưởng sang file riêng.
- Không thêm hàm nào vào `quietMethods`.
- Cập nhật `docs/memory/`: `npc-quest-system.md`, `quest-loop-system.md`, và file về điểm năng nổ nếu có; kiểm chỉ mục `docs/PROJECT_KNOWLEDGE_BASE.md`; thêm mục vào `docs/CHANGELOG_FIXES.md`.

**Ngoài phạm vi:**

- Chiến tích từ PvP, Chiến tích và Điểm Năng Nổ từ *Bảo Vệ Vô Ưu*, *Ác Linh Hiện Thế*, *Hydra*: đề xuất một cụm sự kiện riêng, trình số lượng trước khi làm.
- Điểm Năng Nổ của từng phụ bản: đi cùng cụm dựng phụ bản tương ứng.
- `QuestN` tăng với mọi loại nhiệm vụ nên làm lệch hệ số nhiệm vụ gia tộc: để cụm nhiệm vụ gia tộc (`FIX_73` cũ).
- Bảng xếp hạng Chiến tích: `player.list_character_rankings` đang xếp mục `expBattle` theo EXP nhân vật. Lỗi có sẵn, để cụm sau.
- Nhiệm vụ thử mã 1102 (`rt=10`, `rn=0`): giữ đóng. *Kết Tinh Thần Tu Cao Cấp* (2480): giữ nguyên quà hiện tại.
