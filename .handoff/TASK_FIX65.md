# TASK `FIX_65`: bắt pet và vật phẩm bắt pet trong trận

**Trạng thái:** **ĐÃ DUYỆT** ngày 26/12/2026. Người dùng đã chốt cách mềm, Q1 và Q2. Làm cả Phần A, B, C một lượt, commit cục bộ rồi **dừng chờ review**.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 26/12/2026.
**Nền:** HEAD lúc bắt đầu, không sớm hơn `646ee875`. **Thứ tự:** xong và PASS trước Phần E của `FIX_64`. Không chạy xen giữa một phần đang dở của `FIX_64`.
**Báo cáo:** `.handoff/RESULT_FIX65.md`.

## 1. Kết luận kiểm toán

Hiện tượng: Tiểu Bảo (lớp 2, cấp 150) làm nhiệm vụ *Bắt Pet* 30635, mục tiêu 608 *Chim Ưng Cổ*, dùng Kẹp 1481 rồi bắt. Server trả `catchF {rate: 0, selfCatch: 150}`.

| # | Lỗi | Bằng chứng |
|---|---|---|
| **C1** | `catchable` bị hiểu là cờ bật/tắt | `catch.go:54` đòi `Catchable == 1`. Đây là **độ khó bắt 1–12**, 0 là không bắt được (client `TipCre.as:2334`). *Chim Ưng Cổ* là 10. 136 trên 156 pet mục tiêu của nhiệm vụ loại này bị chặn |
| **C2** | Vật phẩm bắt pet không có tác dụng trong trận | `battle_item.go` chỉ xử lý hồi máu, khí, nộ. Log: `Battle item use: no heal effect {template_id: 1481}` |
| **C3** | Điểm hiển thị sai | `SelfCatch` gửi cấp nhân vật thay vì điểm bắt pet |
| **C4** | *Phục Pháp Thuật* cộng sai chỗ | DB: buff 562–571, prop 27 = "điểm năng lực bắt Pet". `FIX_63` cộng vào % tỉ lệ. Lỗi từ plan của Architect |
| **C5** | Bị chặn vì lý do gì client cũng báo "điểm quá thấp" | `BattleCreatureView.as:1331`: `rate = 0` luôn ra câu đó; `rate > 0` ra câu có %; `rate < 0` không hiện gì |
| **C6** | Dùng vật phẩm trong trận, túi đồ trên client không cập nhật | `ConsumeItemByID` trừ DB, không có callback nào cho túi. Bình thuốc cũng bị |

Trong DB, prop 27 là **điểm** và prop 39 là **% tỉ lệ**. Hai loại này không được trộn vào nhau.

Đã loại trừ: Tiểu Bảo còn chỗ (30 trên 36 pet) và quái cấp 119 không vượt cấp. Nhiệm vụ tính tiến độ bằng cách đếm pet đang có (`countQualifyingPets`), nên bắt được là nộp được, không cần sửa phần nhiệm vụ. Pet mới đã được gửi về client khi trận kết thúc (`combat/battle.go:506`), kể cả khi thua hoặc bỏ chạy; **giữ nguyên, không gửi thêm lần hai**.

## 2. Quyết định

**Đã chốt:** Cách mềm. Lớp nào cũng bắt được mọi pet có độ khó 1–12; mỗi điểm thiếu làm giảm tỉ lệ; sàn 5%, trần 95%.

- **Q1. Mỗi điểm thiếu trừ 5%.** Kết quả ở bảng mục 3.
- **Q2. Vật phẩm "(30 Ngày)" 1480 và 1481 mất 1 cái mỗi lần dùng**, như bản thường. Túi đồ hiện không lưu hạn dùng, nên nếu không trừ thì vật phẩm dùng được mãi mãi. DB ghi cùng giá 5 vàng với bản thường và chỉ xếp chồng 1 cái, không ghi là dùng nhiều lần.

## 3. Phần A: công thức

```
điểm      = điểm Phục Pháp Thuật (0–10) + điểm vật phẩm đang có tác dụng (0–10)
thiếu     = max(0, độ khó − điểm)
tỉ lệ     = gốc + thưởng máu đã mất ± chênh cấp + %prop39 − thiếu × 5
kết quả   = giới hạn trong [5, 95]
```

