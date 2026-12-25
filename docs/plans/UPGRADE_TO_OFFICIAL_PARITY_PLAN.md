# Kế hoạch nâng cấp BB-MCG tiệm cận Client Chính thức (`Lezi 0.9.9a33.532` & `VPT VN`)

**Trạng thái:** **CHỜ DUYỆT**  
**Tài liệu cơ sở:** [OFFICIAL_CLIENTS_ANALYSIS.md](../research/OFFICIAL_CLIENTS_ANALYSIS.md) (cập nhật **2026-12-24**, baseline `FIX_51`, `HEAD = 1331adad00467011125a8fae17c05c4e8a76b118`).  
**Ràng buộc cứng:**
- Giữ tương thích đồng thời Flash `0.9.9a33.490` và H5 `mch5` (`index.0323f.js`).
- **Không** ghi đè Activity ID `84` (*Ma Pháp Chi Vương*) và `85` (*Thành Phố Chìm Đắm*).
- **Không** tạo `currency_type` mới theo từng năm (dải `0–71` thuộc `GamePredef`, `72–199` dự phòng, `200+` tăng dần).
- **Không** làm mất chuỗi tiếng Việt hiện có; schema qua `supabase db diff`, dữ liệu tĩnh qua `supabase/seeds/` idempotent.
- Phase 1 **chỉ** nhận hạng mục có mức tin cậy **`A` hoặc `B`**.

---

## Bảng tổng quan 3 Phase

| Phase | Rủi ro | Số hạng mục | Yêu cầu client | Mặc định khi triển khai |
|---|---|---:|---|---|
| **Phase 1** | Thấp | 4 (`P1-01`..`P1-04`) | Flash `490` + H5 `0323f` hiện có | Bật ngay sau khi test đạt |
| **Phase 2** | Trung bình | 4 (`P2-01`..`P2-04`) | Backend sẵn sàng; client cũ bỏ qua | Tắt qua feature flag runtime |
| **Phase 3** | Cao | 3 (`P3-01`..`P3-03`) | Nâng SWF `490 → 532` + Việt hóa lại | Triển khai riêng có backup `490` |

---

## Phase 1 — Rủi ro thấp (Chỉ tin cậy `A`/`B`, chạy ngay trên Flash `490` & H5 `0323f`)

