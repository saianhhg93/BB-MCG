# TASK `FIX_75`: hiệu ứng pet, quái, boss, độc / cháy, bắt pet, gom đợt đánh

**Trạng thái:** **ĐÃ DUYỆT** ngày 26/12/2026, gồm cả Phần A đến E, với **D1 = a**. Làm trọn bộ một lượt, commit cục bộ theo mục 10 rồi **dừng chờ review**.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 26/12/2026.
**Nền:** HEAD `07e403a3`. **Báo cáo:** `.handoff/RESULT_FIX75.md`.
**Không đổi DB, không đổi `.as`, không đổi H5, không tải thêm file.** Nếu thấy phải đổi, dừng và ghi vào báo cáo.

Đường dẫn rút gọn: `dc/` = `internal/domain/combat/`, `ac/` = `internal/application/combat/`.
Mã 6 số như `000403` nghĩa là `2080130000403`.

## 0. Quyết định của người dùng

### D1. Cho chiêu giảm chỉ số của quái hoạt động tới mức nào?

**Đã chốt: phương án a.** Chỉ sửa 40 chiêu thuần giảm chỉ số. Không làm phần thêm của phương án b.

Quái có 279 kỹ năng kèm buff. Chỉ 85 kỹ năng cho đúng trạng thái khống chế hoặc độc. Phần còn lại không có tác dụng, chỉ hiện biểu tượng, hoặc ra sai trạng thái. 36 chiêu ghi trong `REVIEW_FIX74.md` là một phần của lỗi này.

| Phương án | Sửa | Ảnh hưởng |
|---|---|---|
| **a (đã chốt)** | 40 chiêu **thuần giảm chỉ số** nhắm vào người chơi | 36 loại quái đang có trên bản đồ hoặc trong NPC, 35 loại là boss, cấp 25 tới 135. Boss khó hơn |
| b | a + 69 chiêu gây sát thương có kèm giảm chỉ số + 81 chiêu quái tự tăng sức | Khó hơn nhiều và lan ra nhiều quái. Ví dụ có chiêu tăng 330% phòng ngự |
| c | Không sửa | Giữ độ khó hiện tại, 40 chiêu vẫn không có tác dụng |

Lý do: đúng phạm vi đã nêu và dễ kiểm trong game. Phần còn lại của **b** nếu làm sẽ là một cụm riêng, sau khi thấy boss khó lên bao nhiêu.

Ví dụ về độ khó sẽ tăng (số lấy từ DB):

| Boss | Chiêu | Tác dụng |
|---|---|---|
| Thánh Long (30) | *Thiên Ma Cuồng Vũ* | 50% gây hôn mê, 10 mục tiêu, 2 lượt |
| Ác Ma Thủ Lĩnh (100) | *Hắc Sắc Thương Khung* | như trên |
| Tiên Phong Long Tộc (89), Phù Chú Vương (100) | *Tuyệt Đối Linh Độ* | 100% khống chế 1 người, 2 lượt |
| Hiền Triết Trúc Lâm (86) | *Như Mộc Xuân Phong* | 100% giảm 50% công, 10 mục tiêu, 2 lượt |
| Ác Ma Thượng Cổ (70) | *Nhân Diệt* | 50% mất 10% HP mỗi lượt, 10 mục tiêu, 3 lượt |
| Gấu Trúc Vương (55) | *Điệp Khúc Miên Hoa* | 64% giảm 92% công vật lý, 4 mục tiêu, 4 lượt |

12 trong 40 chiêu là khống chế (mất lượt). Chỉ số Kháng Debuff của người chơi sẽ được tính.

## 1. File kèm theo, chép nguyên văn, không gõ lại

| File trong `.handoff/` | Chép tới | Nội dung |
|---|---|---|
| `FIX75_skill_effects.json` | đè lên `ac/effectmap/skill_effects.json` | 650 nhóm kỹ năng: 159 nhóm nghề của `FIX_74` giữ nguyên + 491 nhóm pet, quái, boss, vật phẩm. Thêm hai mục mới `ticks` và `catch` |
| `FIX75_effect_catalog.json` | `ac/effectmap/testdata/`, thay `FIX74_effect_catalog.json` | 81 mã được phép dùng (69 cũ + 12 mới) |

