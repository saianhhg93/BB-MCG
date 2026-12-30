# MASTER PLAN: Animation

**Trạng thái:** **ĐÃ DUYỆT** ngày 26/12/2026. D1–D7 chốt theo đúng cột Đề xuất ở mục 6. Cụm đầu: `TASK_FIX74.md`.
**Người lập:** Claude (Architect). **Người thi công:** Gemini. **Ngày:** 26/12/2026. **Nền:** `972340a1` (sau `FIX_68`).
**Cách làm:** đọc code Go, client Flash, client H5, DB cục bộ ở chế độ chỉ đọc, và cache H5 có sẵn trên máy. Không gọi ra ngoài, không sửa code, không ghi DB. **Chưa thử trong game**: các hiện tượng trên màn hình là suy ra từ code và từ khung hình trong cache.

**Cách ghi mã:** `000403` nghĩa là `2080130000403` (`EFF_PLAYER_000403.swf`). Mã `BLT` được ghi đủ 13 số.
**Mức chắc chắn:** **A** = hình khớp rõ với tên hoặc hệ của kỹ năng. **B** = khớp theo hệ hoặc loại. **C** = chọn cho hợp mắt.

## 0. Tóm tắt

1. **Cả Flash và H5 đều đọc đủ 6 trường hiệu ứng.** Kỹ năng chỉ hiện một hiệu ứng vì cả 4.934 dòng `data_tbl_skill` đều có 4 cột hiệu ứng bằng 0, nên server rơi về mã gắn cứng `2080130010008`.
2. **Trong 300 mã, chỉ khoảng 97 mã dùng được trong trận.** Phần còn lại là khung giao diện, biểu cảm, NPC và pháo hoa. Cả 300 mã đều có file trong kho Flash (đã tính MD5 và kiểm tra từng file).
3. **Đã tìm được manh mối phân nhóm bằng hình thật**, vì cache H5 có sẵn ảnh của các hiệu ứng này. Nhiều hình khớp thẳng với kỹ năng: thiên hà với *Tinh Hà Chấn Động*, bóng chày lửa với *Phấn Lực Đầu Cầu*, 6 mũi tên 6 màu với *Phi Vũ* 6 hệ.
4. **Không thể chỉ điền mã vào DB.** Đạn bắn vào một mục tiêu sẽ làm lệch nhịp phát trận, hiệu ứng toàn màn hình chưa có đường gửi, và hồi máu/buff cả đội chỉ hiện trên người đầu tiên. Phải sửa tầng combat trước.
5. **Các nhóm khác gần như xong.** Không còn model nào đang dùng mà thiếu trên Flash. Phần H5 còn một nhóm phải nhìn trong game (mục 4).

**Lưu ý:** không tìm thấy bảng mã gốc của nhà phát hành (Flash 490, Lezi 532, H5 đều không có). Bảng ánh xạ dưới đây là **thiết kế riêng của BB-MCG**, không phải khôi phục nguyên bản.

## 1. Đường truyền animation trận đấu

Mỗi hành động gửi đi có dạng `{sid, tid, bid, sSObj, tSObj, delay}`. `sSObj` áp lên người ra đòn, `tSObj` áp lên mục tiêu.

### 1.1. Trường nào client thật sự dùng

| Trường | Vị trí đúng | Flash | H5 | Server hiện nay |
|---|---|---|---|---|
| `frontEff` | `sSObj` | Có, vẽ trên người ra đòn | Có | Có đường gửi, luôn bằng 0 |
| `attackEff` | `tSObj` | Có, vẽ trên mục tiêu | Có | Chỉ đánh thường: `010008` |
| `skillEff` | `tSObj` | Có, vẽ trên mục tiêu | Có | Luôn là `010008` với kỹ năng loại 1, 2, 3, 4, 8 |
| `bullet` | `sSObj` | Có, bay từ `sid` tới `tid` | Có | Có đường gửi, luôn bằng 0 |
| `gfe` / `gbe` | `sSObj` | Có, lớp trước / sau toàn sân | Có | Có trường trong `BattleAction`, chưa nơi nào gán |
| `buffAdd` / `buffDel` | `sSObj` của người mang buff | Có, chỉ là **icon** | Có | Đang chạy (`FIX_49`) |
| `buffEff`, `backEff` | | **Bỏ qua** | **Bỏ qua** | Không gửi. Đừng dùng |

