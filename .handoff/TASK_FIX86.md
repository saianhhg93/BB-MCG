# TASK `FIX_86`: event Tết Đinh Mùi 2027

**Trạng thái:** **ĐÃ DUYỆT** (28/12/2026). Người dùng chốt T1–T6 theo đề xuất.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `8d9cb47d`, làm trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`.
**Báo cáo:** `.handoff/RESULT_FIX86.md`.
**DB:** không có migration, không sửa seed. **Client:** không sửa.
**Hạn:** nộp trước 16/01/2027. Event mở 30/01/2027.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Các điểm đã chốt

| # | Chốt |
|---|---|
| **T1** | Mở **30/01/2027 đến hết 20/02/2027**. Từ 21/02 đến hết 23/02 chỉ còn đổi chữ và nộp kẹo |
| **T2** | Lì xì: **một lần mỗi nhân vật cho cả event**, theo cấp lúc nhận |
| **T3** | Đổi 2 chữ được **1** túi, 3 chữ được **2** túi, 4 chữ được **4** túi. Giữ nguyên ruột túi |
| **T4** | Mỗi con quái ngoài map: Mới, Năm, Vui mỗi chữ **3%**, Vẻ **1%**, quay riêng từng chữ. Không rơi trong phụ bản và trận nhiệm vụ |
| **T5** | Đổi chữ **5 lần mỗi ngày**, tính chung ba loại |
| **T6** | Kẹo rơi **50%** mỗi con ở 8 loại quái. Nộp 100 kẹo, **1 lần mỗi ngày** |

Mọi giờ tính theo giờ Việt Nam (`gametime`). "Ngày" đổi lúc 0 giờ.

## 1. Quy định

- Mỗi phần A–D một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không dùng worktree.
- **Không sửa** `.as`, SWF, bundle H5, `quietMethods`. Không `make game reset`. Không in mật khẩu DB.
- Không comment trong thân hàm Go. File mới dưới 400 dòng. Các file `rewards.go`, `npc_click.go`, `npc_script.go`, `main.go` đã dài: chỉ thêm lời gọi.
- Test 🔴 phải đỏ trên nền cũ trước khi sửa. Đỏ chỉ vì chưa có hàm thì ghi rõ như vậy.
- Thấy hiện trạng khác mục 2 thì dừng và ghi vào báo cáo.

## 2. Kết quả khảo sát

Đọc code, client và DB. **Chưa chơi thử.**

| # | Hiện trạng | Bằng chứng |
|---|---|---|
| 1 | Client lấy NPC giao và trả từ bảng riêng của nó (`startNpc = -2`), nên sửa DB cũng không hiện nhiệm vụ | `NpcFuncPanel.as:277`; bundle H5 |
| 2 | **Lỗ hổng lì xì:** `takeQuest` chỉ chặn loại 7 và 9, không kiểm NPC. 1686–1689 không có điều kiện, nên nhận xong là trả được ngay, mỗi ngày một lần | `h/quest/lifecycle.go`, `TakeQuest`; `domain/quest/quest.go:56` |
| 3 | `takeBuildQuest` đi cùng đường nhận nhiệm vụ | `h/quest/lifecycle.go`, `TakeBuildQuest` |
| 4 | NPC 243 (map 9) có cửa hàng 72 và **12 nhiệm vụ khác** như Làm Thiệp Năm Mới (5417). Hiện: có nhiệm vụ thì mở bảng nhiệm vụ, không có thì mở thẳng cửa hàng | `h/npc/npc_click.go`, cuối `ClickNpc` |
| 5 | Chữ (1161–1164) và kẹo (1288) thuộc loại 508, nằm ở **túi nhiệm vụ**. Túi quà (1158–1160) và lệnh kỳ (731) khi trao thưởng nằm ở túi thường | `resolveRewardSlotType` ở `app/combat/rewards.go`; `Ledger.Give` |
| 6 | `ApplyItemDrops` thoát sớm khi không có đồ rơi thường | `app/combat/rewards.go:139` |
| 7 | Trận dã ngoại chỉ bắt đầu ở một chỗ. `battle.go:61` và `:66` cho client tự gửi mã quái, nên **không** được coi là dã ngoại | `h/combat/encounters.go:294` |
| 8 | Đã có bộ đếm lượt nguyên tử, khoá theo (nhân vật, mã, ngày). Cột mã không ràng buộc, dùng được số âm | `player.consume_item_daily_use`; `app/item/daily_use_limit.go` |
| 9 | Mở 1 túi quà ra 1 món | `app/item/award_picker.go` |
| 10 | Nhân vật nhận EXP nhiệm vụ thì pet đang theo cũng nhận cùng số EXP | `app/quest/complete_rewards.go` |

## A. Bịt lỗ hổng

Danh sách khoá: `1686–1693` và `1762–1765` (12 mã, gồm cả 1690).

1. Từ chối ở **tầng service**, trong cả ba chỗ: `CanAcceptQuestWithSnapshot`, `AcceptQuestWithFeeInfo`, `CompleteQuestWithChoice`. Chặn ở handler là chưa đủ.
2. Khoá **quanh năm**, kể cả trong event. Đường nhận thưởng duy nhất là menu ở phần C, nơi có kiểm lịch và lượt.
3. Câu báo: `Phần quà này nhận tại Sứ Giả Năm Mới trong dịp Tết.`
4. Commit phần A trước. Đây là lỗi đang có, có thể đưa về bản gốc sớm hơn các phần sau.

🔴 Test, với đủ 12 mã:
- `takeQuest` với NPC `-1`, `243`, `721`; `takeBuildQuest`; `finishQuest`: bị từ chối, tiền, EXP và túi không đổi.
- Nhân vật có sẵn 1689 ở trạng thái đang làm (tạo thẳng trong repo): `finishQuest` vẫn bị từ chối.
- `autoTaskStart`, `taskSweepSure`, `taskFinishByGold` với 12 mã: không nhận được gì.
- 5417 và một nhiệm vụ ngày bất kỳ vẫn nhận và trả bình thường.

## B. Lịch, hằng số và đồ rơi

### B.1 Hằng số

Tạo gói `app/festival`. Mọi số chỉnh được nằm trong **một file** `config.go`:

| Hằng số | Giá trị |
|---|---|
| Mở | `2027-01-30 00:00` |
| Hết rơi đồ, hết lì xì | `2027-02-21 00:00` (không gồm mốc này) |
| Hết đổi đồ | `2027-02-24 00:00` (không gồm mốc này) |
| Tỉ lệ Mới, Năm, Vui / Vẻ / kẹo, trên 10.000 | `300` / `100` / `5000` |
| Giới hạn đổi chữ / nộp kẹo mỗi ngày | `5` / `1` |
| Số kẹo mỗi lần nộp | `100` |
| Số túi cho 2 / 3 / 4 chữ | `1` / `2` / `4` |
| Mã đợt lì xì (ngày dùng làm khoá đếm) | `2027-01-30` |

🔴 **Mã đợt lì xì tách riêng khỏi ngày mở.** Nếu dùng chung, dời ngày mở giữa event là mọi người nhận lì xì thêm lần nữa. Ghi lưu ý này ở đầu file.

Service nhận cấu hình và đồng hồ từ ngoài để test được. Một test chốt đúng các giá trị ở bảng trên.

### B.2 Đồ rơi

1. Thêm cờ dã ngoại vào `Battle`. Chỉ `encounters.go:294` bật cờ, khi map có `t = 1`, không phải map phụ bản (`dungeonrun.IsDungeonMap`) và không phải 525 (Thành Phố Chìm).
2. Viết đồ rơi event trong file mới của `app/combat`, gọi **riêng, ngay sau** `ApplyItemDrops` trong `service.go`. Không đặt bên trong `ApplyItemDrops` (dòng 6 mục 2).
3. Chỉ chạy khi: trận có cờ, phe người chơi thắng, đang trong thời gian rơi. Lấy giờ lúc trận kết thúc.
4. Với mỗi con quái **đã chết**: quay riêng từng chữ, và quay kẹo nếu mã quái là `5, 12, 43, 44, 47, 54, 65, 70`.
5. Mỗi món rơi cho **một** người còn sống trong nhóm, chọn ngẫu nhiên trong số đủ cấp: chữ từ cấp 10, kẹo từ cấp 25. Không ai đủ cấp thì không rơi.
6. **Không** nhân theo hệ số rơi đồ của server hay hệ số đồ nhiệm vụ. Tỉ lệ ở B.1 là tỉ lệ thật.
7. Vật phẩm là đồ **khoá**, vào túi nhiệm vụ. Gộp số lượng theo người và mã trước khi thêm. Thêm vào `result.ItemRewards` và phần thưởng từng người như đồ rơi thường, để client hiện ở bảng kết quả.
8. Lỗi thêm đồ: ghi log, không làm hỏng việc kết thúc trận.

🔴 Test:
- Trận chỉ có quái không có bảng rơi: đồ event vẫn rơi.
- Không rơi khi: trước mốc mở một giây; đúng mốc `21/02 00:00`; thua; quái còn sống; trận không có cờ; trận do client tự gửi mã quái; map 525; map phụ bản.
- Hệ số rơi của server bằng 0 hoặc 10: số đồ event không đổi với cùng bộ số ngẫu nhiên.
- Nhóm có người chết và người thiếu cấp: hai người đó không nhận.

## C. Menu ở Sứ Giả Năm Mới (NPC 243)

### C.1 Menu

- **Ngoài thời gian event:** NPC chạy **y như cũ** (dòng 4 mục 2).
- **Trong event** (kể cả 3 ngày cuối): bấm NPC hiện `onList`, cách làm như `h/npc/wing_envoy.go`, đặt ở file mới.

| Mục | Hiện khi |
|---|---|
| Nhận lì xì năm mới | Đến hết 20/02 |
| Đổi 2 chữ, 3 chữ, 4 chữ (ba mục) | Cả thời gian đổi |
| Nộp 100 Kẹo Ngưu Ngưu | Cả thời gian đổi |
| Thể lệ | Luôn |
| Cửa hàng | Luôn, mở cửa hàng 72 |
| Nhiệm vụ liên quan | Khi NPC có nhiệm vụ cho nhân vật, dùng `open_npc_interaction_243` |

Thể lệ ghi: ngày mở và đóng, chữ và kẹo rơi từ đâu (tên quái và map), số lượt, phần quà. Ghi rõ kẹo rơi từ 8 loại quái, không phân theo cấp người chơi. Các con số lấy từ `config.go`, không gõ tay lần hai.

### C.2 Kiểm trước khi trao

`npcScript` gọi được từ client bất kỳ lúc nào, nên server **kiểm lại tất cả** ở mỗi lần bấm: đang trong thời gian, nhân vật đang ở map 9, đủ cấp, đủ đồ, còn lượt.

### C.3 Phần thưởng

| Việc | Cấp | Trừ | Nhận | Khoá đếm |
|---|---|---|---|---|
| Lì xì | 25–34 / 35–44 / 45–54 / 55–160 | — | 500 bạc khoá / 700 / 1.000 / 1.500 **vàng khoá** | `-1686`, mã đợt lì xì, giới hạn 1 |
| Đổi 2 chữ | 10–160 | Mới, Năm | 1 túi 1158 | `-1691`, hôm nay, giới hạn 5 |
| Đổi 3 chữ | 10–160 | Thêm Vui | 2 túi 1159 | `-1691` |
| Đổi 4 chữ | 10–160 | Thêm Vẻ | 4 túi 1160 | `-1691` |
| Nộp kẹo | 25–34 / 35–44 / 45–54 / 55–160 | 100 kẹo | 1 Đông Huyền Lệnh Kỳ (731), 30.000 / 50.000 / 80.000 / 100.000 EXP | `-1762`, hôm nay, giới hạn 1 |

- Túi quà và lệnh kỳ là đồ khoá. Bốn mức lì xì dùng **chung một khoá đếm**.
- Khoá đếm dùng số âm để không đụng mã vật phẩm thật.
- Số tiền, EXP, mức cấp: đọc từ dữ liệu nhiệm vụ có sẵn (`GetQuest`), không gõ lại. Dữ liệu thiếu thì từ chối và ghi log `Error`.
- EXP cộng cho cả nhân vật và pet đang theo, như nhiệm vụ thường.

### C.4 Thứ tự xử lý

Trong `app/festival`, giữ `itemService.LockCharacter` suốt quá trình. Khoá này không vào lại được, và lấy nhân vật **sau** khi khoá.

1. Kiểm điều kiện C.2.
2. Mở `Ledger`, trừ đồ từ túi nhiệm vụ, rồi kiểm chỗ trống bằng `Room`.
3. Trừ lượt bằng `ConsumeDailyUse`. Hết lượt: trả lại đồ, báo người chơi.
4. Trao đồ, cộng tiền hoặc EXP, lưu nhân vật.
5. Gọi `SavePlayer`.

| Lỗi ở | Xử lý |
|---|---|
| Bước 2 | `Undo` |
| Bước 3, lỗi DB | `Undo`, **không** cộng lại lượt vì chưa biết đã trừ chưa. Ghi log `Error` |
| Bước 4 | `Undo`, cộng lại lượt. Không để tiền hay EXP đã cộng dở |
| Bước 5 | Giữ nguyên phần thưởng, ghi log. Dữ liệu còn trong cache và sẽ được lưu ở lượt sau |

Chưa nối được bộ đếm lượt thì từ chối, không trao.

**Báo client:** đồ mất và đồ mới qua `SendLedger`; tiền và EXP bằng đúng các callback mà `FinishQuest` đang dùng, gồm cả sự kiện lên cấp. Không phát sự kiện "hoàn thành nhiệm vụ".

**Rủi ro chấp nhận:** server sập giữa bước 3 và 5 thì người chơi mất một lượt. Ưu tiên không nhân đôi quà. Log phải đủ mã nhân vật và loại quà để bù tay.

🔴 Test:
- Lịch: một giây trước và đúng ba mốc ở B.1, cho từng việc.
- Lì xì: cấp 34 nhận, lên 35, 45, 55 rồi nhận lại: bị từ chối. Đổi ngày mở trong cấu hình rồi nhận lại: vẫn bị từ chối.
- Cấp 24, 25, 34, 35, 44, 45, 54, 55, 160, 161: đúng mức hoặc bị từ chối.
- Đổi chữ: 5 lần xen kẽ ba loại, lần 6 bị từ chối, sang ngày mới đổi lại được. Chữ thừa còn nguyên.
- Nộp kẹo: 99 kẹo từ chối; 150 kẹo còn 50; kẹo nằm ở hai chồng vẫn trừ đủ.
- Túi đầy, trao đồ lỗi, lưu nhân vật lỗi, bộ đếm lỗi: đồ, tiền, EXP, lượt đúng theo bảng.
- 20 yêu cầu cùng lúc, chạy với `-race`: lì xì đúng 1 lần, đổi chữ đúng 5 lần.
- **DB thật:** bộ đếm với khoá âm, tạo lại service rồi nhận lại vẫn bị từ chối. Tự dọn dữ liệu, dọn lỗi thì test đỏ, theo mẫu `seedFIX85Chars`.
- Nhân vật ở map khác gọi thẳng `npcScript`: từ chối.
- Ngoài event: bấm NPC 243 cho kết quả y như trước, cả khi có và không có nhiệm vụ.

## D. Tài liệu

- Tạo `docs/memory/tet-event.md`, thêm một dòng vào `docs/PROJECT_KNOWLEDGE_BASE.md` và `docs/CHANGELOG_FIXES.md`. Ghi cách mở lại cho năm sau: đổi ngày **và** mã đợt lì xì.
- Log `Info` khi trao quà và khi từ chối: mã nhân vật, loại quà, lý do.

## 3. Không làm trong đợt này

- 1690 (đổi 1 chữ): không có vật phẩm cần và phần thưởng trong DB.
- Hiện nhiệm vụ Tết trong sổ nhiệm vụ: phải vá cả hai client.
- Sửa ruột ba túi quà.
- Thu hồi chữ và kẹo còn dư sau event.
- Kiểm NPC cho mọi nhiệm vụ khác trong `takeQuest`. Ghi nhận để xét riêng.

## 4. Kiểm trước khi nộp

- `gofmt -l`, `make vet`, `make build`, `GOARCH=amd64 go test ./...`. Dán kết quả thật.
- `CGO_ENABLED=1 go test -race` cho `app/festival`, `app/combat`, `app/quest`, `app/item`, `h/npc`, `h/quest`, `h/combat`.
- Test DB thật chạy hai lượt, không bị skip. Sau đó DB vẫn còn đúng 2 nhân vật, bộ đếm không còn dòng test.
- `git diff --name-only 8d9cb47d` không có `supabase/`, `.as`, SWF, bundle H5.
- Rebuild `mcgame-server` với **giá trị đã chốt ở B.1**, dán log khởi động.

## 5. Người dùng chơi thử sau khi PASS

Event chưa mở nên phải tạm đổi ngày trong `config.go` rồi build lại, **chỉ ở sandbox, không commit**. Đổi cả mã đợt lì xì sang ngày khác để không dùng mất lượt thật. Xong thì trả lại và build lại; test chốt giá trị ở B.1 sẽ đỏ nếu quên.

Thử trên cả Flash và H5:
- [ ] Bấm Sứ Giả Năm Mới: hiện menu đủ mục, chữ tiếng Việt không lỗi.
- [ ] Nhận lì xì: số vàng khoá tăng ngay. Bấm lần hai bị từ chối.
- [ ] Đánh quái ngoài map: chữ hiện ở bảng kết quả và trong túi nhiệm vụ.
- [ ] Đánh Độc Nhãn Ốc Đảo ở Thiên Lục Châu: có kẹo.
- [ ] Đánh trong phụ bản: không có chữ hay kẹo.
- [ ] Đổi 2, 3, 4 chữ: ra 1, 2, 4 túi. Mở túi ra đồ.
- [ ] Nộp 100 kẹo: nhận lệnh kỳ và EXP, pet cũng tăng EXP.
- [ ] Cửa hàng và nhiệm vụ Làm Thiệp Năm Mới vẫn mở được từ menu.
- [ ] Trả lại ngày thật: bấm NPC chạy như cũ.
