# NGHIỆM THU `FIX_54`: `PASS WITH NOTES`

- **Ngày:** 25/12/2026. **Phạm vi:** `8f745fe0..8e65ef1c` (4 commit cục bộ, chưa `git push`).
- **Kết luận:** mã và triển khai đạt, được phép test trong game. Hai ghi chú cần xử lý: một câu sai trong changelog và bảng huy chương H5 (lỗi có từ trước).

| Điểm | Kết quả | Bằng chứng |
|---|---|---|
| Dấu kết thúc trận | Đạt | `EndMarkerType` có ở `commands.go`, `round_support.go`, `timeout_rounds.go`. `watchdog.go` và `pet_duel.go` vẫn gửi `type: 0`. |
| `battlePlayEnd` | Đạt | WS: Sao thắng có trả lời kể cả khi `OnBattleEnd` lỗi, còn lại trả `nil` ở cuối hàm. RTMP vẫn luôn có trả lời. Không nằm trong danh sách notify. |
| `s.time` | Đạt | Gửi mili giây; tính điểm dùng `elapsedMs / 1000`. |
| Chốt cung quá giờ | Đạt | `SettleExpired` chạy trước khi tính chỉ số lúc đăng nhập, và trong `Begin`, `ClickWarMap`. |
| Tinh Toái | Đạt | 5 phút mỗi viên, không trừ quá số cần, kiểm tra chủ và loại, `finishDate` không nhỏ hơn `now + 2s`; cung quá giờ trả `n = 0`. |
| Dữ liệu gửi client | Đạt | Cung rảnh gửi `-1` ở cả ba nơi; DB giữ `0`; `tid` theo cấp hiện tại. |
| `ClickWarMap` | Đạt | `-2` chưa đủ cấp, `-5` hết lượt, `0` thiếu nhân vật. Tạo trận lỗi: hoàn lượt cho mọi thành viên, trả `0`, không gửi `updateWarMapStatus`. |
| Tiền luyện cung | Đạt | Trừ `money` hoặc `moneyBind` theo `SelectedMoneyType`, không trừ `Gold`; có `onMinusMoney`. |
| Phạm vi | Đạt | Không có thay đổi DB, seed, bundle, SWF; không làm mục 7 của `TASK.md`. |
| Triển khai | Đạt | Container tạo lúc 18:34:08, sau commit mã cuối (18:32:25). Server đang chạy. |
| Tài liệu | Cần sửa 1 câu | Xem ghi chú 2. |

**Đã tự chạy lại (`GOARCH=amd64`):** `go vet ./...` đạt; `go test ./...` 151 gói đạt; `-race` 9 gói đạt; `gofmt` sạch. Chưa thử trong game.

## Ghi chú 1: bảng huy chương H5

**Không gỡ `upMedal` khỏi danh sách notify.** `FIX_54` không gây ra lỗi này.

- H5 gọi `notify('upMedal')`, nên trước đây cũng bỏ qua `_result`.
- H5 chỉ làm mới bảng khi nhận callback `onUpMedal` (khi đó nó tự gọi lại `getMedalInfo`). Server chưa bao giờ gửi callback này.
- **Phân giải huy chương bị cùng lỗi:** H5 chỉ dùng `_result` của `breakMedal` để nhận `"ban"`, và chờ callback `onBreakMedal` để làm mới. Server cũng không gửi.
- Theo mã, dữ liệu vẫn được lưu; đóng rồi mở lại bảng sẽ thấy đúng.

Đề xuất `FIX_55`: sau khi thành công, trên WebSocket, gửi thêm `onUpMedal` / `onBreakMedal` với `opResultWire(res)` (H5 cần `medalExp`). Flash giữ nguyên vì đọc `_result`.

## Ghi chú 2: câu sai trong `CHANGELOG_FIXES.md`

Dòng `FIX_54` ghi "Dấu kết thúc trận gửi `type=1` cả cho trận thường". Thực tế server cũ **luôn gửi `type: 0`**, nên bảng tổng kết Sao không mở. Nên sửa bằng một commit tài liệu trước khi push.

## Ghi chú 3: nhỏ, không chặn

