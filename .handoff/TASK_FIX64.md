# TASK `FIX_64`: kỹ năng bang hội

**Trạng thái:** **ĐÃ DUYỆT (Đợt 1: phần 0, A, B, C)** ngày 25/12/2026, người dùng chốt cả Q1–Q7. **Làm phần 0 trước, commit rồi dừng để người dùng thử trong game**; chạy được mới làm A, B, C. Xong Đợt 1 thì **dừng chờ review**. **Đợt 1 và Đợt 2 đều PASS ngày 26/12/2026 (xem `REVIEW_FIX64.md` mục 7), chờ người dùng test trong game.** Đợt 2 được chạy theo thứ tự: **mục 9.1 (commit riêng, dừng để người dùng test) → N10 góp nguyên liệu (commit riêng) → N5–N7 → Phần D → phần còn lại của E**. Nội dung N5–N10 ở `REVIEW_FIX64.md` mục 6.3; N8 và N9 để task riêng.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 25/12/2026, nền là commit `f2fc5f91`.
**Báo cáo:** `.handoff/RESULT_FIX64.md`.

## 1. Kết luận kiểm toán

Phạm vi: `data.data_tbl_skill` có `use_env = 4`. Có **13 họ × 10 cấp = 130 ID**, dùng chung cho cả 6 nghề.

Kỹ năng bang hội hỏng ở mọi khâu: bang không mở được, người chơi không học được, học rồi cũng không có tác dụng. **Đăng ký hai lệnh còn thiếu là chưa đủ**, vì khâu đầu tiên đang bị chặn bởi `G1`.

| # | Lỗi | Bằng chứng |
|---|---|---|
| **G1** | **Bang không có cách nào kiếm kinh nghiệm bang.** Học viện cần 1.008.000, mở một kỹ năng cấp 1 cần từ 192.000, mà bang mới có 0 | Toàn bộ code chỉ có chỗ trừ `Guild.Experience` (`service_guild_management.go:214`, `service_guild_skills.go:117`), không có chỗ cộng. Nhiệm Vụ Bang Hội (vòng lặp số 2) hứa cho EXP, cống hiến, EXP bang và tiền bang, nhưng cả 275 nhiệm vụ con đều có thưởng bằng 0 trong DB |
| **G2** | `addGuildSkill` và `improveGuildSkill` chưa đăng ký | Cả Flash (`SkillUseSlot.as`) và H5 đều gọi |
| **G3** | **Học lậu được** qua `skillLearnByClient` | `validateNormalSkillRequest` (`skill/service.go:401`) không xét `use_env`. Gửi ID kỹ năng bang là học được mà không cần bang, không cần bang mở, không tốn cống hiến, và nhảy thẳng lên cấp cao chỉ trả giá của cấp đó |
| **G4** | Nút Học không sáng nếu chưa mở bảng bang hội | Cả hai client chờ `getGuildPrivateSkillData` trả thẳng `{id: 1}`; server trả `{gid, skillDevData}` (`handlers/guild/panel.go`) |
| **G5** | `developSkill` thiếu gần hết điều kiện | Chỉ xét chức vụ và số dư. Không xét `use_env`, cấp bang, thứ tự cấp, học viện. Mở lại cấp đã có vẫn bị trừ tiền. Trừ tiền và lưu kỹ năng là hai bước rời |
| **G6** | Điểm cống hiến lưu hai nơi và **lệch nhau** | Trên nhân vật (loại tiền 20, 21) và trong `player.guild_members`. Góp nguyên liệu chỉ cộng vào `guild_members` (`contrib_material.go:100`); kỹ năng đời sống chỉ trừ trên nhân vật (`life_skill.go:344`). Client hiện số của `guild_members`, server kiểm tra số của nhân vật |
| **G7** | Nâng cấp bang quá rẻ và bị tính tiền hai lần | `guildLevelUp` cho lên cấp bang chỉ với `cấp × 100.000` tiền bang, bỏ qua Đại sảnh (giá đúng của cấp 2 là 2.016.000 EXP bang và 1.260.000 tiền bang). `finishUpgrade` thì thu giá Đại sảnh **rồi thu thêm** khoản trên, và nuốt lỗi nếu thiếu. Cấp bang là điều kiện mở và học kỹ năng nên phải sửa cùng |
| **G9** | **Mọi lệnh đọc bang đều lỗi.** Migration `20261219163613` thêm cột thứ 19 `buildings`, `scanGuild` vẫn chỉ nhận 18 | `guild_repository.go:161`. Gemini phát hiện, đã kiểm lại. `list_guilds_full` ghi rõ 18 cột nên không bị |
| **G10** | **Không xây được công trình nào.** Luồng xây hỏng ở nhiều chỗ, và bản đồ hiện sẵn 5 công trình giả nên không ai thấy | Xem phần 0 |
| **G8** | Học xong không cộng chỉ số | `classpassive` của `FIX_63` cố ý chỉ nhận 112 ID kỹ năng nghề |

