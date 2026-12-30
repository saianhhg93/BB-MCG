# TASK `FIX_62`: tooltip Thần Khí, SP còn dư sau trận, kỹ năng 6 nghề

**Trạng thái:** ĐÃ DUYỆT ngày 25/12/2026, cả Q1–Q6. **Hiện chỉ được chạy Đợt 1 (A, B, C1).** Đợt 2 và 3 chờ Đợt 1 được review PASS và người dùng cho chạy tiếp.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 25/12/2026, nền là commit `8777d425`.
**Phụ lục:** `.handoff/FIX62_SKILL_IDS.md` (ID từng cấp). **Báo cáo:** `.handoff/RESULT_FIX62.md`.

## 1. Các phần và thứ tự làm

Mỗi phần có test riêng và commit cục bộ riêng để rollback độc lập. Hết mỗi đợt thì **dừng chờ review**.

| Đợt | Phần | Nội dung | Đổi cân bằng |
|---|---|---|---|
| 1 | **A** | Tên, màu, tiền tố, lỗ ngọc của Thần Khí | Không |
| 1 | **B** | SP còn dư sau trận; tách SP khỏi sức lực; thuốc SP | Có |
| 1 | **C1** | *Khinh Nhu Chi Âm* và các kỹ năng đang chạy **ngược hoặc hại phe mình** | Có |
| 2 | **C2** | Buff, debuff, khiên, phản đòn theo đúng số trong DB | Có, lớn |
| 2 | **C3** | Sát thương có điều kiện, hút máu, hồi HP khi hạ gục, hệ số trị liệu | Có |
| 3 | **C4** | Chuỗi nguyên tố của Xạ Thủ | Có |

## 2. Quyết định của người dùng (đã chốt 25/12/2026)

| # | Vấn đề | Đã chốt |
|---|---|---|
| **Q1** | SP không còn tự đầy, mà ngoài trận **hiện không có cách nào hồi SP**. Mỗi lần dùng kỹ năng Thần Khí tốn 50–110 trên 150, nên chỉ 1–3 lần dùng là hết hẳn | NPC trị liệu hồi đầy SP cùng HP/MP, và 5 loại thuốc SP dùng được trong trận. Không tự hồi theo thời gian |
| **Q2** | Câu cá và trồng cây đang trừ nhầm vào SP | Trừ đúng **sức lực**, đầy lại mỗi ngày như client ghi. Cần thêm 1 cột và 1 hàm DB |
| **Q3** | *Khinh Nhu Chi Âm*: người dùng có nhận lại MP không? Mô tả chỉ nói "lấy đi" | Không nhận, chỉ trừ MP mục tiêu |
| **Q4** | *Hậu Phát Chế Nhân*: "gây sát thương 25%–95% HP" là HP của ai? | HP hiện tại của **người dùng**. Tính theo HP mục tiêu thì cấp 10 gần như hạ gục ngay trong PvP |
| **Q5** | Chuỗi nguyên tố Xạ Thủ: mô tả **không có con số nào** | 50% kích hoạt; lượt sau dùng đúng hệ thì +30% sát thương và +20 bạo kích. Đây là số tự đặt |
| **Q6** | Kỹ năng **bị động** của nghề (*Dịch Cân Kinh*, *Cường Thể*…) dường như chưa cộng chỉ số | Tách thành `FIX_63`, **không làm trong task này** |

## 3. Phần A: Thần Khí

### Nguyên nhân (đã tái hiện bằng đúng dữ liệu của món id 296)

Client nạp vật phẩm qua `getGameData`: `it.ToDTO()` (`handlers/gamedata/config.go:198`) → `applyInstanceAliases` → `ApplyEquipmentDisplayContract`.

| Trường | `getGameData` gửi | Đúng phải là | Client hiện |
|---|---|---|---|
| `color` | 0 | 4 | Tên trắng |
| `preNameType` | 5 | không có | `Trác Việt` |
| `holeNum` | 4 | 0 | Đọc `t1..t4` như ngọc |

