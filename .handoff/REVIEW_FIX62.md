# REVIEW `FIX_62`

## Kết luận chung: **PASS** cả 3 đợt (sau commit `ba6e37f5`, 25/12/2026)

Còn lại: người dùng thử trong game rồi quyết định `git push`.

### Đợt 3: diff `4f390292..ba6e37f5` (`C4`, `N12`)

| Mục | Kết quả | Bằng chứng |
|---|---|---|
| 200 ID, hệ và chuỗi | **PASS** | Đọc hệ, các hệ kích hoạt và % sát thương từ mô tả DB của cả 200 dòng, so với cột `element` và với profile: 0 dòng lệch |
| Không ghi đè sát thương | **PASS** | `DamageMult = 0` ở cả 200 ID. Chạy engine có và không có profile: tỷ lệ sát thương 0.99–1.05, số mục tiêu trúng như nhau |
| *Phi Vũ!* bắn phụ | **PASS** | Chỉ `40101..40110`, 1…10% đúng mô tả từng cấp. Không phát `11500`, có gọi `triggerDeathBomb` |
| Chuỗi sống qua lượt | **PASS** | Lưu ở `Participant.ElementChain`. Processor mới mỗi lượt, 4000 trận: 48% kích hoạt; đúng hệ thì sát thương ×1.43 (khớp +30% cộng thêm bạo kích), 20% đòn bạo kích |
| Hết hạn, sai hệ | **PASS** | Bỏ trống một lượt: không trận nào còn hiệu lực. Dùng sai hệ: không cộng gì |
| Chỉ nhân vật người chơi | **PASS** | `executeSkill` chỉ vào nhánh này khi là `ParticipantTypeCharacter`; có test cho quái |
| `N12` | **PASS** | Cộng trên `resolvePctStat(...)`, test cả ba trường hợp: chỉ có số nguyên, cộng nhiều buff, đã có phần trăm |
| Test phủ phụ lục | **PASS** | 0 ID thiếu; đã gỡ 20 tên Xạ Thủ khỏi danh sách loại trừ. Gỡ `1801`, `1802` khỏi danh sách cũ là đúng vì đó là *Cuồng Phong Đạn* |

**Tôi tự chạy:** `go test ./...` 152 package đạt, `go vet ./...` sạch, `-race` đạt trên 4 package chiến đấu. Container `mcgame-server` được tạo sau commit, đang chạy, log không có lỗi.

**Ghi chú, không chặn:**
- `N15`: phát bắn phụ tính từ sát thương đã qua buff rồi lại đi qua `buffedDamage` lần nữa. Người dùng hoặc mục tiêu có buff tăng, giảm sát thương thì phần này bị tính hai lần. Phát phụ tối đa 10% nên lệch rất nhỏ.
- `N16`: tỷ lệ bắn phụ 50% (`ClassSkillPhiVuExtraShotChance`) là số tự đặt, mô tả chỉ ghi "có tỷ lệ". `Q5` chưa nói tới số này.
- `N17`: kỹ năng trượt vẫn có thể kích hoạt chuỗi, vì lượt tung 50% không xét trúng hay trượt. Mô tả không nói rõ.
- `N18`: server không gửi trạng thái nào cho client khi chuỗi đang chờ. Người chơi chỉ thấy qua sát thương tăng.
- Còn mở từ các đợt trước: `N2`, `N7`, `N8`, `N9`, `N10`, `N13`.

---

# Đợt 2, lần 2: `b021184c..4f390292`

## Kết luận Đợt 2: **PASS** (sau commit `4f390292`, 25/12/2026)

Được chạy Đợt 3 (`C4`) khi người dùng giao. `git push` chỉ khi người dùng yêu cầu. Phần "Đợt 2, lần 1" và Đợt 1 ở dưới giữ làm lịch sử.

### Đợt 2, lần 2: diff `b021184c..4f390292`

