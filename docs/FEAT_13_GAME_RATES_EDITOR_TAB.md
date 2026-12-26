# FEAT_13 — Tab 6: Quản lý Tập trung Tỉ lệ & Xác suất (`/dashboard/game-editor`)

**Ngày hoàn thành:** 2026-12-17  
**Log kiểm chứng:** [`logs/build_test_feat13_rates_tab_20261217.log`](../logs/build_test_feat13_rates_tab_20261217.log)

---

## 1. Mục tiêu & Phạm vi

Xây dựng hệ thống **quét, chuẩn hóa, chỉnh sửa và hot-reload tập trung toàn bộ tỉ lệ / xác suất trong game** dưới dạng **Tab số 6 (`6. Tỉ lệ & Xác suất`)** trên trang `/dashboard/game-editor`, kết nối trực tiếp tới cả:
- **28 tham số Go động (`public.game_tuning`)** thông qua `internal/infrastructure/config/store` (cập nhật tự động qua `LISTEN/NOTIFY config_change` và nút Reload Cache `/api/game-editor/reload`).
- **13 bảng dữ liệu tỉ lệ PostgreSQL (`data.data_tbl_*`)** với phân trang, tìm kiếm theo ID / tên vật phẩm / tên quái, quy đổi `%` thân thiện, sửa từng dòng hoặc nhân/cộng/đặt cố định hàng loạt.

> **Loại trừ bắt buộc:** `data_tbl_box_items` và `data_tbl_item_award` **không** được hiển thị hoặc chỉnh sửa tại Tab 6 (bị chặn cả ở danh mục `rate-registry.ts` lẫn endpoint `/api/game-editor/rates` với HTTP `400`), vì đã thuộc quyền quản lý riêng của **Tab 2. Túi quà & Phần thưởng**.

---

## 2. Danh mục 28 Tham số `Game Tuning` Động (`public.game_tuning`)

Tất cả hằng số tỉ lệ trước đây hardcode trong code Go đã được đưa vào `RateTuning` (`internal/infrastructure/config/store/rate_tuning.go`), đọc qua adapter `cmd/gameserver/rate_adapter.go` (nil-safe fallback 100% về giá trị mặc định cũ để giữ nguyên toàn bộ unit test), kèm seed mặc định tại `supabase/seeds/zz_game_tuning_rates_defaults.sql`:

### Nhóm 1 — Nâng cấp Trang bị (`equip_upgrade`)
1. `equip_star_rates` — Mảng 11 cấp `[100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30]` (`%`) — `handlers/item/star.go`
2. `jewel_upgrade_base_rate` — Mặc định `20` (`%` mỗi viên ngọc) — `handlers/item/jewel.go`
3. `craft_lv5_orange_rate` — Mặc định `5` (`%` ra phẩm chất Cam khi rèn NL cấp 5) — `handlers/item/craft.go`

### Nhóm 2 — Pet, Cánh & Ma Tâm (`pet_wing_heart`)
4. `monster_heart_base_rate` — Mặc định `20` (`%` mỗi Ma Vật Tâm) — `application/monsterheart/upgrade.go`
5. `monster_heart_jingshi_bonus` — Mặc định `20` (`%` cộng thêm khi dùng Ma Tâm Tinh Thạch) — `application/monsterheart/upgrade.go`
6. `wing_star_rates` — Mảng 11 cấp `[100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30]` (`%`) — `application/wing/enhance_hole_star.go`
7. `wing_join_rates` — Mảng 4 phẩm chất `[100, 80, 50, 30]` (`%`) — `application/wing/fusion_enhance.go`
8. `wing_evo_crit_x5_rate` — Mặc định `20` (`%` bạo kích x5 EXP tiến hóa Cánh) — `application/wing/evolution_dye.go`
9. `wing_feather_update_rates` — Mảng 4 bậc `[100, 90, 75, 55]` (`%`) — `application/wing/feather.go`
10. `wing_feather_update_luck_bonus` — Mặc định `5` (`%` mỗi bùa may mắn nâng cấp Lông Vũ) — `application/wing/feather.go`
11. `wing_feather_mix_rate_normal` — Mặc định `60` (`%` dung hợp Lông Vũ thường) — `application/wing/feather.go`
12. `wing_feather_mix_rate_rare` — Mặc định `30` (`%` dung hợp Lông Vũ hiếm) — `application/wing/feather.go`
13. `wing_feather_mix_luck_bonus` — Mặc định `10` (`%` mỗi bùa may mắn dung hợp Lông Vũ) — `application/wing/feather.go`
14. `pet_equ_color_rates` — Mảng 4 bậc `[80, 50, 30, 20]` (`%`) — `application/pet/equip_upgrade.go`
15. `pet_catch_base_higher` — Mặc định `50` (`%`, nền khi hơn cấp quái) — `application/combat/catch.go`
16. `pet_catch_base_equal` — Mặc định `36` (`%`, nền khi bằng cấp quái) — `application/combat/catch.go`
17. `pet_catch_base_lower` — Mặc định `5` (`%`, nền khi thấp hơn cấp quái trong ngưỡng ≤ 5 cấp) — `application/combat/catch.go`
18. `pet_catch_deficit_penalty` — Mặc định `2` (`%` trừ mỗi điểm thiếu độ khó `catchable`) — `application/combat/catch.go`
19. `pet_catch_missing_hp_bonus` — Mặc định `65` (`%`) — `application/combat/catch.go`
20. `mount_feed_crit_rate` — Mặc định `5` (`%` bạo kích +10 EXP Thú Cưỡi) — `application/mount/progress.go`

