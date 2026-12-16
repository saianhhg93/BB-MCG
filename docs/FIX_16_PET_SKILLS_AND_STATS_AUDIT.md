# FIX_16 — Kiểm Toán & Đồng Bộ Toàn Bộ Skill Pet, Chỉ Số Pet & Xóa Spam Preload

**Ngày thực hiện:** 2026-12-16  
**Phạm vi:** XML `mcgame.beyonderluu.com`, PostgreSQL (`data.*` & `player.character_pets`), `internal/gamedata`, `internal/application/pet`, `internal/application/combat`, `internal/infrastructure/rtmp`

---

## 1. Hiện tượng / Vấn đề
1. **Pet nhận thiếu / sai bộ kỹ năng đặc trưng khi mở túi hoặc tạo mới:**
   - Ví dụ: *Lôi Lân Ảnh* (`2292`) chỉ có `7047, 7050` (thiếu `7038` *Lôi Đình Thần Phạt*); *Bạch Hổ Cuồng Nộ* (`2290`) thiếu `7017` (*Thú Vương Đột Kích*); *Kim Lan Tinh Trạch* (`2331`) thiếu `7059` (*Thông Hiểu Vạn Vật*) và dữ liệu `creature_skill` local cũ bị lệch khỏi bản online.
2. **Chỉ số Pet khi vào trận không khớp với `PetManagerPanel` & kỹ năng tấn công pet gây ~1 sát thương:**
   - `combat.Service.getBattlePet` đọc trực tiếp từ `petRepo.FindByCharacterID` nên bỏ qua bước `petService.enrichPet` (trang bị pet, thiên phú, hồn pet, khế ước, hộ vệ, thăng hoa, bảo thạch, bonus kỹ năng bị động và `RecalculateStats()`).
   - 1,360 kỹ năng tấn công trong `data_tbl_skill` (bao gồm `7017`, `7038`, `6712`, `6984`...) có `exp_skill = 1` và `dex_skill = -1`, khiến `GamedataSkillAdapter` đặt `BaseDamage = 1, Multiplier = 0` → `damage.go` tính `Attack * 0 + 1`.
3. **Spam kênh chat Thế giới khi preload pet mới (`tid > 2330`):**
   - `PreloadCreatureTemplates` gửi `onSay` trên `channelId = 1` (`MSG_CHANNEL_WORLD`) kèm chuỗi `"Đồng bộ dữ liệu pet ...!"`, gây spam khung chat Thế giới mỗi khi nhận/đồng bộ pet mới như *Kim Lan Tinh Trạch* (`2331`).

---

## 2. Nguyên nhân gốc rễ
1. **Dữ liệu & Seeding kỹ năng bẩm sinh:**
   - Bảng `data_tbl_creature_skill` chỉ chứa một phần kỹ năng của pet; kỹ năng chủ động đầu tiên của các pet đặc biệt nằm trong `data_tbl_creature_handbook` (`skill_id1..skill_id4`). Hàm `seedDefaultPetSkills` trong `internal/application/pet/contract.go` trước đây chỉ đọc `GetCreatureSkills(tid)`.
2. **Chênh lệch UI vs Combat & Hệ số skill:**
   - `combat.Service.getBattlePet` trong `internal/application/combat/encounter.go` không gọi `GetActivePet` từ `pet.Service`.
   - `buildSkillInfoFromGamedata` trong `internal/application/combat/skill_adapter.go` chỉ fallback `Multiplier = 1.0` khi đồng thời `BaseDamage == 0 && Multiplier == 0`.
3. **Cơ chế preload `gdc(12, tid)` qua `onSay`:**
   - Trong `ChatCanvas.as`, chỉ `channelId < 4 || channelId == 9` hiển thị ra tab chat và `channelId == 6` hiển thị headline; `channelId == 4` (`MSG_CHANNEL_BATTLE`) vẫn chạy `TextUtil.decodeChatMsg` → `_core.data.getGameData(12, tid)` → kích hoạt `gdc(12, tid)` âm thầm mà không in ra bất kỳ khung chat nào.

---

## 3. Bảng đối chiếu XML Online (`mcgame.beyonderluu.com/data/`) vs Local DB