Căn cứ: Flash `BattleCreatureView.as:1271-1583` (`battleState`), `CreatureView.as:9336, 9374, 9630, 10766`. H5 `assets/main/index.0323f.js`, hàm `battleState` và `playEffect`. Server `internal/domain/combat/battle.go:320-395`.

- **Tiền tố file không quyết định vai trò.** Cả hai client tự đổi mã 13 số sang file, nên `bullet` nhận được cả mã `EFF_`.
- **`ST_` (thư mục `state/`) không dùng trong trận.** Đó là hình trạng thái trên map. Trong trận, trạng thái chỉ hiện bằng icon. Muốn thấy độc hay cháy phải gửi `skillEff` / `frontEff` mỗi lần mất máu.
- **Mỗi đơn vị có một ô cho mỗi loại hiệu ứng.** Gửi `skillEff` mới sẽ thay cái đang phát.

### 1.2. Ba ràng buộc phải giữ

**R1. `gfe`, `gbe` và `bullet` tự báo "xong hành động".** Client đếm số lần báo xong để chuyển bước. Gắn một trong ba trường này vào hành động đánh bình thường sẽ thừa một lần báo, nên bước sau bị cắt sớm.
- Căn cứ: `globalFrontEffect` và `globalBackEffect` (`BattleCreatureView.as:926, 772`), `bulletHitHandler` (`CreatureView.as:8150`), bộ đếm `nextActionRound` (`BattleStage.as:830`). H5 đếm giống hệt, có thêm cơ chế tự gỡ khi kẹt; Flash thì không.
- Cách đúng: gửi thành hành động riêng với `bid = 11500` (`BH_NOTHING`, không tự báo xong), mỗi hành động chỉ mang **một** trong ba trường.

**R2. `gfe` vẽ theo toạ độ sân khấu, `skillEff` vẽ theo chân đơn vị.** Dùng lẫn thì hình nằm sai chỗ. Kích thước và gốc toạ độ đã đọc được từ `model.json`.

**R3. Hiệu ứng lặp (`loop`) chỉ được làm đạn.** Đạn bị xoá khi tới đích. Dùng làm `skillEff` thì hình đứng mãi trên người.

### 1.3. Lỗi của tầng combat cần sửa trước khi bật

| # | Lỗi | Căn cứ |
|---|---|---|
| **E1** | Hiệu ứng gắn cứng ở **hai** nơi: kỹ năng và đánh thường | `skill_adapter.go:31, 367`; `turn_builder.go:288` |
| **E2** | Đạn chỉ được tách bước riêng khi có **từ 2 mục tiêu**. Đánh 1 mục tiêu, liên kích, đánh nhiều lần thì đạn nằm chung bước với đòn đánh, vi phạm R1. Hiện chưa lộ vì `bullet_id` luôn bằng 0 | `playback_rounds.go:58-101, 201`; `turn_builder.go:130, 355` |
| **E3** | `gfe` không có ai gán, và test `FIX_45` đang cấm `11500` không kèm `bullet` | `battle.go:306, 361`; `fix45_playback_test.go:31` |
| **E4** | Hồi máu, giải trạng thái, buff của nghề / pet / Thần Khí chỉ gắn hiệu ứng cho **mục tiêu đầu tiên** | `class_skill_executor.go:52`; `pet_skill_executor.go:73`; `artifact_skill_executor.go:145` |
| **E5** | Nhánh hồi máu và buff mặc định không gửi hiệu ứng nào | `turn_executor.go:184, 216` |
| **E6** | Sát thương theo thời gian chỉ hiện số | `turn_start.go:29` |

### 1.4. Khác biệt giữa Flash và H5

| | Flash | H5 |
|---|---|---|
| Mã không có trong kho | Lỗi tải, không hiện gì | Không có trong `effect/index.json` thì bỏ qua |
| Đạn | Bay ngay, hình có thể tới sau | Chờ tải xong rồi mới bay, tối đa 1,5 giây |
| Tắt hiệu ứng | Cài đặt `he` của người chơi | Tuỳ chọn ẩn hiệu ứng |
| Kẹt bước | Không tự gỡ | Tự gỡ khi quá giờ |

