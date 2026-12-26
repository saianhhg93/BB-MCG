# Hồ sơ Danh mục & Đối chiếu Animation / Asset (`BB-MCG`)

> **Commit nền (`HEAD`):** `05d3b461535be860296880226b5103d9a82b4e69` (sau `FIX_59`)  
> **Ngày cập nhật (sau review):** `2026-12-25` (sửa toàn bộ mục A1–A9 từ `REVIEW_ANIMATION_AND_SYSTEMS.md`, hoàn toàn offline)  
> **Phương pháp:** Chỉ quét offline (DB read-only, SWF/XML/AS3, cache H5 cục bộ) và `HEAD` (tuyệt đối không tải SWF/PNG/atlas, không gửi request `/assets/` qua `localhost`/`mcgame-rtmp-edge`).  
> **Chi tiết đầy đủ dạng bảng (TSV, UTF-8 không BOM):**
> - [animations_character.tsv](../../temp/cn_research/reports/animations_character.tsv) (`575` dòng)
> - [animations_wing.tsv](../../temp/cn_research/reports/animations_wing.tsv) (`119` dòng)
> - [animations_deco.tsv](../../temp/cn_research/reports/animations_deco.tsv) (`64` dòng)
> - [animations_mount_fly.tsv](../../temp/cn_research/reports/animations_mount_fly.tsv) (`73` dòng)
> - [animations_creature.tsv](../../temp/cn_research/reports/animations_creature.tsv) (`977` dòng)
> - [animations_effect.tsv](../../temp/cn_research/reports/animations_effect.tsv) (`270` dòng)
> - [animations_icon.tsv](../../temp/cn_research/reports/animations_icon.tsv) (`5,760` dòng)
> - [animations_head_log.tsv](../../temp/cn_research/reports/animations_head_log.tsv) (`3,512` dòng quét chính: H5 `500`, VPT `1,506`, Lezi `1,506`; cộng `10` HEAD hiệu chuẩn trên mỗi host — riêng H5 tổng **`510`** HEAD)

---

## 1. Kết luận và số liệu chính

1. **Tổng danh mục `assetcat`:** **`8,436`** mã (gồm `7,838` mã trong 7 TSV chính; phần còn lại là âm thanh/scene/tile/emotion đã loại khỏi bảng animation).
2. **Đối chiếu ngược kho Flash cục bộ (`frontend/s/res/`):** **`8,970 / 9,673`** file được giải mã ra tên gốc từ 49 cặp `(root, word1, word2, ext)` (`703` file chưa nhận diện).
3. **Cache H5 (`mcgame-rtmp-edge:/var/cache/nginx/h5_assets`):** **`4,575`** mục = **`4,074` HTTP `200`** + **`501` HTTP `404`**.
   - `creature/index.json?r=9`: khóa `new` có **`642`** model (không gồm bản `plain`).
   - `effect/index.json`: khóa `codes` có **`300`** mục (`{code: {name, frames, loop, w, h, atlasKB}}`), khóa `skipped` có **`5`** mục.
4. **Kiểm tra mốc §2.6 (offline, DB read-only):** Đạt **`13/13` khớp tuyệt đối** (bao gồm `forceIcon=true` cho `data_tbl_creature.icon_code` ID `1484` *Vua Gà Tây* = `2060090100110`).
5. **Kết quả `HEAD` chính xác (chỉ tính biến thể bắt buộc — A1):**
   - **`CHỈ_CÓ_CDN` = `138` mã** (đã sửa từ số sai cũ `772` do tính lẫn biến thể không bắt buộc): **`119` icon**, **`12` creature**, **`6` character**, **`1` phi hành**.
   - **Kim Lan `100061`/`100062`** (cả `.swf` lẫn `_NEW.swf`) và **icon `500011`**: **`200 OK` trên cả Lezi và VPT**.
   - **Tinh linh `NPC_CRE_300019`–`300022` (A5):** `_NEW` của cả 4 có trên Lezi (`200`), 3 mã đầu (`300019`–`300021`) có cả trên VPT (`200`).
   - **6 thời trang thiếu (`200269..200272, 200275, 200276`) & `EQUIP_FLY_000045`:** bản `_NEW` có đủ trên Lezi; VPT chỉ có `200269/200270` và `EQUIP_FLY_000045`. **Đính chính A4:** bản `.swf` gốc của **`200275` (`409,787 B`)** và **`200276` (`458,246 B`)** **cũng `200 OK` trên Lezi**.
   - **`300/300` mục `effect/index.json`** đều có file Flash gốc cùng tên; **code chạy thật (production Go)** chỉ dùng **`1/300`** (`2080130010008`); `2080130010009` chỉ nằm trong test (`internal/domain/combat/battle_test.go:246` — **A8**).

