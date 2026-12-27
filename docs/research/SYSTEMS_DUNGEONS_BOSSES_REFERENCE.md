# Hồ sơ Tra cứu Hệ thống, Phụ bản, Hoạt động, PvP và Boss (`BB-MCG`)

> **Commit nền (`HEAD`):** `05d3b461535be860296880226b5103d9a82b4e69` (sau `FIX_59`)  
> **Ngày cập nhật (sau review):** `2026-12-25` (đối chiếu trực tiếp code Go/DB hiện tại, sửa toàn bộ mục B1–B9 từ `REVIEW_ANIMATION_AND_SYSTEMS.md`, hoàn toàn offline)  
> **Dữ liệu chi tiết dạng bảng:**
> - [systems_instances.tsv](../../temp/cn_research/reports/systems_instances.tsv) (`11` nhóm phụ bản)
> - [systems_instance_floors.tsv](../../temp/cn_research/reports/systems_instance_floors.tsv) (`9` dải tầng)
> - [systems_activities.tsv](../../temp/cn_research/reports/systems_activities.tsv) (`103` dòng: ID `0..85`, Lezi `86`, `16` độc lập)
> - [systems_features.tsv](../../temp/cn_research/reports/systems_features.tsv) (`16` tính năng trọng điểm)
> - [systems_pvp.tsv](../../temp/cn_research/reports/systems_pvp.tsv) (`9` chế độ PvP)
> - [systems_bosses.tsv](../../temp/cn_research/reports/systems_bosses.tsv) (`916` dòng boss, tái sinh sau merge + A1)
> - [systems_rpc_map.tsv](../../temp/cn_research/reports/systems_rpc_map.tsv) (map RPC tự động cho mọi hệ thống có RPC từ `refresh_as/rpc_diff.tsv`)
> - [systems_issues.tsv](../../temp/cn_research/reports/systems_issues.tsv) (`10` vấn đề còn mở sau khi bỏ `SYS-002`, `003`, `007`, `012`, `015`)

---

## 1. Cách đọc, mức tin cậy & kết quả parse web

- **Mức tin cậy:**
  - `A`: trực tiếp từ AS3 (`490` / Lezi `532`), bundle H5 (`index.0323f.js`), XML, Postgres (read-only) hoặc mã Go.
  - `B`: web chính thức khớp duy nhất 1 ID/hệ thống.
  - `C`: chỉ có trên web, chưa gắn được ID (ví dụ `IND_10` Hộ Tống, dòng *Công Thành* trỏ bài `vo-uu-vien-chinh/837`).
  - `D`: suy luận, ghi rõ là suy luận (ví dụ ghép bảo thạch→bia đá tầng `582` từ ngũ hành quẻ).
- **Parse web (`cnr_guideparse.exe`, đã sửa selector `4399` `<div class="article__content">` và gắn nhãn `TRANG RỖNG`):**
  - **VPT VN:** `120` file đã tải = **`93` bài hợp lệ** (`vpt_boilerplate_hits=0`, ngưỡng 30% = `27`) + **`27` `TRANG RỖNG`**.
  - **4399 CN:** `40` file đã tải = **`30` bài hợp lệ** (`4399_boilerplate_hits=0`, ngưỡng 30% = `9`) + **`10` `TRANG RỖNG`** (ngắn <300 ký tự / chủ yếu ảnh).
  - Các link rỗng (`389`, `1658`, `276`, `274`, `279`, `1495`, `1652`, `1653`, `1660`) **không** được tính là nguồn; đã thay bằng `TRANG RỖNG`.
- **Tên tiếng Trung (B7, đã đính chính N4):** Chỉ giữ tên có thật trong AS3/`lezi_tables` (`试炼之地`, `迷阵`, `幻魔塔`, `十二星宫`, `遗迹探险` — `GamePredef.as:4010`, `无忧远征` — `Language.as:3904`). Các tên không tìm thấy (`无尽长廊`, `迷幻洞`, `九层妖塔`, `沉没之城`) đã đổi sang **`KHÔNG CÓ NGUỒN`**.
- **`systems_rpc_map.tsv` (`N2`):** Trạng thái `KHỚP` chỉ có nghĩa server có đăng ký tên RPC đó. Cột `args` ghi `"xem AS3/Go"` ở cả `813` dòng và `184` dòng chưa rõ chế độ H5 — **không dùng bảng này làm bằng chứng gói tin/tham số đúng**.
- **`systems_activities.tsv` (`N5`):** `25` hoạt động `CHƯA XÁC MINH` vẫn mang nhãn nguồn `Go:verified` và mức `A` do tool gắn mặc định, không chứng minh đã mở code từng dòng — **tin cột `bb_status`, không tin nhãn này**.