| Mục | Kết quả | Bằng chứng |
|---|---|---|
| `R1` số theo cấp | **PASS** | So lại tự động cả 674 ID với DB thật: 124 ID lệch trước đây còn 0. Tỷ lệ và số lượt lấy từ `tpl.BuffRate`, `tpl.BuffRound`, không ID nào lệch cột DB |
| `R2` *Hồng Liên* | **PASS** | Bộ đếm nằm ở `Participant.SkillRampCounts`. Processor mới mỗi lượt, cấp 10: 2529, 4006, 5070, 6472 |
| `R3` *Nhất Kích* | **PASS** | Nạp trong `buildPlayerParticipant`, hàm duy nhất tạo nhân vật người chơi cho PvE, tổ đội và PvP. Test đi qua `StartPVEBattleWithRoster` và `StartPVPBattle` |
| `R4` *Khiêu Khích* | **PASS** | Quái cấp 10 gây 2640–2819 lên người khiêu khích, so với 3012–3486 khi chưa bị khiêu khích. Sát thương quái nhận không tăng |
| `R5.1` *Hộ Vệ* | **PASS** | Đổi người được đỡ: người mới mất 0 HP, người đỡ chịu đòn |
| `R5.2` *Ôm Bom* | **PASS** | Nổ khi chết vì độc (400000). Có test riêng cho độc, liên kích, phản kích, phản đòn; chỉ nổ một lần |
| `R5.3` *Phục Thù* | **PASS** | 0 bậc lúc dùng, rồi +27, +54, +81%, sau đó hết. Dùng lại thì về 0 bậc |
| Hằng số thừa | **PASS** | Đã xóa, còn 9 |

**Tôi tự chạy:** `go test ./...` 152 package đạt, `go vet ./...` sạch, `-race` đạt trên 4 package chiến đấu. Test `R3` chạy 300 lần và các test domain mới chạy 200 lần, không lần nào trượt. Container `mcgame-server` được tạo sau commit và đang chạy.

**Ghi chú, không chặn:**
- `N13`: test `R1` ghi tay tỷ lệ và số lượt mẫu, và chỉ kiểm tra những bảng có trong review. Nó chưa đọc dữ liệu thật, nên nếu DB đổi số thì test không báo.
- `N14`: *Nhất Kích Phản Chiến* tung kỹ năng phụ thì kỹ năng phụ vẫn trừ MP riêng. Mô tả không nói rõ, giữ nguyên.
- `N9`–`N12` ở dưới vẫn còn. `N12` nên sửa kèm ở Đợt 3 nếu tiện.
- Chưa thử trên client: hình ảnh và biểu tượng của các kỹ năng mới.

---

# Đợt 2, lần 1: `6e64ae10..b021184c`

## Kết luận Đợt 2 lần 1: **NEED REVISION** (25/12/2026)

Diff `6e64ae10..b021184c` (`25e5c3b8`, `2eca48f4`, `b021184c`). Đợt 1 vẫn **PASS** (kết quả ở dưới). **Chưa chạy Đợt 3 (`C4`).**

| Phần | Kết quả |
|---|---|
| `C2`: các điểm móc trong engine | **FAIL**: `R2`, `R3`, `R4`, `R5`. Phần còn lại đạt |
| `C2`, `C3`: số theo từng cấp | **FAIL**: `R1`, 124 ID lệch DB |
| `C3`: cơ chế | **FAIL** một kỹ năng: `R2` (*Hồng Liên*). Phần còn lại đạt, `Q4` đúng |
| `N3` và test phủ ID | **PASS**, có ghi chú |
| Bỏ `10301` khỏi danh sách cũ | **PASS** |
| Không gắn profile cho 2 nhóm `kind = 3` | **PASS** |

**Tôi tự chạy:** `go test ./...` 152 package đạt; `go vet ./...` sạch; `-race` đạt trên `domain/combat`, `application/combat`, `application/battle`. Ngoài ra chạy engine nhiều lượt với kỹ năng và buff thật từ DB, và so bảng số của cả 674 ID với DB. Test tạm nằm ngoài repo.

