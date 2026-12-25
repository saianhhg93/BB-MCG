# FIX_57 — Mật Bảo, Hồn Khí, Phù Văn, Thám Hiểm Di Tích, Mê Huyễn Động, Tinh Linh và lỗi #2044

Áp dụng cho Flash và H5. Tên RPC, tham số và callback đối chiếu từ `docs/client/*.as`, bundle H5, `frontend/h5/data/*.xml` và database.

## 1. Mật Bảo
| Lỗi | Nguyên nhân | Sửa |
|---|---|---|
| Dùng nhiều sách một lần thì mất sách, không học được | `useMultiItem` không biết sách công thức | Chuyển sang `useItem`: học một công thức, trừ một cuốn |
| Số lần chế tạo còn lại không đổi | Server gửi `updateLimitMakeTimes`, callback không có ở client nào | Gửi `updateMysTreMakeTimes` với một số |

- Cả 66 sách 5042..5107 đều học được qua hai cách, và bảng công thức nhận dữ liệu mới ngay.
- Mỗi lần chế tạo tăng 10 điểm thuần thục, trừ nguyên liệu và đưa Mật Bảo vào túi.
- **Chưa tái hiện được** lỗi "dùng từng cuốn mà vẫn đỏ": đường `useItem` đã đúng trong code trước khi sửa. Nếu còn gặp, cần ID cuốn sách và log lúc bấm.

## 2. Hồn Khí và Phù Văn
| Lỗi | Nguyên nhân | Sửa |
|---|---|---|
| Kẹt ở Lv2 | Server đọc sai cột giá | `cost_num` trừ Bí Ngân, `cost_sil` trừ Ngân Phiếu; đẩy lại cả hai số dư |
| Từ chối mà không báo gì | Trả rỗng | Báo lý do bằng tiếng Việt và trả trạng thái hiện tại |
| Ô phù văn thêm không mở | Không ghi cờ mở ô | Mỗi cặp ô (Nhân vật và Pet) mở ở Lv 5, 10, 15, 20, 25, 30, 40, 50; dữ liệu cũ tự sửa khi nạp |
| Thay phù văn làm mất viên cũ | Ghi đè | Viên cũ về túi; túi đầy thì giữ nguyên |
| Túi phù văn, túi Bí Ngân mở không ra gì | Thiếu nội dung và loại thưởng 119 | Thêm loại thưởng và 136 dòng seed cho 5132..5216, 5238..5243, 5280 |

Lên cấp thất bại vẫn trừ cả hai loại tiền.

## 3. Thám Hiểm Di Tích
Dữ liệu gốc để NPC ở map tạm vì script gốc tạo chúng khi chơi. Tầng 1 (map 582) nay chạy như sau:
1. Đánh 5 Quái Nguyên Tố (2481..2485), mỗi con rơi một bảo thạch (6099..6103).
2. Khảm vào 5 bia đá (2476..2480), mỗi bia một viên.
3. Đủ 5 bia thì cổng Di Chỉ 2 hiện ra.

Các tầng 583..588 đi được bằng cổng. Ở tầng cuối, hạ hai thủ lĩnh thì NPC đưa ra ngoài xuất hiện.

## 4. Mê Huyễn Động
- Cửa vào dẫn tới map phụ bản **2003**. Trước đây dẫn tới 2001, một map thường trùng tên.
- 2003: hạ Vong Hồn thì mở cổng sang 2004. 2004: hạ hai Cự Ma Chiến Tướng thì Cự Ma Mê Huyễn xuất hiện, hạ nó thì mở lối ra.
- Nhiệm vụ 5241..5243 có thêm điều kiện hoàn thành theo lời văn nhiệm vụ.

## 5. Lỗi Flash #1010 và #2044
- **Lục Tiên Cảnh (#1010):** `onAddChaQuest` thiếu `d.data`. Mọi nơi gửi nay dùng chung `quest.AddQuestPayload`. Map đích 505 vốn đã đúng.
- **Tinh Linh (#2044):** server gửi ID tinh linh thay cho mã model. Nay gửi `resCode` kiểu `int64` từ template hoặc ngoại hình đang dùng. Người chơi khác thấy Tinh Linh, và nó còn nguyên sau khi đăng nhập lại hoặc đổi map.
- Tinh Linh 19..22 không có file model ở máy này lẫn nguồn gốc, nên tạm dùng model của Tinh Linh 1.

## Phần suy luận, cần chơi thử để xác nhận
- Bảo thạch nào khớp bia nào: suy từ ngũ hành của quẻ.
- Vị trí một số NPC trên 2003, 2004, 587, 588; cấp và EXP của quái.
- Vật phẩm 5208 ghi "tối đa 1000": mức thấp nhất đặt là 100.

## Chưa làm
- Rương 1625, 2488..2491, 2497, 2506, 2510; NPC 1623, 2494; lính gác 2501..2505, 2511: không có dữ liệu nội dung hoặc cơ chế.
- Điều kiện mở cổng của các tầng 583..587 không rõ, nên để mở.
- Tổ đội dùng chung tiến độ, nhưng mỗi trận vẫn đánh một mình. Tiến độ nằm trong bộ nhớ, mất khi server khởi động lại.
- Trên Flash, quái đã hạ còn hiện tới lần vào map sau; bấm vào sẽ có thông báo.
- Không tìm thấy công thức chỉ số của Tinh Linh, nên Tinh Linh hộ vệ không cộng chỉ số.

## Kiểm tra
- Test hồi quy `*fix57*` chạy cả hai giao thức cho 5 mục (payload nhiệm vụ kiểm tra ở tầng service, dùng chung cho hai client).
- `go vet`, build và toàn bộ `go test` xanh. `-race` trên các package đã sửa: không có data race.
- Seed chạy hai lần không lỗi; `mcgame-server` dựng lại, chạy ổn, log không có lỗi.
- **Chưa** chơi thử trên client Flash hoặc H5 thật.