1. `git status` có thêm `M docs/memory/battle-combat.md`, giống `dress-system.md`: chỉ khác kiểu xuống dòng, không có khác biệt nội dung.
2. Log 25/12 lúc 11:06 có vài dòng `FATAL` do server khởi động trước khi database sẵn sàng. Server tự khởi động lại và chạy từ 11:07.
3. Server không gửi cập nhật túi đồ sau khi trừ Tinh Toái (có từ trước). Khi test mục 8, xem số viên trong túi có cập nhật ngay không.
4. Khi test mục 5 trên H5, bảng huy chương không tự đổi sau khi nâng là lỗi đã biết ở ghi chú 1, không tính là `FIX_54` hỏng.

---

# NGHIỆM THU `FIX_53`: `PASS`

- **Ngày:** 24/12/2026. **Phạm vi:** `9de8bdcf..8f745fe0` (3 commit cục bộ, chưa `git push`).
- **Kết luận:** đạt phần mã, bundle, triển khai và tài liệu. Còn chờ test 8 mục trong game trước khi push.

| Điểm | Kết quả | Bằng chứng |
|---|---|---|
| `us` rỗng | Đạt | Map rỗng trả thành công, không ghi DB. Tham số không phải map vẫn `ErrInvalidArgs`. |
| Cờ `dressHide`/`wingHide` | Đạt | `updateCharacterSettings` bỏ qua hai key và giữ giá trị đang có. |
| Giới hạn tần suất | Đạt | Cả hai RPC là 50 ms. |
| `pushDressState` | Đạt | Hiện: `onEquipOn` → `onSetRes`. Ẩn/cởi: `onEquipOff` → `onSetRes` → `onEquipOn` vũ khí. Biến hình: chỉ `onSetRes`. |
| Adapter WebSocket | Đạt | Thoát ngay nếu không phải WebSocket; sao chép map/slice trước khi sửa; giữ kiểu của `resCode`. |
| Bundle H5 | Đạt | Áp 3 thay thế lên bản `9de8bdcf` cho kết quả giống từng byte với bản đã commit. `node --check` đạt. |
| `.gz` và Nginx | Đạt | `.js`, `.gz` giải nén và hai kiểu tải qua cổng 8888 cùng SHA-256 `ffd43fc01d102ab4…`. |
| Triển khai | Đạt | Mã nguồn server sửa xong trước lúc tạo container (17:29:56). Log không có `ERROR`/`panic` từ đó. |
| Tài liệu | Đạt | Nội dung khớp mã; dòng `FIX_53` liền bảng; link memory đã có. |
| Commit | Đạt | 18 file đều thuộc phạm vi; không có `.handoff`, `temp`, log hay `.env`. |

**Đã tự chạy lại (`GOARCH=amd64`):** `go vet ./...` đạt; `go test ./...` 149 gói đạt; `-race` 5 gói đạt; `gofmt` sạch.

## Ghi chú, không chặn

1. `git status` hiện `M docs/memory/dress-system.md`, nhưng `git diff` không có khác biệt nội dung. Không cần commit.
2. `CHANGELOG_FIXES.md` có 4 chỗ ngắt bảng ở dòng 74–80, đã có từ trước `FIX_53`.
3. Go trên máy này mặc định 32-bit. Phải đặt `GOARCH=amd64`, nếu không vet và test sẽ báo lỗi tràn số.
4. Hình thời trang của H5 trong trận đấu chưa được xác minh (ngoài phạm vi).

## Bổ sung sau khi test H5 (24/12, 18:05)

Người dùng báo cánh và thời trang trên H5 đã ổn. Console có thêm `scene result for unknown txid 188`.

- **RPC:** `battlePlayEnd` (`conn_id 3`, `txid 188`, gọi 18:05:50.781, trả `_result` 18:05:50.820).
- **Nguyên nhân:** trận thường, H5 gọi kiểu `notify` nên không chờ trả lời, còn server vẫn gửi `{success, rewards}`. Vô hại: thưởng đi qua callback riêng.
- **Không thêm `battlePlayEnd` vào `wsNotifyOnlyRPCList`.** RPC này là Dual-mode: bảng tổng kết phó bản Sao gọi và chờ `{r, s}`. `ws_notify_rpcs_test.go` đang khóa đúng quy tắc này.
- **Cách sửa đề xuất (chưa duyệt):** cuối `EndBattle` (`handlers/combat/battle.go`), nếu là WebSocket và không phải trận Sao thì trả `nil, nil`. Trận Sao, Flash và hai nhánh trả sớm giữ nguyên.
- **Cùng loại, cần xét riêng:** H5 chỉ gọi kiểu `notify` với `us`, `upMedal`, `mazeLeave`, `preySoul`, `resetTalentSlot`, `upTalentStone`, nhưng chúng không có trong danh sách. Test hiện xếp hầu hết vào nhóm cần trả lời, nên phải soát từng RPC trước khi đổi.
- **Nghi vấn khác, chưa test:** server luôn gửi dấu kết thúc trận với `type: 0`, trong khi cả hai client chỉ mở bảng tổng kết Sao khi `type` khác 0 và `result == 1`. Có thể bảng này không bao giờ hiện.