---

## Phải sửa

### `R1`: số theo cấp không chép từ DB (124/674 ID)

Kế hoạch ghi "Số theo cấp chép từ mô tả trong DB". Bảng viết tay đúng ở cấp thấp nhất và cao nhất, còn cấp giữa phần lớn được nội suy đều. Test chỉ kiểm tra hai đầu nên không phát hiện.

Đây là **lỗi thụt lùi** với hệ số sát thương: `Template.Multiplier` mà server đọc từ mô tả vốn đã đúng, profile mới ghi đè bằng số sai. Ví dụ *Tứ Diện Sở Ca* 2025: DB 55%, server đọc 0.55, profile 0.42.

Số đúng, theo thứ tự cấp 1 đến 10 (ID không phải lúc nào cũng liền nhau, phải dò theo ID):

| Kỹ năng | Trường | Đúng theo DB |
|---|---|---|
| *Lạc Kích* 2002–2009, **2011, 2010** | sát thương % | 55, 65, 75, 90, 105, 120, 135, 155, 175, 195 |
| như trên | chảy máu, % điểm thần | 60, 70, 90, 110, 140, 180, 230, 290, 360, 420 |
| *Tứ Diện Sở Ca* **2652**, 2023–2031 và bản `!` 20101–20110 | sát thương % | 35, 40, 45, 55, 32, 38, 45, 55, 40, 48 |
| *Phấn Lực Đầu Cầu* 2114–2123 | × nhanh nhẹn | 1, 1.1, 1.2, 1.3, 1.4, 1.52, 1.64, 1.76, 1.88, 2 |
| *Thối Độc Chi Đinh* 2144–2153 và bản `!` 50301–50310 | sát thương % | 110, 120, 130, 145, 160, 175, 190, 210, 230, 250 |
| *Phá Giáp Kích* 2195–2204 và bản `!` 50501–50510 | sát thương % | 120, 130, 140, 160, 180, 200, 230, 260, 290, 320 |
| như trên | giảm thủ vật lý và ma pháp % | 10, 13, 16, 19, 22, 28, 34, 43, 52, 61 |
| *Huyết Mê Cuồng Sát* **2258**, 2256, 2257, 2259–2265 và bản `!` 60401–60410 | hút máu % | 10, 12, 14, 18, 22, 28, 34, 42, 50, 58 |
| *Ngưng Khí Quyết* 2267–2276 | chính xác | -10, -12, -14, -17, -20, -24, -28, -33, -38, -43 |
| như trên | xuyên phòng ngự | 5, 6, 7, 9, 11, 14, 17, 21, 25, 29 |
| *Quang Minh Hộ Thân* 1923–1932 và bản `!` 30401–30410 | hồi mỗi lượt % | 60, 70, 80, 90, 105, 120, 135, 150, 165, 180 |
| *Khai Sơn Chi Lực!* 10101–10110 | sát thương % | 135, 145, 155, 175, 195, 210, 230, 250, 275, 300 |
| *Khiêu Khích* 6047–6056 | giảm sát thương % | 4, 6, 8, 10, 10, 12, 14, 16, 16, 18 |
| *Sinh Mệnh Chúc Phúc* 6077–6086 | HP tối đa % | 4, 6, 8, 10, 13, 16, 19, 22, 26, 30 |
| *Linh Hồn Võ Thánh* 6097–6106 | kháng debuff | 3, 5, 7, 7, 9, 11, 11, 13, 15, 15 |
| như trên | số lượt | 4, 4, 4, 4, 5, 5, 5, 6, 6, 6 |
| *Phục Thù Đẫm Máu* 6127–6136 | % mỗi lượt | 5, 10, 15, 20, 25, 15, 18, 21, 24, 27 |
| *Phòng Ngự* 1778–1787 | số lượt | 3, 3, 3, 4, 4, 4, 5, 5, 5, 5 |
| *Ôm Bom Cùng Chết* 6057–6066 | số lượt | 3, 3, 3, 3, 4, 4, 4, 5, 5, 5 |
| *Lạc Phù Kết Giới* 6117–6126 | số lượt | 2, 2, 2, 2, 3, 3, 3, 3, 4, 4 |
| *Xung Kích* 1749 | trần sát thương | 1.62 (lệch rất nhỏ, sửa kèm) |

