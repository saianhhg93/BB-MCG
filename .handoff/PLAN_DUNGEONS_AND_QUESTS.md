# MASTER PLAN: Phụ bản và Nhiệm vụ

**Trạng thái:** **ĐÃ DUYỆT** ngày 26/12/2026. Người dùng chốt cả 9 điểm D1–D9 theo đề xuất. Các cụm sau viết TASK khi cụm trước PASS.
**Tiến độ (cập nhật 27/12/2026):** `FIX_66` xong, PASS ở `07e403a3`. Cụm `FIX_67` cũ xong dưới mã **`FIX_77`** (`daae0aab`). 6 cụm còn lại mang mã **`FIX_79` → `FIX_84`**, bảng đổi số ở mục 3. Tiếp theo: `.handoff/TASK_FIX79.md`.
**Người lập:** Claude (Architect). **Người thi công:** Gemini. **Ngày:** 26/12/2026. **Nền:** `2da79005` (sau `FIX_64`, `FIX_65`).
**Cách làm:** chỉ đọc code Go, client Flash, client H5 và DB cục bộ (`default_transaction_read_only=on`). Không sửa code, không ghi DB, không commit. **Chưa chơi thử trong game**, nên các hiện tượng nhìn thấy trên màn hình là suy ra từ code.

**Ký hiệu:** `KHỚP` chạy đúng. `LỆCH` chạy nhưng sai luật hoặc sai số. `THIẾU` chưa làm. `LỖI` có làm nhưng hỏng.
**Nguồn đối chiếu:** VPT = bài hướng dẫn chính thức tiếng Việt đã lưu ở `temp/cn_research/web_data/vpt_guides`. DB = bảng `data.*` cục bộ.

## 0. Tóm tắt

1. **Nhiều phần thưởng đang nhận được mà không cần đánh.** Thí Luyện và Kiếp Nạn Vô Ưu (server gọi là Cửu Tầng Boss) ghi "đã qua" ngay khi bấm nút. Treo máy và quét nhanh trả thưởng không kiểm thời gian, không giới hạn số lần.
2. **Phó bản thường chỉ có Kho Báu Đại Mạc đi hết các tầng được.** Lục Tiên Cảnh, Lang Huyệt và Liệt Diễm Thâm Uyên kẹt ở tầng 1 vì server không xử lý cổng tầng.
3. **Vé phụ bản đang miễn phí.** Nhiệm vụ mở phụ bản ghi phí 100.000–900.000 bạc, server không trừ.
4. **1.395 nhiệm vụ vòng không trả EXP và bạc.** 712 nhiệm vụ treo thưởng giao sai mục tiêu.
5. **Chat lặp khi mua shop** do server gửi lại "nhận nhiệm vụ" cho mọi nhiệm vụ đang làm sau mỗi lần mua.

Đề xuất 8 cụm. Số ban đầu là `FIX_66` đến `FIX_73`, nay đổi theo bảng ở mục 3. Bắt đầu bằng `FIX_66`: sửa lõi nhiệm vụ và khoá các cửa nhận thưởng miễn phí. 9 điểm ở mục 4 đã chốt theo đề xuất.

## 1. Hiện trạng Phụ bản

Đường dẫn rút gọn: `npc/` = `internal/presentation/rtmp/handlers/npc/`, `app/` = `internal/application/`.

