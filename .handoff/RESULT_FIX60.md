# BÁO CÁO KẾT QUẢ `FIX_60`: Đồng bộ asset Flash còn thiếu

**Ngày thực hiện:** 2026-12-25  
**Nền (`HEAD`):** `05d3b461535be860296880226b5103d9a82b4e69`  
**Trạng thái:** Đã hoàn tất mục 5.0 → mục 7; **KHÔNG `git add`, KHÔNG `git commit`, KHÔNG `git push`** (chờ Claude nghiệm thu và người dùng thử trong game).

## 1. Quyết định đã áp dụng

| # | Quyết định | Giá trị |
|---|---|---|
| `Q1` | Tải thêm 4 file `.swf` thường của Tinh Linh `19–22` (bảng 3.2, 736.788 byte) và thực hiện mục 5.2 | **Có** |
| `Q2` | Sửa `docker/nginx/rtmp.conf` bỏ `always` ở `Cache-Control` cho `/s/res/` và `/s/sv/res/` (mục 5.3) | **Có** |

## 2. Số request theo host

| Host | GET | Retry | Bị chặn (`403`/`429`) | HEAD (§3.3) |
|---|---:|---:|---|---:|
| `VPT` (`https://s3-vuaphapthuat.goplay.vn/s/res/`) | 38 | 0 | `false` | 1 |
| `Lezi` (`http://ss.lezi.com/mc/res/`) | 9 | 0 | `false` | 1 |
| **Tổng** | **47** | **0** | **Không** | **2** |

## 3. Kết quả 2 HEAD cho `icon/creature/NPC_FUNC_100110.swf` (`6798ca54bf11a23671fed95526db22e4`)

Log riêng: `logs/fix60_head_100110.tsv` (không ghi vào `animations_head_log.tsv`; không tải file).

| Host | URL | HTTP Status | `Content-Length` | Thời gian (UTC) |
|---|---|---:|---:|---|
| `Lezi` | `http://ss.lezi.com/mc/res/6798ca54bf11a23671fed95526db22e4` | **404** | 237 | `2026-12-25T11:34:26Z` |
| `VPT` | `https://s3-vuaphapthuat.goplay.vn/s/res/6798ca54bf11a23671fed95526db22e4` | **404** | -1 | `2026-12-25T11:34:27Z` |

Cả hai CDN đều trả `404` cho `NPC_FUNC_100110.swf` (creature `1484` Vua Gà Tây).

## 4. Bảng 47 file đã tải, xác thực và chép vào `frontend/s/res/`

Nguồn log: `logs/fix60_fetch.tsv`. Tất cả 19 SWF đều giải nén `CWS` khớp độ dài header và không có token gọi ra ngoài (`urlrequest`, `externalinterface`, `loadbytes`, `navigatetourl`, `http`) mới so với SWF tham chiếu trong kho. Tất cả 28 ảnh đều giải mã hợp lệ và khớp kích thước icon cùng nhóm (`50x50` cho creature, `32x32` cho skill/item/equip).

