# TASK `FIX_63`: kỹ năng bị động của 6 nghề

**Trạng thái:** ĐÃ DUYỆT ngày 25/12/2026, cả Q1–Q6. Đợt 1 (A, B, D) đã **PASS** ở commit `7ecd7c2a` (xem `.handoff/REVIEW_FIX63.md`). **Hiện được chạy Đợt 2 (C, E, F)** cùng hai việc nhỏ ở mục 10b. Xong thì dừng chờ review.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 25/12/2026, nền là commit `ba6e37f5`.
**Báo cáo:** `.handoff/RESULT_FIX63.md`.

## 1. Kết luận kiểm toán

Phạm vi: `data.data_tbl_skill` có `kind = 2`, `type = 11`, `use_env = 1`, `req_class` chỉ một nghề. Có **13 bộ, 112 ID**.

**Không bộ nào có tác dụng với người chơi.** `AggregateEquipmentStats` (`internal/application/item/equip_stats.go:20`) cộng trang bị, tính năng, danh hiệu, buff dài hạn, thời trang và Thần Khí, nhưng không có nguồn nào đọc `player.character_skills`. Trong trận, `turn_executor.go` chỉ chặn việc đánh ra kỹ năng bị động.

Thêm một nguồn cộng là chưa đủ. Còn 5 lỗi đi kèm:

| # | Lỗi | Bằng chứng |
|---|---|---|
| **L1** | **41 ID có dòng buff toàn số 0** (`prop1..6 = 0`); con số chỉ có trong mô tả | Giống nhau ở DB, `docs/database/game_data/TBL_BUFF.json` và `frontend/h5/data/buff.xml`, nên không phải lỗi nhập dữ liệu |
| **L2** | Hàm có sẵn `ApplyBuffTemplateBonus` **bỏ rơi prop 15 và 16** (miễn thương vật lý, ma pháp) | Đo với buff cấp 10 của *Cường Thể*: HP 1040 → 1341, miễn thương vẫn 0/0. `CommonFeaturePropToStat` không có case 15, 16 |
| **L3** | **Kháng debuff** lấy từ chỉ số nhân vật **không vào trận** | `landsOn`, `classBuffLandsOn`, `artifactLandsOn` chỉ cộng prop 58 của buff đang chạy. `FinalDebuffResiRate` không được chép sang `Participant`. *Thần Hựu* của Thần Khí (4786–4788) cũng đang vô tác dụng vì lỗi này |
| **L4** | Học bằng **sách** không đẩy lại chỉ số | `effect_skill_book.go` không đặt `RefreshCharacterView`; `reward_callbacks.go:55` chỉ gửi danh sách kỹ năng. Nâng cấp qua `skillLearnByClient` **đã đẩy đủ** `onUPP` và `onInitViewProp` (`skill_callbacks.go:68`), không cần sửa |
| **L5** | Sách 7251, 7252 (Skill Gems) **không gắn được kỹ năng**; sách 1415 dạy nhầm kỹ năng | Xem phần C |

Panel không cần sửa: `finalCombo`, `finalReduceHurt1/2`, `finalCriticalDamage` đã có trong `ToDTO`. Client **không có ô** hiển thị kháng debuff, nên *Thần Thánh Trị Liệu* chỉ thấy được phần miễn thương trên panel.

## 2. Các phần và thứ tự làm

Mỗi phần có test và commit cục bộ riêng. Hết mỗi đợt thì **dừng chờ review**.

| Đợt | Phần | Nội dung | Đổi cân bằng |
|---|---|---|---|
| 1 | **A** | Bị động cộng vào chỉ số: panel và trận đánh | Có, lớn |
| 1 | **B** | Đẩy chỉ số ngay khi học bằng sách, khi gắn hoặc gỡ Skill Gem | Không |
| 1 | **D** | Việc nhỏ còn lại: `N2`, `N7`, `N9` | Không |
| 2 | **C** | Sách 1415, 7251, 7252 | Có, nhỏ |
| 2 | **E** | Hiệu ứng trong trận: kháng debuff, chuỗi nguyên tố, *Phát Hỷ Thuật* | Có |
| 2 | **F** | Bị động về pet: tỉ lệ bắt, EXP pet, kháng debuff của pet | Có |