SHA-256:
```text
3c0781c23057b60aaf7acef9959b77c2b923eed5bc3962485fed14c3f5d39416  FIX75_skill_effects.json
213c0c92b4cec3aea0b30de02cfd864471a94a665b8eb7e7e36c32ea3b6fbdc1  FIX75_effect_catalog.json
```

Đã kiểm trước khi giao: mọi `code_name` có thật trong 3.456 kỹ năng chủ động; mọi mã có trong danh mục H5; đúng vai trò; mã lặp chỉ làm đạn. Test hiện có của `effectmap` chạy đạt với hai file này sau khi đổi số đếm mong đợi (mục B).

## 2. Lỗi cần sửa

| # | Lỗi | Vị trí |
|---|---|---|
| **G1** | Chiêu nhiều mục tiêu × nhiều lần đánh phát hết các lần của mục tiêu 1 rồi mới tới mục tiêu 2. Ước tính *Liên Trảm Chữ Thập* (5 × 2) từ 4,3 lên 31,4 giây, *Phong Bạo Đao Kiếm* (10 × 4) từ 4,7 lên 32,7 giây | `dc/playback_rounds.go:58-130` |
| **G2** | Pet, quái, boss chỉ có hiệu ứng theo loại, chưa theo từng chiêu | `ac/effectmap/skill_effects.json` |
| **G3** | Mất máu do độc, cháy, chảy máu không có hình | `dc/turn_start.go` (`beginActorTurn`) |
| **G4** | Bắt pet không có chữ thành công / thất bại | `dc/pet_actions.go:34` |
| **G5** | Chiêu giảm chỉ số của quái không có tác dụng | `ac/skill_adapter.go:104-163`, `dc/skill_buffs.go` (`applySkillBuff`) |

**Luật phát trận ở mục 2 của `TASK_FIX74.md` vẫn áp dụng nguyên vẹn.** Tổng số lần báo xong của mỗi bước phải bằng số hành động của bước.

## 3. Phần A: gom theo đợt đánh (G1)

**Kết quả cần có** cho chiêu 2 mục tiêu × 2 lần đánh:

```text
Đợt 1:  ra chiêu → [toàn sân, một lần cho cả chiêu] → đạn tới T1, T2 → T1, T2 cùng bị thương → theo sau
Đợt 2:  ra chiêu → đạn tới T1, T2 → T1, T2 cùng bị thương → theo sau
```

- Thêm `HitIndex int` vào `BattleAction`, gán trong vòng lặp lần đánh ở `turn_builder.go` và `turn_builder_permille.go`. Trường này **chỉ dùng nội bộ**, không xuất ra `ToDTO`.
- Tên chiêu chỉ có ở lần đánh đầu, nên việc so `SkillName` hiện nay làm đứt cụm từ lần thứ hai. Đợt sau được phép có `SkillName` rỗng, nhưng hai chiêu khác nhau không được gom chung.
- `collectMultiTargetSkillCluster`: lấy cả dãy đoạn liền nhau của cùng người ra chiêu, cùng vòng, cùng kỹ năng, rồi chia đợt:

```text
đợt(đoạn) = max(HitIndex, đợt cuối cùng của mục tiêu đó + 1)
```

Mục tiêu chưa xuất hiện thì lấy `HitIndex`. Phát các đợt theo thứ tự tăng dần, trong một đợt giữ thứ tự gốc.

