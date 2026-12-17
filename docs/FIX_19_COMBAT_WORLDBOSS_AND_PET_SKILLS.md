# FIX_19 — Đợt 2 Audit: Sửa Lỗi Combat, World Boss & Pet/Skill Cốt Lõi

> **Ngày thực hiện:** 2026-12-18  
> **Phạm vi:** Đợt 2 (`FIX_19`) theo [`docs/plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md`](plans/2026-12-18_01_GAME_LOGIC_AUDIT_FIX_PLAN.md) và [`docs/research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md`](research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md)

---

## 1. Hiện tượng

1. **Seed & Túi Quà Pet (`FIX_19.1`):**
   - Sau khi đồng bộ seed thứ tự chữ cái, `zz_pet_skills_stats_sync.sql` và `scripts/sync_pet_xml/main.go` chạy đè mã `icon_code`/`res_code` ngắn (`2292`, `7047`, `7065`, `7074`) lên các Pet `2331/2332` và Skill `7059..7080` vừa vá trong `zz_flash_asset_compat.sql`.
   - Khi mở túi quà Pet theo bí danh (*Kim Ngưu*, *Bạch Hổ*, ...), danh mục alias ưu tiên bản ghi khớp tên chính xác kể cả khi bản ghi đó là boss/quái rác Tier 4–5 (ví dụ mở túi Kim Ngưu có thể ra boss `455`).
2. **Combat Buff/Debuff, Passive Skill, Multiplier & Pet Skill Bonus (`FIX_19.2`):**
   - Trong `turn_executor.go`, kỹ năng loại Buff (`SkillTypeBuff`) và Debuff (`SkillTypeDebuff`) cùng đi qua nhánh tính sát thương thay vì nhánh áp dụng `StatusEffect` từ `data_tbl_buff`.
   - Kỹ năng bị động (`kind == 2`) không bị chặn khi AI hoặc client ép cast trong battle, còn vòng đồng bộ chỉ số pet (`syncPetSkillBonuses`) lại cộng cả bonus của kỹ năng chủ động/bổ trợ (`kind != 2`).
   - Biểu thức chính quy `reGenericTimes` trong `skill_adapter.go` bắt nhầm số lần (`1 lần`, `2 hiệp`...) thành hệ số sát thương, trong khi bỏ sót mẫu tiếng Việt `"là 150%"` / `"bằng 120%"`.
3. **Schedule Boss `BossCtx` & Đội hình Boss (`FIX_19.3`):**
   - `detectBossKills` và `dispatchScheduleBossKills` quét `enemy.EntityID` (ID quái `data_tbl_creature`) đối chiếu với bảng `schedule_boss` (`nid` là ID NPC), gây kích hoạt nhầm hoặc bỏ sót boss khi `creature.ID != schedule_boss.nid`.
   - `StartPVEBattle` và nhánh party của `HitNpc` chỉ dựng 1 quái đơn lẻ thay vì toàn bộ đội hình phụ bản từ `data_tbl_npc_creature` (với `BossFlag` và cấp độ chuẩn).
4. **Timeout Battle, Disconnect Tổ Đội, Ping Rỗng & Graceful Stop (`FIX_19.4`):**
   - Khi hết giờ lượt (`checkTurnTimeouts`) làm kết thúc trận đấu, server chỉ gửi playback mà không gọi `finalizeTimedOutBattle` (`EndBattle`), dẫn đến mất thưởng/EXP, không xóa deadline và gửi `"type": 1` sai chuẩn client (`"type": 0, "result": 0|1|2`).
   - Khi trận chưa kết thúc sau timeout hoặc `ProcessPendingRound`, server không cài lại deadline (`rearmAlivePlayerDeadlines`) và gửi trùng `onBattlePlayList` cho cùng một socket vừa là `conn` vừa nằm trong `Watchers`.
   - `HandleCharacterDisconnect` trong trận nhiều người kiểm tra `CountAlivePlayerCharacters() > 1` nên thành viên **đã chết** disconnect vẫn làm kết thúc oan trận đấu của đồng đội còn sống; handler trong `main.go` cũng chưa kích hoạt `ProcessPendingRound` khi các đồng đội còn lại đã ra lệnh đủ.
   - `shouldAutoDefendEmptyPing` tự đánh từ Round `>= 2` nếu còn player sống chưa có lệnh, dù tính năng bootstrap auto-defend chỉ dành cho Round 1.
   - `main.go` chưa gọi `battleService.Stop()` khi shutdown.

