# REVIEW `FIX_90`: Tự động hoàn thành nhiều phụ bản

**Kết quả:** **PASS, ĐÃ ĐÓNG** ở `2ef7a5b9` (29/12/2026). Lần đầu chưa PASS vì R1–R3; cả ba đã sửa xong, xem mục 5. **Chưa chơi thử.**
**Người review:** Claude. **Phạm vi:** `5c35ded6` đến `286b81b0`, nền `8f4be4ae`.

## 1. Đối chiếu TASK

| Phần | Kết quả |
|---|---|
| **A** Hàm SQL | Đạt. Đúng ba hàm, quyền chỉ cho `service_role`, migration đã ghi nhận trên DB sandbox. Test DB thật đạt, không để lại dòng `run_id = 0` nào |
| **B** Hàng đợi và thời gian | Đạt. Thứ tự cố định, offline chạy tiếp từ đúng lúc phụ bản trước xong, lượt miễn phí theo cấp thật |
| **C** Bắt đầu và hủy | Đủ tám điều kiện, đúng thứ tự trừ và hoàn. **Có lỗi R1** |
| **D** Nhận thưởng, handler | Đạt. Rút thưởng một lần, túi đầy thì giữ lại, lỗi lưu thì trả lại hết. `taskSweepSure` hết panic |
| **E** Nối dây, tài liệu | Đạt |

## 2. Phải sửa ở lần review đầu (đã xong)

### R1. Ghi đè ví và dữ liệu nhân vật khi có thao tác khác chen vào

`Start` (`start.go:94`) đọc nhân vật ngay từ đầu. Sau đó nó đọc trạng thái, kiểm lịch sử, kiểm túi, giữ suất, trừ vé, rồi mới ghi lại **cả bản ghi nhân vật** ở dòng 255. Mọi thay đổi trong khoảng đó bị đè bằng số cũ: vàng, bạc, EXP, máu, vị trí.

**Đã dựng lại** bằng test tạm, cho một thao tác khác đổi vàng đúng lúc `Start` giữ suất. Nhân vật có 100 vàng:

| Thao tác chen vào | Vàng đúng | Vàng thực tế |
|---|---|---|
| Nhận 70 vàng (ví dụ bán được đồ đấu giá) | 170 | 100, **mất 70** |
| Tiêu 70 vàng | 30 | 100, **được trả lại 70** |
| Nhận 70 vàng, rồi `Start` lỗi lúc lưu và hoàn phí | 170 | 100, **mất 70** |

Khoảng hở chỉ dài vài truy vấn nên hiếm gặp, nhưng dính tới vàng. Client cho làm việc khác trong lúc chạy tự động, nên chuyện này có thể xảy ra thật.

`CompleteByGold` (`service.go:244`) và `cancelActive` (`cancel.go:84`) đọc rồi ghi ngay nên khoảng hở nhỏ hơn, nhưng cũng không giữ khoá nhân vật của `itemSvc`. Khi lưu lỗi, `CompleteByGold` ghi lại nguyên bản cũ.

**Cách sửa:**
- Mọi chỗ đổi tiền hoặc EXP: giữ `itemSvc.LockCharacter`, **đọc lại nhân vật sau khi đã khoá**, rồi mới ghi. Mẫu là `OpenBench` và `Charge` trong `app/item/bench.go`.
- `Start`: kiểm lại đủ bạc trên bản vừa đọc. Tính bạc khoá và bạc thường đã trừ trên bản đó.
- Khi hoàn phí: đọc bản mới nhất rồi **cộng lại đúng số đã trừ**, không ghi lại bản cũ.
- `LockCharacter` không khoá lồng được, đừng gọi `OpenBench` khi đang giữ nó.
- `cancelWaiting` và `GetAward` đã đọc lại trong khoá, giữ nguyên.

**Test 🔴:** ba dòng trong bảng trên cho `Start`. Cho `CompleteByGold`: lưu trạng thái lỗi trong lúc có vàng mới cộng vào, kết quả phải còn vàng mới. Cho `cancelActive`: chứng minh nó chờ khoá nhân vật.