---

# Chốt nghiệm thu `FIX_52` (sau chỉnh câu chữ)

**Kết luận: `PASS`** cho code, dữ liệu và commit `9de8bdcf`. Không cần sửa thêm gì trong repo.

**Chưa test Flash ngay được:** nginx đang phục vụ 2 file SWF hỏng. Phải làm mục 2 trước. `git push` chỉ sau khi 9 mục test đạt.

**Ngày:** 2026-12-24. **Phạm vi:** `7b3643cb..9de8bdcf`, 16 file.

## 1. Kết quả kiểm tra

| Điểm | Kết quả |
|---|---|
| 22 trường | Đúng đủ 22 (10 + 7 + 5), câu chữ khớp bản đã duyệt. 141 mục còn lại không đổi. |
| 4 túi `5187`, `5188`, `5193`, `5194` | Tên và mô tả trong SWF vẫn đúng |
| SWF so với bản gốc | 43 và 128 chỗ đổi, đều nằm trong danh sách dịch và 4 túi. Không có thay đổi lạ. |
| H5 XML | `crlf=0` cả 5 file; `.gz` và mã `index.xml` đúng |
| `gofmt`, CHANGELOG | 2 file đã sạch; bảng đã liền |
| `TestFix52CombatInvariance` | Tôi chạy lại với `-race`: 0 khác biệt, không bị bỏ qua |
| Seed và JSON | Khớp đủ 149 lệnh, đúng thứ tự và nội dung |
| DB | Khớp 163/163 trường; mã băm 4 bảng đúng với báo cáo |
| Git | 5 commit, 4 mã cũ giữ nguyên, `origin/main` vẫn ở `1331adad`. Không commit nhầm file. |
| `go vet`, build, `go test ./...` | Đọc log của Gemini: đều `0`. Tôi không chạy lại toàn bộ. |
| Seed lần 2, tool lần 2, thử rollback | Theo báo cáo của Gemini. Test xác nhận các file client đã commit không đổi khi vá lại. |

## 2. Phải làm trước khi test Flash

**Hiện tượng:** file trên đĩa và trong git đúng, nhưng file tải qua `http://127.0.0.1:8888` thì sai.

| File | Trên đĩa | nginx đang gửi |
|---|---|---|
| `s/sv/6a41a5ba...` | `36d514ffcbc1` | `f1338d857e8c` |
| `s/res/73d7c51b...` | `7905478dfcc2` | `c25e7be422da` |

nginx gửi nội dung của bản trước (`d5e09f19`) nhưng cắt theo độ dài của bản mới, nên file không giải nén được. Đọc file ngay trong container thì đúng, vì vậy nguyên nhân có vẻ là bộ nhớ đệm `sendfile` với thư mục gắn từ Windows. Chờ 75 giây không tự hết. 10 file H5 không bị ảnh hưởng.

**Cách xử lý:**

1. `docker restart mcgame-rtmp-edge`. Người đang chơi sẽ bị ngắt kết nối.
2. Kiểm lại hash. Hai dòng của mỗi file phải giống nhau:

   ```bash
   for f in s/sv/6a41a5ba5c0006ab4e0c1321a2b05027 s/res/73d7c51b6d3b9dd6252ba98408212f90; do
     curl -s http://127.0.0.1:8888/$f | sha256sum; sha256sum < frontend/$f
   done
   ```

3. Vẫn lệch thì dừng và báo lại, chưa test Flash.
4. **Xóa cache Flash và trình duyệt.** `/s/res/` được cache một năm; máy nào đã tải bản hỏng sẽ giữ nó cho tới khi xóa.

Lần sau, mỗi khi vá SWF cần khởi động lại `mcgame-rtmp-edge` và kiểm hash qua HTTP, không chỉ kiểm file trên đĩa. Nên bổ sung bước này vào quy trình triển khai ở đợt sau.

## 3. Thứ tự còn lại

1. Làm mục 2.
2. Test 9 mục trên Flash và H5 (bảng ở `RESULT.md` §10).
3. Đạt hết thì `git push origin main`. Có mục lỗi thì chưa push và báo lại.