- Gốc (20), thưởng máu (65) và chênh cấp giữ nguyên cách tính và cấu hình `rate_tuning` hiện có.
- Điểm dư so với độ khó không cộng thêm.
- Hai vật phẩm cùng loại điểm: lấy cái cao hơn, không cộng dồn. Điểm vật phẩm và *Phục Pháp Thuật* thì cộng với nhau.
- %prop39 cộng thẳng vào tỉ lệ.

Kết quả với *Chim Ưng Cổ* (độ khó 10), nhân vật cao hơn quái từ 5 cấp:

| Người bắt | Điểm | Quái đầy máu | Còn 50% máu | Còn 10% máu |
|---|---|---|---|---|
| Không có gì | 0 | 5% | 8% | 34% |
| Kẹp Siêu Cấp | 2 | 5% | 18% | 44% |
| *Tinh Linh Cầu* | 3 | 5% | 23% | 49% |
| Thợ Săn cấp 10, hoặc *Tinh Linh Cầu Siêu Cấp* | 10 | 25% | 58% | 84% |

Pet độ khó 1 với người không có điểm nào giảm 5% so với hiện nay (84% còn 79% khi quái còn 10% máu).

**Việc làm:**

1. `catch.go`: chỉ chặn khi `Catchable <= 0`. Giữ điều kiện quái cao hơn quá 5 cấp và hết chỗ.
2. Tách hai đầu vào: `catchPoints` (prop 27) và `rateBonus` (prop 39). `FIX_64` Phần E sau này chỉ cộng *Thuật Bắt Thú* vào `rateBonus`.
3. Đổi tên `PetCatchRateBonus` trong `classpassive` thành `PetCatchPoints` để không nhầm lại. Giá trị 1–10 giữ nguyên.
4. `SelfCatch` trả tổng điểm.

## 4. Phần B: vật phẩm trong trận

Tám vật phẩm, đều `type = 550, use_type = 3`. Đọc hiệu ứng từ DB theo chuỗi vật phẩm → `skill_id` → `buff_id`, **không ghi cứng bảng số trong Go**:

| ID | Tên | Tác dụng | Số lượt |
|---|---|---|---|
| 789 | Kẹp Bắt Thú | +1 điểm | 10 |
| 805, 1481 | Kẹp Bắt Thú Siêu Cấp, bản 30 ngày | +2 điểm | 10 |
| 790, 1480 | Tinh Linh Cầu, bản 30 ngày | +3 điểm | 10 |
| 29 | Tinh Linh Cầu Siêu Cấp | +10 điểm | 10 |
| 3399 | Luyện Thú Đơn Cao Cấp | +50% tỉ lệ | 5 |
| 3400 | Luyện Thú Đơn Siêu Cấp | +100% tỉ lệ | 5 |

1. **Phạm vi nhận:** chỉ vật phẩm `use_type = 3` có buff mang prop 27 hoặc 39. Vật phẩm khác giữ nguyên đường cũ; không mở rộng sang buff khác trong task này.
2. **Người nhận:** luôn gắn cho **nhân vật chủ túi**, dù client gửi mục tiêu nào hoặc người ra lệnh là pet.
3. **Gắn buff:** dùng `BuffSpec`, `newBuffEffect` và `addShownEffect` sẵn có, để cả hai client hiện biểu tượng (`buffAdd`, `buffDel`) và số lượt do `StatusManager` tự giảm. Trạng thái này nằm trên `battle` nên giữ được qua các lượt.
4. **Khi bắt:** đọc điểm và % từ buff đang có của người bắt rồi truyền vào `AttemptCatch`. Dùng một struct đầu vào thay cho việc nối thêm tham số rời.
5. **Trừ vật phẩm:** trừ đúng 1 và chỉ khi gắn được buff. Trừ thất bại thì không gắn. Nhân vật đã chết hoặc trận đã kết thúc thì không trừ.
6. **Dùng lại khi còn tác dụng:** làm mới số lượt và vẫn trừ 1.
7. **Cập nhật túi (C6):** sau lượt đánh, gửi `onUpChaSlotStackNum` nếu còn, `onDelCharactorSlot(id, sid)` nếu hết, cho **chủ túi**. Áp dụng cho mọi vật phẩm dùng trong trận, gồm cả thuốc. Dùng lại hàm trong `utils/inventory_changes.go`; lấy `sid` trước khi xoá dòng.

## 5. Phần C: thông báo