Quy tắc chung: **chỉ dùng mã có mặt ở cả hai**, tức nằm trong 300 mã.

## 2. Phân nhóm 300 mã

### 2.1. Tổng quan

| Nhóm | Số mã | Dùng trong trận |
|---|---:|---|
| `EFF_PLAYER_000xxx`, `001xxx`, `010xxx` | 92 | **Có**, trừ vài mã ở 2.3 |
| `EFF_PLAYER_100xxx` | 13 | 3 mã: `100004`, `100005` (đạn), `100017` (sét) |
| `BLT_NORMAL_000001`, `000002` | 2 | **Có**, làm đạn: cầu xanh và đá |
| `EFF_PLAYER_101xxx`–`106xxx`, `200000` | 155 | Không. Khung giao diện, Hắc Diệu Thạch, Thức Tỉnh, Khế Ước |
| `EM_NORMAL` | 23 | Không. Biểu cảm chat |
| `NPC_FUNC` | 11 | Không |
| `SITEM_SPAWN` | 4 | Không |

Manh mối từ Lezi 532: client Lezi có cùng cách đọc và **không** chứa bảng ánh xạ kỹ năng, nên không giúp thêm. Mã hệ trong DB lấy từ `GamePredef.as:1246` và `Language.as`: 1 Quang, 2 Ám, 3 Phong, 4 Địa, 5 Thủy, 6 Hỏa. **Không có hệ Sét hay Độc**; hai loại này chỉ nhận ra được qua tên kỹ năng.

### 2.2. Bảng nhóm hiệu ứng

**Theo hệ**

| Hệ | Trúng đòn đơn (`skillEff`) | Đạn (`bullet`) | Trúng đòn quần thể (`skillEff`) | Toàn sân (`gfe`) | Mức |
|---|---|---|---|---|---|
| Quang | `000422` | `100005` | `000445` kiếm ánh sáng rơi | `000403` thiên hà | B |
| Ám | `000419` | `100004` | `000331` nổ tím | `000403` | B |
| Phong | `000418` | `000448`, lốc `000408` | `000418` | `000413` cụm lốc xoáy | A |
| Địa | `000431` thiên thạch | `000449`, đá `2100200000002` | `000425` đá trồi | không | A |
| Thủy / Băng | `000427` băng rơi, `000457` tinh thể băng | `000437`, băng `000435` | `000430` thác nước nhỏ | `000404` thác nước | A |
| Hỏa | `000420` | `000436`, cầu lửa `000438` | `000414` mưa lửa | `000416` | A |

Sáu mũi tên `000436`, `000437`, `000448`, `000449`, `100004`, `100005` khớp số lượng với 6 hệ của *Phi Vũ*. Hỏa, Thủy, Phong chắc về màu; Địa, Ám, Quang là phép loại trừ.

**Theo loại**

| Loại | Mã | Mức |
|---|---|---|
| Đánh thường | `010008` (giữ nguyên) | A, từ gói tin thật |
| Chém thường / chém mạnh | `010009`, `000442`, `000447` / `010001`, `010002`, `000320` | B |
| Chém quần thể | `000440` | B |
| Máu, sát lục | `000441`, `000444`, `000008` | B |
| Linh hồn, bóng tối | `000443`, `000432` | B |
| Độc | `000409` khói tím | B |
| Sét (theo tên) | `100017` trên mục tiêu, `000411` mây sét toàn sân | A |
| Âm nhạc | `000312`, `000333`, `001320`, `000459`; toàn sân `000405`, `000332` | A |
| Hồi máu | `010014`, `010013`, `000011` | B |
| Hồi sinh | `000318`, `000450` | C |
| Giải trạng thái | `000010`, `000415` | C |
| Khiên, phòng ngự | `000032`, `010003`, `010015`, `010016` | A |
| Tăng chỉ số | `000417`, `000452`, `010012` | C |
| Giảm chỉ số, khống chế | `000311`, `000426`, `000453` | C |
| Thân pháp, né tránh | `000439` tàn ảnh | A |
| Tụ lực trên người ra chiêu (`frontEff`) | `010006` trắng, `010007` đỏ | B |
| Áo Nghĩa | `000433` khiên toàn sân, `000329` phượng hoàng | C |
| Bắt pet | `010010` "Bắt Pet thành công", `010011` "Bắt Pet thất bại" (chữ tiếng Việt có sẵn trong file) | A |