---

# Lần nghiệm thu trước: Đợt 1 — `FIX_52` (`7b3643cb`)

**Kết luận: `PASS WITH NOTES`**

- **Vào game test:** được, không có lỗi nào chặn.
- **Trước khi `git push`:** nên sửa nhóm câu chữ ở mục 4.1 và 2 file `gofmt`.
- **Ngày:** 2026-12-24. **Phạm vi:** `1331adad..7b3643cb`, 4 commit, chưa push.

Bản nghiệm thu đợt điều tra trước nằm ở `.handoff/REVIEW_DIEU_TRA_20261224.md`.

## 1. Tôi đã kiểm những gì

| Việc | Cách kiểm | Kết quả |
|---|---|---|
| `go vet` các gói đã sửa | Tự chạy | Đạt |
| Test liên quan `FIX_52`, gồm `TestFix52CombatInvariance` | Tự chạy | Đạt: 4.934 skill, 6.436 buff spec, 0 khác biệt |
| `-race` 8 gói (`item`, `scene`, 4 gói handler, `rtmp`, `patch_item_text`) | Tự chạy | Đạt |
| `go test ./...` toàn bộ, `-race` gói `combat` | Đọc log của Gemini | Các mã thoát đều `0`, không có `FAIL`. Tôi không chạy lại. |
| Hai file SWF | Tự so từng byte với bản sao lưu | Đạt, xem mục 2 |
| XML H5, `.gz`, `index.xml` | Tự so với bản sao lưu | Đạt: chỉ đổi 98 skill, 10 buff, 22 nhiệm vụ, 1 NPC |
| Dữ liệu DB | Truy vấn chỉ đọc, so đủ 163 trường | Khớp 163/163 |
| Bản sao lưu | Kiểm lại hash 177 file | Khớp hết |
| Chạy seed lần 2, thử rollback | Đọc báo cáo và đọc file seed | Không chạy lại, vì sẽ ghi vào DB |
| Trong game (Flash, H5) | Chưa ai kiểm | `CHƯA KIỂM` |

## 2. Kết quả từng task

### Task 1: `setWingHide` — đạt

- Trả về `bool`, lỗi trả `-1`. Giới hạn 400ms. Không nằm trong danh sách chặn `_result` của H5.
- Lưu trong `interfaceData`, giữ nguyên các khóa khác. Lưu thất bại thì trả lại giá trị cũ.
- Đã áp ở mọi nơi gửi hình cánh: vào map, vào trận, đăng nhập, mặc cánh, nâng cấp/nhuộm, đổi thời trang.
- `BuildCharacterAppearance` vẫn trả mã cánh thật. Đường tính chỉ số không bị đụng tới.
- Ẩn thời trang: chỉ chuyển phần đọc cờ sang hàm dùng chung, cách xử lý như cũ.

**Thiếu test (không chặn):** chưa có test tự động cho 3 trường hợp `TASK.md` yêu cầu, gồm đăng nhập, vào map và gửi tới người cùng map. Tôi đã đọc code và thấy đúng. Mục 2 và 3 của bảng test thủ công sẽ kiểm phần này.

### Task 2: 4 túi phù văn — đạt

- SWF chính: đúng 4 tên đổi, theo đúng ID. SWF mô tả: đúng 4 mô tả đổi.
- Seed không có lệnh nào đụng tới `data_tbl_item_award`.

### Task 3: chữ Trung — đạt về kỹ thuật, cần sửa vài câu

- SWF chính có 43 chỗ đổi (39 bản dịch + 4 tên túi). SWF mô tả có 128 chỗ đổi (124 + 4). Không có thay đổi nào khác.
- Seed có 149 lệnh, lệnh nào cũng kiểm giá trị cũ. Không có `insert`, `delete` hay lệnh đổi cấu trúc.
- 14 skill `client_only`: đúng là server không gửi mô tả xuống client. Báo cáo chỉ xét `SkillTemplateToDTO`; tôi kiểm thêm `ToDTO` trong `internal/gamedata/models/skill.go:88` và cũng không thấy nơi nào gọi.
- Tool vá: test xác nhận chạy lại trên file hiện tại không sinh thay đổi.

## 3. Ghi chú kỹ thuật

