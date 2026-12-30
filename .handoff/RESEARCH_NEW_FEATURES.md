# RESEARCH: Dữ liệu tính năng mới cho `FIX_85+`

**Người thực hiện:** Gemini (Researcher) | **Ngày:** 29/12/2026 | **Thư mục:** `D:\MCG\MCG-Copy`
**Bản cập nhật:** Bổ sung đầy đủ nguồn HTML gốc **`B1–B5`** (`S26–S41`) & đính chính toàn bộ 6 điểm theo `.handoff/REVIEW_RESEARCH_NEW_FEATURES.md` (mục 3 & mục 6).
**Dữ liệu gốc:** [temp/cn_research/new_features_2026/](../temp/cn_research/new_features_2026/) (`sources.tsv`, `features.tsv`, `rewards.tsv`, `schedule.tsv`, `open_questions.md`, `raw/`)
**Ghi chú:** KHÔNG xếp ưu tiên, KHÔNG đề xuất lộ trình (phần của Claude). Mọi con số đều trỏ về `sources.tsv`. Ba nguồn `S23–S25` chỉ là tóm tắt tìm kiếm và **không được tính là bằng chứng**; các mục đã có trang gốc đều trỏ sang `S26–S41`.

---

## 1. Tóm tắt (≤ 10 dòng)

1. **Đã lưu nguyên HTML gốc (`S26–S39`) + xác nhận local 4399 (`S40–S41`) cho đủ 5 mục `B1–B5`:**
   - **`B1` (Chu Ma Điện `Z7`):** `S26` (VPT `4156`), `S28` (4399 `146045`), `S29` (Lezi `107777`) + `S27` (VPT `4258` *Thiên Sứ Hạ Phàm*). Xác nhận **2 đợt Thống Lĩnh** (13:15 hồi sinh mỗi 5p; 13:35 kèm Chư Ma Vương), rương 1/người (5p biến mất) và danh mục quà; **không tìm thấy** số con Thống Lĩnh mỗi đợt & tỉ lệ `%` mở rương.
   - **`B2` (Thế Giới Số `Z6`):** `S30` (Lezi `112529`). Xác nhận lv151+, ≥2 người, 500k bạc + Thời Không Đăng `5973` (24h), hạn 180p, 1 lần/24h, 4 giai đoạn và nhóm thưởng; **không tìm thấy** sơ đồ nối cổng mê cung map `579`, đội hình quái chi tiết và item ID/tỉ lệ thưởng.
   - **`B3` (Thức Tỉnh):** `S31` (4399 `a1196565`) & `S32` (Lezi `109645`) xác nhận rõ **thất bại `+5%`/lần (tối đa 100%, thành công reset 0)** và **tổng cộng cả 7 cảm = 9 điểm** (đính chính lỗi cũ ghi "+9 điểm mỗi cảm").
   - **`B4` (Dê Con `Z5` — loại `(a)`):** `S33` (VPT `4106`), `S34–S36` (4399) + DB (`pet 565/728/1417`, map `47`, linh kiện `1879–1882`, NPC `242/1094`). Xác nhận cách ghép `4 linh kiện + 1 Quy Nguyên Đơn (Thần Thú)`; **không tìm thấy** tỉ lệ rơi `%`.
   - **`B5` (Sào Huyệt Cương Thi `Z9`):** `S37` (VPT `10422`), `S38` (4399 `765052`), `S39` (Lezi `112007`). Xác nhận luật chọn 5/10 quái trong 10p, vé 24h (1 lần miễn phí/ngày; bản 2022/2024 cho mua thêm lượt), 12 Cổ Đồng gọi Vua Cương Thi `1942`.
2. **Đính chính 6 điểm theo `REVIEW_RESEARCH_NEW_FEATURES.md` mục 3:** (1) Dê Con là loại `(a)` có sẵn trong DB; (2) Thức Tỉnh tổng 9 điểm cả 7 cảm; (3) Khối Ma Thuật không mâu thuẫn (1 ván/ngày, 15 bước miễn phí); (4) Cân Đá & Nông Trại có sẵn trong `ANNIVERSARY_LANG[22]/[23]`; (5) Mật Đạo là 3 map riêng `140104–140106` (`S40`); (6) *Thiên Sứ Hạ Phàm* có VPT `4258` (`S27`).
3. **Upstream `luthebao/mcgame` (`U1–U4`):** **0 commit sau `da07d971` (06/10/2026)**, giấy phép `Apache-2.0`, không có source H5/build client; 2 issue mở về món `1178`.
4. **Còn `KHÔNG TÌM THẤY`:** chi tiết rơi/số lượng con ở `B1`/`B2`/`B4`, *Công Viên Trên Không* (`Z10`), *Tu hành gia tộc* (`1153`), tỉ lệ/bảng thưởng `12-*`, `AABBGuess`/`GHDS`, *Boss Thần Thoại* (`V1`), *Sổ Tay Ma Thú Neo* (`V2`), danh sách event `2025–2026` trên `4399` (`F4`).

