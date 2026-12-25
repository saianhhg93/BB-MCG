# FIX_59 — Mất phù văn khi tháo lúc túi đầy

Áp dụng cho Flash và H5 (cùng RPC `runeRemove`).

## Lỗi
Phù văn nằm trong ô Hồn Khí chưa đủ cấp mở, túi phù văn đầy 100 ô: bấm tháo thì viên phù văn biến mất.

## Nguyên nhân
`RuneRemove` gỡ viên khỏi ô, không cất được vào túi, rồi trả lại ô bằng `SetRuneSlot`. Từ FIX_57, `SetRuneSlot` từ chối ô đang khoá, nên bước trả lại thất bại. Chỉ dữ liệu cũ mới có phù văn trong ô khoá, vì hiện nay không khảm được vào đó.

## Sửa
- `internal/application/dress/deco_rune_slots.go`: thêm `RestoreRuneSlot`, ghi lại viên vừa gỡ mà không xét khoá. `SetRuneSlot` vẫn từ chối ô khoá.
- `internal/application/rune/rune_actions.go`: hai chỗ hoàn tác (tháo và thay phù văn) dùng `RestoreRuneSlot`.
- Người chơi nay thấy "Túi Phù Văn đã đầy." và viên phù văn còn nguyên trong ô.
- `gofmt` cho `scene/service.go`, `handlers/combat/handler.go`, `handlers/npc/handler.go`; không đổi hành vi.

## Kiểm tra
- `fix59_rune_remove_test.go`: ô Nhân vật và ô Pet, trên service thật. Túi đầy thì viên còn trong ô; có chỗ trống thì viên về túi; ô khoá vẫn từ chối viên mới.
- Chưa chơi thử trên client thật.