### P1-01 — Rà soát & sửa `skillLearnByClient` trong `ws_notify_rpcs.go` (Tin cậy `A`)
- **Vấn đề và bằng chứng:** [OFFICIAL_CLIENTS_ANALYSIS.md §3](../research/OFFICIAL_CLIENTS_ANALYSIS.md#3-tính-năng-bb-mcg-chưa-có-lezi-099a33532-vs-bb-mcg) — `skillLearnByClient` là RPC kiểu **Responder** trên cả Lezi `532` lẫn Flash `490`, nhưng hiện đang nằm trong `ws_notify_rpcs.go` (chặn `_result` trên WebSocket H5).
- **Thay đổi:** Xác minh call-site trong `frontend/h5/assets/main/index.0323f.js` (offset `4804653..4804862`). Nếu H5 gọi qua `net.call` chờ `_result`, gỡ `skillLearnByClient` khỏi `wsNotifyOnlyRPCList`. Kiểu RPC: **Responder** (nếu Flash/H5 đều chờ) hoặc **Dual-mode**.
- **Phạm vi:** `internal/infrastructure/rtmp/ws_notify_rpcs.go`, `internal/infrastructure/rtmp/ws_notify_rpcs_test.go` (kiểm tra thêm test case).
- **Flash / H5:** Flash không đổi; H5 nhận đúng `_result` khi học/nâng kỹ năng, hết treo/timeout nếu client chờ phản hồi. Không cần preload hay asset.
- **Test:** `$env:GOARCH='amd64'; go test -race ./internal/infrastructure/rtmp/...`. Kiểm tra tay trên **Flash** (mở bảng kỹ năng học 1 skill, thấy trừ tiền/EXP và cập nhật ngay) và **H5** (mở bảng kỹ năng học 1 skill, xác nhận không có log `unknown txid` hay treo nút).
- **Rollback:** `git revert` commit sửa `ws_notify_rpcs.go` và rebuild `bin/gameserver.exe`.
- **Phụ thuộc:** Không.

### P1-02 — Bổ sung handler `setWingHide` (ẩn/hiện cánh) (Tin cậy `A`)
- **Vấn đề và bằng chứng:** [OFFICIAL_CLIENTS_ANALYSIS.md §3 & Q8](../research/OFFICIAL_CLIENTS_ANALYSIS.md#6-trả-lời-câu-hỏi-mở-q1q11) — `CharactorPanel.as:4366-4368, 4862` gọi `setWingHide(selected:Boolean)` kiểu **Responder** (`onSetWingHide`), đã ghi nhận thiếu ở `FIX_50` mục 4.
- **Thay đổi:** Đăng ký RPC `setWingHide` (**Responder**, trả boolean trạng thái mới), lưu cờ ẩn cánh trong state nhân vật (`player.character_stat_features` JSONB hoặc field hiện có), đẩy cập nhật ngoại hình cánh cho map (`onWingOn`/`onWingOff` theo client).
- **Phạm vi:** `internal/presentation/rtmp/handlers/wing/handler.go`, `internal/presentation/rtmp/handlers/wing/hide.go` `(mới)`, `internal/presentation/rtmp/handlers/wing/hide_test.go` `(mới)`. Không cần migration DB mới nếu lưu vào JSONB sẵn có.
- **Flash / H5:** Cả Flash `490` và H5 `0323f` đều có sẵn nút checkbox ẩn cánh; không cần asset mới.
- **Test:** `$env:GOARCH='amd64'; go test -race ./internal/presentation/rtmp/handlers/wing/...`. Kiểm tra tay trên **Flash** và **H5**: tích/bỏ tích ẩn cánh → nhân vật ẩn/hiện cánh ngay, người chơi khác cùng map thấy đồng bộ, đăng nhập lại vẫn giữ nguyên.
- **Rollback:** Gỡ đăng ký `setWingHide` trong `wing/handler.go` và xóa file mới.
- **Phụ thuộc:** Không.

### P1-03 — Bổ sung icon `NPC_CRE_500011.jpg` (`3060100500011`) từ Lezi (Tin cậy `A`)
- **Vấn đề và bằng chứng:** [OFFICIAL_CLIENTS_ANALYSIS.md §4.3 & Q7](../research/OFFICIAL_CLIENTS_ANALYSIS.md#43-asset-thiếu-assets_missingtsv) — `icon/creature/NPC_CRE_500011.jpg` (MD5 `18743ca1b61b284c8a59990cfe55bc79`) trả `200 OK` trên Lezi CDN nhưng local Flash (`frontend/s/res/`) đang thiếu (`False`).
- **Thay đổi:** Sao chép file đã xác minh SHA-256 từ `temp/cn_research/lezi/res/18743ca1b61b284c8a59990cfe55bc79` vào `frontend/s/res/18743ca1b61b284c8a59990cfe55bc79` (giữ nguyên tên MD5).
- **Phạm vi:** `frontend/s/res/18743ca1b61b284c8a59990cfe55bc79` `(mới — nằm ngoài git theo .gitignore, đồng bộ qua release assets)`.
- **Flash / H5:** Flash tải được đúng icon `3060100500011` thay vì lỗi thiếu file; H5 không bị ảnh hưởng.
- **Test:** `curl -I http://localhost:8888/s/res/18743ca1b61b284c8a59990cfe55bc79` trả `200 OK`. Kiểm tra tay trên **Flash**: mở pet *Kim Lan Tinh Trạch* (`2331`/`2332`) và bảng skill/pet icon xác nhận hiển thị đúng ảnh; trên **H5**: xác nhận không có lỗi hồi quy.
- **Rollback:** Xóa file `frontend/s/res/18743ca1b61b284c8a59990cfe55bc79`.
- **Phụ thuộc:** Không.

### P1-04 — Xác nhận & đồng bộ thuộc tính buff `prop = 41 / 42` trong combat (Tin cậy `A`)
- **Vấn đề và bằng chứng:** [OFFICIAL_CLIENTS_ANALYSIS.md Q5](../research/OFFICIAL_CLIENTS_ANALYSIS.md#6-trả-lời-câu-hỏi-mở-q1q11) — Truy vấn trực tiếp Postgres `data.data_tbl_buff` (`prop1..prop6 IN (41,42)`, 27 dòng) xác nhận: `prop=41` là ngăn chặn ST vật lý (*Chiến Phách* `1959-1961`), `prop=42` là ngăn chặn/hấp thu ST ma pháp (*Kết Giới Hấp Pháp* `1386,1394,1395`), cả hai trên *Thần Chi Quỹ Tích* (`2846-2848`) & *Niết Bàn* (`3295-3307`).
- **Thay đổi:** Áp dụng công thức chặn/miễn ST vật lý (`41`) và ma pháp (`42`) theo `prop_num` trong bộ xử lý sát thương chiến đấu. Không thay đổi RPC.
- **Phạm vi:** `internal/application/combat/service.go`, `internal/domain/combat/damage.go` (kiểm tra công thức sẵn có), file test `internal/application/combat/buff_prop_41_42_test.go` `(mới)`.
- **Flash / H5:** Cả hai client dùng chung logic chiến đấu server-side; icon buff đã gửi sẵn từ `FIX_49`.
- **Test:** `$env:GOARCH='amd64'; go test -race ./internal/application/combat/... ./internal/domain/combat/...`. Kiểm tra tay trên **Flash** và **H5**: dùng pet có *Chiến Phách* / *Kết Giới Hấp Pháp* / *Thần Chi Quỹ Tích* vào trận, xác nhận sát thương vật lý/ma pháp giảm đúng tỉ lệ %.
- **Rollback:** `git revert` commit xử lý `prop 41/42`.
- **Phụ thuộc:** Không.

---

## Phase 2 — Rủi ro trung bình (Backend + DB mới, mặc định TẮT bằng feature flag)

### P2-01 — Backend `EquipLock` (`changeLock`) (Tin cậy `A`)
- **Vấn đề và bằng chứng:** Lezi `Slot.as:942` gọi `changeLock` (**Responder**).
- **Thay đổi:** Thêm handler `changeLock` (**Responder**), khóa/mở khóa trang bị an toàn dưới `charLocks`, lưu DB; giữ tắt qua cờ cấu hình `feature_equip_lock=false` cho tới khi client hỗ trợ.
- **Phạm vi:** `internal/presentation/rtmp/handlers/item/equip_lock.go` `(mới)`, `internal/presentation/rtmp/handlers/item/handler.go`.
- **Flash / H5:** Flash `490` và H5 `0323f` chưa có nút `changeLock`; cờ tắt đảm bảo 0 ảnh hưởng.
- **Test:** `go test -race ./internal/presentation/rtmp/handlers/item/...`. Flash/H5: kiểm tra không lỗi đăng nhập & khóa/mở khóa thủ công hiện có vẫn chạy bình thường.
- **Rollback:** Giữ/tắt cờ `feature_equip_lock=false` hoặc `git revert`.
- **Phụ thuộc:** Không.

### P2-02 — Backend `JuHuaSuanLog` (`getJuhuaSuanLogData`) (Tin cậy `A`)
- **Vấn đề và bằng chứng:** Lezi `JuHuaSuanLogPanel.as:166` gọi `getJuhuaSuanLogData` (**Responder**).
- **Thay đổi:** Lưu nhật ký mua JuHuaSuan vào `player.character_stat_features` (hoặc bảng log riêng qua `supabase db diff`), thêm handler `getJuhuaSuanLogData` (**Responder**). Mặc định tắt qua cờ runtime.
- **Phạm vi:** `internal/presentation/rtmp/handlers/phase6events/juhuasuan_log.go` `(mới)`, `internal/presentation/rtmp/handlers/phase6events/handler.go`.
- **Flash / H5:** Không ảnh hưởng Flash `490` và H5 `0323f` khi cờ tắt.
- **Test:** `go test -race ./internal/presentation/rtmp/handlers/phase6events/...`. Flash/H5: mở sự kiện JuHuaSuan kiểm tra không hồi quy.
- **Rollback:** Tắt cờ runtime; rollback code bằng `git revert`.
- **Phụ thuộc:** Không.

### P2-03 — Backend mini-game `AABBGuess` & `GHDS` (Tin cậy `A`)
- **Vấn đề và bằng chứng:** Lezi `AABBGuessPanel.as` (6 RPC: `buyTimesAABBGuess` **Responder**; `buyTimesAABBGuessAndStart`, `getAABBGuessData`, `getAABBGuessScore`, `submitAABBGuess`, `summerGameAABBGuess` **Callback/Notify**) và `GHDSPanel.as` (5 RPC: `buyTimesGHDS` **Responder**; `clickGHDS`, `getGHDSData`, `getGHDSScore`, `summerGameGHDS` **Callback/Notify**).
- **Thay đổi:** Tạo service lưu trạng thái ngày ICT + giới hạn lượt + bảng xếp hạng DB (`supabase db diff` khi triển khai), thêm handler dưới `internal/presentation/rtmp/handlers/minigame/`. **Không** thêm các RPC Responder (`buyTimesAABBGuess`, `buyTimesGHDS`) vào `ws_notify_rpcs.go`. Tắt bằng feature flag.
- **Phạm vi:** `internal/presentation/rtmp/handlers/minigame/aabb_ghds.go` `(mới)`, `internal/presentation/rtmp/handlers/minigame/handler.go`, migration mới `(mới, sinh qua supabase db diff)`.
- **Flash / H5:** Chỉ kích hoạt khi client hỗ trợ UI (`Phase 3`); không ảnh hưởng mini-game hiện có.
- **Test:** `go test -race ./internal/presentation/rtmp/handlers/minigame/...`. Flash/H5: kiểm tra `SummerGames` hiện có (`ID 46`) không hồi quy.
- **Rollback:** Tắt feature flag; giữ bảng DB mới hoặc rollback qua migration đối ứng.
- **Phụ thuộc:** Không.

### P2-04 — Backend `PetArenaKing` (*Thú Vương Tranh Bá*, Activity `86`) (Tin cậy `A`)
- **Vấn đề và bằng chứng:** Lezi `PetArenaKingPanel.as`, `PetArenaKingRankPanel.as`, `AIConfPetArenaKingPanel.as` (10 RPC: **Responder** `clearKingArenaCD`, `payKingTicket`; **Callback/Notify** `addPetFightNumKing`, `getPetArenaKingConf`, `getPetArenaKingData`, `getPetArenaKingInfo`, `getPetArenaKingRank`, `getPetRankAwardKing`, `petArenaKingFight`, `petArenaKingTicket`). Activity ID `86` **không** xung đột với `84`/`85` của BB-MCG.
- **Thay đổi:** Thiết kế service + schema qua `supabase db diff` (đội hình 8 pet, vé, cooldown, xếp hạng mùa), dùng `currency_keys.go` dải `200+` ổn định nếu cần tiền tệ riêng (không tạo ID theo năm). Mặc định `data_tbl_activity.id=86` `enable=false`.
- **Phạm vi:** `internal/domain/character/currency_keys.go` (chỉ nếu cần tiền tệ mới), `internal/presentation/rtmp/handlers/petarena/king.go` `(mới)`, `supabase/seeds/zzz_pet_arena_king_activity_86.sql` `(mới)`, migration mới `(mới)`.
- **Flash / H5:** An toàn hoàn toàn với Flash `490` và H5 `0323f` do `enable=false` và `callback_activity_flash.go` lọc ID `> 83` trên Flash `490`.
- **Test:** `go test -race ./internal/presentation/rtmp/handlers/petarena/...`. Flash/H5: kiểm tra Đấu Pet hiện tại không bị ảnh hưởng.
- **Rollback:** Đặt `enable=false` cho ID `86` và `git revert` code.
- **Phụ thuộc:** Chốt thiết kế phần thưởng mùa.

---

## Phase 3 — Rủi ro cao (Nâng cấp SWF `490 → 532`, asset, Việt hóa lại)

### P3-01 — Đồng bộ chọn lọc dữ liệu & asset mới từ Lezi `532` (giữ tiếng Việt) (Tin cậy `A`)
- **Vấn đề và bằng chứng:** [OFFICIAL_CLIENTS_ANALYSIS.md §4.1](../research/OFFICIAL_CLIENTS_ANALYSIS.md#41-bảng-gamedatad-có-thêm-id-mới-ở-lezi-532-so-với-local-490_sv-table_difftsv) — Lezi `532` có thêm ID mới (`+19` trang bị, `+89` item, `+6` NPC, `+43` quest, `+16` skill, `+27` buff, `+6` feast, `+6` suit, `+5` achievement, `+6` fairy).
- **Thay đổi:** Đối chiếu từng bảng trong `temp/cn_research/reports/new_ids_*.tsv`; chỉ nhập ID mới chưa tồn tại ở BB-MCG qua seed idempotent (giữ nguyên 100% tên tiếng Việt hiện có, tham chiếu `ChFields.swf` VN chính thức `51cd7fa4...` để dịch chuẩn). Đồng bộ asset mới kèm kiểm tra `200 OK` và `PreloadCreatureTemplates` cho mọi pet có `id > 2330` (`internal/infrastructure/rtmp/connection_creature_cache.go`).
- **Phạm vi:** `supabase/seeds/zzz_lezi532_new_data.sql` `(mới)`, `internal/infrastructure/rtmp/connection_creature_cache.go`, `frontend/s/res/*` (ngoài git).
- **Flash / H5:** Phải test cả Flash (`PreloadCreatureTemplates` cho pet `> 2330`) và H5 (cập nhật XML `frontend/h5/data/*.xml`).
- **Test:** Chạy seed 2 lần kiểm tra idempotent; `go test -race ./internal/infrastructure/rtmp/...`; test mở pet/item/quest mới trên cả Flash và H5.
- **Rollback:** Khôi phục DB từ backup trước khi chạy seed; giữ nguyên bản asset cũ.
- **Phụ thuộc:** Người dùng duyệt danh sách ID cần nhập và nguồn Việt hóa.

### P3-02 — Adapter Activity ID theo phiên bản client (`Flash 490` / `Flash 532` / `H5`) (Tin cậy `A`)
- **Vấn đề và bằng chứng:** [OFFICIAL_CLIENTS_ANALYSIS.md §4.2](../research/OFFICIAL_CLIENTS_ANALYSIS.md#42-xung-đột-activity-id-activity_idstsv) — Lezi `532` gán `84 = molitaojin`, `85 = mcadpanel`, `86 = shouwangzhengba`, xung đột trực tiếp với BB-MCG (`84 = Ma Pháp Chi Vương`, `85 = Thành Phố Chìm Đắm`).
- **Thay đổi:** Mở rộng `internal/infrastructure/rtmp/callback_activity_flash.go` để ánh xạ theo version client + `IsWebSocket()`:
  - **H5:** giữ nguyên `84` (*Ma Pháp Chi Vương*) và `85` (*Thành Phố Chìm Đắm*).
  - **Flash `490`:** tiếp tục lọc ẩn `id > 83`.
  - **Flash `532`:** ánh xạ riêng `molitaojin` / `shouwangzhengba` mà **không** ghi đè `84`/`85` trong `data.data_tbl_activity`.
- **Phạm vi:** `internal/infrastructure/rtmp/callback_activity_flash.go`, `internal/infrastructure/rtmp/callback_activity_flash_test.go`.
- **Flash / H5:** Đảm bảo 3 client đồng tồn tại không hiện nhầm icon hay ô trống `48×48`.
- **Test:** `go test -race ./internal/infrastructure/rtmp/...`. Test tay mở thanh Activity trên Flash `490`, Flash `532`, và H5.
- **Rollback:** `git revert` commit adapter; giữ nguyên DB `data_tbl_activity`.
- **Phụ thuộc:** `P3-03` (trước khi mở Flash `532`).

### P3-03 — Nâng cấp SWF Flash `490 → 532` kèm bản backup & Việt hóa lại (Tin cậy `A`)
- **Vấn đề và bằng chứng:** Lezi `0.9.9a33.532` có sẵn UI cho `PetArenaKing`, `TreasureTaojin`, `AABBGuess`, `GHDS`, `JuHuaSuanLog`, `EquipLock`, `showVipSuccinctPanel`.
- **Thay đổi:** Giải mã `532`, giữ bản sao lưu `frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027.v490.bak`, Việt hóa lại chuỗi UI (tham chiếu `ChFields.swf` VN chính thức + DB hiện tại), mã hóa lại bằng `out[i] = in[i] ^ ((i+1)%3)`, triển khai thử nghiệm nội bộ trước khi phát hành.
- **Phạm vi:** `frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027`, `frontend/s/res/73d7c51b6d3b9dd6252ba98408212f90` (ngoài git).
- **Flash / H5:** Chỉ tác động Flash; H5 vẫn dùng `index.0323f.js` độc lập.
- **Test:** Đăng nhập bằng `cmd/launcher`, kiểm tra font UTF-8 tiếng Việt, mở toàn bộ panel cũ + panel mới (`PetArenaKing`, `TreasureTaojin`, `AABBGuess`, `GHDS`, `JuHuaSuanLog`, `EquipLock`), đảm bảo 0 lỗi `#1009`/`#1069`. Test hồi quy H5 song song.
- **Rollback:** Đổi lại file `.v490.bak` trong < 1 phút và xóa cache Flash.
- **Phụ thuộc:** `P2-01`..`P2-04`, `P3-01`, `P3-02`.

---

## Tạm hoãn / Không làm

| Hạng mục | Lý do |
|---|---|
| **`ADPanel` (Activity `85` trên Lezi)** | Chỉ là popup quảng cáo cứng trỏ về trang Lezi, không có gameplay. |
| **Ghi đè Activity ID `84`/`85` trong DB** | Phá hỏng *Ma Pháp Chi Vương* và *Thành Phố Chìm Đắm* đang chạy trên H5. |
| **Gán tự động 1.277/1.287 túi Nhóm 8 từ `TBL_PLAN st=3-<id>`** | Đã chứng minh `st=3-<id>` khác không gian ID với `item_id` (xem `Q1`). |
| **Tạo `currency_type` mới theo từng năm** | Vi phạm bất biến phân mảnh số dư trong `docs/memory/currencies.md`. |
| **Trích xuất SWF từ `4399` & `Funmily`** | Bị chặn `robots.txt` / tường đăng nhập (`302`); Funmily ngừng cập nhật từ 2015. |
| **Chép nguyên chuỗi tiếng Trung từ Lezi vào BB-MCG** | Làm mất dữ liệu Việt hóa UTF-8 hiện có. |
| **Tất cả hạng mục `Q2, Q3, Q4, Q6, Q7 (effect), Q8 (Exp 1675/Lv10)` chưa có nguồn** | Chưa đủ bằng chứng (`KHÔNG CÓ NGUỒN`) — tuyệt đối không bịa số liệu. |

---

## Quyết định cần người dùng chốt

1. Có duyệt triển khai **Phase 1** (`P1-01`..`P1-04`) ngay hay chỉ chọn một phần?
2. Với **Q2–Q4, Q6, Q8 (Exp Cánh Ánh Sáng & 3 mã cấp 10), Q10 (`runeExp`)**: giữ nguyên giá trị suy luận hiện tại hay thiết kế bảng cân bằng riêng cho BB-MCG?
3. Có muốn tiếp tục dự án nâng Flash `490 → 532` (**Phase 3**), hay ưu tiên hoàn thiện gameplay & cân bằng trên cặp **Flash `490` + H5 `0323f`** ổn định hiện tại?
4. Có muốn đồng bộ thêm tên tiếng Việt chính thức từ `ChFields.swf` VN (`s3-vuaphapthuat.goplay.vn`, `51cd7fa4...`) cho các mô tả còn thiếu?