| # | Đường dẫn gốc | MD5 trên đĩa | Host | Byte | SHA-256 | Sig | Size | Verdict |
|---:|---|---|---|---:|---|---|---|---|
| 1 | `resource/creature/NPC_CRE_100061.swf` | `fa773ce8402653ffeefd7f3f21d9f932` | VPT | 1180838 | `990cbf7822adfaa8042b9460941a43ca46500a7d15f1743259a11734d62aa9c7` | CWS | - | OK |
| 2 | `resource/creature/NPC_CRE_100061.swf_NEW.swf` | `1c3a37e7f171b9f004db28dcbe9e1768` | VPT | 1031065 | `e8f2f78919bbd58648105c21b5edcc0c0ee71650d17f0132cde1d7f8cb07f0b3` | CWS | - | OK |
| 3 | `resource/creature/NPC_CRE_100062.swf` | `5779768e95103cf7037a140b059f2cfa` | VPT | 3950707 | `87b0b2e72e09679bf82ee7a4754a799c03a8f77f52fa60ff1f938e6baf550f57` | CWS | - | OK |
| 4 | `resource/creature/NPC_CRE_100062.swf_NEW.swf` | `c6110b52200cce0e91443a350009331a` | VPT | 3822438 | `a84ab883fb88bf6b36c175a5812bc96fce965cf638f6277f8abc9f4215891d35` | CWS | - | OK |
| 5 | `icon/creature/NPC_CRE_500011.jpg` | `18743ca1b61b284c8a59990cfe55bc79` | VPT | 8668 | `e14bcf2a06bac12a564f3164a8b5408c5e854fc1631a29ded5670bcdf578383d` | PNG | 50x50 | OK |
| 6 | `resource/creature/NPC_CRE_200269.swf_NEW.swf` | `067997f88339dd9b7c8500afc13602b4` | VPT | 557859 | `c94687db5bac243a0b4daa7297c0113eaad52d430c645848eeebd1644f05ac31` | CWS | - | OK |
| 7 | `resource/creature/NPC_CRE_200270.swf_NEW.swf` | `d6b92e7579058f6e0e488df369df161e` | VPT | 573272 | `d2795701a8373cdea9f6c8ff727cd570d32e7fb411d977a4f3f3303d168ce909` | CWS | - | OK |
| 8 | `resource/creature/NPC_CRE_200271.swf_NEW.swf` | `3e9bc0d7f7961aa1791f2354315ff9fe` | Lezi | 503316 | `d19018ca5a937090c7f21d5f2a5ce71662714cb53bcfe0acc4595bc063ce8afb` | CWS | - | OK |
| 9 | `resource/creature/NPC_CRE_200272.swf_NEW.swf` | `c586d116fcc25109fb449c13fdc36314` | Lezi | 542676 | `80fd5bb5bdd0047ab696a6ebfbc27f2ffbf1e2c684ec779d94003e1120ad6a3b` | CWS | - | OK |
| 10 | `resource/creature/NPC_CRE_200275.swf_NEW.swf` | `307fc309d35d6462aafadd05685a8161` | Lezi | 369043 | `158dbc3bf13ce1111340495536132e2706dcfb5fcc2e06d5ec1186acf2fdf530` | CWS | - | OK |
| 11 | `resource/creature/NPC_CRE_200276.swf_NEW.swf` | `7fb179ae08555716f0e39042808e6d00` | Lezi | 410190 | `9e30d489b002b8e95a99ed467086e1fe24204cb359c59fd18e1de6b1848db2ba` | CWS | - | OK |
| 12 | `resource/equip/EQUIP_FLY_000045.swf_NEW.swf` | `6cf5426a37b24d155e595b122ee43c14` | VPT | 805361 | `b3d81d5a4afec39cfe7ee28c013a79a55016af0c8270ce623b632ea8a5cec667` | CWS | - | OK |
| 13 | `resource/creature/NPC_CRE_300019.swf_NEW.swf` | `8971475637708e4b514720c34f49b1ec` | VPT | 100057 | `1abbdac60c6483f0ad0ac114f5feb23f4dfbf9b4854c8ce7a7b1001065310aaa` | CWS | - | OK |
| 14 | `resource/creature/NPC_CRE_300020.swf_NEW.swf` | `2d787a94c3ca8b461df357084ab3bffb` | VPT | 89693 | `c09a5f06c681ed6384a3e5a7d3e8bc69ca9f4c5abfb6a032fe4f065ca7180568` | CWS | - | OK |
| 15 | `resource/creature/NPC_CRE_300021.swf_NEW.swf` | `d6a040045bd7dbb6e8973775fe8dff0e` | VPT | 75496 | `19cd6ac3f21a582e24b1970f5fe056ba558760c2992203fbbba7d5d348090b9f` | CWS | - | OK |
| 16 | `resource/creature/NPC_CRE_300022.swf_NEW.swf` | `a296f84db0a3be969eec8c56033c5bb6` | Lezi | 99339 | `1c43e3701b5c6029151589f5031dd9b238cb746dd9a7884283532199e6e9e79f` | CWS | - | OK |
| 17 | `icon/skill/SKILL_NORMAL_100552.png` | `aec997f03e99320ab6a3aca9a21c21f5` | VPT | 4245 | `344140bd6085c5017684dd070f2ef9b6400839956e9d8576179d1c70c692d46c` | PNG | 32x32 | OK |
| 18 | `icon/skill/SKILL_NORMAL_100553.png` | `a61d2a7e16e46ec529fe7ac9bc650f37` | VPT | 3505 | `34e90c5c73e71667e08e98bed134b4e7bba1c466ba0917066337961b3fb3a3f1` | PNG | 32x32 | OK |
| 19 | `icon/skill/SKILL_NORMAL_100555.png` | `083ad47605ce8c3325d9cc51a01850c8` | VPT | 4038 | `95c7b22c3bd65962e9f49b4ee57d478a3aa5ca54ca94acf7f1012e26dc72a151` | PNG | 32x32 | OK |
| 20 | `icon/item/ITEM_NORMAL_600327.png` | `6136555ee4818d935e41014c212254c0` | VPT | 3591 | `4d46c3f59e4a366d1b9f16aa331fe337fefb10a8afde08323dceed4bb405607f` | PNG | 32x32 | OK |
| 21 | `icon/item/ITEM_NORMAL_600328.png` | `cda07ae900b7fa456c27b67991e2bccf` | VPT | 5131 | `11bedf27c10670bb9fbc9dd94c37ac94c9f15268450c7fed131d35852e6cc35f` | PNG | 32x32 | OK |
| 22 | `icon/item/ITEM_NORMAL_600329.png` | `08b35279e725739f1462a3e0cf805c9d` | VPT | 3572 | `a3333fe54c991f8ed29dc7472c6f4c9097463064655e66df9e641094639d94a3` | PNG | 32x32 | OK |
| 23 | `icon/item/ITEM_NORMAL_600330.png` | `ffba84ce7cefec2209cf01236e005aa4` | VPT | 3823 | `ffe39ec4bdde8ba3086fc868206b932836e2bde7346f661aea2dea1bd4439ed6` | PNG | 32x32 | OK |
| 24 | `icon/item/ITEM_NORMAL_600331.png` | `30ada6bba880b26a3af1f1a8ab717669` | VPT | 3362 | `b116495a7698fe6ae981144f808e9d7801ae2317c219712c37fd5e53e5137be7` | PNG | 32x32 | OK |
| 25 | `icon/item/ITEM_NORMAL_600332.png` | `d258349389c35901ba110d5632cba6b9` | VPT | 5890 | `e8fe7389d8b636884e44e639c1b7a8552575c1d99c5ffc6ee5421cc62dd60a6c` | PNG | 32x32 | OK |
| 26 | `icon/item/ITEM_NORMAL_600333.png` | `5a48690eb15e653859a64947143d8e40` | Lezi | 4844 | `c1766f024440b9a4f283c3e99a668ec61f05b863ea090de9d425cce537fe7a39` | PNG | 32x32 | OK |
| 27 | `icon/item/ITEM_NORMAL_600931.png` | `d52b9da544907b105f04d595afd3e3d6` | VPT | 5458 | `722769646480aabab83126363beed4c52765657ad69ea6bb277076c754337fae` | PNG | 32x32 | OK |
| 28 | `icon/equip/EQUIP_NORMAL_600405.png` | `29eec495aad6ad24ee58fb2cfb0bc9a1` | VPT | 5034 | `fe8f0cc637439ba7ae78df0a41ef206b7266e3425c7e78a5ddfdadd4bc16c86c` | PNG | 32x32 | OK |
| 29 | `icon/equip/EQUIP_NORMAL_600406.png` | `0a14ad1ee68e1d24eafdc5e38aa0b4d2` | VPT | 4105 | `824633d4dfded479a5f97ea9b2fbddf7c858885bce653748b5621e41f8354614` | PNG | 32x32 | OK |
| 30 | `icon/equip/EQUIP_NORMAL_600408.png` | `a9424e50a381ae16af3061ed39abfec3` | Lezi | 5531 | `80439166f9d13ce2ded32ecf75cae6ddd80477c96738b92344621fad6d6524d9` | PNG | 32x32 | OK |
| 31 | `icon/equip/EQUIP_NORMAL_600600.png` | `2e1432d385397e7b94a62add891eaec7` | Lezi | 5743 | `673624700c2b128f189f390f3e46624b0084bd9490821d799e3106d1285c6670` | PNG | 32x32 | OK |
| 32 | `icon/equip/EQUIP_NORMAL_600602.png` | `5a2ea185343351d075f17548096d6b5f` | VPT | 3859 | `815b5add107589d72e05f49db02f6d5bf9f87f92f6c15f42c7f15ed7b0296e5d` | PNG | 32x32 | OK |
| 33 | `icon/equip/EQUIP_NORMAL_600603.png` | `aff90bd8938f9ccaf4e490e95a1e0ea8` | VPT | 3821 | `9edd2cb70ab4790aed31852d12a0cbd90810597fd0899a955a4d6288046e41bf` | PNG | 32x32 | OK |
| 34 | `icon/equip/EQUIP_NORMAL_600604.png` | `b8666605f63bd8623214df3fe472482b` | VPT | 3832 | `e43783c1e27a9de3349107ebe4964e4fed1b947d0d3b5f3a630759c4fd1f6416` | PNG | 32x32 | OK |
| 35 | `icon/equip/EQUIP_NORMAL_600605.png` | `327d5745c46cc8cac17b7b487893aefb` | VPT | 3828 | `05a388730dbf7f45f87acc685e70a92e25e5836e26e1eded19cbc139ce8d806b` | PNG | 32x32 | OK |
| 36 | `icon/equip/EQUIP_NORMAL_600606.png` | `5aae689cb95a9b2900b43edb7e745c4a` | VPT | 3427 | `c9547d335f5dc9307b3e5f5870d29c7985111fc200bd3671e7d42b90dc14c92e` | PNG | 32x32 | OK |
| 37 | `icon/equip/EQUIP_NORMAL_600607.png` | `ac135355333fa0c7aedcd7b4b1acc0ee` | VPT | 3964 | `b0da15ed8da0bf523bd1286fb2fd90583d0776f3a0398576c810a45d90db3001` | PNG | 32x32 | OK |
| 38 | `icon/equip/EQUIP_NORMAL_600608.png` | `dce3bc9c0212b566c6218a5e9abe7fde` | VPT | 3719 | `9160c85fbcbcc56d72ab23615eea4dc8bc48f9eb0e9472485662c894b8250a44` | PNG | 32x32 | OK |
| 39 | `icon/equip/EQUIP_NORMAL_600609.png` | `f5c758dcbf3019e2b3fddaa108bb8c17` | VPT | 3713 | `f7a6df94562369e1f0da3ea66d9af5ba7933b526ef7308ba1b2dcbdeb95cea20` | PNG | 32x32 | OK |
| 40 | `icon/equip/EQUIP_NORMAL_600610.png` | `3d0119ebd670b45f590ed30019c154dc` | VPT | 4100 | `82eb0c07c59f29311cf008d6313d5fb4610e0b26596560662e1820f9c13d56e8` | PNG | 32x32 | OK |
| 41 | `icon/equip/EQUIP_NORMAL_600611.png` | `1e2c53447d62893fb1a0e9b8338285bc` | VPT | 2993 | `c9059a837bd1853b77cd9d725cc7c6ed38ad4e5562b1ea4117782276cf226518` | PNG | 32x32 | OK |
| 42 | `icon/equip/EQUIP_NORMAL_600612.png` | `35482d1e49709cc425e9a6af38ad7161` | VPT | 3078 | `09c90f81ae72a22a4aca4fe76141e457ae3c846ae3382da3c44aa64815df7491` | PNG | 32x32 | OK |
| 43 | `icon/equip/EQUIP_NORMAL_600613.png` | `1199aa0fb857141a7582d79a434def86` | VPT | 3759 | `2bd304985d54b08bdd078242fe5bc24e6cfad4dcb356fa6f56afea936480fd8e` | PNG | 32x32 | OK |
| 44 | `resource/creature/NPC_CRE_300019.swf` | `ca977b7597ab7d66039737ed23584f2b` | VPT | 145571 | `448bc2d212959633689bf6e2dfc52e191883c94dc345969b718eb0acd96c2c49` | CWS | - | OK |
| 45 | `resource/creature/NPC_CRE_300020.swf` | `eaf69ee5510ed5bf6e01162403afc1fa` | VPT | 191318 | `7a55b3ec4fa73e2aef5d804ebcb53c1f38ab2a11de7ddfea19a0a47d8bfb0ccf` | CWS | - | OK |
| 46 | `resource/creature/NPC_CRE_300021.swf` | `12602ba04010515e2dcd474518462a13` | VPT | 202071 | `7662147d9b6aacac9d43bc6ece2dcc58b4a11ce1f0a8bfee96c2c3d7514acb68` | CWS | - | OK |
| 47 | `resource/creature/NPC_CRE_300022.swf` | `c9df55cde02f2eb9d078849dcc24e8fe` | Lezi | 197828 | `6fe0bae1e81541dd4bddc5e5d292282ca02f891f9f3a5122848313fc4baffa43` | CWS | - | OK |

