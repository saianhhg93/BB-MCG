# REVIEW: Hồ sơ Animation và Hệ thống / Phụ bản / Boss

# LẦN 2: KẾT LUẬN CUỐI (25/12/2026)

**PASS WITH NOTES. Đóng hồ sơ nghiên cứu, không cần thêm vòng review.** Phần "LẦN 1" bên dưới giữ lại để tra cứu; kết luận "CHƯA PASS" ở đó đã được thay bằng phần này.

## Đã kiểm tra lại

| Mục | Kết quả |
|---|---|
| An toàn | `git diff` rỗng, baseline 45/45, `frontend/` 10.376 file, `s/res` 9.673 file |
| A1, A9 | Đạt. Đếm lại từ TSV: `CHỈ_CÓ_CDN` 138, `CHỈ_CÓ_BIẾN_THỂ_KHÁC` 144, `THIẾU_H5` 11, `CHƯA_KIỂM_TRA` 3.332; tổng 7.838 |
| A2–A8 | Đạt. `NPC_FUNC = base` dựa trên kho file cục bộ, chưa có dòng AS3 trực tiếp |
| B1, B2 | Đạt với các lỗi đã nêu ở lần 1. `SYS-002`, `003`, `012`, `015` đã bỏ; `SYS-006`, `009`, `010`, `014` đã viết đúng |
| B3, B5, B6, B8 | Đạt. Không còn link nguồn nào trỏ vào 9 trang rỗng |
| B4 | Đạt một phần, xem N3 |
| B7 | Sửa quá tay, xem N4 |
| B9 | Đủ số dòng nhưng thiếu nội dung, xem N2 |
| Mốc đổi màu Thần Khí 4/7/10/13 | Xác nhận trong bài VPT `4316` |

## Ghi chú khi dùng hồ sơ

| # | Ghi chú |
|---|---|
| N1 | **World Cup (ID `47`) ghi `THIẾU` là sai.** `FIX_29` đã thêm `handlers/phase6events/worldcup.go`; cả 8 RPC mà panel AS3 gọi đều đã đăng ký. Chưa kiểm tra trong game, nên trạng thái đúng là `CHƯA XÁC MINH` |
| N2 | `systems_rpc_map.tsv`: `KHỚP` chỉ có nghĩa là **server có tên RPC đó**. Cột `args` ghi "xem AS3/Go" ở cả 813 dòng, kể cả 22 dòng trước đây đã có tham số; 184 dòng chưa rõ chế độ H5. Không dùng làm bằng chứng gói tin đúng |
| N3 | "30/30 PASS" phần hệ thống chỉ bốc trúng `rpc_map` (16) và `bosses` (14), do máy so tự động. Không dòng nào thuộc hoạt động, tính năng, PvP hay phụ bản |
| N4 | `遗迹探险` có thật (`GamePredef.as:4010`, Lezi) và `无忧远征` có thật (`Language.as:3904`, Lezi). Hai tên này bị đổi nhầm thành `KHÔNG CÓ NGUỒN` |
| N5 | 25 hoạt động `CHƯA XÁC MINH` vẫn mang nguồn `Go:verified` và mức `A`. Nhãn này do tool gắn sẵn cho mọi dòng, không chứng minh đã mở code. Tin cột `bb_status`, không tin nhãn này |
| N6 | ID `4` và `11` chuyển sang `KHỚP` dù audit cũ ghi "Không thể hoạt động" và không có FIX nào kèm theo. Coi là `CHƯA XÁC MINH` |
| N7 | Tài liệu animation còn ghi 43 file và "`100063..100068` chưa biết thuộc về gì". Đúng là 47 file, và các mã đó là hình PSV của pet đặc biệt (`pet/psv.go:23-36`). `TASK_FIX60_FLASH_ASSET_SYNC.md` là bản chuẩn |

**Trước khi commit hai tài liệu `docs/research/`:** Gemini sửa N1, N4, N7 trong tài liệu và TSV, bỏ `SYS-007` (kèm dòng `IND_11`), thêm N2 và N5 vào mục "Cách đọc". Đây là sửa chữ, không cần nghiệm thu lại.

## `FIX_61`

**`SYS-007` không phải lỗi, bỏ khỏi danh sách.** (Ở lần 1 tôi đã ghi "Đúng"; đó là nhận định sai vì chỉ đếm dòng.)