---

## 2. Phụ bản (`systems_instances.tsv`, `systems_instance_floors.tsv`)

| Key | Tên | Map / Tầng | Trạng thái | File Go chính | Link web hợp lệ |
|---|---|---|---|---|---|
| `classic_instances` | Phó bản thường | `500,505,510,515,517,69` | `KHỚP` | `handlers/npc/classic_instances.go` | `tham-hiem-phu-ban/185` |
| `star_instance` | Phó bản Sao (`十二星宫`) | `war_map` (12x12) | `KHỚP` | `application/starinstance/service.go` | `thap-nhi-tinh-cung/324` |
| `endless_corridor` | Hành Lang Vô Tận | 8 tầng (`79..86`, `2293..2308`) | `KHỚP` *(FIX_79)* | `application/stagerun/corridor.go`, `handlers/npc/corridor.go` | `TRANG RỖNG` (`389`) |
| `maze` | Mê Trận (`迷阵`, ID `27`) | `maze_map` | **`KHỚP`** *(sửa)* | `handlers/maze/handler.go` | `tham-hiem-me-tran/491` |
| `me_huyen_dong` | Mê Huyễn Động | `2003,2004` (`copy_flag=3`) | `KHỚP` | `application/instancerun/run.go` | `me-huyen-dong/189` |
| `tham_hiem_di_tich` | Thám Hiểm Di Tích (`遗迹探险`) | `582..588` (7 tầng) | `LỆCH` | `application/instancerun/run.go` | `TRANG RỖNG` (`1658`) |
| `trials` | Vùng Đất Thí Luyện (`试炼之地`, ID `43`) | `561,559,558,560,576` *(K6)* | `KHỚP` *(FIX_79)* | `application/instance/trials_run.go`, `handlers/instance/trials.go`, `handlers/npc/trials.go` | `KHÔNG CÓ NGUỒN` *(bỏ link `489` — B6)* |
| `nine_floor_boss` | Cửu Tầng Boss (ID `13`) | 9 tầng (`1823..1831`) | `KHỚP` *(FIX_79)* | `application/instance/nine_floor.go`, `handlers/instance/nine_floor.go` | `kiep-nan-vo-uu/259` |
| `cross_contention` | Viễn Chinh Vô Ưu (`无忧远征`, ID `34`) | cứ điểm | **`KHỚP`** *(sửa DB `0/1`)* | `application/crosspk/contention.go` | `vo-uu-vien-chinh/837` |
| `hmt` | Huyễn Ma Tháp (`幻魔塔`, ID `81`) | phòng thường/cao cấp | `KHỚP` | `handlers/instance/hmt.go` | `KHÔNG CÓ NGUỒN` *(bỏ link `194` — B6)* |
| `sunken_city` | Thành Phố Chìm Đắm (ID `85`) | `621..645` (5 ải) | `LỆCH` | `application/sunken/service.go` | `KHÔNG CÓ NGUỒN` |

---

## 3. Hoạt động (`systems_activities.tsv`)

- Tổng **`103` dòng**: `86` slot DB (`0..85`), Lezi ID `86` (`shouwangzhengba`), và `16` hệ thống độc lập (`IND_1..IND_16`).
- **Đã xác minh trực tiếp trong code Go & DB (sửa các lỗi review):**
  - **Double Exp (`IND_3`):** **`KHỚP`** — `internal/application/combat/service.go:193-213, 636` nhân đôi EXP khung `18:00-22:00 ICT` (`TestDoubleExpWindowICT` PASS).
  - **`getFLottData` (ID `27`/`33`):** **`KHỚP`** — đã chuyển về `handlers/lotto/phase6c_draws.go:18`; `handlers/maze/handler.go` không còn giữ RPC này (`TestMazeSceneEnterAndNoFLottData` PASS).
  - **Feast / Lễ Hội (`IND_5`):** **`KHỚP`** — `internal/gamedata/models/feast_lunar.go` (`FIX_28`) tính âm lịch động theo năm ICT.
  - **World Cup (ID `47`, `N1`):** **`CHƯA XÁC MINH`** *(sửa từ `THIẾU`)* — `FIX_29` đã thêm `handlers/phase6events/worldcup.go`, cả 8 RPC mà panel AS3 gọi đều đã đăng ký; chưa kiểm tra trong game.
  - **Thành tựu (`IND_11`, bỏ `SYS-007`):** **`KHỚP`** — `51/51` dòng có `is_award` = `1`/`2` đều đủ `reward_type`; `553` dòng còn lại có `is_award` rỗng/`0` là điểm thành tựu, không có quà theo thiết kế (`handlers/achievement/claim.go:35`).
  - **Activity icon DB (`SYS-012` cũ):** Trong `logs/partb_db/activity.psv`, **chỉ ID `63`** (*Lễ Kỷ Niệm 8 Năm*) có `type=3, flag=0`; các ID `16, 22, 25, 32, 34, 38, 41, 44, 55, 79` đều `enable=true, type=0, flag=1`, ID `17` là `3/1`.
  - **`handlers/activity/icon_panels.go`:** không còn `xcds`, `txkc`, `mytc`, `mczd` (đã chuyển sang `handlers/minigame/handler.go:75` và `handlers/phase6events/handler.go:96,100,108`). Trong file chỉ còn `GetConsumeNoticeData` (ID `78`) và `GetShowTimeInfo` (ID `74`) ghi log `"returning starter payload"`.
