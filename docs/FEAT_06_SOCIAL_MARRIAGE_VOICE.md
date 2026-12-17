# FEAT_06 — Phase 4: Xã Hội, Bang Hội, Hôn Nhân, Sư Đồ & Voice Metadata (48 RPC)

- **Ngày hoàn thành:** 2026-12-16
- **Phạm vi:** Phase 4 trong [Master Plan 6 Phase](plans/2026-12-16_02_FULL_FEATURES_IMPLEMENTATION_PLAN.md)
- **Tổng số RPC chuyển sang logic thật:** **48 RPC** (`39` từ `onlinecompat/social_voice_wedding.go` + `9` từ `stub/handler.go`, bao gồm gỡ che khuất `getCharStateClient` vốn đã có tại `handlers/scene/state.go`)
- **Migration DB mới:** [`supabase/migrations/20261216160624_feat_06_social_marriage_voice.sql`](../supabase/migrations/20261216160624_feat_06_social_marriage_voice.sql)
- **Log kiểm thử, build & audit:** [`logs/build_test_phase4_20261216.log`](../logs/build_test_phase4_20261216.log)
- **Memory notes liên quan:** [`docs/memory/social-brotherhood-wedding-voice.md`](memory/social-brotherhood-wedding-voice.md), [`docs/memory/online-rpc-compat.md`](memory/online-rpc-compat.md)

---

## 1. Tóm Tắt Thực Hiện

Phase 4 chuyển toàn bộ **48 RPC** thuộc 5 cụm **Kết Bái (Brotherhood)**, **Sư Đồ & Tuyên Thệ (Teacher/Student)**, **Hôn Nhân, Lễ Đường & Cầu Hôn (Wedding & Proposals)**, **Voice Chat & HTTP Playback**, và **Bạn Bè / Bang Hội / Tặng Quà / Cấm Chat / Danh Hiệu Tinh Cung / Nhân Vật & Hạ Tầng** sang logic server-side bền vững qua PostgreSQL, bổ sung 9 bảng `player.*` + 21 hàm Postgres (`SET search_path TO ''`, có hàm tìm bang hội chống SQLi `player.search_guilds_safe`), thêm endpoint `/voice/<32-hex>.mp3` trên Admin HTTP + proxy Nginx `mcgame-rtmp-edge`, và gỡ bỏ hoàn toàn `onlinecompat/social_voice_wedding.go` cùng 9 entry trong `stub/handler.go`.

Tình trạng gói compat & stub sau Phase 4 (đếm thực tế trên source):
- `internal/presentation/rtmp/handlers/onlinecompat/`: còn **266 RPC** (trên 5 file: `combat_boss_instance.go` `35`, `magicking_pvp.go` `45`, `maze_sth_task.go` `44`, `minigames.go` `52`, `events_lottery.go` `90`; đã xóa hẳn `social_voice_wedding.go`).
- `internal/presentation/rtmp/handlers/stub/handler.go`: còn **8 RPC** (`product`, `uc`, `gtg`, `ex`, `gg`, `getDailyOnlineAct`, `getActivityInfo`, `inInstanceMap`).

---

## 2. Danh Sách 48 RPC Đã Chuyển Sang Logic Thật

### 2.1. Kết Bái — Brotherhood (`handlers/social/brotherhood.go` — 2 RPC)

| RPC | Handler / Service | Hành vi chính |
|---|---|---|
| `beginBrother` | `BeginBrother` (`application/social/brotherhood.go`) | Kiểm tra nhóm trưởng & điều kiện kết bái (`>=2` thành viên, tối đa `5`, độ thân mật `>=1000`, chưa kết bái), trừ vật phẩm/bạc, tạo `player.brotherhoods` + `brotherhood_members`, đẩy `onBeginBrother` / thông báo tổ đội |
| `updateBrotherTitle` | `UpdateBrotherTitle` (`application/social/brotherhood.go`) | Kiểm tra độ dài/ký tự hợp lệ, trừ phí đổi danh xưng kết bái, cập nhật `player.brotherhood_members.title` và đồng bộ `onUpdateBrotherTitle` |

### 2.2. Sư Đồ & Tuyên Thệ — Teacher/Student & Tutor (`handlers/social/teacher_student_actions.go` — 5 RPC)