### 2.3. Mã cố ý không dùng

| Mã | Lý do |
|---|---|
| `000463`, `000464`, `000465` | Flash khoảng 700 KB mỗi file, ảnh H5 5–8 MB. Xem D5 |
| `000018`, `000021`, `100008` | Lặp vô hạn và không phải đạn |
| `100003`, `100006`, `100010`–`100014` | Pháo hoa, hôn lễ |
| `010017`, `010018`, `000434`, `000451` | Dấu chấm than, lá rơi, mảnh nhỏ, nổ lệch vị trí. Để dự phòng |

### 2.4. Kỹ năng 6 nghề

137 nhóm kỹ năng (1.182 dòng) gồm bản thường và bản có dấu `!`. Hai bản dùng chung hiệu ứng. Bảng dưới là các chiêu tiêu biểu; TASK sẽ liệt kê đủ 137 nhóm, cộng 22 nhóm (64 dòng) dùng chung cho cả 6 nghề.

| Nghề | Kỹ năng | Hiệu ứng | Mức |
|---|---|---|---|
| Chiến Binh | Khai Sơn Chi Lực / Phá Toái / Thuẫn Kích | `000320` / `010001` / `010002` | B |
| | Xung Kích | `000440` | B |
| | Phòng Ngự, Hộ Vệ | `000032` | A |
| | Áo Nghĩa Kinh Nhận Bích Lũy | `gfe 000433` + `000032` từng người | A |
| Nhạc Công | Lạc Kích / Khinh Nhu Chi Âm | `001320` / `000312` | A |
| | Tứ Diện Sở Ca, Thôi Miên Khúc | `000459`, `000333` | A |
| | Âm Hưởng Cuồng Triều | `gfe 000405` + `000312` | A |
| Danh Y | Quang Trừng Giới / Thần Thánh Phẫn Nộ | `000422` / `000445` | B |
| | Thần Chi Mệnh, Thần Ân Khôi Phục | `010014` | B |
| | Phục Sinh Thuật | `000318` | C |
| | Thần Thánh Tịnh Hóa | `000010` | C |
| Xạ Thủ | Phi Vũ | đạn theo hệ + trúng đòn theo hệ | A/B |
| | Cuồng Phong Đạn | đạn `000408` + `000418` | A |
| | Băng Trùy / Vẫn Thạch / Viêm Bạo | `000427` / `000431` / `000414` | A |
| | Hải Vương Hống | `gfe 000404` + `000430` | A |
| | Vân Phong Biến Chuyển | `gfe 000413` + `000418` | A |
| | Nộ Hỏa Xung Thiên | `gfe 000416` + `000414` | B |
| | Đại Địa Chi Nộ | `000425` | A |
| | Tinh Hà Chấn Động | `gfe 000403` + trúng đòn theo hệ | A |
| Thợ Săn | Phấn Lực Đầu Cầu | đạn `000407` + `000008` | A |
| | Thối Độc Chi Đinh / Phá Giáp Kích | `000409` / `000320` | B |
| | Khẩn Cấp Bao Trát, Kích Tâm Thuật | `010013` | B |
| | Tấn Tiệp Thủ Hộ | `000439` | A |
| Hiệp Sĩ | Hoành Tảo Thiên Quân | `000440` | A |
| | Ám Hồn / Huyết Mê Cuồng Sát / Táng Thần | `000443` / `000441` / `000444` | B |
| | Nộ Lôi Chiến | `frontEff 010007` + `100017` | B |

### 2.5. Pet, quái, Thần Khí

- 3.456 kỹ năng chủ động (`kind = 1`): 2.061 gây sát thương, 289 hồi, 989 buff hoặc giảm chỉ số, 55 giải, 62 loại khác. Chỉ **255** kỹ năng sát thương có hệ 1–6, nên hệ không đủ để phân nhóm.
- Khoảng 512 kỹ năng sát thương khác có từ gợi ý trong **tên** (Lôi, Viêm, Băng, Độc...). Con số này đếm bằng từ khoá thô, có lẫn trường hợp sai như chữ "Ma" hay "Địa".
- Vì vậy **không đoán theo tên lúc server đang chạy**. Dò từ khoá một lần khi làm dữ liệu, ghi kết quả thành từng dòng theo `code_name`, rồi rà bằng mắt. Phần không rõ thì dùng nhóm mặc định theo loại.
- Thần Khí: 18 kỹ năng chủ động (54 ID) đã có bảng riêng ở `artifact_skill_profile.go`, gán từng cái. Ví dụ *Phiêu Tuyết* dùng `000457`, *Tuyệt Mệnh* dùng `000444`.

