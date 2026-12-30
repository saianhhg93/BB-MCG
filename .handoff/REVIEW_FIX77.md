# Review `FIX_77`: thưởng vòng, treo thưởng, Chiến tích và Điểm Năng Nổ

**Kết luận cuối (vòng 2, commit `daae0aab`): `PASS` cho toàn bộ `FIX_77`** (gồm `R1`). Còn lại là test trong game. Xem mục 8.

> Mục 1–7 là review vòng 1 trên `30d7f4ad`, giữ nguyên để tra cứu.

**Kết luận vòng 1: `NEED REVISION`.** Có 3 lỗi phải sửa (`N1`–`N3`) và 5 việc nhỏ nên làm cùng lượt (`N4`–`N8`). Phần còn lại đạt, không phải làm lại.

- Phạm vi: `17233594..30d7f4ad`, 7 commit cục bộ, đúng thứ tự mục 10. Không đụng `.as`, H5, `.handoff/`, `quietMethods`; không có chú thích trong thân file `.go`.
- Lượt sửa đặt tên `FIX_77_R1`: thêm commit mới trên `30d7f4ad`, không amend, không `git push`.
- Chưa test trong game. Nên sửa `N1`–`N3` trước khi thử mục 9 của task.

## 1. Kết quả theo 6 điểm

| Điểm | Kết quả | Ghi chú |
|---|---|---|
| 1. DB, seed, tiền tệ | **Đạt** | Xem mục 2. Còn `N8` |
| 2. Phần A | Đạt một phần | Công thức, reset ngày, phí 200 Vòng, hoàn tác pet và ấn chương đúng. Vướng `N1`; còn `N5` |
| 3. Phần B | Đạt một phần | Lưu bền, màu, `lm`, nhận lại hôm sau, sửa cache đúng. Vướng `N1`, `N2`; còn `N4`, `N6` |
| 4. Phần C3–C4 | **Đạt** | 50 điểm cho vòng 1–3; 25 + 7 nhiệm vụ trả phí; 1102 đóng ở cả hai chỗ kiểm |
| 5. Phần D | Đạt, có 1 hồi quy | Chặn cày quái, phân loại, vật phẩm, trừ và hoàn điểm đúng. Cách tách sự kiện vòng gây `N3` |
| 6. Tài liệu, 22 test | Đạt một phần | Tài liệu khớp code. Test chưa đủ như bảng trong báo cáo (`N7`) |

## 2. DB và seed

- **3 hàm mới đúng.** `spend` khoá dòng bằng `for update`, kiểm đủ và ghi trong cùng giao dịch, từ chối số âm và 0. `refund` không để `spent` xuống dưới 0. `count` chỉ đếm. `vitality_points` không giảm nên mốc rương không tụt. `increment_character_daily_act_task` ghép JSON nên không làm mất `spent`.
- **4 hàm `public.*` bị kéo theo: an toàn, để nguyên.** Đã so từng ký tự: thân hàm giống hệt bản trong `20261220013820_applied_fix_seeds.sql`. Chạy lại không đổi hành vi, và `CREATE OR REPLACE` giữ quyền thực thi cũ. Không cần dọn; việc `supabase db diff` xuất lại chúng mỗi lần có thể tìm nguyên nhân sau.
- **Seed đúng.** Đã đối chiếu DB compose: 5 Huy Chương 242 (10 / 50 / 100 / 500 / 1.000), 5 *Kết Tinh Thần Tu* 241 (400.000 / 20.000 / 20.000 / 50.000 / 100.000), 1673 → 1453, 1674 → 1086. Mỗi vật phẩm còn đúng 1 dòng quà. Đã có trong `auto_apply_seeds.txt`.
- `AddCurrency` / `DeductCurrency` nhận 241 và 242; 242 có `AlwaysPersist`. `Chivalry` tách riêng.

## 3. Phải sửa

### N1. Bốc ngẫu nhiên lấy từ đồng hồ nên không ngẫu nhiên

`internal/application/quest/loop_rewards.go`, `Service.roll`: khi không có `rngFn`, hàm trả `UnixNano() % n`. Không chỗ nào trong `cmd/` gọi `SetRNGFunc`, nên server thật luôn chạy nhánh này.

**Trên Windows (`make run`):** đồng hồ nhảy theo bội số 100 ns, nên `roll(100)` và `roll(10)` **luôn bằng 0**. Đo 20.000 lần chỉ ra một giá trị. Chạy thử bằng code thật, không tiêm RNG:

- 10 vòng Trị An: 10 *Bản Đồ Kho Báu* và 10 *Bản Đồ Cao Cấp*. Thiết kế là 10% và 2%.
- Treo thưởng cam: luôn 2 *Kim Loại* cấp 4, không bao giờ ra loại khác hay cấp 5.
- Theo cùng công thức, *Kết Tinh Thần Tu* (400.000 điểm) sẽ rơi 100% thay vì 50%, và 3 món 20% của Trừ Ma cũng 100%.

**Trên Linux (Docker, đo ngay máy này):** tỉ lệ từng lần bốc đúng (9,9% và 1,9%), nhưng các lần bốc liền nhau phụ thuộc nhau. 20.000 cặp nguyên liệu bốc liên tiếp chỉ ra 19 trong 100 tổ hợp, trong khi C5 yêu cầu bốc độc lập.

**Cách sửa:** nhánh mặc định dùng `rand.Intn(n)`, như `rollRandomCallBoardColor` đang làm. **Test:** không tiêm RNG, bốc nhiều lần; tỉ lệ 10% nằm trong khoảng hợp lý và ra đủ cả 10 loại nguyên liệu.

### N2. Bảng treo thưởng tự làm mới miễn phí, không giới hạn

`internal/application/quest/callboard_service.go`, `LoadCallBoard`: khi cả 10 ô đã nhận, code tạo ngay bảng mới với màu mới, không trừ cờ và không tính lượt.

Chạy thử với 40 nhiệm vụ hợp lệ: nhận rồi bỏ hết, mở lại bảng, được **6 bảng liên tiếp, `refreshes` vẫn 0**. Vì bỏ nhiệm vụ không mất gì, người chơi có thể đổi bảng tới khi ra màu lam (hệ số 8). Nếu làm thật thì số nhiệm vụ mỗi ngày cũng không dừng ở 50 (10 miễn phí + 4 lần cờ), mà tới hết số nhiệm vụ hợp cấp (28 tới 66 ở các cấp đã đếm).

Nhánh này có từ trước `FIX_77`. Nay nó đáng ngại hơn vì treo thưởng đã trả Lệnh Bài và nguyên liệu tới cấp 5, còn bảng đã lưu bền theo ngày.

**Cách sửa:** hôm nay đã có bảng thì chỉ trả các ô còn lại, kể cả rỗng. Chỉ tạo bảng miễn phí khi hôm nay chưa có. Phải phân biệt được "đã phát, nhận hết" với "chưa phát": đừng xoá ô đã nhận khỏi danh sách rồi dùng độ dài để đoán. Client nhận danh sách rỗng bình thường. **Test:** nhận và bỏ đủ 10 ô, mở lại vẫn rỗng, kể cả sau khi dựng lại service; dùng cờ thì có bảng mới; sang ngày mới có bảng miễn phí.

### N3. Hồi quy: thành tựu không còn đếm nhiệm vụ vòng

`internal/presentation/rtmp/handlers/quest/lifecycle.go`, `FinishQuest`: xong vòng thì chỉ phát `EmitLoopQuestFinished`, không phát `EmitQuestFinished` nữa. Chỉ `DailyActService` nghe sự kiện mới. `achievement.Service.OnQuestFinished` cố ý đếm nhiệm vụ type 7 (loại yêu cầu 16) và mọi nhiệm vụ (loại 1), nên giờ mất toàn bộ phần này. DB có 12 yêu cầu loại 16 và 36 yêu cầu loại 1. Trước `FIX_77` chúng vẫn chạy.

**Cách sửa:** xong vòng thì phát cả hai sự kiện, và `DailyActService.OnQuestFinished` bỏ qua type 7 để không tính hai lần. **Test:** qua `FinishQuest` thật với `Bus` thật, một vòng làm thành tựu loại 16 và loại 1 tăng đúng 1, và nhật ký tăng đúng 1.

## 4. Nên sửa cùng lượt

