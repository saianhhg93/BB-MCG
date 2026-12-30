# TASK `FIX_60`: Đồng bộ asset Flash còn thiếu

**Trạng thái:** ĐÃ DUYỆT ngày 25/12/2026. **Q1 = Có, Q2 = Có.** Gemini chạy từ 5.0 tới hết mục 6, viết báo cáo, rồi dừng chờ thử trong game và nghiệm thu.
**Phạm vi đã duyệt:** tải 47 file (bảng 3.1 và 3.2); 2 HEAD cho `NPC_FUNC_100110.swf`; sửa cache 404 trong `docker/nginx/rtmp.conf`; bỏ 180 probe Priority 4.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Nền khi lập:** `main` tại `05d3b461`.
**Báo cáo:** `.handoff/RESULT_FIX60.md`.

## 1. Mục tiêu

1. Flash 490 hiển thị đúng 6 model thời trang, `EQUIP_FLY_000045`, và 27 icon đang thiếu.
2. Kim Lan Tinh Trạch (`2331`/`2332`) dùng hình riêng `061`/`062` và icon `500011`, thay cho hình mượn của Lôi Lân Ảnh.
3. Tinh Linh `19`–`22` dùng model riêng, thay cho model của Tinh Linh 1.

## 2. Quyết định của người dùng: Q1 = Có, Q2 = Có

| # | Nội dung đã duyệt | Lý do | Phương án cũ nếu không duyệt (không áp dụng) |
|---|---|---|---|
| Q1 | Tải thêm 4 file `.swf` thường của tinh linh (bảng 3.2, 736.788 byte). **Có** | Danh sách 43 file chỉ có bản `_NEW`, dùng khi tinh linh đi theo nhân vật. Bảng quản lý (`FairyManagerPanel.as:1848`) và bảng ngoại hình (`FairySkinCanvas.as:492`) tải bản thường | **Không làm mục 5.2.** Tinh Linh 19–22 giữ model 1; 4 file `_NEW` vẫn chép vào kho |
| Q2 | Sửa `docker/nginx/rtmp.conf` để không cho cache lỗi 404 của `/s/res/` và `/s/sv/res/`. **Có** | Edge đang trả 404 kèm `Cache-Control: public, max-age=31536000, immutable` (đã thử trên máy cục bộ). Máy nào từng hỏi file thiếu có thể nhớ lỗi 404 tới 1 năm, nên có file rồi vẫn không thấy hình | Bỏ mục 5.3, chỉ ghi hướng dẫn xóa cache |

## 3. Danh sách file

Kích thước lấy từ `animations_head_log.tsv` ngày 25/12/2026. Khi file có ở cả hai CDN thì kích thước giống nhau, và chọn VPT vì có HTTPS. `Lezi` là 8 file VPT không có.

- VPT: `https://s3-vuaphapthuat.goplay.vn/s/res/<MD5>`
- Lezi: `http://ss.lezi.com/mc/res/<MD5>`

### 3.1. 43 file đã duyệt (14.231.983 byte; 35 từ VPT, 8 từ Lezi)

