# FIX_15: Xuất Toàn Bộ Túi Quà/Huy Chương Ra Excel & Sửa Lỗi Item Đặc Biệt, Tiếng Bồ Đào Nha, Ma Tâm

## 1. Hiện tượng / Vấn đề
1. **Thiếu nhiều túi quà / huy chương / rương báu trong `data_tbl_item_award` & sai mapping huy chương:** ~132 huy chương/cúp/danh hiệu `ID > 1474` đang gán nhầm phần thưởng `type = 29/19` thay vì `type = 33` (danh hiệu), và hàng trăm túi quà cánh, lông vũ, phi hành, thú cưỡi, sách kỹ năng, kim cương, bao lì xì, kết hôn, kết tinh thần dụ/thần tu còn thiếu trong `data_tbl_item_award` và file Excel.
2. **Lỗi `[Connection] Internal error` trên 6 nhóm vật phẩm đặc biệt:** Chứng nhận thăng cấp (`Liêu Vân Sơ Cấp Chứng Nhận`...), `Hình Ảnh Bất Ly` (`1311, 2810`), `Bao Thăng Cấp Cuồng Loạn` (`1498`), `Điểm Thưởng Lễ` / `Kim Lễ`, `Phần Thưởng Xếp Hạng` (`4184`), và `Túi Đá Tẩy Luyện` (`3761, 4611, 4984, 5040, 6475`).
3. **Sót tiếng Bồ Đào Nha & ngoại ngữ:** `data_tbl_title` (`13 Salvador de Dong-Xuen`) và `data_tbl_item_template` (`1869, 2945, 2988, 1130, 1839`).
4. **Lỗi `TypeError #1009` tại `CallBack.updateMonsterHeartPanel`:** `MonsterHeartPanel.as:4827-4832` (`freshenNeedExp`) tra `GameData.d[TBL_CREATUREH_CONTAIN][choiceBox*10 + heartBoxLev[choiceBox]]`, trong khi `NewState()` khởi tạo `heartBoxLev[box] = 0` (`10` không tồn tại trong bảng, chỉ có `11..16`, `21..26`...), đồng thời `use.go` gửi `updateMonsterHeartPanel` khi `MonsterHeartPanel` chưa mở.

## 2. Giải pháp đã áp dụng
1. **Sửa `MonsterHeartPanel` (`#1009`):**
   - `internal/application/monsterheart/state.go`: thêm `normalizeBoxLevel` (giữ trong `1..6`), khởi tạo `heartBoxLev[box] = 1` trong `NewState()`, chuẩn hóa trong `DecodeState()` và đảm bảo mọi map `bag` (7 hệ), `hadActHole` (5 hộp × 7 lỗ), `hadActCombine`, `heartBoxLev` luôn non-nil trong `Encode()`.
   - `internal/presentation/rtmp/handlers/item/use.go`: gỡ lời gọi `updateMonsterHeartPanel` khi nhấp dùng item `Ma Tâm (...)` trong túi đồ (chỉ giữ thông báo `onSystemSay`; khi người chơi mở bảng Ma Tâm thì `initMonsterHeartData` nạp đầy đủ).
2. **Dịch sạch tiếng Bồ Đào Nha & ngoại ngữ:**
   - Tạo và nạp `supabase/seeds/zz_vi_localization_cleanup.sql` dịch `title #13` (*Vị Cứu Tinh Đông Huyền*) và các item `1869, 2945, 2988, 1130, 1839` sang 100% tiếng Việt.
3. **Vật phẩm đặc biệt & cơ chế `choose: true`:**
   - `internal/application/item/effect_special_items.go`: thêm `tryHandleClassPromotionCertItem` (trả `onSystemSay` hướng dẫn gặp NPC chuyển chức, `ConsumeItem = false`), `tryHandleSpouseTeleportItem` (`1311, 2810`), và mở rộng `tryHandleTitleMedalItem` cho `Cúp Thủy Tinh`, `Nhẫn Kết Hôn`, `Huy Chương`.
   - `internal/application/item/effect_award.go` & `internal/presentation/rtmp/handlers/item/use.go`: hỗ trợ `payload.choose = true` mở `MultiItemPanel` và `SelMultiItemByIdx` giữ màu `choice.Quality > 0`.
4. **Sinh seed tổng hợp & xuất lại Excel:**
   - `scripts/gen_fix15_boxes/` → `supabase/seeds/zz_fix15_complete_boxes_and_medals.sql`: bảo toàn toàn bộ `212` túi Excel (`ID <= 1474`), sửa sạch `132` huy chương sai loại (`wrong_medal_boxes = 0`), và bổ sung `1,466` dòng thưởng cho `709` túi/huy chương/rương còn thiếu (tổng cộng `55,662` dòng cho `3,315` túi trong DB).
   - `scripts/export_items_excel/main.go`: hiển thị `Tự chọn 1 vật phẩm (MultiItemPanel)` và đầy đủ nhãn tiền tệ `type = 35`; xuất lại `docs/Bao_Cao_Vat_Pham_Va_Tui_Qua.xlsx` (`55,662` dòng thưởng + `6,568` vật phẩm).

## 3. Kiểm tra (Verification)
- `go build -o bin/gameserver.exe ./cmd/gameserver` và `go vet ./...` (`GOARCH=amd64`): exit `0`.
- `go test -count=1 ./internal/application/monsterheart/... ./internal/presentation/rtmp/handlers/monsterheart/... ./internal/application/item/... ./internal/presentation/rtmp/handlers/item/...`: **4/4 packages PASS** (bao gồm `TestState_DefaultBoxLevelsAndNonNilCollections`, `TestInitMonsterHeartData_ReturnsEmptyCollections`, `TestFix15_SpecialItems_Certs_SpouseTeleport_Titles_And_ChooseMode`).
- SQL trên `supabase-db`: `remaining_pt_items = 0`, `remaining_pt_titles = 0`, `wrong_medal_boxes = 0`, `total_boxes = 3,315` (`55,662` dòng).
- Container `mcgame-server` rebuild & khởi động sạch (`tables: 92`, `total_records: 179810`, `itemAwards: 55662`, RTMP `0.0.0.0:1935`).