1. **Màu:** thăng cấp ghi cột `color_code = 5` và `properties.color = 4`, nhưng bỏ sót `properties.colorCode` (vẫn là 1). `ToDTO` để `properties` đè lên cột, nên hợp đồng hiển thị tính lại màu từ số 1. Món thử do Claude cấp mang sẵn `colorCode = 1`; công cụ gửi đồ của admin cũng ghi trường này, nên đồ cấp từ admin gặp cùng lỗi.
2. **Tiền tố:** `internal/domain/item/item.go:241` gán `preNameType` cho mọi trang bị; nhánh Thần Khí chỉ bỏ qua bước gán lại, không xóa giá trị đã có.
3. **Lỗ ngọc:** Thần Khí lưu **ID kỹ năng** trong `t1..t4`, còn `GetDrilledHoleCount` và `countDrilledHolesInRecord` đếm chúng là lỗ. Client tra `4777` trong bảng vật phẩm, trúng *Thánh Thú Hủy Diệt - Cương* (`prop_type 272`, `propl_num 3`), nên in `undefined: 3`.

### Việc phải làm

- `ToDTO`: với trang bị có cột `ColorCode > 0`, cột quyết định `colorCode`, không để `properties` đè. Test cánh và trang bị thường phải giữ nguyên kết quả.
- `magicweapon/upgrade.go`: ghi đồng thời cột, `properties.color` và `properties.colorCode`.
- `display_contract.go`, **cả hai** đường DTO và record, khi `kind = 8`: xóa `preNameType`, đặt `holeNum = 0`, **giữ nguyên** `t1..t10` vì client cần để hiện kỹ năng.
- `login_payload.go:41` và `gamedata/config.go:198, 282`: dùng `BuildClientItemDTO` thay cho `ToDTO` thô.
- `GetHoleNum` trả `holeNum 0, flag false` cho Thần Khí. Các hàm đục/khảm trong `application/item/hole.go` từ chối `kind = 8` (RPC đã chặn, lớp service thì chưa).
- Bỏ tiền tố khỏi tên Thần Khí ở nơi dựng tên bằng chữ: `chatfmt/color_resolver.go:152`, `combat/reward_callbacks.go:112`, `item/notice.go`, `shop/service.go:303, 464, 964`, `shop/vip_buy.go:70`, `quest/service.go:1319`, `adminhttp/send_item.go:732`. Dùng chung một helper nhận template.
- Không sửa dữ liệu món 296: sửa code xong là hiện đúng. H5 nhận cùng payload nên không sửa client.

**Test:** dữ liệu món 296 qua cả 3 đường (đăng nhập, `getGameData`, `BuildClientItemDTO`) đều ra `color 4`, không `preNameType`, `holeNum 0`, `t1..t4` nguyên; thăng cấp 12→13 rồi tải lại vẫn cam; trang bị thường màu 5 vẫn có `Trác Việt` và đếm đúng lỗ.

## 4. Phần B: SP

### Hiện trạng

- `copyCharStatsToParticipant` (`combat/encounter.go`) cho SP đầy lúc vào trận và giữ số cũ trong `SavedSP`; `PersistedSP()` trả lại số cũ khi hết trận.
- Trong client, **SP (`currentSp`) và sức lực (`vigor`) là hai chỉ số khác nhau**. DB cũng có riêng `player.character_resources.vigor`. Nhưng `npc/farm.go:463-490` và `npc/gathering.go:251-266` trừ `CurrentSP` rồi gửi lên dưới tên `vigor`. Cột `vigor` chưa có hàm nào ghi.
- Thuốc SP trong trận sai: *Kỳ Tích Thủy* (2427) không có công thức nên rơi vào nhánh dự phòng `battle_item.go:92`, lấy `i1`, `i2` (**ID nguyên liệu chế tạo**) làm lượng hồi: 2494 HP và 2492 MP, không hồi SP.

### Luồng mới

| Thời điểm | SP |
|---|---|
| Vào trận | Lấy SP đã lưu, cắt theo tối đa. **0 vẫn là 0**, không được tự đổi thành đầy |
| Trong trận | Trừ khi dùng, bị *Tiêu Lệ* rút, hồi nhờ *Nộ Mục* hoặc thuốc |
| Hết trận: thắng, thua, bỏ chạy, mất kết nối, PvP | Lưu và gửi đúng SP còn lại |
| Đăng nhập lại | Đúng số đã lưu |