## 3. Quyết định của người dùng (đã chốt 25/12/2026)

| # | Vấn đề | Đã chốt |
|---|---|---|
| **Q1** | Mô tả ghi "1 lượng giới hạn HP" mà **không có số**: *Dịch Cân Kinh*, *Hữu Dưỡng Thuật*, *Thần Thánh Trị Liệu* cấp 6–10 và *Kết Giới Tà Năng* | **Không cộng HP**, vẫn cộng mọi chỉ số có số. Không mượn số HP của *Năng Thuẫn* |
| **Q2** | *Phát Hỷ Thuật* (Thợ Săn): "+5% đến +40% công kích và tốc độ khi thợ săn và pet phối hợp chiến đấu". Ai được tăng? | **Chỉ thợ săn**, và chỉ trong trận có pet của mình ra trận. Pet không được tăng. Vì có điều kiện nên không hiện trên panel |
| **Q3** | *Liên Hoàn Quyết* cấp 10 cho 29% liên kích, nhưng server giới hạn liên kích ở **25%** (`MaxComboChance`), nên cấp 10 không hơn cấp 9 | Nâng giới hạn lên **30%**, bằng giới hạn phản kích. Áp dụng cho mọi đối tượng, kể cả pet và quái. Làm ở phần E (Đợt 2) |
| **Q4** | *Linh Năng Minh Mẫn* (Xạ Thủ): "bạo kích từ 1 lên 1,5 lần, chuỗi nguyên tố từ 0,8 lên 1,2 lần". DB chỉ có +10% công ma pháp, −10% HP và một dòng "+1 phản kích" không khớp mô tả | Bạo kích: `finalCriticalDamage` +50, tức nhân 1,5. Chuỗi: tăng theo đúng tỉ lệ 1,2 / 0,8 = 1,5, từ +30% (số tự đặt ở `FIX_62`) lên **+45%**. Bỏ dòng phản kích |
| **Q5** | *Khai Linh Quyết* (Thợ Săn) tăng 3–30% "lĩnh ngộ của pet". Không tìm thấy cơ chế lĩnh ngộ nào trên server | **Không làm**, ghi vào tài liệu là chưa có tác dụng |
| **Q6** | Hai nhóm bị động dùng chung cho cả 6 nghề: *Hào Quang Chiến Thần* / *Chiến Thần Bảo Hộ* (3093–3112) và **kỹ năng bang hội** (`use_env = 4`) | **Không cộng trong task này.** Nhóm đầu chỉ tốn 1 EXP và 1 bạc, yêu cầu cấp 1, mà cấp 10 cho +29% công hoặc thủ; không tìm thấy sách nào dạy. Kỹ năng bang chưa học được: client gọi `addGuildSkill` và `improveGuildSkill`, server chưa đăng ký hai lệnh này. Bang hội tách thành `FIX_64` |

## 4. Bảng số

ID xếp theo cấp 1 → 10. **Phải chép đúng danh sách**, vì có chỗ ID không liền nhau hoặc đảo thứ tự.

### 4.1. Lấy thẳng từ DB (41 ID)

| Nghề | Kỹ năng | ID | Chỉ số |
|---|---|---|---|
| 1 | *Cường Thể* | 1716–1723, **1788**, 1725 | HP% 5, 6, 7, 9, 11, 14, 17, 21, 25, 29; miễn thương vật lý **và** ma pháp 1 → 10 |
| 1 | *Động Sát* | 1736–1745 | Thủ ma pháp% 5, 10, 15, … 50; chính xác 3, 5, 8, 10, 13, 15, 18, 20, 23, 25 |
| 4 | *Linh Năng Minh Mẫn* | 3423 | Công ma pháp +10%, HP −10%; phần còn lại theo Q4: bạo kích +50 làm ở phần A, chuỗi nguyên tố làm ở phần E |
| 5 | *Hữu Dưỡng Thuật* cấp 1–5 | 2134–2138 | Né 5, 6, 7, 9, 11; chính xác 2, 3, 4, 5, 6 |
| 6 | *Dịch Cân Kinh* cấp 1–5 | 2225–2229 | Công vật lý% 5, 6, 7, 9, 11; chính xác 1, 2, 3, 4, 5 |
| 6 | *Liên Hoàn Quyết* | 2278–2287 | Liên kích 5, 6, 7, 9, 11, 14, 17, 21, 25, 29 |

