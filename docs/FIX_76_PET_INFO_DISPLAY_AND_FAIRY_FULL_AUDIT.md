# FIX_76: Thông tin Pet bị mất và kiểm toán 8 chức năng Tiểu Tinh Linh (Flash + H5)

Ngày 2026-12-26. Đã kiểm bằng test tự động cho cả hai kiểu kết nối (`rtmp` và `ws`). Chưa thao tác trên client thật.

## 1. Pet mất stat, chỉ số, skill

**Hiện tượng:** tooltip Pet ghi `T.thành: 0`, `Thọ` trống, 5 dòng `Điểm` bằng 0, ô skill trống.

**Nguyên nhân:** tooltip hỏi `gdc(39, petId)`. Server trả thẳng dòng lưu trong DB (`player.get_pet_client`). Dòng này không có `close`, `life`, `attStrength`..., còn skill thì nằm trong `property`; client lại đọc tất cả ở gốc gói tin.

**Sửa:** `gdc(39)` và `getDataPackageClient(39)` trả cùng dữ liệu với bảng Pet (`Pet.ToDTO()`), đã tính trang bị và skill. Áp dụng cho cả pet của người khác (đấu giá, giao dịch, thư, link chat).

**Tác dụng phụ:** gói tin nay có `binded`, nên ô chọn pet của Flash (`LevelSlot`) từ chối pet khóa đúng như client quy định.

## 2. Bảng kiểm toán 8 chức năng Tiểu Tinh Linh

RPC giống nhau trên Flash và H5.

| Chức năng | RPC Flash/H5 | Trừ/Lưu DB | Cộng Stat & Combat | Live Push | Trạng thái |
|---|---|---|---|---|---|
| 1. Khởi tạo, hiển thị | `initCharFairy` | Exp bắt đầu từ 1, trưởng thành từ 500; dòng cũ tự sửa khi mở bảng | Dùng chung công thức với client | Trả cả danh sách | Đã sửa (`-1/49`) |
| 2. Cho ăn: Độ no | `fairyRaise` | Chỉ nhận vật phẩm loại 601–605, trừ đúng số | Độ no tăng thì lực chuyển hóa tăng | `doh`, ô túi, stat | Đã sửa |
| 2. Cho ăn: Exp | `addFairyExp` | Trừ đúng tổng số quả; 10 lần/ngày, đặt lại 0 giờ Việt Nam | Lên nhiều cấp một lần, stat tăng | `exp`, ô túi, stat | Đã sửa ("Sai vật phẩm") |
| 3. Kỹ năng | `onSkill`, `upFairySkill`, `fairySkillConfigChange` | Học trừ 1 sách; nâng cấp trừ 1 rồi 3 sách `3583` | 18 bị động cộng stat, 48 chủ động chạy trong trận | Ô túi, stat | Đã sửa, thêm phần chiến đấu |
| 4. Thủ hộ | `changeFairyState`, `delFairy` | Chỉ một con thủ hộ; lần đầu thì khóa | Chỉ con thủ hộ cộng stat | `state`, `binded`, `onFairyOn/Off` cho cả map, stat | Đã sửa phần stat |
| 5. Nuôi dưỡng | `fairyGrowUp` | 100000 bạc / 39 vàng / 780 vàng cho 20 lần | Trưởng thành tăng thì stat tăng | `gexp`, tiền, stat | Đã sửa |
| 6. Hiệu quả | Client tự tính | Không ghi | Server cộng đúng con số bảng này hiện | Theo các mục trên | Đã sửa |
| 7. Hoán đổi (ngoại hình) | `getFairyResAndList`, `setFairyRes`, `setFairyResList` | 550 vàng; mẫu 15 cần vật phẩm `6885`, mẫu 16 cần `6907` | Không đổi cấp, exp, skill | Tiền hoặc ô túi, mẫu đi theo | Đã sửa |
| 8. Stat nhân vật, relog, trận | Dùng chung | Đọc lại từ trạng thái đã lưu | `statfeature/fairy_bonus.go`, `combat/fairy_skills.go` | `onUPP`, `onInitViewProp` | Mới |

**Nguyên nhân "Sai vật phẩm":** Flash gửi danh sách ô túi dạng ECMA array, server chỉ đọc được mảng thường nên thấy danh sách rỗng.

**Hai lệnh gửi cùng lúc:** mỗi nhân vật có một khóa riêng trong dịch vụ Tinh Linh, nên không trừ hụt hay nhân đôi vật phẩm.

## 3. Thay đổi người chơi sẽ thấy

- Nuôi dưỡng trước đây thu 50000 bạc hoặc 5 vàng, trong khi client ghi 100000 bạc, 39 vàng, 780 vàng. Nay thu đúng giá client ghi.
- Số lần nuôi dưỡng mỗi ngày tăng từ 10 lên 20, để nút "780 vàng cho 20 lần" dùng được trọn gói. Nếu còn ít lần hơn thì chỉ thu số lần còn lại.
- Ngoại hình 8, 9, 12, 13, 14 không bán; 15 và 16 đổi bằng vật phẩm. Quy định này lấy từ client H5.
- Học skill cần đủ cấp trưởng thành ghi trên sách (11–20).

## 4. Phần do server tự chọn hoặc không có trong client

- Điểm mỗi lần nuôi dưỡng thường (1/20 cấp hiện tại) và tỉ lệ bạo kích (bạc: 15% nhỏ; vàng: 5% lớn, 15% nhỏ) không có trong bảng dữ liệu nào.
- Hai client không có dấu hiệu độ no giảm theo thời gian, nên server không trừ.
- Hai client không có lệnh xóa, khóa hay thay skill đã học, nên không làm thêm.
- Skill Bí Diệm ghi giảm 5/8/13% MP, còn dòng debuff của nó ghi 10/15/20%. Server dùng số trên skill.
- `Chi Ngụy` chỉ ghi "có tỉ lệ", không có con số, nên luôn có tác dụng.

## 5. Kiểm tra

Kết quả đầy đủ: `logs/build_test_fix76_20261226.log` (file cục bộ, không vào git).

- `go vet ./...`, build `cmd/gameserver` và toàn bộ test: đạt.
- `-race` trên 12 gói đã sửa hoặc liên quan: 0 race.
- Test mới: `*fix76*_test.go` trong `domain/{fairy,pet,combat}`, `application/{fairy,statfeature,combat}`, `handlers/{fairy,pet,gamedata}`.
- Không đổi cấu trúc hay dữ liệu DB, nên không có seed hoặc migration.