---

## 2. Bảng tổng hợp

| `id` | **Tên tính năng** | **Nguồn gốc** | **Luật chơi & điều kiện** | **Phần thưởng** | **Hiện trạng UI/RPC/Asset trên Flash & H5** | **Cần sửa gì ở Server / Flash / H5** | **Độ phức tạp triển khai** |
|---|---|---|---|---|---|---|---|
| `T1` | 11 nhiệm vụ Tết (`1686–1689`, `1691–1693`, `1762–1765`) | Lezi `tbl_045/046/047` (`S01`) | Khớp `PLAN_FIX85_ROADMAP.md`; **ĐÃ ĐÓNG ở `FIX_86` (`33448bb7`)**; không có nguồn lịch/tỉ lệ/giới hạn gốc | 500 bạc khoá, 700/1000/1500 kim phiếu, túi `1158–1160`, lệnh kỳ `731` + EXP (DB mình) | Chạy qua menu NPC 243; không hiện sổ nhiệm vụ | Đã xong `FIX_86` (a) | `M` |
| `L1_5353` | Ảo Cảnh Tầm Bảo (`幻境寻宝`, 38) | VPT `5353` (`S09`), DB | CN cách tuần 15:00–17:00 (báo danh 15:00–15:30), lv50+, 20 tầng, kênh 6; chìa Đồng/Bạc/Vàng 1h30p | Mảnh Vỡ Anh Hồn, Thiên Phú Thạch, Bảo Thạch, Hắc Nhân Mã, túi `4612–4616` | DB map `535–557` **chỉ có 4 NPC** (`2068, 2069, 2070, 2075`), 0 quái | Server: thêm NPC/quái 20 tầng, rương, BXH (a) | `L` |
| `L1_4219` | Không Gian Đa Chiều (`次元空间`) | VPT `4219` (`S10`) | lv50+, 60 phút, nhận Sách `2352` (1 ngày) từ Reck (`1166`); tầng 1 bắt buộc bay, tầng 2 không bay | Tầng 1: Tinh Túy Linh Giáp, Thâm Lam Tinh; Tầng 2: Tẩy Tủy Đan, sách EXP | Map `516/577`, NPC `1166/1172/2199–2201` có sẵn | Server: nối cửa vào, kiểm bay, phiên 60p, thưởng (a) | `M` |
| `L1_197` | Bang Hội Chiến (`公会战`) | VPT `197` (`S11`) | Báo danh T4–T5, đánh T6 20:00–20:50 (mở 19:45, đóng 21:00); bang lv2+, quỹ >20tr, phí 3tr, tối đa 16 bang, 100 điểm hành động | EXP/quỹ bang, thưởng hạng | Map `54`, NPC `211` có sẵn | Server: ghép cặp, chiến trường, điểm hành động (a) | `L` |
| `L1_837` | Vô Ưu Viễn Chinh (`无忧远征`, 34) | VPT `837/5356` (`S12`) | T6 12:00–T7 23:59, lv50+, 24 khu × 101 thành; 20 Thảo phạt + 25 Rèn luyện/ngày; 60 thành mở Boss | Điểm Anh Linh, Thiên Phú Thạch, Định Hướng Phù, Huy Chương, EXP | Chiếm thành đã lưu DB, thắng thua công thức | Server: trận thật, giới hạn giờ mở (a) | `L` |
| `L1_198` | Đoạt Bảo Kỳ Binh (`夺宝奇兵`) | VPT `198` (`S13`) | T7 19:00–21:00 (đăng ký 19:00–19:15), lv40+, 5 nhóm kênh 3–7, phí 100k–900k bạc, buff mệt 50s | Kho tàng ngẫu nhiên đội thắng | NPC `47`, map `101` có sẵn | Server: ghép Đỏ/Xanh, Thủ Hộ Thú, đoạt bảo (a) | `L` |
| `L1_237` | Thi Câu Cá (`钓鱼大赛`) | VPT `237` (`S14`) | CN 14:00–15:00, kênh 1, lv50+, đã học Câu Cá; mồi 2–5 giá 30/80/160/200đ; bảo rương 10đ; cá vàng >150đ | Top 3 danh hiệu/thành tựu, cá đổi tiền/EXP, bù 7 ngày | NPC `1572/1595`, map `102` có sẵn | Server: lịch CN, đổi cá, BXH, bảo rương (a) | `M` |
| `L1_6127` | Sổ Tay Ma Thú (`49`) | VPT `6127` (`S15`) | **10 lượt/ngày** (VPT/client mặc định) vs **16 lượt/ngày** (`boss-daily.md`); hơn Boss 10 cấp không nhận quà | Nguyên liệu, cánh, lông vũ, Hắc Diệu Thạch (khoá trừ Ma Tâm) | Đã có code chạy | Server: chờ duyệt 10 vs 16 (a) | `S` |
| `L1_196` | Đấu Trường Pet (`宠物大PK`, 77) | VPT `196` (`S16`) | lv35+, tổ A–E (2–5 pet), 20 lượt/ngày (+10 mua), chờ 10p, Top 200 thưởng bảo trì | Điểm đổi shop | Đã có code 1 server (`app/petarena`) | Khớp VPT `196`, không sửa (a) | `S` |
| `L2_199` | Trận Chiến Achilles | VPT `199/4213` (`S18`) | T7 19:00–22:00, lv50+, kênh 1, 1v1, Gai tối đa 5 lần/người | Điểm đấu trường, Huy chương Achilles | Chưa có đầy đủ | Server: 1v1, Gai Achilles, lịch T7 (a) | `L` |
| `L3_86` | Thú Vương Tranh Bá (`兽王争霸`, 86) | Lezi `Language.as` (`S04`) | **lv95+**, 8v8 pet, phí 300 kim phiếu, 9:00–21:00, 20 lượt miễn phí, thắng +21/thua +7đ, mua thêm tới 100 vàng/lần | Huy chương `7331–7333` (8h/5h/3h) | KHÔNG có trên Flash 490 & H5 | Vá client + panel/RPC mới (c) + server | `XL` |
| `L3_DOTA` | Đấu Trường Tu La (`修罗战场`, 44) | Lezi `DOTA_PANEL[36]` (`S04`) | T7 15:30 mở (lv80+, kênh 4/5, ≤60 người/kênh), 16:00 đánh, **17:00** (Lezi) / **18:00** (client Việt `Language.as:7577` + Funmily) hết; 3 đường × 2 trụ, lính 3p/đợt | Thắng/Thua/Top 10 (≥30đ) | Panel có sẵn, map `78` có sẵn, đang khoá | Server: khung MOBA 3 đường, trụ/lính (a) | `L` |
| `L3_AWAKEN` | Thức Tỉnh / Thất Cảm (`人物觉醒`) | Lezi (`S04`) + 4399 (`S31`) + Lezi web (`S32`) | lv80+, 7 cảm × 10 cấp (DB 77 bậc); thất bại **`+5%`/lần** (tối đa 100%, thành công reset 0); **tổng cộng cả 7 cảm nhận 9 điểm** (1đ ở cấp 11/22/33/44/55; 2đ ở cấp 66/77) | Tăng chỉ số + tổng 9 điểm thiên phú kỹ năng | Đã có code (`app/awaken`), hiện `AwakenPityStepPercent = 1` | Server: điểm đã đúng; chờ chốt giữ 1% hay đổi 5% (a) | `S` |
| `L3_TAOJIN` | Đào Kim Ma Lực (`魔力淘金`) | Lezi (`S04`) | 4 món/lần, 3 làm mới miễn phí/ngày, mua cả 4 giảm 10%, đồ khoá | Vật phẩm ưu đãi (khoá) | KHÔNG có trên client; mã 84 trùng | Cấp mã ≠84 + panel/RPC (c) | `XL` |
| `Z4` | Mật Đạo Phản Kích Chiến (`密道反击战`) | 4399 local raw (`S40`) + DB (`S22`) | **3 map riêng (`140104–140106`)**, 21:00–22:00 hằng ngày, vào qua Trưởng Cận Vệ Mật Đạo ở Lê Dương Bắc, lv30+, phí 20 vàng, tối đa 1h (tính cả offline). Quái theo cấp người chơi (nhóm theo người cao nhất) | **200% EXP** quái cùng cấp; NV `1850` (4 loại × 100 con): 1 Đông Huyền Lệnh Kỳ (Lục) | DB có map `140104–140106`, quái `448–452`, NPC `61/300/1119`, NV `1850`; Go chưa xử lý NPC `61/1119` | Server: nối NPC `61/1119`, phiên 1h, phí 20 vàng, 200% EXP, lịch 21–22h (a) | `M` |
| `Z5` | Dê Con / Dương Đà (`咩咩羊` / `魔战空间`, map `47`) | VPT `4106` (`S33`) + 4399 (`S34–S36`) + DB (`S22`) | **Loại `(a)` — đã có trong DB.** VPT `4106` (2010): (1) Quyến Cố Thành lv80+, 175 Kim phiếu/Vàng; (2) hạ Chiến Ma Phục Ma Cốc kênh 1 lv50+, miễn phí 1h (cần hết Buff Khuyết Dưỡng để vào lại). 4399 (2009): lv30+, 50 vàng, 1h. Gom 4 linh kiện `1879–1882` + 1 `Quy Nguyên Đơn (Thần Thú)` ghép tại Nghiên Cứu Gia XX Đông Huyền Thành. Tỉ lệ rơi `%`: **KHÔNG TÌM THẤY** | Thần thú cơ giới Dê Con (`565/728/1417`) + drop phụ: Quy Nguyên Đơn, sách 1.5x EXP, Thăng Tinh Thạch, Kim Cương, sách gặp/không gặp địch, chìa may mắn, loa, Tẩy Tủy Đan | DB có map `47`, pet `565/728/1417`, 4 linh kiện `1879–1882`, NPC `242/1094`; drop rate hiện = `0` | Server: mở cửa NPC `242/1094`, bật drop `1879–1882` & ghép pet **(a)** | `M` |
| `Z6` | Thế Giới Số (`数码宝贝世界`, 578–580) | Lezi `112529` (`S30`) + DB (`S22`) | **lv151+**, ≥2 người, phí 500k bạc + Thời Không Đăng `5973` (24h, mỗi người 1 vé), hạn **180 phút**, 1 lần/24h, chọn độ khó, đội trưởng không đổi, đổi kênh bị đẩy ra. 4 giai đoạn: 30 Mảnh Thần Lực → Chiến Đấu Bạo Long & Cương Thiết Gia Lỗ Lỗ → mê cung cổng tầng 2 → 30 Bánh Răng Hắc Ám, Ác Ma Thú 2 dạng | EXP lớn, lông vũ, nguyên liệu bậc 5, thần khí phụ (thiếu item ID/tỉ lệ) | Map `578–580`, 30 NPC map `579`, quái `2154–2163`, NV `50332–50336`, vé `5973` có sẵn; thiếu đội hình & cửa nối `579/580` | Server: nối cửa, đội hình `2154–2163`, 4 giai đoạn NV; còn thiếu sơ đồ nối cổng map `579` (a) | `M` |
| `Z7` | Chu Ma Điện (`诸魔殿`, 2005) | VPT `4156` (`S26`) + 4399 `146045` (`S28`) + Lezi `107777` (`S29`) + DB (`S22`) | lv120+, ≥3 người, kênh 7, **13:00–14:00** (vào 13:00–13:05, ≤5 đội/ngày, 1 lần/ngày). 13:07 quái chủ động. **2 đợt Thống Lĩnh**: đợt 1 lúc 13:15 (hồi sinh 5p) tới 13:35; đợt 2 lúc 13:35 kèm Chư Ma Vương (25p, hạ Thống Lĩnh trước Ma Vương). Sách Không Gặp Địch vô hiệu | Bảo Rương Ma Điện (1/người, 5p biến mất, mở xong truyền tống ra): EXP, ngân phiếu, Linh Hồn Thạch, Quang Chi Dực, lông vũ, công thức, đạo cụ cải tạo cánh. Tỉ lệ `%`: **KHÔNG TÌM THẤY** | Map `2005`, NPC `1776/1778`, quái `1240–1252` có sẵn; thiếu đội hình | Server: đội hình `1240–1252`, lịch `13:00–14:00`, 2 đợt + rương (a) | `M` |
| `Z9` | Sào Huyệt Cương Thi (`僵尸洞窟`, 2010–2012) | VPT `10422` (`S37`) + 4399 `765052` (`S38`) + Lezi `112007` (`S39`) + DB (`S22`) | lv50+, vé `Giấy Chiêu Mộ Binh Đoàn Cương Thi / 僵尸派对邀请函` (hạn 24h, 1 lần miễn phí/ngày; bản 2022/2024 cho mua thêm lượt). 3 tầng; mỗi tầng **10 quái tên na ná**, **10 phút** chọn **5 con đúng** (đúng +1 Cổ Đồng, sai -1 Cổ Đồng). Tầng 3 gom **12 Cổ Đồng** gọi Vua Cương Thi (`1942`) | EXP người/pet, ngân phiếu, Túi Quà Tết Trung Nguyên Kinh Hỷ (`中元节礼包`: phi hành khí/thời trang); Cổ Đồng dư đổi EXP | Map `2010–2012`, NPC `1938–1940/1633`, script `1942`, NV `5468/5471` có sẵn | Server: mini-game 10 quái/10p, gọi boss `1942`, lịch Trung Nguyên (a) | `M` |
| `Z11` | Thiên Sứ Hạ Phàm (`12-*`) & NV Bang (`11-1`) & Tu hành gia tộc (`1153`) | VPT `4258` (`S27`) + DB (`S22`) | `11-1` (302 dòng): lv30+. **`12-*` (92 dòng, VPT `4258`):** xác nhận là nhiệm vụ **kỳ ngộ ngẫu nhiên 3 bậc** (Bình thường / Trung cấp / Cao cấp); không ghi tỉ lệ/thưởng. `1153`: KHÔNG TÌM THẤY | `11-1`: EXP, cống hiến, quỹ bang. `12-*`: tùy bậc (không có bảng) | DB có 302 NV `11-1`, 92 NV `12-*`; NPC `1153` chỉ có menu | Chờ nguồn tỉ lệ/thưởng `12-*` & luật `1153` (a) | `M` |
| `F1` | Quét phụ bản đơn | 4399 local raw (`S41`) | Phải tự vượt 1 lần trước; lv100+ (hoặc cuộn); thường tốn bạc, nhanh tốn vàng | Thưởng theo độ khó | Đã có `taskSweepSure` | Server: đối chiếu điều kiện & phí (a) | `S` |
| `F2` | Quét nhiều phụ bản (`autoTaskSweepSure`) | 4399 local raw (`S41`) | Chọn tối đa 5–6 phụ bản (Flash có bảng 6); chưa có nguồn phí bảng 6 ô | Như `F1` | Flash có bảng; H5 không gọi RPC | Server: thêm `autoTaskSweepSure/Cancel` (a), H5 (b) | `M` |
| `F5` | Khối Ma Thuật (`魔法方块`) + Cân Đá + Nông Trại Bậc Thầy | Lezi `ANNIVERSARY_LANG[22–24]` (`S04`) | **Không mâu thuẫn.** *Khối Ma Thuật* (`[24]`): **1 ván/ngày, 15 bước miễn phí/ván** (+10 vàng/bước). *Nông Trại* (`[22]`): 1 ván/ngày, 3 thuốc nổ miễn phí (+50 vàng). *Cân Đá* (`[23]`): 1 ván/ngày, cân 10 viên, 3 xẻng miễn phí (+20 vàng), xem trộm 50 vàng | Điểm sự kiện & BXH | Panel có sẵn Flash & H5; thiếu 6 RPC CubeMaster | Server: 6 RPC CubeMaster (a) | `M` |
| `V1` | Boss Thần Thoại | `S25` (chỉ tham khảo search) | Mở đầu bằng *Asatigon*, siêu khó | KHÔNG CÓ NGUỒN | Chưa có | Chưa đủ dữ liệu | `XL` |
| `V3` | Pet Thần Thú & ảo hoá | `S25` (chỉ tham khảo search) | Pet thường vs Thần Thú; pet cũ làm pet phụ/ảo hoá | Chỉ số + ngoại hình | DB có pet Ảo Hóa Cam | Cần model riêng nếu thêm mới (c) | `XL` |

