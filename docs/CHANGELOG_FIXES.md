# CHANGELOG_FIXES — Lịch sử Tối ưu & Sửa lỗi (`D:\MCG`)

Mỗi hạng mục sau khi hoàn thành và kiểm tra (verification) đều được ghi nhận tại đây và liên kết tới báo cáo chi tiết `docs/FIX_xx_*.md` tương ứng.

| Ngày giờ | Mã / Hạng mục | Nguyên nhân | File đã sửa | Báo cáo chi tiết | Kết quả kiểm tra |
|---|---|---|---|---|---|
| 2026-12-16 09:10 | `BASE_PLAN` — Khởi tạo Master Plan & Changelog | Lập kế hoạch chuẩn hóa trước khi chỉnh sửa code từ `luthebao/mcgame@da07d97` | `docs/00_MASTER_PLAN.md`, `docs/plans/2026-12-16_01_VIETNAMESE_SERVER_REBUILD.md`, `docs/CHANGELOG_FIXES.md` | [`00_MASTER_PLAN.md`](00_MASTER_PLAN.md) | Đã đối chiếu `_old` và `mcgame.beyonderluu.com` |
| 2026-12-16 09:15 | `FIX_01` — Tối ưu Docker, Nginx & Base Server (Phase 1) | Thiếu log rotation gây phình dung lượng, thiếu CORS/no-cache cho Flash profile/SWF, `[inbucket]` không tương thích Supabase CLI v3.6.0 | `docker/docker-compose.yml`, `docker/nginx/rtmp.conf`, `frontend/crossdomain.xml`, `supabase/config.toml`, `.gitignore`, `.dockerignore` | [`FIX_01_DOCKER_AND_NGINX.md`](FIX_01_DOCKER_AND_NGINX.md) | 10/10 container Up, DB `UTF8` (88 migrations), cổng `8888`/`1935`/`3000` OK |
