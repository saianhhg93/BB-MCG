# Phân tích & Đối chiếu 4 Nguồn Chính thức với Server `BB-MCG`

> **Ngày thực hiện:** 2026-12-24  
> **Đối chiếu baseline:** `HEAD = 1331adad00467011125a8fae17c05c4e8a76b118` (đã qua `FIX_51`).  
> **Công cụ:** `JPEXS Free Flash Decompiler v.26.6.0` + các công cụ Go thuần cô lập trong `temp/cn_research/tools/` (module `cnresearch`, không đụng vào code/DB server).  
> **Quy ước độ tin cậy:** `A` (trực tiếp trong client/XML/DB), `B` (web ghi rõ và tên khớp duy nhất 1 ID), `C` (chỉ có trên web, chưa gắn được ID), `D` (suy luận — không đưa vào Phase 1).

---

## 1. Tóm tắt

1. **Lezi CN đã lên `0.9.9a33.532`** (`16,914,349 B`, `86` bảng / `113,992` dòng `GameData.d`), mới hơn bản 20/12 (`531`, `+814 B`) và mới hơn Flash local `490` (`16,791,939 B`, `113,751` dòng) 42 minor build.
2. **Phát hiện nguồn Việt Nam chính thức sống (`s3-vuaphapthuat.goplay.vn` & `vuaphapthuat.go.vn`):** Tải được cả `ChFields.swf` VN chính thức (`590,956 B`, giải nén `2,720,689 B`), main SWF VN (`16,640,997 B`), và `85` trang/bài viết trên `vuaphapthuat.go.vn` (bài mới nhất tới **12/2026**).
3. **4399 CN** mở cổng portal & hướng dẫn (tới sự kiện **Giáng Sinh 2026**), nhưng link vào game bị chặn `robots.txt` / khóa đăng nhập. **Funmily TW/HK** đóng đăng nhập (`302` → `login.funmily.com`) và ngừng tin mới từ `2015-12-10`.
4. **Hiệu chuẩn tool đạt `40/40`** (`20/20` RPC + `20/20` ID ngẫu nhiên có seed `20261224` đối chiếu thẳng file `.as` & Postgres).
5. **Phát hiện lỗi WS/H5 thật trên BB-MCG:** `skillLearnByClient` là RPC kiểu **Responder** trên cả Lezi `532` và Flash `490`, nhưng hiện đang nằm trong `internal/infrastructure/rtmp/ws_notify_rpcs.go` (chặn `_result` trên H5).
6. **Xung đột Activity ID xác nhận trực tiếp:** Lezi `84` = `molitaojin` (*Đào Kim*), `85` = `mcadpanel` (*quảng cáo*), `86` = `shouwangzhengba` (*Thú Vương Tranh Bá*); BB-MCG đang dùng `84` = *Ma Pháp Chi Vương*, `85` = *Thành Phố Chìm Đắm*. **Không được ghi đè `84`/`85`.**
7. **29 RPC chỉ có trên Lezi `532`** (so với `local490_full`), thuộc 6 nhóm tính năng mới: `PetArenaKing`, `TreasureTaojin`, `AABBGuess`, `GHDS`, `JuHuaSuanLog`, `changeLock` (cộng `3` RPC confirm kết nghĩa trong `CallBack.as`).
8. **Bẫy ID `TBL_PLAN` (`Q1`):** Tiền tố `st=3-<id>` trong Lezi `TBL_PLAN` **không cùng không gian ID** với `item_id` của `TBL_ITEM_TEMPLATE` — cấm dùng tự động để sửa 1.277/1.287 túi Nhóm 8.
9. **Tìm thấy icon thiếu trên Lezi (`Q7`):** `icon/creature/NPC_CRE_500011.jpg` (`3060100500011`, MD5 `18743ca1b61b284c8a59990cfe55bc79`) trả `200 OK` trên Lezi, hiện chưa có ở local Flash.
10. **Q5 thuộc tính buff `41`/`42` xác nhận trực tiếp trong DB** (`27` dòng): `41` = ngăn chặn ST vật lý, `42` = ngăn chặn/hấp thu ST ma pháp.

---

## 2. Kết quả thu thập 4 nguồn

