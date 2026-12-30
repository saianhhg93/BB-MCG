# RESULT `FIX_82`: Thành Phố Chìm Đắm, Thập Nhị Tinh Cung

**Nền:** `971e9d9b`. **HEAD:** `441116d1`. Chưa `git push`. `git status` chỉ còn `.handoff/`.
**Trạng thái:** xong A → E, `mcgame-server` đã dựng lại lúc 07:12 ngày 28/12/2026. Theo lời bạn, mình làm tiếp `FIX_83` luôn.

## 1. Bốn migration cũ

- Mọi hàm trong 4 file đều đã có trong DB. Ba hàm được định nghĩa lại sau đó trong `20261227002835`, và bản đang chạy khớp bản mới hơn.
- Đã `migration repair --status applied` cho `20261216032011`, `20261216121750`, `20261216142703`, `20261217044404`. Không đụng dữ liệu game.
- `supabase db push --dry-run` giờ báo **đã cập nhật đủ**, nên `make game up` không còn vướng migration.

## 2. Commit

| Phần | Commit | Nội dung |
|---|---|---|
| A1 | `7736af46` | Luật riêng từng trận: giới hạn hiệp, thắng trong một khoảng hiệp, máu boss giữ lại |
| A2 | `380e8b87` | Phó bản vào lại được, NPC do code đặt, tính tuần, migration bảng tuần |
| A3 | `b7259553` | Lượt 5 ải: lõi, 8 tầng đánh, Hải Vương, handler, test trọn lượt |
| B1 + B2 | `e86eb50b` | 7 tầng chọn đồ vật và 5 tầng đố, nhớ |
| B3 | `e32a4b39` | 4 tầng dòng chảy và sóng |
| C | `53bfb61a` | Tinh Cung cho cả nhóm, trả Tinh Toái |
| E, test | `6d1f3b54` | Test cho các luật gỡ ra mà chưa test nào bắt được |
| E, tài liệu | `441116d1` | `sunken-city.md` (mới), 4 file memory liên quan, `CHANGELOG_FIXES.md` |

**B1 và B2 nằm chung một commit ngoài ý muốn.** Commit B1 bị bước kiểm chặn vì test dùng hàm nằm ở file khác, các file vẫn còn trong staging nên đi vào commit sau. Mình không `--amend` theo luật của bạn.

## 3. Chỉ số

`M42` nằm trong file hằng số riêng của gói `internal/application/sunken`. **Có một chỗ khác bảng đã duyệt:** tầng 6 (áp lực) dùng máu 30/45/60%. Mô phỏng cho thấy với máu theo bảng thì ải 4 không đội nào hạ kịp trong khoảng hiệp quy định (0%).

Mô phỏng chỉ dùng đòn thường, không pet, không kỹ năng, nên người chơi thật sẽ dễ hơn:

| Trận | Đội | Kết quả |
|---|---|---|
| Ải 1 | 3 người cấp 100, không đồ | Thắng 100%, 8 hiệp |
| Ải 4 | 3 người đồ ×1,5, hoặc 5 người không đồ | Thắng, 13–14 hiệp |
| Hải Vương, tối đa 5 lần | 3 người đồ ×1,5 | Cấp 60: 93%; cấp 100: 100%; cấp 150: 100% |
| Hải Vương, tối đa 5 lần | 5 người không đồ | Cấp 60: 2%; cấp 100: 100% |
| Hải Vương, tối đa 5 lần | 3 người không đồ | 0% ở mọi cấp |
| Hải Vương khi bị lời nguyền −2 hiệp | 3 người đồ ×1,5 | Cấp 60: 25%; cấp 100 và 150: 100% |
| Tầng cua, ải 4 | 3 người đồ ×1,5 | Cấp 100: 99%; **cấp 150: 6%** (đồ ×2: 100%) |

Tầng cua ở cấp 150 là chỗ đáng theo dõi nhất khi chơi thử.