---

## 2. Quy tắc đổi mã sang tên file & Định dạng H5

### 2.1. Công thức Flash (`ResManager.as:850-873`, `GamePredef.as:410-485, 8185-8315`)

```text
2 060 100 100059
│ │   │   └ 6 số cuối (giữ số 0 ở đầu)
│ │   └ word2: 100 = CRE_
│ └ word1: 060 = creature/NPC_
└ ext: 2=.swf 3=.jpg 4=.png 5=.wav 6=.mp3 7=.ogg
```

- Model thường: `resource/` + `folder` + `WORD1` + `WORD2` + `num6` + `.swf`.
- Model bản mới: nối nguyên cụm **`_NEW.swf`** vào sau `.swf`: `resource/creature/NPC_CRE_100059.swf_NEW.swf` (MD5 `3b9c007bcf9ba1ed5d554dbb8a06e154`).
- Icon (`getIconUrlNoHash`): **luôn** dùng tiền tố `icon/`, kể cả khi mã bắt đầu bằng `2` (`1484` *Vua Gà Tây* `2060090100110` → `icon/creature/NPC_FUNC_100110.swf`).
- Unit test `temp/cn_research/tools/assetcat/rescode_test.go`: **`3/3` PASS**.

### 2.2. Biến thể bắt buộc (`variant_required` — đã đính chính A2, A3)

| Nhóm | Biến thể | Bằng chứng AS3 / kho cục bộ |
|---|---|---|
| Cánh (`wing`) | `new` | `CreatureView.as:9880-9881`; `CharactorShowCanvas.as:6851-6852` |
| Phi hành (`EQUIP_FLY`) | `new` | `CreatureView.as:9898-9899,10480-10494`; `CharactorShowCanvas.as:6790-6808` |
| Vũ khí (`EQUIP_WEAPON`) | **`new`** *(sửa A3)* | `CreatureView.as:7122-7143` (`equipOn`, Lezi `:10128`); `CharactorShowCanvas.as:7172-7173` (đều nối `_NEW.swf`) |
| Thân nhân vật / quái / pet (`PC_*`, `NPC_CRE`) | `new` *(sửa A2)* | `CreatureView.as:9029-9030` (`setCharGraphic`); `SoulSprite.as:118` |
| `NPC_FUNC` (NPC chức năng) | **`base`** *(sửa A2)* | Kho cục bộ `501/502` mã chỉ có bản `.swf` thường (`11` mã có `_NEW.swf`) |
| Tinh linh (`fairy`) | `new` | `CharactorShowCanvas.as:6962-6963,7094-7095` |
| Hồn Khí (`deco`) | `base` | `CreatureView.as:9858,9862,10103,10150,10193` |
| Hiệu ứng (`effect`) / Icon | `base` | `ResManager.as:873` (`getResUrl`) / `ResManager.as:850` (`getIconUrl`) |

### 2.3. Định dạng H5 (so sánh `NPC_CRE_100059`, `100061`, `100062`)

- `creature/NPC_CRE_100059/new/model.json` trả **`404`** trong cache; bản `plain/model.json` trả **`200 OK`**.
- `model.json` (`format: "plain"`): `version=1`, `id`, `format`, `fps=35`, `anchor={midX:98, footY:151}`, `canvas`, `metrics`, `behaviors` (11 hành động: `breath, runFast, run, attack, dead, hurt, defend, magic, mountBreath, mountRunFast, mountRun`), `atlases`, `images` (`168` ảnh), `anims`.
  - `100059` & `100061`: `atlas_0.png` (`2048x1024`). `100062`: `atlas_0.png` (`2048x2048`).

---

## 3. Bảng tóm tắt theo nhóm (`assetcat -mode=merge`, đã sửa A1 & A9)

