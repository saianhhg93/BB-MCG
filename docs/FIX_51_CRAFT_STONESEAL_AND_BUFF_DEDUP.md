# Báo Cáo Kỹ Thuật - FIX_51 (2026-12-24)

Kiểm toán 6 tab Chế Tạo, sửa Ấn Thạch DURRAS / Ngọc Kỹ Năng, và sửa buff trùng hiệu ứng, trên Flash và H5. Không đổi schema, không đổi dữ liệu DB nên không có seed.

**Phạm vi kiểm tra:** đối chiếu mã client và bảng dữ liệu, test tự động, race test, khởi động container. **Chưa thao tác trên client Flash/H5 thật.** `EquipFunc.as` không giải mã được, nên luật của trang cải tạo lấy từ bundle H5 và chuỗi hướng dẫn trong `Language.as`.

## 1. Bảng kiểm toán 6 tab Chế Tạo

Mọi bước đều khóa theo nhân vật và ghi sổ nguyên liệu, bạc, vàng, điểm thần tu. Nếu lưu DB lỗi thì tất cả được trả lại. Đồ đang mặc được làm mới chỉ số ngay.

| Tab | Mục | RPC | Lỗi tìm thấy | Sau khi sửa |
|---|---|---|---|---|
| 1. Trang bị | Xem tỉ lệ, chế tạo | `getMakeColor`, `newMake` | RPC giả chế được 2.559 mẫu không có trong danh sách; kiểm tra túi sau khi đã trừ | Chỉ mẫu `makable = 1`; kiểm tra túi trước khi quay; ký tên và chất lượng ghi một lần |
| 2. Cải tạo | Đục lỗ | `getHoleNum`, `holeDig` | Đồ chưa khóa vẫn đục được | Chỉ đồ khóa; kim cương đúng cấp theo lỗ |
| | Thăng cấp | `changeLevel` | Nhận đồ chưa khóa và nguyên liệu thấp | Đồ khóa tím trở lên, nguyên liệu cấp 4–6; cấp 4 mất 1 sao; giữ lỗ, ngọc, chữ ký, ID |
| | Chữ ký | `changeName` | Không kiểm tra cấp nguyên liệu | Nguyên liệu cấp 4 trở lên, 10.000 bạc |
| | Đổi ng.tố, Đổi khóa | `changeElement`, `changeBind` + `sureChange*` | Thiếu kiểm tra khóa và cấp nguyên liệu | Đồ khóa, nguyên liệu cấp 5 trở lên, 30.000 bạc; mỗi lần trả chỉ áp dụng một lần |
| | Đổi hồn | `changeSoul`, `sureChangeSoul` | Kiểu 2 có thể làm giảm giá trị | Kiểu 2 không bao giờ giảm |
| | Đổi chất lượng | `changePrefix`, `sureChangePrefix` | Nhận nguyên liệu cấp 4; xem trước không mất phí | Cấp 5 (−1 sao) hoặc 6; trả phí khi xem trước, kết quả đúng bản xem trước |
| | Phân giải | `equResolve` | Trả nguyên liệu cao hơn nhãn 1–2 bậc | Màu hiển thị − 1, riêng tím Trác Việt giữ tím |
| | Thăng tinh | `starOne`, `starAll` | Tỉ lệ thật lệch một ô so với nhãn | Tỉ lệ đúng nhãn; đá khóa làm khóa trang bị |
| | Khảm nạm | `jewelSet`, `jewelDel` | Tháo ngọc trừ bạc | Trừ vàng bằng 20% giá ngọc; ngọc khóa làm khóa trang bị |
| 3. Ng.liệu | Dung hợp | `materialMixOne`, `materialMixAll` | Kiểm tra túi sau khi trừ | Kiểm tra túi trước; 20% mỗi viên, 6% từ cấp 5 lên 6 |
| 4. Bảo thạch | Nâng cấp | `jewelUpdateOne`, `jewelUpdateAll` | Như trên | Chung một luồng với Ng.liệu |
| 5. Thần khí | Toàn bộ | 18 RPC `magicWeapon*`, `MWTrans`, `succinctMW*`… | Xem mục 2 | Viết lại phần lõi |
| 6. T.bị pet | Thăng cấp, Đổi màu, Đổi khóa, Đổi chất lượng | `petEquLevelUp`, `petEquModColor`, `petEquModBind`, `petEquModPre` | Nhận đồ chưa khóa; lỗi lưu làm mất nguyên liệu và bạc; bước xác nhận không khóa | Chỉ đồ khóa; hoàn trả đủ; thăng cấp hủy bản xem trước cũ |
| | Thăng hoa, Khắc chế | `sublimePetEquip`, `restrainPetEquip` | Không khóa, không hoàn trả, ô bụi cập nhật thiếu `sid`, lỗi không báo | Dùng chung bước với đồ người; pet đổi chỉ số ngay |
| Đồ người | Thăng hoa, Khắc chế, Khí Linh, Trùng Chú | `sublimeEquip`, `restrainEquip`, `updateQiLingProp`, `updateChongZhu` | Thiếu kiểm tra; mất bụi hoặc vàng khi lỗi; đồ đang mặc không đổi chỉ số | Thăng hoa cần đồ khóa, cam Trác Việt, cấp 50 trở lên; hoàn trả; đẩy chỉ số |