**Rời bang: client ghi rõ.** `GUILDPANEL_S[103]` (giải tán) và `[105]` (rời): "tất cả kỹ năng liên quan đến bang hội sẽ được **giữ nguyên**, nhưng điểm cống hiến sẽ trở về 0, khi bạn gia nhập vào bang hội mới thì sẽ nhận lại 90%". `applyGuildExitState` đã làm đúng như vậy và không đụng tới `character_skills`.

**Dữ liệu hiện tại:** DB không có bang nào và không ai đang giữ kỹ năng bang, nên không cần chuyển đổi dữ liệu.

## 2. Các phần và thứ tự làm

Mỗi phần có test và commit cục bộ riêng. Hết mỗi đợt thì **dừng chờ review**.

| Đợt | Phần | Nội dung |
|---|---|---|
| 1 | **0** | Đọc được bang và xây được công trình (`G9`, `G10`) |
| 1 | **A** | Nguồn EXP bang, đồng bộ cống hiến, cấp bang (`G1`, `G6`, `G7`) |
| 1 | **B** | Bang mở kỹ năng (`G4`, `G5`) |
| 1 | **C** | Người chơi học và nâng cấp (`G2`, `G3`) |
| 2 | **D** | Sáu họ cộng chỉ số nhân vật (`G8`) |
| 2 | **E** | *Pet Nhanh Nhẹn*, *Thuật Bắt Thú*, *Sức Lực Tràn Trề* |

## 3. Quyết định của người dùng (đã chốt 25/12/2026)

| # | Vấn đề | Đã chốt |
|---|---|---|
| **Q1** | Rời bang, bị trục xuất hoặc bang giải tán thì kỹ năng ra sao? | **Giữ kỹ năng và giữ nguyên tác dụng**, theo đúng câu của client. Không có bang thì không học thêm và không nâng cấp được. Vào bang mới thì cấp đang có vẫn giữ, muốn lên tiếp phải chờ bang mới mở tới cấp đó |
| **Q2** | EXP bang lấy từ đâu, bao nhiêu? DB và client **không có con số** | Nhiệm Vụ Bang Hội, vòng thứ `k` (1–15): **4.000 × k** EXP bang, **2.500 × k** tiền bang, **200 × k** cống hiến cá nhân. Đủ 15 vòng mỗi ngày: 480.000, 300.000 và 24.000 một người. Xem phép tính bên dưới. EXP cá nhân của nhiệm vụ này cũng đang bằng 0; để riêng, không làm ở đây |
| **Q3** | Cấp tối đa | **Cấp 6.** Cấp 7–10 dùng mã họ khác (đuôi `NO`) nên cả hai client không mở và không học tới được. 9 họ còn ghi giá cấp 7–10 là 0 cống hiến, 1 EXP, 1 bạc. Server chặn hẳn |
| **Q4** | Bốn họ chưa có cơ chế để tác động: *Thủ Thuật Nấu Ăn*, *Thủ Thuật Chế Dược* (giảm sức lực, mà nấu ăn và chế dược đang không tốn sức lực); *Thuật Mê Tông*, *Thuật Truy Tông* (tỉ lệ bỏ chạy, mà bỏ chạy đang luôn thành công) | **Khoá bốn họ này**: không cho mở, không cho học, báo "Kỹ năng này chưa mở". Lên tới cấp 6 tốn gần 12 triệu cống hiến nên không nên để người chơi mua thứ vô tác dụng. Muốn mở thì phải đổi luật chơi (bỏ chạy có thể thất bại, nấu ăn tốn sức lực), nên để task riêng |
| **Q5** | *Pet Nhanh Nhẹn*: "Pet của thợ săn được cộng thêm điểm", **không ghi bao nhiêu** | Mọi nghề nhận như nhau theo số trong mô tả, không tự đặt thêm số cho Thợ Săn |
| **Q6** | Mở kỹ năng có bắt buộc phải có Học viện? Có chặn đường lên cấp bang giá rẻ (`G7`)? | **Có cả hai.** `GUILD_HELP` mục 5 và 8 nói cấp Đại sảnh là cấp bang và kỹ năng thăng cấp ở Thư viện. Học viện cấp nào cũng được, vì không có dữ liệu nói cấp 2 khác gì. Nút nâng cấp trong bảng bang sẽ báo "Hãy nâng cấp Đại sảnh trong lãnh địa bang" |
| **Q7** | Cách nghiệm thu trong game. Kiếm đủ EXP bang bằng nhiệm vụ mất khoảng 7 ngày | Người dùng tạo bang bằng Tiểu Bảo (1.000.000 bạc), và cho phép nạp bằng SQL **một lần** cho bang thử này, **chỉ sau khi Đợt 1 PASS**: EXP bang, cùng nguyên liệu bang 4.800 thường (2026), 2.400 hiếm (2027), 3.100 đặc biệt (2039). Tiền bang thì quyên góp trong game. Trong Đợt 1 Gemini không được nạp. Không đưa lệnh nạp vào code hay seed |

