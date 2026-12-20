# FIX_37 — Cây Ước Nguyện, 8 NPC Cửa Phụ Bản, Dung Hợp Pet, Đội Hình 4 Boss, Sách Kỹ Năng Pet & Skill Siêu Cấp, Nâng Cấp Nghề Sản Xuất (Flash + H5)

## 1. Hiện tượng

1. **NPC `Cây Ước Nguyện` (ID `387`, Map `34`)**: bấm vào NPC không mở giao diện ước nguyện.
2. **8 NPC cửa phụ bản**: không vào được phụ bản từ 8 NPC bản đồ (`MHĐ 1616`, `MC 198`, `LTC 969`, `LD 1559`, `LH 992`, `Muỗi 1759/1742`, `TGS 2411`, `Thám 2513`).
3. **Dung Hợp Pet (`Luyện pet → Dung Hợp`)**: đặt 1 pet chính + 4 pet phụ cùng loại & cùng phẩm chất, giao diện hiện `100%` nhưng bấm `Hợp` luôn báo thất bại và chỉ mất `1` pet phụ.
4. **Sai đội hình 4 Boss**: `Mehdi` (`2275`), `Rada` (`2468`), `Buli` (`2567`), `Bula` (`2568`) spawn toàn 5 bản sao boss thay vì đội hình chuẩn.
5. **Sách kỹ năng Pet**: nhiều sách `type=506` báo `"Sử dụng Ma Thú Yếu Quyết Thất Bại!"` (bao gồm `Phong Thần Bạo Nộ`, `Dụng Thuật Binh Khí`, `Thánh Thú Hủy Diệt`, `Yếu Quyết Hệ BOSS`, các sách `Siêu Cấp`, `2247..2249`).
6. **Skill Siêu Cấp (`Siêu Cấp`)**: cần bắt buộc sở hữu đủ cả 3 bậc `Sơ Cấp` + `Trung Cấp` + `Cao Cấp` trước khi học `Siêu Cấp`; khi học thành công xóa cả 3 bậc cũ, còn đúng 1 skill `Siêu Cấp`, và chặn học ngược bậc thấp.
7. **Sản Xuất (`Kỹ năng sống`)**: không nâng cấp được cấp độ nghề (`Câu Cá 14`, `Trồng Trọt 15`, `Hái Thuốc 16`, `Nấu Ăn 17`, `Chế Thuốc 18`).

## 2. Nguyên nhân gốc rễ

1. **Cây Ước Nguyện (`LottoPanel`, ID `791` + `LottoBagPanel`, ID `792`)**:
   - Không phải `QxWishesPanel` (bức tường điều ước Thất Tịch). Toàn bộ 5 tab (`Thành tâm`, `Thắp nến`, `Hạc giấy`, `Sao băng`, `Kho ước nguyện`) đều có thật trên Flash (`Language.as:4441-4463`) và H5 (`index.0323f.js`).
   - `LottoPanel.as` bản Flash VN decompile hardcode `tabClick` về `selectedIndex = 0` và `__freeWish_click` sang `doWish(1, 10)`, trong khi H5 giữ đủ 4 tab và gọi `lottoByClient({type: 0, num: 1})`.
   - `handlers/npc/npc_click.go` không xử lý `npcID == 387` (chưa từng gửi `showLottoPanel`).
   - `application/lotto/draw.go` đặt `lottoTypeMin = 1`, `freeWishType = 1` nên từ chối `type = 0` và tính miễn phí nhầm tab 1; thiếu push `upp` (`gold`) và `lottoBlueMsg`.
2. **8 NPC cửa phụ bản**:
   - 7/8 NPC (`1616, 198, 969, 1559, 992, 2411, 2513`, cùng `1742` trong Map `69`) không có handler click/script trong `handlers/npc/`.
   - NPC `1759` (`Thợ Săn Muỗi`, Map `67`) chặn người đi solo (`!IsGroupLeader`) và thiếu kiểm tra cấp `120` + vé `3444`.
   - Cơ chế dịch chuyển `teleportToMap` đã dùng `onSceneEnter` chuẩn (không dùng `onChangeScene`).
