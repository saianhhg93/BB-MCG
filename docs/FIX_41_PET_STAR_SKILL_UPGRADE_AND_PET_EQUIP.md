# Báo Cáo Kỹ Thuật - FIX_41 (2026-12-23)

Sửa 3 nhóm lỗi pet trên Flash và H5: cường hóa sao, nâng cấp skill, mặc và đổi màu trang bị. Không đổi schema, không có seed mới.

## 1. Cường hóa sao (`petStar`, `petStarClear`)

**Nguyên nhân**
- `petStar` chỉ đọc `petId`: không kiểm tra hay trừ nội đơn, không có tỉ lệ thành công, không cộng `GrowRateAdd`. Vì vậy pet 12 sao vẫn hiện `2.2 + 0`.
- Response sai hợp đồng: client đọc `{petId, starNum, growRateAdd, starSlotId, num, starSafeNum, flag}`.
- DTO thiếu `growRateAdd` ở cấp gốc, là chỗ tooltip đọc.

**Đã sửa**
- Nội đơn (type 507, `propType` 3) cộng `proplNum/100`; Nội Đơn Huyền Thú cho `+0.13`. Giá trị lưu ở `player.character_pets.grow_rate_add`.
- Tỉ lệ theo `PET_STAR_SUCCESS` của client, dùng bảng BUFF khi có buff 3262.
- Từ 8 sao, thất bại mà không có Nội Đơn Chúc Phúc thì về 0 sao; dưới 8 sao giữ nguyên.
- Mốc 9/10/11/12 sao cộng thêm `0.1/0.3/0.35/0.4` như tooltip client, và nay được tính vào chỉ số thật.
- Khi về 0 sao, phần phẩm chất do nội đơn cộng bị trừ lại (`property.starGrowAdd`); phẩm chất từ nguồn khác giữ nguyên.

## 2. Nâng cấp skill (`petUpSkill`)

**Nguyên nhân:** RPC chưa được đăng ký trên server.

**Đã sửa**
- Sách theo `qLevel` của pet: 1365 / 1366 / 1367. Cấp 1→2 tốn 1 cuốn, 2→3 tốn 3 cuốn, có thể gộp nhiều ô.
- Skill kế tiếp cùng `code_name`, `level + 1`; nếu có nhiều bản thì ưu tiên trùng `cre_kind`, `use_env`, tên.
- Tính lại chỉ số bị động, lưu, đẩy `onUpdatePet` và `onRefreshPetProp`. H5 gọi bằng `net.notify` nên đã thêm vào `ws_notify_rpcs.go`.

## 3. Mặc trang bị 8 ô và đổi màu

**Nguyên nhân không mặc được**
- Nhấp đúp trong túi Flash gửi `useItem(2, petId, itemId)`. Server mặc món đồ cho **nhân vật** ở ô 49..56 không tồn tại, nên đồ biến mất.
- Nhóm ô đồ của pet (tối đa 25) không được trả lại khi pet cởi hết đồ.
- Server chặn `petEquipOn/Off` trong 1100ms còn H5 cho bấm lại sau 500ms, nên lệnh bị bỏ.
- Mặc thất bại không có thông báo.

**Nguyên nhân đổi màu sai**
- `color_code` trong DB là 1-based, client dùng màu 0-based. Code cũ trộn hai hệ nên sai nguyên liệu, sai màu trả về và màu bị lùi sau khi đăng nhập lại.
- Đổi màu không tăng chỉ số; bạc bị trừ trước khi kiểm tra nguyên liệu.

**Đã sửa**
- `useItem` và `equipOn` chuyển trang bị pet sang pet; nhân vật không thể mặc trang bị pet.
- Nhóm ô được tính từ đồ đang mặc thật. Giới hạn tần suất còn 400ms. Lỗi có lý do cụ thể: cấp, hệ, loại pet, túi đầy.
- Đổi màu dùng màu 0-based khắp nơi. Chỉ số nhân theo `EQUIPT_QUALITY[màu*5]`: 1 / 1.25 / 1.5 / 2.1 / 3.5.
- Thăng cấp trang bị giữ phần chỉ số đã tăng; tẩy thuộc tính dùng biên theo màu.
- Chỉ số chính nhân theo sao trang bị; dòng khóa tính theo `%` và chỉ khi đồ đã khóa, khớp tooltip.
- Nguyên liệu type 512/513 và nội đơn không còn bị tiêu hao vô ích khi dùng thẳng từ túi.
- Mọi thao tác nâng cấp khóa theo nhân vật để chống nhân đôi.

## Kiểm tra

| Hạng mục | Kết quả |
|---|---|
| Comment inline mới trong `.go` | 0 (chỉ có ghi chú đầu file) |
| `go vet` (`cmd`, `internal`, `pkg`) | Đạt |
| `go build -o bin/gameserver.exe` | Đạt |
| `go test -p 4 -count=1 ./...` | 143 package đạt; `temp/cn_research/tools` không biên dịch được |
| `go test -race -p 1` (package liên quan) | Đạt |
| Docker `mcgame-server` | Up, không có lỗi khi khởi động |

`temp/cn_research/tools` là thư mục nháp bị gitignore, có nhiều hàm `main` trùng nhau và không thuộc bản vá này.

Test dùng repository trong bộ nhớ, chạy cho cả hai giao thức. Chưa thao tác bằng client Flash/H5 thật.

## Lưu ý vận hành

- Pet đã 12 sao từ trước không có dữ liệu nội đơn cũ, nên chỉ hiện `2.2 + 0.4` (mốc 12 sao). Muốn nhận thêm phẩm chất từ nội đơn phải dùng Nội Đơn Phụng Hoàng để về 0 sao rồi cường hóa lại.
- Trang bị pet từng bị mặc nhầm lên nhân vật nằm ở `slot_type = 1`, `slot_index` 49..56. DB local không có món nào; cần kiểm tra trên server chính trước khi chuyển về túi.
- Trang bị đã đổi màu trước bản vá có thể lưu màu thấp hơn màu người chơi từng thấy; lần đổi màu kế tiếp sẽ đưa chỉ số về đúng biên.