## 3. Kiến trúc đề xuất

**Một file quy tắc trong server, cộng cột DB để ghi đè.**

File `internal/application/combat/effectmap/skill_effects.json`, nhúng vào binary, gồm:
1. `presets`: tên nhóm → `{front, attack, skill, bullet, global, global_ms}`. Ví dụ `thuy_aoe`.
2. `by_code_name`: `SKILL114081` → tên nhóm. Có thể tách theo hệ, vì *Phi Vũ* và *Tinh Hà Chấn Động* dùng chung `code_name` cho nhiều hệ.
3. `by_element`: hệ × đơn / quần thể.
4. `by_type`: loại × địch / ta × đơn / quần thể.

**Thứ tự chọn, theo từng trường:** cột DB khác 0 → `by_code_name` → `by_element` → `by_type`. Cột DB bằng `-1` nghĩa là cố ý không hiện. Kỹ năng bị động không gán gì.

| | Cột DB bằng seed | **File quy tắc + cột DB ghi đè (đề xuất)** |
|---|---|---|
| Sửa một nhóm | Sửa hàng trăm dòng | Sửa 1 dòng |
| Seed lại `data_tbl_skill` | Mất hoặc phải viết lại | Không ảnh hưởng |
| Migration | Không | Không |
| Quay lui | Phải có seed ngược | Revert commit |
| Sửa nóng từng kỹ năng | Được | Được, qua cột DB |
| Hiệu ứng toàn sân | Phải thêm cột | Có sẵn trong file |

Nhược điểm: sửa file quy tắc phải build lại server.

**Tầng combat:** thêm `GlobalEffID` vào `SkillTemplate`. `BuildPlaybackRounds` xếp các bước theo thứ tự:

```text
[ra chiêu bid 7 hoặc 3, frontEff]
→ [bid 11500 + gfe, delay = thời lượng hình]
→ [bid 11500 + bullet, mỗi mục tiêu một viên]
→ [trúng đòn: skillEff + hHp trên từng mục tiêu]
```

Bước nào không có thì bỏ. Kỹ năng không có `gfe` và `bullet` phải giữ **nguyên** gói tin như hiện nay, chỉ khác mã hiệu ứng. Các file combat nằm ở `internal/domain/combat/`, riêng `skill_adapter.go` ở `internal/application/combat/`. Lưu ý `turn_builder.go` đã 511 dòng và `skill_adapter.go` 397 dòng, nên code mới đặt ở file riêng.

## 4. Các nhóm animation khác

Đối chiếu lại 5 file TSV với kho Flash hiện tại (9.720 file) và `creature/index.json` của H5.

| Nhóm | Flash | H5 | Kết luận |
|---|---|---|---|
| Nhân vật, thời trang, vũ khí | 448/448 mã có chủ đều có file | Đủ | **Khép.** 125 mã thiếu là mã không ai dùng |
| Cánh | Đủ | Các mẫu cánh thật đều có | **Khép** |
| Hồn Khí | 64/64 | Đủ (`FIX_49`) | **Khép.** Cả hai client không vẽ Hồn Khí trong trận, server không sửa được |
| Thú cưỡi, phi hành | 62/62 mã có chủ | Đủ | **Khép.** 2 mã thiếu không ai dùng |
| Pet, quái, boss | Đủ sau `FIX_60` | 10 model pet đặc biệt có bản `plain` | **Khép trên Flash.** H5 xem dòng dưới |
| 8 NPC Hành Lang Vô Tận (`NPC_CRE_001229`–`001236`) | Báo thiếu `_NEW` | | **Không phải lỗi.** NPC trên map tải bản thường (`CreatureView.as:10594`), file đó có đủ, và không quái nào dùng các mã này |
| `NPC_CRE_100063`–`100068` | Không có | Có | **Khép.** Chỉ H5 hiển thị, Flash bỏ qua |
| Tinh Linh | Đủ sau `FIX_60` | Chưa nhìn trong game | Chờ bảng thử của `FIX_60` |
| **Hình Hồn Pet** (`EQUIP_WING_100001`–`100040`, 38 mã đang dùng) | Đủ | **Chưa rõ**: không có trong danh sách `new`, 5 mã đã thử trả 404, bản `plain` chưa biết | **Cần nhìn trong game**, xem `FIX_76` |
| Model quái, NPC bản `plain` trên H5 | | 675 mã có chủ không nằm trong danh sách `new`, phần lớn chưa kiểm tra bản `plain` | Không dò hàng loạt. Đọc lỗi 404 trong cache sau khi chơi thử |
| 8 icon | 404 trên cả Lezi và VPT | | **Khép: không có nguồn.** Là ảnh tĩnh, không phải animation |