| Nguồn | URL chính | Trạng thái | Phiên bản / ngày mới nhất | Thu được | SHA-256 file chính | Giới hạn |
|---|---|---|---|---|---|---|
| **Lezi CN** | `http://ss.lezi.com/mc/s234/` & `http://ss.lezi.com/mc/6a41...` | `200 OK` (công khai) | `0.9.9a33.532` (`version.js=410`, SWF `2020/1/7`, `assets.txt=202308031500`) | Main SWF (`16,914,349 B`, giải nén `39,241,216 B`), `GameLoaders.swf`, `SideBar.swf`, `ChFields.swf` (`611,411 B`), `profile/*.xml`, `3,481` file `.as`, `86` bảng `GameData.d` (`113,992` dòng), `3` trang web | `864004edff8cd5edeabe300fcd51e39b206f1aced590cacbc35dd83d0fbe2078` | `SideBar.swf` ở `/mc/app/`, không có ở `/s234/`. `s.lezi.com` NXDOMAIN; `s235..s244` đều `404`. `GameData.staticinitializer` timeout AS3 nhưng đã xuất lossless qua `.pcode`. |
| **VPT VN (Web + CDN)** | `https://vuaphapthuat.go.vn/` & `https://s3-vuaphapthuat.goplay.vn/s/` | `200 OK` (công khai) | Bài viết tới **12/2026** (`11023.html`); CDN sống | Main SWF VN (`16,640,997 B`, giải nén `39,151,138 B`), `ChFields.swf` VN (`590,956 B`, giải nén `2,720,689 B`, `5.07 MB` AS3), `85` trang/bài `vuaphapthuat.go.vn` | Main: `5cdc28b0acbf2fdfd5544a809c90f8a7cdc00339e46242c03dbe3bcc6a333692` / ChFields: `51cd7fa446a5951931512fcdb3ea60df203608857806c21ecc49c15d379a352b` | `s/sv/profile/*` trên CDN trả `404`; `s/res/` root trả `5 B`. |
| **4399 CN** | `https://web.4399.com/mlxt/` | Portal `200 OK`; Game bị chặn `robots.txt` / đăng nhập | Live `S164`, sự kiện tới **2026-12-27** | `31` trang hướng dẫn/tin tức UTF-8 (gồm `a942162.html` công bố tỉ lệ cường hóa, `a1196818.html` tiến cấp cánh, `a1299135.html` Giáng Sinh 2026) | `1321c66683598afa013039aa9384f9ec5a144a823065400b66c863ed1a3cfd8f` | Không tải được SWF; `/stat/togame.php` bị `robots.txt` chặn khi probe (`ROBOTS_DISALLOW`). Bảng tỉ lệ trong `a942162.html` dạng ảnh, không có số dạng text. |
| **Funmily TW/HK** | `https://mc.funmily.com/` & `https://apps2.funmily.com/mc` | Portal `200 OK`; Launcher `302` → `login.funmily.com` | Ngừng tin từ **2015-12-10** | `20` trang portal/guide/mall cũ | `8aa596a4027ade5a0e06deba87e65815f1d7a042512cb9c4e42d9cbcf17e3c6a` | **BỊ KHÓA ĐĂNG NHẬP**, nội dung cũ hơn cả Flash `490`. |

**Wayback Machine:** Truy vấn CDX cho `vuaphapthuat.go.vn` và `vuaphapthuat.goplay.vn` trả **`HTTP 429`**, nhưng không ảnh hưởng vì `vuaphapthuat.go.vn` và CDN `s3-vuaphapthuat.goplay.vn` đều truy cập trực tiếp `200 OK`.

**Cơ chế giải mã SWF (xác nhận trực tiếp):** `GameLoaders.swf` → `DisplayLoader.as:43-47`:
```actionscript
while(_loc7_++ < _loc6_) { _loc3_ = _loc2_.readByte(); _loc5_.writeByte(_loc3_ ^ _loc7_ % 3); }
```
Giải mã khớp hoàn toàn `out[i] = in[i] ^ ((i+1) % 3)` cho cả Lezi `532`, VPT CDN và local `490`.

**Baseline cục bộ BB-MCG (đối chiếu trong `temp/cn_research/reports/versions.tsv`):**
- `frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027` (bản đang phục vụ Flash, đã vá `FIX_46–48`): `16,791,939 B`, SHA-256 `e4425e790de2c13d6365f47dffbf436407eec87f1dfafd3eb10a38d13ca4b6e6`.
- `frontend/s/6a41a5ba5c0006ab4e0c1321a2b05027` (bản cũ chưa vá): `16,703,697 B`, SHA-256 `02ff10acf66504d1f0b5ae336b34b7668f4b5f628d13f2fcee82ce2796771807`.
- `frontend/h5/assets/main/index.0323f.js`: `8,706,510 B`, SHA-256 `91f979b1378727132fdec56c919147331ba9da5c148255d2e3ebd4f5713022ea`.

