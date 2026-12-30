# TASK `FIX_89`: Mật Đạo Phản Kích Chiến

**Trạng thái:** **ĐÃ DUYỆT** (29/12/2026). Người dùng chốt M1–M7 theo đề xuất và đồng ý K2 (phiên riêng từng nhóm).
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `5ee7d973` (`FIX_88` đã PASS), trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`.
**Báo cáo:** `.handoff/RESULT_FIX89.md`.
**Cổng DB sandbox:** Postgres `55432`, Studio/MCP `55433`, đọc từ `docker/.env`. `CLAUDE.md` còn ghi 54322 và 54323, không dùng ở sandbox.
**DB:** không migration. Một file seed nhỏ cho M7, còn lại không đụng. **Client:** không sửa.
**Hạn:** nếu kịp thì nộp trước 16/01/2027 để chơi thử chung. Không kịp thì `FIX_85`–`FIX_88` vẫn đi trước.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Các điểm đã chốt

**Người dùng chốt.** Cột "Nguồn" cho biết số nào có căn cứ, số nào do Claude đặt.

| # | Chốt | Nguồn |
|---|---|---|
| **M1** | Qua NPC 61: mỗi nhân vật **1 lần mỗi ngày** (đổi ngày lúc 0h giờ Việt Nam) | Suy ra từ một bài hướng dẫn 4399: lúc đầu vào vô hạn là lỗi, sửa xong chỉ được 1 giờ |
| **M2** | Vào được từ 21:00 đến trước 22:00. Vào lúc nào cũng ở đủ 60 phút, nên người vào 21:50 ở tới 22:50 | Giờ mở và 60 phút có nguồn. Cho ở quá 22h là **tự đặt** |
| **M3** | Sách Dịch Chuyển Mật Đạo (128): ở **60 phút**. Sách 4 Giờ (2137): ở **240 phút** | **Suy ra từ tên.** Mô tả vật phẩm không nói 4 giờ là thời gian ở lại. Hai túi quà gọi món 128 là "Sách … 1 Giờ" |
| **M4** | Dùng Sách được **mọi giờ**, không mất 20 vàng, không tính vào M1, không giới hạn số lần, từ cấp 10, chỉ khi **không ở trong nhóm** | Cấp 10 và "không dùng trong nhóm" nằm trong dữ liệu vật phẩm. Phần còn lại **tự đặt**. Không giới hạn giờ vì nhiệm vụ 4638 cần tới NPC 300 trong Mật Đạo |
| **M5** | Phí 20 vàng **mỗi người**, trừ vào loại vàng người đó đang chọn (khoá hoặc thường) | 20 vàng có nguồn. "Mỗi người" và loại vàng **tự đặt** theo cách trừ sẵn có |
| **M6** | Cho trùm xuất hiện theo tỉ lệ có sẵn trong DB: 1% ở tầng 1 và 2 (quái 452), 4% ở tầng 3 (quái 727) | DB. Hiện code đang loại trùm khỏi quái ngẫu nhiên |
| **M7** | Nhận nhiệm vụ 4638 thì được phát **1 Sách 128** | Lời thoại nhiệm vụ nói đưa sách, nhưng dữ liệu chưa phát |

**Architect chốt khi khảo sát:**

| # | Chốt | Lý do |
|---|---|---|
| **K1** | Khai báo Mật Đạo bằng khung `app/dungeonrun`, mẫu gần nhất là `khong_gian.go` | Khung đã có đếm giờ tính cả lúc offline, cảnh báo 10/5/1 phút, chờ đánh xong mới đưa ra, vào lại khi rớt mạng, và đưa về Đông Huyền khi hết giờ. Đúng luật nguồn |
| **K2** | Mỗi lượt vào là một phiên riêng của nhóm. Người của phiên khác không thấy nhau | Khác bản 4399, nơi đây là map chung. Khung hiện tại tách theo phiên; làm map chung có giờ riêng từng người cần một hệ thống khác |
| **K3** | EXP lấy từ cột `exp_multi` của map: 2,0 ở tầng 1 và 2, **2,5** ở tầng 3 | DB. Tầng 1 và 2 đúng 200% như nguồn |
| **K4** | Hệ số EXP và cấp quái theo người **chỉ** áp cho map của Mật Đạo | Map 562–576 cũng có `exp_multi` 2,0, trong đó 576 thuộc Vùng Đất Rèn Luyện. Áp chung sẽ đổi EXP ở nơi khác |
| **K5** | Không sửa tỉ lệ rơi | DB đã có: sách bị động 1/50000, trùm 10/50000 |
| **K6** | Không sửa nhiệm vụ 1850 | Loại 6 đã giới hạn 1 lần mỗi ngày trong `daily_quest.go` |
| **K7** | Giữ nguyên NPC 300: đưa về Lê Dương Bắc, phí 1000 bạc như dữ liệu | Đường `handleNpcTransport` có sẵn, chỉ cần test |

## 1. Quy định

- Mỗi phần A–E một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không dùng worktree.
- **Không sửa** `.as`, SWF, bundle H5, `quietMethods`. **Không** `make game reset`. Không in mật khẩu DB.
- Không comment trong thân hàm Go, chỉ ghi chú đầu file. File dưới 400 dòng. `dungeon_entry.go` đang 359 dòng, `encounters.go` 391: **tách file mới**, đừng viết thêm vào đó. `app/combat/service.go` đã 905 dòng, chỉ sửa đúng dòng cần và đặt hàm mới ở file khác.
- Test 🔴 phải đỏ trên nền cũ trước khi sửa. Đỏ chỉ vì chưa có hàm hay file thì ghi rõ như vậy.
- Thấy hiện trạng khác mục 2 thì dừng và ghi vào báo cáo.

## 2. Kết quả khảo sát

**Map**

| Map | Tên | Điểm vào | `exp_multi` | Quái thường | Trùm |
|---|---|---|---|---|---|
| 140106 | Mật Đạo 1 | 216,122 | 2,0 | 448, 449, 450, 451 | 452 (1%) |
| 140105 | Mật Đạo 2 | 1225,700 | 2,0 | 448, 449, 450, 451 | 452 (1%) |
| 140104 | Mật Đạo 3 | 1225,700 | 2,5 | 723, 724, 725, 726 | 727 (4%) |

Cấp quái trong DB cố định: 38 ở tầng 1 và 2, 80 ở tầng 3. Cột `exp` là -1, nên EXP mỗi con tính bằng cấp × 10.

**Đường đi**

| Cổng hoặc NPC | Ở map | Dẫn tới | Hiện trạng |
|---|---|---|---|
| Cổng 1477 / 1478 | 140106 / 140105 | Nối hai tầng | Chạy sẵn |
| NPC 1119 | 140105 (260,150) | Tầng 3 | **Bấm không có gì** |
| Cổng 1947 | 140104 | 140105 | Chạy sẵn, qua `gateTargetMapFallback` |
| NPC 300 | 140106 (1346,716) | Lê Dương Bắc 1763,637, 1000 bạc | Có dữ liệu, chưa thử |
| NPC 61 | 15 (1746,602) | Cửa vào | **Bấm không có gì** |

**Nhiệm vụ**
- 1850: nhận và trả ở NPC 277 (Đông Huyền), cấp 30–160, diệt 100 con mỗi loại 448–451, thưởng 1 Đông Huyền Lệnh Kỳ (Lục). Quái tầng 3 không tính.
- 4638: cấp 121–160, nhận ở NPC 541, trả ở NPC **300** trong Mật Đạo 1. Lời thoại nói đưa một quyển sách, nhưng `start_grant_item` đang trống nên người chơi không nhận được.

**Code đang sai so với luật**
1. Sách 128 và 2137 đưa thẳng vào 140106 (`app/item/effect_scroll.go`): không giới hạn giờ, tự tách người dùng khỏi nhóm thay vì từ chối.
2. `exp_multi` của map không được đọc ở đâu trong Go, nên Mật Đạo cho EXP như map thường.
3. Quái không theo cấp người chơi. `NormalizeEncounterTemplateForPlayer` chỉ **hạ** cấp quái xuống cấp người + 5, không nâng. Người cấp 100 gặp quái cấp 38, và do chênh cấp quá lớn nên chỉ nhận 10% EXP.

**Ghi chú cân bằng, không cần xử lý:** 21–22h nằm trong khung EXP gấp đôi của server (18–22h), nên trong giờ mở Mật Đạo người chơi nhận 2 × 2 = 4 lần, và 5 lần ở tầng 3.

---

## A. Khai báo phiên và cửa NPC 61

**A1. Khai báo** ở file mới `app/dungeonrun/mat_dao.go`: map 140106, 140105, 140104; vào 140106; `MinPlayers` 1; cấp 30; 60 phút; không vé; không `Rejoin`, không `Final`, không `Battles`. Khai `ExitMap` là 15.
- Cổng NPC 1119: 140105 → 140104, không điều kiện.
- Cổng cảnh 1477, 1478, 1947 không cần khai: `TryGate` cho qua cổng chưa khai khi người chơi thuộc phiên.

**A2. Ba trường mới trong `DungeonSpec`**, giá trị 0 nghĩa là không dùng, nên các phụ bản cũ không đổi:
- Phí vàng mỗi người.
- Khung giờ mở, tính theo giờ Việt Nam qua `gametime.InICT`: từ 21:00:00, đóng đúng 22:00:00.
- Số lần vào mỗi ngày.

Dùng đồng hồ của `dungeonRuns.Now()`, không gọi `time.Now()`, để test đặt được giờ.

**A3. Đếm lượt ngày** bằng `DailyUseLimiter` có sẵn (`player.consume_item_daily_use`), khoá là hằng số âm **-140106**, như các bộ đếm Tết trong `app/festival/config.go`. Không cần bảng hay hàm mới.

**A4. Trình tự vào cửa** trong `enterDungeon`:
1. Kiểm giờ mở trước tiên. Ngoài giờ báo: `Mật Đạo chỉ mở từ 21:00 đến 22:00 hằng ngày.`
2. Kiểm mọi thành viên như hiện nay, thêm: đủ vàng, còn lượt hôm nay. Ai thiếu thì nêu tên và lý do, **không trừ của ai**. Kiểm số lượt ở bước này chỉ được **đọc**. Nếu chưa có hàm đọc thì bỏ kiểm trước, dựa vào bước 3 và hoàn trả.
3. Trừ lượt, rồi trừ vàng của từng người bằng `Bench.PayGold`.
4. Tạo phiên. Lỗi ở bước 3 hoặc 4 thì hoàn vàng và lượt cho **mọi** người đã trừ.
5. Gửi cập nhật vàng cho từng người, dùng lại khoá callback của các chỗ trừ vàng hiện có.

Bench giữ khoá nhân vật tới khi `Close`. Phải đóng bench của người này trước khi mở của người khác; muốn hoàn trả thì mở lại. Không giữ nhiều khoá cùng lúc, vì hai nhóm có thể khoá chéo nhau.

**A5. Bảng chọn ở NPC 61:** thêm vào `instanceDoorSpecs`, `RequiredMap` 15. Lời thoại:
`Quân đoàn Hắc Lĩnh đang tràn vào Mật Đạo. Mở 21:00–22:00 mỗi ngày, cấp 30 trở lên, phí 20 vàng mỗi người, mỗi ngày vào một lần và ở tối đa 60 phút. Quái mạnh theo người cấp cao nhất trong nhóm.`

Lời kết của `enterDungeon` khi tạo phiên lỗi đang ghi "đã hoàn lại vé". Khi phụ bản không dùng vé thì ghi "đã hoàn lại phí".

**Test:**
- 🔴 Bấm NPC 61 lúc 21:00:00 và 21:59:59 vào được; lúc 20:59:59 và 22:00:00 bị từ chối, không trừ gì.
- 🔴 Trừ đúng 20 vàng, đúng loại vàng đang chọn. Có 19 vàng thì bị từ chối.
- 🔴 Vào lần hai cùng ngày bị từ chối, vàng còn nguyên. Sang ngày sau vào được.
- 🔴 Nhóm ba người, một người thiếu vàng: không ai mất vàng hay lượt, tin nhắn nêu tên người thiếu.
- 🔴 `CreateRun` lỗi: cả ba được hoàn đủ vàng và lượt.
- Gửi thẳng script cửa vào khi đang ở map khác: không vào được.
- NPC 1119 đưa cả nhóm lên tầng 3; cổng 1947 đưa về tầng 2; người không có phiên bị từ chối.
- NPC 300: đi ra Lê Dương Bắc, trừ 1000 bạc, phiên đánh dấu đã rời, lên map 15 không còn mã phiên. Trưởng nhóm đi ra thì thành viên đi theo.
- Rớt mạng rồi vào lại trước hạn: còn ở trong, giờ vẫn chạy. Sau hạn: ở Đông Huyền.
- Một test DB thật cho bộ đếm khoá âm: trừ, từ chối lần hai, hoàn, trừ lại được. Dọn dữ liệu test sau khi chạy.

## B. Sách 128 và 2137

- Bắt hai món này trong `h/item/use.go` **trước** `itemService.UseItem`, cùng chỗ và cùng kiểu với `useSummonStone`. Không đi qua `performTransport` nữa.
- `h/item` chưa có dịch vụ phiên. Khai một interface nhỏ trong `h/item`, cho handler NPC thực hiện, nối dây ở `cmd/gameserver/main.go`. Phần tạo phiên và chuyển map phải **dùng chung** một hàm với cửa NPC 61, không chép lại.
- Thời gian ở lại: `CreateRun` lấy `Duration` từ bản `spec` được truyền vào, và không chỗ nào khác đọc lại trường này. Truyền bản sao đã đổi `Duration` là đủ, không sửa khung. `EndAt` được lưu DB nên khởi động lại server vẫn đúng.
- Trừ đúng **ô người chơi vừa bấm**, bằng `Ledger`, hoàn lại khi tạo phiên lỗi.
- Từ chối và **không trừ sách** khi: đang trong nhóm (kể cả đang AFK), đang đánh, đang ở phiên phó bản nào đó kể cả Mật Đạo, dưới cấp 10. Bấm sách khi đang ở trong Mật Đạo không cộng thêm giờ.
- Lời nhắc khi trong nhóm: `Không thể dùng Sách Dịch Chuyển Mật Đạo khi đang ở trong nhóm.`
- Sau khi dùng thành công vẫn phát `EmitItemUsed` như cũ.
- Bỏ nhánh Mật Đạo trong `effect_scroll.go`, kể cả phần dò chữ "mật đạo" trong tên. Nếu có đường nào vẫn gọi tới hiệu ứng cũ cho hai món này thì phải báo lỗi và **không trừ sách**.
- `special_items_test.go:88` và `fix15_items_test.go:27` đang kiểm `teleport_map_id` 140106. Chuyển thành test cho đường mới, ghi lý do trong báo cáo.

**Phát sách cho nhiệm vụ 4638 (M7):**
- File seed mới `supabase/seeds/zzz_fix89_tunnel_quest_scroll.sql`: đặt `start_grant_item` 128, `start_grant_qty` 1 cho nhiệm vụ 4638. Chạy lại nhiều lần vẫn đúng. Ghi vào `auto_apply_seeds.txt` như các đợt trước và nạp tay vào DB sandbox.
- Kiểm việc hủy rồi nhận lại nhiệm vụ có được phát thêm sách không. Nếu có thì **dừng phần này** và ghi vào báo cáo, vì sách có giá trị và dùng không giới hạn.

**Test:**
- 🔴 Món 128 tạo phiên 60 phút, món 2137 tạo phiên 240 phút; mất đúng một sách ở ô vừa bấm.
- 🔴 Đang trong nhóm: bị từ chối, sách còn nguyên, **vẫn ở trong nhóm**.
- Dùng được lúc 10h sáng, không mất vàng, không tính lượt NPC. Sau đó vẫn vào qua NPC 61 được trong giờ mở.
- Bấm sách khi đang ở trong Mật Đạo: sách còn nguyên, giờ kết thúc không đổi.
- `CreateRun` lỗi: sách được trả lại.
- Nhiệm vụ 4638: dùng sách ngoài giờ mở, bấm NPC 300, trả được nhiệm vụ. NPC 300 vẫn có cả nhiệm vụ lẫn lựa chọn đi về.

## C. Quái theo cấp và trùm

- Thêm vào `DungeonSpec` một cờ cho cấp quái theo người, chỉ bật ở Mật Đạo.
- Khi cờ bật, cấp quái bằng **cấp cao nhất trong những người vào trận** (`eligibleBattleRoster`), áp cho cả quái thường và trùm. Tính chỉ số bằng `CalculateCreatureStats(creature, cấp đó)`.
- Đừng để `NormalizeEncounterTemplateForPlayer` hạ cấp theo người khởi trận: trưởng nhóm cấp 30 đi cùng người cấp 100 phải gặp quái cấp 100, không phải 35.
- `isAllowedBossRandomEncounter`: thêm 452 cho map 140105 và 140106, 727 cho map 140104. Giữ luật cũ của map 577.
- Hệ quả đã biết: trần số quái mỗi trận là số dòng quái của map, nên tăng từ 4 lên 5 với nhóm từ 3 người. Chấp nhận.

**Test:**
- 🔴 Người cấp 100 đi một mình gặp quái cấp 100. Người cấp 30 ở tầng 3 gặp quái cấp 30.
- 🔴 Nhóm cấp 30 (trưởng) và 100: quái cấp 100. Thành viên AFK cấp 160 không tính.
- 🔴 Trùm 452 và 727 ra đúng khoảng tỉ lệ trong DB (99–100 và 96–100).
- Map ngoài Mật Đạo, trong đó có 516, 577 và một map thường: cấp quái không đổi.
- Báo cáo kèm bảng HP và công của quái 448, 452, 723, 727 ở cấp 30, 60, 100, 160 để rà độ khó.

## D. EXP theo map

- Thêm một cờ trong `DungeonSpec` cho hệ số EXP của map, chỉ bật ở Mật Đạo.
- Ở `EndBattle` (`app/combat/service.go:660`), nhân thêm `exp_multi` của `battle.MapID` khi cờ bật. Giá trị nhỏ hơn hoặc bằng 0 thì tính là 1. Không nhân vào bạc và tỉ lệ rơi.
- EXP pet tính từ EXP trận nên tăng theo. Kiểm rằng hệ số không bị nhân hai lần.

**Test:**
- 🔴 Cùng một nhóm quái: tầng 1 và 2 cho gấp 2,0, tầng 3 gấp 2,5 so với map thường.
- 🔴 EXP pet cũng gấp đúng một lần hệ số đó.
- Bạc không đổi.
- Map 576: EXP không đổi dù DB ghi `exp_multi` 2,0.
- Trong khung EXP gấp đôi của server, hai hệ số nhân với nhau: tầng 1 gấp 4 lần.
- Nhiệm vụ 1850: cả nhóm cùng được tính quái 448–451; quái tầng 3 không tính.

## E. Tài liệu

- `docs/memory/dungeon-runs.md`: mục Mật Đạo, và các trường mới của `DungeonSpec`. Ghi rõ số nào tự đặt (M1–M5).
- `docs/memory/battle-combat.md`: cấp quái theo người và EXP theo map chỉ áp cho phụ bản có bật cờ.
- `docs/memory/item-inventory.md`: Sách 128 và 2137.
- `docs/memory/quest-start-grants.md`: thêm nhiệm vụ 4638.
- `docs/CHANGELOG_FIXES.md`: một dòng cho `FIX_89`.

---

## 3. Không làm trong đợt này

- Rương sự kiện Hoan Lạc Tầm Bảo và hai Thương Nhân Thần Bí (NPC 82, 83).
- Phần thưởng chiến tích và Đông Huyền Bí Dược mà nguồn có nhắc: chưa có số lượng hay cách nhận.
- Tỉ lệ rơi, thưởng nhiệm vụ.
- Giá Sách trong shop. Người dùng chốt giữ nguyên giá Sách 4 Giờ (1 vàng) khi test, rà lại cùng Trứng Bạch Kim trước khi mở chính thức.
- Map chung cho nhiều nhóm (K2).
- Cấp, EXP hay trùm ở map khác.

## 4. Kiểm trước khi nộp

- `gofmt`, `make vet`, `go test` toàn bộ với `GOARCH=amd64`. Chạy `-race` (`CGO_ENABLED=1`) cho `app/dungeonrun`, `app/combat`, `app/item`, `h/npc`, `h/item`, `h/instance`, `h/combat`. Chia thành nhiều lệnh chạy song song.
- Test DB thật phải **chạy**, không được ở trạng thái bỏ qua; đọc cổng từ `docker/.env`, không ghi cứng.
- Chạy lại toàn bộ test của Không Gian Đa Chiều, Kho Báu Đại Mạc, Ảo Ma Tháp và Mê Trận, vì cùng dùng đường vào phụ bản.
- `git status` sạch, trừ `.handoff/`. Báo cáo có: mã commit, bằng chứng test 🔴 đỏ trước khi sửa, bảng chỉ số quái ở phần C, các chỗ khác TASK.

## 5. Người dùng chơi thử sau khi PASS

Thử trên cả Flash và H5:

1. Trước 21h, bấm Trưởng Cận Vệ Mật Đạo ở Lê Dương Bắc: báo giờ mở, không mất vàng.
2. Trong 21–22h: vào được, mất 20 vàng. Hình nền cả ba tầng hiện đúng.
3. Quái cùng cấp với bạn, EXP khoảng gấp đôi map thường cùng cấp vào cùng khung giờ.
4. Đi tầng 1 → 2 → 3 rồi quay lại tầng 2 bằng cổng.
5. Tắt game rồi vào lại: còn ở trong, thời gian vẫn chạy.
6. Ra bằng Mật Đạo Tiểu Binh, bấm lại Trưởng Cận Vệ: báo đã hết lượt hôm nay.
7. Dùng Sách ngoài giờ mở: vào được. Dùng khi đang trong nhóm: bị từ chối, sách còn nguyên.
8. Nhận nhiệm vụ Mật Đạo Phản Kích Chiến ở Đông Huyền, đánh vài trận: số quái tăng.
