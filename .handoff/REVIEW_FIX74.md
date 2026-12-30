# REVIEW `FIX_74`: hiệu ứng kỹ năng trong trận

**Kết luận: `PASS`.** Không có lỗi chặn. Có 1 sai khác so với chữ của TASK (`G1`), chấp nhận được và không cần sửa code. Bước tiếp theo là thử trong game theo mục 7 của `TASK_FIX74.md`.

**Phạm vi:** `736a9729..dc34597a` (5 commit). **Người review:** Claude. **Ngày:** 26/12/2026.
**Cách làm:** đọc toàn bộ diff code, test và tài liệu; chạy lại test; đối chiếu bản cũ và bản mới bằng dữ liệu kỹ năng thật. Không sửa code, không ghi DB, không commit. **Chưa nhìn trên client Flash hay H5.**

## 1. Đối chiếu độc lập

Chạy hai bản code song song trong thư mục tạm, cùng hạt ngẫu nhiên, với bảng kỹ năng và buff lấy từ DB cục bộ:

- 3.456 kỹ năng chủ động × 3 người dùng (nhân vật, pet, quái) × 3 hạt × 2 công thức sát thương = **62.208 lượt**.
- Mỗi lượt là trận 4 đấu 5: có người đầy máu, có người đã chết, có quái sắp chết.
- Chạy bản cũ hai lần cho kết quả giống hệt nhau, nên mọi sai khác đo được đều do `FIX_74`.
- Ở lượt trên, kỹ năng Thần Khí của nhân vật thiếu SP nên bị đổi thành đánh thường. Đã chạy riêng 183 lượt ID 4795–4891 với đủ SP. Tiêu Lệ (4840–4842) chỉ nhắm người chơi nên **chưa** được chạy đúng chiêu trong bộ này.

| Kiểm tra | Kết quả |
|---|---|
| HP, MP, SP, sống/chết, buff, người thắng, trạng thái bộ ngẫu nhiên | **0 sai khác** |
| Hợp đồng bộ đếm của client | **0 vi phạm** |
| Đơn vị đã chết bị cho đứng dậy do thêm `skillEff` | **0** trường hợp mới |
| Kỹ năng sát thương không có đạn, không có `gfe` mà bước phát thay đổi | **3 kỹ năng**, xem `G1` |

Test có sẵn (`GOARCH=amd64`): `go vet ./...`, `go test ./...`, `-race` cho `dc/` và `ac/`, build `cmd/gameserver` đều đạt. `gofmt` sạch.

## 2. Năm điểm cần xác nhận

### 1. Phần A1–A3: đạt
- Thứ tự bước đúng: ra chiêu → toàn sân → đạn → trúng đòn → theo sau. Mỗi hành động `11500` mang đúng một trường. Đã xem gói tin của *Hải Vương Hống*, *Phấn Lực Đầu Cầu*, *Kinh Nhận Bích Lũy*.
- `seenGlobal` khử trùng theo vòng, người ra chiêu, vị trí, kỹ năng và mã hiệu ứng.
- `assertPlaybackContract` đếm đúng luật của `BattleStage.as:830`, chặt hơn bản cũ.
- File mẫu bất biến là thật: chép nó cùng test vào code `736a9729`, test vẫn đạt. Tuy nhiên 8 kịch bản không có ca nhiều mục tiêu × nhiều lần đánh, nên không thấy `G1`.

### 2. Phần A4: đạt
- `appendSupportStateAction` đúng luật cùng phe / khác phe, gọi ở đủ 9 hàm đã nêu trong TASK. *Đỡ đòn* và *Đánh ngẫu nhiên* đúng ngoại lệ.
- Hành động mở chiêu của nghề, pet, Thần Khí không còn `SkillEffID`.
- `applySkillBuff` không bị sửa; hiệu ứng được gắn ở nơi gọi, nên không phát lần hai sau đòn sát thương.
- *Thần Ân Khôi Phục*: người đầy máu vẫn có hiệu ứng, mở chiêu không có.

### 3. Phần B: đạt
- SHA-256 của cả 3 file trong commit trùng với bản trong `.handoff/`.
- Thứ tự chọn, bỏ `global` khi `TargetNum < 2`, chỉ giữ đạn cho loại 2 và 4 ở mức hệ, ghi đè DB từng trường, kỹ năng bị động để trống: đều đúng.
- Phủ 3.456/3.456, không dòng nào rơi xuống mặc định. Chỉ dùng mã trong danh mục 69 mã, không có `000463`–`000465`.