---

## 3. Tính năng BB-MCG chưa có (Lezi `0.9.9a33.532` vs `BB-MCG`)

Chi tiết đầy đủ `1,174` RPC nằm tại `temp/cn_research/reports/rpc_diff.tsv` (`lezi_only_rpc = 29` khi đối chiếu `local490_full` — `1,138` file `.as`).

| Tính năng (gốc / Việt) | Nguồn & bằng chứng AS3 | RPC & kiểu gọi | Trạng thái BB-MCG | Flash 490 | H5 `0323f` | Rủi ro | Tin cậy |
|---|---|---|---|---|---|---|---|
| **兽王争霸 / Thú Vương Tranh Bá** (`PetArenaKing`, Activity `86`) | Lezi `PetArenaKingPanel.as`, `PetArenaKingRankPanel.as`, `AIConfPetArenaKingPanel.as` | **Responder:** `clearKingArenaCD`, `payKingTicket` / **Callback/Notify:** `addPetFightNumKing`, `getPetArenaKingConf`, `getPetArenaKingData`, `getPetArenaKingInfo`, `getPetArenaKingRank`, `getPetRankAwardKing`, `petArenaKingFight`, `petArenaKingTicket` | Chưa có | Không (cần SWF `532`) | Không | Cao | `A` |
| **魔力淘金 / Đào Kim Ma Lực** (`TreasureTaojin`, Activity `84` trên Lezi) | Lezi `TreasureTaojinPanel.as` | **Responder:** `initTreasureTaojin`, `initTreasureTaojinWithList` / **Callback/Notify:** `buyTreasureTaojinItem`, `buyTreasureTaojinItemWithDiscount`, `freshCharTreasureTaojin`, `freshCharTreasureTaojinSingle` | Chưa có (**xung đột ID `84`** với *Ma Pháp Chi Vương*) | Không | Không | Cao | `A` |
| **AABBGuess / Đoán Số** | Lezi `AABBGuessPanel.as` | **Responder:** `buyTimesAABBGuess` / **Callback/Notify:** `buyTimesAABBGuessAndStart`, `getAABBGuessData`, `getAABBGuessScore`, `submitAABBGuess`, `summerGameAABBGuess` | Chưa có | Không | Không | Trung bình | `A` |
| **GHDS / Mini-game mùa hè** | Lezi `GHDSPanel.as` | **Responder:** `buyTimesGHDS` / **Callback/Notify:** `clickGHDS`, `getGHDSData`, `getGHDSScore`, `summerGameGHDS` | Chưa có | Không | Không | Trung bình | `A` |
| **JuHuaSuanLog / Nhật ký Đặt Mua Đặc Quyền** | Lezi `JuHuaSuanLogPanel.as:166` | **Responder:** `getJuhuaSuanLogData` | Chưa có | Không | Không | Thấp | `A` |
| **EquipLock / Khóa trang bị (`changeLock`)** | Lezi `Slot.as:942` | **Responder:** `changeLock` | Chưa có | Không | Không | Thấp | `A` |
| **Confirm kết nghĩa** (3 RPC trong `CallBack.as`) | Lezi `CallBack.as:1478, 5616, 8765` | **Callback/Notify:** `acceptNewMemToBrother`, `disbandBrothers`, `becomeBrother` (tham số `true`/`false` từ `Alert.YES/NO`) | Đã có ở H5; kiểm tra lại nhánh Go | Có (qua Alert) | Có (`in_h5=true`) | Thấp | `A` |
| **Ẩn cánh (`setWingHide`)** | Lezi `CharactorPanel.as:4368, 4862` | **Responder:** `setWingHide(selected:Boolean)` → `onSetWingHide` | Chưa có (đã ghi ở `FIX_50` mục 4) | Có (client gọi sẵn) | Có | Thấp | `A` |
| **VIP Tẩy luyện Thần Khí (`showVipSuccinctPanel`)** | Lezi `CallBack.as:10821` | **Callback (server push):** `showVipSuccinctPanel(obj)` | H5 đã hỗ trợ; Flash `490` chưa có | Không | Có | Thấp | `A` |

