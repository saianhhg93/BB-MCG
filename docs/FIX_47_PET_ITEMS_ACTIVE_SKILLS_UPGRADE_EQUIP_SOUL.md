# Báo Cáo Kỹ Thuật - FIX_47 (2026-12-24)

Sửa 5 mục của pet trên Flash và H5: dùng vật phẩm, skill chủ động, sách Mật Thư / Cấm Kỵ / Thánh Thú, cường hóa skill từ trang bị, ô Mệnh Hồn. Không đổi schema.

**Phạm vi kiểm tra:** unit test, race test, seed chạy 2 lần trên database thật và khởi động container. Chưa thao tác trên client Flash/H5 thật.

## 1. Dùng vật phẩm cho pet

**Nguyên nhân:** vật phẩm nhắm vào pet đi chung luồng với nhân vật. Nhiều thuốc không có công thức, cấp yêu cầu bị so với cấp nhân vật, và dùng nhiều cái một lúc không truyền pet đích.

| Nhóm | ID | Tác dụng |
|---|---|---|
| Máu / Mana | thuốc cố định; 1136 (cả hai, 30%), 1137 (5000 + 30% HP), 1138 (5000 + 30% MP) và các thuốc theo % hoặc theo cấp | hồi cho đúng pet được chọn |
| Kinh nghiệm | 961, 962, 964, 1139, 1173, 1451, 1585, 1586, 1587, 1836, 3339 | cộng theo bảng `PET_GROW_ITEM_ADD_EXP` của client |
| Lên cấp | 7250 | mỗi thẻ 1 cấp |
| Thọ mệnh | 1533 (đầy), 1534 (+10000) | tối đa bằng thọ mệnh tối đa |
| Trung thành | 425, 426, 427 | từ chối kèm lý do, vì server luôn giữ trung thành ở mức tối đa 100 |

- Pet lên tối đa cấp nhân vật + 5 và không quá 160.
- Dùng cả chồng chỉ trừ số lượng thật sự cần. Vật phẩm không có tác dụng thì không bị trừ và người chơi thấy lý do.
- Server gửi `onUpdatePet`, `onRefreshPetProp`, và `onAddCharactorSlot` hoặc `onDelCharactorSlot`.
- `useMultiItem` với số lượng âm trước đây có thể nhân chồng vật phẩm; nay bị từ chối.
- Trong trận, thuốc tác dụng lên đồng đội được chọn, và pet dùng được thuốc trong túi của chủ.

## 2. Skill chủ động của pet

**Nguyên nhân:** hiệu ứng phần lớn chỉ nằm trong mô tả tiếng Việt và bảng buff, còn server chạy mọi skill pet theo một công thức chung.

- Mỗi skill nay có hồ sơ riêng: mục tiêu, vùng, chi phí HP/MP, hệ số, buff, tỉ lệ, số lượt.
- Đã chạy thử trong trận giả lập 636 skill chủ động mà pet có thể sở hữu, chúng quy về 133 dạng hiệu ứng: sát thương, sát thương cố định, theo % HP, kết liễu, hút máu, hút mana, hồi máu, hồi sinh, giải trừ, khiên, phản đòn, khiêu khích, độc, khống chế, ấn ký.
- Mô tả không ghi con số thì dùng quy tắc suy luận: +10% mỗi cấp skill, +50% cho bản `◆`, +100% cho bản `★`.
- Skill theo % HP lên Boss bị giới hạn ở 5 lần công kích của pet, và không kết liễu Boss.

## 3. Mật Thư, Cấm Kỵ, Thánh Thú Hủy Diệt

**Nguyên nhân:** server không kiểm tra và không xóa skill tiền đề. Tiền đề lấy từ dòng "Cần có" của từng sách trong database.

| Sách | Skill mục tiêu | Skill tiền đề bị xóa |
|---|---|---|
| 4762 | Mật Thư - Linh Tư | Báo Chi Tấn Tiệp Siêu Cấp + Thụ Bì Ngoại Sáo Siêu Cấp |
| 4763 | Mật Thư - Thần Tuệ | Trí Tuệ Thiên Nhiên Siêu Cấp + Cổ Long Chi Hồn Siêu Cấp |
| 4764 | Mật Thư - Kết Giới Pháp Trận | Long Lân Chi Giáp Siêu Cấp + Vỏ Ngoài Phóng Điện Siêu Cấp |
| 4765 | Mật Thư - Hộ Giáp Linh Động | Ngạnh Xác Hóa Siêu Cấp + Vẻ Ngoài Yếu Ớt Siêu Cấp |
| 4766 | Mật Thư - Giác Ngộ | Tinh Thần Tập Trung Siêu Cấp + Thú Tính Tỉnh Ngộ Siêu Cấp |
| 4767 | Mật Thư - Thần Ảnh | Thần Thánh Phủ Định Siêu Cấp + Thuấn Ảnh Siêu Cấp |
| 4768 | Mật Thư - Khải Thị | Thần Thánh Phủ Định Siêu Cấp + Trì Độn Siêu Cấp |
| 4769 | Cấm Kỵ - Liệt | Trực Giác Dã Thú Siêu Cấp + Mật Thư - Linh Tư |
| 4770 | Cấm Kỵ - Tài | Ma Tâm Siêu Cấp + Mật Thư - Thần Tuệ |
| 4771 | Cấm Kỵ - Cực | Mật Thư - Kết Giới Pháp Trận + Mật Thư - Hộ Giáp Linh Động |
| 4772 | Cấm Kỵ - Diệt | Man Lực Siêu Cấp + Mật Thư - Giác Ngộ |
| 4773 | Cấm Kỵ - Giải | Trì Độn Siêu Cấp + Mật Thư - Thần Ảnh |
| 4774 | Cấm Kỵ - Tán | Thuấn Ảnh Siêu Cấp + Mật Thư - Khải Thị |
| 4775-4779 | Thánh Thú Bảo Hộ - Nộ / Tiếu / Cương / Linh / Bích | **không có** |