3. **Dung Hợp Pet**:
   - `handlers/pet/fusion.go` (`PetJoin`) chỉ đọc `2` tham số thay vì `5` tham số `(main, sub1, sub2, sub3, sub4)` và trả `{"success", "pet"}` thay vì `{"flag", "pid", "grow"}` (làm `_arg_1.flag` luôn `undefined` → client báo thất bại).
   - `SeniorPetJoin` đọc `2` tham số thay vì mảng 1 tham số `[main, sub1, ...]`.
   - `application/pet/service.go` (`FusePets`) không validate cùng loại/phẩm chất/cấp tối đa/trang bị pet phụ, không roll `PET_JOIN_SUCCESS = [100, 80, 50, 30]`, không nâng `GrowRate` sang bậc màu kế tiếp.
4. **Đội hình 4 Boss (`data.data_tbl_npc_creature`)**:
   - `GetNpcCreaturesByNid` sắp xếp `id ASC` và đổ vào tối đa 10 ô enemy (`{0,2,1,4,3,5,7,6,9,8}`). `detectBossKills` chỉ đọc `battle.BossCtx` nên đổi formation không ảnh hưởng `boss_loot`.
   - Cả 4 boss có dữ liệu sai: `2275` (5× `2012`), `2468` (4× `2172` + 1× `2196`), `2567` (5× `2285`), `2568` (5× `2286`).
5. **Sách kỹ năng Pet**:
   - `resolvePetSkillBookSkill` bỏ qua `TBL_SKILL_POOL` (`bookTemplate.PropType == data_tbl_skill_pool.pi -> si`).
   - 6 sách `type=506` (`803, 874, 881, 2247, 2248, 2249`) thiếu dòng `data_tbl_skill_pool`.
   - `petSkillClassID()` đọc `classIds` (trả `10` cho pet thần) thay vì `classId`.
   - `petCanLearnSkillTemplate()` kiểm tra `skill.CreKind` thay vì `book.ReqClass` + `book.ProplNum`; sách `3225, 3226, 3612` thiếu `|6|` trong `req_class`.
6. **Skill Siêu Cấp**:
   - Chưa có logic kiểm tra đủ 3 bậc `Sơ/Trung/Cao Cấp`, chưa xóa/nén slot và chưa chặn học lại bậc thấp khi đã có `Siêu Cấp`.
7. **Sản Xuất**:
   - `isUpgradeableLifeSkillType()` thiếu `FishSkillType (14)` và `HerbSkillType (16)`.
   - `lifeSkillTypeForBookTemplate()` thiếu sách `2400` (`Câu Cá`) và `2408` (`Hái Thuốc`).
   - `tryUpgradeLifeSkill()` trả `map` thay vì `bool` (`SkillUseSlot.as:986` chờ `Boolean`).
   - `upgradeLifeSkill()` kiểm tra/trừ `nextTemplate.Gold` (`0`) thay vì `nextTemplate.Price` (chi phí bạc/ngân phiếu thực tế); `buildLifeSkillUPPPayload` thiếu `moneyBind`.

## 3. Giải pháp

### A. Cây Ước Nguyện (Bug 1)
- `internal/presentation/rtmp/handlers/npc/npc_click.go`: thêm xử lý `npcID == 387` gửi `showLottoPanel`.
- `internal/application/lotto/draw.go`: hỗ trợ `type = 0..3`, `freeWishType = 0` (`5` lượt miễn phí/ngày ICT), thêm `DrawWithResult`, map `drawType + 1` vào `plan.xml` `t=1..4` (fallback `drawType`).
- `internal/presentation/rtmp/handlers/lotto/handler.go`: push `updateLottoBag`, `upp` (`gold`), và `lottoBlueMsg`.

| Tab | Trạng thái Flash (`BB-MCG`) | Trạng thái H5 (`BB-MCG`) | Backend (`drawType` / pool) |
|---|---|---|---|
| `Thành tâm ước nguyện` | Có (tab mặc định, SWF cũ gọi `(1,10)`) | Có (`type=0, num=1`) | `type=0`, `5` lượt miễn phí/ngày ICT (`t=1`) |
| `Thắp nến ước nguyện` | Có UI (SWF VN khóa `tabClick`) | Có | `type=1`, `20/90/160` vàng (`t=2`) |
| `Gấp hạc giấy ước nguyện` | Có UI (SWF VN khóa `tabClick`) | Có | `type=2`, `100/450/800` vàng (`t=3`) |
| `Ước nguyện trước sao băng` | Có UI (SWF VN khóa `tabClick`) | Có | `type=3`, `200/900/1600` vàng (`t=4`) |
| `Kho ước nguyện` | Có (`LottoBagPanel`) | Có (`LottoBagPanel`) | `getLottoBag`/`getSingleItem`/`getAllItem`/`throwAllItem`/`lottoBagSort` |