---

## 2. Nguyên nhân gốc rễ

1. **Thứ tự ưu tiên seed & catalog:** `zz_flash_asset_compat.sql` đứng trước `zz_pet_skills_stats_sync.sql` theo thứ tự từ điển, đồng thời `pet_gift_catalog.go` ưu tiên mọi `bestExact` mà không phân biệt `Tier > 2` (quái không phải pet chơi được Tier 1–2).
2. **Thiếu metadata `Kind` & `BuffEffect` trong Domain Combat:** `combat.SkillInfo` chưa mang `Kind` và `BuffEffect`; `turn_executor.go` chưa có nhánh thực thi riêng cho `SkillTypeBuff`/`SkillTypeDebuff`; `syncPetSkillBonuses` không lọc `skill.Kind != 2`.
3. **Nhầm lẫn không gian ID `creature.ID` vs `npc.ID`:** `BossContext` chưa được gắn ngay tại lúc dựng trận Schedule Boss từ `BuildNPCTemplatesForCharacter`, buộc `boss_loot.go` và `combat/service.go` suy đoán ngược từ `EntityID`.
4. **Phân mảnh vòng đời Timeout/Disconnect:** `battle.Service` thiếu gọi `finalizeTimedOutBattle` và `rearmAlivePlayerDeadlines` tại điểm xử lý timeout; `sendTimeoutBattlePlayList` không kiểm tra `WatcherCount() > 0`; `HandleCharacterDisconnect` đếm tổng số người sống bao gồm cả người đang disconnect; `Battle` thiếu `HasAllPlayerCommands()`.

---

## 3. Giải pháp

1. **Seed Compat & Catalog Pet (`FIX_19.1`):**
   - Xóa các override mã icon ngắn khỏi `scripts/sync_pet_xml/main.go` và `supabase/seeds/zz_pet_skills_stats_sync.sql`.
   - Đổi tên thành `supabase/seeds/zzz_flash_asset_compat.sql` để luôn chạy cuối cùng, map đầy đủ 13-digit icon/res codes cho Pet `2331/2332` và Skill `7059..7080` + nạp trực tiếp lên Postgres.
   - Cập nhật `internal/application/item/pet_gift_catalog.go` cho phép `curatedPetAliasTargetIDs` ghi đè `bestExact` khi `!exists || existing.Tier > 2` (vẫn bảo toàn khớp chính xác Tier 1–2).
2. **Combat Buff/Debuff, Passive & Multiplier (`FIX_19.2`):**
   - Bổ sung `Kind int` và `BuffEffect StatusEffectType` vào `internal/domain/combat/turn_processor.go`.
   - Chặn `info.Kind == 2` trong `npc_ai.go`, `turn_executor.go`, và `skill_adapter.go` (`GetCreatureSkillIDs`).
   - Tách `executeBuffOrDebuffSkill` và sửa `applySkillBuff` trong `internal/domain/combat/turn_executor.go`; nối `resolveBuffStatusEffect` từ `data_tbl_buff` và sửa regex (`reDamagePctIs`, bỏ `reGenericTimes`) trong `internal/application/combat/skill_adapter.go`.
   - Chỉ cộng bonus khi `int(skill.Kind) == 2` trong `internal/application/pet/skill_books.go` (cập nhật fixture test `"kind": 2` ở `book_skill_test.go`).
