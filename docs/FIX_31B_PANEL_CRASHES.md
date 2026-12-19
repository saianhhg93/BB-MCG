# FIX_31B — Sửa triệt để 9 Panel Crash (`#1009 / #1010 / #1034 / #1069`)

- **Ngày:** 2026-12-19
- **Phạm vi:** 9 panel sự kiện/PvP bị crash trên Flash Client (`HappyFrontLine`, `JuHuaSuan`, `MonthWelfare`, `Dota`, `Groupon`, `DoubleEleven`, `LuckDraw`, `Lottery`, `CrossTeamFight`). Tất cả payload đều được đối chiếu trực tiếp với `docs/client/*.as` và `frontend/h5/assets/main/index.0323f.js`.
- **Đánh giá `PRODUCTION_DESIGN.md`:** Đã rà soát — chỉ chuẩn hóa cấu trúc payload JSON/AMF0 trả về; không thêm ticker/goroutine/bảng DB/index mới, không cần điều chỉnh.

---

## 1. Hiện tượng & Nguyên nhân gốc rễ

| # | Hoạt động (ID) | Lỗi Flash | Nguyên nhân gốc rễ |
|---|---|---|---|
| 1 | Bingo (`62`) — `HappyFrontLinePanel/onInitHappyFrontLineData()` | `#1069: Property left85 / left59 not found` | `happyFrontLineUnlitPools()` gán giá trị **số bingo** (`0..99`) thay vì **vị trí ô `pos` (`1..25`)** vào `hadNotJiShuGrid` / `hadNotOuShuGrid`. |
| 2 | Mua sắm thuận tiện (`52`) — `JuHuaSuanPanel/onInitJuHuaSuanData()` | `#1009: null object reference` | `InitJuHuaSuanData()` trả `{day, buyNum, items}` thiếu `jhsConf` (`end`, `close`, `iInfo`), `jhsData` (`item1`), và `isRR`. |
| 3 | Lợi tức mua sắm (`56`) — `MonthWelfarePanel/getShowZK()` | `#1010: A term is undefined` | `InitMonthWelfarePanelData()` trả phẳng `{buy, day, bag, totalCost, zk}` thiếu wrapper `{data, conf, zpitem}`; handler còn đẩy thừa `onGetMonthlyWelfare` (thuộc panel khác). |
| 4 | Chiến trường Tu La (`44`) — `DotaPanel/onDataGetPanelData` | `#1069: Property now not found on Number` | `buildDotaTowerState()` trả số `1000000` thay vì object `{now, max}` cho `A10..B31`; `rank` trả slice thay vì map. |
| 5 | Hoàn trả mua sắm (`45`) — `GrouponPanel/updateGrouponStat` | `#1009: null object reference` | Handler đẩy nhầm `updateGrouponConf` & `updateGrouponStat` (vốn là live delta `{fromOCid, fromInfo, ...}`) khi init; thiếu `cf`, `ocid`, `conf.{state, version, descript, itemConf}`, `stat.{champ, [ocid].sendStat}`. |
| 6 | Thưởng may mắn (`33`) — `DoubleElevenPanel/superLuckDrawShow()` | `#1069: Property p not found on Number` | `GetFLottData()` nhét raw plan ID (`int64`) vào `hAwardLott` thay vì mảng boast objects (`{p, type: 3, ...}` hoặc `[]`). |
| 7 | Rút thăm trúng thưởng (`23`) — `LuckDrawPanel/onGetLuckDrawData()` | `#1009: null object reference` | Handler `getLuckDrawData` trả `GetBag` (`[]`) thay vì object `{chanceCount, allNum, luckDrawAward: [[], 10 IDs], highestAwardArrLuckDraw: []}`. |
| 8 | Vòng quay may mắn (`21`) — `LotteryPanel/onGetLotteryData()` | `#1009: null object reference` | Handler `getLotteryData` trả `GetBag` (`[]`) thay vì object `{chanceCount, lotteryAward: [12 normal, 12 vip], highestAwardArrLotteryNormal: [], highestAwardArrLotteryVip: []}`. |
| 9 | Tranh bá (`32`) — `CrossTeamFightPanel/onGetData()` | `#1034: cannot convert Object to Array` | `GetTeamPanelData()` trả `awardMap` là map thay vì Array 4 map ID `[1,3,4,9]`; `group` là map thay vì string `"A"`; `betAwardsItems` phẳng thay vì cặp `[threshold, itemId]`; `awards` thiếu dạng `{itemIdStr: count}`. |

---

## 2. Giải pháp

1. `internal/application/phase6events/happy_frontline.go`: Gán `odds[k] = pos` / `evens[k] = pos` (`1..25`).
2. `internal/application/phase6events/panel_inits.go`:
   - `InitJuHuaSuanData`: Trả đủ `isRR`, `jhsConf` (`end`, `close`, `iInfo` gồm `jhsItemCatalog` + quà mua toàn bộ `5262`), `jhsData.item1`.
   - `InitMonthWelfarePanelData`: Trả `{data (có zk.{XY,JP,CZ}, HadItemArr), conf (start, end, integralonce, iInfo), zpitem["1".."10"]}`.
   - `GetGrouponInfo`: Bổ sung `state`, `version`, `descript`, `itemConf` (giữ `items`/`counts` cho tương thích ngược test `FIX_29`) và `stat.{champ, [ocid].{sendStat, sendTrack, getTrack}}`.
3. `internal/presentation/rtmp/handlers/phase6events/panel_inits.go`:
   - Gỡ `SendCallback("onGetMonthlyWelfare", ...)` trong `InitMonthWelfarePanelData`.
   - Gỡ `SendCallback("updateGrouponConf", ...)` và `SendCallback("updateGrouponStat", ...)` trong `GetGrouponInfo`, trả `{cf: 1, ocid, conf, stat}`.
4. `internal/application/instance/hmt_dota_dxd.go`: Đổi `buildDotaTowerState()` sang `{"now": 1000000, "max": 1000000}` và `rank` sang `map[string]interface{}{}`.
5. `internal/application/lotto/phase6c_draws.go` & `internal/presentation/rtmp/handlers/lotto/phase6c_draws.go`:
   - Thêm helper `planIDList`, `GetLotteryData` (12 normal + 12 vip), `GetLuckDrawData` (`luckDrawAward[1]` 10 phần tử).
   - Đặt `hAwardLott: []any{}` trong `GetFLottData`.
   - Nối handler `getLotteryData` và `getLuckDrawData` sang 2 hàm mới thay vì `GetBag`.
6. `internal/application/crosspk/team_bet.go`: Đổi `awardMap` → `[]interface{}{1, 3, 4, 9}`, `group` → `"A"` (lưu map cũ dưới `groupVotes`), `betAwardsItems` → `[[1000,3980],[5000,3981],[10000,3982]]`, `awards` → slice 8 map `{itemIdStr: 1}`.

---

## 3. Cách kiểm tra

- **Unit & Regression Tests mới (5 file):**
  - `internal/application/phase6events/fix31b_test.go`
  - `internal/presentation/rtmp/handlers/phase6events/fix31b_test.go`
  - `internal/application/instance/fix31b_test.go`
  - `internal/application/lotto/fix31b_test.go`
  - `internal/application/crosspk/fix31b_test.go`
- **Log build & test:** `logs/build_test_fix31b_20261219.log`.
- **Docker rebuild:** `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`.