**Lưu ý lỗi WS/H5 sẵn có (mức `A`):** `skillLearnByClient` được gọi kiểu **Responder** trên cả Lezi `532` và Flash `490`, nhưng hiện nằm trong `internal/infrastructure/rtmp/ws_notify_rpcs.go` (chặn `_result` trên WebSocket H5). Cần rà soát call-site H5 (`index.0323f.js` offset `4804653..4804862`) trước khi gỡ.

---

## 4. Chênh lệch dữ liệu XML và asset

### 4.1. Bảng `GameData.d` có thêm ID mới ở Lezi `532` so với local `490_sv` (`table_diff.tsv`)

| Chỉ số | Bảng | Lezi `532` | Local `490_sv` | Max ID (L / 490) | Chỉ có ở Lezi | Chỉ có ở 490 | Ghi chú |
|---:|---|---:|---:|---:|---:|---:|---|
| 12 | `TBL_CREATURE` | 2,017 | 2,016 | 2332 / 2330 | 2 | 1 | `2331`/`2332` = *Kim Lan Tinh Trạch* (`2060100100061`/`062`, icon `3060100500011`) |
| 14 | `TBL_CREATURE_SKILL` | 1,860 | 1,861 | 5170 / 5167 | 2 | 3 | Skill thú cưng mới |
| 19 | `TBL_EQUIPT_TEMPLATE` | 1,891 | 1,872 | 18141 / 2431 | 19 | 0 | Trang bị mới |
| 29 | `TBL_ITEM_TEMPLATE` | 6,537 | 6,468 | 7336 / 7247 | 89 | 20 | Vật phẩm/túi mới |
| 35 | `TBL_NPC` | 1,949 | 1,943 | 2618 / 2612 | 6 | 0 | NPC mới |
| 42 | `TBL_PLAN` | 31,828 | 31,630 | 41045 / 399216 | 228 | 30 | **Cảnh báo:** `st=3-<id>` không trùng `item_id` (xem Q1) |
| 45 | `TBL_QUEST` | 5,570 | 5,530 | 50816 / 50770 | 43 | 3 | Nhiệm vụ mới |
| 50 | `TBL_SCENEITEM_TEMPLATE` | 403 | 399 | 483 / 475 | 4 | 0 | Vật thể cảnh mới |
| 51 | `TBL_SHOP_SLOT` | 2,290 | 2,542 | 448719 / 1000000 | 96 | 348 | Local nhiều slot hơn do shop sandbox |
| 52 | `TBL_SKILL` | 4,936 | 4,923 | 72005 / 71079 | 16 | 3 | Không có cột hiệu ứng hình ảnh (`Q7`) |
| 59 | `TBL_059` | 484 | 472 | 542 / 530 | 12 | 0 | Bảng phụ |
| 66 | `TBL_BUFF` | 3,209 | 3,182 | 90016 / 90016 | 27 | 0 | Buff mới |
| 67 | `TBL_FEAST` | 38 | 32 | 38 / 35 | 6 | 0 | Lễ hội `8, 16, 34, 36, 37, 38` |
| 73 | `TBL_EQUIPT_SUIT` | 256 | 250 | 275 / 251 | 6 | 0 | Bộ trang bị mới |
| 74 | `TBL_ACHIEVEMENT` | 609 | 604 | 6444 / 6439 | 5 | 0 | Thành tựu mới |
| 75 | `TBL_ACHIEVEMENT_REQUIRE` | 744 | 739 | 7504 / 7504 | 5 | 0 | Điều kiện thành tựu |
| 86 | `TBL_FAIRY_TEMPALTE` | 23 | 17 | 23 / 17 | 6 | 0 | Tinh linh mới |
| 106 | `TBL_106` | 408 | 362 | 408 / 362 | 46 | 0 | Dữ liệu hệ thống phụ |
| 143 | `TBL_143` | 90 | 80 | 95 / 85 | 10 | 0 | Dữ liệu hệ thống phụ |

*(Các bảng `11, 33, 49, 58, 70, 83, 85, 88, 89, 94, 95, 97..99, 101, 113, 114, 115, 119, 120, 122..124, 126, 127, 129..133, 136, 137` có cùng số dòng; chênh `diff_content_same_id` chủ yếu do khác ngôn ngữ Trung ↔ Việt.)*

### 4.2. Xung đột Activity ID (`activity_ids.tsv`)