**Cách sửa**
- Tỷ lệ và số lượt: lấy `tpl.BuffRate`, `tpl.BuffRound` khi DB có số lớn hơn 0.
- Sát thương %: bỏ `DamageMult` ở những kỹ năng mà `Template.Multiplier` đã đọc đúng, để không còn hai nguồn số.
- Phần còn lại: chép theo bảng trên.

**Test bắt buộc:** so **mọi cấp** của các kỹ năng trên với bảng số chép từ DB, không chỉ hai đầu.

### `R2`: *Hồng Liên Xung Trảm* (6087–6096) không bao giờ cộng dồn

`skillRampCounts` nằm trong `TurnProcessor`, nhưng `commands.go:139` và `timeout_handler.go:54` tạo `TurnProcessor` **mới mỗi lượt**. Bộ đếm vì vậy luôn bắt đầu từ 0.

| Cấp 10, bốn lượt liên tiếp | Sát thương |
|---|---|
| Processor mới mỗi lượt (như server thật) | 2538, 2740, 2568, 2821 |
| Dùng chung một processor | 2605, 3907, 5237, 6952 |

**Sửa:** lưu bộ đếm trên `Battle` hoặc `Participant`, như `StatusManager`. **Test:** tạo `NewTurnProcessor` mới cho từng lượt.

### `R3`: *Nhất Kích Phản Chiến* (6137–6146) chỉ đánh thường

`Participant.LearnedSkillIDs` được đọc ở `class_skill_executor.go:334` nhưng **không nơi nào gán**. Danh sách luôn rỗng nên kỹ năng tốn MP rồi đánh thường.

**Sửa:** khi vào trận, nạp kỹ năng đã học của nhân vật từ `skillRepo` cho mọi đường tạo trận (PvE, tổ đội, PvP). **Test:** đi qua đường tạo trận thật, không gán tay `LearnedSkillIDs`.

### `R4`: *Khiêu Khích* làm quái **chịu thêm** sát thương

Mô tả: "khiến chúng phải tấn công bạn. Đồng thời giảm 4% sát thương". Code đặt chỉ số 15 và 16 của quái thành số âm, tức quái mất miễn thương. Đo cấp 10, đánh thường vào quái: khoảng 3100–3500 bình thường, lên 4279 và 4120 khi đang bị khiêu khích. Sát thương quái gây ra không giảm.

**Sửa:** bỏ hai chỉ số đó, dùng `DamageDealtPct: -X` trên quái với số ở `R1`. Phần ép quái đánh người dùng đã chạy đúng, kể cả khi quái nhanh hơn. **Test:** quái bị khiêu khích gây ít sát thương hơn; sát thương nó nhận không đổi.

### `R5`: ba lỗi trạng thái nhỏ hơn

1. **Đổi người được *Hộ Vệ* không có tác dụng.** `StatusEffect.refresh` không chép `GuardTargetID` (và cả `TickCap`). Lượt 1 đỡ cho A, lượt 2 đỡ cho B: B vẫn ăn đủ 3304, người đỡ mất 0. Hiệu ứng cũ còn sống sang lượt sau nên lần nào đổi người cũng gặp.
2. ***Ôm Bom* không nổ khi chết vì độc hoặc chảy máu.** `triggerDeathBomb` chỉ được gọi ở vòng đánh chính của `buildDamageActions`. Kết quả chạy: chết vì đòn đánh, quái mất 400000; chết vì độc, quái mất 0. Gọi thêm ở `beginActorTurn`, và ở các đường chết do phản kích, liên kích, phản đòn. Vẫn chỉ nổ một lần mỗi trận.
3. ***Phục Thù Đẫm Máu* cộng dư một bậc.** `StackCount` khởi đầu bằng 1 rồi tăng tiếp ở đầu lượt sau, nên đòn đầu tiên đã hưởng 2 bậc (+54% thay vì +27% ở cấp 10) và kết thúc ở 4 bậc trong 3 lượt. Đo được ×1.63, ×1.93, ×2.19 so với đòn thường. Dùng lại kỹ năng khi còn hiệu ứng cũng cộng thêm bậc. Sửa để ba đòn là +27, +54, +81%, và giới hạn số bậc bằng số lượt.