**Bổ sung sau khi Gemini kiểm tra:**

| # | Vấn đề | Chốt |
|---|---|---|
| **Q8** | `scanGuild` đọc cột 19 thế nào? | Đọc thẳng vào `g.Buildings`, và `select` ghi rõ tên cột |
| **Q9** | Năm công trình điền cứng? | **Bỏ hết, xây từ đất trống**, kể cả Đại sảnh và Kho cấp 1 (hai cái này miễn phí). Chuỗi nhiệm vụ gốc 4325–4328 đúng là "xây 1 Đại sảnh cấp 1", "1 Kho cấp 1", "1 Nhà cấp 1", "1 Học viện cấp 1" |
| **Q10** | Bang ID 1 (`Test`)? | Giữ để thử. `buildings` đang là `{}`, đúng trạng thái đất trống |
| **Q11** | Giá xây và điều kiện công trình trước | **Theo DB**, gồm nguyên liệu bang và `pre_building`. Client tự khoá nút hoàn thành khi thiếu nguyên liệu, nên server bỏ qua cũng không xây được. Người dùng đã đồng ý |

**Tính thử cho Q2** (chỉ tính EXP bang):

| Mục tiêu | EXP bang | Một người làm đủ mỗi ngày |
|---|---|---|
| Kỹ năng cấp 1 đầu tiên: Nhà 1, Đại sảnh 2, Học viện 1, một kỹ năng | 3.408.000 | 7,1 ngày; bang 5 người khoảng 1,5 ngày |
| Đại sảnh cấp 6, Học viện, bốn họ công và thủ cấp 6, chưa tính Nhà và Kho phải nâng kèm | 78.628.800 | 164 ngày; bang 5 người khoảng 33 ngày |

Bản duyệt đầu ghi 2,5 ngày vì chưa tính `pre_building`: Học viện cấp 1 đòi Đại sảnh cấp 2, Đại sảnh cấp 2 đòi Nhà 1 và Kho 1.

Cống hiến còn có đường quyên góp đang chạy sẵn: 8 bạc được 1 điểm. Bốn họ công và thủ lên cấp 6 cần 831.284 điểm, tương đương khoảng 6,7 triệu bạc.

Hai điều không đưa vào danh sách trên vì client hoặc code sẵn có đã trả lời:
- Cống hiến **bị trừ thật**, trừ cống hiến trước rồi quyên góp, giống kỹ năng đời sống.
- Phó bang vẫn được mở kỹ năng như hiện tại (`Rank <= 2`).

## 4. Bảng số

ID xếp theo cấp 1 → 6. **Phải chép đúng danh sách**, vì có họ ID giảm dần và ID đầu tách rời.

### 4.1. Chỉ số

| Họ | ID | Tác dụng | Giá trị |
|---|---|---|---|
| *Cự Man Lực* | 3935, 3940–3944 | Công vật lý (prop 4) | 100, 150, 250, 350, 500, 750 |
| *Nguyên Tố Xung Động* | 3936, 3950–3954 | Công ma pháp (prop 5) | 100, 150, 250, 350, 500, 750 |
| *Da Dã Tính* | 3937, 3959–3963 | Thủ vật lý (prop 6) | 250, 375, 625, 875, 1250, 1875 |
| *Ma Linh Thủ Hộ* | 3939, 3968–3972 | Thủ ma pháp (prop 7) | 250, 375, 625, 875, 1250, 1875 |
| *Nhiệt Huyết Dâng Trào* | 5318, 5317, 5316, 5315, 5314, 5313 | HP tối đa (prop 1) | 150, 300, 500, 750, 1050, 1400 |
| *Dòng Suối Ma Lực* | 5328, 5327, 5326, 5325, 5324, 5323 | MP tối đa (prop 2) | 75, 150, 250, 375, 525, 700 |
| *Sức Lực Tràn Trề* | 5338, 5337, 5336, 5335, 5334, 5333 | Giới hạn sức lực (prop 40) | 40, 80, 120, 160, 200, 240 |
| *Thuật Bắt Thú* | 5298, 5297, 5296, 5295, 5294, 5293 | Tỉ lệ bắt pet (prop 39) | 3, 6, 9, 12, 15, 18 |
| *Pet Nhanh Nhẹn* | 5187–5192 | Tốc độ pet. **Buff trong DB toàn 0**, số chỉ có trong mô tả | 40, 80, 140, 240, 340, 450 |
| *Thủ Thuật Nấu Ăn* | 5246–5251 | Khoá theo Q4 | |
| *Thủ Thuật Chế Dược* | 5256–5261 | Khoá theo Q4 | |
| *Thuật Mê Tông* | 5266–5271 | Khoá theo Q4 | |
| *Thuật Truy Tông* | 5276–5281 | Khoá theo Q4 | |