| ID | Lezi `532` (`ACTIVITY_STYLE_ARR`) | Local Flash `490` | BB-MCG DB (`data_tbl_activity`) | Cảnh báo |
|---:|---|---|---|---|
| 84 | `molitaojin` (*Đào Kim Ma Lực*) | *(không có)* | `Ma Pháp Chi Vương` (`enable=t, type=2, flag=50`) | **XUNG ĐỘT — cấm ghi đè** |
| 85 | `mcadpanel` (*quảng cáo ADPanel*) | *(không có)* | `Thành Phố Chìm Đắm` (`enable=t, type=2, flag=50`) | **XUNG ĐỘT — cấm ghi đè** |
| 86 | `shouwangzhengba` (*Thú Vương Tranh Bá*) | *(không có)* | *(chưa có)* | An toàn để dành cho Phase 2/3 |

### 4.3. Asset thiếu (`assets_missing.tsv`)

- `3060100500011` → `icon/creature/NPC_CRE_500011.jpg` (MD5 `18743ca1b61b284c8a59990cfe55bc79`): **Local Flash thiếu (`False`), Lezi trả `200 OK`!**
- `3060100500011` → `icon/creature/NPC_CRE_000011.jpg` (MD5 `9116be1c5787f0f815ed833babac70ea`): Có ở cả local Flash (`True`) và Lezi (`200 OK`).
- Các đường dẫn thử nghiệm `resource/creature/NPC_CRE_000061{,_NEW}.swf`, `062{,_NEW}.swf`, `icon/skill/ICON_SKI_000552/553/555.jpg`, `icon/buff/ICON_BUF_000188.jpg`, `icon/skill/ICON_SKI_180208/180212.jpg` đều trả `404` trên Lezi và thiếu trên local Flash (cần xác nhận tên file chuẩn từ `ResManager.getUrl` + `GamePredef.RES_URL_*`).

---

## 5. Thông tin từ website

Tổng cộng **`139` trang** (`85` VPT VN + `31` 4399 + `3` Lezi + `20` Funmily), lập chỉ mục tại `temp/cn_research/web_data/articles.jsonl` và **`206` thực thể trích xuất** tại `temp/cn_research/reports/web_entity_match.tsv` (**`8` `EXACT_1` mức `B`**, **`198` `NONE` mức `C`**).

### 5.1. Sự kiện
| Nguồn & ngày | URL | Nguyên văn (giữ gốc) | ID khớp | Tin cậy | Liên quan BB-MCG |
|---|---|---|---|---|---|
| 4399 (sự kiện **2026-12-24 → 2026-12-27**, `14:00-22:00`) | http://web.4399.com/mlxt/xwgg2/hdd/a1299135.html | `任务需要 5 个“圣诞精灵的祝福”...需要 30 颗圣诞果实` *(dịch máy: nhiệm vụ cần 5 Chúc Phúc Tinh Linh Giáng Sinh và 30 Quả Giáng Sinh)* | `5908` (`圣诞树精灵的祝福`), `5909` (`圣诞果实`), `2129` (`狂欢的雪人`) | `B` (`EXACT_1`) | Tham chiếu sự kiện Giáng Sinh (`ID 63`/`Feast`) |
| VPT VN (`VPT chính thức`, lịch sử) | https://vuaphapthuat.go.vn/bai-viet/huong-dan-tham-gia-su-kien-xe-hang/4188.html | `Khung bên phải sẽ hiển thị nội dung của sự kiện xe hàng nếu trống có nghĩa sự kiện chưa hoạt động` | `KHÔNG CÓ ID` | `C` | Liên quan UI sự kiện `SendCombine` (`ID 12`) / giỏ hàng |
| Lezi (2015-06-03, lịch sử) | https://mc.lezi.com/info.php?id=109944 | `秘境历险` — giới hạn mua tối đa 50 xúc xắc kết hợp cả 2 loại, chốt xếp hạng thứ Tư 24:00 | `STH` (`ID 59`) | `C` | Đã đối chiếu trong `_old/docs/recovery/secret-treasure-hunt-lezi-rules.md` |

### 5.2. Túi quà
- 4399 `a1299135.html` nhắc `圣诞打折自选包` (`6660`), nhưng bảng chi tiết vật phẩm bên trong HTML rỗng/dạng ảnh (`KHÔNG CÓ NGUỒN` — xem Q4).
- Không có bài viết web nào cung cấp tỉ lệ hay danh sách vật phẩm đầy đủ cho 1.277/1.287 túi Nhóm 8 (`Q1`).

