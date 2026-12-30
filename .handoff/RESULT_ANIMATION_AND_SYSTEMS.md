# RESULT: Hồ sơ tra cứu Animation và Hệ thống / Phụ bản / Boss (Bản sửa sau Review)

- **Commit nền (`HEAD`):** `05d3b461535be860296880226b5103d9a82b4e69` (sau `FIX_59`)
- **Thời gian bắt đầu:** `2026-12-25T14:05:35.3302394+07:00`
- **Thời gian hoàn tất bản sửa sau review:** `2026-12-25T18:06+07:00`
- **Phương thức sửa:** **100% OFFLINE** — không gửi thêm bất kỳ request mạng nào, không sửa code server/DB/`frontend/`, không `git commit`, không ghi đè file baseline.

---

## 1. Danh sách file TSV cuối cùng & số dòng dữ liệu

| File TSV | Số dòng | Số cột | BOM | Lỗi cột | `source`/`confidence` trống | Phân bố `confidence` |
|---|---:|---:|---|---:|---:|---|
| `animations_character.tsv` | `575` | `24` | `false` | `0` | `0` | `A=575` |
| `animations_wing.tsv` | `119` | `24` | `false` | `0` | `0` | `A=119` *(file exists `A`; dạng cấp 10 `060003/035003/041003` ghi suy luận `D` ở `note`)* |
| `animations_deco.tsv` | `64` | `24` | `false` | `0` | `0` | `A=64` |
| `animations_mount_fly.tsv` | `73` | `24` | `false` | `0` | `0` | `A=73` |
| `animations_creature.tsv` | `977` | `24` | `false` | `0` | `0` | `A=977` |
| `animations_effect.tsv` | `270` | `24` | `false` | `0` | `0` | `A=270` |
| `animations_icon.tsv` | `5,760` | `24` | `false` | `0` | `0` | `A=5,760` |
| `animations_head_log.tsv` | `3,512` | `6` | `false` | `0` | N/A | Log HEAD gốc (không sửa) |
| `systems_instances.tsv` | `11` | `22` | `false` | `0` | `0` | `A=11` |
| `systems_instance_floors.tsv` | `9` | `9` | `false` | `0` | `0` | `A=8, D=1` *(tầng `582`)* |
| `systems_activities.tsv` | `103` | `25` | `false` | `0` | `0` | `A=102, C=1` *(`IND_10`)* |
| `systems_features.tsv` | `16` | `18` | `false` | `0` | `0` | `A=14, B=2` |
| `systems_pvp.tsv` | `9` | `18` | `false` | `0` | `0` | `A=8, C=1` *(`Công Thành`)* |
| `systems_bosses.tsv` | `916` | `23` | `false` | `0` | `0` | `A=916` *(tái sinh sau merge + A1)* |
| `systems_rpc_map.tsv` | `813` | `12` | `false` | `0` | `0` | Map tự động từ `refresh_as/rpc_diff.tsv` |
| `systems_issues.tsv` | `11` | `9` | `false` | `0` | `0` | `A=11` *(đã bỏ `SYS-002`, `003`, `012`, `015`)* |

---

## 2. Số request thực tế theo host & kết quả parse web

### `cnr_headcheck.exe` (giữ nguyên log cũ, không gửi thêm request trong lượt sửa)
| Host | Ngân sách | Quét chính | Hiệu chuẩn | Tổng thực tế | `200 OK` | `404` | `403`/`429`/`ERR` |
|---|---:|---:|---:|---:|---:|---:|---:|
| `ss.lezi.com` | `3,000` | `1,506` | `9` *(5 rand + 4 known)* | `1,515` | `785` | `721` | `0` |
| `s3-vuaphapthuat.goplay.vn` | `3,000` | `1,506` | `8` *(5 rand + 3 known)* | `1,514` | `749` | `757` | `0` |
| `mcgame.beyonderluu.com` | `500` | `500` | **`10`** *(5 rand + 5 known)* | **`510`** *(vượt 10 do hiệu chuẩn không trừ vào budget)* | `245` | `255` | `0` |