| RPC | Handler / Service | Hành vi chính |
|---|---|---|
| `acceptStudent` | `AcceptStudent` (`application/social/teacher_student.go`) | Kiểm tra tư cách sư phụ & học đồ, tạo quan hệ sư đồ trong `player.friends` (`type`), đẩy `onAcceptStudent` / `onGetRelationship` |
| `acceptTeacher` | `AcceptTeacher` (`application/social/teacher_student.go`) | Chấp nhận bái sư từ lời mời hợp lệ, lưu quan hệ & cập nhật tiến độ sư đồ |
| `delTeacher` | `DelTeacher` (`application/social/teacher_student.go`) | Xử lý xuất sư/ly khai quan hệ sư đồ, dọn bản ghi quan hệ & đồng bộ client |
| `upTeacher` | `UpTeacher` (`application/social/teacher_student.go`) | **Dual-mode** (`ask` + `notify`): vừa trả `true` cho H5 JS vừa đẩy callback cho AS3 client trong luồng thăng cấp quan hệ sư đồ |
| `confirmTutor` | `ConfirmTutor` (`application/social/teacher_student.go`) | Xác nhận lời mời/trạng thái tuyên thệ phụ đạo, lưu trạng thái `FeatureTeacherStudent` (`statfeature`) và đẩy callback cập nhật |

### 2.3. Hôn Nhân, Lễ Đường & Cầu Hôn (`handlers/marriage/wedding.go` — 6 RPC)

| RPC | Handler / Service | Hành vi chính |
|---|---|---|
| `bookWeddingHall` | `BookWeddingHall` (`application/marriage/wedding.go`) | Đặt sảnh cưới (`player.wedding_bookings`) theo khung giờ/gói sảnh, kiểm tra xung đột lịch đặt, trừ tiền tệ qua `Character.DeductCurrency` |
| `cancelWeddingHall` | `CancelWeddingHall` (`application/marriage/wedding.go`) | Hủy lịch đặt sảnh cưới thuộc quyền sở hữu của cặp đôi và cập nhật trạng thái đặt sảnh |
| `enterWeddingHall` | `EnterWeddingHall` (`application/marriage/wedding.go`) | Kiểm tra vé mời/quyền cặp đôi và chuyển scene vào map sảnh cưới kèm dữ liệu lễ đường |
| `proposalToSomeOne` | `ProposalToSomeOne` (`application/marriage/wedding.go`) | **Dual-mode**: vừa trả `true` vừa lưu `player.proposals` & đẩy lời cầu hôn tới người nhận (hỗ trợ cả AS3 lẫn H5 JS) |
| `getMyProposals` | `GetMyProposals` (`application/marriage/wedding.go`) | Truy vấn danh sách lời cầu hôn đến/đi từ `player.proposals` |
| `getProposalsRank` | `GetProposalsRank` (`application/marriage/wedding.go`) | Trả bảng xếp hạng cầu hôn tổng hợp từ DB theo điểm hoa hồng/lời cầu hôn |

### 2.4. Voice Chat & Playback HTTP (`handlers/voice/handler.go` — 3 RPC + HTTP `/voice/`)

| RPC / Route | Handler / Service | Hành vi chính |
|---|---|---|
| `voiceJoin` | `VoiceJoin` (`application/voice/service.go`) | Yêu cầu tổ đội (`err=1` nếu không có đội), trả cấu hình LiveKit (`url`/`token` hoặc `err=2` nếu chưa bật) và đẩy `onVoiceMembers([...])` để bật `VoiceService.shown` trên JS |
| `voiceLeave` | `VoiceLeave` (`application/voice/service.go`) | Rời phòng voice đội và đẩy cập nhật `onVoiceMembers` còn lại cho đồng đội |
| `voiceMsgUpload` | `VoiceMsgUpload` (`application/voice/service.go`) | Kiểm tra base64 audio (`mime` trắng/MP3/Opus, kích thước `<= 256 KB`, duration hợp lệ), sinh `id` 32 ký tự hex lưu vào `player.voice_messages` (TTL), trả `{id}` hoặc `{err}` |
| `GET/HEAD /voice/<32-hex>.mp3` | `adminhttp/voice.go` + `docker/nginx/rtmp.conf` | Phục vụ audio từ `player.voice_messages`; trả `404` khi thiếu/hết hạn/sai định dạng ID |