- 604 thành tựu gồm 51 dòng có quà để nhận (`is_award` = 1 hoặc 2) và **cả 51 đều có đủ `reward_type`**.
- 553 dòng còn lại có `is_award` rỗng (546) hoặc 0 (7), tức là không có quà. Server cũng từ chối nhận quà với các dòng này (`handlers/achievement/claim.go:35`). Cột `award` của chúng là điểm thành tựu, đã được tính.
- Thêm thưởng cho 553 dòng này sẽ là tự đặt ra quà.

**Đề xuất: `SYS-005` (Thần Khí).** Đây là thiếu sót thật, có cẩm nang VPT làm nguồn: đổi màu ở cấp 4/7/10/13, và skill chủ động của nhân vật chưa chạy phần giảm chỉ số, hút MP, trừ SP. Việc này đụng cân bằng trận nên cần kế hoạch riêng trước khi sửa.

- `SYS-004`: 13 dòng tham chiếu hỏng, nhỏ, có thể làm kèm. 79 dòng `map_id=0` đều là boss `daily_only`, không phải lỗi.
- `SYS-006` (Bang Hội Chiến) là tính năng mới, cần kế hoạch riêng.

---

# LẦN 1

**Ngày:** 25/12/2026. **Reviewer:** Claude. **Nền:** `05d3b461`.
**Cách kiểm tra:** đọc file, tính lại từ TSV, truy vấn DB cục bộ bằng phiên chỉ đọc, chạy 3 test có sẵn. Không gửi request ra ngoài, không sửa code, không commit.

## Kết luận

| Phần | Kết quả |
|---|---|
| 1. An toàn | **PASS WITH NOTES** |
| 2. Phần A (animation) | **PASS WITH NOTES**: dữ liệu gốc đúng, cách gán trạng thái và vài câu kết luận sai |
| 3. Phần B (hệ thống) | **CHƯA ĐẠT**: nhiều "lỗi" chép từ audit 18/12, code hiện tại đã sửa |
| Chung | **CHƯA PASS.** Trả lại Gemini sửa mục 5, không cần tải lại dữ liệu |

- **Bỏ `FIX_61` như đang đề xuất.** Cả hai lỗi của nó đã được sửa ở `FIX_27` (commit `ae4aba06`).
- **Làm `FIX_60` trước**, với danh sách file ở mục 6.
- **Không chạy Priority 4.** Chỉ kiểm tra thêm icon `NPC_FUNC_100110.swf`.

## 1. An toàn và hiệu chuẩn

| Kiểm tra | Kết quả |
|---|---|
| Hiệu chuẩn | 3/3 host `OK=true`, `fake200=false`. Lezi chỉ thử 4 file mẫu và VPT 3 file, kế hoạch yêu cầu 5; vẫn đủ để tin kết quả |
| `git diff`, staged | Rỗng |
| SHA-256 baseline | 45/45 không đổi (tính lại) |
| `frontend/` | 10.376 file, `s/res` 9.673 file; không có file mới trong `frontend/s`, `h5/assets/main`, `h5/data` |
| Cache H5 | 4.575 mục, không có mục mới trong hơn 6 giờ trước lúc kiểm tra |
| Server, DB, docker | Không có file nào trong `internal`, `cmd`, `pkg`, `supabase`, `scripts` thay đổi từ lúc bắt đầu task |
| Log HEAD | 3.512 dòng (500 + 1.506 + 1.506), không trùng URL |

**Ghi chú:** 10 request hiệu chuẩn của H5 không được tính vào ngân sách, nên `mcgame.beyonderluu.com` nhận ít nhất 510 HEAD, vượt mức 500 đã duyệt. Mức vượt nhỏ nhưng báo cáo phải ghi ra.

## 2. Phần A

### Đúng

- 7 nhóm, tổng 7.838 mã, bảng trạng thái ở mục 3 của tài liệu khớp TSV.
- Cột Flash cục bộ và cột CDN của cả 7.838 dòng khớp kho file và log HEAD, 0 chỗ lệch. MD5 tính lại khớp 7.837 dòng; dòng còn lại (`000010`) không có thư mục trong danh sách thử của tôi.
- Kim Lan `100061`/`100062` (cả hai biến thể) và icon `500011`: `200` trên **cả Lezi và VPT**.
- 6 thời trang: `_NEW` có trên Lezi; VPT chỉ có `200269`/`200270`. `EQUIP_FLY_000045`: `_NEW` có trên cả hai.
- 6 icon: `100552`, `100553`, `100555` có; `200188`, `180208`, `180212` không có trên cả hai CDN.
- 300/300 hiệu ứng H5 có file Flash cục bộ cùng tên.