Tất cả là **điểm cộng thẳng**, không phải phần trăm.

### 4.2. Chi phí (chỉ để đối chiếu; code phải đọc từ gamedata)

| | Bốn họ công và thủ | Chín họ còn lại |
|---|---|---|
| Bang: EXP | 192.000 → 3.696.000 | 259.274 → 8.296.779 |
| Bang: tiền | 120.000 → 2.310.000 | 240.000 → 4.293.000 |
| Cá nhân: cống hiến | 17.280 → 56.700 | 80.000 → 6.265.000 |
| Cá nhân: EXP | 0 → 5.896.924 | 0 → 2.042.944.122; *Pet Nhanh Nhẹn* **0 → 5.107.360.307, vượt int32, phải dùng `int64`** |
| Cá nhân: bạc | 0 → 7.014.840 | 0 → 326.075.000 |
| Cấp nhân vật | 1 | HP, MP, Sức Lực, Pet: 45, 60, 75, 90, 105, 110. Năm họ kia: 50, 55, 60, 70, 75, 80 |

## 4b. Phần 0: đọc bang và xây công trình (làm đầu tiên)

**`scanGuild`:**
- Ba câu `select * from player.get_guild_by_*` đổi thành danh sách 19 cột dùng chung một hằng, để lần sau thêm cột không hỏng nữa. Đọc `buildings` vào `g.Buildings`, dùng chung hàm giải mã với `GetGuildBuildings`.
- Bỏ lượt đọc `GetGuildBuildings` trong `enrichGuild`, vì chỗ này đang nuốt lỗi.
- Test phải quét đủ 19 giá trị, và chạy thử trên DB thật với bang 1.

**Luồng xây.** Từ client đọc được, từng bước như sau:

| Bước | Client cần | Server đang làm |
|---|---|---|
| Bấm ô đất hoặc công trình | `clickBuild(id, type)`, `type` là **loại** (1 công trình, 3 đất trống). Chờ `onExtBuildFuncList` hoặc `onGuildBuildFuncList` dạng `{bid, "1": {name, func, bid}}` | Dùng `type` như ID công trình (`GetBuilding(1)` ra "Đất trống") nên menu luôn rỗng, và gửi `onList` của NPC. **Vì vậy cũng không mở được bảng mở kỹ năng của Học viện** |
| Chọn menu | `execBuildFunc(func, bid, type)`, rồi server đẩy `onShowNewBuildManager(id ô đất)`, `onShowUpgradeManager(bid)`, `onShowBuildProgress(bid)`, `onShowBuildInfo(bid)` | Ba lệnh đẩy đầu không có ở đâu trong code |
| Bắt đầu xây | `buildState` là **ID công trình đích**; `GuildBuildProcess.showBuild` tra bảng theo số này | Gửi số chế độ (1 hoặc 2), nên bảng tiến độ hiện sai công trình và sai giá |
| Nâng cấp | Gửi **ID công trình** (160 + ô), không phải ID ô | Tìm ô có ID đó, không thấy, luôn báo lỗi |
| Huỷ xây mới | `onCancelCreate {bid, ext}` | Luôn gửi `onCancelUpgrade`, ô đất kẹt ở "Đang xây" |

