# FIX_31A — Hệ thống & Gameplay đang bật (6 mục)

- **Ngày:** 2026-12-19
- **Phạm vi:** 6 lỗi hệ thống & gameplay đang bật được người dùng báo cáo sau khi test thực tế trên Flash client.
- **Đánh giá `PRODUCTION_DESIGN.md`:** Đã rà soát — không thêm ticker/goroutine, không thêm bảng DB/index mới, không thay đổi ước tính tài nguyên hay DB pool; không cần điều chỉnh.

---

## 1. Hiện tượng

1. **Thông báo server lỗi tiếng Việt (Mojibake):** Hiển thị `ChÃ o mÃ»«ng bÃ¡º¡n Ä‘Ã¡º¿n vÃ¡»›i BB MCG!` dù người dùng đã sửa banner trên Admin Panel.
2. **Boss Thế Giới (`ID 15`):** Người chơi thấy bị đưa vào bản đồ giống *Vĩnh Dạ Cảng* (Map `67`).
3. **Chiến Trường Dũng Sĩ (`ID 22` — PVP Room):** Crash Flash `#1069: Property closePVPShadePanel not found on com.qeedoo.game.system.CallBack`.
4. **Đại Chiến Pet (`PetArena`, `ID 77`):** Lỗi `[Connection]` / rớt kết nối khi mở hoặc thao tác các tab/nút hoạt động Đấu Trường Thú.
5. **Hoạt động trùng lặp (`ID 63`, `70`, `73`):** *Lao Động Vinh Quang* (`ID 70`) và *Đại Tiệc Pháp Thuật* / *Trò Chơi Mùa Hè II* (`ID 73`) lặp nút với *Lễ Kỷ Niệm 8 Năm* (`ID 63`) trên thanh hoạt động.
6. **Mở vật phẩm (Kim Lễ Lớn) / kích hoạt Thành Tựu:** Crash Flash `#1069: Property updateAchieveLog not found on com.qeedoo.game.system.CallBack`.

---

## 2. Nguyên nhân gốc rễ

1. **Mojibake `public.gm_settings`:**
   - Trong Postgres live, `public.server_settings.announcement_banner` sạch UTF-8 (`"Chào mừng bạn đến với BB MCG!"`), nhưng `public.gm_settings.repeat_sys_msgs` và `public.gm_settings.headline` bị double-encoded UTF-8 (`"ChÃ o má»«ng..."`, `"BB MCG â€” Vua PhÃ¡p Thuáº­t"`).
   - Người dùng sửa trên Admin Panel ở tab **Server controls** (`announcement_banner`), trong khi `getRepeatSysMsg` / `getHeadline` của game server đọc từ `public.gm_settings` (nằm ở tab **GM & security**).
2. **Boss Thế Giới (`ID 15`) dùng Map `2015` (không phải sai map):**
   - Đối chiếu `data.data_tbl_map`, `frontend/h5/data/map.xml:232` và `supabase/seeds/data_tbl_npc.sql:1165,1190,1191`: Map `2015` (`Chiến Trường Vĩnh Dạ`, `level=50`, `t=-1`, `flyable=-1`, `mMap=-1`, `safeX=1460`, `safeY=220`) chứa đúng 3 NPC Boss Thế Giới (`1948 Đội Trưởng Viễn Chinh`, `1950 Binh Sĩ Tiền Tuyến`, `1959 Pháp Sư`).
   - Lý do nhìn giống Map `67` (*Vĩnh Dạ Cảng*) là vì trong asset gốc **cả hai map dùng chung `resCode="1015015000066"`**. Không sửa `WorldBossMapID = 2015`.
3. **`closePVPShadePanel`:**
   - `internal/presentation/rtmp/handlers/pk/room.go:78` gửi trực tiếp callback `closePVPShadePanel` lên `CallBack`, nhưng đây là method UI của `PVPShadePanel.as:132` (được `StageMain.leaveScene()` tự gọi khi rời scene), **không phải** callback trên `CallBack`. H5 cũng không đăng ký `onPush('closePVPShadePanel')`.
4. **Đại Chiến Pet (`ID 77`):**
   - `PetArenaActivityPanel.as`, `PetArenaActivityRankPanel.as`, `PetArenaPrevRankActivityPanel.as` gọi 5 RPC `*Activity` chưa được đăng ký trong `handlers/petarena/handler.go`: `getPetArenaRankActivity`, `getPetRankAwardActivity`, `getPetArenaSysMsgActivity`, `getPetArenaConfActivity`, `getLastPetArenaRankActivity`.
   - `GetPetRankAward` (mùa 1 chưa có thưởng mùa trước) và `handlePetArenaFight` (chưa đặt pet / hết lượt) trả `rtmp.ErrorToResponse(err)` làm client hiện popup `[Connection] not found` / `[Connection] invalid input`.
   - Khi chưa báo danh (`enemies == nil`), truyền typed-nil `([]map[string]interface{})(nil)` vào `SendCallback` khiến AMF0 encode khác `null`.
