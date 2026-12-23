# Báo Cáo Kỹ Thuật - FIX_40 (2026-12-23)

## Tóm Tắt

Bản vá `FIX_40` được thực hiện để sửa chữa 4 lỗi chính trong hệ thống game Flash và H5, bao gồm: Nâng cấp kỹ năng nhân vật, cân bằng HP/Def/Atk quái/boss, xử lý trường hợp pet chết với HP=0, và hồi sinh bằng Hình Nhân. Toàn bộ 4 lỗi xuất phát từ logic server Go, không cần thay đổi schema hay seed database.

## Phạm vi Thay Đổi

- **Không thay đổi schema database**
- Toàn bộ 4 lỗi xuất phát từ logic server Go

---

## Lỗi 1: Nâng cấp kỹ năng nhân vật báo `[Connection] invalid arguments`

### Nguyên nhân

H5 `SkillManager.ask` gọi `net.notify('skillLearnByClient', [nextSkillId, position ?? ''])`, truyền `args[1]` là chuỗi rỗng `""`. Hàm `parseSkillLearnPosition` trong `battle.go` chỉ nhận `float64`/`int`/`nil` nên trả `ErrInvalidArgs`. Ngoài ra `skillTemplateAllowsClass` chưa lọc ký tự `@`, `validateClassRankRequirement` chưa kiểm tra `RebirthLvl > 0`, và `chargeNormalSkillCost` chưa hỗ trợ trừ cộng gộp `MoneyBind + Money` / `GoldBind + Gold`.

### Đã sửa

- `internal/presentation/rtmp/handlers/combat/battle.go`: Thêm `parseFlexibleSkillInt` và mở rộng `parseSkillLearnPosition` chấp nhận `string`, `bool`, `int64`, `nil`
- `internal/application/skill/service.go`: Chuẩn hóa `req_class` bỏ `@`, bổ sung kiểm tra `RebirthLvl > 0`, trừ/hoàn trả chính xác `MoneyBind+Money` & `GoldBind+Gold`
- `internal/infrastructure/rtmp/ws_notify_rpcs.go`: Thêm `"skillLearnByClient"` vào `wsNotifyOnlyRPCList` cho H5 WS
- Giữ đầy đủ callback khi nâng skill

---

## Lỗi 2: Cân bằng HP/MP/Def/Atk Quái & Boss và công thức sát thương

### Nguyên nhân

1. `CreatureHPLevelMultiplier = level^3 / 1000` nhân cho cả `MaxHP` lẫn `MaxMP`, làm boss như Bula Lv170 vọt lên ~30.29 tỷ HP
2. `skill_adapter.go` lấy nhầm `ExpSkill` làm `BaseDamage`
3. Công thức giảm thủ `c / (c + effectiveDef)` với `c = 300 + level * 5` làm thủ quái/boss triệt tiêu 82%-99.5% sát thương
4. `turn_executor.go` gọi `applySkillLevelScaling` ngay cả với skill đã tách dòng theo từng cấp ID

### Đã sửa

- `internal/domain/stats/profile.go` & `internal/application/combat/npc_stats.go`:
  - `CreatureHPLevelMultiplier(lv)`: floor `1.0` ở `lv <= 10`; `1 + (lv-10)*0.20 + (lv-10)^2/450` ở `lv > 10`
  - `CreatureMPLevelMultiplier(lv)`: floor `1.0` ở `lv <= 10`; `1 + (lv-10)/40` ở `lv > 10`
  - `ScaleCreatureCombatStat`: diminishing scale giúp boss có `att_*` cao không bị phồng thủ
  - `ApplyCreatureLifeMultiplier`: chuẩn hóa mốc cơ sở `life = 3500`, chặn trần `5.5×`
  - `normalizeCreatureResiDefy`: chặn trần `30%`

- `internal/application/combat/skill_adapter.go`, `internal/domain/combat/{battle,damage,turn_executor}.go`: Bỏ dùng `ExpSkill`/`DexSkill` làm công thức damage, đổi mẫu số giảm thủ sang `defScale = max(300 + level*5, attack*0.75)`

### Bảng so sánh Trước → Sau

