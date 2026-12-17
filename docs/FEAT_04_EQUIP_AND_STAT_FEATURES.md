# FEAT_04 — Phase 2: Nâng Cấp Nhân Vật, Trang Bị & Hoàn Thiện STAT_FEATURE (24 RPC + Bonus + Baseline)

- **Ngày hoàn thành:** 2026-12-16
- **Phạm vi:** Phase 2 trong [Master Plan 6 Phase](plans/2026-12-16_02_FULL_FEATURES_IMPLEMENTATION_PLAN.md)
- **Tổng số RPC chuyển sang logic thật:** **24 RPC** từ `onlinecompat/skill_equip_gem.go`
- **Log kiểm thử, build & audit:** [`logs/build_test_phase2_20261216.log`](../logs/build_test_phase2_20261216.log)
- **Memory note liên quan:** [`docs/memory/equip-advanced-and-stat-bonuses.md`](memory/equip-advanced-and-stat-bonuses.md), [`docs/memory/monster-heart.md`](memory/monster-heart.md)

---

## 1. Tóm Tắt Thực Hiện

Phase 2 hoàn thiện toàn bộ logic server-side cho **24 RPC** thuộc nhóm **Trang bị nâng cao (Sublimation/Restrain/QiLing/ChongZhu), Ma Vật Tâm (Monster Heart), Trang trí (Deco Show) & Tiện ích nâng cấp**, đồng thời bật `bonus_ready=1` cho `monster_heart`, `stone_seal`, `stars`, cộng chỉ số trang bị `flag`/`flag2`, kiểm chứng luồng `mysteryCrystal` cho `soultrain`, và sửa dứt điểm 2 bộ unit test nền bị lệch sau đợt Unified Stat Formula (`internal/application/pet` và `internal/presentation/rtmp/handlers/chat`).

Tình trạng gói compat sau Phase 2:
- `internal/presentation/rtmp/handlers/onlinecompat/`: còn **339 RPC** (đã gỡ 24 RPC khỏi `skill_equip_gem.go`, chỉ giữ lại `3` RPC Ngọc Kỹ Năng cho Phase 3: `skillGemInit`, `skillGemSet`, `skillGemRemove`).
- `internal/presentation/rtmp/handlers/stub/handler.go`: giữ nguyên **17 RPC**.

---

## 2. Danh Sách 24 RPC Đã Chuyển Sang Logic Thật

### 2.1. Trang Bị Restrain / Sublime / QiLing / ChongZhu — `handlers/item` (8 RPC)

| RPC | Handler method (`handlers/item/equip_advanced.go`) | Service (`application/item`) | Ghi chú chính |
|---|---|---|---|
| `onValidateRestrain` | `OnValidateRestrain` | `GetItemByID` | Trả `bool` kiểm tra trang bị đã Thăng Hoa (`sublimeId > 0`) |
| `onValidateSublime` | `OnValidateSublime` | `GetItemByID` | Trả `bool` kiểm tra `reqLevel >= 50` và `sublimeId < 50` |
| `restrainEquip` | `RestrainEquip` | `equip_advanced.go` | Tiêu bụi `4842` (hoặc `5` Gold), cập nhật `flag.sublimeElement` (`1..6`) |
| `sublimeEquip` | `SublimeEquip` | `equip_advanced.go` | Đọc `TBL_SUBLIMATION`, tiêu bụi `4841` (hoặc `5` Gold/viên), cập nhật `flag.sublimeId`/`sublimeAdd` |
| `getQiLingProp` | `GetQiLingProp` | `equip_qiling_chongzhu.go` | Đọc `Properties["flag2"]`; **trả `nil` (`null` AMF0)** khi chưa khai linh |
| `updateQiLingProp` | `UpdateQiLingProp` | `equip_qiling_chongzhu.go` | Kiểm tra `reqLevel > 150 && kind in 1..4`, tiêu `4` đá Khí Linh (`5974`) hoặc `6` Gold/viên |
| `getChongZhuProp` | `GetChongZhuProp` | `equip_qiling_chongzhu.go` | Dùng chung `GetQiLingProp`, **trả `nil`** khi rỗng |
| `updateChongZhu` | `UpdateChongZhu` | `equip_qiling_chongzhu.go` | Giữ nguyên dòng khóa (`locks[0..2]`), tiêu `6 + 5*locked` đá Khí Linh (`5974`) |