---

## 3. Ghi chú chi tiết (trích dẫn raw & độ tin cậy)

- **`B1` — Chu Ma Điện (`S26`, `S28`, `S29`) & Thiên Sứ Hạ Phàm (`S27`):**
  - `S26`: `temp/cn_research/new_features_2026/raw/vpt/vpt_4156_chu_ma_dien.html`
  - `S28`: `temp/cn_research/new_features_2026/raw/4399/4399_146045_zhuma.html`
  - `S29`: `temp/cn_research/new_features_2026/raw/lezi/lezi_107777_zhuma.html`
  - Cả 3 nguồn khớp hoàn toàn: `13:00–14:00` hằng ngày, kênh `7`, lv`120+`, nhóm `≥3`, báo danh `13:00–13:05` (tối đa `5` đội, rời ra không vào lại), `13:07` quái chủ động đánh, **đợt 1 Thống Lĩnh lúc `13:15`** (bị hạ `5` phút sau hồi sinh lặp lại cho tới `13:35`; chưa hạ hết trước `13:35` thất bại/trận cuối không thưởng), **đợt 2 Thống Lĩnh + Chư Ma Vương lúc `13:35`** (có `25` phút; theo VPT `4156` phải hạ Thống Lĩnh trước Ma Vương nếu không quái bỏ chạy). Thắng ra hàng loạt Bảo Rương Ma Điện (`1` rương/người, `5` phút không nhận biến mất, mở xong truyền tống ra). Không có nguồn gốc nào ghi số lượng con Thống Lĩnh mỗi đợt hay tỉ lệ `%` mở từng món trong rương.
  - `S27` (`raw/vpt/vpt_4258_thien_su_ha_pham.html`, đăng `2011-05-08`): xác nhận *Thiên Sứ Hạ Phàm* là nhiệm vụ kỳ ngộ ngẫu nhiên gồm 3 bậc (*Bình thường*, *Trung cấp*, *Cao cấp*); không có tỉ lệ kích hoạt hay bảng thưởng.
