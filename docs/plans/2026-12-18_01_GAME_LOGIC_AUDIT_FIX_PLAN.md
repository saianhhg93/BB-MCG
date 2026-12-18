# Kế Hoạch Sửa Lỗi Tổng Thể Theo `GAME_LOGIC_AUDIT.md` (`FIX_18` → `FIX_22`)

> **Ngày khởi tạo:** 2026-12-18  
> **Căn cứ:** [`docs/reports/GAME_LOGIC_AUDIT.md`](file:///d:/MCG/docs/reports/GAME_LOGIC_AUDIT.md) và [`docs/research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md`](file:///d:/MCG/docs/research/2026-12-18_01_GAME_LOGIC_AUDIT_VERIFICATION.md)  
> **Nguyên tắc bất biến:**
> - Giữ nguyên cơ chế write-behind của `CachedCharacterRepository.Update()` (không ghi thẳng DB ở mọi lượt cập nhật).
> - Giữ nguyên 5 mục `Verified OK` (`BasicCurrencyGold=1` vs `CurrencyArenaPoint=1`, `/voice/` 32-hex, tư chất `/1000` `float64`, `"data": stoneSealData`, `zz_excel_gift_boxes_override.sql` + `zz_fix15_complete_boxes_and_medals.sql`).
> - Không sửa `docs/client/*.as`; không viết inline comment trong `.go`; build bắt buộc `GOARCH=amd64 go build -o bin/gameserver.exe ./cmd/gameserver`; không `git push`.

---

## Bảng theo dõi tổng thể 5 Đợt

| Đợt | Tên đợt | Trạng thái | Local Commit | Hồ sơ xuất ra | Ghi chú |
|---|---|---|---|---|---|
| **Đợt 1 (`FIX_18`)** | P0 Bảo mật, Chống Dupe & Chống Mất Dữ Liệu | `[x]` Đã hoàn thành & Verify | `a33e5df` | `docs/FIX_18_SECURITY_ANTI_DUPE_AND_SHUTDOWN.md`, `logs/build_test_fix18_20261218.log` | Dừng chờ duyệt trước Đợt 2 |
| **Đợt 2 (`FIX_19`)** | P0 Combat, World Boss & Pet/Skill Cốt Lõi | `[x]` Đã hoàn thành & Verify | `83498a7` | `docs/FIX_19_COMBAT_WORLDBOSS_AND_PET_SKILLS.md`, `logs/build_test_fix19_20261218.log` | Seed `zzz_flash_asset_compat`, `turn_executor`, `detectBossKills`, `finalizeTimedOutBattle` |
| **Đợt 3 (`FIX_20`)** | P1 Protocol Parity Flash/H5, Dispatcher, Cache Pet & Stats | `[x]` Đã hoàn thành & Verify | `ea27e84` | `docs/FIX_20_PROTOCOL_PARITY_PET_CACHE_AND_STATS.md`, `logs/build_test_fix20_20261218.log` | 7 duplicate RPC + 43 stub `backlog_panels`, `ws_notify_rpcs`, `send_item`, `CachedPetRepository`, Skill Gem `"on"`, H5 XML (`4934` skills), `23` `xmlPet` |
| **Đợt 4 (`FIX_21`)** | P1/P2 Múi giờ ICT, Persistence RAM-only & Schedulers | `[x]` Đã hoàn thành & Verify | *(commit cục bộ kế tiếp)* | `docs/FIX_21_ICT_TIMEZONE_PERSISTENCE_AND_SCHEDULERS.md`, `logs/build_test_fix21_20261218.log` | `pkg/gametime` ICT, persist `sendCombineBuy`/`rewardStates`/`findBackStates`, schedulers, seed `84/85` (`supabase db diff` chạy khi có CLI) |
| **Đợt 5 (`FIX_22`)** | P2 Hoàn thiện Tính năng Mở rộng & Lỗi nhẹ | `[ ]` Chờ triển khai | — | `docs/FIX_22_*.md`, `logs/build_test_fix22_20261218.log` | Achievement, DailyAct, Title, Guild, Marriage, Pet Guard/PVE, `phase4Stubs`, GiftCode, Ranking, Tutor |

---

## Chi tiết từng đợt

### Đợt 1 — `FIX_18`: P0 Bảo mật, Chống Dupe & Chống Mất Dữ Liệu `[x]`
1. `[x]` **1.1 Tách cổng Admin HTTP & bảo mật WebSocket:** Tách Admin mux (`:8081`) khỏi Public WS/Voice (`:8080`); bọc auth **fail-closed** cho toàn bộ 5 route `/api/admin/*` (từ chối secret rỗng hoặc `"admin"` ở production); thêm `ReadHeaderTimeout`; kiểm tra `Origin` allowlist ở WS upgrade; cập nhật `docker-compose.yml` và thêm header auth ở `dashboard/src/app/api/activities/route.ts`.
2. `[x]` **1.2 Chặn số âm/overflow & sửa live-pointer `PlayerCache`:** Chặn `<= 0` & tràn `int64` ở `contribMoney` và `Shop`; tạo `Character.Clone()` và clone ở `PlayerData.GetCharacter()`/`SetCharacter()` (vẫn giữ write-behind); pre-check & rollback ở `Shop`, `send_combine_buy`, `AddGuild`; sửa `BBGoldRelive` trừ `Gold`.
3. `[x]` **1.3 An toàn giao dịch (`Mail`, `Auction`, `Trade`):** Pre-check đủ slot túi ở `TakeMail` + rollback split-stack khi lỗi; rollback khi `CreateAuction`/`Buyout`/`CancelAuction` thất bại + kiểm tra lỗi `SendSystemMail`; bọc `executeTrade` bằng per-character lock + rollback.
4. `[x]` **1.4 Graceful shutdown hoàn chỉnh:** Drain RTMP connections + gọi `RemoveConnection` đồng bộ (`LoadAndDelete`) -> tắt `adminServer` -> `FlushAndStopAllHotStates` -> `centerService.Stop()` chặn đợi `SaveAllDirty` hoàn tất trước khi đóng Redis/Postgres.
5. `[x]` **1.5 Vá exploit Events & Minigames:** Chặn tin tưởng `itemID`/`cost`/`goldCost`/`win` từ client và thiếu `paid`/`claimed`/`pendingStop` ở `phase6events`, `floppass.Reborn`, `pk/room_service`, `sth`, `maze`, `minigame`.

### Đợt 2 — `FIX_19`: P0 Combat, World Boss & Pet/Skill Cốt Lõi `[x]`
- `[x]` Sửa `scripts/sync_pet_xml/main.go`, `zz_pet_skills_stats_sync.sql`, đổi `zz_flash_asset_compat.sql` -> `zzz_flash_asset_compat.sql`; sửa `curatedPetAliasTargetIDs` (`pet_gift_catalog.go`, ưu tiên khi `Tier > 2`).
- `[x]` Sửa `turn_executor.go`, `turn_processor.go`, `npc_ai.go`, `skill_adapter.go`, `skill_books.go`.
- `[x]` Sửa `detectBossKills`, `dispatchScheduleBossKills`, nạp Schedule Boss từ `data_tbl_npc_creature` với `BossCtx` (`BuildNPCTemplatesForCharacter` cho solo & party).
- `[x]` Sửa `finalizeTimedOutBattle`, re-arm deadline, bỏ trùng `onBattlePlayList`, thêm `battleService.Stop()`, sửa `HandleCharacterDisconnect` party và `shouldAutoDefendEmptyPing`.

### Đợt 3 — `FIX_20`: P1 Protocol Parity Flash/H5, Dispatcher, Cache Pet & Stats `[x]`
- `[x]` Dọn 7 duplicate RPC + 43 stub `backlog_panels.go` + 4 mock `shop/service.go`; bật panic khi trùng RPC ở `dispatcher.go`; sửa `onlinecompat/handler_test.go`.
- `[x]` Sửa `UpMedal`/`BreakMedal`, gỡ 10 RPC khỏi `ws_notify_rpcs.go`, đồng bộ `adminhttp/send_item.go` với `display_contract.go`.
- `[x]` Chuẩn hóa Stats + `EnrichPet` + `CachedPetRepository` + Skill Gem `"on"` & xóa sách + helper `SendOnAddPet` preload + `SWFSafeSkillID` + `parseExactPetQuality` (`cấm` vs `cam`) + `isPetItem` (`506`) + `zz_test_gold_shop.sql` (23 slot) + `frontend/h5/data/{skill,creature_handbook,creature_skill}.xml(.gz)` & dọn seed mồ côi (`zzz_fix20_pet_skill_data_cleanup.sql`).

### Đợt 4 — `FIX_21`: P1/P2 Múi giờ ICT, Persistence RAM-only & Schedulers `[x]`
- `[x]` Tạo `pkg/gametime` (`UTC+7` ICT) & `GameTimezone = gametime.ICT` cho 35+ service/handler; persist `sendCombineBuy`, `rewardStates` (fix mutex + `BuildClientItemDTO`), `findBackStates`, `worldboss` theo ngày ICT (`EventDate`) & hydrate DB.
- `[x]` Reset ngày ICT + đủ `5` công thức `Astrology`, reset Chủ Nhật `24:00 ICT` + `persistWithRollback` ở `MagicCrystal`, khóa có năm VIP + `case 24`, cap `16` lượt & reset ở `BossDailyFinishByCard`, lock & deduct-before-record ở VIP Shop, sweeper `Auction` hết hạn (`5` phút).
- `[x]` Lifecycle Schedulers (`WorldBoss`, `BloodyBattle` + hook Map `110`, `MagicKing` + tổng kết hạng, `Sunken` team `3..5` + `Cleared` + timeout `120` phút, `events/lifecycle_scheduler.go`); `data_tbl_activity` ID `84/85` (`supabase/seeds/zzz_fix21_activity_84_85.sql`, chờ chạy `supabase db diff` khi máy cài CLI), `Feast.At` & `npc_time.go` `|12-20`.

### Đợt 5 — `FIX_22`: P2 Hoàn thiện Tính năng Mở rộng & Lỗi nhẹ `[ ]`
- `Achievement`, `DailyAct`, `Title`, `Guild`, `Marriage`, `Pet Guard/PVE`, `Quest Loop`, `phase4Stubs`, `GiftCode`, `Ranking`, `Tutor`, `Trade Pet`, và 8 mục P2 nhỏ.
