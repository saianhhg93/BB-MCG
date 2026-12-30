# TASK `FIX_74`: hiệu ứng kỹ năng trong trận

**Trạng thái:** **ĐÃ DUYỆT** ngày 26/12/2026 (D1–D7 của `PLAN_ANIMATIONS.md`). Làm cả Phần A, B, C một lượt, commit cục bộ theo mục 8 rồi **dừng chờ review**.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 26/12/2026.
**Nền:** HEAD `972340a1`. **Báo cáo:** `.handoff/RESULT_FIX74.md`.
**Không đổi DB, không đổi `.as`, không đổi H5, không tải thêm file.** Nếu thấy phải đổi, dừng và ghi vào báo cáo.

Đường dẫn rút gọn: `dc/` = `internal/domain/combat/`, `ac/` = `internal/application/combat/`.
Mã 6 số như `000403` nghĩa là `2080130000403`.

**File kèm theo, chép nguyên văn, không gõ lại:**

| File trong `.handoff/` | Chép tới | Nội dung |
|---|---|---|
| `FIX74_skill_effects.json` | `ac/effectmap/skill_effects.json` | Bảng ánh xạ: 159 nhóm kỹ năng nghề, 6 hệ, 14 loại |
| `FIX74_effect_catalog.json` | `ac/effectmap/testdata/` | 69 mã được phép dùng, kèm vai trò `unit` / `stage` / `bullet`, số khung, có lặp hay không |
| `FIX74_active_skills.tsv` | `ac/effectmap/testdata/` | 3.456 kỹ năng chủ động xuất từ DB, dùng cho test phủ |

Đã đối chiếu trước khi giao: cả 69 mã có trong kho Flash và trong danh mục H5; đủ 159/159 nhóm nghề; mọi kỹ năng chủ động đều có quy tắc.

## 1. Lỗi cần sửa

| # | Lỗi | Vị trí |
|---|---|---|
| **E1** | Mọi kỹ năng gây sát thương dùng chung `010008`; loại 23, hồi máu, buff không có gì | `ac/skill_adapter.go:31, 72-75, 367` |
| **E2** | Đạn chỉ được tách bước khi đánh **từ 2 mục tiêu khác nhau**. Đánh 1 mục tiêu, đánh nhiều lần, liên kích, phát bắn thêm thì `bullet` nằm chung với đòn đánh. Hiện chưa lộ vì chưa kỹ năng nào có đạn | `dc/playback_rounds.go:8-34, 58-101` |
| **E3** | `gfe` không ai gán. Nếu gán ngay thì nó nằm chung bước với đòn đánh, sai như E2 | `dc/battle.go:306, 361` |
| **E4** | Hồi máu, giải, buff, giảm chỉ số của nghề / pet / Thần Khí chỉ hiện hiệu ứng trên mục tiêu đầu tiên | `dc/class_skill_executor.go:52`, `dc/pet_skill_executor.go:73`, `dc/artifact_skill_executor.go:133` |
| **E5** | Nhánh hồi máu và buff mặc định không gửi hiệu ứng | `dc/turn_executor.go:184, 216` |

## 2. Luật phát trận của client (bắt buộc hiểu trước khi sửa)

`onBattlePlayList` là mảng các **bước**, mỗi bước là mảng hành động chạy song song. Client đặt bộ đếm bằng số hành động của bước, trừ 1 mỗi lần có báo "xong", về 0 thì sang bước sau (`docs/client/view/view/compBattle/BattleStage.as:830`).

