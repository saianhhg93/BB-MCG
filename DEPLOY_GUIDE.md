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

**Client đi kèm trong git, không cần tải riêng:** `frontend/` chứa client Flash và H5 (riêng hình H5 do bộ cài tải về, xem mục 4), `docs/flashplayer/` chứa Flash Player, `client/MCGameLauncher.exe` mở thẳng game Flash trên máy đã kéo mã nguồn. Launcher đọc địa chỉ server từ `client/launcher.json`, file này tự tạo khi chạy lần đầu.

---

## 4. Cập nhật server đã cài

**Windows:** mở Docker Desktop, rồi nháy đúp **`bb-update.exe`**. Đặt file trong thư mục cài đặt; nếu cài ở `D:\BBMCG` thì để đâu cũng được.
**Linux:** chạy `bash scripts/update_server.sh`.

Công cụ tự làm lần lượt, bước nào lỗi thì dừng ở đó. Sửa xong chạy lại là tiếp tục được:

1. Kéo bản mới từ GitHub. File bạn đã sửa trên máy được giữ lại; nếu trùng chỗ với bản mới thì dùng bản mới, bản sửa cũ cất trong `git stash`.
2. Kiểm tra tài nguyên game, sinh lại `config.xml` theo `docker/.env`, rồi tải các hình H5 còn thiếu về server này.
3. Build bản mới trong lúc server cũ vẫn chạy. Build lỗi thì server cũ không bị ảnh hưởng.
4. Sao lưu database vào `docker/backups/bb_update_<ngày>_<giờ>.dump`, giữ 5 bản mới nhất.
5. Áp các migration còn thiếu. **Không cần cài Supabase CLI.**
6. Áp các seed `zzz_fix*.sql` chưa chạy, theo `supabase/seeds/auto_apply_seeds.txt`.
7. Khởi động lại server và kiểm tra server chạy ổn định.

Dữ liệu người chơi và `docker/.env` được giữ nguyên. Người chơi chỉ bị ngắt kết nối ở bước 7.

| Cờ | Tác dụng |
| :--- | :--- |
| `-dir <thư mục>` | Chỉ định thư mục cài đặt |
| `-skip-docker` | Cập nhật code và database, không build, không khởi động lại |
| `-h5-source <địa chỉ>` | Tải hình H5 từ server khác, ví dụ `http://ten-mien:8080` |
| `-skip-h5-assets` | Cập nhật dù còn thiếu hình H5 |
| `-skip-backup` | Không sao lưu database |
| `-skip-seeds` | Bỏ qua seed |
| `-dry-run-seeds` | Chỉ liệt kê seed sẽ chạy, không ghi gì |
| `-baseline-seeds` | Đánh dấu mọi seed là đã chạy, không thực thi |
| `-baseline-migrations <phiên bản>` | Đánh dấu đã áp mọi migration tới phiên bản đó. Chỉ dùng khi công cụ báo database không có lịch sử migration |

### Hình của bản H5

Hình H5 (khoảng 1,8 GB) nằm trong `frontend/h5/media/assets` của từng server, không nằm trong git. Người chơi luôn tải hình từ chính server họ đang chơi. Lần đầu `bb-update` hoặc `bb-install` tải đủ bộ, mất khoảng 20 phút trở lên; các lần sau chỉ tải hình mới. Đứt mạng giữa chừng thì chạy lại, công cụ tải tiếp phần còn thiếu.

Nguồn tải khai trong `docker/.env`, dòng `H5_ASSETS_SOURCE`, mặc định là hosting `https://baobeo.io.vn`, dự phòng `http://baobeo.loginto.me:8080`. Nhiều nguồn thì cách nhau bằng dấu phẩy, thử từ trái sang phải.

Khôi phục bản sao lưu (dừng game trước, thao tác này ghi đè dữ liệu hiện tại):

```
docker stop mcgame-server
docker cp docker/backups/<tên file>.dump supabase-db:/tmp/restore.dump
docker exec supabase-db pg_restore -U postgres -d postgres --clean --if-exists -n public -n player -n data -n supabase_migrations /tmp/restore.dump
docker start mcgame-server
```

---

## 5. Đẩy bản mới lên GitHub (máy phát triển)

Nháy đúp **`bb-publish.exe`** trong `_output/tools`. Công cụ build thử server, build lại các công cụ, rồi tự commit và push. Nó từ chối đẩy khi server không build được, khi GitHub có commit mới hơn, hoặc khi có file mật khẩu, file quá lớn hay một repo git khác nằm bên trong.

`-DryRun` để xem trước, `-NoPush` để chỉ build, `-Message "..."` để ghi nội dung commit. File nào không được lên GitHub thì khai trong `.gitignore`.