- **`B2` — Thế Giới Số (`S30`):** `temp/cn_research/new_features_2026/raw/lezi/lezi_112529_shuma.html` (đăng `2024-08-09`). Đủ thông tin tổng thể: `lv151+`, `≥2` người, `500.000` bạc + `Thời Không Đăng (5973)` hạn `24h` (mỗi người phải có), `180` phút, `1` lần/`24h`, chọn độ khó, đội trưởng mặc định không đổi (đổi kênh bị đẩy ra), 4 giai đoạn (30 Mảnh Thần Lực từ Tiểu Q Thú → Chiến Đấu Bạo Long & Cương Thiết Gia Lỗ Lỗ → mê cung cổng tầng 2 → 30 Bánh Răng Hắc Ám → Ác Ma Thú 2 dạng), thưởng EXP lớn, lông vũ, nguyên liệu hiếm bậc 5, thần khí phụ. **Chưa tìm thấy:** sơ đồ nối cổng cụ thể của `30` NPC map `579`, đội hình quái (`formation`), và item ID/tỉ lệ thưởng.
- **`B3` — Thức Tỉnh (`S31`, `S32`, `S04`):**
  - `S31`: `temp/cn_research/new_features_2026/raw/4399/4399_a1196565_awaken.html`
  - `S32`: `temp/cn_research/new_features_2026/raw/lezi/lezi_109645_awaken.html` (đăng `2014-10-31`)
  - Trích nguyên văn: `失败后下次觉醒的成功率将提升5%，最高可达到100%，觉醒成功后附加的成功率将清零` và `每感觉醒后可获得觉醒点数，总共有9点`.
  - Đối chiếu DB/review: `9` điểm là **tổng cộng cả 7 cảm** (`1` điểm ở cấp `11, 22, 33, 44, 55`; `2` điểm ở cấp `66, 77`). Code `internal/application/awaken/gacha.go` hiện đang đặt `AwakenPityStepPercent = 1` (chờ Claude quyết định đổi sang `5` hay giữ `1`).