### 2.2. Ma Vật Tâm (`Monster Heart`) — `handlers/monsterheart` (5 RPC)

| RPC | Handler method (`handlers/monsterheart/upgrade.go`) | Service (`application/monsterheart`) | Ghi chú chính |
|---|---|---|---|
| `openHoleMonsterHeart` | `OpenHoleMonsterHeart` | `upgrade.go:OpenHoleByGold` | Mở ô Ma Vật Tâm bằng Gold theo `TBL_CREATUREH_POINT.goldnum` |
| `openHoleMonsterHeartJingang` | `OpenHoleMonsterHeartJingang` | `upgrade.go:OpenHoleByDiamond` | Mở ô bằng Kim Cương (`item_id=16`, lọc `quality` & `num`) |
| `resolveMonsterHeart` | `ResolveMonsterHeart` | `upgrade.go:ResolveHeart` | Phân giải Ma Tâm trong túi thành `Character.MonsterHeart` |
| `upgradeMonsterHeartBox` | `UpgradeMonsterHeartBox` | `upgrade.go:UpgradeBox` | Nâng cấp khung `heartBoxLev[1..5]` (tối đa cấp `6`) bằng `MonsterHeart` hoặc Gold |
| `upgradeMonsterHeartItem` | `UpgradeMonsterHeartItem` | `upgrade.go:UpgradeHeartItem` | Dung hợp `2..5` Ma Tâm (`rate = batchSize*20%`, cộng `+20%` nếu dùng `MhJingshi` hoặc `800` Gold) |

*(Bổ sung `recomputeCombines` trong `internal/application/monsterheart/combine.go` chạy tự động mỗi khi `SetSlot` / `RemoveSlot` để cập nhật `hadActCombine` theo `TBL_CREATUREH_COMBINE`.)*

### 2.3. Trang Trí / Deco Show — `handlers/dress` (5 RPC)

| RPC | Handler method (`handlers/dress/deco_show.go`) | Service (`application/dress`) | Ghi chú chính |
|---|---|---|---|
| `initDecoratePanel` | `InitDecoratePanel` | `deco_hole.go` | Trả trạng thái `positions` kèm `activeFlag` chuẩn JSON `'{"r":[0,...,0],"s":{}}'` tương thích `JSON.parse()` H5 |
| `activeDecoShow` | `ActiveDecoShow` | `deco_show.go:ActiveDecoShow` | Kích hoạt ngoại trang Trang Trí bằng Gold theo `TBL_DECO_SHOW`, cập nhật `activeFlag` & broadcast scene |
| `updateActiveDecoShow` | `UpdateActiveDecoShow` | `deco_show.go:UpdateActiveDecoShow` | Dọn dẹp ngoại trang hết hạn theo map vị trí |
| `addDecoHoleLevelTenTimes` | `AddDecoHoleLevelTenTimes` | `deco_show.go:AddDecoHoleLevelTenTimes` | Nâng cấp 10 lần liên tiếp trừ `DecoSilver` |
| `changeShowLvl` | `ChangeShowLvl` | `deco_show.go:ChangeShowLvl` | Đổi cấp hiển thị `showLvl` giới hạn theo cấp lỗ khảm (`>=50 -> 3`, `>=30 -> 2`, mặc định `1`) |

### 2.4. Nhóm Tiện Ích / Thăng Cấp Khác (6 RPC)