1. Hành động có `bid` bình thường báo xong **1** lần. `bid = 11500` **không** tự báo xong.
2. Mỗi trường `bullet`, `gfe`, `gbe` báo xong **thêm 1** lần: `bullet` khi đạn tới đích, `gfe` / `gbe` ngay lập tức.
3. Vì vậy ba trường này chỉ được đi với `bid = 11500`, và mỗi hành động như thế chỉ mang **đúng một** trường. Thừa thì bước sau bị cắt sớm; thiếu thì Flash đứng luôn, vì Flash không có cơ chế tự gỡ như H5.
4. `delay` của hành động **cuối cùng trong bước** hoãn lần báo xong đầu tiên. Bước `gfe` phải có `delay > 0` để giữ cảnh, nếu không đòn đánh chồng lên hình.
5. `sSObj` vẽ lên `sid`, `tSObj` vẽ lên `tid`. Trong hành động do chính mục tiêu thực hiện (bị thương, đứng yên), hiệu ứng phải nằm ở `sSObj`.
6. `gfe` theo toạ độ sân khấu, `hit` theo chân đơn vị. Không đổi chỗ hai loại. Vai trò đã ghi trong `FIX74_effect_catalog.json`.
7. `buffEff` và `backEff` bị cả hai client bỏ qua. Không gửi.

## 3. Phần A: tầng phát trận (`dc/`)

### A1. Trường mới
- `skill.SkillTemplate` (`internal/domain/skill/skill.go`): thêm `GlobalEffID int`, `GlobalEffMS int`.
- `BattleAction`: thêm `GlobalEffMS int` cạnh `GlobalFrontEffID`. `ToDTO` giữ nguyên cách xuất `gfe` (`battle_test.go:268` đang kiểm).

### A2. Tách bước trong `BuildPlaybackRounds`
Đặt code mới ở `dc/playback_effects.go`.

**Khi nào tách:** hành động mở đòn có `BulletID > 0` hoặc `GlobalFrontEffID > 0`, **kể cả khi chỉ có một mục tiêu** hoặc không có hành động bị thương theo sau. Cụm nhiều mục tiêu vẫn gom như hiện nay. Thứ tự bước:

```text
1. Ra chiêu   [bid 7 hoặc 3, sSObj: skill, frontEff, uMp..., tSObj rỗng, delay như cũ]
2. Toàn sân   [sid = tid = người ra chiêu, bid 11500, sSObj {gfe}, tSObj {}, delay = GlobalEffMS]
3. Đạn        [mỗi mục tiêu một hành động bid 11500, sSObj {bullet}]
4. Trúng đòn  [mỗi mục tiêu: hành động bị thương, sSObj có skillEff + hHp + cri]
5. Theo sau   [đứng yên hoặc chết, như hiện nay]
```

- Bước không có dữ liệu thì bỏ.
- Đường một mục tiêu nên dùng lại `buildMultiTargetSkillRounds` với một đoạn, không viết bản thứ hai.
- Trượt: vẫn có bước 1, 2, 3; không có bước 4.
- Đánh nhiều lần, liên kích, phát bắn thêm (`class_skill_damage_heal.go:163`): **mỗi lần đánh có đạn riêng**, bay xong mới trừ máu.
- `gfe` chỉ phát **một lần** cho mỗi (vòng, người ra chiêu, kỹ năng) trong một lần gọi `BuildPlaybackRounds`, kể cả khi pet lặp lại kỹ năng hoặc cụm bị ngắt giữa chừng.
- Sau khi sửa, hàm này **không bao giờ** được trả hành động có `bid` khác 11500 mà mang `bullet`, `gfe` hay `gbe`.
- **Kỹ năng không có đạn và không có `gfe`: danh sách bước, `bid`, `delay`, `sid`, `tid` phải giống hệt trước khi sửa.**

### A3. Gán vào hành động gây sát thương
- `turn_builder.go` và `turn_builder_permille.go`: gán `GlobalFrontEffID` / `GlobalEffMS` ở lần đánh đầu tiên của kỹ năng, **kể cả khi trượt**. Liên kích, phản kích, đánh thường không gán.
- `resolveActionAttackEffect`: đánh thường và phản kích **giữ nguyên** `010008`. Đưa số này thành một hằng duy nhất trong `dc/`, và `ac/` dùng lại hằng đó.
- `turn_builder.go` đã 511 dòng. Chỉ thêm dòng gán, hàm mới đặt ở file riêng.

### A4. Hồi máu, giải, buff, giảm chỉ số (E4, E5)