- Công thức trên bảo đảm hai điều, phải có test: **một đơn vị không xuất hiện hai lần trong cùng bước bị thương**, và **HP hiển thị của mỗi mục tiêu đi đúng thứ tự đã tính**. Trường hợp dễ sai: T1 chết giữa chừng, lần đánh thừa chuyển sang T3 trước khi tới lượt chính của T3 (`turn_builder.go:71`).
- Chiêu một mục tiêu đánh nhiều lần, kể cả đổi mục tiêu khi mục tiêu cũ chết (*Đồ Long Thức*), vẫn phát **lần lượt** vì `HitIndex` khác nhau. Không biến nó thành đòn diện rộng.
- Có hành động khác chen giữa (phản kích, phản đòn, nổ khi chết, liên kích) thì cụm dừng tại đó. Phần sau gom riêng. Không đảo hành động qua chỗ ngắt.
- Trạng thái của người ra chiêu (`uMp`, tên chiêu, `frontEff`): chỉ ở đợt 1. Nếu các đoạn mang giá trị khác nhau thì giá trị cuối phải được giữ.
- `gfe` vẫn chỉ phát một lần cho cả chiêu.
- **Chỉ sắp xếp lại lúc phát.** Không đổi vòng lặp tính sát thương, không đổi thứ tự gọi số ngẫu nhiên.
- Áp dụng cho cả chiêu có và không có đạn / `gfe`.

`dc/playback_rounds.go` đang 310 dòng. Đặt phần chia đợt ở `dc/playback_waves.go`.

**Sửa tài liệu.** Trong `docs/memory/battle-combat.md`, thay câu *"Skills with neither bullet nor global effect follow the exact legacy playback sequence…"* bằng:

> Multi-target, multi-hit skills play in waves: hit 1 of every target, then hit 2, and so on. Each wave has one cast step, one bullet step and one hurt step, and a unit appears at most once per hurt step. A single-target chain that moves to a new target after a kill stays sequential. Every other skill with neither bullet nor global effect keeps the legacy playback sequence (verified by `testdata/fix74_playback_invariance_baseline.json`).

## 4. Phần B: bảng pet, quái, boss (G2)

- Chép hai file ở mục 1. Bộ chọn giữ nguyên thứ tự `code_name` → hệ → loại → mặc định.
- Không thêm so khớp theo tên lúc chạy. Tên chỉ được dùng một lần khi dựng bảng này.
- Sửa số mong đợi trong `effectmap_test.go`: `code_name` **2.140**, hệ **7**, loại **1.309**, mặc định **0**.
- `000403`, `000404`, `000405`, `000411`, `000413`, `000416` nay cũng dùng cho **28 nhóm chiêu diện rộng của boss** (từ 5 mục tiêu trở lên). Có boss là chủ chiêu; quái thường dùng chung chiêu đó cũng hiện.
- Hai nhóm cố ý để mặc định: `SKILL494101` *Công Kích Chưa Rõ* và nhóm có `code_name` rỗng.

Chủ đề chính, để kiểm khi review:

| Chủ đề | Một mục tiêu / diện rộng | Toàn sân (boss) | Ví dụ |
|---|---|---|---|
| Lửa | `000420` / `000414` | `000416` | *Hủy Diệt Liệt Viêm*, *Hơi Thở Lửa* (có đạn) |
| Băng, nước | `000427` / `000429`, `000415` / `000430` | `000404` | *Thiên Thủy Ngưng Băng*, *Sóng Gầm* |
| Sét | `100017` / `000325` | `000411` | *Lôi Đình Liệt Thiểm* |
| Gió | `000418` | `000413` | *Phong Thần Bạo Nộ* (có đạn) |
| Đất, cây | `000425`, `000334` / `000406` | không | *Gaia Chi Nộ*, *Trúc Lâm Sơ Ảnh* |
| Hồn, bóng tối | `000443`, `000444`, `000419` / `000432` | `000403` | *Ma Thần Khiếu Thiên* |
| Độc, máu | `000409`, `000441` | không | *Khủng Bố Độc Vân*, *Hấp Huyết* |
| Chém, đâm, đập | `010001`, `000320`, `000447`, `000440` | không | *Hoành Tảo* |
| Hồi máu, khiên, tăng sức | `010014` / `000450`, `000032` / `010015`, `010012` | không | *Thần Trạch*, *Siêu Cấp Hộ Thuẫn* |