3. **Schedule Boss `BossCtx` & Đội hình (`FIX_19.3`):**
   - Thêm `BuildNPCTemplatesForCharacter` trong `internal/application/combat/encounter.go` đọc toàn bộ đội hình từ `data_tbl_npc_creature` và gắn `BossCtx{Source: "schedule"}` từ `scheduleBoss.LookupConfig(npcID)`; nối cả nhánh solo (`StartPVEBattle`) và party (`handlers/combat/battle.go`).
   - Cập nhật `detectBossKills` (`internal/application/combat/boss_loot.go`) và `dispatchScheduleBossKills` (`internal/application/combat/service.go`) chỉ tin tưởng `battle.BossCtx`.
4. **Timeout, Disconnect, Empty Ping & Shutdown (`FIX_19.4`):**
   - Thêm `WatcherCount()` và `HasAllPlayerCommands()` an toàn mutex vào `internal/domain/combat/battle.go`.
   - Cập nhật `internal/application/battle/service.go`: gọi `finalizeTimedOutBattle` khi kết thúc, `rearmAlivePlayerDeadlines` + `OnRoundProcessed()` khi còn tiếp diễn, chuẩn hóa `type: 0` / `result: 0|1|2`, và gửi một lần qua `BroadcastToWatchers` khi `WatcherCount() > 0`.
   - Sửa `HandleCharacterDisconnect` trong `internal/application/combat/service.go` kiểm tra `otherAlive > 0` (người chơi sống khác `charID`), chỉ queue escape nếu người disconnect còn sống.
   - Giới hạn `shouldAutoDefendEmptyPing` trong `internal/presentation/rtmp/handlers/combat/commands.go` chỉ cho `CurrentRound == 1 && !BootstrapAutoDefendFired`.
   - Gắn `defer battleService.Stop()`, `battleService.Stop()` khi shutdown và `ClearTurnDeadline` + `ProcessPendingRound` sau disconnect trong `cmd/gameserver/main.go`.

---

## 4. Cách kiểm tra

- **Unit & Regression Tests:** Thêm 6 bộ test hồi quy mới (`pet_gift_catalog_fix19_test.go`, `buff_passive_fix19_test.go`, `skill_adapter_fix19_test.go`, `skill_books_fix19_test.go`, `boss_ctx_fix19_test.go`, `disconnect_fix19_test.go`, `timeout_fix19_test.go`, `commands_fix19_test.go`).
- **Build & Full Suite:**
  - `GOARCH=amd64 go vet ./...` — **PASS (exit 0)**.
  - `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver` và `bin/sync_pet_xml.exe` — **PASS (exit 0)**.
  - `GOARCH=amd64 go test -p 4 -count=1 ./...` — **100% PASS (exit 0)**.
  - `GOARCH=amd64 CGO_ENABLED=1 go test -race -p 1 -count=1` cho 6 package trọng yếu (`domain/combat`, `application/{combat,battle,pet,item}`, `handlers/combat`) — **PASS (`ALL_6_FIX19_RACE_PASS=1`, 0 data race)**.
  *(Ghi chú: lần chạy `-race -p 4` song song ban đầu gặp lỗi TSan ASLR khởi tạo tiến trình trên Windows ở `application/battle`, đã xác nhận lại sạch hoàn toàn khi chạy `-p 1` cũng như build/chạy Linux container).*
- **Container & DB Verification (`logs/build_test_fix19_20261218.log`):**
  - `docker compose -f docker/docker-compose.yml up -d --build mcgame-server` — Container `Up`, nạp sạch `92` bảng / `179,810` bản ghi, RTMP `1935`, WS `8080`, Admin HTTP `8081` không có lỗi.
  - Truy vấn Postgres xác nhận Pet `2331/2332` (`3060100500010` / `2060100100059-60`) và Skill `7059..7080` (`4140200100550`/`551`/`532`) giữ nguyên mã 13 chữ số chuẩn.