| Mục tiêu | Khi nào hiện `skillEff` |
|---|---|
| **Cùng phe** (gồm bản thân) | Luôn hiện trên **mọi** mục tiêu được chọn, kể cả đang đầy máu hoặc không có gì để giải |
| **Khác phe** | Chỉ trên mục tiêu thật sự dính (có `buffAdd`, mất MP, mất SP...). Kháng được thì không hiện, giống đòn trượt |

- Hành động mở chiêu của nghề, pet, Thần Khí **không** mang `SkillEffID` nữa. Nó giữ tên chiêu, `FrontEffID`, chi phí, và mang `GlobalFrontEffID`.
- Hiệu ứng từng mục tiêu nằm trong `sSObj.skillEff` của `stateAction`. Mục tiêu cùng phe không có thay đổi nào thì vẫn tạo `stateAction` chỉ chứa `skillEff`.
- Viết **một** hàm chung cho quy tắc trên và gọi ở mọi nơi: `executeClassCleanse`, `executeClassHealCleanse`, `executeClassBuff`, `executeClassBerserkSoul`, `executeClassDrainMP`, `executeClassHeal`, `executeClassRevive`, `executePetSkill`, `executeArtifactSupport`.
- Ngoại lệ: `executeClassGuard` hiện trên **người được đỡ đòn**; `executeClassRandomStrike` hiện trên bản thân một lần, chiêu được chọn sau đó tự có hiệu ứng riêng.
- `executeHealSkill`, `executeBuffOrDebuffSkill`: gán `FrontEffID` và `GlobalFrontEffID` ở hành động đầu. Cùng phe thì gán `SkillEffID` trên từng hành động; khác phe thì thêm `skillEff` vào các hành động do `applySkillBuff` trả về. **Không** thêm bên trong `applySkillBuff`, vì hàm đó còn được gọi sau đòn gây sát thương (`turn_executor.go:174`) và sẽ phát hiệu ứng lần hai.
- Một mục tiêu chỉ nhận **một** `skillEff` cho mỗi lần ra chiêu hỗ trợ.

## 4. Phần B: bộ chọn hiệu ứng (`ac/effectmap/`)

Gói mới, nhúng JSON bằng `go:embed`. API: `Resolve(Input{CodeName, Type, Element, TargetType, TargetNum}) Effects{Front, Hit, Bullet, Global, GlobalMS}`.

**Thứ tự chọn (dừng ở mục đầu tiên khớp):**
1. `skills[code_name]`. Có `elements` thì lấy theo hệ của dòng đó.
2. `elements[hệ]`, chỉ khi loại thuộc {1, 2, 3, 4, 8, 23} và hệ từ 1 đến 6. `area` khi `TargetNum >= 2`, ngược lại `single`. **Chỉ giữ `bullet` khi loại là 2 hoặc 4.**
3. `types[loại]`: `enemy` khi `target_type` thuộc {4, 5, 6, 7, 11}, còn lại là `ally`; ghép với `single` / `area`.
4. Không khớp: loại gây sát thương dùng `010008`, còn lại không có hiệu ứng.

**Hai luật sau khi chọn:**
- `TargetNum < 2` thì bỏ `global`.
- Kỹ năng `kind = 2` (bị động) không gán gì.

**Ghi đè từ DB, theo từng trường:** cột `front_eff_id`, `skill_eff_id`, `bullet_id` lớn hơn 0 thì dùng số đó; bằng 0 thì dùng bảng; **nhỏ hơn 0 thì cố ý không hiện**. `attack_eff_id` chuyển thẳng như cũ, không có trong bảng. Toàn sân chỉ có trong bảng.

**Nối vào** `buildSkillInfoFromGamedata`. `skill_adapter.go` đang 397 dòng, nên bỏ `resolveSkillEffectID` và đặt phần nối ở `ac/skill_effects.go`.

**Lưu ý:**
- Đánh thường lấy kỹ năng 1001 từ DB (`executeAttack`). Dòng đó thuộc `SKILL200043`, bảng đã gán đúng `010008`. **Không đổi dòng này**, nếu đổi thì mọi cú đánh thường đổi theo.
- **Không chọn theo tên hay mô tả lúc chạy.** Trường `name` trong JSON chỉ để người đọc, code không dùng.
- JSON hỏng thì server vẫn chạy bằng mục 4 và ghi một dòng lỗi. Test sẽ chặn việc này trước khi tới người chơi.