## 5. Kết quả 7 kiểm tra (mục 6)

| # | Kiểm tra | Kết quả | Bằng chứng / Output |
|---:|---|---|---|
| 1 | Số file kho & toàn vẹn baseline | **ĐẠT** | `RES_COUNT=9720 (want 9720)`; `BASELINE_CHECK: checked=9673 missing=0 changed=0` |
| 2 | `logs/fix60_fetch.tsv` | **ĐẠT** | `FETCH_ROWS=47 NON_OK=0`; `VPT: requests=38 retries=0 blocked=false`; `Lezi: requests=9 retries=0 blocked=false` |
| 3 | Edge cục bộ `http://127.0.0.1:8888/s/res/<MD5>` & 404 cache | **ĐẠT** | `EDGE_47_CHECK: tested=47 failed=0` (47/47 HTTP `200`, đúng byte, có `immutable`). Kiểm tra 404 trên cả `/s/res/` và `/s/sv/res/`: `HTTP/1.1 404 Not Found`, **không có** `Cache-Control`, giữ `Access-Control-Allow-Origin: *`. |
| 4 | DB (`2331`/`2332`, idempotent 2×, mô phỏng cài mới) | **ĐẠT** | Run 1: `UPDATE 1` / `UPDATE 1` → `2331: 2060100100061 / 3060100500011`, `2332: 2060100100062 / 3060100500011`. Run 2: `UPDATE 0` / `UPDATE 0`. Mô phỏng cài mới (`FIX_49` → `FIX_60` → `zzz_flash_asset_compat.sql`) trong `BEGIN ... ROLLBACK`: `2331: 2060100100061 / 3060100500011`, `2332: 2060100100062 / 3060100500011`. |
| 5 | Quét lại mã DB (`logs/fix60_check5_db_scan.txt`) | **ĐẠT** | `creature.res_code`: 369/369 (`missing=0`); `npc.res_code`: 487/487 (`missing=0`); `equipt_template.res_code_male`: 209/209 (`missing=0`); `res_code_female`: 211/211 (`missing=0`); `mount_dress.res_code`: 18/18 (`missing=0`); `prs_show.res_code`: 19/19 (`missing=0`); `deco_show.res_code1`: 19/19 (`missing=0`); `deco_show.res_code6`: 8/8 (`missing=0`). Icon còn thiếu đúng 8 mã liệt kê: `SKILL_NORMAL_000000`, `SKILL_NORMAL_180208`, `SKILL_NORMAL_180212`, `SKILL_NORMAL_200188`, `ITEM_NORMAL_990001`, `NPC_CRE_001129`, `NPC_FUNC_100096`, `NPC_FUNC_100110` (+ sentinel `-1`). |
| 6 | Go (`gofmt`, `go vet`, `go test`, `go test -race`) với `GOARCH=amd64` | **ĐẠT** | `GOFMT_OK`, `GOVET_OK`, `GOTEST_OK` (`go test -p 4 -count=1 ./...`), `GORACE_OK` (`CGO_ENABLED=1 go test -race -count=1` cho `fairy`, `handlers/fairy`, `pet`, `combat` — 0 data race). |
| 7 | `git status --short` & `--ignored frontend/s/res` | **ĐẠT** | Chỉ có file mục 4 (`docker/nginx/rtmp.conf`, `docs/CHANGELOG_FIXES.md`, `docs/FIX_60_FLASH_ASSET_SYNC.md`, `docs/memory/{fairy,pet}-system.md`, `internal/application/fairy/guard.go`, `internal/presentation/rtmp/handlers/fairy/fix57_guard_test.go`, `internal/testsupport/petseed/data/special.txt`, `supabase/seeds/{auto_apply_seeds.txt,zzz_fix60_kim_lan_models.sql,zzz_flash_asset_compat.sql}`) + `.handoff/` và 2 file `docs/research/` có sẵn. `git status --short --ignored frontend/s/res`: đúng **`47`** dòng. |