- **N4. `AbandonQuest` ghi trạng thái treo thưởng ngoài khoá.** Mục B1 yêu cầu mọi thao tác đọc rồi ghi nằm dưới khoá theo nhân vật. Bọc cả hàm bằng `lockChar`. Rủi ro thực tế thấp vì RPC của một kết nối chạy tuần tự.
- **N5. Tạo vòng lỗi thì hoàn bạc nhưng vẫn mất lượt.** Trong `TakeLoopWithFee`, nếu `grantLoopChild` lỗi thì `Deactivate` giữ `take_date_ms` mới: 200 Vòng bị khoá 72 giờ, vòng ngày bị khoá tới mai. Cần khôi phục trạng thái vòng trước đó.
- **N6. Hoàn tác và thông báo của treo thưởng:**
  - Phát 1407 hoặc nguyên liệu lỗi thì EXP pet không được hoàn (`complete_quest.go`). Nhánh vòng đã làm đúng, dùng lại `RestorePetState`.
  - Lưu nhiệm vụ lỗi thì `active` được xoá nhưng ô vẫn bị đánh dấu đã nhận, nên mất ô đó.
  - `TakeCBQuest` không gửi lý do khi bị từ chối. Câu `Nhiệm vụ nhận đã đạt đến giới hạn!` không tới người chơi; họ chỉ thấy không có gì xảy ra. Gửi `RuleErrorMessage(err)` qua `onSystemMidMsg`.
- **N7. Bổ sung test còn thiếu.** Bảng trong báo cáo ghi đủ 22 mục, nhưng các ca sau của mục 8 chưa có kiểm chứng:

| Mục | Còn thiếu |
|---|---|
| 2 | Kiểm rương 4837 nằm trong túi; hiện chỉ kiểm thông báo |
| 3 | Rèn Luyện Pet khi không có pet: vẫn xong vòng |
| 6 | Lưu lỗi khi nhận 200 Vòng: hoàn bạc |
| 7 | Lỗi ở từng bước. Hiện chỉ có lỗi xoá nhiệm vụ cuối cùng, và không kiểm túi, Chiến tích, điểm thần tu |
| 10 | Bảng từ cờ không có nhiệm vụ đang làm hoặc đã xong hôm nay |
| 12 | Túi đầy: vật phẩm và pet nộp còn nguyên |
| 16 | Đổi rồi dùng Huy Chương thật. Hiện cộng tay 100 điểm; 5191 và 5192 chưa chạy |
| 17 | Đủ 32 nhiệm vụ. Hiện chỉ trừ phí 5193 và 2465, cộng ca đã nhận miễn phí của 1662 |

- **N8. Quyền của 3 hàm mới.** Các hàm `daily_act` cũ chỉ cho `postgres` và `service_role` chạy; 3 hàm mới để mặc định cho mọi vai trò. Hiện không khai thác được, vì `anon` và `authenticated` không có quyền vào schema `player`. Thu quyền cho đồng bộ, theo quy trình `db diff`.

## 5. Sửa lỗi `CachedQuestRepository`

**Đúng và nên giữ.**

- `Update` khi không có Redis: trước đây chỉ ghi vào RAM trong khi lần đọc sau lấy từ DB, nên thấy dữ liệu cũ. Nay ghi thẳng DB. Khi có Redis, đường cũ giữ nguyên, không thêm lượt ghi.
- `CancelDeletedQuest` sửa đúng nguyên nhân dòng vừa nhận lại bị xoá ở lần lưu kế tiếp.
- `Save` với ID 0 dùng lại dòng cũ trong DB nên không vướng unique `(character_id, quest_id)`.

**Khe hở còn lại, không chặn duyệt:** `persistPlayerData` chụp danh sách chờ xoá rồi mới xoá, và cuối cùng xoá cả danh sách. Nếu người chơi nhận lại đúng nhiệm vụ đó giữa hai bước, dòng mới vẫn bị xoá khỏi DB. Kiểu lưu này có từ trước và áp dụng cho cả vật phẩm, pet; nên xử lý ở một task cache riêng.

## 6. Kiểm chứng đã chạy (`GOARCH=amd64`)

| Lệnh | Kết quả |
|---|---|
| `go vet ./internal/... ./cmd/...` | Đạt |
| `go test -count=1` toàn repo, chia hai lượt | Đạt |
| `go test -race -count=1`, 8 gói: `quest`, `activity`, `events`, `medal`, `instance`, `cache`, `domain/character`, `handlers/quest` | Đạt, không có race |
| Build `cmd/gameserver` ra thư mục tạm | Đạt |
| Đối chiếu DB compose, chỉ đọc | Khớp seed |