**Việc phải làm:**
- Bỏ `guildBuildingAssignments`. Bản đồ chỉ hiện những gì có trong `g.Buildings` và công trình đang xây.
- ID công trình thống nhất là `160 + ô` ở mọi chỗ, bỏ mốc 1346. Server suy ra ô và loại công trình từ ID, không tin `type` client gửi.
- Menu: đất trống có "Xây dựng"; công trình có "Thông tin", "Nâng cấp" nếu còn cấp, cùng chức năng sẵn có (Kho bang, Quyên góp, Kỹ năng bang); đang xây có "Tiến độ". "Xây dựng", "Nâng cấp" và "Tiến độ" chỉ hiện với `Rank <= 2`.
- Xây mới: gửi `onCreateBuild` với `tid = 10` và `buildState` là ID đích. Nâng cấp: giữ `tid` cũ, gửi `reloadBuild` với `buildState` là ID đích, vì client phân biệt `finishCreate` với `finishUpgrade` theo `tid = 10`.
- `buildStates` tách theo **bang và ô**. Hoàn thành và huỷ chỉ tìm trong bang của người gọi, đòi `Rank <= 2`. Các lệnh đẩy về công trình chỉ gửi cho bang đó, hiện đang gửi toàn server. Trạng thái vẫn giữ trong RAM: tiền chỉ trừ khi hoàn thành nên khởi động lại không mất gì.
- Kiểm tra cả lúc bắt đầu lẫn lúc hoàn thành: ô đất trống thì chỉ xây cấp 1; nâng cấp thì đúng cấp kế tiếp cùng `code_name`; không vượt `num_limit` (Nhà 2, còn lại 1); đủ mọi công trình trong `pre_building`, **cấp cao hơn cùng họ được tính là đủ**; đủ EXP, tiền và ba loại nguyên liệu 2026, 2027, 2039 trong kho.
- Hoàn thành: một hàm SQL có khoá dòng, trừ EXP, tiền, nguyên liệu trong kho và ghi `buildings` cùng lúc. Đẩy lại kho cho client.

**Test:** `{}` thì cả 11 ô là đất trống; mỗi điều kiện một ca từ chối, không trừ gì; hai bang cùng xây một ô không lẫn nhau; bang khác không hoàn thành hay huỷ được; bấm hoàn thành hai lần chỉ trừ một lần; nâng cấp bằng ID `160 + ô` chạy được.

**Thử trong game rồi dừng, trên cả Flash và H5, với bang `Test`:**
1. Đăng nhập, mở được bảng bang.
2. Vào lãnh địa: 11 ô trống. Xây Đại sảnh cấp 1 rồi Kho cấp 1, đều miễn phí. Vào lại bản đồ vẫn còn.
3. NPC 1069 cho nhận Nhiệm Vụ Bang Hội và trả được một vòng.
4. Bấm xây Nhà cấp 1: bảng tiến độ hiện đúng tên và giá (192.000 EXP, 60.000 tiền, 300 và 100 nguyên liệu), nút hoàn thành khoá. Huỷ thì ô trở lại đất trống.

## 5. Phần A: EXP bang, cống hiến, cấp bang

- **SQL:** hai hàm mới, đi theo quy trình ở `CLAUDE.md` (nháp `.sql`, áp vào compose, chụp bằng `supabase db diff`):
  - `player.add_guild_resources(guild, exp, funds)`: cộng bằng `update ... set experience = experience + ...`.
  - `player.develop_guild_skill(...)`: dùng ở phần B.
  - Lý do: `update_guild` ghi đè cả dòng từ bản đọc trước đó, nên hai người góp cùng lúc sẽ mất một lần góp. `AddContribution` cũng phải chuyển sang hàm cộng này.
- **Thưởng Nhiệm Vụ Bang Hội:** nối ở `completeLoopChildQuest`, chỉ khi `LoopID == 2` và người chơi còn trong bang. Số theo Q2, đặt trong một file bảng riêng. Package `quest` không import `guild`; mở rộng khe nối như `GuildMembership` đang làm.
- **Đẩy về client:** cả bang nhận `onUpdateGuildNumProp` với `type` 4 (EXP bang) và 3 (tiền bang). Cống hiến cá nhân đẩy `onUpdatePerNumProp` với `type` 2, kèm `onUPP`.
- **Cống hiến là một hàm duy nhất** để cộng và trừ, ghi cả nhân vật lẫn `guild_members`. Các chỗ phải chuyển sang: quyên tiền, góp nguyên liệu, kỹ năng đời sống, thưởng loại tiền 20/21, kỹ năng bang. Khi trừ thì dùng `add_guild_member_contribution` với số âm và `p_total = 0`, để tổng và tuần tích luỹ không giảm. **Không** dùng `set_guild_member_contribution`, vì hàm này ghi đè cả tổng.
- **Cấp bang:** `finishUpgrade` của Đại sảnh đặt cấp bang bằng cấp Đại sảnh, không thu thêm. `guildLevelUp` từ chối kèm câu ở Q6.