- **`B4` — Dê Con / Dương Đà (`S33–S36`, `S22`):**
  - `S33`: `temp/cn_research/new_features_2026/raw/vpt/vpt_4106_khong_gian_ma_chien.html` (`2010-09-24`)
  - `S34`: `temp/cn_research/new_features_2026/raw/4399/4399_9831_mozhan.html` (`2009-09-25`)
  - `S35`: `temp/cn_research/new_features_2026/raw/4399/4399_9862_mozhan.html` (`2009-09-25`)
  - `S36`: `temp/cn_research/new_features_2026/raw/4399/4399_34838_miemieyang.html` (`2009-10-07`)
  - **Trong DB đã có sẵn (loại `(a)`):** pet `565` (*Dê Con*), `728` (*Dê Con II*), `1417` (*Dê Con II【Tiến Hóa】*); map `47` (*Không Gian Ma Chiến*); 4 linh kiện `1879` (*Đầu Quái Vật*), `1880` (*Tay Chân Quái Vật*), `1881` (*Nguồn Năng Lượng*), `1882` (*Thân Quái Vật*); NPC `242` (*Cổng Dịch Chuyển Không Gian Ma Chiến*) & `1094` (*Cổng Vào Không Gian Ma Chiến*). Công thức ghép: đủ 4 linh kiện `1879–1882` + `1` viên *Quy Nguyên Đơn (Thần Thú)* tại *Nghiên Cứu Gia XX* Đông Huyền Thành. Drop rate hiện tại trong DB = `0`; tỉ lệ rơi `%` gốc **KHÔNG TÌM THẤY**.