`N1` và `N2` được tái hiện bằng test tạm nạp qua `-overlay`, không ghi file vào repo. `N3`–`N6` xác định bằng đọc code. Chưa chạy 3 hàm DB với dữ liệu ghi vì ràng buộc chỉ đọc; phần smoke test đó dựa vào báo cáo của Gemini.

## 7. Điều kiện `PASS`

1. `N1`–`N3` sửa xong, mỗi lỗi có test đỏ trước, xanh sau.
2. `N4`–`N8` làm cùng lượt, hoặc ghi rõ lý do hoãn.
3. Cập nhật `docs/memory/` cho `N2`, `N3` và dòng `FIX_77` trong `CHANGELOG_FIXES.md`, hiện còn ghi "đang chạy nghiệm thu cuối".
4. Ghi kết quả vào `.handoff/RESULT_FIX77_R1.md`.

## 8. Vòng 2: `FIX_77_R1` (`30d7f4ad..daae0aab`)

**Kết luận: `PASS`.** Đủ 4 điều kiện ở mục 7. Một commit mới, không amend; không đụng `.as`, H5, `.handoff/`, `quietMethods`.

### 8.1. Từng mục

| Mục | Kết quả | Kiểm chứng |
|---|---|---|
| `N1` | Đạt | `rand.Intn(n)`. Với code cũ, `roll(100) < 10` trúng 10.000/10.000 lần |
| `N2` | Đạt | Cờ `issued`; bảng đã phát thì chỉ trả ô còn lại, kể cả rỗng. Trạng thái lưu trước bản này trong cùng ngày cũng được nhận đúng. Với code cũ, mở lại ra 10 nhiệm vụ mới |
| `N3` | Đạt | Phát cả hai sự kiện; `DailyActService.OnQuestFinished` bỏ qua type 7. Test đi qua `FinishQuest` và `Bus` thật |
| `N4` | Đạt | Cả `AbandonQuest` nằm dưới `lockChar`. Nơi gọi duy nhất là handler và không giữ khoá sẵn, nên không tự khoá chết |
| `N5` | Đạt | Khôi phục trạng thái vòng cũ. Chưa từng nhận thì ghi trạng thái rỗng, không khoá lượt. Test đỏ trên code cũ |
| `N6` | Đạt | Hoàn EXP pet ở cả hai nhánh lỗi, trả lại ô, gửi lý do từ chối. Test đỏ trên code cũ |
| `N7` | Đạt | Đủ 8 ca; mục 7 đủ 6 bước lỗi. Danh sách 32 nhiệm vụ `rt=10` và mức phí trong test khớp hoàn toàn DB |
| `N8` | Đạt | Trong DB, 3 hàm mới chỉ còn `postgres` và `service_role`, giống các hàm `daily_act` cũ. 4 hàm `public.*` lại bị kéo theo, thân hàm giống hệt bản cũ, vô hại |
| Tài liệu | Đạt | 3 file `docs/memory/` khớp code; dòng `FIX_77` trong `CHANGELOG_FIXES.md` đã bỏ "đang chạy nghiệm thu cuối" |

### 8.2. Lệnh đã chạy (`GOARCH=amd64`)

| Lệnh | Kết quả |
|---|---|
| Test `R1` với code của `30d7f4ad` (nạp qua `-overlay`, không đổi repo) | Đỏ đúng ở cả 6 test của `N1`, `N2`, `N3`, `N5`, `N6` |
| Test `R1` trên `daae0aab` | Xanh hết |
| `go vet ./...` và `go test -p 4 -count=1 ./...` | Đạt |
| `go test -race -count=1`: `quest`, `activity`, `handlers/quest` | Đạt, không có race |
| Build `cmd/gameserver` ra thư mục tạm; `gofmt -l` | Đạt, sạch |
| Container `mcgame-server` | Đang chạy bản dựng 06:51 ngày 27/12, log không có lỗi |

### 8.3. Còn lại, không chặn duyệt

1. Test trong game theo mục 9 của `TASK_FIX77.md`, trên cả Flash và H5. Thêm hai ca của `R1`: nhận rồi bỏ hết 10 nhiệm vụ treo thưởng thì bảng phải trống; nhận nhiệm vụ treo thưởng thứ 5 phải thấy câu báo giới hạn.
2. Khe hở lúc lưu cache ở mục 5: để một task riêng.
3. `supabase db diff` xuất lại 4 hàm `public.*` mỗi lần: nên tìm nguyên nhân để migration sau gọn hơn.