**Test:** 15 vòng cho đúng 480.000 / 300.000 / 24.000; rời bang giữa chừng thì không cộng; hai lần góp song song không mất lần nào; sau mỗi đường cộng trừ, hai nơi lưu cống hiến bằng nhau; nâng Đại sảnh lên cấp 2 trừ đúng 2.016.000 và 1.260.000.

## 6. Phần B: bang mở kỹ năng

- `developSkill` phải xét đủ: thuộc bang đó; `Rank <= 2`; `use_env = 4`; cấp 1–6; không thuộc bốn họ khoá; đã có Học viện (`CodeName = BUILD100004` trong `Guild.Buildings`); cấp bang ≥ cấp kỹ năng; đúng **cấp kế tiếp** của họ; đủ EXP và tiền bang.
- Trừ và lưu trong **một** hàm SQL có khoá dòng. Bấm hai lần chỉ trừ một lần.
- `getGuildPrivateSkillData` trả **thẳng** `{id: 1}`. `onShowGuildSkillPanel` vẫn cần `{gid, skillDevData}`, nên tách hai payload; `build_rpc.go` đang dùng chung một hàm.
- Payload `onGuildSkillDeveloped` giữ nguyên. H5 đọc `sid` và `skillDevData`.
- Lỗi phải có câu tiếng Việt cho người chơi, vì client gọi lệnh này mà không chờ kết quả.

**Test:** mỗi điều kiện một ca bị từ chối và **không bị trừ gì**; mở cấp 1 → 2; mở lại cấp 1; nhảy cấp; hai lệnh song song.

## 7. Phần C: học và nâng cấp

- `addGuildSkill(skillId)`: chỉ nhận cấp 1. `improveGuildSkill(nextLevelId)`: chỉ nhận cấp kế tiếp, trả về **`true`/`false`**.
- Flash gọi `addGuildSkill` với responder `null`, nên kết quả phải tới bằng đẩy: `onSkillUpdate`, `onMWeaponSkillUpdate`, `onUPP`, `onInitViewProp`. Dùng lại `sendSkillStateUpdate` và `pushSkillCharacterRefresh` (`handlers/combat/skill_callbacks.go`), không viết bản thứ hai.
- **Server phải tự kiểm tra tất cả.** Khi nâng cấp, nút của Flash gần như luôn sáng. Điều kiện: đang trong bang; bang đã mở tới cấp đó; cấp bang ≥ cấp kỹ năng (`TipReqSkill`); cấp nhân vật; cống hiến + quyên góp; EXP; bạc (khoá trước, thường sau); đúng cấp kế tiếp; không thuộc bốn họ khoá.
- Nâng cấp **thay** dòng `character_skills` cũ, không tạo thêm dòng.
- Trừ mọi khoản rồi mới ghi kỹ năng; ghi lỗi thì hoàn đủ, gồm cả cống hiến ở hai nơi. Khoá theo nhân vật để bấm hai lần không trừ hai lần.
- **Chặn `G3`:** `LearnSkill` và `UpgradeSkill` của `skill.Service` từ chối `use_env = 4`. Đường học kỹ năng nghề, đời sống và Thần Khí không được đổi.
- Logic đặt trong file mới, vì `skill/service.go` đã 490 dòng và `handlers/guild/updates.go` 488 dòng.

**Test:** mỗi điều kiện một ca từ chối, không trừ gì; `skillLearnByClient` với đủ 130 ID đều bị từ chối; EXP 5.107.360.307 trừ đúng; ghi lỗi thì hoàn đủ; hai lệnh song song trừ một lần.

## 8. Phần D: cộng chỉ số nhân vật

- Package mới `internal/application/guildpassive/` và `internal/domain/guildpassive/`, đăng ký bằng `itemService.AddCharacterBonusProvider`. **Không** thêm ID vào `classpassive`: test 112 ID của `FIX_63` phải giữ nguyên.
- Chỉ nhận ID có trong bảng 4.1. Mỗi họ lấy cấp cao nhất. Sáu họ đầu đọc buff từ gamedata qua `ApplyBuffTemplateBonus`, hàm này đã xử lý đúng prop 1, 2, 4, 5, 6, 7.
- Không xét bang hiện tại (Q1).
- Học hoặc nâng cấp xong thì panel đổi ngay. Vào trận PvE, đội và PvP đi qua `AggregateEquipmentStats` nên không cộng ở chỗ khác.

**Test:** 36 ID so với dòng thật chép từ DB vào `testdata/`; học qua RPC thật thì `onInitViewProp` có số mới; số vào `Participant` khớp; rời bang rồi vẫn còn; ID cấp 7–10 cho 0.

## 9. Phần E: pet, bắt pet, sức lực