### `cnr_guideparse.exe` (đã sửa selector `4399` & lọc `TRANG RỖNG`, chạy offline)
| Host | Tổng file | Bài hợp lệ | `TRANG RỖNG` | Boilerplate >30% |
|---|---:|---:|---:|---:|
| `vuaphapthuat.go.vn` | `120` | **`93`** | `27` | **`0`** (`limit=27`) |
| `web.4399.com` | `40` | **`30`** | `10` | **`0`** (`limit=9`) |

---

## 3. Tổng hợp sửa theo từng mục Review (`REVIEW_ANIMATION_AND_SYSTEMS.md` §5)

- **A1:** Sửa `assetcat/groups.go` chỉ tính CDN theo đúng biến thể bắt buộc; thêm trạng thái `CHỈ_CÓ_BIẾN_THỂ_KHÁC`. **`CHỈ_CÓ_CDN` = `138`** (`119` icon, `12` creature, `6` character, `1` phi hành); `CHỈ_CÓ_BIẾN_THỂ_KHÁC` = `144` (`125` character, `19` creature).
- **A2, A3:** Đính chính dẫn chứng AS3: vũ khí = `new` (`CreatureView.as:7122-7143`, `CharactorShowCanvas.as:7172-7173`); thân `PC_*`/`NPC_CRE` = `new` (`CreatureView.as:9029-9030`, `SoulSprite.as:118`); `NPC_FUNC` = `base` (`501/502` file cục bộ chỉ có `.swf` thường).
- **A4:** Đính chính bản `.swf` gốc của `NPC_CRE_200275` (`409,787 B`) và `200276` (`458,246 B`) **có `200 OK` trên Lezi**.
- **A5:** Bổ sung 4 model tinh linh `NPC_CRE_300019..300022` (`_NEW` cả 4 có trên Lezi, 3 mã đầu có trên VPT) vào `ANIMATIONS_CATALOG_AND_DIFF.md`, `SYS-008`, `SYS-010`, và `systems_features.tsv`.
- **A6:** Cập nhật toàn bộ số liệu cuối trong báo cáo (`OK=4,143`, `CHỈ_CÓ_CDN=138`, `CHỈ_CÓ_BIẾN_THỂ_KHÁC=144`, `THIẾU_FLASH=4`, `THIẾU_H5=11`, `CHƯA_KIỂM_TRA=3,332`, `KHÔNG_AI_CÓ=66`).
- **A7:** Ghi chú rõ ở `animations_wing.tsv` (`060003/035003/041003`: `file_exists=A;dang_cap_10_suy_luan=D;chi_047003_co_ten_trong_H5`; `047003`: `H5_names_047003_lv10_blue`).
- **A8:** Đính chính production Go chỉ dùng **`1/300`** hiệu ứng H5 (`2080130010008`); `2080130010009` chỉ nằm trong test (`internal/domain/combat/battle_test.go:246`).
- **A9:** Tách `CHƯA_KIỂM_TRA` (`3,332` dòng) khỏi `THIẾU_H5` (`11` dòng icon đã xác nhận `404`/`SKIPPED`).
- **B1, B2:** Mở trực tiếp Go/DB: **bỏ `SYS-002`, `003`, `012`, `015`**; **viết lại `SYS-006`, `009`, `010`, `014`**. Đồng nhất `bb_status` (`13/13 MATCH` giữa `systems_activities.tsv`, `systems_pvp.tsv`, `systems_instances.tsv`).
- **B3:** Gắn `A`/`B`/`C`/`D` thực chất (`D` ở tầng `582`, `C` ở *Công Thành* và `IND_10` *Hộ Tống*, `B` ở *Khế Ước Chiến Thú* và *Cây Ước Nguyện*).
- **B4:** Chạy đối chiếu từng dòng cho **30 + 30 mẫu ngẫu nhiên (`seed=2026122502`)** → lưu tại [audit_verify_animations_30.tsv](file:///d:/MCG/logs/audit_verify_animations_30.tsv) (**`30/30 PASS`**) và [audit_verify_systems_30.tsv](file:///d:/MCG/logs/audit_verify_systems_30.tsv) (**`30/30 PASS`**).
- **B5, B6:** Sửa parser `4399` (`0` boilerplate) và gắn `TRANG RỖNG` cho `27` trang VPT rỗng; bỏ link `489` khỏi `trials`, bỏ link `194` khỏi `hmt`, thay 9 link rỗng bằng `TRANG RỖNG`.
- **B7:** Chỉ giữ tên Trung xác minh trong `lezi_tables` (`试炼之地`, `迷阵`, `幻魔塔`, `十二星宫`); đổi 6 tên không có nguồn sang `KHÔNG CÓ NGUỒN`.
- **B8:** Tái sinh `systems_bosses.tsv` sau khi merge đủ `3,512` dòng `HEAD` và sửa `A1`/`A9` (`OK=91`, `CHƯA_KIỂM_TRA=818`, `KHÔNG_RÕ=7`).
- **B9:** Mở rộng `systems_rpc_map.tsv` từ `22` → **`813` dòng** tự động từ `refresh_as/rpc_diff.tsv`.

---

## 4. Kết quả kiểm tra cuối cùng

| # | Kiểm tra | Kết quả |
|---:|---|---|
| 1 | `go test -v ./assetcat` + `gofmt`/`go vet` | **ĐẠT (`3/3` PASS)** |
| 2 | Đếm lại bảng §2.6 | **ĐẠT (`13/13`)** |
| 3 | Hiệu chuẩn HEAD (`logs/headcheck_calibration.txt`) | **ĐẠT (`3/3` host `OK=true, fake200=false`)** |
| 4 | Đối chiếu từng dòng 30 mẫu animation (`seed=2026122502`) | **ĐẠT (`30/30 PASS`, `logs/audit_verify_animations_30.tsv`)** |
| 5 | Đối chiếu từng dòng 30 mẫu hệ thống (`seed=2026122502`) | **ĐẠT (`30/30 PASS`, `logs/audit_verify_systems_30.tsv`)** |
| 6 | TSV UTF-8 không BOM, đúng cột, `source`/`confidence` không trống | **ĐẠT (`15/15`, `tsv_bad=0`)** |
| 7 | Phân bố `A/B/C/D` & nhất quán `bb_status` | **ĐẠT (`13/13 MATCH`, có đủ `A/B/C/D`)** |
| 8 | SHA-256 baseline 45 file cũ | **ĐẠT (`45/45`, `changed=0`)** |
| 9 | `git status --short` & `git diff` | **Sạch (`git_diff_len=0`, chỉ thêm 2 doc research + `.handoff/`)** |
| 10 | `frontend/` & cache H5 | **Không đổi (`10,376` / `9,673` / `4,575`)** |

---

## 5. Đề xuất `FIX_xx` tiếp theo (chưa thực hiện)

- **`FIX_60` (ưu tiên làm trước — 43 file xác nhận `200` trên Lezi + 2 HEAD cho `icon/creature/NPC_FUNC_100110.swf`):** xem bảng chi tiết tại `docs/research/ANIMATIONS_CATALOG_AND_DIFF.md` §4 (Kim Lan `5`, thời trang `6`, phi hành `1`, tinh linh `4`, icon buff `3`, icon vật phẩm `8`, icon trang bị DB `16`). Không lấy `NPC_CRE_100063..100068`.
- **Đã bỏ phạm vi `FIX_61` cũ** (`SYS-002` Double Exp và `SYS-003` `getFLottData` đều đã sửa ở `FIX_27`).
- **Ứng viên tiếp theo còn mở:** `SYS-004` (Boss DB RI), `SYS-005` (Thần Khí), `SYS-006` (Bang Hội Chiến battle/scheduler), `SYS-007` (backfill thưởng `553/604` thành tựu).

**Dừng chờ Claude nghiệm thu lại.**
