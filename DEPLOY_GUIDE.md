# Hướng dẫn Đóng gói, Phát hành & Triển khai Server **BB MCG**

Tài liệu này hướng dẫn đầy đủ quy trình đóng gói bản nhẹ cho GitHub, đóng gói tài nguyên nặng (`bb-mcg-assets.zip`) lên Google Drive / MediaFire / GitHub Releases, cài đặt máy chủ mới 1-click và cập nhật delta an toàn trên cả **Windows** và **Linux**.

---

## 1. Cấu trúc thư mục xuất bản `_output/`

Sau khi chạy `bb-publish.exe` (hoặc `scripts\publish_update.ps1`), toàn bộ sản phẩm đóng gói được gom gọn vào `_output/`:

```text
_output/
├── repo/                       # Bản sạch chỉ gồm code/config nhẹ để đẩy lên GitHub Repo (không có .env & >50MB)
├── release/
│   ├── bb-mcg-assets.zip       # Gói tài nguyên tĩnh nặng (frontend/s/res, s/sv, h5/assets, h5/data, h5/cocos-js)
│   ├── bb-mcg-assets.zip.sha256# Mã kiểm tra toàn vẹn SHA-256
│   └── DEPLOY_GUIDE.md         # Tài liệu hướng dẫn triển khai này
└── tools/
    ├── bb-install.exe          # Bộ cài mới 1-click cho Windows (amd64)
    ├── bb-update.exe           # Bộ cập nhật delta cho Windows (amd64)
    ├── bb-publish.exe          # Công cụ kiểm tra an toàn, đóng gói & đẩy GitHub (Windows)
    ├── install_server.sh       # Bộ cài mới cho Linux (chuẩn LF)
    └── update_server.sh        # Bộ cập nhật delta cho Linux (chuẩn LF)
```

---

## 2. Quy trình Đóng gói & Đẩy Update lên GitHub (Dành cho Dev/Admin)

### Bước A — Kiểm tra trước khi đóng gói (`-DryRun`)
```powershell
.\scripts\publish_update.ps1 -DryRun
```
Lệnh sẽ quét toàn bộ file chuẩn bị vào Git Repo, kiểm tra:
- Tuyệt đối không lọt `docker/.env` hay `.env` bí mật.
- Tuyệt đối không lọt file nào vượt `50 MB`.

### Bước B — Đóng gói `_output/` đầy đủ (kèm nén lại `bb-mcg-assets.zip` nếu có sửa hình/SWF/H5)
```powershell
# Khi chi sua code Go / Dashboard / SQL migration:
.\scripts\publish_update.ps1 -Message "feat: mo ta thay doi"

# Khi co cap nhat them hinh anh / SWF / H5 assets:
.\scripts\publish_update.ps1 -IncludeAssets -Message "feat: cap nhat code va assets"

# Dong goi va tu dong git add / commit / push len GitHub:
.\scripts\publish_update.ps1 -IncludeAssets -Push -Message "release: BB MCG update"
```
> Hoặc chạy trực tiếp `.\_output\tools\bb-publish.exe -IncludeAssets -Push -Message "..."`.

### Bước C — Upload `bb-mcg-assets.zip` theo thứ tự ưu tiên 3 nguồn
1. **Ưu tiên 1 — Google Drive:** Upload `_output/release/bb-mcg-assets.zip`, bật quyền *"Anyone with the link"*, lấy link dạng `https://drive.google.com/file/d/<FILE_ID>/view?usp=sharing` → điền vào `ASSETS_GDRIVE_URL` trong `docker/.env`.
2. **Ưu tiên 2 — MediaFire:** Upload `bb-mcg-assets.zip`, copy link trang tải MediaFire → điền vào `ASSETS_MEDIAFIRE_URL`.
3. **Ưu tiên 3 — GitHub Releases:** Tạo Release trên GitHub và đính kèm `bb-mcg-assets.zip` → copy link asset (hoặc API asset URL nếu repo Private) → điền vào `ASSETS_GITHUB_RELEASE_URL`.

---