### 4. Bất biến và tài liệu: đạt
- Test bất biến của Gemini chỉ so "có" và "không có" mã hiệu ứng trên bản mới, chưa so với bản cũ. Phần đối chiếu ở mục 1 đã bù chỗ này.
- `battle-combat.md` và `CHANGELOG_FIXES.md` khớp code, trừ một câu ở `G1`.

### 5. Ràng buộc: đạt
Không đụng DB, `.as`, H5, `quietMethods`. Không có chú thích trong thân file `.go`. File mới đều dưới 400 dòng.

## 3. Ghi nhận

### G1 (nhẹ): chiêu nhiều mục tiêu, mỗi mục tiêu bị đánh nhiều lần, nay phát lần lượt
`collectMultiTargetSkillCluster` dừng khi gặp lại mục tiêu cũ (`playback_rounds.go:83`) và khi `SkillName` khác (`:121`). TASK yêu cầu kỹ năng không đạn, không `gfe` giữ nguyên từng bước, nên đây là sai khác.

| Kỹ năng | Đang được dùng? | Thời lượng ước tính cũ → mới |
|---|---|---|
| 3806 *Đồ Long Thức* | Có: quái 542 *Ác Thần*, 634 *Phù Thủy Phương Đông* | 3,6 → 12,9 giây, chỉ khi mục tiêu chết giữa chuỗi |
| 6817 *Phong Bạo Đao Kiếm* (tới 10 mục tiêu × 4) | Không thấy quái, sổ tay pet, vật phẩm nào dùng | 4,7 → 32,7 giây |
| 3671 (kỹ năng test) | Không | 4,3 → 8,0 giây |

Kỹ năng có đạn cũng dài ra, nhưng đó là theo TASK (mỗi lần đánh một viên đạn): 6378 *Liên Trảm Chữ Thập* 4,3 → 31,4 giây (không thấy ai dùng), 4890 *Tiêu Nộ* 8,7 → 11,7 giây.

**Vì sao chấp nhận:** cách cũ gộp hai lần bị thương của cùng một đơn vị vào một bước. Trên Flash, `behavior()` (`BattleCreatureView.as:569`) phát lại animation từ đầu, nên hai hành động nhiều khả năng chỉ báo xong một lần và trận có thể đứng. Cách mới an toàn hơn. *Đồ Long Thức* khi mục tiêu không chết vốn đã mất khoảng 16 giây ở cả hai bản.

**Để `FIX_75`:**
- Gom theo đợt: lần đánh 1 của mọi mục tiêu, rồi lần đánh 2. Làm việc này **trước khi** gán 6378 hoặc 6817 cho pet hay quái.
- Sửa câu "Skills with neither bullet nor global effect follow the exact legacy playback sequence" trong `battle-combat.md`, và thêm kịch bản 2 mục tiêu × 2 lần đánh vào test.

### G2 (có từ trước, không do `FIX_74`): chiêu giảm chỉ số của quái có thể không có tác dụng
Trong 453 kỹ năng loại 6 nhắm vào địch, 202 kỹ năng không để lại buff nào ở cả 3 lần thử khi do quái dùng, trong đó **36 kỹ năng đang được quái sử dụng**. Một phần có thể do tỉ lệ thấp. Phần còn lại nhiều khả năng do `applySkillBuff` bỏ qua buff không quy được về một trạng thái đã biết. Người chơi sẽ thấy quái ra chiêu mà không có hiệu ứng. Nên kiểm ở `FIX_75`, vì đây là lỗi luật chơi chứ không phải hình.

## 4. Khi thử trong game

Làm theo mục 7 của `TASK_FIX74.md`, chú ý thêm:
- *Tiêu Lệ* của Thần Khí trong PvP: 2 mục tiêu × 2 lần, có đạn. Đây là ca chưa có trong bộ đối chiếu.
- *Âm Hưởng Cuồng Triều*: cảnh nốt nhạc 1,63 giây có quá lâu không.
- Quái 542 hoặc 634 dùng *Đồ Long Thức* khi có người chết giữa chuỗi.
- Quái giảm chỉ số mà không hiện gì là `G2`, không phải lỗi `FIX_74`.
