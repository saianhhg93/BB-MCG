# `FIX_67`: Dung hợp pet cao cấp (`invalid pet fusion id list`)

**Ngày thực hiện:** 2026-12-26
**Trạng thái:** Test, vet, race, build đạt; `mcgame-server` đã rebuild. Chưa thử trong game.

## 1. Nguyên nhân

Hai client đều gọi `seniorPetJoin` với **một** tham số là mảng `[petChính, petPhụ1, …]`. Không client nào gửi ID Nội Đơn Tinh Linh hay cờ khóa.

| Client | Nguồn | Kiểu AMF0 của mảng | Go nhận được |
|---|---|---|---|
| Flash | `PetAdvancedPanel.as:718,727` | ECMA array (`0x08`) | `amf0.ECMAArray` |
| H5 | module `PetAdvancedPanel`, `petAdvanced` | strict array (`0x0A`) | `[]interface{}` |

`parseInt64SliceArg` chỉ đọc `[]interface{}`, nên mọi yêu cầu từ Flash thành danh sách rỗng và bị từ chối. H5 không dính lỗi này. Dung hợp thường gửi 5 ID rời (`PetFuncPanel.as:4195`) nên không bị ảnh hưởng.

Lỗi khác tìm thấy trên cùng luồng:

- Trừ Nội Đơn nhưng không báo client, túi vẫn hiện số cũ (Flash và H5).
- Yêu cầu bị từ chối trả `flag=false`, client hiện "Dung hợp thất bại" dù không mất gì.
- Lỗi lưu trữ giữa chừng không hoàn Nội Đơn.
- Pet đang xuất chiến, đi theo hoặc hộ vệ vẫn bị dùng làm pet phụ.
- Thiếu `itemService` thì dung hợp miễn phí.

## 2. Quy tắc (Flash và H5 giống nhau)

Nguồn: `GamePredef.as:2046-2056`, `9915-9938`, `Language.as:4995`; module H5 `petAdvanced`.

| Bậc | Số pet phụ | Nội Đơn (`3014`) | Tỉ lệ theo số pet phụ |
|---|---|---|---|
| Xanh lam → tím | 4–10 | 1 viên cho cả lần | 50, 53, 58, 65, 74, 85, 100 |
| Tím → cam | 4–16 | 2 viên × số pet phụ | 30, 33, 36, 40, 44, 49, 54, 60, 66, 73, 81, 90, 100 |

- Tối thiểu **4** pet phụ (`MIN_ADVANCED_JOIN`), nên 1–3 pet bị từ chối. Trắng và xanh lục không dùng được.
- Pet khóa được phép dùng; pet chính sẽ khóa theo, đúng lời cảnh báo của client.
- Client không gửi viên nào được chọn, nên server trừ theo thứ tự ô túi, tính cả khóa và chưa khóa.

## 3. Thay đổi

- `internal/presentation/rtmp/utils/amf_helper.go`: `AMFArrayValues` đọc cả hai kiểu mảng, **xếp theo chỉ số** (map Go không có thứ tự; pet chính là phần tử 0).
- `internal/presentation/rtmp/handlers/pet/{helpers,fusion}.go`: `parsePetIDList` từ chối cả danh sách nếu có ID hỏng; từ chối thì trả `null` kèm `onSystemMidMsg` tiếng Việt; đẩy thay đổi Nội Đơn.
- `internal/application/pet/fusion_senior.go` (mới): tỉ lệ, giới hạn, giá, kiểm tra pet bận.
- `internal/application/pet/fusion.go`: thứ tự mới là kiểm tra → trừ Nội Đơn → lưu pet chính → xóa pet phụ; lỗi trước khi xóa pet nào thì hoàn lại toàn bộ.
- `internal/application/pet/material.go`: `ClientItemDTO`.

Khóa: `lockPetUpgrade(charID)` rồi `itemService.LockCharacter(charID)` (qua `Bench`).

Callback, khác tên so với yêu cầu ban đầu vì phải khớp client:

- Xóa pet: `onDelPet` (hai client không có `onDeletePet`).
- Nội Đơn: `onUpChaSlotStackNum` khi còn, `onDelCharactorSlot` khi hết.
- Pet chính khi thành công: `onUpdatePet` (`growRate`, `binded`) và `onRefreshPetProp`.

`seniorPetJoin` không có trong `ws_notify_rpcs.go`, nên H5 nhận `_result` bình thường; không cần sửa.

## 4. Kiểm chứng

- `internal/application/pet/fusion_senior_fix67_test.go`: mọi N từ 1 đến 11 (lam) và 1 đến 17 (tím), cả hai kết quả đúng tại ngưỡng tỉ lệ; 11 ca từ chối; hoàn trả khi lỗi lưu trữ; 4 lần bấm đồng thời chỉ tính 1.
- `internal/presentation/rtmp/handlers/pet/fusion_senior_fix67_test.go`: giải mã byte AMF0 kiểu Flash và H5, callback, relog qua `PlayerCache`, dung hợp thường.
- Bỏ phần đọc ECMA array thì đúng 3 ca Flash hỏng, 3 ca H5 vẫn đạt.
- Kết quả lệnh: `logs/build_test_fix67_20261226.log`.

## 5. Còn lại

- Nếu xóa pet phụ lỗi sau khi đã xóa ít nhất một con, lần dung hợp vẫn được tính, pet lỗi còn lại và được ghi log. Nhân vật online xóa trong cache nên không gặp trường hợp này.
- Dung hợp thường vẫn cho dùng pet đang xuất chiến hoặc hộ vệ làm pet phụ; giữ nguyên theo yêu cầu.
- `internal/infrastructure/adminhttp/player_action_pets.go:350` gửi `onDeletePet`, tên không có trong client; chưa sửa vì ngoài phạm vi.
- `.handoff/PLAN_DUNGEONS_AND_QUESTS.md` đã dự kiến mã `FIX_67` cho nhiệm vụ vòng; kế hoạch đó cần đánh số lại.

## 6. Thử trong game

| Hạng mục | Flash | H5 |
|---|---|---|
| Lam → tím, 10 pet phụ: thành công, mất 1 viên | ☐ | ☐ |
| Tím → cam, 16 pet phụ: thành công, mất 32 viên | ☐ | ☐ |
| Tím → cam, 4 pet phụ: khi thất bại pet chính giữ nguyên | ☐ | ☐ |
| Thiếu Nội Đơn: báo lỗi, không mất gì | ☐ | ☐ |
| Đăng nhập lại: màu và số viên giữ nguyên | ☐ | ☐ |