| Hệ thống | Trạng thái | Hiện trạng thực tế | Căn cứ |
|---|---|---|---|
| **Cửa vào phó bản thường** | LỆCH | Chỉ kiểm cấp và vé của người bấm. Cả nhóm bị kéo theo trưởng nhóm, không ai kiểm cấp hay vé của thành viên. Không có số người tối thiểu, không có giờ (VPT: 180 phút), không tách phiên: hai nhóm vào cùng map sẽ gặp nhau | `npc/instance_doors.go` `enterClassicInstance`; `utils/group_transport.go` |
| **Vé phụ bản (NPC 200)** | LỖI | 1 lần mỗi ngày, cho 1–5 vé, DB ghi `rn` = 100.000–900.000 bạc đúng như VPT, nhưng không nơi nào đọc `rn/rt` để trừ | `data_tbl_quest` 1464, 3812, 3985, 5003, 5239, 5453, 50332, 50378 |
| **Kho Báu Đại Mạc** (500–504) | LỆCH | Đi đủ 5 tầng, đủ quái, đủ boss, nhiệm vụ có mục tiêu thật. Lên tầng không cần xong tầng trước. `sceneChange` nhận mã cổng do client gửi mà không kiểm người chơi có đứng ở map đó không, nên có thể nhảy thẳng tầng 5 không cần vé. Pharaoh (NPC 689) không có bảng rơi đồ | `handlers/scene/login.go:158`; `scene/teleport_fallback.go` |
| **Lục Tiên Cảnh** (505–509) | LỖI | Kẹt tầng 1. Cổng là các NPC 968, 970, 972, 994, 995, 1038, 1039, 819; server không xử lý NPC nào | Grep toàn `internal/`: 0 kết quả |
| **Lang Huyệt** (510–514) | LỖI | Kẹt tầng 1. Không có cổng trong DB. 7 nhiệm vụ 3986–3992 không có mục tiêu nên nhận xong trả ngay | `data_tbl_sceneitem_instance`, `data_tbl_quest_require` |
| **Liệt Diễm Thâm Uyên** (517–520) | LỖI | Như Lang Huyệt. 4 nhiệm vụ 5185–5188 không có mục tiêu | như trên |
| **Quỷ Hút Máu** (69) | LỖI | Vào và ra được. Boss Muỗi 1732–1741 không được đưa vào map và không có đội hình trong DB, dù quái 1185–1192 có sẵn. 5 nhiệm vụ 5448–5452 trả ngay. Ba độ khó giống hệt nhau | `npc/npc_script.go` `quy_hut_mau_*` |
| **Mê Huyễn Động** (2003, 2004) | LỆCH | Chạy trọn vòng: Vong Hồn → 2 Chiến Tướng → Cự Ma → cửa ra. Tiến độ chỉ ở RAM, khởi động lại server là mất. Cự Ma Mê Huyễn không có bảng rơi đồ | `app/instancerun/run.go` |
| **Thám Hiểm Di Tích** (582–588) | LỆCH | Đánh 5 nguyên tố, 5 bia đá, 2 boss cuối đủ. Cổng 583–587 mở sẵn, thiếu rương và lính gác. Cửa không đòi vé dù DB có nhiệm vụ mở và vé 6104 | `run.go`; `instance_doors.go` |
| **Thế Giới Số** (578–580) | THIẾU | Vào map 578 trống. Không có đường sang 579, 580. Cửa cho cấp 60, còn nhiệm vụ mở và nhiệm vụ trong map đều cấp 151, vé 5973 | `instance_doors.go` |
| **Phụ Bản Sao / Thập Nhị Tinh Cung** | LỆCH | Vào, đánh, chấm điểm, bảng tổng kết đều có. Quái là chỉ số tự đặt, 144 ải dùng chung một hình (`ResCode 2001`). Chưa trả vật phẩm Tinh Toái như VPT. Thành viên bị trừ lượt nhưng lượt mới chỉ báo cho trưởng nhóm. Lối vào NPC 1700 báo "đang phát triển" | `handlers/starinstance/click.go:74`; `app/starinstance/reward.go` |
| **Hành Lang Vô Tận** (79–86) | LỖI | Đánh được 8 boss có đội hình thật. Không lưu tiến độ, đi thẳng tầng 8 không cần thắng. Chữ tiến độ ghi cứng "Tầng 11", "Tầng 12". Nút thưởng ngày luôn báo "đã nhận". Không có quà lần đầu. Hồ sơ cũ ghi `KHỚP` là sai | `npc_script.go` `hlvt_*`; `classic_instances.go` |
| **Vượt ải / Thí Luyện** (Vùng Đất Rèn Luyện, 558–562) | LỖI | `TrialsStart` ghi đã qua ải **ngay lúc vào**, nhận được ngay thưởng lần đầu và thưởng tuần. Trong map không có quái. Không kiểm cấp 130. Reset 5 lượt theo tuần, còn client và VPT đều ghi mỗi ngày | `app/instance/trials_nine.go:49`; `Language.as` `TRIALS_MAIN_PANEL[20]` |
| **Cửu Tầng Boss** (Kiếp Nạn Vô Ưu) | LỖI | Bấm khiêu chiến là tính thắng, không có trận đấu. Trực tiếp nhận 20 vàng dùng được cả khi chưa qua tầng nào. Cho 3 lượt thưởng mỗi ngày, client và VPT ghi 1. Trả ngân phiếu, VPT trả Linh Vũ và Lông Vũ Ngũ Sắc | `trials_nine.go:193`, `GetNineBossAward`; `NINE_BOSS[32]` |
| **Huyễn Ma Tháp** (Ảo Ma Tháp, 515) | THIẾU | Chỉ có phòng tu luyện. Tháp là map trống, không có tầng, tiến độ luôn 0. `onResetHMTProgress` không trừ 999 vàng. Thưởng tu luyện không phụ thuộc số tầng. Nhiệm vụ lấy vé 4702 khoá cấp 200 | `app/instance/hmt_rooms.go`; `hmt_*` trong `npc_script.go` |
| **Mê Cung / Mê Trận** (2007) | LỆCH | Vào 1 lần mỗi ngày và đi ô được. 14 loại ô đều cho cùng 10.000 EXP và 5.000 ngân phiếu, không có trận đấu hay bẫy. Client tự khai số câu đúng. Không trả rương khi về đích. Server không hiện loại ô vì handler bỏ qua `eventType` | `app/maze/service.go` `ConfirmStep`, `AnswerQuestion`; `handlers/maze/handler.go:132` |
| **Thành Phố Chìm Đắm** (621–645) | LỖI | Chỉ trưởng nhóm bị trừ lượt tuần, thành viên không bị kiểm cấp và lượt. Thắng ải không gửi trạng thái mới, không tự lên tầng. Hết mạng không đưa ra ngoài. Đậu từng ải (20, 30, 50, 100, 200) không được trả. Bảng ghi top 1 nhận 3 quà, server luôn trả 1. Hạng nhận được ngay trong tuần. 25 map không có quái trong DB | `app/sunken/service.go` |
| **Viễn Chinh Vô Ưu** | LỆCH | Chiếm thành có lưu DB, đủ lượt và hồi chiêu. Thắng thua tính bằng công thức so chỉ số, không có trận đấu. Không giới hạn giờ mở (VPT: 12:00 thứ Sáu đến 23:59 thứ Bảy). Thưởng tự đặt | `app/crosspk/contention.go` |
| **Dota** (78) | LỖI | Mỗi lần gọi `dotaPlayerVSNPC` cộng 10 điểm, không có trận đấu. Thưởng thắng và thưởng thua nhận được không cần tham gia | `app/instance/hmt_dota_dxd.go` |
| **Chu Ma Điện** (2005) | THIẾU | Cửa mở 13:00–13:05, không kiểm cấp 120 và nhóm. Map trống | `npc_script.go` |
| **Công viên trên không** | LỖI | Nút vào đưa sang map của Ảo Ma Tháp | `park_enter_` |
| **Ảo Cảnh Tầm Bảo** (535–557), **Không Gian Đa Chiều** (516, 577), **Bí Cảnh** (NPC 2351), **Tu hành gia tộc** (1153), **Sào Huyệt Cương Thi** (2010–2012) | THIẾU | Có map, NPC hoặc menu. Menu báo "đang phát triển", hoặc không có đường vào | `npc_script.go` |