## 3. Cài đặt Server mới (Máy trắng)

### Trên Windows (`bb-install.exe`)
1. Đảm bảo đã cài **Git** và **Docker Desktop** (đang chạy).
2. Chạy `bb-install.exe` (trong `_output/tools/`):
   ```powershell
   .\bb-install.exe -dir D:\BBMCG
   ```
   Hoặc chạy không tương tác:
   ```powershell
   .\bb-install.exe `
     -dir D:\BBMCG `
     -repo https://github.com/<user>/<repo>.git `
     -host 203.0.113.10 -http-port 8888 -rtmp-port 1935 -dashboard-port 3000 `
     -gdrive "https://drive.google.com/file/d/.../view" `
     -mediafire "https://www.mediafire.com/file/.../bb-mcg-assets.zip/file" `
     -github-release "https://github.com/<user>/<repo>/releases/download/v1/bb-mcg-assets.zip" `
     -non-interactive
   ```
3. Tool tự động clone repo (hỗ trợ `-pat` nếu Private), tạo `docker/.env` từ `docker/.env.example`, tải `bb-mcg-assets.zip` theo chuỗi fallback **Google Drive → MediaFire → GitHub Releases** (kiểm tra đúng header ZIP, chặn HTML lỗi & chống Zip Slip), giải nén vào `frontend/` rồi chạy `docker compose up -d --build`.

### Trên Linux (`install_server.sh`)
```bash
chmod +x install_server.sh
GITHUB_REPO_URL="https://github.com/<user>/<repo>.git" \
SERVER_PUBLIC_HOST="203.0.113.10" \
WEB_HTTP_PORT=8888 RTMP_PORT=1935 DASHBOARD_PORT=3000 \
ASSETS_GDRIVE_URL="https://drive.google.com/file/d/.../view" \
ASSETS_MEDIAFIRE_URL="https://www.mediafire.com/file/.../bb-mcg-assets.zip/file" \
ASSETS_GITHUB_RELEASE_URL="https://github.com/<user>/<repo>/releases/download/v1/bb-mcg-assets.zip" \
./install_server.sh /opt/bb-mcg
```

---

## 4. Cập nhật Server (Delta Update — An toàn dữ liệu người chơi)

Công cụ cập nhật chỉ kéo code/migration mới via `git pull` và rebuild `mcgame-server`, `dashboard`, `rtmp-edge`; **giữ nguyên tuyệt đối volume Postgres người chơi và `docker/.env`**. Assets nặng chỉ tải lại khi thiếu hoặc khi có cờ cập nhật assets.

### Trên Windows:
```powershell
.\_output\tools\bb-update.exe -dir D:\BBMCG
# Neu co thay doi tai nguyen trong bb-mcg-assets.zip:
.\_output\tools\bb-update.exe -dir D:\BBMCG -UpdateAssets
```

### Trên Linux:
```bash
./update_server.sh /opt/bb-mcg
# Neu co thay doi tai nguyen trong bb-mcg-assets.zip:
./update_server.sh /opt/bb-mcg --update-assets
```

---

## 5. Đổi nhanh IP / Domain & Port Server (Không sửa code)

Chạy script `scripts/set_endpoint.ps1` (hỗ trợ `-DryRun` xem trước):
```powershell
# Xem truoc thay doi
.\scripts\set_endpoint.ps1 -PublicHost play.bbmcg.vn -HttpPort 8088 -RtmpPort 1935 -DashboardPort 3000 -DryRun

# Ap dung that (cap nhat docker/.env, public.gateway_config, bin/launcher.json & restart containers)
.\scripts\set_endpoint.ps1 -PublicHost play.bbmcg.vn -HttpPort 8088 -RtmpPort 1935 -DashboardPort 3000
```
- **Client H5 (`/h5/`)** và **Web Portal (`/`)** tự nhận `window.location.host` nên chạy ngay trên domain/IP mới mà không cần build lại.
- **Flash Launcher (`MCGameLauncher.exe`)** đọc `bin/launcher.json` (hoặc biến môi trường `MCGAME_LAUNCHER_URL`).
