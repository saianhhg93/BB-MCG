# Báo Cáo Kỹ Thuật - FIX_50 (2026-12-24)

Kiểm toán 9 tính năng Cải Tạo Cánh và việc đổi ngoại hình cánh khi thăng cấp, trên Flash và H5. Không đổi schema, không đổi dữ liệu DB nên không có seed.

**Phạm vi kiểm tra:** đối chiếu mã client, test tự động cho cả hai kênh (RTMP và WebSocket), race test, kiểm tra file model, khởi động container. **Chưa thao tác trên client Flash/H5 thật.**

## 1. Bảng kiểm toán 10 mục

Cả 10 mục chạy dưới khóa theo nhân vật (`charLocks`). Từ mục 2 đến 9, nếu lưu DB lỗi thì nguyên liệu và bạc được trả lại.

| # | Mục | RPC Flash/H5 | Trừ / chống dupe | Lưu DB | Stat / ngoại hình | Live push | Trạng thái |
|---|---|---|---|---|---|---|---|
| 1 | Dung hợp cánh | `wingJoin`, `wingSeniorJoin` | Xóa đúng cánh phụ ở cả hai nhánh (FIX_45) | Có | Roll số cố định theo phẩm chất mới | `onDelCharactorSlot`, `onChangeEquiptInst` | **Đã sửa** tỉ lệ dung hợp cao cấp |
| 2 | Tái thiết lập thuộc tính | `changeWingPrefix`, `sureChangeWingPrefix` | 5 (tím) / 15 (cam) × 2937, 50.000 bạc | Khi xác nhận | 4 dòng trong `[min, max]`, Cánh Ánh Sáng thấp hơn 10% | Ô nguyên liệu, cánh, stat | **Đã sửa** |
| 3 | Đổi khóa | `changeWingBind`, `sureChangeWingBind` | 10 × 2843, 30.000 bạc | Khi xác nhận | Chỉ 2 dòng khóa, tối đa 21% | Như trên | **Đã sửa** |
| 4 | Đục lỗ | `addWingHole` | 1/5/25/125/625 × 2907, 50.000 bạc | Có | Tối đa 22 / 33 / 55 (lam trở xuống / tím / cam) | Như trên | **Đã sửa** |
| 5 | Thăng tinh | `addWingStar`, `getStarNum` | 1–5 × 2906 mỗi lần, theo `game_tuning` | Có | 0 → 10 sao | Như trên | **Đã sửa** |
| 6 | Thăng cấp lông vũ | `featherUpdate` | 5 lông + 3021 mỗi lần, kiểm tra túi trước | Có | Lên cấp kế | Ô nguyên liệu, lông mới | **Đã sửa** |
| 7 | Khảm / tháo lông vũ | `getFeatherData`, `addWingFeather`, `featherDel` | Tháo trừ bạc theo màu lông | Có | Lỗ lẻ cộng Người, lỗ chẵn cộng Pet | Cánh, stat, `onRefreshPetProp` | **Đã sửa** |
| 8 | Dung hợp lông vũ | `featherMix` | Công thức + 2 lông + 3017, kiểm tra túi trước | Có | Đúng `nextJewelTid` | Ô nguyên liệu, lông mới | **Đã sửa** |
| 9 | Thăng cấp cánh | `showNewWingPro`, `newWingAdvanced`, `buyCritItem` | 1 × 3627 mỗi lần, tùy chọn 3628 | Có | +3% … +99% cho 4 dòng chính | `onShowNewWingPro`, `updateCritItemNum`, cánh, stat | **Đã sửa** |
| 10 | Đổi ngoại hình | `changeWingRes`, tự đổi ở cấp 5 và 10 | Không tốn gì | `flag.curRescode` | Bảng ở mục 2 | `onWingOn` cho mình và người cùng map | **Đã sửa** |

Hai tên callback trong yêu cầu khác với client thật:

- `onUpdateItem` không có ở client nào. Server dùng `onChangeEquiptInst` cho cánh và `onUpChaSlotStackNum` / `onDelCharactorSlot` / `onAddCharactorSlot` cho túi.
- `onUpdatePet` chỉ sửa từng trường của pet. Toàn bộ chỉ số pet đi qua `onRefreshPetProp`.

## 2. Ngoại hình theo cấp

Ngoại hình mở ở **cấp 5 và cấp 10**, chỉ cho cánh cam. Mã đầy đủ là `2070390` + 6 số trong bảng. Mọi mã trong bảng đều có file Flash trong `frontend/s/res` và trả HTTP 200 trên H5.

| Loại cánh | Cấp 0–4 | Cấp 5–9 | Cấp 10 | HTTP |
|---|---|---|---|---|
| Cánh Ánh Sáng (1675) | `001001` | `007003` | `060003` (suy luận) | 200 |
| Cánh Thiên Sứ (1676) | `004001` | `008003` | `041003` (suy luận) | 200 |
| Cánh Ác Ma (1677) | `003001` | `006003` | `035003` (suy luận) | 200 |
| Cánh Bích Không (1678) | `002001` | `009003` | `047003` | 200 |
| Chiến Thần (1681) | `005003` | như cũ | như cũ | 200 |
| Chiến Thần Hoàng Kim (1911) | `033003` | như cũ | như cũ | 200 |
| Khổng Tước Lam / Đỏ / Vàng (1923 / 1930 / 1931) | `061003` / `062003` / `063003` | như cũ | như cũ | 200 |

**Nguồn của các mã**