**Bảng thử trong game của `FIX_60` vẫn chưa đánh dấu** (thời trang, phi hành, Kim Lan, Tinh Linh). Nên thử chung với `FIX_74`.

## 5. Lộ trình

Dùng số `FIX_74`–`FIX_76` vì `PLAN_DUNGEONS_AND_QUESTS.md` đã giữ tới `FIX_73`. (`FIX_67` và `FIX_68` thực tế đã dùng cho việc khác, nên plan phụ bản cũng cần đánh số lại.)

| Cụm | Nội dung | Quy mô | Phụ thuộc |
|---|---|---|---|
| **FIX_74** | Tầng phát trận, bộ chọn hiệu ứng, 6 nghề, mặc định cho mọi kỹ năng khác | Lớn | Không |
| **FIX_75** | Pet, quái, boss, độc / cháy, bắt pet | Vừa | 74 |
| **FIX_76** | Xác minh H5, sửa phần còn lệch, dọn tài liệu | Nhỏ | 74, 75 và kết quả thử trong game |

### FIX_74
- **Server:** sửa E1–E5. Tách đạn khi đánh 1 mục tiêu, liên kích và đánh nhiều lần; thêm bước `gfe`; gắn hiệu ứng cho từng mục tiêu hồi máu / buff.
- **Dữ liệu:** `skill_effects.json` với đủ 137 nhóm kỹ năng nghề, cộng `by_element` và `by_type`. Pet và quái có hiệu ứng theo hệ và loại ngay từ cụm này.
- **Test tự động:**
  - **Đếm nhịp:** mô phỏng bộ đếm của Flash. Trong mỗi bước, tổng số lần báo xong phải bằng số hành động. Chạy với mọi kỹ năng chủ động, cả 1 và nhiều mục tiêu, trượt, chết giữa chừng, liên kích, phản kích.
  - **Mã hợp lệ:** mọi mã nằm trong danh sách 300 mã (lưu kèm test). Mã lặp chỉ làm đạn, mã toạ độ sân khấu chỉ làm `gfe`.
  - **Phủ:** cả 3.456 kỹ năng chủ động đều chọn được nhóm hoặc nằm trong danh sách bỏ qua có lý do. Kỹ năng bị động không có hiệu ứng.
  - **Không đổi trận:** sát thương, MP, buff, thứ tự hành động giữ nguyên.
  - Cập nhật test `FIX_45` để cho phép `11500` kèm `gfe`, và `skill_adapter_test.go` đang đòi mã cũ.
- **Thử trong game, Flash và H5:**
  1. Phi Vũ cả 6 hệ: đạn bay tới rồi mới trừ máu.
  2. Hải Vương Hống và Tinh Hà Chấn Động: hình toàn sân nằm đúng chỗ, cả khi quái ít và nhiều.
  3. Thần Ân Khôi Phục trong nhóm: mọi người được hồi đều có hiệu ứng.
  4. Phấn Lực Đầu Cầu có liên kích: không giật, không mất bước.
  5. Đánh tự động 10 trận: không trận nào kẹt hoặc hết giờ sớm.
  6. Tắt hiệu ứng trong cài đặt: trận vẫn chạy bình thường.