Chính xác, né và liên kích là **điểm cộng thẳng**, dù `percent_flag = 1`. Trong công thức trận, 1 điểm bằng 1 điểm phần trăm; `ApplyBuffTemplateBonus` đang làm đúng như vậy.

### 4.2. DB ghi 0, lấy số trong mô tả (41 ID)

| Nghề | Kỹ năng | ID | Chỉ số |
|---|---|---|---|
| 1 | *Năng Thuẫn* | 1086–1095 | Thủ vật lý% 5, 10, 15, … 50; HP cộng thẳng ở cấp 6–10: 9000, 11000, 14000, 17000, 20000 |
| 2 | *Kết Giới Tà Năng* | 3422 | Thủ vật lý và ma pháp +30%. Buff 843 của *Tà Năng Kết Giới* cấp 2, cùng câu "Tăng 30% phòng ngự", ghi rõ prop 6 và 7 |
| 3 | *Thần Thánh Trị Liệu* | 1977, 1978, 1981–1986, 1988, 1989 | Miễn thương vật lý **và** ma pháp 1 → 10; kháng debuff **1**, 4, 6, 8, 10, 12, 14, 16, 18, 20 |
| 5 | *Hữu Dưỡng Thuật* cấp 6–10 | 2139–2143 | Né 14, 17, 21, 25, 29; chính xác 8, 10, 12, 15, 18 |
| 5 | *Phát Hỷ Thuật* | 2154–2163 | Công vật lý, công ma pháp, tốc độ% 5, 7, 9, 13, 17, 21, 25, 30, 35, 40 (theo Q2) |
| 6 | *Dịch Cân Kinh* cấp 6–10 | 2230–2234 | Công vật lý% 14, 17, 21, 25, 29; chính xác 6, 8, 10, 12, 15 |

### 4.3. Về pet (30 ID)

| Kỹ năng | ID | Chỉ số |
|---|---|---|
| *Khai Linh Quyết* | 2164–2173 | Không làm (Q5) |
| *Phục Pháp Thuật* | 2175, **2177, 2176**, 2178–2184 | Tỉ lệ bắt pet +1 → +10 điểm (DB, prop 27) |
| *Kích Trí Thuật* | 2205–2214 | EXP pet +5, 6, 7, 9, 11, 14, 17, 21, 25, 29% (DB, prop 25); kháng debuff cho pet 5, 10, 15, … 50% (mô tả) |

## 5. Phần A: cộng vào chỉ số