- **`B5` — Sào Huyệt Cương Thi (`S37–S39`, `S22`):**
  - `S37`: `temp/cn_research/new_features_2026/raw/vpt/vpt_10422_binh_doan_cuong_thi.html`
  - `S38`: `temp/cn_research/new_features_2026/raw/4399/4399_765052_jiangshi.html`
  - `S39`: `temp/cn_research/new_features_2026/raw/lezi/lezi_112007_jiangshi.html` (`2022-08-11`)
  - Khớp nhau về luật cốt lõi: lv`50+`, nhận vé `Giấy Chiêu Mộ Binh Đoàn Cương Thi / 僵尸派对邀请函` (hạn `24h`, `1` lần miễn phí/ngày; bản `2022/2024` cho phép mua thêm lượt ở NPC/shop sự kiện), `3` tầng/vòng, mỗi tầng `10` quái tên na ná, `10` phút chọn đúng `5` quái (đúng `+1` Cổ Đồng + EXP/ngân phiếu, sai `-1` Cổ Đồng), tầng `3` dùng `12` Cổ Đồng gọi Vua Cương Thi (`1942`) nhận *Túi Quà Tết Trung Nguyên Kinh Hỷ* (`中元节礼包`).
- **`T1` (`S01`), `L3` (`S04`), `L4–L6` (`S02, S05–S08, S22`), `S40` (Mật Đạo), `S41` (Quét phụ bản):** giữ nguyên như trước, đã cập nhật trích dẫn `S40` (`temp/cn_research/web_data/4399_guides/682ff9a81eeee4ee.html`) và `S41` (`temp/cn_research/web_data/4399_guides/18b479e69a382ec4.html`).