## 2. Thần khí

| Mục | Lỗi cũ | Đúng theo client |
|---|---|---|
| Mã đá | So với **loại** vật phẩm 510/511/514/519/522, nên sửa chữa, đổi kỹ năng, hoán chuyển, tái lập, tăng vòng không chạy | Mẫu 2330, 2331, 2356, 3228, 4758 |
| Thăng cấp | Dùng bảng Tăng Vòng, ghi đè chỉ số gốc, vượt cấp 20 | Điểm thần tu, tối đa cấp 20; từ cấp 16 cần nhân vật cấp 100 |
| Chỉ số | Hệ số theo cấp không được nhân; dòng tẩy luyện không tính; hỏng vẫn cộng | Nhân bảng tăng trưởng, tính dòng tẩy luyện, độ bền 0 thì không cộng |
| Hoán chuyển | Đảo ngược món mục tiêu và món nguồn | Món đầu là mục tiêu, món sau biến mất; cùng loại, trừ 10% điểm |
| Tẩy luyện | Khóa dòng nào thì quay dòng đó; luôn 1 đá | Giữ dòng khóa; phí = số dòng mở + số dòng khóa; VIP × 10 lượt |
| Tăng vòng | Một đá lên thẳng vòng 8 | 50 bước theo bảng, thất bại tăng tỉ lệ lần sau |
| Tái lập | Tối đa gấp đôi mẫu, không trừ 40.000 điểm | Tối đa 90% mẫu, trừ đủ điểm |

### Số liệu không có trong client (cần chủ dự án xác nhận)

- Giá thăng cấp: bảng `SPIRITUALITY_COST` được hiểu là **tổng cộng dồn**, mỗi cấp trả phần chênh lệch. Đây là suy luận từ cách client tính hoán chuyển (10%) và phân giải (40%).
- Tăng vòng thất bại cộng 5% cho lần sau (lấy theo Thăng hoa).
- Tái lập rơi đều vào vòng 1–7. Dòng tẩy luyện phân bậc 60 / 30 / 9 / 1%.
- Phân giải thần khí chính cho Thâm Lam Tinh hoặc Thâm Hồng Tinh với tỉ lệ 50/50.
- Không tìm thấy hàm nhận `showVipSuccinctPanel` trong mã Flash đã giải mã; H5 thì có.

Chưa nhân vật nào có Thần khí trong DB, nên không cần chuyển đổi dữ liệu cũ.