- Cấp 5: ghi sẵn trong client Flash (`newWingRescode` trong `WingFuncPanel.as`).
- Cấp 10 của 1678: H5 ghi `WING_BLUE_TOP = 2070390047003`, kèm mã server cũ `2070390060003`.
- Cấp 10 của ba cánh còn lại: **không client nào ghi**. Kho model có bốn nhóm cùng dáng, mỗi nhóm mở đầu bằng màu gốc của một loại cánh: 035 tím, 041 hồng, 047 lam, 060 trắng. Nhóm 047 khớp với mã H5 ghi, nên ba nhóm kia được gán theo màu.
- Nếu có dữ liệu server gốc khác với bảng, chỉ cần sửa `internal/domain/item/wing_looks.go`, hoặc điền `res_code_male2` (cấp 5) và `res_code_female2` (cấp 10) trong DB; giá trị DB được ưu tiên.

**Cách hoạt động**

- Cánh cam lên cấp 5 hoặc 10 tự đổi sang dạng vừa mở. Client không quy định tự đổi hay không; đây là lựa chọn theo yêu cầu của đợt này.
- Người chơi đổi lại dạng đã mở bằng ◄ ► và ô chọn trong tab Thăng cấp cánh.
- Màu nhuộm đỏ/vàng mất khi đổi dạng, đúng như câu nhắc có sẵn của game. Màu nhuộm đặc biệt (`033003`) được giữ nguyên.
- Cánh cam đã qua cấp 5 hoặc 10 trước bản này không tự đổi; người chơi vào tab để chọn.

## 3. Lỗi đã sửa

1. **Tab Thăng cấp cánh sai dữ liệu:** server gửi sai tên trường và thiếu `eid`, `curAdd`, `nextAdd`, `basicPro`. Khi chưa mặc cánh, Flash còn đọc vào giá trị rỗng.
2. **Dạng cánh không bao giờ đổi:** server lấy dạng từ hai cột DB đang trống nên cả ba dạng đều là hình gốc.
3. **Danh sách model chỉ có 23 mã:** dạng cấp 5 và 10 sẽ bị thay bằng hình gốc. Nay có đủ 74 mã `EQUIP_WING` mà cả hai client có.
4. **Nâng một lần và nâng tất cả giống nhau:** client gửi `true`/`false`, server đọc như số nên luôn nâng một lần.
5. **Tháo lông vũ tính sai giá:** tính theo màu cánh thay vì màu lông như client hiển thị. Túi đầy có thể làm mất lông.
6. **Dung hợp lông vũ:** bỏ qua lỗi trừ đồ và lỗi phát thưởng; gửi số Chúc Phúc mà không có vật phẩm vẫn được cộng tỉ lệ.
7. **Tỉ lệ dung hợp cao cấp:** dùng công thức tuyến tính, lệch bảng client (ví dụ 7 cánh lam là 65%, server tính 75%).
8. **Thiếu khóa và hoàn trả** ở mục 2–10: gọi song song có thể trừ hoặc nhận hai lần, lưu lỗi thì mất đồ.
9. **Túi và cánh không cập nhật ngay:** nguyên liệu, lông mới và cánh không được đẩy về client. Pet không cập nhật khi khảm, tháo, mặc hoặc cởi cánh.
10. **Quy tắc khóa:** dùng nguyên liệu khóa nay sẽ khóa cánh khi thăng tinh hoặc khảm; lông thành phẩm chỉ khóa khi có đầu vào khóa. Trước đây luôn khóa thành phẩm và không khóa cánh.
11. **Xác nhận tẩy luyện cũ:** kết quả roll bị hủy nếu cánh đã đổi màu hoặc cấp trước khi xác nhận.
12. **Nhuộm Khổng Tước Vàng (1931):** FIX_49 cho nhuộm sang `063004` và `063005`, nhưng hai mã đó là model khác (bình sữa, cánh pha lê). Nay từ chối và không trừ lông nhuộm.

## 4. Giới hạn còn lại

- **Exp của Cánh Ánh Sáng:** hướng dẫn trong game nói cánh này cần ít Exp hơn, nhưng không client nào ghi con số. Server vẫn dùng chung một bảng.
- **`setWingHide` (ẩn cánh):** cả hai client có gọi nhưng server chưa có hàm xử lý. Việc này nằm ngoài 10 mục nên chưa làm.
- **Giao diện thật:** chưa kiểm tra bằng mắt trên client, nhất là ba dạng cấp 10 suy luận.

## 5. Kiểm tra

| Hạng mục | Kết quả |
|---|---|
| `go build -o bin/gameserver.exe ./cmd/gameserver` | Đạt |
| `go vet` / `go test` mọi gói dự án (gồm `deploytool`) | Đạt |
| `go vet ./...` / `go test ./...` nguyên văn | Báo lỗi ở `temp/cn_research/tools`: thư mục nháp bị git bỏ qua, có nhiều hàm `main` trong một gói |
| `-race` trên 6 gói đã chạm có test | 0 data race |
| Inline comment mới trong `.go` | 0 |
| Model cánh | 74/74 có file Flash và HTTP 200 trên H5 |
| Container `mcgame-server` | Up, không có lỗi khi khởi động (còn cảnh báo có sẵn về `ADMIN_DASHBOARD_SECRET` mặc định) |

Test mới: `internal/application/wing/{remodel,feather,level}_fix50_test.go`, `internal/presentation/rtmp/handlers/wing/remodel_fix50_test.go`. Log: `logs/build_test_fix50_20261224.log`.