- Bỏ `SavedSP`, `HasSavedSP`, `PersistedSP()`. `EndBattle`, nhánh mất kết nối (`combat/service.go:~387`), `sendBattleEndCallbacks` và `SendBattleEndCharacterSP` đều dùng `CurrentSP`.
- Giữ lệnh đẩy SP ở cả 6 nơi gửi `onBattleStart`: Flash kiểm tra `player.currentSp` trước khi cho dùng kỹ năng.
- **Q1:** `npc_func_other.go:155` hồi đầy SP và gửi thêm `currentSp`. `ItemHandler` trả thêm lượng SP: 2427 = 15, 2430 = 20, 2431 = 25, 2568 = 35, 2569 = 50; phát lại bằng `rSp`. Bỏ nhánh dự phòng `i1/i2`; liệt kê trong báo cáo các thuốc đang sống nhờ nhánh đó, chưa có số thì **không tiêu hao thuốc**.
- **Q2:** thêm cột ngày làm mới và hàm `player.spend_vigor` (trừ nguyên tử, sang ngày mới thì đầy lại). Câu cá, trồng cây gọi hàm này và gửi `vigor` thật. Migration lấy bằng `supabase db diff`, không viết tay.

**Test:** 150 → dùng 50 → hết trận 100 → trận sau bắt đầu 100, cho cả PvE và PvP hai người; bỏ chạy, thua, mất kết nối; SP 0 vẫn là 0; đủ 5 thuốc; câu cá không đổi SP, dùng kỹ năng không đổi sức lực. Viết lại các test `FIX_61` đang khẳng định quy tắc cũ (`service_test.go`, `battle_sp_fix61_test.go`, `artifact_skill_fix61_test.go`) và ghi rõ là do đổi yêu cầu.

## 5. Phần C: kết quả kiểm toán kỹ năng

**Cách làm:** nạp kỹ năng và buff thật từ DB vào đúng bộ đọc của server, so với mô tả; rồi chạy thử 13 lượt qua engine. Tổng **116 kỹ năng** (73 cơ bản và bí kỹ, 43 nâng cao hoặc phụ trợ):

| Kết quả | Số |
|---|---|
| Đúng | 11 |
| Đúng sát thương, thiếu chuỗi nguyên tố | 20 |
| Đúng sát thương, chỉ thiếu phần "tạm gia tăng" mà mô tả không ghi số | 4 |
| **Sai hoặc thiếu hiệu ứng** | **81** |

**11 kỹ năng đúng, không được làm đổi:** *Quang Trừng Giới, Thần Thánh Phẫn Nộ, Bài Sơn Đảo Hải, Thiên Ma Giải Thể, Mê Mị Chi Âm, Trọng Kim Chi Hồn, Thôi Miên Khúc, Thần Ân Khôi Phục, Mê Mị Chi Âm!, Trọng Kim Chi Hồn!, Hoành Tảo Thiên Quân!*.
**4 kỹ năng để nguyên:** *Quang Trừng Giới!, Thần Thánh Phẫn Nộ!, Bài Sơn Đảo Hải!, Phấn Lực Đầu Cầu!*.

### Nguyên nhân gốc (`combat/skill_adapter.go`, `domain/combat/turn_executor.go`)

1. **Hiệu ứng đoán theo chữ.** Buff chỉ có biểu tượng, không đổi chỉ số. Cả nhóm phòng thủ (`StatusDefence`) không có tác dụng nào trong engine.
2. **Loại 7 (giải trừ) không được cài đặt**, và rơi vào đoán chữ.
3. **Hồi sinh chỉ tìm người còn sống**; không thấy ai thì tự hồi máu cho người dùng.
4. **Loại mục tiêu 13, 14, 15 không được nhận**, mặc định thành địch.
5. **Chi phí:** `int(tpl.UseMP)` biến 0.05–0.29 thành 0; `use_hp` bị bỏ qua.
6. **Hệ số:** kẹp trong 25%–500%; không nhận cụm "lực trị liệu"; mô tả dùng ký tự `\r` nên cụm "sát thương" bị ngắt dòng là đọc trượt.
7. Buff nhiều mục tiêu chỉ gieo xác suất **một lần cho tất cả**.