5. **Trùng `PANEL_ANNIVERSARY`:**
   - `ActivityCanvas.as:805-888` cho thấy cả 3 ID `63` (`ANNIVERSARY`), `70` (`LAODONGGR`), `73` (`HUANLESHIGUANG`) đều mở chung `ViewManager.PANEL_ANNIVERSARY` (960) và cả 3 đều `enable = true` trong DB.
6. **`updateAchieveLog`:**
   - `internal/application/achievement/progression.go:195` đẩy `"updateAchieveLog"` không tồn tại trên cả Flash `CallBack` lẫn H5 (`onPush('updateAchieveLog')` = `NOT_FOUND`).
   - Đối chiếu `AchievementPanel.as:633-650` và H5 `index.*.js`: callback chuẩn cho cả Flash và H5 là `onUpdateAchieve(type, aid, {done: ts})` với `type = 1`.

---

## 3. Giải pháp

1. **Seed UTF-8 & tắt trùng lặp (`supabase/seeds/zzz_fix31a_gm_announcements_and_activity_dedup.sql`):**
   - Ghi đè `public.gm_settings` (`headline`, `repeat_sys_msgs`) bằng tiếng Việt UTF-8 sạch qua `cmd /c "docker exec -i supabase-db psql ... < file.sql"` (tránh lỗi encoding mặc định của Windows PowerShell 5.1). Trigger `trg_gm_settings_notify` tự hot-reload `config/store`.
   - Tắt `enable = false` cho `ID 70` và `ID 73` trong `data.data_tbl_activity`, giữ `ID 63` (`enable = true, type = 3, flag = 0`) làm slot chính.
   - *Lưu ý vận hành:* Để chỉnh sửa câu chào mừng lặp lại trong game và tiêu đề headline trên Admin Panel, hãy sửa tại tab **GM & security** (`gm_settings`).
2. **Boss Thế Giới (`ID 15`):** Giữ nguyên `WorldBossMapID = 2015` (*Chiến Trường Vĩnh Dạ*).
3. **PK Room (`internal/presentation/rtmp/handlers/pk/room.go`):** Gỡ bỏ `_ = ctx.Connection.SendCallback("closePVPShadePanel")`; `TransportToScene` gửi `onSceneEnter` để Flash/H5 tự đóng `PVPShadePanel`.
4. **PetArena (`internal/presentation/rtmp/handlers/petarena/handler.go`, `data.go`, `fights.go` & `internal/infrastructure/rtmp/ws_notify_rpcs.go`):**
   - Đăng ký đủ 5 RPC `*Activity` còn thiếu (`getPetArenaRankActivity`, `getPetRankAwardActivity`, `getPetArenaSysMsgActivity`, `getPetArenaConfActivity`, `getLastPetArenaRankActivity`).
   - Thêm 4 RPC fire-and-forget (`getPetArenaConfActivity`, `getPetArenaRankActivity`, `getPetArenaSysMsgActivity`, `getPetRankAwardActivity`) vào `ws_notify_rpcs.go` (không thêm `getLastPetArenaRankActivity` vì dùng `Responder`).
   - Trả untyped `nil` khi `enemies == nil` trong `GetPetArenaData` / `GetPetArenaDataActivity`.
   - Chuyển `ErrNotFound`/`ErrInvalidInput` trong `GetPetRankAward*` và `ErrInvalidInput` trong `handlePetArenaFight` sang `onSystemMidMsg` thân thiện + `{"success": false}`.
   - `GetPetArenaSysMsg*` gửi kèm callback `onGetArenaLog` / `onGetArenaLogActivity` với `[]interface{}{}`.
5. **Achievement (`internal/application/achievement/progression.go`):** Đổi `pushAchievementCompleted` sang `onUpdateAchieve(1, achievementID, {"done": ts})`.

---

## 4. Cách kiểm tra

- **SQL live verification:**
  - `public.gm_settings`: `repeat_sys_msgs` hiển thị `"Chào mừng bạn đến với BB MCG!"` và `headline` hiển thị `"BB MCG — Vua Pháp Thuật"` sạch UTF-8.
  - `data.data_tbl_activity`: `63 = t`, `70 = f`, `73 = f`.
- **Unit & Regression Tests:**
  - `internal/application/achievement/progression_fix22_test.go`: kiểm chứng `onUpdateAchieve(1, 1001, {"done": ...})` thay vì `updateAchieveLog`.
  - `internal/presentation/rtmp/handlers/pk/room_fix31a_test.go`: kiểm chứng `LeavePVPRoom` không gửi `closePVPShadePanel` và có gửi `onSceneEnter` trên cả Flash và H5.
  - `internal/presentation/rtmp/handlers/petarena/fix31a_test.go`: kiểm chứng cả 5 RPC `*Activity` đăng ký & dispatch thành công, lỗi trả `onSystemMidMsg` thay vì `ErrorToResponse`, untyped `nil` khi chưa báo danh, và AMF0 encode (`github.com/yutopp/go-amf0`) sạch 100%.
- **Log build & test:** `logs/build_test_fix31a_20261219.log`.
- **Docker rebuild:** `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`.
