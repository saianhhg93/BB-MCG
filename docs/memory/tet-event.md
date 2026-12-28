# Sự kiện Tết Đinh Mùi 2027 (`FIX_86`)

Tài liệu kỹ thuật cho sự kiện Tết Đinh Mùi 2027 — không sửa DB/migration/seed, không sửa client Flash/H5.

## 1. Lịch mở (giờ Việt Nam / `gametime.ICT`)

Mọi mốc thời gian và số liệu chỉnh được nằm duy nhất tại [config.go](../../internal/application/festival/config.go):

- **Mở sự kiện (`DefaultTetStartAt`):** `2027-01-30 00:00` ICT
- **Kết thúc rơi chữ/kẹo & lì xì (`DefaultTetDropEndAt`, không gồm mốc):** `2027-02-21 00:00` ICT
- **Kết thúc đổi chữ & nộp kẹo (`DefaultTetExchangeEndAt`, không gồm mốc):** `2027-02-24 00:00` ICT
- **Mã đợt lì xì (`DefaultTetLuckyMoneyBatchDay`):** `2027-01-30` (tách riêng khỏi `StartAt` để dời ngày mở giữa event không reset lượt lì xì của người chơi).

## 2. Khoá 12 nhiệm vụ Tết quanh năm (Phần A)

`1686–1693` và `1762–1765` (gồm cả `1690`) bị khoá quanh năm ở tầng service (`internal/application/quest/tet_lock.go`, `CanAcceptQuestWithSnapshot`, `AcceptQuestWithFeeInfo`, `CompleteQuestWithChoice`), trả câu báo:

> `Phần quà này nhận tại Sứ Giả Năm Mới trong dịp Tết.`

Nhờ đó lỗ hổng gọi thẳng `takeQuest` / `takeBuildQuest` / `finishQuest` (kể cả nhân vật đang nhận dở `1689`) đều bị chặn. `5417` (*Làm Thiệp Năm Mới*) và nhiệm vụ ngày khác giữ nguyên.

## 3. Đồ rơi dã ngoại (Phần B)

- Chỉ trận gặp quái ngẫu nhiên ngoài map (`encounters.go:runRandomEncounterCheck` trên map `t = 1`, không phải `dungeonrun.IsDungeonMap`, không phải map `525` Thành Phố Chìm) mới bật `Battle.IsWildEncounter`.
- `HitNpc` (client tự gửi mã quái) không bật cờ này.
- `ApplyTetFestivalDrops` (`internal/application/combat/tet_drops.go`) chạy **riêng, ngay sau** `ApplyItemDrops` để quái không có bảng rơi thường vẫn rơi đồ event.
- Tỉ lệ trên `10.000`, **không** nhân `DropMultiplier` hay `QuestDropMultiplier`:
  - `Mới` (`1161`), `Năm` (`1162`), `Vui` (`1163`): `300` (3% mỗi chữ) — từ cấp 10.
  - `Vẻ` (`1164`): `100` (1%) — từ cấp 10.
  - `Kẹo Ngưu Ngưu` (`1288`): `5000` (50%) — từ cấp 25, chỉ rơi từ 8 loại quái `5, 12, 43, 44, 47, 54, 65, 70` (không phân theo cấp người chơi).
- Vật phẩm rơi ở trạng thái **khoá**, vào `SlotTypeQuestBag`, gộp theo `(charID, templateID)`.

## 4. Menu Sứ Giả Năm Mới (NPC 243, map 9) & bộ đếm lượt (Phần C)

- **Ngoài event:** NPC 243 chạy y như cũ (có nhiệm vụ mở `npcFuncInit`, không có nhiệm vụ mở cửa hàng `72`).
- **Trong event:** `onList` gồm Nhận lì xì (ẩn từ `21/02`), Đổi 2/3/4 chữ, Nộp 100 Kẹo Ngưu Ngưu, Thể lệ (lấy số từ `config.go` và tên 8 quái/map từ `gameData`), Cửa hàng (`72`), và Nhiệm vụ liên quan (`open_npc_interaction_243` khi có nhiệm vụ).
- **Khoá đếm âm** trong `player.character_item_daily_use` (`player.consume_item_daily_use` / `player.refund_item_daily_use`):
  - `-1686`: lì xì năm mới (1 lần/nhân vật/đợt, dùng chung 4 mức cấp `1686–1689`, khoá theo `LuckyMoneyBatchDay`).
  - `-1691`: đổi chữ (5 lần/ngày tính chung 2/3/4 chữ: ra `1` túi `1158` / `2` túi `1159` / `4` túi `1160`).
  - `-1762`: nộp 100 kẹo (1 lần/ngày: 1 `Đông Huyền Lệnh Kỳ` `731` + EXP theo `1762–1765`, cộng cho cả pet đang theo).
- **Thứ tự nguyên tử (`C.4`):** `LockCharacter` → lấy nhân vật → kiểm điều kiện/map `9`/lịch/cấp → `Ledger.Take` từ túi nhiệm vụ + `Room` → `ConsumeDailyUse` → trao đồ/tiền/EXP → `SavePlayer`.
  - Lỗi DB ở bước `ConsumeDailyUse`: `Undo` đồ, **không** `RefundDailyUse` vì chưa biết DB đã trừ chưa; ghi log `Error`.
  - Lỗi bước trao đồ/lưu nhân vật: `Undo` đồ, hoàn lại nhân vật và `RefundDailyUse`.
  - Lỗi `SavePlayer`: giữ nguyên phần thưởng trong cache, ghi log `Error`.
  - Server sập giữa bước trừ lượt và `SavePlayer`: ưu tiên không nhân đôi quà; tra log `Info` (`Tet claim granted` / `Tet claim refused` với `character_id`, `action`, `reason`) để bù tay.

## 5. Cách mở lại cho năm sau

1. Mở [config.go](../../internal/application/festival/config.go), cập nhật:
   - `DefaultTetStartAt`
   - `DefaultTetDropEndAt`
   - `DefaultTetExchangeEndAt`
   - **`DefaultTetLuckyMoneyBatchDay`** (bắt buộc đổi sang ngày mới của năm sau để người chơi đã nhận năm trước có thể nhận lại).
2. Cập nhật lại mốc kỳ vọng trong [config_test.go](../../internal/application/festival/config_test.go).
3. Chạy test `go test ./internal/application/festival/...` và rebuild `mcgame-server`.