| # | Vấn đề | Mức độ | Đề xuất |
|---:|---|---|---|
| 1 | `gofmt` lệch ở `text_translation_snapshot_test.go` và `scripts/patch_item_text/main.go`. Chỉ là khoảng trắng căn cột. | Nhỏ | Sửa cùng đợt chỉnh câu chữ |
| 2 | Có dòng trống trước mục `FIX_52` trong `docs/CHANGELOG_FIXES.md`, làm đứt bảng khi hiển thị | Nhỏ | Xóa dòng trống |
| 3 | `TestFix52CombatInvariance` ghi 2 file vào `temp/fix52/` mỗi lần chạy, và tự bỏ qua khi máy không có file dữ liệu đó | Nhỏ | Chấp nhận. Không nên coi là lớp bảo vệ trên máy khác. |
| 4 | `TASK.md` của tôi ghi "SWF và XML không nằm trong git" là **sai**: các file này có trong git. Gemini đã phát hiện và ghi đúng. | — | Có thể khôi phục client bằng git |

## 4. Rà soát câu tự dịch

### 4.1. Nên sửa trước khi push

Tên thật lấy từ DB, đối chiếu theo ID vật phẩm.

**Nhiệm vụ `5094`, `5095` (`start_text`) — sai bộ chữ.** Bản gốc ghi "新、年", ứng với `2065` (Vạn) và `1854` (Sự). Bản dịch lại dùng "Xuân, Tiết", là bộ chữ của `4596`/`4597`.

- Hiện tại: `rơi 8 chữ "Chúc, Mừng, Năm, Mới, Xuân, Tiết, Như, Ý"`
- Sửa thành: `rơi 8 chữ "Chúc, Mừng, Năm, Mới, Vạn, Sự, Như, Ý"`
- `4596` và `4597` đã đúng, giữ nguyên.

**Skill `4956` (`info`) — tên cá và hồ**

| Hiện tại | Tên trong DB | ID |
|---|---|---:|
| Hồ Lê Dương Bắc | Lê Dương Bắc | map `15` |
| Cá bống tượng | Cá Bống | `2361` |
| Chạch | Cá Chạch | `2362` |
| Cá nheo đỏ | Cá Trê | `2363` |
| Cá đầu ngựa | Cá Đổng Quéo | `2365` |
| Cá bơn miệng nhỏ | Cá Bơn | `2366` |
| Cá hương | Cá Trích | `2367` |
| Cá hồi vàng | Cá Hồi | `2368` |

"Lươn" (`2364`) đã đúng.

**Nhiệm vụ `50300`, `50301` (`info`) — tên vật phẩm**

| Hiện tại | Tên trong DB | ID | Nhiệm vụ |
|---|---|---:|---|
| Ngọc Vinh Dự | Ngọc Vinh Quang | `3816` | `50300` |
| Quả Nguyên Tố | Nguyên Tố Quả Thực | `3815` | `50300` |
| Túi Chìa Khóa | Túi Quà Chìa Khóa | `3837` | `50301` |
| Thuốc Tinh Lực | Dược Thủy Sức Sống | `2797` | `50301` |
| Nội Đan Huyền Thú | Nội Đơn Huyền Thú | `408` | `50301` |
| Lông Chúc Phúc | Lông Vũ Chúc Phúc | `3021` | `50301` |

Đã đúng: Kim Phiếu, Ấn Chương Đấu Pet, Tinh Hồn Linh Giáp, Kết Tinh Thần Tu, Chìa Khóa Khế Ước.

**Tên khác**

| Nơi | Hiện tại | Sửa thành | Lý do |
|---|---|---|---|
| Nhiệm vụ `14501` | Hướng Dẫn Tân Thủ | Tân Thủ Sứ | Tên NPC `240`, là NPC nhận nhiệm vụ này |
| Nhiệm vụ `4596`, `4597` | Sứ Giả Sự Kiện | Sứ Giả Sự Kiện Tết | Tên NPC `244` |
| Buff `2805` | Giọng Hát Hay VPT | Ma Lực Âm Nhạc | Khớp huy chương `4060`, cùng tăng 3% exp |

### 4.2. Nên sửa cho dễ hiểu (tùy chọn)

| Nơi | Hiện tại | Đề xuất |
|---|---|---|
| Buff `2332`–`2334` | Tăng 5% song phòng cho nhân vật. | Tăng 5% phòng thủ vật lý và phòng thủ ma pháp cho nhân vật. (tương tự 7%, 10%) |
| Skill `6398` | có xác suất gắn buff tăng sát thương lên kẻ địch | có xác suất khiến kẻ địch chịu thêm sát thương |
| Skill `6424` | Gây sát thương ma pháp quần thể 6*80%. | Gây 6 đòn sát thương ma pháp quần thể, mỗi đòn 80%. |