---

## Trả lời 4 điểm được yêu cầu

**1. `C2`.** Đạt: trần sát thương độc, phản đòn có trần, khiên hồi HP, khiên chuyển sát thương thành HP, choáng khi phản kích, giảm miễn thương âm, `commandSpeedFactor`, khiêu khích chỉ lên quái, `encounter.go` chép `Spirit` và `Agility`. *Sinh Mệnh Chúc Phúc* có tác dụng qua cách quy đổi sát thương có sẵn (3142 còn 2716 ở +30%). Hiệu ứng 1 lượt (*Tiếng Ca*, *Táng Thần*) chặn đúng một lượt.

**Hằng số đề xuất:** thực tế có **9**, không phải 10. `ClassSkillTauntReduceDamagePct = 4.0` không được dùng ở đâu và DB đã có số theo cấp, nên xóa. Chín số còn lại hợp lý.

**2. `C3`.** `Q4` đúng: *Hậu Phát Chế Nhân* tính theo HP **trước khi trừ chi phí**. Không gắn profile cho `Trúng Độc!` (50701–50710) và `Cường Dũ!` (30801–30810) là hợp lý: tốn 0 MP, không có buff, và hiệu ứng đã nằm trong *Thối Độc Chi Đinh!* và *Quang Minh Hộ Thân!*.

**3. `N3`.** Test dùng đúng 15 nhóm thật. Test phủ phụ lục đạt, 0 ID bị thiếu. Bỏ `10301` là đúng vì *Xung Kích!* đã được làm ở `C3`.

**4. Kết luận:** NEED REVISION. Sửa `R1`–`R5`, review lại đạt rồi mới chạy Đợt 3.

## Ghi chú, không chặn

- `N9`: test phủ phụ lục đọc `.handoff/FIX62_SKILL_IDS.md`, là file chưa đưa vào git. Trên bản clone sạch, test tự bỏ qua. Nên chép danh sách vào `testdata/`.
- `N10`: test `N3` chỉ kiểm tra không có profile, và chỉ ở ID đầu và cuối mỗi nhóm; chưa so kết quả với cùng hạt giống ngẫu nhiên như kế hoạch.
- `N11`: *Tiếng Ca Mỹ Nhân Ngư* theo DB khống chế chắc chắn lượt đầu rồi 45…72% các lượt sau. Kế hoạch đã rút gọn thành 1 lượt với tỷ lệ 45…72%, code làm đúng kế hoạch.
- `N12`: `ResiDefyBonus` và `ResiCritBonus` cộng thẳng vào trường phần trăm. Nếu nhân vật chỉ có trường số nguyên, phần gốc bị thay chứ không được cộng. Nên dùng `resolvePctStat` như các chỉ số khác.
- Chưa thử trên client: hình ảnh và biểu tượng của các kỹ năng mới.

---

# Đợt 1 (A, B, C1), đã PASS

## Kết luận Đợt 1: **PASS** (sau commit `6e64ae10`, 25/12/2026)

Được chạy Đợt 2 (`C2`, `C3`) khi người dùng giao. Đợt 3 vẫn chờ. `git push` chỉ khi người dùng yêu cầu. Từ "Lần 1" trở xuống là kết quả trước khi sửa, giữ làm lịch sử.

### Lần 2: diff `e56562e0..6e64ae10`