### B. 8 NPC Cửa Phụ Bản (Bug 2)
- Tạo `internal/presentation/rtmp/handlers/npc/instance_doors.go`, dùng chung `enterClassicInstance` (kiểm tra cấp, trừ vé sau validation, `teleportToMap` → `onSceneEnter`).
- Sửa `quy_hut_mau_*` trong `npc_script.go` cho phép solo (chỉ bắt nhóm trưởng khi `len(group.Members) > 1`) và kiểm tra cấp `120` + vé `3444`.

| Ký hiệu | NPC | ID (Map) | Map đích | Cấp / Vé | NPC thoát |
|---|---|---|---|---|---|
| `MHĐ` | Sứ Giả Dịch Chuyển Mê Huyễn | `1616` (`33`) | `2001` | Lv 50 / `3018` | — |
| `MC` | Sứ Giả Dịch Chuyển Đại Mạc | `198` (`14`) | `500` | Lv 60 / `293` | — |
| `LTC` | Sứ Giả Dịch Chuyển Tiên Cảnh | `969` (`35`) | `505` | Lv 80 / `1973` | — |
| `LD` | Sứ Giả Dịch Chuyển Thâm Uyên | `1559` (`23`) | `517` | Lv 90 / `2845` | — |
| `LH` | Sứ Giả Dịch Chuyển Lang Huyệt | `992` (`28`) | `510` | Lv 100 / `2016` | — |
| `Muỗi` | Thợ Săn Muỗi | `1759` (`67`) | `69` | Lv 120 / `3444` | `1742` → Map `67` |
| `TGS` | Chuyển Dịch Thế Giới Số | `2411` (`88`) | `578` | Lv 60 / Miễn phí | `2412` → Map `88` |
| `Thám` | Người Khai Quật | `2513` (`42`) | `582` | Lv 60 / Miễn phí | `2486` → Map `42` |

### C. Dung Hợp Pet (Bug 3)
- Tạo `internal/application/pet/fusion.go` (`FusePetsBatch`), thêm `fusionLocks` & `fusionRollFn` vào `application/pet/service.go`.
- Cập nhật `handlers/pet/fusion.go` (`PetJoin`, `SeniorPetJoin`, `parsePetJoinArgs`, `pushPetFusionCallbacks`): nhận cả 5 arg rời và mảng 1 arg; xóa **đủ 4 pet phụ** dù thắng hay thua; khi thắng nâng `GrowRate` sang bậc màu kế tiếp + lan truyền `binded` + `onUpdatePet` + `onRefreshPetProp`; trả về `{"flag", "pid", "grow"}`.

### D. Đội Hình 4 Boss (Bug 4) — `supabase/seeds/zzz_fix37_boss_formations_and_pet_skills.sql`

| Boss (`nid`) | Trước sửa | Sau sửa (tổng số) |
|---|---|---|
| `Mehdi Urboss` (`2275`, Lv 150) | 5× `2012` (`Mehdi Urboss`) | 1× `2012` (`Mehdi Urboss`, `boss_flag=1`) + 1× `2013` (`Fernando`, `boss_flag=2`) = **2** |
| `Rada` (`2468`, Lv 160) | 4× `2172` + 1× `2196` | 1× `2196` (`Rada`, `boss_flag=1`) = **1** |
| `Buli` (`2567`, Lv 170) | 5× `2285` (`Buli`) | 1× `2285` (`Buli`, `boss_flag=1`) + 1× `2284` (`Buli-Ảo Thân Ma Ảnh`, `boss_flag=2`) + 7× `2283` (`Ma Toái`, `boss_flag=2`) = **9** |
| `Bula` (`2568`, Lv 170) | 5× `2286` (`Bula`) | 1× `2286` (`Bula`, `boss_flag=1`) + 1× `2287` (`Bulo`, `boss_flag=2`) + 3× `2288` (`Tái Sinh Ma Sứ`, `boss_flag=2`) + 5× `2289` (`Độc Huyết Ma Sứ`, `boss_flag=2`) = **10** |