| Bảng dữ liệu | XML Online (rows) | Local DB (rows) | Insert | Update | Ghi chú |
|---|---:|---:|---:|---:|---|
| `data_tbl_creature` | 2,045 | 2,045 | 0 | 0 | Khớp 100%; giữ compat `2331/2332` |
| `data_tbl_creature_skill` | 1,892 | 1,892 | 0 | 2 | Đồng bộ `2331 -> 7074, 7065` |
| `data_tbl_skill` | 4,922 | 4,934 | 0 | 3,273 | Đồng bộ mô tả/hiệu ứng; giữ compat `7059..7080` |
| `data_tbl_creature_handbook` | 93 | 93 | 0 | 1 | Cập nhật bản ghi mới nhất từ online |
| `data_tbl_pet_soul` | 840 | 840 | 0 | 0 | Khớp 100% |
| `data_tbl_pet_talent` | 1,024 | 1,024 | 0 | 0 | Khớp 100% |
| `data_tbl_sublimation_pet` | 50 | 50 | 0 | 0 | Khớp 100% |
| `data_tbl_pet_contract` | 50 | 50 | 0 | 0 | Khớp 100% |
| `data_tbl_pet_guard` | 120 | 120 | 0 | 0 | Khớp 100% |
| `data_tbl_pet_stone` | 132 | 132 | 0 | 0 | Khớp 100% |

Ngoài ra, seed `supabase/seeds/zz_pet_skills_stats_sync.sql` đã backfill lại `property.skill1..skill4` cho toàn bộ `player.character_pets` hiện có trong DB (ví dụ `2290 -> 7017, 7026, 7029, 7032`, `2292 -> 7038, 7047, 7050`, `2331 -> 7059, 7074, 7065`).

---

## 4. Giải pháp đã áp dụng
1. **Đồng bộ XML Pet/Skill (`scripts/sync_pet_xml/main.go` -> `supabase/seeds/zz_pet_skills_stats_sync.sql`):**
   - Đối chiếu 10 bảng XML pet/skill từ `https://mcgame.beyonderluu.com/data/`, bảo toàn override compat SWF (`2331/2332` và `7059..7080`), và backfill `player.character_pets`.
2. **Sửa logic khởi tạo kỹ năng pet (`internal/gamedata/{cache,manager}.go`, `internal/application/pet/contract.go`):**
   - Thêm `GetCreatureHandbookByCreatureID(cid int)`.
   - Cập nhật `seedDefaultPetSkills` ưu tiên gom skill duy nhất từ `creature_handbook` (`skill_id1..4`) → `creature_skill` → `creature.skill`, sau đó gọi `syncPetSkillBonuses(p)`, `RecalculateStats()`, và đặt `CurrentHP = MaxHP`, `CurrentMP = MaxMP`.
3. **Đồng bộ chỉ số UI–Combat & sửa hệ số sát thương skill (`internal/application/combat/{service,encounter,skill_adapter}.go`):**
   - Thêm `BattlePetProvider` vào `combat.Service` (tự động nối qua `SetPetService`) và gọi `s.battlePetProvider.GetActivePet` trong `getBattlePet` để nhận pet đã được `enrichPet` đầy đủ.
   - Bổ sung `resolveDescriptionMultiplier` trong `skill_adapter.go` khi `st.Multiplier <= 0` để trích hệ số sát thương từ mô tả tiếng Việt (`140%` → `1.4`, `120%` → `1.2`, `x1.4` → `1.4`, mặc định `1.0`).
4. **Tắt spam chat Thế giới khi preload (`internal/infrastructure/rtmp/connection_creature_cache.go`):**
   - Đổi `PreloadCreatureTemplates` sang `"channelId": 4` (`MSG_CHANNEL_BATTLE`) và `"msg": ""`.

---

## 5. Cách kiểm tra (Verification)
- Build & Vet (`$env:GOARCH="amd64"`):
  - `go build -o bin\sync_pet_xml.exe .\scripts\sync_pet_xml` & `.\bin\sync_pet_xml.exe -apply` → exit 0 (`total insert=0, update=3276`).
  - `go build -o bin\gameserver.exe .\cmd\gameserver` → exit 0.
  - `go vet ./...` → exit 0.
- Unit tests (`-count=1`):
  - `internal/gamedata/...`, `internal/domain/pet/...`, `internal/application/combat/...` (gồm `TestFix16_GetBattlePet_UsesEnrichedBattlePetProvider`, `TestFix16_GamedataSkillAdapter_ResolvesMultiplierFallback`), `internal/infrastructure/rtmp/...` (gồm `TestPreloadCreatureTemplates_SilentBattleChannel`), `internal/presentation/rtmp/handlers/item/...`, `internal/presentation/rtmp/handlers/pet/...` → PASS 100%.
  - `go test -count=1 -run TestFix16 ./internal/application/pet/...` (`TestFix16_ContractPet_SeedsInnateHandbookAndCreatureSkills`) → PASS.
- Docker: `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` → container Up & RTMP `1935` sạch lỗi.