1. **Lý do bị chặn.** Khi bị chặn, gửi `catchF.rate = -1` để client không in câu "điểm quá thấp", và gửi riêng cho người bắt một câu:

   | Trường hợp | Câu thông báo |
   |---|---|
   | Độ khó 0 | `Quái này không thể bắt.` |
   | Quái cao hơn quá 5 cấp | `Pet cao hơn bạn 5 cấp, không thể bắt!` |
   | Hết chỗ | `Pet đã đầy!` |
   | Lỗi khi lưu pet | `Bắt pet không thành công, vui lòng thử lại.` |

   Chọn callback hiện chữ mà không bật hộp thoại chặn trận; kiểm trên cả hai client trước khi dùng và ghi lại lựa chọn trong báo cáo.
2. **Bắt trượt bình thường** vẫn gửi `rate` dương như cũ: client hiện "Bạn có {rate}% xác suất…".
3. **Hết giờ lượt.** Lượt được xử lý qua `application/battle/timeout_rounds.go` cũng phải gửi đủ các callback ở Phần B và C, không chỉ đường `battleUpdateCmd`.

## 6. Test bắt buộc

1. **Công thức:** đủ 12 ô của bảng mục 3; độ khó 1 và 12; sàn 5; trần 95; điểm dư không cộng thêm.
2. **Chặn:** từng trường hợp ở mục 5 trả `rate = -1` đúng câu và không tạo pet; ba trường hợp đầu không quay số.
3. ***Phục Pháp Thuật*:** cập nhật `class_passive_fix63_f_test.go`: 10 cấp cho 1–10 **điểm**; cấp 10 bù đủ độ khó 10. Giữ nguyên test *Kích Trí Thuật*.
4. **Vật phẩm:** cả 8 ID dùng dữ liệu thật chép từ DB vào `testdata/`; đúng giá trị và số lượt, hết lượt thì mất tác dụng, vật phẩm yếu hơn không đè vật phẩm mạnh hơn.
5. **Trừ vật phẩm:** trừ đúng 1; lỗi trừ thì không có buff; pet ra lệnh vẫn gắn cho chủ; thuốc hồi phục không đổi hành vi.
6. **Callback:** xếp chồng 2 rồi 1 rồi 0 gửi đúng loại và đúng `sid`; pet bắt được vẫn chỉ gửi `onAddPet` một lần khi hết trận. Chạy cả đường thường lẫn đường hết giờ.
7. **Luồng đầy đủ:** nhân vật lớp 2, quái 608, dùng 1481, bắt với bộ quay số cố định → có pet 608, và mục tiêu của nhiệm vụ 30635 thành 1/1.

Chạy thêm `gofmt`, `go vet ./...`, `make test`, `-race` cho các gói đã sửa.

## 7. Test trong game (Flash và H5)

- [ ] Dùng Kẹp trong trận: hiện biểu tượng, số lượng trong túi giảm ngay.
- [ ] Bắt trượt *Chim Ưng Cổ*: hiện tỉ lệ %, không còn câu "điểm quá thấp". Quái ít máu thì tỉ lệ tăng rõ.
- [ ] Bắt được: hết trận thì pet có trong danh sách, không cần đăng nhập lại.
- [ ] Trả nhiệm vụ *Bắt Pet* thành công.
- [ ] Uống thuốc trong trận: vẫn hồi đúng, túi giảm ngay.

## 8. Ngoài phạm vi

- *Thuật Bắt Thú* của bang: để ở `FIX_64` Phần E, cộng vào `rateBonus`.
- *Luyện Thú Đơn* 1581 (dùng ngoài trận) và danh hiệu có thưởng bắt pet: chưa kiểm toán.
- Hai mục tiêu nhiệm vụ có độ khó 0: 342 *Cây Mê Ảo* (nhiệm vụ 30537), 343 *Xương Rồng Cực Độc* (30538). Không bắt được theo dữ liệu gốc; không tự sửa DB.

## 9. Ràng buộc

- Không cần thay đổi DB. Không sửa `.as`, không sửa bundle H5.
- Không chú thích trong thân file `.go`; file mới dưới 400 dòng; không làm `turn_executor.go` (540 dòng) dài thêm đáng kể, đặt code mới vào file riêng.
- Cập nhật `docs/memory/battle-combat.md`, `docs/memory/class-passive-skills.md` (sửa mô tả *Phục Pháp Thuật*) và `docs/CHANGELOG_FIXES.md`.
- Commit cục bộ sau khi test đạt, **không `git push`**, rồi dừng chờ review.