### E. Sách Kỹ Năng Pet & Skill Siêu Cấp (Bug 5 & 6)
- Thêm `GetSkillPoolByPI(pi int)` vào `internal/gamedata/{cache,manager}.go`.
- Sửa `petSkillClassID()` (`internal/application/pet/skill_slots.go`) đọc `classId` trước `classIds`.
- Tạo `internal/application/pet/skill_book_tiers.go`, cập nhật `skill_books.go` và `handlers/pet/fusion.go`:
  - Resolve qua `skill_id` → `TBL_SKILL_POOL` (`prop_type`) → tên chuẩn.
  - Seed 12 dòng `data_tbl_skill_pool` cho `pi=7, 14, 21` (`2388, 2608, 2611, 3113, 3117, 3119, 3120, 3121, 3122`) và `pi=208, 209, 210` (`3915, 4749, 6635`) → đạt **`199/199` (`0` thiếu pool)**.
  - Cập nhật `req_class = '|1|2|3|4|5|6|'` cho `3225, 3226, 3612`.
  - Áp quy tắc `Siêu Cấp` chung cho cả **16 họ skill `Siêu Cấp`** trong DB (`Báo Chi Tấn Tiệp`, `Cổ Long Chi Hồn`, `Long Lân Chi Giáp`, `Ma Tâm`, `Man Lực`, `Ngạnh Xác Hóa`, `Thần Thánh Phủ Định`, `Thụ Bì Ngoại Sáo`, `Thú Tính Tỉnh Ngộ`, `Thuấn Ảnh`, `Tinh Thần Tập Trung`, `Trì Độn`, `Trí Tuệ Thiên Nhiên`, `Trực Giác Dã Thú`, `Vẻ Ngoài Yếu Ớt`, `Vỏ Ngoài Phóng Điện`): bắt buộc đủ `Sơ + Trung + Cao`, thiếu thì báo rõ bậc thiếu & giữ nguyên sách; đủ thì xóa 3 bậc cũ, thêm `Siêu Cấp`, nén slot gọn, push `onUpdatePet` cho mọi slot thay đổi + `onDelCharactorSlot` khi hết sách; chặn học lại bậc thấp khi đã có `Siêu Cấp`.

### F. Nâng Cấp Nghề Sản Xuất (Bug 7)
- `internal/application/skill/life_skill.go`: thêm `FishSkillType (14)` & `HerbSkillType (16)` vào `isUpgradeableLifeSkillType()`; trừ `nextTemplate.Price` từ `MoneyBind` trước rồi `Money` (trừ `Gold` chỉ khi `> 0`).
- `internal/presentation/rtmp/handlers/item/use_books.go`: map `2400` (`Câu Cá`) & `2408` (`Hái Thuốc`).
- `internal/presentation/rtmp/handlers/combat/life_skill.go`: trả `bool` (`true`/`false`) thay vì map.
- `internal/presentation/rtmp/utils/life_skill_state.go`: bổ sung `moneyBind` vào `onUPP`.

### G. Manifest Seed Tự Động (`FEAT_15`)
- Đã thêm `apply zzz_fix37_boss_formations_and_pet_skills.sql` vào `supabase/seeds/auto_apply_seeds.txt`.

## 4. Cách kiểm tra

- **Seed idempotent (2 lần liên tiếp với `ON_ERROR_STOP=1`)**: `DELETE 20/22 → INSERT 22 → INSERT 12 → UPDATE 3` cả 2 lần thoát `0`.
  - `missing_pool_books = 0` (`199/199` sách `type=506` có `skill_pool`).
  - `public.gateway_config` giữ nguyên (`BB MCG 1..3`, `rtmp://127.0.0.1:1935/line/0..2`).
- **Inline comments**: `git diff --unified=0 -- "*.go"` → **`0` inline comment mới**.
- **Build & Test** (`logs/build_test_fix37_20261220.log`):
  - `GOARCH=amd64 go vet ./cmd/... ./internal/... ./pkg/...` → `exit 0`.
  - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` → `exit 0`.
  - `GOARCH=amd64 go test -p 4 -count=1 ./cmd/... ./internal/... ./pkg/...` → **`142` package PASS (`0` FAIL)**, gồm `internal/deploytool` (`TestAutoApplyManifest_CoversAllZZZFixSeeds`), `pet/fix37_test.go`, `npc/instance_doors_test.go`, `lotto/draw_test.go`, `skill/life_skill_test.go`.
  - `CGO_ENABLED=1 GOARCH=amd64 go test -race -p 1 -count=1` trên `10` package đã chạm → **`0` data race (`exit 0`)**.
- **Docker**: `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` → container `Up`, nạp đủ dữ liệu sạch, không panic / duplicate RPC.