| RPC | Package / Method | Service | Ghi chú chính |
|---|---|---|---|
| `magicWeaponAutoRepair` | `handlers/magicweapon/repair.go:MagicWeaponAutoRepair` | `magicweapon.RepairMagicWeapon` | Sửa độ bền Thần Khí tự động bằng đá `510` và đồng bộ `onChangeEquiptInst` |
| `levelUpEMedalByGold` | `handlers/activity/explorer_medal.go:LevelUpEMedalByGold` | `explorermedal.LevelUpByGold` | Nạp điểm Huy Chương bằng Gold (`type 0`: `50` Gold -> `+50`, `type 1`: `500` Gold -> `+550`); bảo toàn `charge` trong `initEMPanel` và `levelUpEMedal` |
| `addPracticeExpBatch` | `handlers/prabuff/actions.go:AddPracticeExpBatch` | `prabuff.AddPracticeExpBatch` | Quy đổi tổng tiền client gửi (`clicks = amount / 7` Gold hoặc `amount / 10` Element), giữ nguyên key `critMulit` |
| `transformExpInPanel` | `handlers/soul/handler.go:TransformExpInPanel` | `soul.TransformTempSlot` / `TransformAllTempByColor` | Phân giải Mệnh Hồn từ `TempBag` (đơn ô hoặc lọc theo ngưỡng màu `color < threshold`) sang `SoulExp` & `SoulPoints` |
| `openMWSJEmpolyePanel` | `handlers/activity/employe.go:OpenMWSJEmpolyePanel` | `statFeatureRepo` (`employe_daily`) | Trả lượt thuê trợ thủ còn lại trong ngày (`employeDayMax = 10`) qua `onOpenEmployePanel` |
| `startEmployeProcess` | `handlers/activity/employe.go:StartEmployeProcess` | `statFeatureRepo` + `BossDailyBattle` | Trừ Gold thuê trợ thủ (`level 1: 0`, `2: 10`, `3: 30` × `count`), tăng bộ đếm ngày và mở trận Boss |

---

## 3. Hoàn Thiện `STAT_FEATURE`, Trang Bị `flag`/`flag2` & `soultrain`

1. **GameData Getters (`internal/gamedata/phase2_getters.go`):** Bổ sung getter thread-safe cho `TBL_SUBLIMATION`, `TBL_CREATUREH_HEART`, `TBL_CREATUREH_COMBINE`, `TBL_CREATUREH_CONTAIN`, `TBL_CREATUREH_POINT`.
2. **Database & Seed (`supabase/seeds/data_tbl_stat_feature.sql` & `supabase-db`):** Cập nhật `bonus_ready = 1` cho `stone_seal` (ID `6`), `monster_heart` (ID `11`), và `stars` (ID `17`). *(Không tạo migration DDL mới do chỉ cập nhật cấu hình dữ liệu tĩnh và tái sử dụng bảng runtime hiện có.)*
3. **Công thức cộng chỉ số thật (`internal/application/statfeature/` & `internal/application/item/`):**
   - `monster_heart_bonus.go`: Nhân hệ số khung `TBL_CREATUREH_CONTAIN.num / 10000` cho tâm khảm và `(talent / 10000) * (contain.num / 10000)` cho tổ hợp `hadActCombine`, chia `100` với `{59, 60, 62, 63}` và chia `10000` với các chỉ số còn lại.
   - `stoneseal_bonus.go`: Nối `SetItemRepository(itemRepo)` tại `cmd/gameserver/main.go`, đọc ngọc khảm trên trang bị kết hợp `computeStoneSealAddBlock` và cộng `math.Floor((n/10000)*100)/100`.
   - `stars` (`applyStarsBonus` trong `character.go`): Đã được nối công thức và mở `bonus_ready = 1`.
   - `equip_phase2_stats.go` (`aggregateAdvancedEquipStats`): Cộng thêm thuộc tính Thăng Hoa (`flag.sublimeId` qua `TBL_SUBLIMATION`) và 3 dòng Khí Linh/Trùng Chú (`flag2`) vào `EquipmentStatBonuses`.
4. **`soultrain` (`mysteryCrystal`):** Đã kiểm toán `internal/application/soultrain/service.go` và `internal/presentation/rtmp/handlers/soultrain/train.go`: `trainSoul` trừ đúng `4700` `mysteryCrystal`, lưu `player.character_progression`, đẩy `onMinusMoneyNew(35)` và `onInitViewProp`; bổ sung unit test tại `internal/presentation/rtmp/handlers/soultrain/train_test.go`.