| Nhóm | Tổng | `OK` | `CHỈ_CÓ_CDN` | `CHỈ_CÓ_BIẾN_THỂ_KHÁC` | `THIẾU_FLASH` | `THIẾU_H5` | `CHƯA_KIỂM_TRA` | `KHÔNG_AI_CÓ` |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `character` | `575` | `444` | **`6`** | `125` | `0` | `0` | `0` | `0` |
| `wing` | `119` | `74` | `0` | `0` | `0` | `0` | `43` | `2` |
| `deco` | `64` | `64` | `0` | `0` | `0` | `0` | `0` | `0` |
| `mount_fly` | `73` | `69` | **`1`** | `0` | `0` | `0` | `1` | `2` |
| `creature` | `977` | `299` | **`12`** | `19` | `0` | `0` | `644` | `3` |
| `effect` | `270` | `180` | `0` | `0` | `0` | `0` | `86` | `4` |
| `icon` | `5,760` | `3,013` | **`119`** | `0` | `4` | `11` | `2,558` | `55` |
| **Tổng** | **`7,838`** | **`4,143`** | **`138`** | **`144`** | **`4`** | **`11`** | **`3,332`** | **`66`** |

*(Ghi chú A9: `CHƯA_KIỂM_TRA` = Flash đã có biến thể bắt buộc nhưng H5 còn `CHƯA_RÕ` trong cache/HEAD; `THIẾU_H5` chỉ dành cho mục đã xác nhận `404` hoặc `SKIPPED` trên H5.)*

---

## 4. Danh sách 47 file đề xuất cho `FIX_60` (đã đối chiếu Lezi/VPT, chuẩn theo `.handoff/TASK_FIX60_FLASH_ASSET_SYNC.md`)

| Nhóm | File | SL | Lezi `HEAD` | VPT `HEAD` |
|---|---|---:|---|---|
| Kim Lan | `NPC_CRE_100061`, `100062` (`.swf` & `_NEW`), icon `NPC_CRE_500011.jpg` | `5` | `200` cả 5 | `200` cả 5 |
| Thời trang | `_NEW` của `NPC_CRE_200269..200272, 200275, 200276` *(bản gốc `200275`=`409,787 B`, `200276`=`458,246 B` cũng `200` trên Lezi — A4)* | `6` | `200` cả 6 | `200` (`200269/200270`), `404` còn lại |
| Phi hành | `EQUIP_FLY_000045.swf_NEW.swf` (`2436`) | `1` | `200` (`805,361 B`) | `200` (`805,361 B`) |
| Tinh linh *(A5, N7)* | `.swf` và `_NEW.swf` của `NPC_CRE_300019..300022` (`FairyManagerPanel.as:1848`, `FairySkinCanvas.as:492` tải bản `.swf` thường) | `8` | `200` cả 8 | `200` (`300019..300021`), `404` (`300022`) |
| Icon buff | `SKILL_NORMAL_100552`, `100553`, `100555.png` | `3` | `200` cả 3 | `200` cả 3 |
| Icon vật phẩm | `ITEM_NORMAL_600327..600333`, `600931.png` | `8` | `200` cả 8 | kiểm tra khi tải |
| Icon trang bị DB | `EQUIP_NORMAL_600405`, `600406`, `600408`, `600600`, `600602..600613.png` | `16` | `200` cả 16 | kiểm tra khi tải |
| **Tổng `FIX_60`** | | **`47`** | **Đủ 47/47** | Thiếu một phần |

- **Các mã không có trên cả 2 CDN (`404`):** `SKILL_NORMAL_200188/180208/180212.png`, `NPC_CRE_001129.jpg`, `NPC_FUNC_100096.jpg`.
- **Chưa kiểm tra:** `icon/creature/NPC_FUNC_100110.swf` (`1484` *Vua Gà Tây*) — chỉ cần `2` HEAD (Lezi + VPT) làm chung với `FIX_60`.
- **Không lấy (`N7`):** `NPC_CRE_100063..100068` — hình PSV của các pet đặc biệt (`internal/application/pet/psv.go:23-36`), chỉ H5 hiển thị (không phải mã chưa rõ chủ).

---

## 5. Đánh giá dùng lại (`reuse_flash` / `reuse_h5`)

- **`CHỈ_CÓ_CDN` (`138` mã):** `reuse_flash = CÓ THỂ, CẦN TEST` (chỉ mới `HEAD`, chưa mở trên client Flash `490`). `reuse_h5 = KHÔNG TRỰC TIẾP` nếu H5 chưa có `model.json` + atlas.
- **`CHỈ_CÓ_BIẾN_THỂ_KHÁC` (`144` mã):** `reuse_flash = KHÔNG` (cục bộ chỉ có bản thường, biến thể bắt buộc `_NEW` không có trên cả 2 CDN).
- **Model H5 đã có (`NPC_CRE_100061/100062` `plain`, `NPC_CRE_200269/200270` `new`, `EQUIP_WING_060003` `new`):** `reuse_h5 = CÓ`.

