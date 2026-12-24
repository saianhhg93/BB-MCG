# FIX_53 — Ẩn/Hiện Cánh, Thời Trang & Popup Cài Đặt (`us`)

- **Ngày thực hiện:** `2026-12-24`
- **Nền:** `main` tại `9de8bdcf` (chỉ tạo commit mới, chưa `git push`).
- **Sao lưu H5 bundle trước khi sửa:** `temp/backups/fix53_20261224/` (`index.0323f.js` `8,706,510 B`, `.gz` `2,478,723 B`).

## 1. Nguyên nhân đã xử lý

1. **Popup `[Connection] invalid arguments` trên Flash:** Khi bấm Lưu lúc không còn thay đổi, Flash gửi `us [{}]`; `UpdateSettings` trước đây coi map rỗng là lỗi. Đồng thời `us` vẫn có thể ghi đè `dressHide`/`wingHide` cũ.
2. **Bấm nhanh nút ẩn cánh/thời trang bị lệch tick:** Server giới hạn `setDressHide = 1100ms`, `setWingHide = 400ms`, H5 tự chặn `500ms` (`0x1f4`) và nuốt lỗi khi lời gọi bị từ chối.
3. **H5 không vẽ thời trang khi vào game/đổi map:** H5 dựng thân nhân vật từ `resCode`, bỏ qua `dressResCode`.
4. **Mặc/cởi thời trang không đổi thân ngay:** `onEquipOn/onEquipOff {dressFlag:true}` không đổi thân ở cả hai client; cần `onSetRes` đi kèm và vẽ lại vũ khí sau `onEquipOff`.

## 2. Thay đổi

### Server
- `internal/presentation/rtmp/handlers/auth/interface_settings.go`: `UpdateSettings` trả `{"success": true}` khi map rỗng (không ghi DB), giữ `ErrInvalidArgs` khi không phải map; `updateCharacterSettings` bỏ qua `dressHide`/`wingHide` (trả về ngay nếu không còn key nào).
- `internal/infrastructure/rtmp/dispatcher.go`: giảm giới hạn tần suất `setDressHide` và `setWingHide` xuống `50ms`.
- `internal/presentation/rtmp/handlers/item/{dress_appearance,appearance,misc}.go`: gộp một hàm `pushDressState(ctx, char, offResCode)` dùng ở `SetDressHide`, `sendEquipAppearanceCallbacks` và `sendUnequipAppearanceCallbacks` theo đúng thứ tự callback (biến hình → chỉ `onSetRes`; thời trang hiện → `onEquipOn` rồi `onSetRes`; ẩn/không mặc → `onEquipOff` (nếu có mã khác 0) → `onSetRes` → `onEquipOn` vũ khí nếu có).
- `internal/infrastructure/rtmp/{callback_appearance_ws,connection_callback}.go`: chỉ trên WebSocket (H5), sao chép map/slice rồi chép `dressResCode` vào `resCode` (giữ nguyên kiểu dữ liệu gốc và giữ nguyên `dressResCode`) cho `onChooseCharactor`, `onCreateChars` (cả dạng map và slice), và `onScenePlayerEntered`. Payload Flash không đổi và không bị mutate.

### Client H5 & Tool
- `scripts/patch_h5_hide_toggle/`: tool Go idempotent vá đúng 3 chỗ trong `frontend/h5/assets/main/index.0323f.js` (`'setDressHide':0x1f4` → `0x96`, `'setWingHide':0x1f4` → `0x96`, hoàn tác tick trong `HideSetting.tick` khi bị từ chối) và tạo lại `index.0323f.js.gz`.
- Đã kiểm tra `node --check` exit 0 và hash gzip/non-gzip qua cổng `8888`.

## 3. Rollback

`git revert` 3 commit `FIX_53`, chạy `make game up` và khởi động lại `mcgame-rtmp-edge`. Không có thay đổi DB/schema/seed.

## 4. Ngoài phạm vi

Hình thời trang của nhân vật H5 **trong trận đấu** chưa được xác minh; sẽ kiểm tra riêng nếu phát hiện lỗi khi test in-game.