## 5. Nội dung bảng (để kiểm khi review)

| Nghề | Đáng chú ý |
|---|---|
| Chiến Binh | *Kinh Nhận Bích Lũy*: khiên toàn sân `000433` + `000032` từng người. *Xung Kích* `000440` |
| Nhạc Công | *Âm Hưởng Cuồng Triều*: nốt nhạc toàn sân `000405` (1,63 giây) + `000312` |
| Danh Y | Hồi máu `010014`, *Phục Sinh* `000318`, *Thần Thánh Phẫn Nộ* `000445` |
| Xạ Thủ | *Phi Vũ* và *Nguyên Tố Xung Kích* theo 6 hệ. *Hải Vương Hống* `000404`, *Vân Phong* `000413`, *Nộ Hỏa* `000416`, *Tinh Hà* `000403` |
| Thợ Săn | *Phấn Lực Đầu Cầu*: đạn `000407`. *Thối Độc* `000409` |
| Hiệp Sĩ | *Nộ Lôi Chiến*: mây sét `000411` + `100017`. *Ám Hồn* `000443` |
| Thần Khí | Đủ 18 kỹ năng chủ động |

Bản có dấu `!` dùng cùng hiệu ứng, thêm vòng tụ lực đỏ `010007` trên người ra chiêu (D4).
Thấy mã nào không hợp mắt thì **ghi vào báo cáo**, không tự đổi bảng.

## 6. Test bắt buộc

**A. Nhịp phát (quan trọng nhất)**

1. Viết hàm test mô phỏng bộ đếm ở mục 2. Mỗi hành động: `bid` khác 11500 tính 1, cộng 1 cho mỗi `bullet`, `gfe`, `gbe` có trong `sSObj` hoặc `tSObj`. **Tổng của mỗi bước phải bằng số hành động của bước**, `bullet` phải có `tid >= 0`, bước `gfe` phải có `delay > 0`.
2. Chạy hàm đó cho **mọi** tổ hợp: {không gì, đạn, `gfe`, đạn + `gfe`} × {1 mục tiêu, 3 mục tiêu} × {trúng, trượt, chết giữa chừng, đang phòng thủ} × {thường, đánh 3 lần, liên kích, phản kích}, cho cả đòn vật lý, phép và đường per-mille.
3. Chạy hàm đó cho từng `ClassSkillMode`, kỹ năng pet (cả `RepeatChance`), Thần Khí, hồi máu, buff, giảm chỉ số, bắt pet, bỏ chạy.
4. `gfe` đúng 1 lần cho một lần ra chiêu 5 mục tiêu, và đứng sau bước ra chiêu, trước bước trúng đòn. `hHp` không bao giờ xuất hiện trước bước đạn của chính nó.
5. **Bất biến:** kỹ năng không có đạn và `gfe` cho kết quả `BuildPlaybackRounds` giống hệt bản trước khi sửa. Tạo file mẫu từ `972340a1` **trước khi** sửa code, lưu vào `testdata/`.

**B. Bộ chọn**

6. Cả 3.456 dòng trong `FIX74_active_skills.tsv` khớp ở mục 1–3, **0 dòng** rơi xuống mục 4. Số dòng mong đợi: `code_name` 1.265, hệ 44, loại 2.147.
7. Mọi mã trong JSON có trong `FIX74_effect_catalog.json`, và đúng chỗ: `hit` / `front` là `unit`, `global` là `stage`, `bullet` là `bullet`. Mã lặp chỉ làm đạn. Mỗi `global` có `global_ms > 0`.
8. Ghi đè DB: số dương thắng bảng, 0 dùng bảng, -1 thì không hiện; từng trường độc lập với nhau.
9. *Phi Vũ* cả 6 hệ ra 6 cặp đạn / trúng đòn khác nhau. *Tấn Tiệp Thủ Hộ* 1 mục tiêu không có `gfe`, bản 10 mục tiêu có. Kỹ năng bị động không có gì. Đánh thường vẫn `010008`.

**C. Hỗ trợ**