### 2.5. Bạn Bè, Bang Hội, Kiểm Duyệt Chat, Danh Hiệu, Nhân Vật & Hạ Tầng (`32` RPC)

| Nhóm | Package / File | RPC đã chuyển |
|---|---|---|
| Bạn bè, Card, Hảo hữu trở lại, Tặng quà, Showtime, Defencer (`13` RPC) | `handlers/social/friends_misc.go` + `application/social/misc_social.go` | `refuseToAddFriend`, `getFriendOnlList`, `changeCard`, `inviteReturned`, `quickInvite`, `sureInvite`, `submitInviter`, `sendGiftTo`, `serchForGift`, `assassinate`, `voteForShowTime`, `guwushiqiByDenfencer`, `updateDefencerMobai` |
| Bang hội (`3` RPC: `1` compat + `2` stub) | `handlers/guild/invites_search.go` | `inviteToMyGuild`, `getGuildInfo` *(stub)*, `getGuildList` *(stub, gọi hàm SQLi-safe `player.search_guilds_safe`)* |
| Cấm chat (`3` RPC) | `handlers/chat/moderation.go` + `say.go` | `banChatByPlayer`, `releaseChat` *(dùng `verifySecondaryPassword(..., allowRaw=true)` hỗ trợ cả PIN thô từ H5 chưa cache và MD5)*, `checkPlayerIsBaned`; `say.go` chặn gửi tin khi đang bị mute còn hạn |
| Danh hiệu Tinh Cung (`1` RPC) | `handlers/title/custom_title.go` | `setCustomTitle` *(nhận khóa chuỗi hoặc số, trừ `450 starPnt`, cấp title `211` qua `socialTitleGranterAdapter`, lưu `FeatureCustomTitle`)* |
| Nhân vật & Báo cáo/Tiện ích (`9` RPC: `5` compat + `4` stub) | `handlers/character/phase4_actions.go` | `changeNameFree`, `changeColor` *(tiêu **3** thuốc nhuộm `2560`/`2561` + `100,000` bạc qua `MoneyBind -> Money`)*, `npcScriptSend`, `verifyAuthentication`, `callGm` *(stub)*, `submitAddict` *(stub)*, `getRepeatSysMsg` *(stub)*, `getHeadline` *(stub)*, `onlineReport` *(stub)* |
| Cảnh & Bay theo đội (`3` RPC: `1` compat + `2` stub) | `handlers/scene/fly_sync.go` & `handlers/scene/state.go` | `updateTeamFlyState`, `fixFlyState` *(stub — `onFixFlyState` ép đúng chuỗi `"true"`/`"false"` và `"team"`/`"singel"`)*, `getCharStateClient` *(gỡ khỏi `stub/handler.go` để không che `scene.GetCharStateClient` tại `handlers/scene/state.go`)* |

---

## 3. Schema DB, Migration & Bảo Mật

- **Migration:** [`supabase/migrations/20261216160624_feat_06_social_marriage_voice.sql`](../supabase/migrations/20261216160624_feat_06_social_marriage_voice.sql) (đã áp dụng lên `supabase-db` và xác nhận `supabase db diff` sạch, không sinh `DROP`).
- **9 bảng mới trong schema `player`:** `brotherhoods`, `brotherhood_members`, `wedding_bookings`, `proposals`, `chat_mutes`, `voice_messages`, `social_inviters`, `showtime_votes`, `gm_reports`.
- **21 Postgres function (`SET search_path TO ''`):** bao gồm các hàm CRUD an toàn cho brotherhood, wedding/proposal, chat mute, voice TTL, showtime votes, GM reports, và **`player.search_guilds_safe`** dùng `pg_catalog` + pattern ESCAPE tham số hóa để triệt tiêu SQL Injection ở tìm kiếm bang hội/tặng quà.
- **StatFeature constants mới (`internal/domain/statfeature/statfeature.go`):** `FeatureTeacherStudent`, `FeatureCardGame`, `FeatureCustomTitle`, `FeatureCharColor`, `FeatureDefenderSocial`.
- **An toàn PIN & Validate đầu vào:**
  - `releaseChat` dùng `verifySecondaryPassword(..., allowRaw=true)` chấp nhận cả MD5 lẫn chuỗi gốc từ H5 client chưa cache.
  - `changeNameFree` kiểm tra độ dài ký tự `<= 30`, cấm ký tự điều khiển và token merge `☆`, kiểm tra trùng tên qua repo.
  - `voiceMsgUpload` giới hạn kích thước payload và định dạng `mime` hợp lệ trước khi lưu DB.