| # | Nhóm | Đường dẫn gốc | Tên trên đĩa (MD5) | Byte | Tải từ |
|---:|---|---|---|---:|---|
| 1 | Kim Lan | `resource/creature/NPC_CRE_100061.swf` | `fa773ce8402653ffeefd7f3f21d9f932` | 1180838 | VPT |
| 2 | Kim Lan | `resource/creature/NPC_CRE_100061.swf_NEW.swf` | `1c3a37e7f171b9f004db28dcbe9e1768` | 1031065 | VPT |
| 3 | Kim Lan | `resource/creature/NPC_CRE_100062.swf` | `5779768e95103cf7037a140b059f2cfa` | 3950707 | VPT |
| 4 | Kim Lan | `resource/creature/NPC_CRE_100062.swf_NEW.swf` | `c6110b52200cce0e91443a350009331a` | 3822438 | VPT |
| 5 | Kim Lan | `icon/creature/NPC_CRE_500011.jpg` | `18743ca1b61b284c8a59990cfe55bc79` | 8668 | VPT |
| 6 | Thời trang | `resource/creature/NPC_CRE_200269.swf_NEW.swf` | `067997f88339dd9b7c8500afc13602b4` | 557859 | VPT |
| 7 | Thời trang | `resource/creature/NPC_CRE_200270.swf_NEW.swf` | `d6b92e7579058f6e0e488df369df161e` | 573272 | VPT |
| 8 | Thời trang | `resource/creature/NPC_CRE_200271.swf_NEW.swf` | `3e9bc0d7f7961aa1791f2354315ff9fe` | 503316 | Lezi |
| 9 | Thời trang | `resource/creature/NPC_CRE_200272.swf_NEW.swf` | `c586d116fcc25109fb449c13fdc36314` | 542676 | Lezi |
| 10 | Thời trang | `resource/creature/NPC_CRE_200275.swf_NEW.swf` | `307fc309d35d6462aafadd05685a8161` | 369043 | Lezi |
| 11 | Thời trang | `resource/creature/NPC_CRE_200276.swf_NEW.swf` | `7fb179ae08555716f0e39042808e6d00` | 410190 | Lezi |
| 12 | Phi hành | `resource/equip/EQUIP_FLY_000045.swf_NEW.swf` | `6cf5426a37b24d155e595b122ee43c14` | 805361 | VPT |
| 13 | Tinh linh | `resource/creature/NPC_CRE_300019.swf_NEW.swf` | `8971475637708e4b514720c34f49b1ec` | 100057 | VPT |
| 14 | Tinh linh | `resource/creature/NPC_CRE_300020.swf_NEW.swf` | `2d787a94c3ca8b461df357084ab3bffb` | 89693 | VPT |
| 15 | Tinh linh | `resource/creature/NPC_CRE_300021.swf_NEW.swf` | `d6a040045bd7dbb6e8973775fe8dff0e` | 75496 | VPT |
| 16 | Tinh linh | `resource/creature/NPC_CRE_300022.swf_NEW.swf` | `a296f84db0a3be969eec8c56033c5bb6` | 99339 | Lezi |
| 17 | Icon buff | `icon/skill/SKILL_NORMAL_100552.png` | `aec997f03e99320ab6a3aca9a21c21f5` | 4245 | VPT |
| 18 | Icon buff | `icon/skill/SKILL_NORMAL_100553.png` | `a61d2a7e16e46ec529fe7ac9bc650f37` | 3505 | VPT |
| 19 | Icon buff | `icon/skill/SKILL_NORMAL_100555.png` | `083ad47605ce8c3325d9cc51a01850c8` | 4038 | VPT |
| 20 | Icon vật phẩm | `icon/item/ITEM_NORMAL_600327.png` | `6136555ee4818d935e41014c212254c0` | 3591 | VPT |
| 21 | Icon vật phẩm | `icon/item/ITEM_NORMAL_600328.png` | `cda07ae900b7fa456c27b67991e2bccf` | 5131 | VPT |
| 22 | Icon vật phẩm | `icon/item/ITEM_NORMAL_600329.png` | `08b35279e725739f1462a3e0cf805c9d` | 3572 | VPT |
| 23 | Icon vật phẩm | `icon/item/ITEM_NORMAL_600330.png` | `ffba84ce7cefec2209cf01236e005aa4` | 3823 | VPT |
| 24 | Icon vật phẩm | `icon/item/ITEM_NORMAL_600331.png` | `30ada6bba880b26a3af1f1a8ab717669` | 3362 | VPT |
| 25 | Icon vật phẩm | `icon/item/ITEM_NORMAL_600332.png` | `d258349389c35901ba110d5632cba6b9` | 5890 | VPT |
| 26 | Icon vật phẩm | `icon/item/ITEM_NORMAL_600333.png` | `5a48690eb15e653859a64947143d8e40` | 4844 | Lezi |
| 27 | Icon vật phẩm | `icon/item/ITEM_NORMAL_600931.png` | `d52b9da544907b105f04d595afd3e3d6` | 5458 | VPT |
| 28 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600405.png` | `29eec495aad6ad24ee58fb2cfb0bc9a1` | 5034 | VPT |
| 29 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600406.png` | `0a14ad1ee68e1d24eafdc5e38aa0b4d2` | 4105 | VPT |
| 30 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600408.png` | `a9424e50a381ae16af3061ed39abfec3` | 5531 | Lezi |
| 31 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600600.png` | `2e1432d385397e7b94a62add891eaec7` | 5743 | Lezi |
| 32 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600602.png` | `5a2ea185343351d075f17548096d6b5f` | 3859 | VPT |
| 33 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600603.png` | `aff90bd8938f9ccaf4e490e95a1e0ea8` | 3821 | VPT |
| 34 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600604.png` | `b8666605f63bd8623214df3fe472482b` | 3832 | VPT |
| 35 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600605.png` | `327d5745c46cc8cac17b7b487893aefb` | 3828 | VPT |
| 36 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600606.png` | `5aae689cb95a9b2900b43edb7e745c4a` | 3427 | VPT |
| 37 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600607.png` | `ac135355333fa0c7aedcd7b4b1acc0ee` | 3964 | VPT |
| 38 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600608.png` | `dce3bc9c0212b566c6218a5e9abe7fde` | 3719 | VPT |
| 39 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600609.png` | `f5c758dcbf3019e2b3fddaa108bb8c17` | 3713 | VPT |
| 40 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600610.png` | `3d0119ebd670b45f590ed30019c154dc` | 4100 | VPT |
| 41 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600611.png` | `1e2c53447d62893fb1a0e9b8338285bc` | 2993 | VPT |
| 42 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600612.png` | `35482d1e49709cc425e9a6af38ad7161` | 3078 | VPT |
| 43 | Icon trang bị | `icon/equip/EQUIP_NORMAL_600613.png` | `1199aa0fb857141a7582d79a434def86` | 3759 | VPT |

### 3.2. 4 file bổ sung đã duyệt (Q1) (736.788 byte)

| # | Nhóm | Đường dẫn gốc | Tên trên đĩa (MD5) | Byte | Tải từ |
|---:|---|---|---|---:|---|
| 44 | Tinh linh (bổ sung) | `resource/creature/NPC_CRE_300019.swf` | `ca977b7597ab7d66039737ed23584f2b` | 145571 | VPT |
| 45 | Tinh linh (bổ sung) | `resource/creature/NPC_CRE_300020.swf` | `eaf69ee5510ed5bf6e01162403afc1fa` | 191318 | VPT |
| 46 | Tinh linh (bổ sung) | `resource/creature/NPC_CRE_300021.swf` | `12602ba04010515e2dcd474518462a13` | 202071 | VPT |
| 47 | Tinh linh (bổ sung) | `resource/creature/NPC_CRE_300022.swf` | `c9df55cde02f2eb9d078849dcc24e8fe` | 197828 | Lezi |

### 3.3. Chỉ HEAD, không tải

`icon/creature/NPC_FUNC_100110.swf` = `6798ca54bf11a23671fed95526db22e4`: 1 HEAD tới Lezi, 1 HEAD tới VPT. Đây là icon của creature `1484` Vua Gà Tây. Nếu có `200` thì ghi lại và hỏi người dùng.

## 4. Quy tắc

### Được sửa

- `frontend/s/res/`: chỉ **thêm** file trong danh sách.
- `supabase/seeds/zzz_fix60_kim_lan_models.sql` (mới), `supabase/seeds/auto_apply_seeds.txt`, `supabase/seeds/zzz_flash_asset_compat.sql`.
- `internal/application/fairy/guard.go`, `internal/presentation/rtmp/handlers/fairy/fix57_guard_test.go`.
- `internal/testsupport/petseed/data/special.txt`: chỉ mã hình và icon của `2331`, `2332`. Test FIX_49 nào ghi cứng mã cũ thì sửa theo, ghi rõ trong báo cáo.
- `docker/nginx/rtmp.conf`.
- `docs/FIX_60_FLASH_ASSET_SYNC.md`, `docs/CHANGELOG_FIXES.md`, `docs/memory/fairy-system.md`, `docs/memory/pet-system.md`.
- `temp/cn_research/tools/assetfetch/`, `temp/fix60_assets/`, `bin/cnr_assetfetch.exe`, `logs/fix60_*`.

### Cấm

- Tải file ngoài danh sách, gồm cả `NPC_CRE_100063`–`100068` (hình PSV của pet đặc biệt, chỉ H5 hiển thị).
- Ghi đè hay xóa file có sẵn trong `frontend/s/res/`.
- Tải qua `localhost` hoặc edge. Gửi tên, email, tên dự án trong request.
- Sửa file `.as`, SWF chính, schema DB, seed `FIX_49`.
- Sửa file mà việc sửa Phần A/B đang dùng: `docs/research/`, `temp/cn_research/reports/`, `RESULT_ANIMATION_AND_SYSTEMS.md`. `FIX_60` có log riêng, không ghi vào `animations_head_log.tsv`.
- `git add -A`, `git push`. Không commit trước khi nghiệm thu.

## 5. Các bước

### 5.0. Baseline

Ghi `HEAD`, `git status --short`, số file `frontend/s/res` (đang là 9.673), và SHA-256 từng file trong đó vào `logs/fix60_baseline.tsv`. Xuất dòng `2331`, `2332` của `data.data_tbl_creature` để rollback.

### 5.1. Tải, kiểm tra, chép

1. Tool Go `assetfetch` ghi sẵn danh sách ở mục 3. Tự tính MD5 từ đường dẫn gốc và so với bảng; lệch thì dừng.
2. GET 1 request/giây/host, timeout 30 giây, thử lại tối đa 2 lần khi lỗi mạng. Gặp `403` hoặc `429` thì dừng host và hỏi. Lưu vào `temp/fix60_assets/`, chưa đụng tới kho.
3. Một file chỉ đạt khi đủ các điều kiện:
   - HTTP `200`, số byte **bằng đúng** cột Byte.
   - SWF: đầu file `CWS` hoặc `FWS`; giải nén hết không lỗi; độ dài sau giải nén khớp header.
   - PNG/JPG: giải mã được bằng `image/png`, `image/jpeg`; kích thước ảnh cùng cỡ với icon cùng nhóm đang có.
   - SWF không có dấu hiệu gọi ra ngoài: tìm `URLRequest`, `ExternalInterface`, `loadBytes`, `navigateToURL`, `http` trong nội dung đã giải nén. So với file cùng loại trong kho (`NPC_CRE_100059`, `NPC_CRE_200268`, `EQUIP_FLY_000044`, `NPC_CRE_300018`). Có thứ file cũ không có thì **dừng, báo người dùng**.
4. Ghi `logs/fix60_fetch.tsv`: `path, md5_name, url, status, bytes, sha256, signature, width_height, verdict, fetched_at`.
5. Tất cả đạt mới chép vào `frontend/s/res/<MD5>`. File đích đã tồn tại thì dừng.
6. Gửi 2 HEAD ở mục 3.3.

### 5.2. Tinh Linh 19–22

- `internal/application/fairy/guard.go`: bỏ `lastFairyWithModel` và nhánh `tid > lastFairyWithModel`; sửa ghi chú đầu file. DB đã có đúng `rc` = `2060100300019`–`022`, không cần seed.
- `fix57_guard_test.go`: bỏ nhánh `tid > 18`. Test giữ nguyên yêu cầu có **cả hai** biến thể trong kho cho đủ 22 tinh linh.
- H5 đã có 4 model này (`creature/index.json`).

### 5.3. Edge

- Trong hai khối `/s/res/` và `/s/sv/res/`: bỏ chữ `always` ở dòng `Cache-Control`. Giữ `always` ở `Access-Control-Allow-Origin`.
- Kiểm tra bằng `nginx -t`, nạp lại edge, rồi thử: file có thật vẫn trả `immutable`; MD5 không tồn tại trả `404` và **không** có `Cache-Control`.

### 5.4. Kim Lan Tinh Trạch

1. Seed mới `zzz_fix60_kim_lan_models.sql`, bọc `begin; ... commit;`, chạy lại nhiều lần được:

   | id | `res_code` | `icon_code` |
   |---|---|---|
   | 2331 | `2060100100061` | `3060100500011` |
   | 2332 | `2060100100062` | `3060100500011` |

   Mã này khớp bảng creature của Lezi 532 và `creature.xml` H5. Không đổi skill, chỉ số hay `2292`/`2293`.
2. Thêm `apply zzz_fix60_kim_lan_models.sql` vào cuối `auto_apply_seeds.txt`.
3. **Xóa 2 lệnh `UPDATE` của `2331` và `2332` ở đầu `zzz_flash_asset_compat.sql`.** File này xếp sau `zzz_fix60*` theo tên, nên khi cài mới hoặc `make game reset` nó sẽ đưa Kim Lan về `059/060`. Giữ nguyên phần còn lại của file.
4. Áp seed vào DB compose rồi chạy lần hai để chứng minh không đổi gì thêm.
5. Mô phỏng cài mới trong một transaction `rollback`: chạy `FIX_49`, `FIX_60`, rồi `zzz_flash_asset_compat.sql` theo thứ tự; kết quả cuối phải là `061/062/011`. Các file này có thể tự chứa `begin/commit`, nên phải bỏ chúng trong bản tạm để không ghi thật.

### 5.5. Build và khởi động

- Đặt `GOARCH=amd64`. Go trên máy là bản 32-bit, nếu không đặt thì `internal/domain/combat` không build được.
- `gofmt -l`, `go vet ./...`, `go test -p 4 -count=1 ./...`, `go test -race` cho các package đã sửa.
- `make game up` để nạp lại dữ liệu game và code mới. Báo người dùng trước vì server sẽ khởi động lại.

## 6. Kiểm tra

| # | Kiểm tra | Đạt khi |
|---:|---|---|
| 1 | Số file kho | 9.673 + 47 = 9.720; SHA-256 của 9.673 file cũ không đổi |
| 2 | `logs/fix60_fetch.tsv` | Mọi dòng đạt; số request GET bằng số file, cộng lần thử lại nếu có |
| 3 | Tải qua edge cục bộ `http://127.0.0.1:8888/s/res/<MD5>` | Mọi file `200`, đúng số byte |
| 4 | DB | `2331`/`2332` đúng bảng 5.4; seed chạy 2 lần cho cùng kết quả; mô phỏng cài mới đúng |
| 5 | Quét lại mã DB như mốc 2.6 của task trước | Model nhân vật và `EQUIP_FLY` thiếu 0. Icon còn thiếu: `180208`, `180212`, `000000`, `200188`, `990001`, `NPC_FUNC_100110`, `NPC_FUNC_100096`, `NPC_CRE_001129` |
| 6 | Test, vet, gofmt, race | Đạt hết |
| 7 | `git status --short` | Chỉ có file ở mục 4. `frontend/s/res/` bị `.gitignore` nên không hiện: kiểm tra riêng bằng `git status --short --ignored frontend/s/res` |