## 6. Thử trong game (người dùng làm, chưa đánh dấu)

Xóa cache trình duyệt/Flash trước khi thử.

| Hạng mục | Thao tác | Flash | H5 |
|---|---|---|---|
| Thời trang `2434`, `2437`, `2438` | Mặc, cả nam và nữ: bảng nhân vật, trên map, trong trận | ☐ | ☐ |
| Phi hành `2436` | Bay, đáp, người khác nhìn thấy | ☐ | ☐ |
| Kim Lan `2331`, `2332` | Đi theo, trong trận, tiến hóa, icon | ☐ | ☐ |
| Tinh Linh 19–22 | Bảng quản lý, ngoại hình, hộ vệ trên map | ☐ | ☐ |
| Icon | Buff `3438`, `3441`, `3444`; vật phẩm `7275`, `7280`, `7325`; ấn `18130`–`18141` | ☐ | ☐ |

## 7. Sai khác nhỏ so với kế hoạch

1. **`validate.go` của `cnr_assetfetch`:**
   - Lần chạy đầu phát hiện `icon/creature/NPC_CRE_500011.jpg` có magic bytes **PNG** (`89 50 4e 47...`) nằm trong tên `.jpg` (giống hệt `icon/creature/NPC_CRE_500010.jpg` sẵn có trong kho) nên `image/jpeg` từ chối; đã đổi sang `image.Decode` để giải mã đúng định dạng thực và ghi `signature=PNG`.
   - Phạm vi dò icon tham chiếu `ITEM_NORMAL_` ban đầu (`600325..600300`) chưa có file nào trong kho; đã mở rộng xuống `600001` (khớp `ITEM_NORMAL_600131.png`).
   - Đã thêm cờ `-offline` để xác thực lại và chép từ `temp/fix60_assets/` mà **không gửi thêm bất kỳ request mạng nào**.
2. **`go test -race`:** cần đặt thêm `$env:CGO_ENABLED='1'` (MinGW `gcc` có sẵn trên máy) thì mới chạy được `-race`.
3. **Khởi động lại `mcgame-server`:** chạy `docker compose --env-file docker/.env -f docker/docker-compose.yml up -d --build mcgame-server` trực tiếp vì `sh` không có trong PATH của PowerShell 5.1 trên Windows. Container `mcgame-server` đã build lại và `Up` (cùng `mcgame-rtmp-edge`, `mcgame-dashboard`, `mcgame-redis`, `supabase-db`).
4. **Không sửa** `docs/research/`, `temp/cn_research/reports/`, `.handoff/RESULT_ANIMATION_AND_SYSTEMS.md`, `animations_head_log.tsv`, `supabase/seeds/zzz_fix49_special_pets_and_visual_effects.sql`.