Đây là thiết kế của BB-MCG, không phải dữ liệu gốc. Thấy mã không hợp mắt thì ghi vào báo cáo, không tự đổi bảng.

## 5. Phần C: độc, cháy, chảy máu (G3)

Mục `ticks` trong JSON: `buffs[id buff]` → `status[trạng thái]` → `default`.

| Nguồn mất máu | Mã |
|---|---|
| Độc | `000409` |
| Cháy | `000420` |
| Chảy máu (*Lưu Huyết*, *Gai Hút Máu*, *Truy Hồn Châm*) | `000441` |
| Vài buff riêng: băng, nước, gió, bóng tối, 6 hệ của Xạ Thủ | theo bảng |
| Còn lại | `000008` |

- `effectmap` thêm `TickEffect(buffID, status int) int`. `dc/` không được import `ac/`, nên gán sẵn mã vào `BuffSpec` (trường mới `TickEffID`) hoặc `StatusEffect` lúc dựng ở `ac/`. Rà mọi nơi tạo `BuffSpec` có mất máu, gồm hồ sơ nghề, pet và Thần Khí. Trạng thái không có `BuffSpec` thì chọn theo loại.
- `ProcessTurnStart` ghi nhận nguồn trừ **nhiều máu nhất** trong lượt vào `TurnStartResult`. Bằng nhau thì lấy nguồn đứng trước.
- `beginActorTurn` thêm `skillEff` vào `SourceState` của `dotAction`. **Mỗi lượt tối đa một hiệu ứng**, trong đúng hành động có `hHp`.
- Không hiện khi được miễn sát thương, được cứu khỏi chết, hoặc chỉ mất MP.
- Đơn vị chết vì độc vẫn hiện hiệu ứng trước bước chết.
- Không đổi lượng máu mất, thời hạn hay số lần gọi ngẫu nhiên.

## 6. Phần D: chữ bắt pet (G4)

Mục `catch` trong JSON: thành công `010010`, thất bại `010011`. Gán vào `SkillEffID` của hành động bắt trong `buildCatchActions`, vẽ trên con quái.

| Kết quả | Hiện |
|---|---|
| Thành công | `010010` |
| Thất bại, `rate >= 0` | `010011` |
| `rate = -1` (không bắt được, cấp quá cao, túi đầy, lỗi lưu) | **Không hiện chữ.** Người chơi đã có thông báo riêng nêu lý do |
| Mục tiêu không hợp lệ | Không hiện |

- Giữ nguyên `catchF`, `BehaviorID = 10160` và thứ tự hành động.
- Mỗi hình dài khoảng 0,71 giây; quái mờ dần trong 1 giây ngay sau đó (`CreatureView.as:9528`). Nếu trong game chữ thành công bị mờ quá nhanh, **ghi vào báo cáo**, khi đó mới chuyển sang vẽ trên người bắt bằng `FrontEffID`.
- Hai mã nằm trong JSON, không viết cứng trong `ac/`. `dc/` nhận qua `CatchResult` hoặc cách tương đương.

## 7. Phần E: chiêu giảm chỉ số của quái (G5), theo **D1 = a**

**Nguyên nhân.** Nhánh mặc định đoán trạng thái bằng từ khoá trong tên và mô tả (`resolveBuffStatusEffect`). *"Hôn mê"*, *"giảm 50% công kích"*, *"mất 10% HP mỗi lượt"* không có từ khoá khớp nên bị bỏ. Câu có chữ *"phòng ngự"* bị hiểu là `StatusDefence`, mà trạng thái này chỉ có biểu tượng, không có tác dụng.

Bảng buff đã có đủ số liệu, và `buildBuffSpec` (`ac/pet_buff_spec.go`) đã đọc được, nhưng hiện chỉ pet và nghề dùng.