- Tiền đề tính ở mọi cấp (1-3). Skill mới bắt đầu từ cấp 1.
- Thiếu tiền đề thì từ chối, nêu tên skill thiếu, không trừ sách và không xóa gì.
- Sách Thánh Thú Hủy Diệt không ghi tiền đề ở database, H5 hay Flash, nên chỉ cần ô trống. Skill học được có tên "Thánh Thú Bảo Hộ - …" theo dữ liệu gốc.

## 4. Cường hóa skill từ Thuộc tính I và II

**Nguyên nhân:** server chưa đọc skill mà bộ trang bị cường hóa (`data_tbl_equipt_suit.si_code_name`).

| Trang bị | Skill pet dùng | Ví dụ với Bụi Thường Thế (2240) |
|---|---|---|
| dưới Tím | bản gốc | Trảm Linh (6903-6905) |
| Tím | `ex_sid1` | ◆Trảm Linh◆ (6906-6908) |
| Cam trở lên | `ex_sid3` | ★Trảm Linh★ (6909-6911) |

- Áp dụng cho mọi bộ có khai báo skill. Hai ô cùng một skill thì lấy màu cao hơn.
- Pet vẫn lưu skill gốc. Bản cường hóa được tính lại mỗi lần tải pet, nên giữ nguyên sau khi đăng nhập lại và tự trở về khi tháo đồ hoặc hạ phẩm chất.
- Bộ Thường Thế chỉ dành cho pet có mã 2246 và 2247, theo dữ liệu gốc.
- Ký hiệu cũ `∮…∮` và `ㄨ…ㄨ` đổi thành `◆…◆` và `★…★` ở database, XML của H5 và file chính của Flash. Bảo Thạch dùng cùng ký hiệu nên cũng đổi theo.

## 5. Ô Mệnh Hồn

**Nguyên nhân:** số ô chỉ lấy từ dữ liệu lưu riêng, nên pet đạt cấp mà chưa có dữ liệu đó vẫn bị khóa.

| Cấp pet | 80 | 100 | 120 | 140 trở lên |
|---|---|---|---|---|
| Số ô mở | 5 | 6 | 7 | 8 |

- Số ô tính từ cấp pet theo bảng `PET_SOUL_LEVEL` của client, nên pet cũ và pet mới đều đúng ngay.
- Khảm, tháo, chuyển ô, tăng cấp và hấp thụ đều được lưu. Chỉ số Mệnh Hồn cộng vào pet và được gửi lại ngay.
- Tăng cấp trừ đúng phần kinh nghiệm còn thiếu. Hai Mệnh Hồn cùng loại không khảm chung một pet.
- Ô chưa mở, pet của người khác hoặc thiếu kinh nghiệm: người chơi nhận được lý do.

## 6. Giới hạn đã biết

- **Skill thiếu dữ liệu:** 3191 không có mô tả lẫn buff, nên không có hiệu ứng. 3984, 3990 và 4894 có buff nhưng không nguồn nào ghi số liệu, nên chỉ gắn trạng thái lên mục tiêu.
- **Thuộc tính buff 41 và 42** (Kết Giới Hấp Pháp, Thần Chi Quỹ Tích, Niết Bàn) chưa áp dụng.
- **Vật phẩm không ghi lượng cho pet** (1976, 2086, 2096, 2934, 5261) bị từ chối và không bị trừ.
- **Thọ Mệnh Đan (1533)** không ghi lượng, nên đang cho đầy thọ mệnh.
- **Thuốc nhiều mục tiêu trong trận** chỉ tác dụng lên mục tiêu được chọn.
- **Flash hiển thị skill có ID từ 7059 trở lên** bằng tên skill tương đương trong bảng cũ. H5 hiển thị đúng tên.

## 7. Kiểm tra

Log đầy đủ: `logs/build_test_fix47_20261224.log` (không đưa vào git).

| Bước | Kết quả |
|---|---|
| `go vet` và `go build` | đạt với mọi gói của dự án |
| `go test -p 4 -count=1` | đạt toàn bộ, gồm `deploytool` |
| `go test -race` trên các gói đã sửa | 0 race |
| Seed `zzz_fix47_pet_items_skills_equip_soul.sql` | lần đầu sửa 232 skill và 54 buff; các lần sau 0 dòng |
| Container `mcgame-server` | Up, 0 dòng ERROR |
| Inline comment mới trong `.go` | 0 |

`go vet ./...` và `go test ./...` vẫn báo lỗi ở `temp/cn_research/tools`: các script nghiên cứu cũ nằm ngoài git, mỗi file có một hàm `main` nên không build chung được. Lỗi này đã có từ FIX_46 và không thuộc server.