**Dữ liệu quà:** 1.199 loại túi quà có danh sách 30 vật phẩm **giống hệt nhau**, là dữ liệu mặc định. Trong đó có toàn bộ túi Hành Lang, túi tuần Thí Luyện 1-1 đến 1-5 và Bảo Rương Thần Bí 4837. Rương Mật Bảo của từng phụ bản có danh sách riêng.

**Flash và H5:** cả hai gọi cùng RPC, nên các lỗi trên đều ở server và ảnh hưởng cả hai.

## 2. Hiện trạng Nhiệm vụ

### 2.1. Theo nhóm

| Nhóm (type) | Số lượng | Trạng thái | Hiện trạng |
|---|---:|---|---|
| Tân thủ (1) | 140 | LỆCH | Nhận, làm, trả được. Chi phí nhận không bị trừ (19 nhiệm vụ) |
| Chính tuyến (2) | 790 | LỆCH | Chạy được. Có nhiệm vụ boss không đánh được và NPC 421 che menu (mục 2.3) |
| Gia tộc / nghề (3) | 285 | THIẾU | Không có đường nhận. NPC 489 trả lời cứng "không có nhiệm vụ gia tộc". Không nơi nào gửi `onClassQuest` |
| Phụ tuyến (4) | 775 | LỆCH | Như chính tuyến |
| Hoạt động ngày (6) | 812 | LỆCH | Không trừ chi phí (140 nhiệm vụ), không đọc giới hạn `lm`. 18 nhiệm vụ có NPC trả không tồn tại |
| Vòng (7): Trị An, Trừ Ma, Rèn Luyện Pet (bắt pet), Tu Luyện, Bang Hội, Thần Tu, 200 Vòng | 1.395 | LỖI | Nhận, xoay vòng, huỷ được. **Không trả EXP, bạc**. Quà mốc sai (mục 2.2) |
| Treo thưởng (9) | 712 | LỖI | Giao sai mục tiêu nên không làm được. Thiếu thưởng |
| Trưởng thành (10) | 211 | LỆCH | 22 nhiệm vụ không trừ chi phí |
| Bang hội 11-1 | 302 | THIẾU | Không có đường giao |
| Thiên Sứ Hạ Phàm (12) | 92 | THIẾU | Không có đường giao |