## 4. Test đỏ trước, xanh sau

- **Đỏ thật trên bản sao `971e9d9b`:** Tinh Cung (người không phải trưởng nhóm mở trận được, người chết mở trận được, thành viên thứ hai không vào trận) và NPC 1700.
- **Test Thành Phố Chìm Đắm** không biên dịch được trên nền cũ vì chưa có hàm, nên không tính là bằng chứng đỏ. Mình kiểm bằng gỡ thử.
- **Gỡ thử 44 luật:** 42 luật bị test bắt. Hai luật còn lại là lớp chặn thứ hai, gỡ đi thì lớp kia vẫn chặn: số người tối thiểu (khung phó bản cũng chặn) và phải đứng trên tầng (trùng kiểm mã phiên).

## 5. Kiểm chứng

| Việc | Kết quả |
|---|---|
| `gofmt -l` các file đổi | Sạch, trừ `star/predef.go` lệch định dạng chú thích từ trước |
| `go vet ./...` | 0 lỗi |
| `go test ./...` | 159 gói đạt (chạy trên `6d1f3b54`, sau đó chỉ thêm tài liệu) |
| `-race` các gói liên quan, `make build` | Đạt |
| Quyền DB | 4 hàm và bảng tuần chỉ cấp `postgres`, `service_role` |
| Log sau khi dựng lại | Không có lỗi mới, chỉ còn cảnh báo cũ `ADMIN_DASHBOARD_SECRET` |

## 6. Khác plan, hoặc plan không ghi rõ

**Thành Phố Chìm Đắm**
- Hải Vương đứng ở map 628, không phải 645.
- Hồi sinh cặp song sinh với 50% máu. Song sinh có 60% máu và 75% công của mức chuẩn. Tù binh khoảng 90% máu trưởng nhóm.
- Tầng 2 cộng 10% cho mỗi nhóm quái. Tầng 10 chỉ cần tối đa 5. Tầng ngọc có 14 viên.
- Tầng chốt cần 3 người, hoặc ít hơn nếu đội nhỏ hơn. Tầng hội đồng chỉ chờ người đang có mặt.
- Đậu chưa nhận được tự trả cho mọi người khi qua cổng hoặc kết thúc.
- Đồng hồ của tầng dừng khi đội đang đánh.
- Ra ngoài vẫn giữ chỗ và không vào phó bản khác được. Rời nhóm thì bị đưa ra.
- Người thường chạm được đồ vật; đánh quái, chọn đường và qua cổng phải là trưởng nhóm.
- Danh hiệu 540/541 khi phá đảo, 542 kèm quà hạng 1.
- **"Quà hạ Hải Vương" chưa có định nghĩa nên chưa phát.**

**Tinh Cung**
- Nhóm vào trận gồm trưởng nhóm và người cùng map, còn sống, không treo máy, không đang đánh. Người bị bỏ lại không mất lượt.
- Lỗi khi mở trận hoặc khi lưu thì hoàn lượt cho tất cả.
- Tinh Toái trả khi lập kỷ lục mới; túi đầy thì gửi thư.
- Mã lỗi −3 của client vẫn chưa dùng.

## 7. Chưa kiểm được

- Flash có nghe `openStarInsMap` không (H5 thì có).
- Vị trí NPC so với hình nền ở 24 tầng.
- Độ khó với kỹ năng và pet thật.

## 8. Nhờ bạn chơi thử

1. H5, 3 người, đi trọn 5 ải. Thua Hải Vương một lần rồi đánh lại, xem máu boss có giữ.
2. Tinh Cung 2 người: cả hai vào trận và cả hai nhận Tinh Toái.
3. NPC 1700 trên Flash có mở bảng Tinh Cung không.
4. 16 tầng có cơ chế, mỗi tầng một lần. Đặt `SUNKEN_TEST_ROUTE` trong `docker/.env` để chọn tầng, xong nhớ xoá.