| Nhóm | Mục tiêu (ID / Lv) | HP Trước → Sau | MP Trước → Sau | Def Trước → Sau | Atk Trước → Sau | Dame BSDH Lv1 Trước → Sau | Dame BSDH Lv10 Sau |
|---|---|---|---|---|---|---|---|
| Quái map thường | Kẻ Lang Thang (`1`, Lv10) | `33` → `96` | `87` → `87` | `16` → `16` | `11` → `11` | `699,428` → `168,917` | `262,471` |
| Quái map thường | Gấu Bùn (`65`, Lv50) | `12,643` → `3,628` | `12,125` → `194` | `480` → `456` | `535` → `506` | `618,215` → `168,764` | `262,233` |
| Quái map thường | Thiên Diện Quái (`75`, Lv100) | `350,700` → `37,074` | `559,000` → `1,816` | `3,960` → `3,215` | `2,350` → `2,063` | `330,448` → `167,812` | `260,754` |
| Quái map thường | Nhện Độc Đỏ (`1119`, Lv150) | `1,263,937` → `77,634` | `2,055,375` → `2,740` | `6,615` → `5,212` | `5,655` → `4,594` | `243,849` → `167,130` | `259,694` |
| Quái map thường | Thiên Không Nấm (`2149`, Lv158) | `19,039,194` → `232,848` | `3,467,050` → `4,131` | `10,317` → `7,386` | `5,008` → `4,190` | `178,591` → `166,393` | `258,549` |
| Boss Map (`schedule_boss`) | Solomon (`806`, Lv140) | `39,232,340` → `2,637,094` | `251,932,128` → `390,201` | `208,404` → `32,600` | `196,560` → `31,657` | `11,658` → `158,300` | `245,975` |
| Boss Map & Sổ Tay | Mehdi Em (`1194`/`2012`, Lv150) | `48,254,062` → `2,963,894` | `309,865,500` → `413,154` | `223,290` → `33,963` | `210,600` → `33,012` | `10,892` → `155,582` | `241,751` |
| Boss Sổ Tay (`bossDaily`) | Rada (`2196`, Lv160) | `334,643,200` → `5,464,142` | `376,061,952` → `436,107` | `238,176` → `35,326` | `224,640` → `34,368` | `10,222` → `150,536` | `233,910` |
| Boss Mythic (`Bula`) | Bula (`2286`, Lv170) | `30,288,645,000` → `50,685,193` | `1,028,870,634` → `1,047,090` | `737,545` → `66,582` | `529,550` → `54,047` | `3,334` → `137,313` | `213,363` |
| Boss Phụ Bản | Thủ Vệ Mật Thất (`182`, Lv150) | `315,731,250` → `9,562,542` | `364,635,000` → `486,180` | `564,300` → `57,814` | `396,000` → `46,270` | `4,351` → `150,959` | `234,567` |
| Boss Nhiệm Vụ | Solomon NV Tông Sư (`806`, Lv70) | `4,904,042` → `857,850` | `31,491,516` → `229,530` | `104,202` → `23,062` | `98,280` → `22,171` | `22,935` → `161,267` | `250,585` |

---

## Lỗi 3: Pet chết trong battle bị giữ `HP = 0` không uống được thuốc

### Nguyên nhân

`persistBattlePetVitals` lưu `CurrentHP = 0` khi pet chết; `sendBattlePetProgressCallbacks` không gửi `onUpdatePet(..., "currentHp", ...)` sau trận; `potionEffectHandler` và `handlers/item/use.go` chỉ hồi máu nhân vật, bỏ qua `TargetType == 2` (pet).

### Đã sửa

- `rewards.go`: Sàn hậu chiến `hp < 1 → hp = 1`
- `pet_progress_callbacks.go`: Gửi thêm `onUpdatePet` `"currentHp"` & `"currentMp"` sau trận
- `application/pet/service.go`: Tự phục hồi an toàn `CurrentHP < 1 → 1` trong `enrichPetPreservingVitals`
- `application/item/effect_potion.go`, `application/item/service.go`, `handlers/item/{use,recover}.go`: Hỗ trợ dùng bình HP/MP cho pet

---

## Lỗi 4: Hồi sinh bằng Hình Nhân / tự mua Hình Nhân bằng Vàng bị lặp popup

### Nguyên nhân

Cả Flash và H5 đều gọi `reliveUseItem()` với **0 tham số**. Handler cũ không tìm Hình Nhân (`721`/`1479`) trong túi, không tự trừ `18` Vàng, chỉ dùng base `char.MaxHP`, không đồng bộ ngược lại `playerParticipant`, và `ToSafe` không gửi `onCharTeleport` về chính client.

### Đã sửa

- Tách logic hồi sinh sang `internal/presentation/rtmp/handlers/combat/relive.go`:
  - (a) Có Hình Nhân → tiêu hao 1 cái, hồi đầy effective MaxHP/MaxMP
  - (b) Không có Hình Nhân & đủ Vàng → trừ `18` Vàng, hồi đầy effective MaxHP/MaxMP
  - (c) Không đủ Vàng → báo lỗi tiếng Việt, tự hồi sinh an toàn về điểm an toàn (`HP = max(1, effMaxHP/2)`)
- `handlers/combat/battle.go`: `EndBattle` không ghi đè `char.CurrentHP` về `0` nếu đã hồi sinh
- `handlers/scene/movement.go`: `ToSafe` gửi `onCharTeleport` cho cả `ctx.Connection`

---

## Kết Quả Quality Gate

| Kiểm tra | Kết quả |
|---|---|
| Inline comment audit | **0 inline comment** |
| `go vet` | **EXIT 0** |
| `go build` | **EXIT 0** |
| `go test` | **142/142 package PASS** (4 bộ test mới) |
| Race condition test | **10/10 PASS, 0 data race** |
| Docker rebuild | **mcgame-server Up**, ổn định |

---

## Tệp Tin Liên Quan

- `logs/build_test_fix40_20261223.log`
- Docker compose: `docker/docker-compose.yml`