### FIX_75
- **Dữ liệu:** thêm dòng `by_code_name` cho kỹ năng pet và quái, ưu tiên 735 kỹ năng chủ động mà quái đang dùng. (18 kỹ năng Thần Khí đã chuyển sang `FIX_74`.) Gemini nộp bảng để rà trước khi nhúng.
- **Server:** E6, độc hiện `000409`, cháy hiện hiệu ứng lửa mỗi lần mất máu. Bắt pet hiện `010010` / `010011`.
- **Test:** như `FIX_74`, thêm kiểm tra mỗi dòng trỏ tới `code_name` có thật.
- **Thử trong game:** mỗi pet đặc biệt một trận, một boss, bắt pet thành công và thất bại, trúng độc 3 lượt.

### FIX_76
- Người dùng mở túi Hồn Pet trên H5 và xem 38 hình. Nếu mất hình, xác định H5 cần file gì rồi mới quyết định sửa.
- Đọc danh sách 404 trong cache sau khi chơi thử, thay cho việc dò H5.
- Chỉnh các hiệu ứng mức C theo ý người dùng.
- Sửa tài liệu:
  - `battle-combat.md` ghi bảng `data_tbl_skill_effect`, file `battle_effect.go` và dải mã `3000001`–`3005999`. **Bảng và file không tồn tại**, dải mã không dùng được.
  - `ANIMATIONS_CATALOG_AND_DIFF.md`: ghi rõ chỉ khoảng 97/300 mã dùng được trong trận, và NPC trên map dùng bản thường.

## 6. Các điểm đã chốt (theo cột Đề xuất)

| # | Câu hỏi | Lựa chọn | Đề xuất |
|---|---|---|---|
| **D1** | Bảng ánh xạ để ở đâu | (a) file quy tắc trong server, cột DB để ghi đè; (b) seed cả 4.934 dòng vào DB; (c) bảng DB mới | **(a)** |
| **D2** | Thứ tự làm | (a) 6 nghề trước, pet và quái dùng mặc định rồi chi tiết ở `FIX_75`; (b) làm hết một lượt | **(a)** |
| **D3** | Hiệu ứng toàn sân làm trận dài thêm khoảng 0,3–0,9 giây mỗi lần (riêng nốt nhạc `000405` khoảng 1,6 giây) | (a) bật cho chiêu quần thể lớn của nghề, boss và Áo Nghĩa; (b) bật cho mọi chiêu quần thể; (c) tắt | **(a)** |
| **D4** | Bản thường và bản có dấu `!` | (a) dùng chung; (b) bản `!` có thêm vòng tụ lực `010007` | **(b)**, nhìn là biết chiêu mạnh hơn |
| **D5** | 3 hiệu ứng nặng `000463`–`000465` | (a) không dùng; (b) chỉ dùng cho boss | **(a)**, xem lại sau khi thử H5 trên điện thoại |
| **D6** | Hiệu ứng mức C (chọn theo mắt) | (a) bật luôn, chỉnh sau khi thử; (b) để trống tới khi có nguồn | **(a)**, vì nguồn gốc không còn |
| **D7** | Chữ "Bắt Pet thành công / thất bại" | (a) bật; (b) không | **(a)** |

Khi viết `TASK_FIX74.md`, ba chi tiết được làm rõ và TASK là bản đúng nếu khác plan:
- Bảng ánh xạ nằm trong `FIX74_skill_effects.json`, đủ 159 nhóm (137 của từng nghề, 22 dùng chung). Bỏ lớp `presets`, ghi thẳng mã.
- Cả 18 kỹ năng Thần Khí chủ động đều nằm trong 159 nhóm này, nên có hiệu ứng ngay từ `FIX_74`. `FIX_75` chỉ còn pet, quái, boss, độc / cháy và bắt pet.
- Hiệu ứng toàn sân chỉ phát khi kỹ năng có từ 2 mục tiêu. Hiệu ứng riêng của boss để ở `FIX_75`.

## 7. Giới hạn

- Phân nhóm dựa trên một số khung hình của mỗi hiệu ứng lấy từ H5, chưa xem bản Flash chạy thật. Hai bản cùng tên file, và H5 ghi nhận bản của nó được chuyển từ SWF.
- 25 trong 300 mã chưa có ảnh trong cache. Tất cả thuộc nhóm giao diện hoặc NPC, không dùng trong trận.
- Chưa đo ảnh hưởng của hiệu ứng tới tốc độ khung hình trên máy yếu.
- E2 là lỗi suy ra từ code, chưa tái hiện được vì hiện không kỹ năng nào có đạn.
