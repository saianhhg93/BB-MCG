# FIX_36 — Sửa 8 Lỗi In-Game (Hồn Khí, Phù Văn, Mật Bảo, Rương Ma Tâm, 7 Phụ Bản + Disconnect, Hành Lang Vô Tận, Boss Map & Config Local)

**Ngày:** 2026-12-20  
**Phạm vi:** 8 lỗi in-game trên cả **Flash Client** và **H5 Client** (`FIX_36`, nối tiếp `FIX_35`).

---

## 1. Hiện tượng

1. **Lỗi 1 — Hồn Khí Vương Tộc báo `#1069`:** Khi mở bảng `Hồn Khí Vương Tộc`, Flash bật popup `ReferenceError: Error #1069: Property suitProp2 not found on com.qeedoo.ui.view.compDragable.DecoratePanel` tại `onUpdateSuitProp()`.
2. **Lỗi 2 — Cường hóa Hồn Khí & Phù Văn không tăng stat:** Nâng cấp lỗ Hồn Khí và khảm/tháo Phù Văn không làm tăng chỉ số nhân vật.
3. **Lỗi 3 — Mật Bảo (`ID 51`) không chế tạo được + kiểm tra Phù Văn:** Học công thức `5042..5107` được nhưng `makeMysTre` từ chối / thiếu phản hồi; Phù Văn Pet khi quy đổi mảnh bị nhét nhầm túi nhân vật và thiếu push `runeExp`.
4. **Lỗi 4 — Rương Ma Tâm mở ra Pet:** Mở `Bảo Rương Ma Tâm Hiếm Đỏ` (`5886`) lại rơi ra Pet `Ma Tâm【BOSS 3 Chuyển Sinh】` (`1128`).
5. **Lỗi 5 — 7 phụ bản tại NPC `Sứ Giả Quản Lý Phụ Bản` (`199`) không vào được + `#1063` disconnect:** Hoàn thành nhiệm vụ nhận vé phụ bản ở NPC `200` bắn 2 callback thiếu tham số (`onUpdateAchieve` cần 3, `onUpdateSafeBattleMid` cần 1) gây `#1063` & rớt kết nối trên Flash; click NPC `199` không có menu vào phụ bản.
6. **Lỗi 6 — Hành Lang Vô Tận (`HLVT`) báo `"Tính năng đang phát triển"`:** Đứng trước NPC `Hành Lang Vô Tận - Bảo Vệ Đầu Tiên` (`2301`) và bấm khiêu chiến hiện `"Tính năng đang phát triển"`.
7. **Lỗi 7 — Không đánh được Boss Map (cả Đất & Không Trung):** Bấm vào boss map (`706` *Thất Sắc Kê*, `1638` *Gấu Siêu Mập*, ...) trong tab `BOSS` không vào trận combat.
8. **Lỗi 8 — Server local kẹt `loading...`, NPC bóng đen, không di chuyển được sau move map:** Tại `Thiên Khung Tộc` (`32`, tọa độ `500,900` = `50,90`), Flash tải từ `localhost:8888` nhưng `config.xml` trong `mcgame-rtmp-edge` vẫn giữ `127.0.0.1` do container chưa được recreate sau khi đổi `docker/.env`.

---

## 2. Nguyên nhân gốc rễ

1. **Lỗi 1 (`deco_suit.go`):** `DecoratePanel.as` chỉ có 2 label `suitProp0` và `suitProp1`, trong khi `accumulateSuitProps()` trả về 4 phần tử (gồm cả `t=5` bị client bỏ qua), làm vòng lặp truy cập `this["suitProp2"]` (`#1069`).
2. **Lỗi 2 (`mys_rune_bonus.go` + live push):**
   - `applyDecoRuneBonus` **bỏ sót** bonus cấp lỗ từ `TBL_DECO_HOLE` (`hole.hid`).
   - Đọc nhầm `activeFlag.r` (luôn toàn `0`) thay vì `hole["r1"]..hole["r16"]` nơi `SetRuneSlot` lưu.
   - Lọc nhầm `tpl.Type != 1` (nhóm thuộc tính) thay vì `tpl.Kind != 1` (Phù Văn nhân vật; `Kind == 2` là Phù Văn Pet).
   - Thiếu push `SendExpAndLevelUpCallbacksWithEquipment` + `onInitViewProp` ở `handlers/dress` và `handlers/rune`.