- **Bảng số:** package mới `internal/domain/classpassive/`, chứa danh sách 112 ID và số của mục 4.2, 4.3. Với mục 4.1, đọc buff từ gamedata, không chép số vào code. Không sửa DB, seed hay `buff.xml`.
- **Nguồn cộng:** package mới `internal/application/classpassive/`, có `AggregateCharacterStatBonuses(ctx, charID)`, đăng ký bằng `itemService.AddCharacterBonusProvider` trong `cmd/gameserver/main.go`. Đăng ký sau khi có cả `skillService` (dòng 370) và `skillGemService` (dòng 747). Panel, đăng nhập, thuốc, PvE, đội và PvP đều đi qua `AggregateEquipmentStats`, nên không thêm phép cộng ở chỗ nào khác.
- **Kỹ năng được tính:** kỹ năng đã học cộng với Skill Gem đang bật (ô 3 và 7). Thêm hàm trả danh sách vào `skillgem.Service`, dùng lại điều kiện `on` của `HasActiveGemSkill`. Gem cố ý cho kỹ năng của **nghề khác**, nên không lọc theo nghề người chơi.
- **Chỉ nhận ID có trong bảng.** Đây là thứ giữ cho Thần Khí (`use_env = 5`, đã cộng qua `SkillGranter`), kỹ năng bang và nhóm 3093–3112 không bị cộng. Lưu ý 4817 của Thần Khí dùng chung buff 99 với *Dịch Cân Kinh* cấp 1, nên phải nhận theo ID **kỹ năng**, không theo ID buff.
- **Mỗi họ tính một lần:** nhóm theo `code_name`, lấy cấp cao nhất. Học bằng sách tạo dòng mới, không thay dòng cũ, nên một người có thể giữ hai cấp. Nếu cấp cao nhất là kỹ năng **chủ động** thì không cộng bị động: 3430 và 3431 cùng họ với 3422, 3432 và 3433 cùng họ với 3423.
- **Prop 15, 16:** xử lý trong package mới, cộng vào `PropReduceHurt1/2`. **Không** thêm case vào `CommonFeaturePropToStat`: 116 dòng buff khác có prop này sẽ đổi tác dụng theo.
- **Chưa làm ở Đợt 1:** *Phát Hỷ Thuật* (phần E) và ba bộ về pet (phần F) có trong bảng số nhưng nguồn cộng phải trả 0 cho chúng. Kháng debuff của *Thần Thánh Trị Liệu* được cộng vào `FinalDebuffResiRate` ngay, nhưng chỉ có tác dụng trong trận sau phần E.
- **HP hiện tại:** *Linh Năng Minh Mẫn* làm HP tối đa giảm. HP hiện tại không được vượt HP tối đa trên panel và khi vào trận.

**Test:**
- Bảng chạy đủ 112 ID, so với dòng thật chép từ DB vào `testdata/`. Không tự gõ dòng mẫu.
- *Cường Thể* cấp 10 lên panel đúng HP +29%, miễn thương 10/10, và vào `Participant` cùng số đó.
- Có cả 2225 và 2229: chỉ cộng cấp 5. Có cả 3422 và 3430: không cộng.
- 4817 cùng 2225 không cộng nhầm; 3102, 3112 và 3948 cho 0.
- Gem đang bật được cộng, gem tắt thì không.
- Gọi `AggregateEquipmentStats` và vào trận **hai lần liên tiếp** cho kết quả giống nhau (không cộng dồn `FinalCombo`, `FinalReduceHurt`).

## 6. Phần B: đẩy chỉ số

- `effect_skill_book.go` và nhánh thưởng kỹ năng trong `award_grant.go`: đặt `RefreshCharacterView = true` khi học được kỹ năng.
- `reward_callbacks.go`: khi có `granted_skill_ids`, gửi thêm `SendInitViewProp` sau `SendStatRefreshUPP`, giống đường nâng cấp.
- `handlers/skillgem/handler.go`: `skillGemSet` và `skillGemRemove` gửi `SendStatRefreshUPP` và `SendInitViewProp` khi thành công. Mẫu có sẵn là `pushStatRefresh` của `handlers/stoneseal`.
- Test bắt callback: mỗi đường gửi đúng một `onUPP` có chỉ số mới và một `onInitViewProp`; học thất bại thì không gửi.

## 7. Phần C: sách

Chạy thử `buildBooks` với tên và nghề thật:

| Sách | Hiện tại | Đúng |
|---|---|---|
| 7251 *Skill Gems - Kết Giới Tà Năng* | `Sid 0`, `Cls 1` | `Sid 3422`, `Cls 2` |
| 7252 *Skill Gems - Linh Năng Minh Mẫn* | `Sid 0`, `Cls 1` | `Sid 3423`, `Cls 4` |