---

## 4. Upstream `luthebao/mcgame` (`U1–U4`)

| Mục | Kết quả | Có đáng lấy không? |
|---|---|---|
| **Truy cập & commit (`U1`)** | `HTTP 200`, nhánh `main`, `pushed_at=2026-10-06T01:19:04Z`, `19 stars`. **0 commit sau `da07d971`** | Không có commit mới để lấy |
| **PR & Issue (`U2`)** | 1 PR đóng (`#1`, trước `da07d971`). **2 issue mở** (27–28/11/2026): *Túi Quà Kim Ngưu (`1178`) trả nhầm boss `455`* (trong `MCG-Copy` món `1178` không lỗi; xem thêm 14 món sai khác ở `REVIEW_RESEARCH_NEW_FEATURES.md` mục 5) | Đã đối chiếu trong review |
| **Source H5 / Flash (`U3`)** | **Không có** | Không giúp mở khoá việc loại `(c)` |
| **Giấy phép (`U4`)** | Không đổi (`Apache-2.0`) | An toàn giữ nguyên |

---

## 5. Mâu thuẫn giữa các nguồn

| Chủ đề | Nguồn 1 | Nguồn 2 |
|---|---|---|
| **Số lượt Sổ Tay Ma Thú/ngày** | VPT `6127` (`S15`) & mặc định client: **10 lần/ngày** | `docs/memory/boss-daily.md`: **`total = 16`** |
| **Cấp vào Thế Giới Số** | `data_tbl_map` (`578–580`): **lv 60** | Lezi `112529` (`S30`) & `data_tbl_quest` (`50333–50336`): **lv 151+** |
| **Giờ kết thúc Đấu Trường Tu La** | Lezi `DOTA_PANEL[36]` (`S04`): **17:00** | Client Việt `Language.as:7577` + Funmily: **18:00** |
| **Cấp & phí vào Không Gian Ma Chiến** | 4399 (2009, `S34–S36`): **lv30+, 50 vàng**, 1h | VPT `4106` (2010, `S33`): Quyến Cố Thành **lv80+, 175 Kim phiếu/Vàng**; Phục Ma Cốc **lv50+, miễn phí 1h** |
| **Số phụ bản quét cùng lúc (`F2`)** | `4399` cũ (`S41`): 100+ chọn 1/5, 120+ chọn 2 | Flash 490 local: bảng chọn tối đa **6** |

*(Đã bỏ dòng mâu thuẫn **Khối Ma Thuật** — thực tế không mâu thuẫn: mỗi ngày `1` ván, trong ván có `15` bước miễn phí.)*

---

## 6. Chỗ sai ở mục 1 của `PLAN_RESEARCH_NEW_FEATURES.md`