### Quy tắc cài đặt

- Dùng **bảng viết tay theo ID** như `FIX_61`, không thêm từ khóa hay regex. Đặt bảng ở `internal/application/combat/class_skill_profile_*.go`, tách theo nghề. Số theo cấp chép từ mô tả trong DB.
- Tái dùng `BuffSpec`, `removeWhere`, `stateAction`, `resourceCost` và khối của pet/Thần Khí. Buff có cột `prop1..6` thì lấy số từ cột đó.
- **Chỉ áp dụng khi người dùng là nhân vật.** Quái, pet, Thần Khí giữ nguyên đường cũ; phải có test chứng minh.
- Mỗi mục tiêu gieo xác suất riêng, trừ kháng debuff. Phát lại đúng thứ tự của `FIX_61`: không có hành động 11500, kết thúc bằng idle/turnBack/die.
- Không đổi `data_tbl_skill`, `data_tbl_buff`.

### C1: chạy ngược hoặc hại phe mình

| Kỹ năng | Đang xảy ra | Phải là |
|---|---|---|
| **Khinh Nhu Chi Âm** | Gây sát thương (mất 367 HP khi thử), MP mục tiêu không đổi, không tốn MP | Trừ MP, bảng bên dưới |
| **Thần Thánh Tịnh Hóa**, **Thần Thánh Tịnh Hóa!** | **Gây trúng độc cho đồng đội** vì mô tả có chữ "trúng độc" | Theo `buff_rate` (bản `!`: 50%) giải toàn bộ trạng thái xấu. Bản `!` thêm kháng debuff (buff 30301–30310) |
| **Nguyên Quang Dũng Động** | Không giải gì | Giải 1/2/3 trạng thái theo tỷ lệ từng cấp |
| **Nguyên Tố Tịnh Hóa** | Không giải gì | Mỗi lượt 20%–55% giải 1 debuff (`CleansePerTurn`) |
| **Phục Sinh Thuật**, **Phục Sinh Thuật!** | Người chết vẫn 0 HP, **người dùng tự hồi máu** | Hồi sinh đồng đội hoặc pet với 10%–80% HP. Bản `!` thêm giảm sát thương 30% (30401) |
| **Kích Tâm Thuật**, **Kích Tâm Thuật!** | Như trên, pet không sống lại | Hồi sinh pet với 10%–55% HP. Bản `!` thêm 50201 |
| **Khẩn Cấp Bao Trát**, **Khẩn Cấp Bao Trát!** | Hồi theo công ma pháp người dùng | Bản `!`: 23%–50% HP tối đa của pet, 55%–100% giải 1 debuff. Bản thường không ghi số: dùng cùng % hồi, không giải |
| **Nộ Lôi Chiến** (60601) | Đặt trạng thái **phản loạn lên đồng đội** | Công vật lý +15%, xuyên +5, bạo kích +10 |
| **Tấn Tiệp Thủ Hộ** (3426), **Tấn Tiệp Thủ Hộ!** (50601) | **Đánh pet của mình** | Pet mất 30% HP, nhận buff 839 / 50401 |
| **Hộ Vệ!**, **Phục Thù Đẫm Máu**, **Nhất Kích Phản Chiến** | Nhắm vào địch | 13 = 1 đồng đội; 14 và 15 = bản thân. Xác nhận lại khi thử vì hằng số client chỉ có tới 12 |
| **Xung Kích**, **Hậu Phát Chế Nhân** | Không tốn HP | Trừ 10%–19% và 5%–14% HP; không đủ thì đánh thường |

**Khinh Nhu Chi Âm:** lượng trừ là số ngẫu nhiên giữa `X% MP hiện tại của mục tiêu` và `Y% MP hiện tại của người dùng` (tính trước khi trả phí), nhưng mục tiêu luôn còn ít nhất `Z%` MP đang có. Không gây sát thương, phát lại bằng `hMp`. Phí là phần của **MP tối đa**.