Nhóm này có thể làm server đọc ra hiệu ứng khác, nên phải chạy lại phép so sánh trận đấu. Câu nào làm lệch thì chỉ sửa ở client.

### 4.3. 7 skill lạc đề: `6432`–`6435`, `6437`–`6439`

Bản dịch đúng nghĩa. Bản gốc Lezi cũng ghi y như vậy, nên lỗi nằm ở bản gốc. Tên skill đều là kỹ năng công thành, còn câu này nói về lời tình tứ.

Đề xuất thay bằng câu trung tính, **không có trong nguồn chính thức**: `Kỹ năng đặc biệt dùng trong chiến trường công thành.`

### 4.4. Câu khôi phục đuôi lỗi font

Đã đối chiếu các skill sau với bản gốc Lezi, số liệu và nội dung khớp: `2360`, `2361`, `2379`, `3696`, `3701`, `3706`, `3774`, `3820`–`3822`, `4019`, `4029`, `4030`, `10201`, `10202`, `10205`, `10210`. Các skill `10203`, `10204`, `10206`–`10209` dùng cùng câu, chỉ khác phần trăm đã có sẵn. Nhiệm vụ `5399` và `5404` đọc được, không cần sửa.

Riêng skill `3774` ghi "Anh Vũ Tiên Cảnh" trong khi map `34` tên là "Anh Vũ Cảnh". Nên sửa cho khớp.

**Mô tả đúng bản gốc, nhưng server chưa làm đủ hiệu ứng:**

| Skill | Mô tả nói | Server hiện tại |
|---|---|---|
| `3696`, `3701` | Hồi 30% HP đã mất khi hạ mục tiêu gần chết | Không hồi. `3706`, cấp cao hơn của cùng skill, thì có. |
| `3820`–`3822` | 10/20/30% xác suất tăng mạnh tốc độ | Kết quả tính skill không có hiệu ứng này |
| `10201`–`10210` | Hồi 30% HP đã mất khi mục tiêu tử vong | Kết quả tính skill không có hiệu ứng này |

Đây là thiếu sót có từ trước, vì câu gốc trong DB bị cụt. `FIX_52` giữ nguyên cách tính trận đúng như yêu cầu. Việc bổ sung hiệu ứng là thay đổi cân bằng, cần duyệt riêng.

## 5. Repo và tài liệu

- Không commit nhầm `docker/.env`, `.handoff/`, `temp/`, `OFFICIAL_CLIENTS_ANALYSIS.md` hay `UPGRADE_TO_OFFICIAL_PARITY_PLAN.md`.
- `origin/main` vẫn ở `1331adad`.
- `FIX_52_*.md`, `wing-and-feather.md`, `vietnamese-data-sync.md` và `CHANGELOG_FIXES.md` khớp với code. Khi sửa câu chữ, cần cập nhật đoạn nói về bộ chữ Tết.
- nginx đang phục vụ đúng 2 SWF mới, hash khớp với bản đã commit.

## 6. Cách sửa câu chữ an toàn

Seed và tool đều so với **giá trị gốc**. Nếu chỉ sửa bản dịch rồi chạy lại, seed sẽ không cập nhật dòng nào và tool sẽ báo lỗi. Vì chưa push, làm theo thứ tự:

1. Sao lưu DB và client vào thư mục mới.
2. Lấy lại 2 SWF và các file XML, `.gz` của H5 từ commit `030a9ae1` (đã có Task 2, chưa có Task 3).
3. Chạy `temp/fix52/rollback_text.sql` trên DB.
4. Sửa `fix52_translations.json` và seed. Seed phải khớp file JSON.
5. Chạy lại phép so sánh trận đấu. Kết quả phải là 0 khác biệt.
6. Chạy seed 2 lần, chạy tool 2 lần, chạy lại test, khởi động lại server.
7. Commit mới. Không sửa lịch sử 4 commit cũ.

## 7. Thứ tự đề xuất

1. Người dùng duyệt danh sách ở mục 4.
2. Gemini sửa câu chữ, `gofmt` và bảng CHANGELOG trong một commit.
3. Người dùng test 9 mục trên Flash và H5, sau khi xóa cache. Mục 1–7 và 9 có thể test ngay; mục 8 nên chờ bước 2.
4. Đạt cả 9 mục thì `git push`.
