# TASK `FIX_61` R1 + N1: đồng bộ SP cho Flash, Họa Địa Vi Lao miễn sát thương độc

**Trạng thái:** ĐÃ DUYỆT (người dùng đồng ý ngày 2026-12-25) · **Người làm:** Gemini · **Nền:** `62ca1074`
**Lý do và bằng chứng:** `.handoff/REVIEW_FIX61.md`, mục 1 (`R1`) và mục 3 (`N1`, `N5`)

## 1. `R1`: đồng bộ SP

1. Tạo helper trong `internal/presentation/rtmp/utils/battle_sp_push.go`, chuyển phần thân của `sendBattleStartCharacterSPCallback` sang đó. Có hai việc: gửi SP lúc vào trận (`CurrentSP` của participant) và gửi SP đã lưu lúc xong trận (`PersistedSP()`). `handlers/combat` dùng lại helper này, không giữ bản sao.
   - Tìm người chơi theo **đúng** id nhân vật và `EntityType` là nhân vật. Trong PvP có nhiều nhân vật ở cả hai phe, không được lấy nhân vật đầu tiên.
2. Gọi helper ngay trước `onBattleStart` ở:

| File | Chỗ gọi | Ghi chú |
|---|---|---|
| `handlers/pk/pvp_start.go` | `dispatchPVPBattleStart` | Dùng `charID` của từng người; gồm cả thách đấu và phòng PvP |
| `handlers/activity/boss_daily.go` | trước `SendCallback("onBattleStart", …)` | |
| `handlers/npc/quest_battle.go` | `notifyQuestBattleStarted` | Gồm cả đá triệu hồi và phó bản cổ điển |
| `handlers/starinstance/click.go` | trước `SendCallback("onBattleStart", …)` | |

3. Trong `EndBattle` (`battlePlayEnd`, `handlers/combat/battle.go`), gửi `onUPP {currentSp: SP đã lưu}` cho người gọi. Phải gửi **kể cả khi** tải hoặc lưu nhân vật bị lỗi, và trước mọi lệnh `return` của nhánh WebSocket. Giữ nguyên `sendBattleEndCallbacks`.
4. Trước khi sửa, chạy lại `grep -rn '"onBattleStart"' internal --include=*.go`. Nếu có đường vào trận nào khác chưa gửi SP thì dừng và báo.

## 2. `N1`: Họa Địa Vi Lao

- Khi mục tiêu đang có buff `DamageImmune`, máu mất theo lượt bằng 0: cả độc và lửa kiểu cũ (`GetDamageOverTime`) lẫn máu trừ theo lượt của buff (`HPChange` âm). Sửa ở `beginActorTurn` / `applyTurnTicks` (`internal/domain/combat/turn_start.go`).
- **Bẫy:** `ProcessTurnStart` giảm số lượt và gỡ buff hết hạn **trước khi** `applyTurnTicks` chạy. Phải xét miễn sát thương trước khi gọi `ProcessTurnStart`; nếu không, lượt trói cuối cùng vẫn mất máu.
- Hiệu ứng độc vẫn đếm lượt và hết hạn như thường. Hồi máu theo lượt, thay đổi MP và SP không đổi.
- Không sửa kết quả của pet, quái hay nghề khác.

## 3. `N5`: `canPaySkill`

Trong `internal/domain/combat/skill_override.go`, nếu `info.Artifact != nil` và người dùng là nhân vật thì dùng `Artifact.canPay`. Phải tính cả giảm giá SP của Vô Tận Thiên Khung.

## 4. Test bắt buộc

1. Mỗi đường ở bảng trên có một test đi qua **handler thật**, không gọi thẳng helper. Kiểm tra `onUPP` có `currentSp = 150`, đứng trước `onBattleStart`, với nhân vật có SP đã lưu là `10`.
2. PvP: hai người có SP đã lưu khác nhau. Mỗi kết nối nhận đúng một lần, đúng SP của mình.
3. `battlePlayEnd`: dùng kỹ năng ở lượt cuối còn 0 SP, SP đã lưu `77` → `onUPP {currentSp: 77}`; DB vẫn là `77`.
4. Họa Địa 2 / 3 / 4 lượt cùng độc: mất 0 HP trong **mọi** lượt bị trói, kể cả lượt cuối; hết trói thì độc trừ máu lại nếu còn hạn.
5. Bỏ bẫy ở mục 2 (xét miễn sát thương sau `ProcessTurnStart`) thì test 4 phải fail. Ghi lại output.
6. Dùng `GOARCH=amd64`: gofmt, `go vet ./...`, `go test -count=1 ./...`; race cho `domain/combat`, `application/combat` và 5 package handler đã sửa.

## 5. Quy tắc

- **Được sửa:** các file nêu trên, test cùng package, `docs/FIX_61_ARTIFACT_SKILLS_AND_ORPHANS.md`, `docs/CHANGELOG_FIXES.md`, `docs/memory/battle-combat.md`.
- **Cấm:** sửa `.as`, schema, dữ liệu `data.*`; `git add -A`; `git push`; sửa lịch sử commit; đụng tới đồ thử của nhân vật `1`.
- File `.go` không có comment trong thân code. Tự đọc và làm trực tiếp.
- **Không commit** trước khi Claude nghiệm thu.
- Xong thì build lại `mcgame-server` để người dùng thử. Trước khi build, kiểm tra không có ai đang trong trận.
- Báo cáo ở `.handoff/RESULT_FIX61_R1.md`.

## 6. Đồ thử đã cấp (Claude, 2026-12-25)

Nhân vật `1` Tiểu Bảo (cấp 150, Nhạc Công): Trấn Hồn Nhạc Phổ `1349` (+0, đã khóa), 168.192.000 điểm thần tu, 20 Tinh Hồn Thạch `3228`, 30 Thâm Hồng Tinh `2331`. SQL ở `logs/fix61_test_grant.sql` và `logs/fix61_test_grant_stones.sql` (không theo dõi trong git). Không chạy lại, không đưa vào seed.
