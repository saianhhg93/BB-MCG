# Review `FIX_78`: điểm thần tu, vật phẩm Thần Tu, Chế tạo > Thần khí

**Kết luận: `PASS`.** Code của cả 5 phần chạy đúng task và Q1–Q9, không có lỗi phải sửa trước khi thử trong game.

**Chưa xác nhận đủ 17/17 test:** các test #7, #8, #14, #15, #16 chưa chứng minh hết điều báo cáo ghi. Mình đã tự kiểm bù và kết quả đều đạt, nên không chặn. Nợ test ở mục 3 nên trả bằng một commit chỉ sửa test (`FIX_78_R1`).

- Phạm vi: `daae0aab..9caad3ab`, 6 commit. Không có `.as`, H5, `.handoff/`, `quietMethods`.
- `go test ./...`, `go vet ./...` (`GOARCH=amd64`) và `gofmt`: sạch. Không chạy lại với `-race`.
- Chưa ai thử trong game.

## 1. Kết quả theo 6 điểm

| Điểm | Kết quả | Ghi chú |
|---|---|---|
| 1. Phần A | **Đạt** | Đúng một `onInitViewProp` mỗi thao tác; mở nhiều món thì gửi sau `Update` |
| 2. Phần B | **Đạt** | Dữ liệu và quyền đã đối chiếu trên DB thật |
| 3. Phần C | **Đạt** | Trả đúng số đá thật |
| 4. Phần D | **Đạt** | Code đúng ở cả hai công thức; test #16 chưa đủ chặt |
| 5. Phần E | **Đạt** | 5 quan hệ dữ liệu đều 0 dòng hỏng; tài liệu khớp code |
| 6. 17 test | Đạt một phần | Xem mục 3 |

## 2. Những gì đã tự kiểm

**Phần B, trên DB thật (chỉ đọc)**
- 2796, 3251–3253, 5903, 2480 đúng số dòng, loại, lượng và payload. 5903 dùng `group_weight` 60/25/12/3, không dùng `rate`.
- Bảng `character_item_daily_use` bật RLS và có policy. Bảng cùng 2 hàm chỉ cấp quyền cho `postgres`, `service_role`. Bảng đang trống, không sót dòng thử.
- 4 hàm `public.*` bị kéo theo trong migration giống từng ký tự bản ở `FIX_77_R1`: vô hại.
- `main.go` nối đúng `gameDb` và bộ kiểm buff.

**Phần B, chạy thử trên bản sao**
- Đã dùng 1 viên 2795, bấm dùng 5: dùng thêm 2, báo hết lượt, gửi đúng một `onInitViewProp`. Dùng lẻ khi hết lượt: vật phẩm còn nguyên.
- Trao quà lỗi: lượt được hoàn, vật phẩm còn nguyên.
- Bốc quà của **mọi vật phẩm có quà trong DB**, trừ 2480, mỗi loại 20 lần, cùng hạt ngẫu nhiên: bản cũ và mới ra giống hệt (84.417 dòng kết quả).

**Phần C, chạy thử trên bản sao**
- Món 1114/46, 7 đá, 0 điểm: lên 1123/46, trả `num = 7`, không trừ gì. Lần bấm sau bị từ chối vì thiếu đá, đúng giá mốc 16.
- Sáu món hỏng với đủ 6 đá: không báo thiếu.

**Phần D: so bản cũ và mới với dữ liệu kỹ năng thật**

Mình cố định hạt ngẫu nhiên, chạy đủ 54 ID trong PvE và PvP, rồi so toàn bộ gói phát lại, HP/MP/SP mọi người và trạng thái bộ ngẫu nhiên.

| Tình huống | Công thức thường | Permille |
|---|---|---|
| Không đòn nào trượt, 4.320 trận | Giống hệt, kể cả HP | Giống hệt, kể cả HP |
| Ép trượt nhiều, 4.320 trận | Chỉ khác ở 4802–4804, 4840–4842, và chỉ khi có đòn trượt | Như bên trái |
| Lỗi nhịp | 0 | 0 |

## 3. Nợ test (không chặn)