### 2.2. Lỗi trong code

| # | Trạng thái | Lỗi | Căn cứ |
|---|---|---|---|
| **Q1** | LỖI | **Chat lặp khi mua shop.** Mỗi lần mua, server gửi lại `onAddChaQuest` cho mọi nhiệm vụ đang làm. Flash và H5 đều in "Nhận nhiệm vụ" mỗi lần nhận callback này. Lặp cả sau trận có tiến độ diệt quái | `shop/handler.go:89`; `quest/notify.go:28`; `combat/battle.go` `EndBattle` |
| **Q2** | LỖI | **Đếm quái hiển thị gấp đôi.** Sau trận gửi số mới rồi gửi tiếp `onUpdateQuestKill`; client trừ thêm lần nữa | `battle.go`; `QuestGuide.as:673` |
| **Q3** | LỖI | **Treo thưởng dùng mục tiêu giả.** Từ mã 2000 trở lên luôn là diệt quái 1 ×5 và nhặt vật phẩm 1 ×3 | `quest/callboard.go:50`; `helpers.go:55` |
| **Q4** | LỖI | **Treo thưởng nhận nhầm nhiệm vụ.** Danh sách hiển thị bỏ các nhiệm vụ đang làm, còn bảng tra vị trí thì không, nên nhận 1 cái rồi mở lại bảng là lệch | `quest/service.go` `LoadCallBoard`, `GetCallBoardQuestID` |
| **Q5** | THIẾU | Treo thưởng không trả 2 nguyên liệu và 1 Lệnh Bài Treo Thưởng (1407). Màu không lưu theo nhiệm vụ. Làm xong một lần thì không bao giờ nhận lại được. Bảng và số lần làm mới mất khi khởi động lại | `callboard_colors.go`; `service.go` |
| **Q6** | LỖI | **Nhiệm vụ vòng không trả EXP, bạc**: DB ghi `award_exp_re=0` và server không có công thức thay thế | `loop_completion.go`; `applyRewards` |
| **Q7** | LỖI | **Quà mốc vòng sai vật phẩm và không hiện trong túi.** Mọi mốc trả vật phẩm 1624, thực ra là *Chìa Khóa Nữ Tỳ*; VPT ghi Bảo Rương Thần Bí (4837). Code đổi sai kiểu danh sách nên mất luôn thông báo của các vật phẩm khác. EXP thưởng thêm không lên cấp | `loop_completion.go:271-339` |
| **Q8** | LỖI | **Quà "chọn 1" trả tất cả.** Client gửi lựa chọn `s`, server bỏ qua. 134 nhiệm vụ có từ 2 quà trở lên | `lifecycle.go` `FinishQuest` |
| **Q9** | LỖI | `takeBuildQuest` luôn báo lỗi: client gửi 1 object, server đòi 2 tham số. Server còn nhận danh sách mục tiêu do client tự khai | `lifecycle.go` |
| **Q10** | LỖI | Không trừ chi phí nhận `rn/rt` (186 nhiệm vụ) | `data_tbl_quest`; `AcceptQuest` |
| **Q11** | LỆCH | Trả nhiệm vụ lỗi giữa chừng thì mất đồ: trừ vật phẩm trước, quà lỗi chỉ ghi log. Không khoá nhân vật, không kiểm NPC. Thông báo lỗi gửi `msg`, client đọc `info` nên hiện rỗng | `service.go` `CompleteQuest`; `lifecycle.go:235` |
| **Q12** | LỖI | Khi đi nhóm, một người gọi lại `battlePlayEnd` cùng mã trận trước khi đồng đội xem xong thì được cộng quái và điểm Tinh Cung thêm lần nữa | `battle.go` `EndBattle`; `combat/service.go:331` |
| **Q13** | LỖI | **Treo máy và quét nhanh:** `autoTaskComplete` không kiểm đã bắt đầu hay đủ giờ. `FinishSweep` cũng vậy và không có giới hạn lượt. Gọi liên tục là có EXP, bạc vô hạn | `autotask_sweep.go:106`; `task_sweep.go:134` |
| **Q14** | LỆCH | Vòng nhận lại sau 10 phút, trong khi mô tả của Bang Hội, Trị An, Rèn Luyện Pet, Tu Luyện, Trừ Ma ghi phải sang ngày mới | `data_tbl_quest_loop.refresh=600` |