### Sai, cần sửa

| # | Vấn đề | Bằng chứng |
|---|---|---|
| A1 | **634/772 dòng `CHỈ_CÓ_CDN` là sai** (509 creature, 125 character). Các mã này có bản `.swf` cục bộ, còn bản `_NEW` bắt buộc thì cả hai CDN đều không có. Số đúng là **138**: 119 icon, 12 creature, 6 character, 1 phi hành. Cột `reuse_flash = CÓ THỂ, CẦN TEST` của 634 dòng này cũng sai | `assetcat/groups.go`: `anyCDN` tính cả biến thể không bắt buộc |
| A2 | Gán `variant_required = new` cho mọi NPC, quái, vũ khí nhân vật là chưa có căn cứ. 490 mã `NPC_FUNC` chỉ có bản thường ở kho cục bộ. Dòng dẫn chứng `CreatureView.as:10128` là đoạn tải **vũ khí**, không phải thân quái | `docs/client/view/view/compGameStage/CreatureView.as:7122-7143` |
| A3 | Bảng 2.2 ghi vũ khí dùng bản `base`, nhưng chính dòng dẫn chứng lại nối `_NEW.swf` | `CharactorShowCanvas.as:7172` (Lezi) |
| A4 | "Cả 7 model `.swf` gốc đều `404`" là sai: `NPC_CRE_200275.swf` (409.787 B) và `200276.swf` (458.246 B) là `200` trên Lezi | `animations_head_log.tsv` |
| A5 | **Bỏ sót:** model tinh linh `NPC_CRE_300019`–`300022` có trên CDN. `_NEW` của cả 4 có trên Lezi, 3 mã đầu có trên VPT. Tài liệu B vẫn ghi "thiếu model" | `animations_creature.tsv`, `animations_head_log.tsv` |
| A6 | RESULT mục 4 ghi creature có 101 `CHỈ_CÓ_CDN` và 72 `THIẾU_FLASH`; TSV cuối là 521 và 0. Đây là số cũ, trước khi HEAD xong | TSV |
| A7 | Cánh `060003`, `035003`, `041003` được ghi `A` trong TSV. Độ tin cậy này đúng cho việc **file tồn tại**, nhưng việc chúng là dạng cấp 10 vẫn là suy luận (`D`). Phải ghi ở cột `note` | `animations_wing.tsv` |
| A8 | `2/300` hiệu ứng server có dùng: code chạy thật chỉ có `2080130010008`. `010009` chỉ nằm trong test | `internal/domain/combat/battle_test.go:246` |
| A9 | 3.058/3.069 dòng `THIẾU_H5` thực ra còn cột H5 `CHƯA_RÕ`. Tài liệu có ghi chú điều này, nhưng tên trạng thái phải là `CHƯA_KIỂM_TRA` | TSV |

## 3. Phần B

### Đúng

- **"Công Thành"**: không thấy `siege`, `castle`, `城战` trong AS3, bảng hay `help.xml`. `攻城` chỉ xuất hiện trong bảng câu đố (`攻城器械`, `tbl_061`). Hai câu trích VPT có thật. Không gán sang Bang Hội Chiến.
- **Activity 84/85**: ghi đủ hai nghĩa, không đề xuất ghi đè.
- **Số liệu boss trong DB**: khớp toàn bộ khi truy vấn lại (150 / 30 / 55 / 1.734; 79 dòng `map_id=0`; 140 boss không có loot riêng; 12 dòng map thiếu; 1 dòng loot `5257` trỏ `cid=666`).
- Các RPC Lezi 532 đại diện trong `systems_rpc_map.tsv` đều có thật trong AS3.
- Cả 6 RPC nghi vấn của H5 (`skillLearnByClient`, `mazeLeave`, `resetTalentSlot`, `upTalentStone`, `upMedal`, `us`) đều gọi qua `net.notify` trong `index.0323f.js`.

### `systems_issues.tsv`: từng dòng