| Cấp | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|---|---|---|---|---|---|---|---|---|---|---|
| ID | 2012 | 2013 | 2014 | 2015 | 2016 | 2017 | 2018 | 2019 | 2020 | 2021 |
| X (%) | 5 | 6 | 7 | 9 | 11 | 14 | 17 | 21 | 25 | 29 |
| Y (%) | 3 | 3 | 4 | 5 | 6 | 7 | 9 | 11 | 13 | 15 |
| Z (%) | 7 | 8 | 9 | 10 | 11 | 12 | 13 | 14 | 15 | 16 |
| Phí MP (%) | 5 | 6 | 7 | 9 | 11 | 14 | 17 | 21 | 25 | 29 |

### C2: buff, debuff, khiên

Trừ khi ghi khác, hiện tại chỉ hiện biểu tượng hoặc không có gì. Số trong bảng là cấp thấp nhất đến cao nhất.

| Nghề | Kỹ năng | Phải là |
|---|---|---|
| 1 | *Phòng Ngự* | Thủ vật lý +60…330%, thủ ma pháp +30…165%, né −10…−55 |
| 1 | *Phòng Ngự!* | Giảm sát thương +5…50%, tốc độ −5…−50%, né về 0, phản kích +10…19; phản kích có thể gây Thất Hồn 1 lượt |
| 1 | *Hộ Vệ* | Đỡ đòn vật lý thay đồng đội; thủ/phản kích theo từng cấp |
| 1 | *Hộ Vệ!* | Như trên, giảm sát thương vật lý 2…20%, cấp 10 thêm phản kích 50% |
| 1 | *Kinh Nhận Bích Lũy*, *Áo Nghĩa* | Phản đòn vật lý: trần 3 lần MP tối đa / 1500 / 2500 điểm |
| 1 | *Khiêu Khích* | Quái phải đánh người dùng 1 lượt (state 130), giảm sát thương 4…18%. Không tác dụng lên người |
| 1 | *Ôm Bom Cùng Chết* | Khi chết gây sát thương 4…40% HP, một lần mỗi trận |
| 2 | *Lạc Kích* | Thêm Lưu Huyết: mỗi lượt mất 60…420% điểm tinh thần người dùng (317–326) |
| 2 | *Tứ Diện Sở Ca* | Thủ ma pháp −15…−92%. Cấp 1 (`2652`) đang gây 100% thay vì 35% |
| 2 | *Tứ Diện Sở Ca!* | Khả năng giảm sát thương −4…−40% |
| 2 | *Thôi Miên Khúc!* | Hôn mê, bị đánh thì tỉnh (**hiện không có tác dụng nào**) |
| 2 | *Điệp Khúc Miên Hoa* / bản `!` | Công vật lý −15…−92% / mọi công −35…−80% |
| 2 | *Thích Đạp Chi Âm* / bản `!` | Né, tốc độ, hai loại thủ −10…−53 / kháng debuff −3…−30 |
| 2 | *Tiết Tấu Chưởng Khống* | Mọi công +10…58%, mọi thủ +5…29% |
| 2 | *Tà Năng Kết Giới*, *Áo Nghĩa* | Mọi thủ +30%, +50% |
| 2 | *Lạc Phù Kết Giới* | Giảm sát thương ma pháp 6…20% |
| 2 | *Tiếng Ca Mỹ Nhân Ngư* | Khống chế 1 lượt, tỷ lệ 45…72% |
| 3 | *Hộ Thân Pháp* | Khiên 2–3 lần đòn vật lý, mỗi lần hồi HP bằng 14…23% MP Danh Y |
| 3 | *Cuồng Bạo Chi Hồn* | Mọi công +10…100%, mọi thủ −15…−60%; phần cộng riêng cho người dùng theo số thành viên còn sống |
| 3 | *Thiên Bích Chúc Phúc*, *Áo Nghĩa* | Hấp thu đòn vật lý thành HP, trần 19 / 30 / 50% MP người dùng (số của buff) |
| 3 | *Sinh Mệnh Chúc Phúc* | HP tối đa +4…30% |
| 4 | *Linh Năng Minh Mẫn*, *Áo Nghĩa* | Công ma pháp +30%, +50%; bạo kích +7, +10 |
| 4 | *Ly Tử Ngoại Xác* | Miễn tử +1…5% |
| 5 | *Thối Độc Chi Đinh* / bản `!` | Độc mất 1…10% / 2…20% HP mỗi lượt, **trần 1…10 lần công vật lý**. Hiện là 5% HP, không có trần, kể cả boss |
| 5 | *Phá Giáp Kích*, *Phá Giáp Kích!* | Mọi thủ −10…−61%, giảm sát thương −1…−10% (141–150) |
| 5 | *Tấn Tiệp Thủ Hộ* (3434, 3435), *Áo Nghĩa* | Tốc độ +30%, +50%; né +7, +10 |
| 5 | *Phục Thù Đẫm Máu* | Mỗi lượt cộng dồn 5…27% sát thương |
| 5 | *Nhất Kích Phản Chiến* | 36…90% tung ngẫu nhiên 1 kỹ năng tấn công đã học |
| 5@ | *Trúng Độc!* (phụ trợ, `kind 3`) | Kiểm tra có tự dùng được không; nếu không thì để nguyên và ghi lại |
| 6 | *Ma Tính* | Công vật lý −4…−100%, công ma pháp +16…400% |
| 6 | *Nộ Lôi Chiến*, *Áo Nghĩa* | Công vật lý +15 / +30 / +50%, xuyên theo buff |
| 6 | *Linh Hồn Võ Thánh* | Kháng debuff +3…15 |