### 2.3. Nhiệm vụ kẹt do dữ liệu hoặc NPC

- **NPC menu gán cứng che nhiệm vụ** (`npc/npc_click.go`): **421** Đại Hiền Triết (38 nhiệm vụ nhận, 49 trả), **489** (10 nhận, 26 trả), 1742, 2412, 1637. Mục "nhiệm vụ" của 280, 929, 937, 1227 chỉ hiện câu trả lời cứng.
- **Nhiệm vụ diệt boss không có boss để đánh:** 23 nhiệm vụ, ba nguyên nhân:
  - 19 nhiệm vụ: không NPC và không map nào có quái mục tiêu. `1940, 1943, 1945, 1947, 4589, 4595, 4618, 4635, 4772, 5315, 31592, 31593, 31595, 31607, 31609, 50329, 50330, 50331, 50376`
  - 2 nhiệm vụ: boss chỉ có ở map mẫu 200, người chơi không vào được. `4740, 31526`
  - 2 nhiệm vụ: NPC có đúng quái nhưng `sub_type` chỉ gắn cho nhiệm vụ khác. `4549, 4606`
- **NPC trả không tồn tại:** 1686–1689, 1691–1693, 1762–1765, 5004–5010.
- **Nhiệm vụ rỗng mục tiêu, nhận xong trả ngay:** 229 nhiệm vụ ngày có NPC nhận trùng NPC trả. Một phần đúng ý đồ (như lấy vé). Nhiệm vụ trong phụ bản thì sai, vì bản gốc dùng script riêng.
- **Dòng mồ côi:** 120 dòng yêu cầu, 2 dòng quà, 1 dòng nhiệm vụ trước. Vô hại.

## 3. Lộ trình

Thứ tự theo tiêu chí: chặn lỗ hổng trước, rồi lỗi mọi người gặp hằng ngày, rồi nội dung. Mỗi cụm một lượt Gemini, một lần review, một lần test.

**Đổi số ngày 27/12/2026.** Các mã `FIX_67`–`FIX_69`, `FIX_74`–`FIX_76` đã dùng cho việc khác, `FIX_78` dành cho `PLAN_ARTIFACT_AND_BOSS_DB.md`. Từ nay chỉ dùng cột "Mã mới".

