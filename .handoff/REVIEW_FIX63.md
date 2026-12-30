# REVIEW `FIX_63`, bản sửa Đợt 2 (`R1`, `R2`, `N4`–`N6`)

**Kết luận: PASS.** Toàn bộ `FIX_63` (`ba6e37f5..f2fc5f91`) đạt, được phép push sau khi test nhanh trong game.
**Phạm vi:** `f8449821..f2fc5f91`. **Reviewer:** Claude, 25/12/2026. Không sửa code, không push. Chưa kiểm trong game.

## Kiểm chứng tự chạy lại

| Kiểm tra | Kết quả |
|---|---|
| `go test ./...` | 155 package ok, 0 lỗi |
| `go vet ./...` | Sạch |
| `-race`: `domain/combat`, `application/{combat,skillgem,item}` | 4/4 ok, không có data race |
| Test chuỗi nguyên tố (`R2`) | 300/300 đạt |
| `books_db.json` so với DB (tên, cấp, nghề) | 4934/4934 kỹ năng, 0 lệch |
| Đường học, 199 sách, code cũ so với code mới | Chỉ 1415 đổi (3430 → 3422) |

## Từng mục

- **`R1`: đạt.**
  - `applyPetClassPassives` dùng chung cho lúc vào trận và `ResolveBattlePetSelection`. Mỗi lần chọn pet tạo đối tượng mới nên không cộng dồn.
  - `ApplyPetPairPassive` chỉ gọi sau khi pet đã vào trận thành công, có cờ chặn áp lần hai. `domain/combat` không gọi repository.
  - Buff trong trận tính trên bản sao, nên áp *Phát Hỷ Thuật* giữa trận không chốt nhầm buff tạm vào chỉ số gốc.
  - Test đi qua `ProcessRound` thật, đủ 4 ca, kiểm cả `EffStats`.
- **`R2`: đạt.** Đã loại bạo kích và tăng lên 2000 lượt.
- **`N4`: đạt.** 7 sách ở đường gem khớp server thật.
- **`N5`: đạt.** Dùng phép nhân số nguyên.
- **`N6`: đạt.** Changelog và tài liệu đã ghi mọi nguồn `FinalDebuffResiRate`.

## Ghi chú, không chặn

- **`N8`:** `char_books_baseline.json` đổi 131 dòng, không chỉ 7 sách như câu ở `N4` của RESULT (câu đó chỉ nói về `books_baseline.json`). Đây là do dữ liệu mẫu cũ thiếu kỹ năng, không phải đổi hành vi: code cũ chạy trên dữ liệu đầy đủ cho cùng kết quả, trừ 1415.

---

# REVIEW `FIX_63`, Đợt 2 (C, E, F)

**Kết luận: NEED REVISION.** Hai mục phải sửa, đều nhỏ: `R1` (pet gọi ra giữa trận mất bị động) và `R2` (test mới chập chờn khoảng 20%). Phần còn lại đạt.
**Phạm vi:** `7ecd7c2a..f8449821` (`757cd038`, `cf299c0a`, `f8449821`). **Reviewer:** Claude, 25/12/2026. Không sửa code, không push. Chưa kiểm trong game.

## 1. Kiểm chứng tự chạy lại

| Kiểm tra | Kết quả |
|---|---|
| `go test ./...` | 155 package ok trong lần chạy này, nhưng xem `R2` |
| `go vet ./...`, `gofmt` | Sạch |
| `-race`, 6 package | 5/6 ok. `domain/combat` trượt vì `R2`; bỏ riêng test đó ra thì ok. Không có data race |
| Test `FIX_63` ở `application/{combat,skillgem,item,classpassive}`, lặp 30 lần | Ổn định |
| 112 ID so với số đọc lại từ mô tả trong DB (test tạm, ngoài repo) | 0 lệch |
| 199 sách ở đường gem, 4934 kỹ năng thật từ DB, code cũ so với code mới, 60 lượt | Chỉ 1415, 7251, 7252 đổi; 1419 hết dao động |

## 2. Phải sửa

### `R1`: pet gọi ra hoặc đổi giữa trận không được hưởng bị động

`applyBattleClassPassives` chỉ chạy một lần trước `battle.Start()`. Pet thay thế đi đường khác: `command_parse.go` gọi `ResolveBattlePetSelection` (`internal/application/combat/service.go`), rồi `executePet` (`turn_executor.go`) đưa thẳng vào trận.

Đo bằng test tạm, chủ có kháng debuff cho pet 50 và *Phát Hỷ Thuật* 40%:

| Tình huống | Kết quả |
|---|---|
| Pet có mặt từ đầu trận | Kháng 50, công của thợ săn 192 → 268 |
| Đổi sang pet khác giữa trận | Pet mới **kháng 0** |
| Vào trận không có pet, rồi gọi pet | Pet **kháng 0**; công thợ săn đã chốt ở 192 từ đầu trận |