### C3: sát thương và trị liệu

| Kỹ năng | Thiếu |
|---|---|
| *Khai Sơn Chi Lực!*, *Phá Toái!*, *Thuẫn Kích!* | Hạ gục thì hồi 30% HP đã mất |
| *Khai Sơn Chi Lực*, *Phá Toái*, *Thuẫn Kích*, *Xung Kích*, *Hậu Phát Chế Nhân* | Hồi "một lượng HP", không ghi số: dùng cùng 30%. Riêng *Khai Sơn Chi Lực* còn tính cả khi mục tiêu né |
| *Phá Toái*, *Phá Toái!* | Chỉ có tác dụng khi mục tiêu đang thủ hoặc có debuff; càng nhiều debuff càng mạnh (đề xuất +10% mỗi debuff, tối đa +50%). Hiện **luôn** gây đủ sát thương |
| *Xung Kích*, *Xung Kích!* | 20…30% HP mục tiêu, trần 1.6 (bản `!`: 1.4…1.6) lần công vật lý. Hiện chỉ là 25% công |
| *Hậu Phát Chế Nhân* | Sát thương bằng 25…95% HP hiện tại của **người dùng**, tính trước khi trả phí HP (**Q4**) |
| *Âm Hưởng Cuồng Triều* | Tăng sát thương nếu mục tiêu Lưu Huyết (không ghi số, đề xuất +30%) |
| *Phấn Lực Đầu Cầu* | Cộng điểm nhanh nhẹn × 1…2 theo cấp |
| *Hoành Tảo Thiên Quân* | Tạm +30% tốc độ |
| *Ám Hồn*, *Ám Hồn!* | Bản thường: bỏ hết thủ của bản thân đến hết lượt sau. Bản `!`: giảm miễn sát thương (không ghi số, đề xuất −30) |
| *Huyết Mê Cuồng Sát*, bản `!` | Hút 10…58% sát thương thành HP |
| *Ngưng Khí Quyết* | Chính xác −10…−43, xuyên +5…29 cho đòn đó |
| *Táng Thần*, *Táng Thần!* | Sau đòn tự tê liệt 1 lượt. Bản `!`: HP càng thấp sát thương càng cao (đề xuất tối đa +50%) |
| *Hồng Liên Xung Trảm* | 0.3…0.8 lần, mỗi lượt cộng dồn 0.2…0.4. Hiện luôn 100% |
| *Thần Chi Mệnh* | Cấp 7–10 bị cắt còn 500% thay vì 520…700% |
| *Thần Chi Mệnh!*, *Quang Minh Hộ Thân!*, *Thần Ân Khôi Phục!* | Hệ số trị liệu bị đọc thành 100% ở **mọi cấp** (đúng: 200…700, 100…350, 160…295). Mục tiêu mất HP càng nhiều hồi càng nhiều (đề xuất tối đa +50%) |
| *Quang Minh Hộ Thân* | 55…230% lực trị liệu, thêm hồi mỗi lượt 60…180% (67–76; bản `!`: 30201–30210) |
| *Cường Dũ!* (phụ trợ, `kind 3`) | Hồi mỗi lượt 60…180%. Kiểm tra có tự dùng được không, như *Trúng Độc!* |