**Cách sửa:**
1. `SkillInfo` thêm `CreatureDebuff *BuffSpec`. Chỉ dựng khi **đủ** các điều kiện: loại **6**, nhắm vào địch, có dòng buff, `buildBuffSpec` ra spec `Harmful` có tác dụng thật (trạng thái, chỉ số, mất máu / MP, khiêu khích hoặc cấm hồi máu), **và** trạng thái cũ khác trạng thái của spec hoặc spec không có trạng thái.
2. Trong `executeBuffOrDebuffSkill`: người ra chiêu là quái (không phải nhân vật, không phải pet) và có `CreatureDebuff` thì, với từng mục tiêu còn sống, gọi `debuffLandsOn`, `newBuffEffect`, `addShownEffect`. Mọi trường hợp khác giữ đường cũ.
3. `debuffLandsOn` nhận tỉ lệ theo **phần trăm**, còn `info.BuffRate` là **phân số** từ 0 tới 1. Phải nhân 100. Giữ quy tắc tỉ lệ <= 0 nghĩa là 100%.
4. Mỗi mục tiêu tung riêng. Kháng được thì không có `skillEff`, đúng luật A4 của `FIX_74`.

**Không nằm trong 40 chiêu, giữ nguyên:**

| Kỹ năng | Lý do |
|---|---|
| 3990 *Hắc Thủ Ấn*, 4894 *Minh Hỏa* | Buff 1359, 1636 và mô tả chiêu đều rỗng. Không đoán số |
| 3984 *Cổ Độc* | Buff 1360 rỗng, đang gây độc 5%. Giữ nguyên |
| 6903 *Trảm Linh* | *Khắc Ấn Linh Hồn* chỉ là dấu cho pet khác dùng |
| 2845 *Kích Trạng Loạn Tâm* | Không lỗi. DB ghi tỉ lệ 5% nên 3 lần thử không trúng là bình thường |

Vậy trong 36 chiêu của `REVIEW_FIX74.md`: **33 chiêu là lỗi và được sửa**, 2 chiêu thiếu dữ liệu, 1 chiêu không lỗi. 7 chiêu còn lại trong số 40 là loại chỉ hiện biểu tượng: 2078, 2081, 2082, 2087 *Thích Đạp Chi Âm*, 3334 *Linh Hồn Bì Bại*, 4744 *Khóa Mục Tiêu*, 7011 *Tứ Phương Khiếp Đảm*.

## 8. Test bắt buộc

**A. Đợt đánh**
1. Hàm kiểm nhịp của `FIX_74` chạy cho 2 × 2, 5 × 2, 10 × 4, mỗi loại có và không có đạn, có và không có `gfe`; đường thường và per-mille.
2. 2 × 2 có đạn: đúng 2 bước ra chiêu, 2 bước đạn (2 viên mỗi bước), 2 bước bị thương. `gfe` 1 lần.
3. T1 chết ở lần 2, lần 3 chuyển sang T3 trước lượt chính của T3: HP của T3 không bao giờ tăng lại, T3 không có hai lần trong một bước.
4. *Đồ Long Thức* giết mục tiêu giữa chuỗi: vẫn lần lượt.
5. Trượt một mục tiêu ở đợt 1, trúng ở đợt 2. Có phản kích hoặc nổ khi chết chen giữa.
6. HP, MP hiển thị cuối cùng của mọi đơn vị giống trước khi sửa. `fix74_playback_invariance_baseline.json` **không đổi một byte**.

**B. Bảng**

7. Bốn số đếm ở mục 4. Mọi mã trong `skills`, `elements`, `types`, `ticks`, `catch` có trong danh mục 81 mã và đúng vai trò. 159 nhóm nghề cho kết quả giống bảng cũ.
8. Mọi `code_name` trong JSON có trong `FIX74_active_skills.tsv`.

**C, D. Mất máu và bắt pet**