**Cách sửa:**
- **Kháng debuff:** cộng `PetDebuffResist` ngay trong `ResolveBattlePetSelection`, dùng chung một hàm với lúc vào trận, để mỗi pet được cộng đúng một lần.
- ***Phát Hỷ Thuật*** (người dùng đã chốt 25/12/2026)**:** nếu thợ săn vào trận chưa có pet, áp khi pet của mình ra trận lần đầu. Chỉ áp một lần, giữ đến hết trận kể cả khi pet bị thu về hoặc chết (giống cách đang chạy khi pet có mặt từ đầu). Logic đặt ở tệp riêng, không gọi repository từ `internal/domain/combat`.
- **Test:** đổi pet; gọi pet khi vào trận tay không; thu về rồi gọi lại không cộng dồn; lệnh gọi pet thất bại thì không áp. Kiểm cả `EffStats`.

### `R2`: `TestFIX63E_ElementChain3423BoostsDamageBy1_5x` chập chờn

Trượt **12/60** lần chạy thường, và trượt cả trong lần chạy `-race`. `newFixedTP` chỉ cố định `tp.rng`, còn `damage.go` dùng `rand` toàn cục cho bạo kích và dao động ±10%. Chuỗi nguyên tố cộng 20% bạo kích, nên trung bình của 400 lần dao động vượt sai số ±0,02. Logic +45% vẫn **đúng**.

**Cách sửa:** đặt `target.ResiCriticalPct = 100` để loại bạo kích và tăng `trials` lên 2000. Đã thử ngoài repo: 200/200 lần đạt. RESULT cần ghi kết quả chạy lặp của test này.

## 3. Đạt

- **`N1`:** RESULT đã nêu đúng nguyên nhân là phép kẹp HP, không còn gọi là lỗi có sẵn.
- **`N2b`:** `expected_112.json` đủ 112 ID; test so số lượng và giá trị của `Flat`, `Percent`, `Float`, và đòi `FinalAdds` rỗng. *Phát Hỷ Thuật* và ba bộ về pet mong đợi rỗng.
- **Phần C:** 7251 → 3422 / nghề 2; 7252 → 3423 / nghề 4; 1415 → 3422 cấp 1 ở cả đường học và đường gem. Gem `sid ≤ 0` bị bỏ qua ngay khi đọc. Tie-break chọn 1419 → 3424, không đổi sách khác.
- **Phần E:**
  - Ba hàm trúng debuff dùng chung `debuffLandsOn`. *Thần Hựu* 4786–4788 cho 5/7/10 qua `magicweapon` → `FinalDebuffResiRate` → `Participant`.
  - 3423 nhân 1,5 vào mức thưởng (30 → 45); tỉ lệ 50% và +20 bạo kích giữ nguyên.
  - *Phát Hỷ Thuật* chạy ở PvE, đội, PvP và PvP đội, có đồng bộ `EffStats`, trừ trường hợp ở `R1`.
  - `MaxComboChance = 0.30`. Tệp mới không quá 400 dòng; `encounter.go` chỉ thêm 3 dòng.
- **Phần F:**
  - Điểm bắt pet được cộng sau các điều kiện chặn và trước khi kẹp 95.
  - EXP pet nhân sau sách luyện cấp, tính theo từng chủ khi đánh đội.
  - Kháng debuff chỉ vào pet của chủ, trừ trường hợp ở `R1`.
- **Tài liệu:** đủ 4 tệp của mục 11. Không sửa DB, seed, XML hay `.as`.

## 4. Ghi chú, không chặn

- **`N4`: dữ liệu mẫu sách thiếu 1711 kỹ năng** (3223 so với 4934). Vì vậy `books_baseline.json` ghi `Sid 0` cho 7 sách 1727, 2400, 2408–2412, trong khi server thật tìm ra kỹ năng. Đối chiếu với dữ liệu đầy đủ cho thấy 7 sách này không đổi, nên không có lỗi. Nên bổ sung các kỹ năng trùng tên khi sửa `R1`, `R2`.
- **`N5`: EXP pet cấp 7 (+17%) hụt 1 điểm** ở 94/100000 giá trị do làm tròn số thực. Không đáng kể; dùng `scaled * (100 + pct) / 100` là hết.
- **`N6`: changelog mới chỉ nhắc *Thần Hựu*.** Thật ra **mọi** nguồn cộng vào `FinalDebuffResiRate` đều bắt đầu có tác dụng trong trận, không riêng *Thần Hựu*. Nên ghi thêm một câu.
- **`N7`: đấu pet (`pet_duel.go`) không áp kháng debuff của *Kích Trí Thuật*.** TASK không nêu chế độ này, nên giữ nguyên.

## 5. Bước tiếp

Gemini sửa `R1`, `R2` kèm `N4`–`N6`, rồi review lại phần sửa. **Chưa nên push** trước đó.

