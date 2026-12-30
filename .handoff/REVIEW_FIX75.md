# REVIEW `FIX_75`: hiệu ứng pet, quái, boss, độc / cháy, bắt pet, gom đợt đánh

**Kết luận: `PASS` cho toàn bộ `FIX_75`.**
**Reviewer:** Claude. **Ngày:** 26/12/2026. **Khoảng xem:** `07e403a3..4e867b57` (7 commit, chưa push).
**Chưa ai thử trong game.** Mọi kết quả dưới đây là từ đọc code, test và chạy đối chiếu.

## 0. Review lại `FIX_75_R1` (`7db2f070..4e867b57`)

Commit chỉ đổi 3 file `_test.go`. Code chạy giống hệt `7db2f070`, nên kết quả mục 2 và 3 vẫn đúng.

| # | Kết quả | Bằng chứng |
|---|---|---|
| **R1** | **Đạt** | Người chơi `Speed` 100, quái 10. Chạy 100 lần: 0 lần trượt (trước: 23) |
| **R2** | **Đạt** | Test đi qua `TurnProcessor` thật, cả đường thường và per-mille; `HitIndex` là 0, 1, 2 cho từng mục tiêu |
| **R3** | **Đạt** | Có cả nhân vật và pet, giữ `BuffID` thật của kỹ năng |
| **R4** | **Đạt** | Đúng số: 3152 mất 1.000 / 10.000 HP; 3485 mất 180 MP; 2054 giảm 92%; 3603 mất lượt; 5561 chặn hồi máu |

- **Phá thử:** cả 3 chỗ lượt trước bị bỏ sót nay đều bị test bắt. Thêm 2 phép phá mới (cho nhân vật vào đường của quái, giảm nửa chỉ số debuff) cũng bị bắt.
- **Chạy lại (`GOARCH=amd64`):** các test `FIX_75` của hai gói combat lặp 100 lần đạt; `go vet ./...` đạt; `go test ./...` đạt cả 157 gói có test; `gofmt` sạch.
- **Không chạy lại** `-race` ở lượt này, vì code chạy không đổi. Gemini báo đạt.

## 1. Yêu cầu của lượt đầu (đã xử lý xong, giữ để tra cứu)

| # | Mức | Vấn đề | Vị trí |
|---|---|---|---|
| **R1** | **Bắt buộc** | `TestFIX75D_CatchVisualEffects` lúc đạt lúc trượt: **trượt 23 trong 100 lần**. Lần chạy `go test ./...` đầu tiên của review này đã đỏ | `internal/application/combat/catch_effects_fix75_test.go:71-79` |
| **R2** | Nên làm cùng | Không test nào kiểm việc **gán** `HitIndex`. Đổi thành 0 ở `turn_builder.go` hoặc `turn_builder_permille.go` thì mọi test vẫn xanh | `internal/domain/combat/playback_waves_fix75_test.go` |
| **R3** | Nên làm cùng | Báo cáo ghi đã kiểm pet không đi vào đường `CreatureDebuff`, nhưng test chỉ có nhân vật. Cho pet đi vào đường đó thì mọi test vẫn xanh | `internal/application/combat/creature_debuff_fix75_test.go` |
| **R4** | Nên làm cùng | Test 11 yêu cầu kiểm chỉ số giảm / mất máu **đúng số**. Test hiện chỉ kiểm có buff đúng ID và trạng thái | như trên |

**R1, nguyên nhân:** người chơi và quái trong test cùng `Speed = 0`. Khi tốc độ bằng nhau, thứ tự đánh theo thứ tự duyệt không cố định, nên đôi khi quái đi trước và `Actions[0]` không phải hành động bắt.
**Cách sửa:** đặt `player.Speed = 100` trong `newFIX75CatchEnv`. Đã thử trên bản sao: 300 / 300 lần đạt.

**R2:** thêm test đi qua `buildDamageActions` thật, cả đường thường lẫn per-mille, và kiểm `HitIndex` là 0, 1, 2… Test ma trận hiện tự dựng `BattleAction`, nên vòng lặp bật / tắt `usePermilleV2` ở đó không kiểm gì thêm.
**R3:** thêm ca `ParticipantTypePet`. Giữ nguyên `BuffID` thật của kỹ năng, không đặt về 0 như ca nhân vật hiện tại.
**R4:** ví dụ đủ dùng: 3152 mất 10% HP, 3485 mất 180 MP, 2054 giảm 92% công vật lý, 3603 mất lượt, 5561 không hồi máu được.

Xong thì chạy `go test -count=100 -run TestFIX75` cho `internal/domain/combat` và `internal/application/combat`, rồi `go test ./...`. Commit cục bộ, không push, không đổi file ngoài `_test.go`.

## 2. Kết quả 6 điểm