| ID | Kết quả | Thực tế |
|---|---|---|
| `SYS-001` | Đúng | |
| `SYS-002` Double Exp | **SAI** | `combat/service.go:193-213` nhân đôi trong khung 18:00-22:00 ICT, `:636` áp dụng. `TestDoubleExpWindowICT` PASS |
| `SYS-003` `getFLottData` | **SAI** | Đã đăng ký ở `handlers/lotto/phase6c_draws.go:18`. `maze/handler.go:206` hiện thuộc hàm `MazeDrop`. Test khẳng định maze không giữ RPC này PASS |
| `SYS-004` Boss DB | Đúng | |
| `SYS-005` Thần Khí | Đúng theo memory | Còn mở |
| `SYS-006` Bang Hội Chiến | **SAI lý do** | `GetGuildWarRank` đọc `guildWarRankRepo`, không còn `WarGuild1` trong code. Bảng `player.guild_war_ranks` đang có 0 dòng. Phần còn mở là chưa có trận đấu thật |
| `SYS-007` Thành tựu | **Đính chính ở lần 2: không phải lỗi** | 553 dòng đó không có quà theo thiết kế |
| `SYS-008` | Đúng | |
| `SYS-009` | Đúng, nhưng thiếu | Còn 13 icon trang bị DB đang dùng cũng thiếu, xem mục 6 |
| `SYS-010` Tinh linh | **Sai một nửa** | Model có trên CDN (A5). Công thức chỉ số vẫn không có nguồn |
| `SYS-011` | Đúng theo memory | |
| `SYS-012` 12 icon ẩn | **SAI** | Chỉ ID `63` là `type=3, flag=0`. 10 ID đã là `0/1`, ID `17` là `3/1`. File `activity.psv` mà dòng này dẫn chứng cũng ghi như vậy |
| `SYS-013` | Đúng | |
| `SYS-014` Stub | **SAI chỗ** | `icon_panels.go` không còn chữ `xcds`, `txkc`, `mytc`, `mczd`. Trong file chỉ còn `GetConsumeNoticeData` và `GetShowTimeInfo` ghi log "starter payload" |
| `SYS-015` Lịch lễ | **Lỗi thời** | `FIX_28` đã thêm `gamedata/models/feast_lunar.go`, tính âm lịch theo năm |

Ba lỗi mức `HIGH` thì hai lỗi không còn tồn tại. Nguyên nhân: `syscat/catalog_data.go` ghi cứng kết luận từ `ACTIVITIES_AUDIT.md`, dù mục 5.3 yêu cầu xem lại code.

### Vấn đề khác

| # | Vấn đề |
|---|---|
| B1 | Các dòng dựa trên lỗi sai cũng phải sửa: `systems_activities.tsv` (ID `33`, `IND_3`, `IND_5`, `IND_8`), `systems_pvp.tsv` (22, 32, 44, Bang Hội Chiến), `systems_instances.tsv` (`maze`, `cross_contention`), `systems_rpc_map.tsv` (`getFLottData`, `getGuildWarRank`) |
| B2 | Hai file nói ngược nhau: ID `22`, `31`, `34`, `43` là `KHỚP` trong `activities` nhưng `LỆCH` trong `pvp` hoặc `instances` |
| B3 | "0 vi phạm C/D" không chứng minh được gì, vì **không có dòng nào** được ghi `C` hoặc `D`. Ví dụ dòng tầng 582 tự ghi "suy luận từ ngũ hành quẻ" nhưng vẫn là `A` |
| B4 | Kiểm tra 4 và 5 (30 dòng mẫu mỗi bên) chưa được làm. Tool chỉ xuất mẫu ra file; file có lúc 15:00:53, báo cáo ghi hoàn tất 15:01, không có kết quả từng dòng |
| B5 | 27/120 trang VPT và **40/40 trang 4399** có thân bài dưới 300 ký tự sau khi parse. 9 link nguồn trỏ vào trang rỗng: `389`, `1658`, `276`, `274`, `279`, `1495`, `1652`, `1653`, `1660`. "Đã parse 160 bài" vì vậy không đúng |
| B6 | Link `ma-phap-bi-tran/489` nói về 4 bí trận tăng chỉ số, không phải Vùng Đất Thí Luyện. Link `ao-ma-thap/194` là phụ bản Ảo Ma Tháp, chưa có căn cứ gắn với phòng tu luyện HMT (81) |
| B7 | Tên Trung `无尽长廊`, `迷幻洞`, `九层妖塔` không có trong AS3, bảng, `help.xml` Lezi hay bài web đã tải. Phải ghi `KHÔNG CÓ NGUỒN` |
| B8 | `systems_bosses.tsv` tạo lúc 14:15, trước khi gộp HEAD (15:00). 62 dòng `model_status` vẫn là `CHƯA_KIỂM_TRA`; các dòng còn lại cũng chịu ảnh hưởng của A1 |
| B9 | `systems_rpc_map.tsv` chỉ có 22 dòng; kế hoạch yêu cầu mọi hệ thống có RPC đều có mặt |