- **Hậu quả:** Chiến Binh bị từ chối, nghề khác gắn được nhưng **mất sách mà không có kỹ năng**.
- **Nguyên nhân:** `stripBookPrefix` (`skillgem/books.go`) không biết tiền tố `Sách Skill Gems - `, nên không tìm ra kỹ năng; `parseReqClass` lấy số đầu trong `|1|2|3|4|5|6|`. Thêm tiền tố là đủ, vì nghề sẽ lấy theo kỹ năng tìm được.
- **Gem đã lưu với `sid 0`:** hiện DB không có dòng nào, nhưng khi đọc phải bỏ qua `sid ≤ 0`.
- **Sách 1415** (*Tà Năng Kết Giới*, Nhạc Công): tên không khớp *Kết Giới Tà Năng* nên hệ thống chọn 3430, kỹ năng **chủ động cấp 2**. Sửa để dạy 3422 cấp 1, cho cả đường học và đường gem. Gắn theo ID sách, không so tên gần đúng.
- **Test:** các sách kỹ năng còn lại giữ nguyên `Sid`, `Cls` và kỹ năng dạy trước và sau khi sửa.

## 8. Phần D: việc nhỏ từ `FIX_62`

- **`N2`:** thay `110` bằng `char.MaxVigor` ở `internal/presentation/rtmp/utils/exp_helper.go:50` và `internal/presentation/rtmp/handlers/activity/offline_exp.go:141`. Ở tệp sau, hàm nhận interface chỉ có `ToDTO()`, nên phải đưa giá trị vào chữ ký hàm. Hai người chơi hiện có `max_vigor = 100`. Không đổi `maxMovePnt` và `maxAct`.
- **`N7`:** test hiện tại gọi thẳng `BuildClientItemDTO`, chưa đi qua `TakeMail`. Thêm test nhận thư có Thần Khí qua `Handler.TakeMail`, kiểm payload `onCreateEquiptInst` và `onAddCharactorSlot`.
- **`N9`:** chép phần bảng ID của `.handoff/FIX62_SKILL_IDS.md` vào `internal/application/combat/testdata/fix62_skill_ids.md`, trỏ `class_skill_fix62_c3_test.go:36` vào đó và đổi `t.Skipf` thành `t.Fatalf`.

## 9. Phần E: hiệu ứng trong trận

**Đặt logic mới ở tệp riêng**, ở cả `internal/application/combat/` và `internal/domain/combat/`. `encounter.go` đã 691 dòng, chỉ thêm lời gọi hàm vào đó. Không tách lại các tệp dài sẵn có trong task này.

- **Kháng debuff:** thêm trường vào `Participant`, chép từ `FinalDebuffResiRate`, trừ trong cả ba hàm `landsOn`, `classBuffLandsOn`, `artifactLandsOn`. Gộp ba phép trừ này vào một hàm chung. *Thần Hựu* sẽ bắt đầu có tác dụng trong trận: đây là thay đổi có chủ ý, ghi vào changelog.
- **Chuỗi nguyên tố (Q4):** nhân mức thưởng của chuỗi với 1,5 khi người đánh có 3423. Chỉ đổi phần sát thương, giữ nguyên tỉ lệ kích hoạt 50% và +20 bạo kích.
- ***Phát Hỷ Thuật* (Q2):** áp sau khi cả thợ săn và pet đã vào trận, ở cả PvE, đội và PvP (`encounter.go`, `pvp.go`). Phải cập nhật cả `EffStats`.
- **Liên kích (Q3):** đổi `MaxComboChance` thành 0,30.
- **Test** dùng bộ sinh số cố định, kiểm cả hai nhánh trúng và trượt, có trường hợp *Phát Hỷ Thuật* mà không có pet.

## 10. Phần F: pet

- **Bắt pet** (`combat/catch.go`): cộng điểm vào `rate` trước khi kẹp trên 95. Các điều kiện chặn (chênh cấp, hết chỗ) giữ nguyên.
- **EXP pet** (`buffedPetExp`): nhân `1 + phần trăm` **sau** hệ số của sách luyện cấp. Chỉ pet của người có kỹ năng được hưởng, kể cả khi đánh theo đội.
- **Kháng debuff của pet:** cộng vào trường mới ở phần E, chỉ cho pet của chính người đó.