| Mã mới | Số cũ | Nội dung | Quy mô | Phụ thuộc | Trạng thái |
|---|---|---|---|---|---|
| **FIX_66** | FIX_66 | Lõi nhiệm vụ, khoá thưởng miễn phí | Lớn | Không | Xong, `07e403a3` |
| **FIX_77** | FIX_67 | Thưởng nhiệm vụ vòng và treo thưởng | Vừa | 66 | Xong, `daae0aab` |
| **FIX_79** | FIX_68 | Hành Lang, Kiếp Nạn Vô Ưu, Thí Luyện: đánh thật | Lớn | 66 | TASK đã duyệt, chờ `FIX_78` PASS |
| **FIX_80** | FIX_69 | Khung phó bản thường, Kho Báu, Lục Tiên, Mê Huyễn, Di Tích | Lớn | 66, 79 (khung chung) | Chưa viết TASK |
| **FIX_81** | FIX_70 | Lang Huyệt, Liệt Diễm, Quỷ Hút Máu | Lớn | 80 | Chưa viết TASK |
| **FIX_82** | FIX_71 | Thành Phố Chìm Đắm, Tinh Cung | Vừa | 79 | Chưa viết TASK |
| **FIX_83** | FIX_72 | Ảo Ma Tháp, Mê Trận | Lớn | 79 | Chưa viết TASK |
| **FIX_84** | FIX_73 | Nhiệm vụ gia tộc, dữ liệu kẹt, dọn dẹp | Vừa | 77 | Chưa viết TASK |

### FIX_66: Lõi nhiệm vụ và khoá thưởng miễn phí
- **A. Callback:** Q1, Q2. Mua shop chỉ gửi `onSetNpcState` khi trạng thái NPC đổi. Sau trận chỉ gửi `onUpdateQuestKill`; Flash và H5 đều tự tính tiến độ từ số này.
- **B. Nhận và trả:** Q3, Q4, Q8, Q9, Q10, Q11, Q12. Riêng Q7: sửa mã vật phẩm và phần thông báo.
- **C. NPC che nhiệm vụ và boss:** 421, 489, 1742, 2412, 1637 phải hiện nhiệm vụ (khi viết TASK thêm 280, 929, 937, 1227 cùng lỗi). Với 23 nhiệm vụ boss kẹt: khi đang làm, bấm NPC nhận hoặc trả thì đánh ngay với chính quái mục tiêu. Hiểu `sub_type = "-1"` là "không gắn nhiệm vụ".
- **D. Khoá tạm:** Q13 kiểm bắt đầu, đủ giờ, giới hạn lượt. Thí Luyện, Kiếp Nạn, Dota **không ghi thắng và không trả thưởng** khi chưa có trận đấu. `sceneChange` chỉ nhận cổng ở map đang đứng. Mê Trận không tin số câu đúng client gửi. Đặt lại Ảo Ma Tháp phải trừ 999 vàng; trong lúc tháp đóng thì từ chối và không thu.
- **Test:** mua 10 món không in dòng nhiệm vụ nào. Diệt 1 quái bộ đếm tăng đúng 1. Nhận 3 nhiệm vụ treo thưởng liên tiếp đúng cái đã chọn. Quà chọn 1 chỉ nhận 1. Lấy vé Kho Báu trừ 200.000 bạc.
- **Bổ sung khi viết TASK:** phí bằng Chiến tích và Điểm Năng Nổ chưa thu được vì server chưa có cách kiếm hai loại điểm này; xử lý ở mục 2 (T1) của `TASK_FIX66.md`.

### FIX_77 (số cũ FIX_67): Thưởng nhiệm vụ vòng và treo thưởng
- Q5, Q6, Q14; quà mốc theo từng loại vòng; giới hạn `lm`; phí nhận 200 Vòng.
- **Test:** 10 vòng Trị An có EXP tăng dần, mốc 5 và 10 có quà hiện trong túi, hôm sau mới nhận lại được.