| Mục | Kết quả | Bằng chứng |
|---|---|---|
| `R1` interface | **PASS** | `SpendVigor` nằm trong `character.Repository`; không còn `VigorSpender` và nhánh `repo.Update`. Lớp nào thiếu hàm sẽ không biên dịch được |
| `R1` cache | **PASS** | Gọi `delegate` trước, ghi `Vigor`/`MaxVigor` dưới khóa kể cả khi `ok = false`; lỗi DB thì không đụng cache. Không đổi `CurrentSP` |
| `R1` qua nửa đêm | **PASS** | Cả hai chỗ trồng cây gọi `SpendVigor(ctx, id, 0)` trước khi kiểm tra. Câu cá gọi thẳng hàm trừ nên vốn đã đúng |
| `N1` | **PASS** | Thư và giao dịch đều dùng `BuildClientItemDTO`, đã nối ở `main.go`. Hàm mới trong giao dịch có khóa `s.mu`, nhưng `ConfirmTrade` đã nhả khóa trước đó nên không treo |
| `N6` | **PASS** | *Khẩn Cấp Bao Trát* thường: 23…50% |

**Tôi tự chạy lại:** `go test ./...` 152 package đạt, `go vet ./...` sạch, `-race` trên các package liên quan đạt, hai test bắt buộc đạt. Container `mcgame-server` được tạo sau commit và đang chạy.

**Chưa kiểm chứng:** chưa có lần trồng cây hoặc câu cá thật nào qua client. Gemini chỉ gọi hàm DB trực tiếp rồi rollback; lúc review, cả hai nhân vật vẫn 100/100 sức lực. Người dùng thử theo mục cuối file.

**Ghi chú, không chặn:**
- `N7`: test của `N1` cho thư chỉ gọi `BuildClientItemDTO`, không chạy `TakeMail`, nên không canh được chỗ vừa sửa. Bổ sung khi có dịp.
- `N8`: `UpdateCharacterVigor` không đánh dấu cần lưu. Nếu server sập, bản lưu Redis (tối đa 2 giờ) có thể khiến client hiện số sức lực cũ sau khi đăng nhập. DB vẫn đúng và lần tiêu kế tiếp tự sửa.
- Mang sang Đợt 2: `N3` (thay ID giả trong test bảo vệ bằng ID nhóm "không được đổi"). `N2` (`maxVigor` gửi cứng 110) vẫn còn, sửa kèm lúc nào cũng được.

---

# Lần 1: `8777d425..e56562e0`

**Phạm vi:** `8777d425..e56562e0` (4 commit cục bộ). **Ngày:** 25/12/2026.

## Kết luận lần 1: **NEED REVISION**, một lỗi chặn (`R1`, sức lực)

| Phần | Kết quả |
|---|---|
| A: Thần Khí | **PASS**, có ghi chú `N1` |
| B: SP | **PASS** |
| B: sức lực (câu cá, trồng cây) | **FAIL**: `R1` |
| C1: kỹ năng | **PASS** |

Chưa chạy Đợt 2. Sửa `R1`, review lại đạt thì mới chạy tiếp.

## `R1` (chặn): `player.spend_vigor` không bao giờ được gọi khi chạy thật

**Nguyên nhân**
- `internal/application/character/service.go:171` chỉ gọi hàm DB nếu `s.repo` thỏa interface `character.VigorSpender`.
- `cmd/gameserver/main.go:281` truyền vào `CachedCharacterRepository`, và lớp bọc này **không có** `SpendVigor`.
- Service vì vậy luôn rơi vào nhánh dự phòng: trừ `char.Vigor` rồi gọi `repo.Update`. `update_character_full` không ghi cột `vigor`, nên số đã trừ chỉ nằm trong cache.

**Bằng chứng:** test tạm (overlay, không sửa repo) dựng service trên `CachedCharacterRepository` thật, tiêu sức lực 5 lần:

```
implements=false  db spend_vigor calls=0  generic update calls=5
```