3. **Lỗi 3 (`make.go`, `make_actions.go`, `rune_upgrade.go`, `rune_socket.go`):**
   - Kiểm tra nguyên liệu `it.ColorCode != in.quality` quá cứng (không fallback `Properties["color"]`/`Properties["colorCode"]` và `-1` ↔ `0`).
   - Push sai tên/kiểu `updateMysTreMakeTimes` (`float64`) thay vì `updateLimitMakeTimes` (`{n, t}`), im lặng khi lỗi.
   - `ExchangeRune` đưa mọi phù văn vào `BagTypeCha` thay vì phân luồng `Kind == 2` → `BagTypePet`.
   - `RuneUpLvl`/`RuneResolve` thiếu push `onAddMoney("runeExp")`; `RuneSet`/`RuneRemove` thiếu push stat refresh.
4. **Lỗi 4 (`pet_gift_catalog.go`, `effect_gift_box.go`, `data_tbl_item_award`):**
   - `isNonPetBoxTemplate` thiếu từ khóa `"ma tâm"` / `"ma vật tâm"`, khiến `giftBoxEffectHandler` khớp nhầm quái `1128` (`Ma Tâm【BOSS 3 Chuyển Sinh】`).
   - `data_tbl_item_award` của 13 rương Ma Tâm (`5842..5850, 5885, 5886, 5889, 5890`) trỏ nhầm sách skill `2243`, `1129`, hoặc tiền tệ.
5. **Lỗi 5 (`quest/lifecycle.go`, `npc/classic_instances.go`):**
   - `lifecycle.go:352-353` gọi `SendCallback("onUpdateAchieve")` và `SendCallback("onUpdateSafeBattleMid")` với **0 tham số**.
   - `npc_click.go` chưa có nhánh xử lý NPC `199` (*Sứ Giả Quản Lý Phụ Bản*) cho 7 phụ bản cổ điển (*Mê Huyễn Động*, *Ảo Ma Tháp*, *Kho Báu Đại Mạc*, *Lục Tiên Cảnh*, *Liệt Diễm Thâm Uyên*, *Trở Về Lang Huyệt*, *Quỷ Hút Máu*).
6. **Lỗi 6 (`npc_script.go`, `npc/classic_instances.go`, `data_tbl_npc_creature`):**
   - `hlvt_kick_out_*`, `hlvt_continue_*`, `hlvt_explore_more_*` bị stub `"Tính năng đang phát triển"`.
   - `data.data_tbl_npc_creature` thiếu toàn bộ dữ liệu cho NPC `2301..2308`.
7. **Lỗi 7 (`npc/classic_instances.go`, `combat/service.go`):**
   - 58 Boss Map (35 Đất + 23 Không Trung) có `type=10, sub_type="all"` → Flash gọi `clickNpc`, nhưng `tryHandleQuestBattleNPCClick` chỉ xử lý khi có quest active nên rơi vào `npcFuncInit`.
   - `dispatchScheduleBossKills` kiểm tra `battle.ChannelID > 0`, bỏ qua kênh `BB MCG 1` (`channel_id = 0`).
8. **Lỗi 8 (`docker/docker-compose.yml` → `mcgame-rtmp-edge`):**
   - `docker/.env` đã đặt `SERVER_PUBLIC_HOST=localhost` nhưng `mcgame-rtmp-edge` chưa recreate nên `config.xml` vẫn chứa `http://127.0.0.1:8888/s/` → lệch origin với `MCGameLauncher.exe` (`localhost:8888`).