- **Cả 6 `ws_conflicts` trên H5** (`skillLearnByClient`, `mazeLeave`, `resetTalentSlot`, `upMedal`, `upTalentStone`, `us`) đều gọi `net.notify` trong `index.0323f.js`.

---

## 4. Tính năng (`systems_features.tsv`)

- **16 hệ thống** đã đồng nhất nguồn và link web (đánh dấu `TRANG RỖNG` cho `1653`, `1652`, `1495`, `1660`, `279`).
- **Lệch (`LỆCH`):**
  - **Thần Khí (`FIX_56`):** chủ động nhân vật giảm chỉ số/hút MP/trừ SP chưa đủ; đổi màu chính lệch giữa cẩm nang VPT (`4/7/10/13`) và server (`6/11/16`).
  - **Tinh Linh (`FIX_57`, đã sửa A5):** 4 model `NPC_CRE_300019..300022` **CÓ `200 OK` trên Lezi** (`300019..300021` trên VPT) — chỉ thiếu cục bộ chờ `FIX_60`; công thức chỉ số hộ vệ vẫn `KHÔNG CÓ NGUỒN`.

---

## 5. PvP (`systems_pvp.tsv`)

| Chế độ | Activity ID | Trạng thái | Ghi chú đã kiểm chứng code/DB |
|---|---|---|---|
| Đấu Pet | `77` | `KHỚP` (`FIX_42`) | Chạy trên `pet_duel.go` |
| Đấu Trường 3v3 | `22` | **`KHỚP`** | DB `enable=true, type=0, flag=1`; `FIX_28` có matchmaker |
| CrossPK 5v5 / Tổ Đội | `31, 32` | `LỆCH` | Chạy đơn server; DB cả 31 & 32 đều `enable=true, type=0, flag=1` |
| Giải Đấu PK | `76` | `KHÔNG CÓ NGUỒN` | `PKGamePanel.as` chỉ là banner tĩnh; link `274` là `TRANG RỖNG` |
| Bang Hội Chiến | `IND_8` | **`THIẾU`** *(sửa)* | `GetGuildWarRank` (`progress.go:110-121`) đã đọc `player.guild_war_ranks` (`0` dòng, hết mock `WarGuild1`); chưa có trận đấu/scheduler |
| **Công Thành** | `KHÔNG CÓ NGUỒN` | **`KHÔNG CÓ NGUỒN`** | Không có `siege`/`castle`/`城战`; chữ *"công thành"* trong VPT chỉ hành động ở **Vô Ưu Viễn Chinh (ID `34`)** |
| Ma Pháp Chi Vương | `84` | `LỆCH` | H5-only icon; xung đột ID `84` với Lezi `molitaojin` |
| Chiến Trường Tu La (Dota) | `44` | `LỆCH` | Map `78`; DB `type=0, flag=1`; `dotaPlayerVSNPC` auto-kill; link `276` là `TRANG RỖNG` |
| Huyết Chiến | `60` | **`KHỚP`** | `FIX_29` sửa `lastTime` + mail quà; DB `enable=true, type=0, flag=1` |

---

## 6. Boss (`systems_bosses.tsv`)

- Tái sinh sau khi gộp đủ `3,512` dòng `HEAD` và sửa `A1` + `A9` trong `animations_creature.tsv` (giải quyết B8).
- Số liệu DB read-only: `data_tbl_schedule_boss = 150`, `data_tbl_boss_loot = 30`, `data_tbl_map_creature` (`boss_flag>0`) = `55`, `data_tbl_npc_creature` (`boss_flag>0`) = `1,734`, `data_tbl_creature_loot = 1,679`.
- Toàn vẹn tham chiếu (`logs/partb_db/boss_ri.txt`): `79` `schedule_boss.map_id=0` (`daily_only`), `140` boss không có dòng riêng trong `data_tbl_boss_loot`, `12` dòng `map_creature` trỏ `mid=100/437/620` thiếu, `1` dòng `creature_loot` (`id=5257`) trỏ `cid=666` thiếu.