- ***Pet Nhanh Nhẹn***: cộng tốc độ thẳng (prop 11) cho mọi pet của người chơi, nối trong `enrichPet` (`pet/service.go`) cạnh `prsBonusProvider`. Có trên bảng pet và trong trận, kể cả pet gọi ra giữa trận. Học xong phải đẩy lại chỉ số pet.
- ***Thuật Bắt Thú*** và công thức bắt pet mới: xem 9.1.
- ***Sức Lực Tràn Trề***: khi học, đặt `max_vigor = 100 + giá trị` bằng một hàm SQL. Mọi nhân vật đang ở mặc định 100 và không chỗ nào khác sửa cột này, nên `player.spend_vigor` và việc hồi đầy mỗi ngày tự đúng, không cần sửa. Đặt theo giá trị tuyệt đối, không cộng dồn. Cập nhật cả cache và đẩy `maxVigor`. Sức lực hiện tại giữ nguyên, sang ngày mới mới đầy theo mức mới.

**Test:** tốc độ pet trên bảng và trong `Participant` tăng đúng số; học lại hoặc đăng nhập lại không làm `max_vigor` tăng thêm; qua ngày mới hồi đầy 340 ở cấp 6.

### 9.1. Công thức bắt pet mới (thay công thức của `FIX_65`)

**Đã chốt 26/12/2026:** trừ 2% mỗi điểm thiếu, tách 4 khoá cấu hình mới. **Làm mục này đầu tiên trong Đợt 2, commit riêng**, dựng lại server để người dùng test sớm, rồi mới sang Phần D.

**Lý do (người dùng test 26/12/2026):** mức trừ 5% mỗi điểm thiếu kéo quái độ khó 10 về sàn 5% khi còn nhiều máu, dù nhân vật hơn cấp rất nhiều.

```
nền       = 50 nếu hơn cấp quái, 36 nếu bằng cấp, 5 nếu thấp hơn (tối đa 5 cấp)
điểm      = Phục Pháp Thuật (0–10) + vật phẩm prop 27 (cái cao nhất, 0–10)
thiếu     = max(0, độ khó − điểm)
tỉ lệ     = nền + thưởng máu đã mất (0–65) + % vật phẩm prop 39 + % Thuật Bắt Thú − thiếu × 2
kết quả   = giới hạn trong [5, 95]
```

- So cấp nhân vật với cấp quái trong trận. **Bỏ** phần cộng, trừ theo chênh cấp cũ (`minCatchRateBonus`), vì nền đã tính rồi.
- Vẫn giữ: chặn khi quái cao hơn quá 5 cấp, độ khó 0 hoặc hết chỗ; điểm dư không cộng thêm; làm tròn thưởng máu như hiện nay.
- *Thuật Bắt Thú* là prop 39, cộng vào **tỉ lệ**, không cộng vào điểm. Lấy cấp cao nhất đã học, cộng chung với vật phẩm prop 39. Rời bang vẫn còn tác dụng (Q1).
- `SelfCatch` giữ nguyên: tổng điểm.

Kết quả với quái **độ khó 10**, chưa có prop 39:

| Người bắt | Điểm | Hơn cấp: đầy máu / còn 50% / còn 10% | Bằng cấp: đầy máu / còn 50% / còn 10% | Thấp hơn: đầy máu / còn 50% / còn 10% |
|---|---|---|---|---|
| Không có gì | 0 | 30% / 63% / 89% | 16% / 49% / 75% | 5% / 18% / 44% |
| Kẹp Siêu Cấp | 2 | 34% / 67% / 93% | 20% / 53% / 79% | 5% / 22% / 48% |
| *Tinh Linh Cầu* | 3 | 36% / 69% / 95% | 22% / 55% / 81% | 5% / 24% / 50% |
| Thợ Săn cấp 10, hoặc *Tinh Linh Cầu Siêu Cấp* | 10 | 50% / 83% / 95% | 36% / 69% / 95% | 5% / 38% / 64% |

**Cấu hình `rate_tuning`:**

- Thêm `pet_catch_base_higher` (50), `pet_catch_base_equal` (36), `pet_catch_base_lower` (5), `pet_catch_deficit_penalty` (2). Giới hạn 0–100, riêng mức trừ 0–20.
- **Bỏ** `pet_catch_base_rate` khỏi code, dashboard và seed. DB đang lưu `20` cho khoá này: nếu dùng lại khoá cũ, giá trị 20 sẽ đè lên mức 50. Dòng cũ trong `public.game_tuning` cứ để yên, không ai đọc nữa.
- Giữ `pet_catch_missing_hp_bonus` (65).
- Sửa đủ các nơi: `config/store/rate_tuning.go`, `cmd/gameserver/rate_adapter.go`, interface `PetCatchRates` trong `combat/service.go` (trả struct thay vì nối thêm số rời), bản giả trong `double_exp_fix27_test.go`, `dashboard/src/lib/server/rate-registry.ts`, `supabase/seeds/zz_game_tuning_rates_defaults.sql`, `docs/FEAT_13_GAME_RATES_EDITOR_TAB.md`.
- Không có `rateProvider` thì dùng đúng các mặc định trên.