### Nhóm 4 — Hệ số & Chiến đấu (`server_combat`)
21. `exp_multiplier` — Mặc định `1.0` (`x`) — nối trực tiếp vào `combat/service.go` (`EndBattle`)
22. `drop_multiplier` — Mặc định `1.0` (`x`) — nối trực tiếp vào `combat/rewards.go` & `combat/boss_loot.go`
23. `gold_multiplier` — Mặc định `1.0` (`x`) — nối trực tiếp vào `combat/service.go` (`EndBattle`)
24. `worldboss_silver_rates` — Mảng 5 cấp `[100, 85, 65, 45, 25]` (`%` cổ vũ bằng Bạc) — `application/worldboss/service.go`
25. `quest_drop_multiplier` — Mặc định `5` (`x`) — `combat/rewards.go` & `combat/boss_loot.go`
26. `pet_exp_share_ratio` — Mặc định `0.5` (`x`) — `combat/rewards.go`
27. `encounter_rate_multiplier` — Mặc định `1.0` (`x`) — `handlers/combat/encounters.go`
28. `encounter_max_rate` — Mặc định `75` (`%`, đọc thành `0.75` ở Go) — `handlers/combat/encounters.go`

---

## 3. Danh mục 13 Bảng Dữ liệu Tỉ lệ PostgreSQL (`data.data_tbl_*`)

| Nhóm | Bảng | Cột tỉ lệ | Đơn vị / Quy đổi |
|---|---|---|---|
| `equip_upgrade` | `data_tbl_sublimation` | `rate` | `%` (`0..100`) |
| `equip_upgrade` | `data_tbl_equipt_template` | `succ_rate` | `%` (`0..100`) |
| `equip_upgrade` | `data_tbl_recipe_plan` | `rate` | `%` (`0..200`) |
| `equip_upgrade` | `data_tbl_deco_hole` | `rate` | `%` (`0..100`) |
| `equip_upgrade` | `data_tbl_artifact` | `rate` | `%` (`0..100`) |
| `equip_upgrade` | `data_tbl_awakening` | `rate` | `%` (`0..100`) |
| `pet_wing_heart` | `data_tbl_sublimation_pet` | `rate` | `%` (`0..100`) |
| `pet_wing_heart` | `data_tbl_mount` | `add_rate` | điểm (`0..100`) |
| `loot_drop` | `data_tbl_creature_loot` | `rate` | `/50000` (`rate / 500 = %`) |
| `loot_drop` | `data_tbl_boss_loot` | `rate` | `/50000` (`rate / 500 = %`) |
| `loot_drop` | `data_tbl_plan` | `r` | trọng số (`0..50000`) |
| `loot_drop` | `data_tbl_maze` | `rate` | trọng số (`0..1000`) |
| `server_combat` | `data_tbl_map` | `basic_battle_rate` | `/1000` (`rate / 10 = %`) |

---

## 4. Thay đổi Kiến trúc & File