---

## 7. Danh sách lệch, thiếu, lỗi còn mở (`systems_issues.tsv` — 10 mục)

> Đã loại bỏ **5 mục sai/lỗi thời**: `SYS-002` (Double Exp đã chạy), `SYS-003` (`getFLottData` đã tách về `lotto`), `SYS-007` (`51/51` dòng `is_award` `1/2` đủ quà; `553` dòng còn lại là điểm thành tựu, không có quà theo thiết kế), `SYS-012` (chỉ ID `63` là `3/0`), `SYS-015` (`feast_lunar.go` đã tính âm lịch động).

| ID | Hệ thống | Mức | Tóm tắt hiện trạng thực tế |
|---|---|---|---|
| `SYS-001` | Activity `84/85` | `HIGH` | Xung đột nghĩa với Lezi `532` (`molitaojin`/`mcadpanel`); giữ nguyên ID BB-MCG |
| `SYS-004` | Boss DB RI | `RESOLVED` | Đã xoá 13 dòng mồ côi (`12` `map_creature` + `creature_loot` `5257`) ở `FIX_61` (`zzz_fix61_orphan_rows.sql`); còn `79` `schedule_boss.map_id=0` (`daily_only`) hợp lệ. `FIX_78` thêm test canh chừng chỉ đọc cho đủ 5 quan hệ |
| `SYS-005` | Thần Khí | `RESOLVED` | Đổi màu `4/7/10/13`, 18 kỹ năng chủ động / 54 ID & SP bền sau trận xong ở `FIX_61`/`FIX_62`. `FIX_78` hoàn tất đồng bộ `onInitViewProp` điểm thần tu, 8 vật phẩm Thần Tu + giới hạn ngày, chỉnh mốc vòng 8 miễn phí, báo số món thiếu đá `RepairAll`, và chặn hút MP/SP khi đòn trượt |
| `SYS-006` | Bang Hội Chiến | `MEDIUM` | `GetGuildWarRank` đã đọc DB thật (`0` dòng, hết mock); thiếu trận đấu/scheduler |
| `SYS-008` | Missing Models | `MEDIUM` | `6` thời trang + `EQUIP_FLY_000045` + `4` tinh linh `300019..300022` (đều `200` trên Lezi → `FIX_60`) |
| `SYS-009` | Missing Icons | `LOW` | Skill/buff/item/creature + **16 icon trang bị DB đang dùng** (`600405,600406,600408,600600,600602..600613` → `FIX_60`) |
| `SYS-010` | Tinh Linh | `LOW` | Model `300019..300022` có trên CDN; công thức chỉ số hộ vệ `KHÔNG CÓ NGUỒN` |
| `SYS-011` | Di Tích / Mê Huyễn Động | `LOW` | Thiếu rương, lính gác, điều kiện cổng `583..587`; lưu RAM |
| `SYS-014` | `icon_panels.go` | `LOW` | Chỉ còn `GetConsumeNoticeData` (`78`) và `GetShowTimeInfo` (`74`) trả `"returning starter payload"` |
| `SYS-013` | Lezi `532` new | `INFO` | Thiếu `PetArenaKing` (`86`), `TreasureTaojin`, `AABBGuess`, `GHDS`, `JuHuaSuanLog`, `changeLock` |

---

## 8. Mâu thuẫn giữa các nguồn

1. **Activity `84`/`85`:** BB-MCG dùng *Ma Pháp Chi Vương* / *Thành Phố Chìm Đắm*; Lezi `532` dùng `molitaojin` / `mcadpanel`.
2. **Đổi màu Thần Khí chính:** Cẩm nang VPT (`4316`) ghi `4/7/10/13`; server dùng `6/11/16`.

---

## 9. Phần không có nguồn (`KHÔNG CÓ NGUỒN`)

- Chế độ **Công Thành** riêng biệt (`siege`/`castle`/`城战`).
- Tên Trung của *Hành Lang Vô Tận*, *Mê Huyễn Động*, *Cửu Tầng Boss*, *Thành Phố Chìm Đắm*.
- Công thức chỉ số hộ vệ **Tinh Linh**, điều kiện mở cổng gốc `583..587`, rương/lính gác Di Tích & Mê Huyễn Động, tỉ lệ `resolveRuneExpPerItem=1`.
- Link bài web hợp lệ cho `trials` (`43`), `hmt` (`81`), và `9` trang VPT rỗng (`389, 1658, 276, 274, 279, 1495, 1652, 1653, 1660`).