---

## 4. Sửa 2 Bộ Unit Test Nền & Bổ Sung 9 Bộ Test Phase 2

- **Sửa 2 bộ unit test nền từng lỗi sẵn trước Phase 2** (do dùng kỳ vọng cũ trước đợt chuẩn hóa Unified Stat Formula, **không** đổi công thức tính stats sản xuất):
  - `internal/application/pet/{book_skill_test,equipment_test,skill_delete_test}.go` (4 ca test: cập nhật kỳ vọng `MaxHP`/`finalHp` và `finalStrength`/`finalDefence`/`finalSpeed` đúng công thức hiện hành).
  - `internal/presentation/rtmp/handlers/chat/handler_test.go` (2 ca test: cập nhật `finalHp`/`finalMp`/`hpMax` tại Lv2 và Lv5 theo `Character.RecalculateStats()`).
- **9 bộ unit test mới cho Phase 2:**
  - `internal/application/statfeature/phase2_bonus_test.go`
  - `internal/application/item/equip_advanced_test.go`
  - `internal/application/monsterheart/upgrade_test.go`
  - `internal/application/dress/deco_show_test.go`
  - `internal/application/prabuff/batch_test.go`
  - `internal/application/soul/temp_transform_test.go`
  - `internal/presentation/rtmp/handlers/soultrain/train_test.go`
  - `internal/presentation/rtmp/handlers/activity/employe_emedal_test.go`
  - `internal/presentation/rtmp/handlers/magicweapon/auto_repair_test.go`

---

## 5. Tham Số Cân Bằng & Điểm Cần Lưu Ý

| Hệ thống | Giá trị mặc định / Quy tắc | Vị trí | Ghi chú |
|---|---|---|---|
| Sửa nhanh độ bền / Khí Linh | Tự mua đá Khí Linh = `6` Gold/viên; Trùng chú = `6 + 5*locked` đá | `internal/application/item/equip_qiling_chongzhu.go` | Chỉnh Pool/MaxVal theo cân bằng thực tế nếu mở level > 160 |
| Ma Vật Tâm dung hợp | Tỉ lệ `batchSize * 20%`, cộng `+20%` nếu dùng `MhJingshi` hoặc `800` Gold | `internal/application/monsterheart/upgrade.go` | Kiểm tra lại giá `800` Gold nếu server tăng/giảm tỉ lệ Gold |
| Thuê trợ thủ MWSJ | `employeDayMax = 10` lượt/ngày; Gold theo cấp `1/2/3 = 0/10/30` × `count` | `internal/presentation/rtmp/handlers/activity/employe.go` | Hiện hỗ trợ `BossDailyBattle` cho `bid > 0` |
| Phân giải Mệnh Hồn tạm | Ngưỡng màu `color < threshold`, fallback `20` exp khi thiếu template | `internal/application/soul/temp_transform.go` | Chạy `1->Trắng`, `2->Trắng+Lục`, `3->Trắng+Lục+Lam` |

---

## 6. Kết Quả Kiểm Chứng

- **`go vet ./...` (`GOARCH=amd64`):** `exit 0`.
- **`go build -o bin/gameserver.exe ./cmd/gameserver` (`GOARCH=amd64`):** `exit 0`.
- **`go test -p 4 -count=1 ./...` (`GOARCH=amd64`):** **`exit 0` — 100% package PASS** *(dùng `-p 4` vì binary `windows_386\vet.exe` mặc định của host hết bộ nhớ khi vet song song tối đa; không chạy `-race` trên Windows do không cài gcc/CGO).*
- **Audit chuẩn `CLAUDE.md` (38 file `.go` mới/sửa):** `AUDIT_FAIL=0` — toàn bộ đều ≤ 357 dòng và 0 inline comment.
- **Docker `mcgame-server`:** Build và tái tạo container `mcgame-mcgame-server` thành công, trạng thái `Up`, nạp **92 bảng / 179,810 bản ghi**, RTMP lắng nghe tại `0.0.0.0:1935` và Admin HTTP tại `0.0.0.0:8080`, sạch lỗi khởi động.