---

# REVIEW `FIX_63`, Đợt 1 (A, B, D)

**Kết luận: PASS.** Không có mục nào phải sửa trước khi chạy Đợt 2.
**Phạm vi:** `ba6e37f5..7ecd7c2a` (`6f3ade25`, `428f92dc`, `7ecd7c2a`). **Reviewer:** Claude, 25/12/2026. Không sửa code, không push.

## 1. Kiểm chứng tự chạy lại

| Kiểm tra | Kết quả |
|---|---|
| `go test ./...` | 155 package ok, 0 lỗi |
| `go vet ./...` | Sạch |
| `-race` trên 11 package đã sửa | 11/11 ok |
| `testdata/passives_db.json` so với DB đang chạy | 122 kỹ năng, 119 buff, 0 dòng lệch |
| 112 ID: kết quả của provider so với số đọc lại từ mô tả buff trong DB (test tạm, ngoài repo) | **0 lệch** |
| Phụ lục trong `testdata/` so với `.handoff/FIX62_SKILL_IDS.md` | Giống hệt |

Chưa kiểm trong game; phần đó theo bảng nghiệm thu mục 11 của TASK.

## 2. Phần A: đạt

- Đủ 112 ID của 13 bộ, đúng cả các chỗ đảo thứ tự (1788, 2177/2176, 1977…1989). Không nội suy.
- Gom theo `code_name`, lấy cấp cao nhất. Cấp cao nhất là kỹ năng chủ động thì không cộng (3430/3431, 3432/3433).
- Prop 15/16 xử lý trong package mới; `CommonFeaturePropToStat` không đổi. Buff được chép ra trước khi sửa, nên dữ liệu dùng chung không bị ghi đè.
- 3423: +10% công ma pháp, −10% HP, bạo kích +50, không có phản kích.
- *Phát Hỷ Thuật* và ba bộ về pet trả 0. 4817, 3102, 3112, 3948 không bị cộng.
- `main.go` đăng ký provider sau cả `skillService` và `skillGemService`.
- `CurrentHP` được kẹp ở panel và khi vào trận. `Clone()` trước khi tính, nên vào trận hai lần không cộng dồn.

## 3. Phần B: đạt

Sách 505, hộp thưởng loại 34, `skillGemSet` và `skillGemRemove` đều gửi đúng 1 `onUPP` và 1 `onInitViewProp`, mang chỉ số mới. Học trùng hoặc gắn sai ô thì không gửi.

## 4. Phần D và tài liệu: đạt

- `N2`: cả hai chỗ dùng `MaxVigor`; `maxMovePnt` và `maxAct` giữ nguyên.
- `N7`: test đi qua `Handler.TakeMail` với service thật, kiểm cả hai callback.
- `N9`: đọc từ `testdata/`, thiếu tệp thì `t.Fatalf`.
- Đủ 4 tài liệu của mục 11.

## 5. Ghi chú, không chặn

- **`N1`: báo cáo gọi sai nguyên nhân của test chập chờn.** `RESULT_FIX63.md` ghi `TestFIX62B2_R3_...` là "flake nền". Chạy lại 40 lần mỗi trường hợp:

  | Test | Code | Trượt |
  |---|---|---|
  | Cũ | Cũ (`encounter.go`, `equip_stats.go` ở `ba6e37f5`) | 0/40 |
  | Cũ | Mới | 14/40 |
  | Mới | Mới | 0/40 |

  Test chỉ chập chờn **do phép kẹp HP của phần A**: nhân vật mẫu không có điểm thuộc tính nên HP tối đa rất nhỏ, trước đây vẫn vào trận với 2000 HP. Phép kẹp đúng yêu cầu và cách sửa dữ liệu mẫu là hợp lý. Chỉ cần sửa lại câu trong RESULT.
- **`N2b`: test 112 ID còn lỏng.** Với nhóm lấy từ DB, test chỉ đòi kết quả khác rỗng (trừ 3423). Với nhóm lấy từ mô tả, test bỏ qua `AttackPct`, `HitFlat`, `DodgeFlat` và so với chính bảng trong code. Số hiện tại đã đúng (mục 1), nhưng sửa nhầm về sau có thể lọt. Nên siết ở Đợt 2: so với số mong đợi ghi riêng trong `testdata/`.
- **`N3`: giới hạn 400 dòng.** RESULT ghi "max 303 dòng", nhưng `encounter.go` (691), `equip_stats.go` (579) và `main.go` (1665) đều được sửa và dài hơn. Các tệp này dài từ trước, đợt này chỉ thêm 3–5 dòng. Phần E sẽ sửa tiếp `encounter.go`, nên đặt logic mới ở tệp riêng.

## 6. Đợt 2

Có thể giao Gemini chạy `C`, `E`, `F` khi người dùng cho phép. Làm kèm `N2b` và sửa câu ở `N1`.