**T1. #14, #15, #16 chưa từng chạy công thức permille.** `resolve.go:15` đọc `COMBAT_PERMILLE_V2` một lần lúc khởi động, nên `t.Setenv` trong test không có tác dụng. Hai chế độ "legacy" và "permille" đều chạy công thức thường; trong file baseline, hai nửa giống hệt nhau ở mọi trường được so. Server hiện không đặt biến này nên người chơi không bị ảnh hưởng.
- *Sửa:* trong gói `domain/combat`, gán thẳng `usePermilleV2` như test `FIX_74`. Trong gói `application/combat`, chạy lại test ở tiến trình con có đặt biến. Thêm bước kiểm `UsePermilleV2()` đúng chế độ.

**T2. #16 chưa đủ chặt.** Test chạy một lượt cho mỗi ID, một mục tiêu, dùng kỹ năng dựng tay (1 đòn, không hiệu ứng) thay cho dữ liệu thật. Nó có ghi HP nhưng bỏ qua khi so, và chỉ đếm số hành động. Vì vậy đổi sát thương, thứ tự hoặc nội dung gói đều không bị phát hiện.
- Lý do "không gieo hạt được" khắc phục được: từ Go 1.24 `rand.Seed` mặc định bị vô hiệu, thêm `//go:debug randseednop=0` vào file test là dùng lại được. Mình đã chạy hai lần và ra kết quả giống từng byte.
- *Sửa:* gieo hạt, dùng dữ liệu thật của 54 ID, nhiều mục tiêu, vài hạt mỗi ID; so mã băm của toàn bộ gói phát lại cùng HP/MP/SP.
- #15 nên dùng chung dữ liệu thật này: kỹ năng dựng tay không có đạn hay hiệu ứng, nên quy tắc nhịp gần như không được thử.

**T3. #7 so bản mới với chính nó.** Test chạy hai lần cùng một đoạn code nên luôn xanh. *Sửa:* lưu kết quả của nền `daae0aab` làm mẫu rồi so.

**T4. Các ca còn thiếu**
- #8: chưa thử hoàn lượt khi lỗi, dù báo cáo ghi có; chưa thử dùng nhiều khi còn ít lượt.
- #14: ca "trúng một phần" thực ra cả hai đòn đều trúng; ca "0 sát thương" thực ra là đòn bị phòng thủ.
- #12, #13: chưa kiểm `num` ở handler; chưa có ca đủ đá.

## 4. Cần xử lý riêng: lịch sử migration

DB đang chạy ghi nhận 97 migration, còn thư mục có 110. **13 file chưa có trong lịch sử**, gồm cả file của `FIX_78`; 12 file là tồn đọng từ trước.

`make game up` chạy `supabase db push`, nên lần chạy tới nhiều khả năng dừng ở bước này: có file cũ hơn migration mới nhất đã ghi, và hai file tạo lại bảng đã tồn tại (`applied_fix_seeds`, `character_item_daily_use`). Mình chưa chạy thử vì lệnh này ghi DB. Lần triển khai `FIX_78` dùng thẳng `docker compose up` nên không gặp.

Nên có một việc riêng: đối chiếu từng file trong 13 file với DB, rồi ghi nhận bằng `supabase migration repair --status applied`. **Không** dùng `make game reset`, vì sẽ mất dữ liệu người chơi.

## 5. Phần mình không chạy lại

- Test #9 (20 lệnh đồng thời) ghi vào DB thật nên mình chỉ đọc hàm. Hàm trừ lượt trong một câu lệnh, có điều kiện `used < p_limit`, nên đúng về nguyên tắc.
- #17: mình chạy các truy vấn tương đương ở chế độ chỉ đọc, 5/5 ra 0.

## 6. Bước tiếp theo

1. Thử trong game theo mục 3 của `TASK_FIX78.md`, cả Flash và H5.
2. `FIX_78_R1`: chỉ sửa test, T1–T4.
3. Xử lý lịch sử migration trước lần `make game up` tới.
4. `FIX_77_R1` (`daae0aab`) vẫn chưa có review riêng.
5. Trước khi mở server: gỡ hoặc đổi giá các món Thần Tu đang bán 1 vàng.