## 10b. Việc nhỏ từ review Đợt 1 (làm trong Đợt 2)

- **Sửa `RESULT_FIX63.md`:** câu gọi `TestFIX62B2_R3_LearnedSkillIDsPopulatedViaRealBattleCreation` là "flake nền" là sai. Test cũ trượt 0/40 lần trên code cũ và 14/40 lần trên code của phần A. Nguyên nhân là phép kẹp `CurrentHP <= MaxHP` làm nhân vật mẫu không có điểm thuộc tính còn rất ít HP. Giữ nguyên cách sửa dữ liệu mẫu.
- **Siết test 112 ID** (`service_fix63_test.go`): so **toàn bộ** kết quả (`Flat`, `Percent`, `Float`, `FinalAdds`) của từng ID với số mong đợi ghi riêng trong `testdata/`. Số mong đợi chép từ mục 4, không sinh ra từ bảng `Spec` hay từ chính provider. Thừa hoặc thiếu một chỉ số đều phải trượt, kể cả công vật lý, chính xác và né. ID chưa cộng vào chỉ số nhân vật (*Phát Hỷ Thuật*, ba bộ về pet) phải mong đợi rỗng.

## 11. Kiểm chứng và giới hạn

- Mỗi phần: `make test` (152 package), `make vet`, `make build`; chạy `-race` cho các package đã sửa. Lệnh dài chia nhỏ, không chạy dồn.
- Không sửa DB, seed, `.as`, XML client. Tệp `.go` không có comment trong thân; tệp mới không quá 400 dòng, tệp đã dài sẵn chỉ thêm tối thiểu. **Không `git push`.**
- Tài liệu: tạo `docs/memory/class-passive-skills.md` và thêm link vào `docs/PROJECT_KNOWLEDGE_BASE.md`; sửa `docs/memory/psv-and-skill-gems.md`; thêm mục vào `docs/CHANGELOG_FIXES.md`.
- Số nào không có trong mục 4 thì **dừng và hỏi**, không nội suy.

### Nghiệm thu trong game

| Nhân vật | Làm gì | Phải thấy |
|---|---|---|
| Người chơi1739 (Hiệp Sĩ cấp 1, có 2225) | Đăng nhập lại sau Đợt 1 | Chính xác +1, công vật lý +5% (làm tròn xuống) |
| Chiến Binh, Thợ Săn mới tạo | Mở panel | *Năng Thuẫn*: thủ vật lý +5%. *Hữu Dưỡng Thuật*: né +5, chính xác +2 |
| Nhân vật đủ cấp | Học bằng sách, rồi nâng cấp | Panel đổi ngay, không cần đăng nhập lại |
| Tiểu Bảo (Nhạc Công cấp 150) | Học sách 1415 sau Đợt 2 | Có *Kết Giới Tà Năng*; thủ vật lý và ma pháp cùng tăng 30% **của phần gốc cộng thẳng** |

Phần trăm từ mọi nguồn được cộng lại rồi mới nhân, nên người đã có sẵn phần trăm khác sẽ thấy mức tăng trên panel nhỏ hơn 30%.

## 12. Điểm chưa chắc

- Số của 41 ID ở mục 4.2 đến từ **mô tả tiếng Việt**, không phải cột số. Mô tả khớp cột số ở các cấp có đủ cả hai (ví dụ *Dịch Cân Kinh* cấp 1–5), nên mức tin cậy cao nhưng không tuyệt đối.
- *Thần Thánh Trị Liệu* cấp 1 ghi kháng **1%**, trong khi dãy từ cấp 2 là 4, 6, 8…, có thể gốc là 2%. Giữ đúng 1% như mô tả.
- `UpgradeSkill` cho nhảy thẳng lên cấp cao và chỉ thu phí của cấp đó, vẫn kiểm cấp nhân vật và bậc nghề. Lỗi có từ trước, nhưng có giá trị hơn khi bị động có tác dụng. Chưa đưa vào task.