### FIX_79 (số cũ FIX_68): Ba hệ vượt ải phải đánh thật
- Khung chung "thắng trận mới ghi tiến độ", lưu DB; các cụm sau dùng lại.
- **Hành Lang:** lưu tầng cao nhất từng người, nhóm vào theo người có tầng thấp nhất, cấp boss theo người cao nhất, túi lần đầu 4926–4933, túi ngày, chữ tiến độ thật.
- **Kiếp Nạn Vô Ưu:** 9 trận boss, thưởng 1 lần mỗi ngày, trực tiếp nhận 20 vàng theo tầng cao nhất đã qua.
- **Thí Luyện:** cấp 130, 5 lượt mỗi ngày, 5 boss, đồng hồ và mạng thật. Dùng quái có nhãn VDRL trong DB (1794–1851).
- **Test:** thua không nhận thưởng. Thoát ra vào lại còn tiến độ. Khởi động lại server vẫn còn.

### FIX_80 (số cũ FIX_69): Khung phó bản thường và 4 phó bản đầu
- Phiên riêng theo nhóm, kiểm cấp và vé từng người, đồng hồ 180 phút, tự đưa ra khi hết giờ, NPC thoát, tiến độ lưu DB.
- Kho Báu: cổng mở khi xong nhiệm vụ tầng, rơi đồ Pharaoh. Lục Tiên: xử lý các cổng tầng. Mê Huyễn: thưởng cuối. Di Tích: vé, rương, lính gác.
- **Test:** 2 nhóm vào cùng lúc không thấy nhau. Đi hết 5 tầng Lục Tiên.

### FIX_81 (số cũ FIX_70): Ba phó bản cần dựng kịch bản
- Dựng lại mục tiêu theo VPT: Lang Huyệt (4 việc giúp dân, trụ phong ấn, 25 dê, Lang Yêu), Liệt Diễm (30 tinh lạp, 12 lính tuần tra...), Quỷ Hút Máu (Tiểu Binh Giáp đến Đinh, Tướng Quân, Quân Sư, Đại Vương).
- **Test:** đi trọn từng phó bản, không trả được nhiệm vụ khi chưa làm.

### FIX_82 (số cũ FIX_71): Thành Phố Chìm Đắm và Tinh Cung
- Chìm Đắm: trừ lượt và kiểm từng thành viên, lên ải, gửi trạng thái sau mỗi trận, trả đậu từng ải, đưa ra khi hết mạng, quà top 3/2/1 trả sau khi hết tuần, thêm quái cho 25 map.
- Tinh Cung: hình quái theo cung, trả Tinh Toái, cập nhật lượt cho thành viên, nối NPC 1700.

### FIX_83 (số cũ FIX_72): Ảo Ma Tháp và Mê Trận
- Tháp: tầng, lưu tầng cao nhất, 6 Ma Ảnh (763–768) thay phiên, bảng hạng tuần, thưởng tu luyện theo tầng.
- Mê Trận: 14 loại ô khác nhau, trận đấu ở ô 11–14, rương khi về đích, thất bại khi hết 25 bước.

### FIX_84 (số cũ FIX_73): Nhiệm vụ còn thiếu và dọn dữ liệu
- Nhiệm vụ gia tộc type 3, 18 nhiệm vụ thiếu NPC trả, dòng mồ côi.

**Để sau, chưa xếp cụm:** nhiệm vụ 11-1, Thiên Sứ Hạ Phàm, Chu Ma Điện, Ảo Cảnh Tầm Bảo, Không Gian Đa Chiều, Bí Cảnh, Công viên trên không, Thế Giới Số, Dota, trận thật cho Viễn Chinh.

## 4. Các điểm đã chốt

**Người dùng duyệt ngày 26/12/2026: cả 9 điểm theo cột "Đề xuất".**