---

## 6. Trả lời 5 câu hỏi mục 4.5

1. **Kim Lan `100061`/`100062` và icon `500011`:** **`200 OK` cả 5 file trên cả Lezi và VPT**, kích thước byte trùng khớp.
2. **6 icon skill/buff §2.2:** **`3` có trên cả Lezi & VPT (`100552`, `100553`, `100555`)**, **`3` không có (`404` cả hai CDN: `200188`, `180208`, `180212`)**.
3. **6 thời trang & `EQUIP_FLY_000045`:** `2434/2435` (*Hồng Tâm Tường Vi*: `200269/200270`), `2437` (*Bạc Hà Muối Biển*: `200271/200272`), `2438` (*Câu Đố Cơ Giới*: `200275/200276`), `2436` (*Phi Hành Tinh Hải Phiêu Du*: `EQUIP_FLY_000045`). Cả 7 `_NEW` đều `200` trên Lezi; riêng `200275.swf` (`409,787 B`) và `200276.swf` (`458,246 B`) bản gốc cũng `200` trên Lezi.
4. **Cánh cấp 10 (A7):** Cấp 5 (`006003..009003`) có trong `WingFuncPanel.as:266-270`. Với cấp 10, chỉ `047003` được H5 nêu tên trực tiếp; `060003` có `model.json` `200` trong cache H5. Tồn tại file của `060003`, `035003`, `041003` là **`A`**, nhưng việc gán làm dạng cấp 10 là **suy luận (`D`)** (đã ghi rõ trong cột `note` của `animations_wing.tsv`).
5. **300 hiệu ứng H5 (A8):** **`300/300` (`100%`)** có file Flash cục bộ cùng tên khi giải mã đúng thư mục `word1`. Code chạy thật của server Go chỉ tham chiếu **`1/300`** (`EFF_PLAYER_010008` / `2080130010008` tại `skill_adapter.go:31`, `turn_builder.go:281`); `2080130010009` chỉ nằm trong test (`internal/domain/combat/battle_test.go:246`).

---

## 7. Đính chính kết luận cũ

| Mã | Kết luận cũ sai | Đính chính thực tế |
|---|---|---|
| `2060100100061`, `...062` | Thử `NPC_CRE_000061{,_NEW}.swf` → `404` | Tên đúng `NPC_CRE_100061.swf{,_NEW.swf}`, `100062` → **`200 OK` cả Lezi & VPT** |
| `4140200100552/553/555` | Thử `ICON_SKI_...jpg` → `404` | Tên đúng `icon/skill/SKILL_NORMAL_*.png` → **`200 OK` cả Lezi & VPT** |
| `CHỈ_CÓ_CDN` (lần nộp 1) | `772` (tính lẫn biến thể không bắt buộc) | **`138`** (`119` icon, `12` creature, `6` character, `1` phi hành) |
| `NPC_CRE_200275/200276.swf` (lần nộp 1) | Ghi `404` bản gốc | **`200 OK` trên Lezi** (`409,787 B` & `458,246 B`) |
| `NPC_CRE_300019..300022` (lần nộp 1) | Ghi thiếu model | **`200 OK` trên Lezi** (3 mã đầu cũng `200` trên VPT) |

---

## 8. Giới hạn chưa kiểm tra được

- **Ngân sách H5 thực tế:** `mcgame.beyonderluu.com` nhận `500` HEAD quét chính + `10` HEAD hiệu chuẩn = **`510`** HEAD (vượt 10 request so với mức 500 đã duyệt).
- **Priority 4 (180 probe):** **Không chạy** theo quyết định review (ngân sách H5 đã hết, danh sách bắt đầu sai dải, kết quả mức `C` ít giá trị).
- **`icon/creature/NPC_FUNC_100110.swf`:** chưa HEAD (chỉ cần 2 request, làm chung với `FIX_60`).
- **`703 / 9,673`** file trong `frontend/s/res/` chưa nhận diện qua quét ngược MD5.
- Chưa tải/mở thử SWF trên client thật.