### Thử trong game (người dùng làm, trước khi commit)

Xóa cache trình duyệt/Flash trước khi thử.

| Hạng mục | Thao tác | Flash | H5 |
|---|---|---|---|
| Thời trang `2434`, `2437`, `2438` | Mặc, cả nam và nữ: bảng nhân vật, trên map, trong trận | ☐ | ☐ |
| Phi hành `2436` | Bay, đáp, người khác nhìn thấy | ☐ | ☐ |
| Kim Lan `2331`, `2332` | Đi theo, trong trận, tiến hóa, icon | ☐ | ☐ |
| Tinh Linh 19–22 | Bảng quản lý, ngoại hình, hộ vệ trên map | ☐ | ☐ |
| Icon | Buff `3438`, `3441`, `3444`; vật phẩm `7275`, `7280`, `7325`; ấn `18130`–`18141` | ☐ | ☐ |

Gemini không được tự ghi các ô này là đạt. Model nào lỗi thì chỉ rollback nhóm đó.

## 7. Tài liệu và commit

- `docs/FIX_60_FLASH_ASSET_SYNC.md`: nguồn từng file, cách kiểm tra, phần chưa thử.
- `docs/memory/pet-system.md:346`: đang yêu cầu Kim Lan phải giữ `059/060`, sửa theo thực tế mới.
- `docs/memory/fairy-system.md:9`: đang ghi model 300019–300022 không có ở đâu, sửa lại.
- `docs/CHANGELOG_FIXES.md`: thêm một dòng.
- Commit cục bộ **sau khi** Claude nghiệm thu và người dùng thử xong. Phải dùng `git add -f` cho từng file mới trong `frontend/s/res/`, vì thư mục này nằm trong `.gitignore`; thiếu bước này bản phát hành sẽ không có asset.

