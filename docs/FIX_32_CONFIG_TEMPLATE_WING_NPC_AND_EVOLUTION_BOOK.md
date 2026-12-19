# FIX_32 — Tự động hóa `config.xml`, NPC Sứ Giả Đôi Cánh (`1571`) & Sách Tiến Hóa (`ID 29`)

- **Ngày:** 2026-12-19
- **Phạm vi:** 3 hạng mục theo yêu cầu người dùng: tự động sinh `config.xml` từ `docker/.env`, sửa menu NPC **Sứ Giả Đôi Cánh** (`NPC 1571` tại Quyến Cố Thành), và hoàn thiện 2 RPC của **Sách Tiến Hóa** (`ID 29` — `activePet` & `activePetGold`).
- **Đánh giá `PRODUCTION_DESIGN.md`:** Đã rà soát — không thêm ticker/goroutine mới, không thêm bảng DB mới; dùng `sync.Map` per-character mutex cho `handbookLocks` giống các service khác; không cần điều chỉnh.

---

## 1. Hiện tượng

1. **`frontend/s/sv/profile/config.xml` bị Git tracking:** Mỗi lần `git pull` lên server online có thể ghi đè host/port về `localhost:8888`, gây lỗi Flash `#2119`.
2. **NPC Sứ Giả Đôi Cánh (`NPC 1571`, Map `30` Quyến Cố Thành):** Click vào NPC không mở menu 4 lựa chọn mà nhảy thẳng vào cửa hàng cánh (`Shop 87`).
3. **Sách Tiến Hóa (`BtnJinHuaZhiShu` / `ID 29` — `PetHandbook.as`):** Mở được panel nhưng không thể nạp NLTN hoặc mở khóa bằng Vàng (`activePetGold` báo `connection method not found`; `activePet` trả sai định dạng `petDTO`).

---

## 2. Nguyên nhân gốc rễ

1. **`config.xml`:** File runtime nằm trong Git tracking thay vì sinh từ template + `docker/.env` lúc khởi động container / chạy script deploy.
2. **NPC `1571`:** `(*Handler).ClickNpc` trong `internal/presentation/rtmp/handlers/npc/npc_click.go` không có nhánh `if npcID == 1571`, nên rơi vào `buildNPCInteractionData` thấy `shop_id = 87` và gọi thẳng `sendDirectNPCShop` (`onOpenShop(87)`). Ngoài ra `data_tbl_item_award` của `3859` (*Túi Quà Cánh Ánh Sáng Trắng*) đang là đồ fallback thay vì `1675` (*Cánh Ánh Sáng*).
3. **Sách Tiến Hóa (`ID 29`):**
   - `activePetGold` chưa được đăng ký trong `handlers/pet/handler.go`.
   - `activePet` (`handlers/pet/active.go`) bỏ qua `{pid, num}`, gọi `GetActivePet()` và trả `petDTO` thay vì nạp NLTN vào `FeatureActivePet` và trả `{pid, activedNum, actived}` kèm push `onUPP` + `updateActivatePetObj`.
   - Không được đưa `activePet` / `activePetGold` vào `ws_notify_rpcs.go` vì cả Flash (`new Responder(setActiveInfo)`) lẫn H5 (`net.call`) đều chờ `_result`.

---

## 3. Giải pháp

1. **Tự động hóa `config.xml`:**
   - Tạo `frontend/s/sv/profile/config.xml.template` với placeholder `${SERVER_NAME}`, `${SERVER_PUBLIC_HOST}`, `${WEB_HTTP_PORT}`, `${RTMP_PORT}`.
   - Thêm `frontend/s/sv/profile/config.xml` vào `.gitignore` và chạy `git rm --cached frontend/s/sv/profile/config.xml`.
   - Cập nhật `docker/docker-compose.yml` (`rtmp-edge`): mount RW `../frontend/s/sv/profile`, thêm env và command render `config.xml.template` → `config.xml` qua `envsubst` trước khi `exec nginx`.
   - Đồng bộ hàm render `config.xml` vào `scripts/set_endpoint.ps1`, `scripts/install_server.sh`, `scripts/update_server.sh`.