---

## 4. Tham Số Cân Bằng & Giá Trị Mặc Định

| Cơ chế | Giá trị hiện tại | Ghi chú |
|---|---|---|
| `changeColor` (nhân vật / pet) | **3** thuốc nhuộm (`2560` char / `2561` pet) + `100,000` bạc (`MoneyBind -> Money`) | Khớp hành vi AS3 & H5 (UI text từng ghi 5 nhưng wire thực tế dùng 3) |
| `setCustomTitle` (Tinh Cung ID `211`) | `450` `starPnt` (`CurrencyStarPnt`) | Hỗ trợ `preKey`/`nextKey` (`1..12`), `midKey` (`1..3`) dạng số hoặc chuỗi |
| Kết bái (`beginBrother`) | `2..5` thành viên, độ thân mật `>= 1000` | Lưu `player.brotherhoods` & `brotherhood_members` |
| Giọng nói (`voiceMsgUpload`) | ID `32` hex thường, phục vụ qua `/voice/<id>.mp3` | Trả `404` nếu hết hạn hoặc không tồn tại |
| `getHeadline` / `getRepeatSysMsg` / `callGm` / `getGuildInfo` | Xử lý an toàn có lưu `gm_reports` cho `callGm` | 4 RPC này không có call site chủ động trên AS3/JS nhưng vẫn xử lý sạch nếu được gọi |

---

## 5. Kiểm Thử & Nghiệm Thu

### 5.1. Unit Test Mới (8 file)
1. `internal/application/social/phase4_test.go` (`TestPhase4SocialSystems`)
2. `internal/application/marriage/wedding_test.go` (`TestWeddingAndProposals`)
3. `internal/application/voice/service_test.go` (`TestVoiceJoinLeaveAndUpload`)
4. `internal/presentation/rtmp/handlers/chat/moderation_test.go` (`TestChatModerationAndRelease`)
5. `internal/presentation/rtmp/handlers/guild/invites_search_test.go` (`TestGuildInviteAndSafeSearch`)
6. `internal/presentation/rtmp/handlers/character/phase4_test.go` (`TestPhase4CharacterActions`)
7. `internal/presentation/rtmp/handlers/title/custom_title_test.go` (`TestSetCustomTitleStringAndNumericKeys`)
8. `internal/presentation/rtmp/handlers/scene/fly_sync_test.go` (`TestFixFlyStateAndUpdateTeamFlyState`)

### 5.2. Kết Quả Build, Test & Runtime Thực Tế
- `go vet ./...`: **PASS** (`VET_EXIT=0`).
- `go build -o bin/gameserver.exe ./cmd/gameserver`: **PASS** (`BUILD_EXIT=0`).
- `go test -p 4 -count=1 ./...`: **100% PASS** tất cả package có test (`TEST_EXIT=0`).
- `go test -v -count=1 ./internal/presentation/rtmp/handlers/onlinecompat/...`: **PASS** (`0` trùng lặp với mọi handler package khác).
- Kiểm tra quy chuẩn 29 file Go Phase 4 (21 file code + 8 file test): **PASS** (`AUDIT_FILES=29 AUDIT_FAIL=0` — tất cả `<= 378` dòng, `0` inline comment sau `package`).
- Docker rebuild & runtime:
  - `mcgame-server` **Up** (load sạch `92` bảng / `179,810` bản ghi, RTMP `0.0.0.0:1935`, Admin HTTP `0.0.0.0:8080`, Prometheus `127.0.0.1:2112`, `0` lỗi startup).
  - `mcgame-rtmp-edge` (Nginx) **Up** (cổng `1935`, `8888->80`).
  - Probe `GET http://localhost:8888/voice/00000000000000000000000000000000.mp3` qua `mcgame-rtmp-edge` trả **`404`** (xác nhận route `/voice/` thông suốt tới `mcgame-server:8080`).
