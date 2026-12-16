# FIX_04 — Cổng Đăng ký / Đổi mật khẩu & Dashboard Tiếng Việt

> **Ngày thực hiện:** 2026-12-16  
> **Phase:** Phase 4 (`00_MASTER_PLAN.md`)  
> **Trạng thái:** Đã hoàn thành & Kiểm tra E2E đạt 100%

---

## 1. Hiện tượng / Vấn đề
- Bản gốc `luthebao/mcgame` chưa có cổng web cho người chơi đăng ký tài khoản / đổi mật khẩu tại cổng `8888` (`/` và `/register`), chưa có hàm SQL `public.verify_account_password`, chưa có API `/api/register`, `/api/change-password`, `/api/accounts` và giao diện Dashboard quản trị hoàn toàn bằng tiếng Anh.
- Ở bản cũ `_old`, `dashboard/src/lib/server/admin-session.ts` và `middleware.ts` gắn với bảng `account_staff_roles` của nhánh `MagicSirius` (không tồn tại trong `luthebao/mcgame`).

---

## 2. Nguyên nhân gốc rễ
- Cần tách riêng phần mở rộng cổng người chơi + Quản lý tài khoản + Việt hóa giao diện để chạy sạch trên kiến trúc session gốc của `luthebao/mcgame`, đồng thời giữ nguyên tên hiển thị server (`Magic Campus (Vibe)`).
- Hàm `public.verify_account_password` cần hỗ trợ cả hash MD5 và bcrypt (`extensions.crypt`), chạy dưới quyền `SECURITY INVOKER`, `SET search_path = ''`, chỉ cấp quyền `EXECUTE` cho `service_role`, và phải gửi `NOTIFY pgrst, 'reload schema';` để PostgREST nhận diện ngay.

---

## 3. Giải pháp đã áp dụng
- **Database Migration (qua `supabase db diff` & `supabase db push`):**
  - [`supabase/migrations/20261216025147_account_password_verify_fn.sql`](../supabase/migrations/20261216025147_account_password_verify_fn.sql): tạo hàm `public.verify_account_password(p_username text, p_md5_password text)` (`SECURITY INVOKER`, `SET search_path = ''`, `CREATE EXTENSION IF NOT EXISTS "pg_net"`, chỉ cấp quyền cho `postgres` và `service_role`).
- **Cổng người chơi & Nginx Proxy:**
  - [`frontend/index.html`](../frontend/index.html) & [`frontend/register.html`](../frontend/register.html): giao diện Tiếng Việt cho `Magic Campus (Vibe)` với tab Đăng ký và Đổi mật khẩu.
  - [`docker/docker-compose.yml`](../docker/docker-compose.yml): mount read-only `index.html` và `register.html` vào `rtmp-edge`.
  - [`docker/nginx/rtmp.conf`](../docker/nginx/rtmp.conf): proxy `/api/(register|change-password)` tới `http://dashboard:3000` (qua Docker DNS `127.0.0.11`) và phục vụ `/`, `/register`, `/register.html`.
- **Dashboard APIs, Quản lý tài khoản & Việt hóa:**
  - [`dashboard/src/app/api/register/route.ts`](../dashboard/src/app/api/register/route.ts), [`change-password/route.ts`](../dashboard/src/app/api/change-password/route.ts), [`accounts/route.ts`](../dashboard/src/app/api/accounts/route.ts).
  - [`dashboard/src/app/dashboard/accounts/page.tsx`](../dashboard/src/app/dashboard/accounts/page.tsx) & [`dashboard/src/components/accounts/accounts-manager.tsx`](../dashboard/src/components/accounts/accounts-manager.tsx).
  - Việt hóa [`dashboard/src/app/layout.tsx`](../dashboard/src/app/layout.tsx) (`lang="vi"`), [`sidebar.tsx`](../dashboard/src/components/sidebar.tsx), [`header.tsx`](../dashboard/src/components/header.tsx), [`theme-toggle.tsx`](../dashboard/src/components/theme-toggle.tsx), [`admin-login-form.tsx`](../dashboard/src/components/admin-login-form.tsx), [`login/page.tsx`](../dashboard/src/app/login/page.tsx), và [`dashboard/page.tsx`](../dashboard/src/app/dashboard/page.tsx) (giữ nguyên cơ chế `admin-session.ts` gốc của `luthebao/mcgame`).

---

## 4. Cách kiểm tra (Verification)
1. **Migration & Security Function:**
   - `supabase db diff --db-url $DB_URL -f account_password_verify_fn` & `supabase db push` → tổng cộng `89` migrations đã áp dụng.
   - `SELECT prosecdef, proconfig FROM pg_proc WHERE proname='verify_account_password'` → `f|{"search_path=\"\""}`.
2. **Build & Nginx:**
   - `docker compose up -d --build dashboard rtmp-edge` → build Next.js production và khởi động thành công (`exit code 0`).
   - `docker exec mcgame-rtmp-edge nginx -t` → `syntax is ok / test is successful`.
3. **E2E Luồng Đăng ký & Đổi mật khẩu qua `http://localhost:8888`:**
   - `GET http://localhost:8888/` & `/register` → `200 OK`.
   - `POST /api/register` (`phase4_e2e_user`) → `201 Created`, `ok: true`.
   - `POST /api/change-password` (sai mật khẩu cũ) → `401 Unauthorized`.
   - `POST /api/change-password` (đúng mật khẩu cũ) → `200 OK`, `ok: true`.
   - Kiểm tra trực tiếp trong Postgres: `verify_account_password('phase4_e2e_user', md5('NewPass456'))` = `t`, `verify_account_password('phase4_e2e_user', md5('TestPass123'))` = `f`; sau đó dọn sạch bản ghi test (`DELETE 1`).
4. **Dashboard Tiếng Việt (`http://localhost:3000`):**
   - `GET /dashboard`, `/dashboard/accounts`, `/api/accounts` → `200 OK`, hiển thị Tiếng Việt (`Quản trị GM`, `Quản lý tài khoản`) và `ok: true`; 10/10 container đang `running` / `healthy`.