### R2. Test chưa giữ được năm luật

Code hiện đúng. Mình làm hỏng từng chỗ mà toàn bộ test của `autodungeon` vẫn xanh:

| # | Làm hỏng | Test cần thêm |
|---|---|---|
| 1 | Hủy ô đang đợi không hoàn Sách 3630 | Bắt đầu bằng Sách, hủy, đếm lại Sách |
| 2 | Vé hoàn lại không khoá | Kiểm `IsBound` của vé và Sách hoàn |
| 3 | Hủy ô đang đợi trong ngày mà không nhả suất | Hủy xong **bắt đầu lại cùng phụ bản** trong ngày phải được |
| 4 | Lỗi cập nhật nhân vật khi hủy (cả đang chạy và đang đợi) mà không khôi phục trạng thái | Đặt `updateErr`, kiểm phụ bản vẫn ở chỗ cũ, vật phẩm không thừa |
| 5 | Bỏ hệ số thưởng theo độ khó | Test hiện so hàm với chính nó. Thêm: thưởng EXP tid 11 bằng 125% và tid 12 bằng 150% của tid 10 |

### R3. `supabase/config.toml` còn sửa dở

Báo cáo ghi đã hoàn nguyên, nhưng cây làm việc vẫn có `shadow_port = 55420` thay cho 54320. Lý do đổi hợp lý: Windows giữ dải cổng cũ, không đổi thì `supabase db diff` không chạy ở sandbox.

**Người dùng đã chốt (29/12/2026):** Gemini commit riêng đúng dòng này, và **không** đưa commit đó về `D:\MCG`, giống `1b0bd019`. Ghi mã commit vào `RESULT_FIX90.md`.

## 3. Đã tự kiểm

- `go vet` sạch, `gofmt` sạch, file Go mới đều dưới 400 dòng, không có comment trong thân hàm.
- Toàn bộ test trên HEAD: **162 package đạt, 0 lỗi**. Báo cáo ghi chưa chạy lại sau commit cuối, nay đã có.
- `-race` với năm package trong TASK: đạt.
- 16 phép làm hỏng thử: 10 bị bắt, 6 lọt. Sáu phép lọt gom thành năm dòng ở R2.

## 4. Chưa kiểm

- Chưa bấm thử trên Flash và H5. Flash có tự cập nhật bảng sau khi bấm Bắt đầu hay không vẫn chưa rõ.
- Container `mcgame-server` dựng lúc 19:30, chưa có `FIX_89` và `FIX_90`. Phải chạy `make game up` trước khi chơi thử.

## 5. Review lần hai: `286b81b0` đến `2ef7a5b9`

| Mục | Commit | Kết quả |
|---|---|---|
| **R1** | `878da3b2` | Đạt. `Start` đọc lại nhân vật sau khi khoá và kiểm lại đủ bạc. Hoàn phí cộng đúng số đã trừ. `CompleteByGold`, `Cancel`, `GetAward` đều giữ khoá nhân vật. Test tạm của lần đầu nay xanh cả ba ca |
| **R2** | `2ef7a5b9` | Đạt. Sáu phép làm hỏng từng lọt nay đều bị bắt |
| **R3** | `f077e6e8` | Đạt. Đúng một dòng. **Không đưa về `D:\MCG`** |

**Đã chạy lại trên `2ef7a5b9`:** 162 package đạt, 0 lỗi; `-race` năm package đạt; `go vet` sạch. `gofmt` chỉ báo `cancel.go` vì bản trên đĩa có xuống dòng kiểu Windows; bản trong git là LF, đúng chuẩn.

**Ghi nhận, không chặn:** bỏ khoá nhân vật ở `CompleteByGold` thì chưa có test nào đỏ. Code hiện có khoá đúng. Khi nào sửa file này thì thêm một test giống `TestFix90R1_CancelActiveWaitsForItemCharLock`.
