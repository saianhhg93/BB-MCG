# Social, Brotherhood, Wedding & Voice (`FEAT_06`)

- **Report**: [FEAT_06_SOCIAL_MARRIAGE_VOICE.md](../FEAT_06_SOCIAL_MARRIAGE_VOICE.md)
- **Migration**: [20261216160624_feat_06_social_marriage_voice.sql](../../supabase/migrations/20261216160624_feat_06_social_marriage_voice.sql)

## Package & Data Architecture
- **Domain**: `internal/domain/social/phase4.go`, `internal/domain/marriage/wedding.go`, `internal/domain/statfeature/statfeature.go` (`FeatureTeacherStudent`, `FeatureCardGame`, `FeatureCustomTitle`, `FeatureCharColor`, `FeatureDefenderSocial`).
- **Repositories**: `internal/infrastructure/persistence/postgres/{social_phase4,wedding,voice}_repository.go` gọi 21 Postgres function `player.*` (`SET search_path TO ''`), bao gồm `player.search_guilds_safe` chống SQLi.
- **Services**: `internal/application/social/{brotherhood,teacher_student,misc_social}.go`, `internal/application/marriage/wedding.go`, `internal/application/voice/service.go`.
- **Handlers**: `handlers/social/{brotherhood,teacher_student_actions,friends_misc}.go`, `handlers/marriage/wedding.go`, `handlers/voice/handler.go`, `handlers/guild/invites_search.go`, `handlers/chat/moderation.go`, `handlers/title/custom_title.go`, `handlers/character/phase4_actions.go`, `handlers/scene/fly_sync.go`.
- **Voice HTTP Playback**: `internal/infrastructure/adminhttp/voice.go` phục vụ `/voice/<32-hex>.mp3`; `docker/nginx/rtmp.conf` proxy `location /voice/` về `http://mcgame-server:8080`.

## Wire Contracts & Client Quirks
- **`getCharStateClient`**: Đã tồn tại sẵn tại `handlers/scene/state.go:17` (`scene/handler.go:151`), chỉ bị `stub/handler.go` ghi đè trước Phase 4; gỡ khỏi `stub` giúp khôi phục handler thật.
- **Dual-mode RPC (`upTeacher`, `proposalToSomeOne`)**: AS3 xử lý dạng `ask` (truyền callback rỗng) còn H5 JS xử lý dạng `notify` kỳ vọng kết quả boolean; handler trả `true` đồng thời đẩy callback để khớp cả hai client.
- **`releaseChat` PIN**: H5 chưa cache gửi mã PIN thô trong khi Flash/H5 đã cache gửi MD5; dùng `verifySecondaryPassword(..., allowRaw=true)` để hỗ trợ cả hai.
- **`onFixFlyState`**: Client kiểm tra strict chuỗi `"true"`/`"false"` cho `flag` và `"team"`/`"singel"` *(typo giữ nguyên theo client)* cho `f`.
- **`changeColor`**: Trừ **3** thuốc nhuộm (`2560` nhân vật / `2561` pet) + `100,000` bạc qua `MoneyBind -> Money` (khớp logic tiêu vật phẩm thực tế của AS3 & H5, dù text UI hiển thị 5). Pet bắt buộc khóa (`Property["binded"] > 0`, `BindState() == 1`).
- **`voiceJoin`**: JS chỉ hiện `VoiceService.shown` sau khi nhận callback `onVoiceMembers([...])`; trả `err=1` nếu không trong tổ đội và `err=2` khi chưa cấu hình LiveKit URL/keys.
- **`setCustomTitle`**: Chấp nhận key dạng số hoặc chuỗi (`parseTitleKeyInt`), trừ `450 starPnt`, cấp title `211` qua `socialTitleGranterAdapter` và lưu `FeatureCustomTitle`.
