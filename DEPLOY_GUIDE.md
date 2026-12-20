# 🚀 Hướng dẫn Cài đặt Server **BB MCG** (Windows)

---

## 1. Yêu cầu cài đặt trước

Trước khi chạy cài đặt, hãy đảm bảo máy đã cài đủ 3 phần mềm sau:

- **Docker Desktop** *(đã mở và ở trạng thái đang chạy)*
- **WSL** *(Windows Subsystem for Linux)*
- **Git**

> ⚠️ **Lưu ý quan trọng:** Sau khi cài xong 3 phần mềm trên, hãy **khởi động lại máy tính** trước khi tiến hành Bước 2.

---

## 2. Các bước cài đặt

1. Đặt 2 file **`bb-install.exe`** và **`caidat.bat`** trong **cùng một thư mục**.
2. Nháy đúp chuột chạy file **`caidat.bat`** và chờ quá trình hoàn tất *(không tắt cửa sổ đen khi đang chạy)*.
3. Hệ thống sẽ tự động:
   - Tải toàn bộ mã nguồn và tài nguyên (assets) từ GitHub về **`D:\BBMCG`**
   - Tạo file cấu hình **`docker/.env`**
   - Khởi động **`supabase-db`**, chờ PostgreSQL sẵn sàng (`pg_isready`), tự động chạy toàn bộ `supabase/migrations/*.sql` và `supabase/seeds/*.sql`, kiểm tra hàm `public.list_gateway_config()` tồn tại trước khi khởi động **`mcgame-server`**
   - Khởi động đầy đủ các dịch vụ server với thông số mặc định:

| Thông số | Giá trị mặc định |
| :--- | :--- |
| **Thư mục cài đặt** | `D:\BBMCG` |
| **Host / IP** | `127.0.0.1` |
| **Cổng Web / H5** | `8888` |
| **Cổng RTMP (Flash)** | `1935` |
| **Cổng Admin Panel** | `3000` |

> ℹ️ **Lưu ý khởi tạo DB:** Lần đầu cài đặt sẽ mất thêm vài phút để nạp toàn bộ migration và dữ liệu seed vào PostgreSQL. Nếu chạy lại bộ cài trên DB đã khởi tạo, các migration/seed đã áp dụng sẽ tự động được bỏ qua. Trên Linux, script tương đương là **`scripts/install_server.sh`**.

> 💡 **Tùy chỉnh nâng cao:** Nếu muốn đổi **thư mục cài đặt**, **IP/Domain** hoặc **Port**, hãy chuột phải vào **`caidat.bat`** → chọn **Edit**, chỉnh lại các tham số `-dir`, `-host`, `-http-port`, `-rtmp-port`, `-dashboard-port` rồi lưu lại trước khi chạy.

---

## 3. Đường dẫn truy cập sau khi cài xong

| Dịch vụ | Đường dẫn |
| :--- | :--- |
| **Trang chủ / Web Portal** | `http://localhost:8888` |
| **Chơi bản H5 (Trình duyệt)** | `http://localhost:8888/h5/` |
| **Admin Panel** | `http://localhost:3000` |
| **Flash Link** | `http://localhost:8888/s/sv/GameLoaders.swf?isExpand=true` |

---

## 4. Cập nhật server & tự động áp seed `zzz_fix*.sql`

Khi có bản cập nhật mới, chạy **`bb-update.exe`** (Windows) hoặc **`./scripts/update_server.sh`** (Linux) trong thư mục cài đặt:

- Hệ thống tự động: `git pull --ff-only` → render `config.xml` từ `config.xml.template` + `docker/.env` → đối chiếu `supabase/seeds/auto_apply_seeds.txt` và tự áp các seed `zzz_fix*.sql` an toàn chưa ghi nhận trong bảng `public.applied_fix_seeds` → rebuild `mcgame-server`, `dashboard`, `rtmp-edge` (giữ nguyên volume DB & `docker/.env`, **không cần cài Supabase CLI**).
- Các cờ tùy chọn cho bước seed (giống nhau giữa Windows & Linux):
  - `-dry-run-seeds` / `--dry-run-seeds`: chỉ liệt kê seed sẽ áp, sẽ bỏ qua hoặc cảnh báo lệch checksum (`sha256`), không ghi DB.
  - `-baseline-seeds` / `--baseline-seeds`: đánh dấu toàn bộ mục `apply` hiện tại vào `public.applied_fix_seeds` mà không thực thi SQL *(dùng 1 lần cho server online đã chạy tay trước đó)*.
  - `-skip-seeds` / `--skip-seeds`: bỏ qua bước tự động áp seed trong lần cập nhật hiện tại.

> Ví dụ: `bb-update.exe -dir D:\BBMCG -dry-run-seeds` hoặc `./scripts/update_server.sh --baseline-seeds /opt/BB-MCG`.