9. Độc, cháy, chảy máu, buff khác: đúng mã, đúng một `skillEff`. Hai nguồn cùng lúc: lấy nguồn lớn hơn. Miễn sát thương, được cứu, chỉ mất MP: không có.
10. Bắt pet: 4 dòng ở mục 6. Cập nhật thêm `catch_feedback_fix65_part_c_test.go`, không xoá điều kiện cũ.

**E. Giảm chỉ số**

11. Test theo bảng cho cả 40 chiêu, dữ liệu mẫu lấy từ dòng DB thật: ép trúng thì mục tiêu có đúng trạng thái, chỉ số giảm hoặc mất máu đúng số.
12. Kháng Debuff làm giảm tỉ lệ. Tỉ lệ 50% cho khoảng 50%, để bắt lỗi quên nhân 100. 10 mục tiêu tung riêng.
13. Hôn mê: bị đánh thì tỉnh. Hết hạn thì gỡ biểu tượng.
14. 5 kỹ năng giữ nguyên không đổi hành vi. Nhân vật và pet dùng cùng kỹ năng không đổi hành vi.

**Không đổi trận:** với A–D, cùng hạt ngẫu nhiên, HP / MP / SP / buff / người thắng / số lần gọi ngẫu nhiên giống `07e403a3`. Với E, chỉ 40 chiêu trên được khác. Từ Go 1.24, `rand.Seed` không có tác dụng nếu thiếu `GODEBUG=randseednop=0`; thiếu biến này thì phép so sánh vô nghĩa.

Chạy với `GOARCH=amd64`: `go vet ./...`, `go test ./...`, `-race` cho `dc/` và `ac/`, `make build`. Ghi kết quả thật vào báo cáo.

## 9. Test trong game (Flash và H5, người dùng làm)

- [ ] Vài pet khác nhau, mỗi con một trận: mỗi chiêu có hình riêng.
- [ ] Một boss có chiêu diện rộng: cảnh toàn sân hiện một lần, đúng vị trí, rồi mới trừ máu.
- [ ] Chiêu nhiều mục tiêu, nhiều lần đánh (nếu gặp): các mục tiêu trúng cùng lúc theo từng đợt.
- [ ] Trúng độc 3 lượt: mỗi lượt có khói độc khi mất máu. Chảy máu có hình khác.
- [ ] Bắt pet thành công và thất bại: đúng chữ, chữ thành công đọc kịp trước khi quái mờ đi.
- [ ] Bắt khi túi pet đầy: chỉ có thông báo, không có chữ thất bại.
- [ ] Đánh Thánh Long (30) và Gấu Trúc Vương (55), ghi lại boss có khó quá không.
- [ ] Tự động đánh 10 trận: không đứng hình, không hết giờ sớm.

## 10. Thứ tự và ràng buộc

**Commit cục bộ, mỗi phần có test riêng đạt:** A → B → C → D → E → tài liệu. **Không `git push`.** Không đưa `.handoff/` vào commit. Xong thì dừng chờ review.

- Không chú thích trong thân file `.go`, chỉ ghi chú ở đầu file. File mới dưới 400 dòng. `turn_builder.go` (505), `turn_executor.go` (585) và `battle.go` (1.181) chỉ thêm dòng gán hoặc lời gọi; hàm mới đặt ở file riêng.
- Không thêm hàm nào vào `quietMethods`. Không ghi dữ liệu người chơi thật để test.
- Tài liệu: `docs/memory/battle-combat.md` (đoạn ở mục 3, số nhóm trong bảng, `ticks`, `catch`, giảm chỉ số của quái) và một dòng trong `docs/CHANGELOG_FIXES.md`.

## 11. Ngoài phạm vi

- Chiêu gây sát thương kèm giảm chỉ số và chiêu tự tăng sức của quái (phương án b của D1).
- Hình Hồn Pet trên H5, chỉnh hiệu ứng theo ý người dùng: `FIX_76`.
- Thưởng nhiệm vụ vòng và treo thưởng: `FIX_77`.
- Không dùng `000463`, `000464`, `000465`.