- **Go Server:**
  - Tạo [`internal/infrastructure/config/store/rate_tuning.go`](../internal/infrastructure/config/store/rate_tuning.go) và [`rate_tuning_test.go`](../internal/infrastructure/config/store/rate_tuning_test.go); cập nhật [`types.go`](../internal/infrastructure/config/store/types.go) và [`store.go`](../internal/infrastructure/config/store/store.go).
  - Nối dynamic `RateProvider` / `SetConfigStore` tại: `handlers/item/{handler,star,jewel,craft}.go`, `handlers/combat/{handler,encounters}.go`, `application/monsterheart/{service,upgrade}.go`, `application/wing/{service,enhance_hole_star,fusion_enhance,evolution_dye,feather}.go`, `application/pet/{service,equip_upgrade}.go`, `application/mount/{service,progress}.go`, `application/worldboss/service.go`, `application/combat/{service,rewards,boss_loot,catch}.go`, cùng [`cmd/gameserver/rate_adapter.go`](../cmd/gameserver/rate_adapter.go) và [`cmd/gameserver/main.go`](../cmd/gameserver/main.go).
- **Database Seed:**
  - Tạo và áp dụng [`supabase/seeds/zz_game_tuning_rates_defaults.sql`](../supabase/seeds/zz_game_tuning_rates_defaults.sql) (`22` khóa mới + `3` hệ số có sẵn = `25` dòng `rates`).
- **Admin Dashboard (`dashboard/`):**
  - Cập nhật [`admin-overrides-seed.ts`](../dashboard/src/lib/server/admin-overrides-seed.ts) thêm `removeOverrideBlock`; đăng ký `gameEditorRates` trong [`endpoints.ts`](../dashboard/src/lib/api/endpoints.ts).
  - Tạo [`rate-registry.ts`](../dashboard/src/lib/server/rate-registry.ts) và [`app/api/game-editor/rates/route.ts`](../dashboard/src/app/api/game-editor/rates/route.ts) (`GET`, `PATCH` với `update_tuning`, `reset_tuning`, `update_db_row`, `batch_scale_db_table`).
  - Cập nhật [`types.ts`](../dashboard/src/app/dashboard/game-editor/_lib/types.ts) và [`page.tsx`](../dashboard/src/app/dashboard/game-editor/page.tsx) (thêm Tab `6. Tỉ lệ & Xác suất`), tạo [`rates-tab.tsx`](../dashboard/src/app/dashboard/game-editor/_tabs/rates-tab.tsx) và [`rate-db-table-panel.tsx`](../dashboard/src/app/dashboard/game-editor/_components/rate-db-table-panel.tsx).

---

## 5. Kết quả Kiểm thử & Xác minh

- **Go Checks:** `$env:GOARCH = 'amd64'; go vet ./...`, `go build -o bin/gameserver.exe ./cmd/gameserver`, và toàn bộ `go test -p 4 -count=1 ./...` **100% PASS** (`GO_ALL_PASSED`), tất cả tệp Go sửa/tạo mới đều `<= 400` dòng và `0` inline comment sau `package`.
- **Dashboard Static Checks:** `corepack pnpm typecheck` và `corepack pnpm lint` đạt `0` lỗi (`DASHBOARD_CHECKS_PASSED`).
- **Docker Rebuild & Live E2E:**
  - `mcgame-server` & `mcgame-dashboard` rebuild và `Up`; server nạp sạch `92` bảng / `179,810` bản ghi và bật `config_change` listener.
  - `GET http://localhost:3000/api/game-editor/rates`: `200 OK`, `categories=4`, `tuningItems=25`, `dbTables=13`, `boxTablesPresent=0`.
  - `GET ?table=data_tbl_box_items`: trả `HTTP 400` (từ chối đúng quy định loại trừ Tab 2).
  - `GET ?table=data_tbl_creature_loot&page=1&pageSize=5`: `200 OK`, `1,678` bản ghi kèm `_itemName`/`_creatureName`.
  - `PATCH update_tuning` (`monster_heart_base_rate=25`) → `POST /api/game-editor/reload` (`200 OK`, `92` bảng / `179,810` bản ghi) → `PATCH reset_tuning` (`20`) → `POST /api/game-editor/reload` → xác nhận `currentValue=20`, `isModified=false`, và `zz_admin_panel_overrides.sql` sạch override thử nghiệm (`E2E_ALL_PASSED`).