10. *Thần Ân Khôi Phục* 4 mục tiêu, 1 người đầy máu: đúng 4 `skillEff`, mỗi người một cái, hành động mở chiêu không có.
11. Giảm chỉ số 3 quái, 1 quái kháng: đúng 2 `skillEff`.
12. Hồi sinh: `skillEff` nằm cùng hành động có `reborn`.

**D. Không đổi trận**

13. Cùng hạt ngẫu nhiên, trước và sau `FIX_74`: máu, MP, SP, buff, người thắng của từng vòng giống nhau. Phần thêm mới không được gọi thêm số ngẫu nhiên.

**Test cũ phải cập nhật theo luật mới, không xoá:** `ac/skill_adapter_test.go` (đang đòi `010008`), `assertPlayable` trong `dc/fix45_playback_test.go` (cho phép `11500` có `gfe`, nên thay bằng hàm ở mục 1), và các test đếm số hành động hỗ trợ. Liệt kê từng chỗ đã đổi trong báo cáo.

Go trên máy này mặc định 32-bit và nhiều gói không build được, nên chạy với `GOARCH=amd64`: `go vet ./...`, `go test ./...`, `-race` cho `dc/` và `ac/`, `make build`. Ghi kết quả thật vào báo cáo.

## 7. Test trong game (Flash và H5, người dùng làm)

- [ ] *Phi Vũ* vài hệ khác nhau: mũi tên bay tới rồi mới trừ máu, màu khác nhau.
- [ ] *Hải Vương Hống*, *Tinh Hà Chấn Động*: hình toàn sân đúng vị trí, hiện một lần, rồi mới trừ máu.
- [ ] *Thần Ân Khôi Phục* trong nhóm: mọi người được hồi đều có hiệu ứng.
- [ ] *Phấn Lực Đầu Cầu* có liên kích: không giật, không mất bước.
- [ ] Chiêu có dấu `!`: có vòng đỏ dưới người ra chiêu.
- [ ] Pet và quái dùng kỹ năng: không còn chỉ một hình chém xanh.
- [ ] Tự động đánh 10 trận: không trận nào đứng hình, không bị hết giờ sớm.
- [ ] Tắt hiệu ứng trong cài đặt: trận vẫn chạy bình thường.
- [ ] Xem lại trận và đấu pet: phát hết, không kẹt.
- [ ] Thử chung bảng của `FIX_60` (`RESULT_FIX60.md` mục 6), hiện vẫn chưa đánh dấu.

## 8. Thứ tự và ràng buộc

**Commit cục bộ, mỗi phần có test riêng đạt:** A1–A3 → A4 → B → tài liệu. Phần A phải xong trước B, vì bật bảng ánh xạ khi chưa tách đạn sẽ làm lệch nhịp trận. **Không `git push`.** Không đưa `.handoff/` vào commit. Xong thì dừng chờ review.

- Không chú thích trong thân file `.go`, chỉ ghi chú ở đầu file. File mới dưới 400 dòng.
- Không thêm hàm nào vào `quietMethods`.
- Không ghi dữ liệu người chơi thật để test.
- Tài liệu:
  - `docs/memory/battle-combat.md`, mục *Battle Animation Effects*: viết lại theo mục 2 và 4. Bản hiện tại nói tới bảng `data_tbl_skill_effect`, file `battle_effect.go` và dải mã `3000001`–`3005999`, **đều không có thật hoặc không dùng được**. Ghi rõ bảng ánh xạ là thiết kế của BB-MCG, không phải dữ liệu gốc.
  - `docs/CHANGELOG_FIXES.md`: thêm một dòng.

## 9. Ngoài phạm vi

- Bảng chi tiết cho từng kỹ năng pet, quái; hiệu ứng toàn sân của boss; độc / cháy mỗi lượt; chữ bắt pet `010010` / `010011`: `FIX_75`.
- Hình Hồn Pet trên H5, chỉnh hiệu ứng theo ý người dùng: `FIX_76`.
- Không dùng `000463`, `000464`, `000465` (D5).
- Đánh thường khác nhau theo nghề hoặc vũ khí: chưa xếp cụm.