---

## 3. Giải pháp

### Code & Wiring
- **Lỗi 1:** [deco_suit.go](file:///d:/MCG/internal/application/dress/deco_suit.go) — lọc bỏ `t == 5` và giới hạn tối đa 2 mục `suitProp` (`suitProp0`, `suitProp1`).
- **Lỗi 2:** [mys_rune_bonus.go](file:///d:/MCG/internal/application/statfeature/mys_rune_bonus.go), [pet_bonus_aggregate.go](file:///d:/MCG/internal/application/statfeature/pet_bonus_aggregate.go), [deco_hole.go](file:///d:/MCG/internal/presentation/rtmp/handlers/dress/deco_hole.go), [deco_show.go](file:///d:/MCG/internal/presentation/rtmp/handlers/dress/deco_show.go) — cộng `TBL_DECO_HOLE`, đọc `r1..r16` (fallback `activeFlag.r`), lọc `Kind == 1` cho nhân vật / `Kind == 2` cho Pet, đẩy `onUPP` + `onInitViewProp` ngay sau thao tác.
- **Lỗi 3:** [make.go](file:///d:/MCG/internal/application/mysterytreasure/make.go), [make_actions.go](file:///d:/MCG/internal/presentation/rtmp/handlers/mysterytreasure/make_actions.go), [rune_upgrade.go](file:///d:/MCG/internal/application/rune/rune_upgrade.go), [handler.go](file:///d:/MCG/internal/presentation/rtmp/handlers/rune/handler.go), [rune_socket.go](file:///d:/MCG/internal/presentation/rtmp/handlers/rune/rune_socket.go), [main.go](file:///d:/MCG/cmd/gameserver/main.go) — thêm `itemMatchesQuality`, push `updateLimitMakeTimes` `{n, t}` + thông báo tiếng Việt khi từ chối, phân luồng `Kind == 2` → `BagTypePet`, push `onAddMoney("runeExp")` và live stat refresh.
- **Lỗi 4:** [pet_gift_catalog.go](file:///d:/MCG/internal/application/item/pet_gift_catalog.go), [effect_gift_box.go](file:///d:/MCG/internal/application/item/effect_gift_box.go), [monster_heart_boxes.go](file:///d:/MCG/internal/application/item/monster_heart_boxes.go) — chặn `"ma tâm"`/`"ma vật tâm"` trong `isNonPetBoxTemplate`, map chính xác 13 rương `5842..5850, 5885, 5886, 5889, 5890` sang `TableType=29`.
- **Lỗi 5, 6, 7:** [lifecycle.go](file:///d:/MCG/internal/presentation/rtmp/handlers/quest/lifecycle.go) (gỡ 2 callback 0-arg), [classic_instances.go](file:///d:/MCG/internal/presentation/rtmp/handlers/npc/classic_instances.go) (menu 7 phụ bản NPC `199`, chiến đấu HLVT `2301..2308`, sang tầng `2293..2300`, đánh Boss Map `type=10`), [npc_click.go](file:///d:/MCG/internal/presentation/rtmp/handlers/npc/npc_click.go), [npc_script.go](file:///d:/MCG/internal/presentation/rtmp/handlers/npc/npc_script.go), [handler.go](file:///d:/MCG/internal/presentation/rtmp/handlers/npc/handler.go), [service.go](file:///d:/MCG/internal/application/combat/service.go) (`ChannelID >= 0`), [main.go](file:///d:/MCG/cmd/gameserver/main.go) (`SetScheduleBossService(sbService)`).
- **Lỗi 8:** `docker compose -f docker/docker-compose.yml up -d --force-recreate rtmp-edge` để render lại `config.xml` sang `localhost`.

### Danh sách 13 Rương Ma Tâm đã sửa (`type = 29`, `0` pet)
`5842` (14), `5843` (7), `5844` (3), `5845` (14), `5846` (7), `5847` (3), `5848` (14), `5849` (7), `5850` (3), `5885` (16), `5886` (8: `5818, 5819, 5820, 5829, 5830, 5837, 5840, 5841`), `5889` (16), `5890` (8).

### Danh sách 7 Phụ Bản cổ điển (NPC `199` & `200`)
| Phụ bản | Cấp | Vé | Map đích |
|---|---:|---|---:|
| Mê Huyễn Động | 50 | Hoa Mê Ảo (`3018`) | `2001` |
| Ảo Ma Tháp | 60 | Lệnh Bài Thông Tháp (`2246`) | `515` |
| Kho Báu Đại Mạc | 60 | Nghi Thức Thạch Bản (`293`) | `500` |
| Lục Tiên Cảnh | 80 | Chìa Khóa Tiên Cảnh (`1973`) | `505` |
| Liệt Diễm Thâm Uyên | 90 | Truyền Thuyết Thâm Uyên (`2845`) | `517` |
| Trở Về Lang Huyệt | 100 | Răng Sói Bạch Kim (`2016`) | `510` |
| Quỷ Hút Máu | 120 | Thư Cầu Cứu Kỳ Quái (`3444`) | `69` |

### NPC Hành Lang Vô Tận đã gỡ stub & seed `data_tbl_npc_creature`
`2301` (*Bảo Vệ Đầu Tiên*), `2302` (*Sứ Giả Liệt Diễm*), `2303` (*Dũng Sĩ Cực Băng*), `2304` (*Lôi Nộ Chiến Sĩ*), `2305` (*Phong Tế Tự*), `2306` (*Thủ Lĩnh Bộ Lạc*), `2307` (*Tâm Ma*), `2308` (*Luân Hồi*) — mỗi NPC 4 quái/boss (Lv 80→150, `32` dòng).

### Seed cần áp lên server online sau khi pull code
- `supabase/seeds/zzz_fix36_monster_heart_boxes_and_corridor.sql` (idempotent, chạy với `ON_ERROR_STOP=1`; không chạm `public.gateway_config`).
- Đồng thời đảm bảo các seed trước đó (`zzz_fix32_*`, `zzz_fix33_*`, `zzz_fix35_*`) đã được áp trên server online.

---

## 4. Cách kiểm tra

- **Unit test mới:**
  - `internal/application/dress/deco_suit_fix36_test.go`
  - `internal/application/statfeature/deco_rune_fix36_test.go`
  - `internal/application/item/monster_heart_box_fix36_test.go`
  - `internal/application/mysterytreasure/make_fix36_test.go`
  - `internal/presentation/rtmp/handlers/npc/classic_instances_fix36_test.go`
- **Quality Gate (`logs/build_test_fix36_20261220.log`):**
  - Inline comment check: `0 inline comments found`.
  - `GOARCH=amd64 go vet ./cmd/... ./internal/... ./pkg/...` → `VET_EXIT=0`.
  - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → `BUILD_EXIT=0`.
  - `GOARCH=amd64 go test -p 4 -count=1 ./cmd/... ./internal/... ./pkg/...` → `TEST_EXIT=0`.
  - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `11` package đã chạm → `RACE_EXIT=0` (`0` data race).
- **Database & Docker Live Verify:**
  - `supabase/seeds/zzz_fix36_monster_heart_boxes_and_corridor.sql` chạy 2 lần liên tiếp `ON_ERROR_STOP=1` → idempotent (`120` dòng Ma Tâm `type=29`, `0` pet, `32` dòng HLVT `2301..2308`).
  - `public.gateway_config` giữ nguyên `BB MCG 1..3`.
  - `mcgame-rtmp-edge` recreate → `config.xml` hiển thị `http://localhost:8888/s/` và `localhost:1935/master/test/`.
  - `mcgame-server` rebuild & `Up`.