| # | Phần | Kết quả |
|---|---|---|
| 1 | **A. Gom đợt đánh** | **Đạt.** `HitIndex` không xuất ra `ToDTO`. Công thức đợt đúng. `skill`, `frontEff` và chi phí chỉ ở đợt 1. `gfe` một lần. File `fix74_playback_invariance_baseline.json` không đổi byte nào |
| 2 | **B. Bảng 650 nhóm** | **Đạt.** SHA-256 của hai file trong commit khớp. 3.456 / 3.456 dòng: 2.140 / 7 / 1.309 / 0. Danh mục 81 mã |
| 3 | **C. Độc, cháy, chảy máu** | **Đạt.** Chọn nguồn trừ nhiều nhất, bằng nhau giữ nguồn trước. Miễn sát thương, được cứu, chỉ mất MP: không hiện. Không gọi thêm số ngẫu nhiên. `BuffSpec` được sao chép cho mỗi lần đọc kỹ năng nên việc gán mã không ghi vào dữ liệu dùng chung |
| 4 | **D. Chữ bắt pet** | **Tính năng đạt, test không ổn định (R1).** Đúng `010010` / `010011`. `rate = -1` và mục tiêu sai: không hiện |
| 5 | **E. 40 chiêu** | **Đạt.** Đúng 40 chiêu trong số chiêu quái đang sở hữu, 5 chiêu loại trừ giữ nguyên, có nhân 100, mục tiêu kháng không có `skillEff`, ngủ bị đánh thì tỉnh |
| 6 | **Tài liệu** | **Đạt.** `battle-combat.md` khớp code. Dòng "test PASS" trong báo cáo và `CHANGELOG_FIXES.md` chỉ đúng cho lần chạy đó, do R1 |

Phạm vi: không đụng `.as`, `frontend/`, `supabase/`, `dispatcher.go`. `gofmt` sạch.

## 3. Đối chiếu trước / sau bằng dữ liệu thật

3.456 kỹ năng × 3 loại người ra chiêu × 3 tình huống × 2 công thức = **62.208 trận**, cùng hạt ngẫu nhiên (`GODEBUG=randseednop=0`).

| Kiểm | Kết quả |
|---|---|
| Vi phạm nhịp phát (gây đứng hình hoặc cắt sớm) | **0** |
| Một đơn vị trúng đòn hai lần trong một bước | **0** |
| Hành động mới của đơn vị đã chết | **0** |
| HP / MP / SP / buff / người thắng / số ngẫu nhiên khác trước, khi nhân vật hoặc pet ra chiêu | **0** |
| Như trên, khi quái ra chiêu | Đủ 40 chiêu đã duyệt, cộng 239 chiêu loại 6 **không quái nào sở hữu** (ép dùng trong thử nghiệm, không xảy ra trong game) |

Thời lượng ước tính khi trúng đủ mục tiêu:

| Chiêu | Trước | Sau |
|---|---|---|
| *Liên Trảm Chữ Thập* (5 × 2) | 31,4 giây | **8,2 giây** |
| *Phong Bạo Đao Kiếm* (10 × 4) | 32,7 giây | **10,7 giây** |
| *Đồ Long Thức* (1 × 10), mục tiêu chết giữa chuỗi | 12,9 giây | 16,5 giây |

*Đồ Long Thức* dài hơn là đúng thiết kế: chuỗi đổi mục tiêu phát lần lượt, không gộp thành đòn diện rộng.

**Thử riêng 40 chiêu, ép trúng, dữ liệu DB thật:** cả 40 đều có tác dụng. Ví dụ 2054 đưa đòn đánh từ khoảng 3.300 xuống 259; 3152 và 3643 mất đúng 10% HP kèm hiệu ứng; 3485 mất đúng 180 MP; các chiêu hôn mê, khống chế, hóa đá làm mất lượt.

**Test đã chạy lại (`GOARCH=amd64`):**
- `go vet ./...`: đạt.
- `go test ./...`: lần đầu **đỏ** vì R1, không có lỗi nào khác.
- `-race` cho 4 gói combat: đạt. Build `gameserver`: đạt.
- Các test `FIX_75` khác, và test bắt pet của `FIX_65`, lặp 15 tới 60 lần: đạt.
- Phá thử 8 chỗ trong code: test bắt được 5, bỏ sót 3 (thành R2 và R3).

## 4. Ghi chú, không cần sửa

- Khi pet lặp lại chiêu diện rộng, tên chiêu chỉ hiện ở lần đầu. Đây là hệ quả của việc gom đợt.
- Chỉ người chơi trong game mới xác nhận được: chữ bắt thành công có đọc kịp không, và boss có khó quá không.

## 5. Bước tiếp

1. `FIX_77` đã giao Gemini trên nền `4e867b57`, với C7 = a.
2. Người dùng thử `FIX_75` trong game (Flash và H5) khi tiện.