## 3. Ấn Thạch DURRAS và Ngọc Kỹ Năng

**Nguyên nhân gốc:** cả hai client coi lỗ đã đục khi giá trị `> -1`. Server lưu lỗ đục rỗng là `-1`, nên đục xong client vẫn hiện chưa đục và không khảm được.

- Lỗ đục rỗng nay là `0`. Dữ liệu cũ `-1` được đọc đúng và tự sửa khi lưu.
- Đục, khảm, tháo, đổi chỗ và tăng cấp đều hoàn trả khi lỗi, đẩy túi và chỉ số trong cùng lượt gọi.
- Test chạy đủ 12 vị trí × 10 lỗ trên cả hai kênh, có so chỉ số trong trận.
- Ngọc Kỹ Năng giữ khóa `"data"` trong phản hồi. Khảm và tháo có hoàn trả, chỉ số đổi ngay.
- Hai file test cũ khẳng định giá trị `-1` đã được thay bằng test mới.

## 4. Quy tắc nhóm buff (`cover`)

Nhóm là `codeName` trong `TBL_BUFF`, đúng như client (`LongBuffCanvas.upLongBuff`). Buff không có `codeName` thì tự là một nhóm. Mỗi nhóm giữ **một** buff: cấp cao nhất, rồi tới thời hạn dài hơn, rồi tới buff mới hơn. Dữ liệu trùng sẵn có tự được dọn khi đọc danh sách.

| Nhóm | Buff | Ghi chú |
|---|---|---|
| `BUFF114044` Chúc Phúc | 2504–2510, 3031, 3308, 3309 | 4% đến 12% |
| `BUFFENEMY` | 313, 314, 1195–1197 | |
| `BUFF100401` EXP nhân vật | 281, 762–765, 2709 | x1.5, x3, x4, x5, x6 |
| `BUFF100402` EXP pet | 1538 | x3, đứng riêng với EXP nhân vật |
| `BUFF110963` | 2435–2439 | |
| `BUFF103061`, `BUFF102751` | 1365; 1203 | Mỗi nhóm riêng |
| Nữ thần | 2688–2691 | Bốn hiệu ứng khác nhau, cùng tồn tại |
| `BUFF102941` | Buff danh hiệu | |

Khi dùng buff **yếu hơn** buff đang có: H5 hiện bảng hỏi (hiệu lực 2 phút, dùng một lần), Flash chỉ hiện thông báo. Vật phẩm chỉ bị trừ khi người chơi đồng ý.

## 5. Thay đổi người chơi sẽ nhận thấy

- Thăng tinh, phân giải và đổi chất lượng khó hơn trước, vì nay khớp với nhãn client.
- Tháo ngọc tốn vàng thay vì bạc.
- Phần lớn trang cải tạo, kể cả đồ pet, chỉ nhận đồ đã khóa.
- Thần khí chính mới nhận có chỉ số gốc thấp hơn, tăng lên bằng cấp và vòng.

## 6. Quality Gate

| Kiểm tra | Kết quả |
|---|---|
| Inline comment mới trong `.go` | 0 (gồm cả file mới) |
| `go vet ./internal/... ./cmd/... ./pkg/...`, build `bin/gameserver.exe` | Đạt |
| `go test -p 4 -count=1 ./...` | 148 gói đạt, 0 lỗi |
| `go test -race -p 1` các gói đã sửa | 28 gói đạt, 0 race |
| Seed / migration | Không có |
| Container `mcgame-server` | Up; log chỉ có cảnh báo cấu hình `ADMIN_DASHBOARD_SECRET` mặc định |

File Go trên 350 dòng còn lại (`main.go`, `item/service.go`, `item/handler.go`, `display_contract.go`, `pm_operation.go`) đã dài như vậy từ trước; đợt này không tách. Log: `logs/build_test_fix51_20261224.log` (thư mục `logs` không nằm trong git).