| # | Câu hỏi | Các hướng | Đề xuất |
|---|---|---|---|
| **D1** | EXP, bạc nhiệm vụ vòng lấy từ đâu? DB để 0, VPT chỉ nói "vòng sau cao hơn vòng trước, 10 vòng một chu kỳ" | (a) công thức nhiệm vụ gia tộc có sẵn trong server: hệ số 0,6 → 1,5 qua 10 vòng; (b) bảng riêng bạn đưa | **(a)**. Cấp 100: mỗi vòng khoảng 75.000 → 187.000 EXP và 27.000 → 69.000 bạc. Trả theo mô tả từng loại: Rèn Luyện Pet trả EXP cho pet tham chiến, Thần Tu trả điểm thần tu, bạc chỉ có ở Trị An |
| **D2** | Vòng nhận lại khi nào? DB: 10 phút. Mô tả nhiệm vụ: sang ngày mới | (a) theo ngày; (b) giữ 10 phút | **(a)** cho Bang Hội, Trị An, Rèn Luyện Pet, Tu Luyện, Trừ Ma. Thần Tu (10 phút) và 200 Vòng (72 giờ) đã khớp mô tả, giữ nguyên |
| **D3** | Ai phải có vé phó bản? Server hiện chỉ lấy vé người bấm. Hướng dẫn trong game ghi mỗi người một vé | (a) mỗi người 1 vé; (b) chỉ trưởng nhóm | **(a)** |
| **D4** | Số người tối thiểu? VPT: Mê Huyễn 2, Quỷ Hút Máu 2, Lang Huyệt 3, Liệt Diễm 3, Thí Luyện 2 | (a) theo VPT; (b) cho đi một mình | **(b)**, để thành hằng số đổi được khi server đông |
| **D5** | Thưởng ngày Kiếp Nạn Vô Ưu? VPT có Linh Vũ (3627) và Lông Vũ Ngũ Sắc (3677) nhưng không ghi số lượng | (a) số tự đặt; (b) giữ ngân phiếu | **(a)** mỗi tầng 1 Linh Vũ, thêm 1 Lông Vũ Ngũ Sắc mỗi 3 tầng, quà lần đầu gấp đôi. Đây là số mình đặt, không có nguồn |
| **D6** | 1.199 túi quà trùng nhau xử lý sao? | (a) chỉ sửa túi thuộc cụm đang làm; (b) giữ nguyên | **(a)**. Túi Hành Lang lần đầu theo bảng VPT. Túi không có nguồn sẽ trình bạn duyệt trong từng TASK |
| **D7** | Thưởng treo máy và quét nhanh là số tự đặt | (a) giữ số, thêm kiểm giờ và 5 lượt quét mỗi ngày; (b) tắt | **(a)** |
| **D8** | Menu của hệ thống chưa làm | (a) ghi "chưa mở" và không dịch chuyển vào map trống; (b) giữ | **(a)**, làm trong `FIX_66`. Gồm cả cửa vào Ảo Ma Tháp cho tới `FIX_83` |
| **D9** | Người chơi đã nhận thưởng miễn phí Thí Luyện, Kiếp Nạn | (a) xoá mốc "đã qua" cũ, không thu hồi quà; (b) giữ | **(a)**, làm trong `FIX_79` |

**Không cần chốt vì client và VPT thống nhất:** Thí Luyện 5 lượt mỗi ngày, cấp 130; Kiếp Nạn 1 lần thưởng mỗi ngày; phí lấy vé theo DB.

## 5. Chưa chắc, phải kiểm khi viết TASK

- Ý nghĩa `lm = -1` của nhiệm vụ ngày. Server đang cho mọi nhiệm vụ ngày làm 1 lần.
- Cấp và số lượng quái cho 23 nhiệm vụ boss kẹt: DB không có đội hình, `TASK_FIX66` phải ghi rõ cách lấy cấp.
- 9 boss Kiếp Nạn: đã kiểm khi viết `TASK_FIX79`. Đủ 9 NPC là **1823–1831** (1823 là Ma Chiến), khớp 9 thành tựu 6166–6174. Không NPC nào có đội hình trong DB; bảng ghép ở mục 0 của `TASK_FIX79`, chờ duyệt.
- Một số phó bản không thấy NPC thoát. Chưa kiểm phù và cách bay ra ngoài.

**Kiểm thử hiện có:** test các gói nhiệm vụ, phụ bản, NPC, trận đấu đều pass, nhưng không bắt được lỗi nào ở trên. Go trên máy này mặc định 32-bit nên một số gói không build; phải chạy `GOARCH=amd64 go test ./...`.