Mọi số ghi "đề xuất" là tự đặt vì DB không có; đặt thành hằng số có tên để dễ chỉnh, và liệt kê trong báo cáo.

### C4: Xạ Thủ (10 kỹ năng thường, 10 bản `!`)

*Phi Vũ, Cuồng Phong Đạn, Đại Địa Chi Nộ, Băng Trùy, Vẫn Thạch, Viêm Bạo, Tinh Hà Chấn Động, Hải Vương Hống, Vân Phong Biến Chuyển, Nộ Hỏa Xung Thiên*. Sát thương đã đúng. Thêm trạng thái "nguyên tố kế tiếp" trên người dùng: hệ của kỹ năng lấy từ cột `element`, các hệ được kích hoạt lấy từ mô tả từng cấp, số theo **Q5**. *Phi Vũ!* thêm tỷ lệ bắn lần hai bằng 1…10% sát thương.
Đã đối chiếu: cột `element` khớp hệ ghi trong mô tả ở cả 100 dòng bản thường (1 Quang, 2 Ám, 3 Phong, 4 Địa, 5 Thủy, 6 Hỏa). Bản `!` chưa đối chiếu: **dừng và báo lại** nếu có dòng lệch.

### Test phần C

- Test bảng: **mọi ID** trong phụ lục có hồ sơ, hoặc nằm trong danh sách để nguyên có ghi lý do. Thiếu một ID là trượt.
- Mỗi kỹ năng ở C1 có test riêng, chạy qua engine, gồm trường hợp trước đây sai (đồng đội không bị độc; người chết sống lại và người dùng không tự hồi).
- C2, C3: test theo nhóm ở cấp thấp nhất và cao nhất, kiểm tra chỉ số trong lúc có buff và **sau khi buff hết**.
- 15 kỹ năng để nguyên (11 đúng + 4) cho kết quả y như trước với cùng hạt ngẫu nhiên.
- Quái dùng chung ID kỹ năng không đổi hành vi.

## 6. Giới hạn

- Không sửa client Flash/H5, file `.as`, dữ liệu kỹ năng, kỹ năng Thần Khí của `FIX_61` (ngoài phần SP), pet, quái.
- Không đổi `quietMethods`. Không `git push`. `.go` không có comment trong dòng, file không quá 300–400 dòng.
- Cập nhật `docs/memory/{magic-weapon,battle-combat,farm-life-skill}.md` và `docs/CHANGELOG_FIXES.md`.
- Kiểm tra cuối mỗi đợt: `gofmt`, `make vet`, `make test`, race các package đã chạm, `make game up`.

## 7. Nghiệm thu trong game

1. Rê chuột vào *Trấn Hồn Nhạc Phổ*: tên cam, không `Trác Việt`, không dòng bảo thạch, vẫn đủ 4 kỹ năng. Thoát vào lại vẫn đúng, cả Flash và H5.
2. Dùng 1 kỹ năng Thần Khí rồi kết thúc trận: thanh SP giữ số dư; trận sau bắt đầu từ số đó.
3. Câu cá: SP không đổi, sức lực giảm.
4. *Khinh Nhu Chi Âm*: quái mất MP, không mất HP; MP của mình giảm 5% tối đa ở cấp 1.

## 8. Điểm chưa chắc

- Chưa thử trên client; phần client được kết luận từ mã đã dịch ngược của bản Flash 490 và gói H5 hiện tại.
- Mô tả tiếng Việt là bản dịch; chỗ tối nghĩa đã đưa vào **Q3**, **Q4**, **Q5**. Chưa có bản tiếng Trung để đối chiếu.
- Loại mục tiêu 13, 14, 15 suy ra từ mô tả kỹ năng, không có hằng số trong client.
