# FIX_25 — Hỗ Trợ Đăng Nhập ID/Email Trên Flash & Sửa Toàn Diện Chân Hồn Pet (`PRS`)

> **Ngày hoàn thành:** 2026-12-18  
> **Phạm vi:** Sửa triệt để đăng nhập ID/Email trên Flash Client (`LoginCanvas` + RTMP Auth + Postgres) và hệ thống Chân Hồn Pet (`PRS` — `tid`, nâng cấp cây Chân Hồn, thu thập Lộ Thu Thập/Vàng, đổi 3 mảnh khác nhau, thần hóa có thời hạn, đồng bộ UI callbacks, H5 `ws_notify_rpcs.go` và cộng chỉ số vào Pet chiến đấu).

---

## 1. Hiện tượng

1. **Lỗi 1 — Đăng nhập bằng ID & Email trên Flash Client:**
   - Người chơi trên Flash Client (`LoginCanvas`) đăng nhập bằng **Email** (hoặc có khoảng trắng đầu/cuối, viết hoa/thường) có thể không đăng nhập được hoặc kết nối scene gặp lỗi sai tên tài khoản so với Web / H5 (`FEAT_12`).
   - Dữ liệu seed `admin1` và `admin2` dùng trùng email `admin@example.com`, dễ gây khớp nhầm tài khoản giữa kết nối `master` và `tcn/line`.
   - Giao diện thông báo đăng nhập [`frontend/s/sv/profile/info.html`](file:///d:/MCG/frontend/s/sv/profile/info.html) chưa ghi rõ Flash hỗ trợ đăng nhập bằng cả **ID** lẫn **Email**.
2. **Lỗi 2 — Tính năng Chân Hồn Pet (`PRS`) mở được nhưng không nâng cấp được:**
   - Mở giao diện Chân Hồn Pet thấy panel bình thường, nhưng bấm **Nâng cấp** cây Chân Hồn không lên cấp, không trừ `realSoulStone` hoặc không cập nhật chỉ số Pet chiến đấu; các nút **Thu thập miễn phí**, **Thu thập vàng**, **Thu thập 6 lần**, **Đổi mảnh** và **Thần hóa** bị lệch cơ chế gốc và không đẩy cập nhật tiền tệ/panel đồng nhất trên cả Flash và H5.

---

## 2. Nguyên nhân gốc rễ

1. **Lỗi 1 (Đăng nhập ID/Email trên Flash):**
   - Trong `LoginCanvas.as` (chỉ đọc đối chiếu), `inputUser` không có `restrict` ký tự `@`/`.` nhưng cũng **không gọi `.trim()`** chuỗi tài khoản trước khi gửi `_connect` / `OnConnectAuth`.
   - Ở phía DB/Go, `public.get_account_by_username`, `public.verify_account_password` và [`internal/application/auth/service.go`](file:///d:/MCG/internal/application/auth/service.go) thiếu chuẩn hóa `btrim`/`strings.TrimSpace`; hàm `public.account_exists_by_username` chỉ so sánh khớp đúng `username` (phân biệt hoa/thường, không kiểm tra `lower(btrim(email))`).
   - [`internal/infrastructure/rtmp/connection_handler.go`](file:///d:/MCG/internal/infrastructure/rtmp/connection_handler.go) (`parseCredentials`, `parseSceneCredentials`) chưa trim `username` và chưa hỗ trợ fallback `map[string]interface{}` / `ExtraArgs` trực tiếp trên kết nối scene; `OnConnectAuth` đẩy tên thô thay vì `resp.Username` chuẩn hóa sang `sendSceneConnectCallbacks`.
   - [`supabase/seeds/accounts.sql`](file:///d:/MCG/supabase/seeds/accounts.sql) có 2 dòng `admin1` và `admin2` dùng chung `admin@example.com`.
2. **Lỗi 2 (Chân Hồn Pet `PRS`):**
   - **Khởi tạo `tid = "0"`:** [`state.go`](file:///d:/MCG/internal/application/prs/state.go), [`login_blobs.go`](file:///d:/MCG/internal/application/statfeature/login_blobs.go), [`login_cdata_blobs.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/auth/login_cdata_blobs.go) và [`handlers/prs/handler.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/prs/handler.go) trả `"tid": "0"` thay vì `"1"`, làm H5 vô hiệu hóa nút Nâng cấp (`bZ > 0`) và Flash `PRSPanel.updatePRSTree` lệch nút cây cấp 1.
   - **Sai công thức `AddSoulTreeLvl`:** [`service.go`](file:///d:/MCG/internal/application/prs/service.go) đọc `cost_stone` của `nextTid` (`currentTid + 1`) thay vì `curTpl := GetPrsTree(currentTid)` -> kiểm tra `curTpl.NextID > 0` và trừ `curTpl.CostStone` (từ mốc `1` tốn `230` thạch lên `2`; mốc `50` có `next_id = 0` và `cost_stone = 0`).
   - **Sai cơ chế Thu thập (`collect.go`) & Đổi mảnh (`swap.go`):** `FreeCollect` dùng giới hạn cứng 5 lần/ngày thay vì trừ `1` `CurrencyRealSoulWater` (`228`, `realSoulWater`), `+25` `CurrencyRealSoulStone` (`226`), `10%` mảnh; `GoldCollect` thiếu `+25` đá và `+148` `CurrencyRealSoulCrystal` (`227`) khi trượt (`80%`); `GoldCollectThree` chỉ quay `3` lần thay vì **`6` lần** (`888` vàng = 6x148 vàng, `+150` đá, đảm bảo tối thiểu `1` mảnh, các lượt trượt `+148` kết tinh). `SwapChip`/`SwapChipTimes` đổi 1 ô thay vì yêu cầu đủ **3 mảnh khác loại** tại `excBag[1..3]`. `ActiveShow` cộng `tpl.LimitTime` thô thay vì `* 60000` ms.
   - **Thiếu callbacks & chặn H5 WS:** [`handlers/prs/`](file:///d:/MCG/internal/presentation/rtmp/handlers/prs/actions.go) không đẩy `onMinusMoney`/`onAddMoney`/`onUPP`, thiếu `updatePRSPanel` cho nhiều mutator và nuốt lỗi âm thầm thay vì gửi `onSystemMidMsg`; [`ws_notify_rpcs.go`](file:///d:/MCG/internal/infrastructure/rtmp/ws_notify_rpcs.go) thiếu **9/13** mutator `PRS` (`activePRSShow`, `activePRSShowSpe`, `cancelPRSShow`, `goldPRSCollect`, `goldPRSCollectThree`, `replacePRSShow`, `swapPRSChip`, `swapPRSChipTimes`, `updateActivePRSShow`).
   - **Sai tầng cộng chỉ số (`statfeature` vs `pet`):** [`statfeature/character.go`](file:///d:/MCG/internal/application/statfeature/character.go) cộng `applyPRSBonus` lên **Character** bằng key sai (`treeId`/`showId`) và chỉ đọc 1 node/`PT1..3`, không qua `pet.Service.EnrichPet` cũng như không map đúng các thuộc tính `14`, `31`, `59..63` của `data_tbl_prs_tree` / `data_tbl_prs_show` sang `domainpet.EquipmentStatBonuses`.

---

## 3. Giải pháp

1. **Đăng nhập ID/Email Flash (`auth` & SQL):**
   - Tạo seed [`supabase/seeds/zzz_fix25_auth_id_or_email_and_indexes.sql`](file:///d:/MCG/supabase/seeds/zzz_fix25_auth_id_or_email_and_indexes.sql) và cập nhật [`supabase/seeds/accounts.sql`](file:///d:/MCG/supabase/seeds/accounts.sql): chuẩn hóa `btrim`/`lower`, bổ sung `ORDER BY` xác định cho `get_account_by_username` & `verify_account_password`, hỗ trợ email cho `account_exists_by_username`, tạo index `lower(btrim(username))`/`lower(btrim(email))` và tách email trùng `admin1@example.com` / `admin2@example.com`.
   - Cập nhật [`internal/application/auth/service.go`](file:///d:/MCG/internal/application/auth/service.go), [`internal/infrastructure/rtmp/connection_handler.go`](file:///d:/MCG/internal/infrastructure/rtmp/connection_handler.go), [`internal/presentation/rtmp/handlers/auth/login.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/auth/login.go) và [`frontend/s/sv/profile/info.html`](file:///d:/MCG/frontend/s/sv/profile/info.html) để trim khoảng trắng, phân giải email không phân biệt hoa/thường và dùng tên `resp.Username` chuẩn hóa xuyên suốt session/callback.
2. **Logic lõi `PRS` (`internal/application/prs/` & login blobs):**
   - Đặt `defaultTid = "1"` và chuẩn hóa `""`/`"0"` -> `"1"` trong [`state.go`](file:///d:/MCG/internal/application/prs/state.go), [`login_blobs.go`](file:///d:/MCG/internal/application/statfeature/login_blobs.go), [`login_cdata_blobs.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/auth/login_cdata_blobs.go).
   - Cập nhật [`service.go`](file:///d:/MCG/internal/application/prs/service.go): khóa `s.mu` trên mọi mutator, sửa `AddSoulTreeLvl` đọc `curTpl := GetPrsTree(currentTid)` (`NextID` + `curTpl.CostStone`, hoàn tiền nếu lỗi lưu DB), kiểm tra sức chứa túi trước khi trừ tài nguyên trong `ExchangeChip`.
   - Cập nhật [`collect.go`](file:///d:/MCG/internal/application/prs/collect.go) (`FreeCollect`, `GoldCollect`, `GoldCollectThree`), [`swap.go`](file:///d:/MCG/internal/application/prs/swap.go) (`maxDistinctExcSets` 3 mảnh khác loại + pre-check `chipBag`), [`forms.go`](file:///d:/MCG/internal/application/prs/forms.go) (`limit_time * 60000` cho `ActiveShow`).
3. **RTMP Callbacks, H5 `ws_notify_rpcs.go` & Chỉ số Pet chiến đấu:**
   - Cập nhật [`internal/presentation/rtmp/handlers/prs/{handler,actions,collect}.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/prs/handler.go): fallback `charIDFromCtx` từ `GetCharacterID()` / `GetSession().CharacterID`, phát `onMinusMoney`/`onAddMoney`/`onUPP`, `updatePRSPanel` trên mọi mutator và `onSystemMidMsg` khi lỗi.
   - Bổ sung 9 RPC `PRS` notify vào [`ws_notify_rpcs.go`](file:///d:/MCG/internal/infrastructure/rtmp/ws_notify_rpcs.go) (giữ `initPRSPanel` là Responder cho cả Flash & H5).
   - Thêm `GetAllPrsTrees()` trong [`gamedata/{cache,manager}.go`](file:///d:/MCG/internal/gamedata/cache.go), gỡ `applyPRSBonus` sai khỏi [`statfeature/character.go`](file:///d:/MCG/internal/application/statfeature/character.go), triển khai `AggregatePetPRSBonuses` trong [`statfeature/pet.go`](file:///d:/MCG/internal/application/statfeature/pet.go) (cộng dồn `TBL_PRS_TREE` đến `curLevel` + các `TBL_PRS_SHOW` đang kích hoạt & còn hạn, map chuẩn prop `1..63`), và nối vào `pet.Service.enrichPet` tại [`pet/service.go`](file:///d:/MCG/internal/application/pet/service.go).

---

## 4. Cách kiểm tra

1. **Kiểm tra comment & cú pháp Go:**
   - Kiểm tra `git diff --unified=0 -- "*.go"` xác nhận `0` inline comment mới.
   - Chạy `GOARCH=amd64 go vet ./...` → **PASS (exit 0)**.
   - Chạy `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → **PASS (exit 0)**.
2. **Kiểm thử đơn vị & Concurrency (`-race`):**
   - Toàn bộ test Go `GOARCH=amd64 go test -p 4 -count=1 ./...` → **100% PASS** (`logs/build_test_fix25_20261218.log`), bao gồm các bộ test mới:
     - [`internal/application/auth/service_test.go`](file:///d:/MCG/internal/application/auth/service_test.go)
     - [`internal/infrastructure/rtmp/connection_handler_fix25_test.go`](file:///d:/MCG/internal/infrastructure/rtmp/connection_handler_fix25_test.go) & [`ws_notify_rpcs_test.go`](file:///d:/MCG/internal/infrastructure/rtmp/ws_notify_rpcs_test.go)
     - [`internal/presentation/rtmp/handlers/auth/login_email_fix25_test.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/auth/login_email_fix25_test.go)
     - [`internal/application/prs/{prs_test,collect_test}.go`](file:///d:/MCG/internal/application/prs/prs_test.go)
     - [`internal/presentation/rtmp/handlers/prs/handler_fix25_test.go`](file:///d:/MCG/internal/presentation/rtmp/handlers/prs/handler_fix25_test.go)
     - [`internal/application/statfeature/prs_pet_fix25_test.go`](file:///d:/MCG/internal/application/statfeature/prs_pet_fix25_test.go) & [`internal/application/pet/prs_bonus_fix25_test.go`](file:///d:/MCG/internal/application/pet/prs_bonus_fix25_test.go)
   - Chạy `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` cho 7 package (`application/auth`, `handlers/auth`, `infrastructure/rtmp`, `application/prs`, `handlers/prs`, `application/statfeature`, `application/pet`) → **7/7 PASS (`0` data race)**.
3. **Kiểm thử trực tiếp Docker & Database (`supabase-db`):**
   - Áp dụng [`zzz_fix25_auth_id_or_email_and_indexes.sql`](file:///d:/MCG/supabase/seeds/zzz_fix25_auth_id_or_email_and_indexes.sql) thành công trên `supabase-db` (`CREATE FUNCTION x3, CREATE INDEX x2, UPDATE 1 x2`).
   - Xác minh truy vấn thực tế: `SELECT username, email FROM public.get_account_by_username('  ADMIN1@EXAMPLE.COM ');` và `('admin1')` đều trả về `admin1 | admin1@example.com`; dữ liệu `prs_tree_rows = 50`, `prs_show_rows = 22`, `prs_chip_rows = 10`.
   - Rebuild & khởi động lại `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` → container `Up`, nạp đủ **`92` bảng / `179,782` bản ghi**, mở cổng `1935` (RTMP Flash), `8080` (Public WS H5), `8081` (Admin HTTP), log sạch lỗi.