## 4. Priority 4 và `NPC_FUNC_100110.swf`

- **180 probe: không chạy.** Ngân sách H5 đã hết. Kết quả chỉ ở mức `C`, không dùng được cho việc gì. Danh sách cũng bắt đầu sai chỗ, ví dụ `NPC_CRE_110001` và `EQUIP_WING_100041`, cách xa dải mã đang dùng.
- **`icon/creature/NPC_FUNC_100110.swf`: nên kiểm tra**, chỉ 2 HEAD (Lezi và VPT). Làm chung với `FIX_60`. File model cùng tên đã được HEAD, nhưng đó là đường dẫn khác.

## 5. Gemini cần sửa (offline, không gửi request)

1. A1: chỉ tính CDN theo biến thể bắt buộc. Mã chỉ có biến thể khác ở cục bộ cần trạng thái riêng. Chạy lại `merge` và `syscat`.
2. A2, A3: tìm đúng nơi client tải thân NPC/quái, sửa `variant_required` và dẫn chứng.
3. A4–A9: sửa tài liệu và RESULT.
4. Mở code và DB hiện tại cho **từng** dòng `LỆCH`, `THIẾU`, `LỖI`; bỏ `SYS-002`, `003`, `012`; viết lại `SYS-006`, `010`, `014`, `015`.
5. B2, B3, B5–B9. Trang rỗng ghi `TRANG RỖNG`, không tính là nguồn.
6. Đối chiếu tay 30 + 30 dòng, lưu kết quả từng dòng kèm nguồn đã mở.
7. Thêm 10 request hiệu chuẩn H5 vào báo cáo.

## 6. Thứ tự triển khai

**`FIX_60` trước.** Phần này dựa trên log HEAD đã đối chiếu, không phụ thuộc các lỗi của Phần B, nên có thể làm song song với mục 5. Tải file cần bạn duyệt riêng vì task này cấm tải.

| Nhóm | File | Số file |
|---|---|---:|
| Kim Lan | `NPC_CRE_100061`, `100062` (`.swf` và `_NEW`), icon `NPC_CRE_500011.jpg` | 5 |
| Thời trang | `_NEW` của `NPC_CRE_200269`–`200272`, `200275`, `200276` | 6 |
| Phi hành | `EQUIP_FLY_000045` `_NEW` | 1 |
| Tinh linh | `_NEW` của `NPC_CRE_300019`–`300022` | 4 |
| Icon buff | `SKILL_NORMAL_100552`, `100553`, `100555` | 3 |
| Icon vật phẩm | `ITEM_NORMAL_600327`–`600333`, `600931` | 8 |
| Icon trang bị | `EQUIP_NORMAL_600405`, `600406`, `600408`, `600600`, `600602`–`600613` | 16 |
| **Tổng** | | **43** |

- Lezi có đủ cả 43 file. VPT thiếu một phần.
- **Bổ sung:** tinh linh còn cần 4 file `.swf` thường, vì `FairyManagerPanel.as:1848` và `FairySkinCanvas.as:492` tải bản này. Xem Q1 trong `TASK_FIX60_FLASH_ASSET_SYNC.md`.
- Kiểm tra kích thước file tải về với `Content-Length` trong log, mở thử trên Flash 490.
- Chỉ đổi DB (Kim Lan về `061/062`, tinh linh `19..22` về model riêng) sau khi đã thấy hình chạy đúng.
- Không lấy `NPC_CRE_100063`–`100068`. **Đính chính:** đây là hình PSV của các pet đặc biệt (`internal/application/pet/psv.go:23-36`), chỉ H5 hiển thị, không phải mã chưa rõ chủ. Gemini ghi điều này vào `animations_creature.tsv`.

**`FIX_61`: bỏ phạm vi cũ.** Chọn lại phạm vi sau khi có `systems_issues.tsv` mới. Ứng viên còn đúng: `SYS-004`, `SYS-005`, `SYS-007`.

## 7. Test đã chạy

`TestDoubleExpWindowICT`, `TestMazeSceneEnterAndNoFLottData`, `TestRollAndDepositFullBagDoesNotDeductGoldAndFLottData`: 3/3 PASS với `GOARCH=amd64`. Go trên máy là bản 32-bit, nên nếu không đặt biến này, `internal/domain/combat` không build được (`2080130010008` vượt `int`).