### 5.3. Nhiệm vụ
- Các bài hướng dẫn `vuaphapthuat.go.vn` có nhắc chuỗi nhiệm vụ thăng cấp nghề và `Nhiệm Vụ Luyện Cấp` (ví dụ menu trên `cuong-hoa-hon-khi/6335.html`, `VPT chính thức`). Chưa thu được bảng điều kiện/ID mới ngoài `TBL_QUEST` trong SWF.

### 5.4. Pet
- 4399 `https://web.4399.com/mlxt/kstd/a1196822.html` (`宠物契约`) khớp chính xác **`4979`** (`契约之石`, mức `B`).
- Không có bài web nào xác nhận thông số pet `2331/2332` (*Kim Lan Tinh Trạch*).

### 5.5. Kỹ năng
- 4399 `https://web.4399.com/mlxt/kstd/a1196816.html` (`每日活动`) khớp chính xác `1397` (`微型雷达`) và `299` (`清心石`) (mức `B`).
- Không có nguồn web nào ghi số liệu cho skill `3191, 3984, 3990, 4894` (`Q5`) hay *Duy Trì Tín Ngưỡng* bản cường hóa (`Q6`).

### 5.6. Hệ thống tính năng
| Nguồn | URL | Nguyên văn | ID khớp | Tin cậy | Liên quan |
|---|---|---|---|---|---|
| 4399 (`翅膀进阶`) | https://web.4399.com/mlxt/kstd/a1196818.html | `使用"翅膀羽灵"可以获得进阶经验...如果勾选使用"灵片暴击符"则可以获得更多甚至暴击效果的经验` *(dịch máy: dùng Cánh Vũ Linh nhận Exp tiến cấp, tích Linh Phiến Bạo Kích Phù tăng/bạo kích Exp; dừng nâng hàng loạt khi hết 1 trong 2; cấp 5 & 10 đổi hình cánh cam)* | `3627`, `3628` | `B` (`EXACT_1`) | Khớp `FIX_50` mục 9 & `Q8` |
| VPT VN (`VPT chính thức`) | https://vuaphapthuat.go.vn/bai-viet/cuong-hoa-hon-khi/6335.html | Tiêu đề `Cường Hóa`, mục phiên bản `HỒN KHÍ VƯƠNG TỘC` | `KHÔNG CÓ ID` | `C` | Tham chiếu thuật ngữ Việt hóa |

### 5.7. Bảng thuật ngữ Việt hóa (`temp/cn_research/reports/vi_glossary.tsv`)
- Đã đối chiếu 22 ID mục tiêu của `Q2–Q6` & `FIX_46–49` giữa tên gốc CN (Lezi `532`) và tên tiếng Việt hiện có trong DB BB-MCG. Tất cả 22 mục đề xuất **`GIỮ`** (không phát hiện bài VPT chính thức nào yêu cầu đổi tên; riêng `ChFields.swf` VN chính thức `51cd7fa4...` cần giữ làm nguồn kiểm chứng khi Việt hóa Phase 3).

---

## 6. Trả lời câu hỏi mở Q1–Q11