**Dọn N3 của `FIX_65`:** xoá `calculateCatchRateWithBonus`, `calculateCatchRateWithParams`, `calculateCatchRate`, `maxCatchDisplayValue`, `minCatchRateBonus` và hằng `catchDeficitPenaltyPct` nếu không còn ai gọi.

**Test bắt pet:**

- Đủ 36 ô của bảng trên, thay bảng 12 ô cũ trong `catch_fix65_part_a_test.go`. Sửa kỳ vọng tỉ lệ trong `class_passive_fix63_f_test.go`.
- Ranh giới cấp: hơn 1, bằng, thấp 1, thấp 5 (vẫn bắt được), thấp 6 (bị chặn, `rate = -1`).
- *Thuật Bắt Thú* 6 cấp cho 3–18%, cộng đúng với vật phẩm 3399, vẫn chặn 95; ID cấp 7–10 cho 0; rời bang vẫn còn.
- Cấu hình: giá trị lưu trong DB có tác dụng; khoá cũ `pet_catch_base_rate = 20` không ảnh hưởng.
- Test chặn, vật phẩm và luồng nhiệm vụ 30635 của `FIX_65` vẫn xanh. Dashboard: chạy kiểm tra kiểu và build.
- Cập nhật công thức trong `docs/memory/battle-combat.md` và mức trừ trong `docs/memory/class-passive-skills.md`.

## 10. Kiểm tra trước khi báo xong

- `export GOARCH=amd64`; toàn bộ `go test ./...` và `go vet`; `-race` cho các package có sửa. Chia nhóm để không quá tải máy.
- Không có comment trong thân file `.go`, file mới ≤ 400 dòng.
- Test 112 ID kỹ năng nghề và 199 sách của `FIX_63` vẫn xanh.
- Cập nhật `docs/memory/guild-system.md` (câu "always inserts level=1" đã cũ), `docs/memory/class-passive-skills.md` (thêm liên kết sang phần kỹ năng bang), và `docs/CHANGELOG_FIXES.md`.
- `quietMethods`: **không** tắt log hai lệnh mới.
- Commit cục bộ, **không `git push`**.

**Nghiệm thu trong game, trên cả Flash và H5** (sau khi Đợt 1 PASS; phần chỉ số chỉ kiểm được khi xong Đợt 2)**:**
1. Xây Học viện, mở *Cự Man Lực* cấp 1: cả bang thấy "Đã mở kỹ năng bang hội [Cự Man Lực] cấp 1".
2. Đăng nhập lại, **không** mở bảng bang hội, vào bảng kỹ năng: nút Học sáng. Học xong công vật lý +100 ngay, cống hiến giảm 17.280.
3. Mở và nâng cấp 2: công +150, không phải +250. (Cần bang cấp 2 và 302.741 EXP cá nhân; Tiểu Bảo đang có 90.265.)
4. Rời bang: chỉ số còn, nút học khoá.

## 11. Điều chưa chắc

- **Số ở Q2 do người dùng duyệt**, không có nguồn gốc nào để đối chiếu với bản gốc.
- `is_test = 2` ở cấp 6 của sáu họ (*Pet Nhanh Nhẹn*, *Bắt Thú* và bốn họ khoá). Có thể bản gốc chưa phát hành cấp này. Giá và giá trị đầy đủ nên kế hoạch vẫn cho phép.
- Tên các lệnh đẩy về công trình đọc từ H5. Bản Flash giải mã chỉ còn các hàm cùng tên phía sau (`BuildingView.showNewBuildManager`, `showUpgradeManager`, `showBuildProgress`, `showBuildInfo`), nên phải thử Flash thật.
- Nguyên liệu đặc biệt 2039: có trong shop (dòng 2001383, 1 vàng một cái) và thưởng nhiệm vụ bang 4323–4335. Chưa thử mua trong game.
- Bản Flash giải mã không có `onSkillUpdate`, `onShowGuildSkillPanel` và `onGuildSkillDeveloped` trong các file `.as`, nhưng `onSkillUpdate` vẫn chạy đúng ở `FIX_63`. Vậy bản giải mã thiếu phần này, không phải client thiếu lệnh. Trên H5 đã đọc thấy cả ba.