1. **Ảo Cảnh Tầm Bảo (`535–557`, mục 1.2):** DB sandbox chỉ có **`4` NPC** (`2068, 2069, 2070, 2075`) và `0` quái (không phải đủ NPC lên/xuống 20 tầng).
2. **Dê Con / Dương Đà (`Z5`, mục 1.4):** Trong DB & client **ĐÃ CÓ** (pet `565/728/1417`, map `47` Không Gian Ma Chiến, 4 linh kiện `1879–1882`, NPC `242/1094`) — là loại **(a)**, không phải loại `(c)` hay "không có trong bảng dữ liệu".
3. **Mật Đạo Phản Kích Chiến (`Z4`, mục 1.2):** Là **3 map riêng (`140104–140106`)** mở `21:00–22:00`, vào từ Lê Dương Bắc, phí `20` vàng, `200% EXP` (`S40`), không phải buff EXP cho quái ngoài map Lê Dương Bắc.
4. **Thế Giới Số (mục 1.2):** Nguồn Lezi (`S30`) và nhiệm vụ `50333–50336` xác nhận cấp thật là **`151+`**, không phải `60`.

---

## 7. Danh sách `KHÔNG TÌM THẤY`

Xem chi tiết kèm ≥5 truy vấn đã thử tại [open_questions.md](../temp/cn_research/new_features_2026/open_questions.md):
- **`B1` (Chu Ma Điện):** số lượng con Thống Lĩnh cụ thể từng đợt & tỉ lệ `%` mở từng vật phẩm trong Rương Ma Điện.
- **`B2` (Thế Giới Số):** sơ đồ nối cụ thể `30` NPC/cổng mê cung map `579`, đội hình quái (`formation`) chi tiết và item ID/tỉ lệ thưởng.
- **`B4` (Dê Con):** tỉ lệ rơi `%` cụ thể của `4` linh kiện `1879–1882` trong map `47`.
- Các mục cũ còn mở: `T1` (lịch/tỉ lệ/giới hạn gốc), `L1_276`, `L2` (5 bài VPT thiếu), `Z8` (bảng quái/rương từng tầng Ảo Cảnh), `Z10` (*Công Viên Trên Không*), `Z11` (chỉ còn tỉ lệ/thưởng `12-*` và *Tu hành gia tộc* `1153`), `F4` (list event `2025–2026` trên 4399), `F5` (chỉ còn `AABBGuess` và `GHDS` — đã có *Khối Ma Thuật*, *Cân Đá*, *Nông Trại* ở `S04`), `V1`, `V2`, `V4`.

---

## Tự kiểm 10 con số ngẫu nhiên (mục 3.4)

| # | Con số trong báo cáo | Nguồn gốc (`file_raw`) | Khớp? |
|---|---|---|---|
| 1 | `1693` cần 4 chữ `新/年/快/乐`, thưởng `1160` | `T1_lezi_tet.txt` (`tbl_045/046/047`) | Đạt |
| 2 | `npc_579 = 30` | DB read-only (`S22`) | Đạt |
| 3 | `npc_huanjing = 4` (`535–557`) | DB read-only (`S22`) | Đạt |
| 4 | `guild_11_1_quests = 302` | DB read-only (`S22`) | Đạt |
| 5 | `angel_12_quests = 92` | DB read-only (`S22`) | Đạt |
| 6 | `Thú Vương Tranh Bá`: lv95+, phí `300` kim phiếu, `20` lượt/ngày, thắng `+21`/thua `+7` | `L3_lezi_lang_utf8.txt` (`PET_ARENA_KING_U[29][39]`) | Đạt |
| 7 | `Đấu Trường Tu La`: `15:30` mở, `16:00` đánh, `17:00` (Lezi) / `18:00` (client Việt), `60` người/kênh | `L3_lezi_lang_utf8.txt` (`DOTA_PANEL[36]`) + `Language.as:7577` | Đạt |
| 8 | `Thức Tỉnh`: fail **`+5%`/lần** (tối đa 100%, reset 0); **tổng cộng cả 7 cảm = `9` điểm** (đã sửa lỗi cũ ghi "+9đ mỗi cảm") | `raw/4399/4399_a1196565_awaken.html` (`S31`), `raw/lezi/lezi_109645_awaken.html` (`S32`), `AWAKEN_PANEL[12]` (`S04`) | Đạt (đã đính chính) |
| 9 | `Sổ Tay Ma Thú`: VPT `6127` ghi `10` lần/ngày vs `boss-daily.md` ghi `16` | `L1_vpt_guides.txt` (`S15`) + `docs/memory/boss-daily.md` | Đạt |
| 10 | Upstream `luthebao/mcgame`: `0` commit sau `da07d971` (`2026-10-06T01:19:03Z`), `Apache-2.0` | `raw/github/commits_after_da07d971.json`, `repo.json` | Đạt |