Bản đầy đủ lưu tại `temp/cn_research/reports/open_questions.md`. Tóm tắt:
- **Q1 (1.287 túi Nhóm 8):** `CHƯA ĐỦ NGUỒN` — phát hiện `TBL_PLAN st=3-<id>` **khác không gian ID** với `TBL_ITEM_TEMPLATE`, cấm ánh xạ tự động.
- **Q2 (Điểm Anh Linh `4591, 4592, 5307, 5907, 4167..4171`):** `KHÔNG CÓ NGUỒN`.
- **Q3 (Triệu Hồn Thạch `4059`):** `KHÔNG CÓ NGUỒN` (mã `591` vẫn là suy luận `D`).
- **Q4 (`FIX_46` mục 9 & 14):** `KHÔNG CÓ NGUỒN` bảng phân bố chi tiết.
- **Q5 (Skills `3191, 3984, 3990, 4894`; buff `prop=41/42`; items `1976..1533`):** Skills & items `KHÔNG CÓ NGUỒN`. **Thuộc tính buff `41`/`42` = `CÓ NGUỒN` (`A`, 27 dòng DB):** `41` = ngăn ST vật lý, `42` = ngăn/hấp thu ST ma pháp.
- **Q6 (*Duy Trì Tín Ngưỡng*):** `KHÔNG CÓ NGUỒN` con số %.
- **Q7 (Hiệu ứng skill & icon thiếu):** Hiệu ứng skill `KHÔNG CÓ NGUỒN` (Lezi `532` `TBL_SKILL` không có cột hiệu ứng). Icon `3060100500011` (`NPC_CRE_500011.jpg`) = **`CÓ NGUỒN` (`A`, Lezi `200 OK`)**.
- **Q8 (`Cánh Ánh Sáng` Exp, cánh cấp 10, `setWingHide`):** Exp & 3 mã cấp 10 `KHÔNG CÓ NGUỒN`. **`setWingHide` = `CÓ NGUỒN` (`A`, `CharactorPanel.as:4368`, Responder)**; 4 mã cấp 5 khớp `WingFuncPanel.as:266`.
- **Q9 (`SPIRITUALITY_COST` & Thần Khí):** **`SPIRITUALITY_COST` = `CÓ NGUỒN` (`A`, `GamePredef.as:3516`)** và cách nhân `MW_TRANS_COST_RATE` ở `EquiptFuncPanel.as:8050`. `showVipSuccinctPanel` có ở Lezi `CallBack.as:10821`.
- **Q10 (`exchange.go` / `resolve.go`):** Code đã đọc `data_tbl_recycling` (`322` dòng khớp `tbl_115.json` Lezi `532`!) và `MysSil` (`tbl_123.json`, `720` dòng). Chỉ còn `resolveRuneExpPerItem = 1` là **`KHÔNG CÓ NGUỒN`**.
- **Q11 (`ACTIVITIES_AUDIT.md`):** Phần lớn lỗi nghiêm trọng của ngày 18/12 đã được sửa trong `FIX_26`–`FIX_31C`; chỉ còn các tính năng mới của Lezi `532` (`84/86`, `AABBGuess`, `GHDS`, `JuHuaSuanLog`) chưa có.

---

## 7. Khác biệt so với bản 20/12 (`f8594b83`)

- **Phiên bản Lezi:** tăng từ `0.9.9a33.531` (`16,913,535 B`) → **`0.9.9a33.532`** (`16,914,349 B`, **`+814 B`**).
- **Phát hiện nguồn mới chưa có trong bản 20/12:** `s3-vuaphapthuat.goplay.vn` phục vụ công khai cả main SWF VN lẫn `ChFields.swf` VN chính thức, và `vuaphapthuat.go.vn` đang sống (tới 12/2026).
- **Phát hiện mới về lỗi BB-MCG:** `skillLearnByClient` (`Responder`) nằm trong `ws_notify_rpcs.go`; `NPC_CRE_500011.jpg` có trên Lezi (`200 OK`); bẫy trùng ID `TBL_PLAN st=3-<id>`.
- **Đã được giải quyết từ sau bản 20/12 (`FIX_36`–`FIX_51`):** `PetSpecialView` (`FIX_33/49`), `EmployePanel`, `Hồn Khí` (`FIX_36/49`), `Cánh` 9 tab cải tạo (`FIX_50`), `Chế tạo` 6 tab + `Thần khí` + `Ấn thạch` + `Buff dedup` (`FIX_51`), `2331/2332` `Kim Lan Tinh Trạch` tạm dùng hình `Lôi Lân Ảnh` (`FIX_49`).

---

## 8. Những gì không xác minh được

- Nội dung SWF & `GameData` của **4399 CN** và **Funmily TW/HK** (bị khóa đăng nhập / `robots.txt`).
- Bảng tỉ lệ trong bài công bố của 4399 (`a942162.html`) do là hình ảnh, không có số dạng text.
- Dữ liệu lịch sử qua **Wayback Machine CDX** (`HTTP 429`).
- Nội dung thật của các túi Nhóm 8 (`Q1`), điểm Anh Linh (`Q2`), quái của `4059` (`Q3`), tỉ lệ/lượng của `Q4`–`Q6`, mã hiệu ứng skill (`Q7`), Exp Cánh Ánh Sáng & 3 mã cấp 10 (`Q8`), tỉ lệ `runeExp` khi phân giải Mật Bảo (`Q10`).
- Đường dẫn logic chính xác (nếu khác tên thử nghiệm) của model `2060100100061/062` và 6 icon buff `4140200100552/553/555`, `4140200200188`, `4140200180208`, `4140200180212`.