2. **NPC Sứ Giả Đôi Cánh (`1571`):**
   - Tạo `internal/presentation/rtmp/handlers/npc/wing_envoy.go`, nối vào `npc_click.go` và `npc_script.go`.
   - Hiển thị đúng menu 4 mục qua `onList`:
     1. `Tiến hành chế tạo cánh (Lông Vũ) >` → `showWingFunc` (tương thích Flash & H5).
     2. `Mua vật phẩm liên quan đến cánh... >` → `sendDirectNPCShop(..., 87)` (`onOpenShop(87)`).
     3. `Đổi Túi Quà Cánh Ánh Sáng` → đổi `10 × 2843` (*Mảnh Ghép Cánh*) lấy `1 × 3859` (*Túi Quà Cánh Ánh Sáng Trắng*).
     4. `Tìm hiểu về cánh` → hiển thị hướng dẫn qua `onList` kèm nút `Quay lại`.
   - Tạo seed idempotent `supabase/seeds/zzz_fix32_wing_light_bag_loot.sql` sửa `3859` rơi đúng `1675` (*Cánh Ánh Sáng*).
3. **Sách Tiến Hóa (`ID 29`):**
   - Tạo `internal/application/pet/handbook.go` (`ActivateHandbookPet`, `ActivateHandbookPetByGold`) dùng `handbookLocks sync.Map`, trừ `CurrencyNpPoint` (clamp không vượt `ActiveNum1`) hoặc Vàng VIP (`ceil(remaining/5)`), lưu `FeatureActivePet` + `charRepo.Update`.
   - Cập nhật `internal/presentation/rtmp/handlers/pet/handler.go` (đăng ký `activePetGold`) và `active.go` (parse `{pid, num, moneyType}`, gửi `onUPP` + `updateActivatePetObj`, trả `{pid, activedNum, actived}`, báo `onSystemMidMsg` thân thiện khi lỗi nghiệp vụ).
   - Giữ `activePet` / `activePetGold` ngoài `ws_notify_rpcs.go` để H5 nhận đủ `_result`.

---

## 4. Cách kiểm tra

- **Unit & Regression Tests:**
  - `internal/presentation/rtmp/handlers/npc/wing_envoy_fix32_test.go` (Flash + H5).
  - `internal/application/pet/handbook_fix32_test.go` (partial NLTN, clamp, full unlock, already-activated, insufficient NLTN, VIP check, gold cost `ceil(remaining/5)`).
  - `internal/presentation/rtmp/handlers/pet/handbook_fix32_test.go` (dispatch `activePet` & `activePetGold`, `onUPP` + `updateActivatePetObj` + `_result` trên Flash + H5).
- **Log build & test:** `logs/build_test_fix32_20261219.log`.
- **Docker verification:** `docker compose -f docker/docker-compose.yml up -d --build mcgame-server rtmp-edge`, kiểm tra `curl http://localhost:8888/s/sv/profile/config.xml` và áp dụng seed `zzz_fix32_wing_light_bag_loot.sql`.

---

## 5. Bổ sung (`FIX_32B`): Đồng bộ & build lại bộ công cụ Install / Update / Publish (Windows + Linux)

- **`internal/deploytool/envfile.go`:** Thêm `RenderConfigXML(repoRoot, envMap)` đọc `frontend/s/sv/profile/config.xml.template`, thay thế `${SERVER_NAME}`, `${SERVER_PUBLIC_HOST}`, `${WEB_HTTP_PORT}`, `${RTMP_PORT}` (fallback `BB MCG`, `localhost`, `8888`, `1935`).
- **`internal/deploytool/publish.go`:** Ngoại lệ giữ `frontend/s/sv/profile/config.xml.template` trong danh sách clean repo (`ScanRepoFiles` bổ sung trực tiếp nếu file bị prefix `frontend/s/sv/` che) và loại trừ tuyệt đối `frontend/s/sv/profile/config.xml`.
- **`cmd/bbinstall/main.go`, `cmd/bbupdate/main.go`, `scripts/update_server.sh`:** Tự động gọi `RenderConfigXML` / `render_config_xml` sau `git pull` và sau giải nén assets; `bbupdate` và `update_server.sh` tự động `git checkout -- frontend/s/sv/profile/config.xml` nếu file còn bị Git track ở bản cũ để tránh xung đột `git pull`.
- **`cmd/bbpublish/main.go`:** Mở rộng `buildAndStageTools` build và copy sang `_output/tools/` đủ **7 binary** (`bb-install.exe`, `bb-update.exe`, `bb-publish.exe`, `MCGameLauncher.exe`, `bb-install-linux`, `bb-update-linux`, `bb-publish-linux`) cùng **3 script** (`install_server.sh`, `update_server.sh`, `set_endpoint.ps1`).
- **Log kiểm thử & danh sách binary:** `logs/build_test_fix32_tools_20261219.log`.