**Hậu quả**
- Nhân vật được nạp lại từ DB (ví dụ đăng nhập lại sau khi cache bị dọn) thì sức lực trở về số cũ, nên giới hạn mỗi ngày không có tác dụng.
- Người chơi online qua nửa đêm không được đầy lại.

**Vì sao test không bắt được:** test Go dùng repo giả không có cache; phần DB được thử riêng bằng SQL. Không test nào đi qua cả hai.

**Phải sửa**
1. Đưa `SpendVigor` vào interface `character.Repository`, bỏ `VigorSpender` và bỏ nhánh dự phòng. Thiếu ở lớp nào thì trình biên dịch báo ngay. Repo giả trong test phải bổ sung hàm này.
2. `CachedCharacterRepository.SpendVigor`: gọi `delegate`, rồi ghi `vigor` và `max_vigor` trả về vào nhân vật trong cache (dưới khóa của `PlayerData`, như `UpdateCharacterStats`), kể cả khi `ok = false`.
3. `farm.go:122` và `farm.go:282` đang kiểm tra trước bằng `char.Vigor` trong cache. Qua ngày mới, số này vẫn là số hôm qua nên sẽ từ chối nhầm. Thay bằng `SpendVigor(ctx, id, 0)`: hàm DB đã hỗ trợ `cost <= 0`, trả số hiện tại và làm mới ngày.
4. Không cần sửa migration.

**Test bắt buộc**
- Service trên `CachedCharacterRepository` có nhân vật trong cache: hàm của `delegate` được gọi đúng 1 lần, cache mang số mới, `CurrentSP` không đổi.
- Cache còn 5 điểm của hôm qua, `delegate` trả 100: trồng cây được chấp nhận.
- Kiểm tra trên server thật: trồng cây hoặc câu cá một lần, rồi đọc `player.character_resources.vigor` thấy đã giảm. Nêu số trước và sau trong báo cáo.

## Đã xác nhận

### A: Thần Khí
- `ToDTO` để cột `ColorCode > 0` quyết định; thăng cấp ghi đủ `properties.colorCode`.
- `kind = 8` bỏ `preNameType`, `holeNum = 0`, giữ `t1..t10`, ở cả đường DTO và record.
- `GetHoleNum` và 3 hàm đục/khảm trong service từ chối Thần Khí. Đăng nhập và cả hai chỗ trong `gamedata/config.go` dùng `BuildClientItemDTO`.
- Các nơi ghép tên đã dùng helper theo `kind`.

### B: SP
- Không còn `SavedSP`, `HasSavedSP`, `PersistedSP`. SP 0 vẫn là 0. Hết trận, mất kết nối và PvP đều lưu và gửi `CurrentSP` đã kẹp trong khoảng.
- NPC trị liệu hồi đầy SP và gửi `currentSp`. Đủ 5 thuốc đúng số. Đã bỏ dự phòng `i1/i2`; thuốc không có hiệu ứng thì không bị trừ.
- Hàm DB tự nó đúng, tôi thử trong transaction rồi rollback: 100 → 75; ngày cũ còn 5 → 75. Quyền và chữ ký của `query_characters_full` không đổi.
- 3 test `FIX_61(R1)` đổi kỳ vọng từ 150 sang SP thật là đúng với yêu cầu mới.

### C1: kỹ năng
- Profile chỉ chạy khi người dùng là nhân vật. Bảng có đúng 16 kỹ năng, 133 ID, không thừa, không thiếu.
- Đối chiếu số theo từng cấp của *Tịnh Hóa*, *Nguyên Quang*, *Nguyên Tố*, *Khinh Nhu*, *Phục Sinh*, *Kích Tâm*, *Khẩn Cấp Bao Trát!* và các buff đi kèm với DB: khớp. *Khẩn Cấp Bao Trát* thường không có số trong mô tả; code dùng 20…47%, thấp hơn bản `!` một bậc (xem `N6`).
- Chạy engine bằng dữ liệu DB thật, 25 lượt:

| Kỹ năng | Kết quả |
|---|---|
| *Khinh Nhu Chi Âm* cấp 10 | Mục tiêu 9000 → 6412 MP, HP không đổi. Người dùng chỉ mất 2900 MP phí, không được cộng |
| *Phục Sinh Thuật* cấp 10 | Đồng đội hoặc pet sống lại với 80% HP. Không ai chết thì đánh thường, không mất MP |
| *Kích Tâm Thuật* cấp 10 | Pet sống lại với 55% HP |
| *Tấn Tiệp Thủ Hộ* | Pet mất 30% HP, nhận buff 3 lượt |
| *Nộ Lôi Chiến* 60601 | Đồng đội nhận buff, không còn phản loạn |
| *Xung Kích*, *Hậu Phát Chế Nhân* cấp 10 | Trừ 19% và 14% HP tối đa |
| *Hộ Vệ!*, *Phục Thù*, *Nhất Kích* | Không còn nhắm vào địch |

- Kỹ năng ngoài phạm vi: phần lớn 15 ID trong test của Gemini **không phải** nhóm "đúng, không được đổi" của kế hoạch. Tôi kiểm lại 15 kỹ năng thuộc nhóm đó bằng dữ liệu thật (gồm cả 4 kỹ năng để nguyên): không cái nào bị gắn profile.
- Loại 13/14/15 cũng đổi mục tiêu cho kỹ năng của quái. Các dòng này là buff hoặc hồi máu cho phe mình nên đổi là đúng. Riêng 6525 và 6527 có loại lạ, nhưng không quái nào trong bảng quái dùng.

### Kiểm chứng tổng thể
- `go test ./...`: 152 package đạt. `go vet ./...` sạch. `-race` trên 6 package chính đạt.
- Không push; working tree chỉ còn các file chưa theo dõi có từ trước.

## Ghi chú, không chặn

- **`N1` (nên sửa cùng `R1`):** `handlers/mail/handler.go:280` gửi trang bị vừa nhận bằng `ToDTO` thô, nên Thần Khí nhận qua thư này vẫn mang tiền tố. Dùng `BuildClientItemDTO` (handler này chưa có `itemService`, cần nối thêm). `application/trade/service.go:946, 957` cũng vậy. Kế hoạch của tôi đã bỏ sót hai chỗ này.
- **`N2`:** `rtmp/utils/exp_helper.go:50` và `activity/offline_exp.go:141` gửi cứng `maxVigor = 110`, trong khi DB là 100. Có từ trước; nay sức lực đã tách riêng nên sẽ thấy lệch. Nên gửi `char.MaxVigor`.
- **`N3`:** test bảo vệ của C1 nên thay các ID giả bằng ID của nhóm "không được đổi". Làm ở Đợt 2, vì Đợt 2 dễ chạm nhóm này nhất.
- **`N4`:** migration có dạng viết tay, trong khi quy định là lấy bằng `supabase db diff`; báo cáo không nói đã lấy bằng cách nào. Nội dung chạy lại nhiều lần vẫn an toàn nên không cần làm lại.
- **`N6`:** kế hoạch ghi *Khẩn Cấp Bao Trát* thường dùng "cùng % hồi" với bản `!` (23…50%), nhưng code dùng 20…47%. Sửa về 23…50% cùng lúc với `R1`.
- **`N5`:** profile *Nguyên Tố Tịnh Hóa* là của Xạ Thủ nhưng nằm trong `class_skill_profile_priest.go`. Chỉ là vị trí.

## Chờ người dùng thử trong game (sau khi sửa `R1`)

1. Rê chuột vào Thần Khí +13: tên cam, không có "Trác Việt", không có dòng `undefined`.
2. Dùng kỹ năng Thần Khí, hết trận: SP giữ số còn lại, trận sau bắt đầu từ số đó. Gặp NPC trị liệu thì SP đầy.
3. *Khinh Nhu Chi Âm*: mục tiêu mất MP, không mất HP.
4. Trồng cây hoặc câu cá: sức lực giảm, SP không đổi; đăng nhập lại sức lực vẫn là số đã giảm.