Khi đưa lên server thật có CDN phía trước, cần xóa cache các URL `/s/res/<MD5>` mới.

## 8. Chạy song song với việc sửa Phần A/B

Hai việc không dùng chung file. Tuy vậy, kiểm tra 10 của task cũ (`frontend/` 10.376 file, `s/res` 9.673) sẽ lệch đúng 47 file sau bước 5.1. Đó là thay đổi hợp lệ, phải ghi rõ trong báo cáo Phần A/B.

## 9. Dừng và hỏi khi

Kích thước file khác bảng; host chặn; SWF có nội dung lạ; file đích đã tồn tại; test cũ hỏng vì lý do ngoài mã hình; hoặc cần sửa file ngoài mục 4.

## 10. Rollback

1. DB: chạy lại phần `2331`/`2332` với giá trị ở 5.0. Bỏ dòng `apply` và seed mới, khôi phục `zzz_flash_asset_compat.sql`.
2. Code và nginx: `git restore` **đúng các file ở mục 4**, không restore cả thư mục.
3. Asset: xóa đúng các file có trong `logs/fix60_fetch.tsv`.
4. `make game up`.

## 11. Nội dung `RESULT_FIX60.md`

Giá trị Q1/Q2 đã dùng, bảng file kèm SHA-256, số request theo host, kết quả 2 HEAD, kết quả 7 kiểm tra kèm output, phần chưa thử trong game, và mọi sai khác so với kế hoạch.
