# Kế hoạch: Thần Khí (`SYS-005`) và Boss DB (`SYS-004`)

**Trạng thái: `ĐÃ DUYỆT`** ngày 27/12/2026: toàn bộ kế hoạch và Q1–Q9 theo cột đề xuất · khảo sát trên commit `30d7f4ad`, DB chỉ đọc · thi công theo `TASK_FIX78.md`

## 0. Tóm tắt

| Hạng mục | Thực tế | Việc còn lại |
|---|---|---|
| `SYS-004`: 13 dòng Boss DB | **Đã xong ở `FIX_61`** | Chỉ thêm test canh chừng và sửa tài liệu |
| `SYS-005`: đổi màu 4/7/10/13 | Đã xong | Không |
| `SYS-005`: kỹ năng chủ động | **Đã xong ở `FIX_61`, `FIX_62`** | Đưa bài chạy thử vào bộ test; 2 điểm cần chốt |
| `SYS-005`: Kết Tinh Thần Tu | Cộng điểm vào DB đúng, nhưng **client không cập nhật số điểm** | Sửa lệnh gửi client; sửa 8 vật phẩm |
| `SYS-005`: Chế tạo > Thần khí | Đủ RPC, đúng nguyên liệu, có hoàn trả khi lỗi | 2 chỗ lệch nhỏ |

`SYSTEMS_DUNGEONS_BOSSES_REFERENCE.md` (dòng 107–108) vẫn ghi hai mục này là chưa làm. Tài liệu đó đã cũ.

Đề xuất gom phần còn lại vào **một cụm `FIX_78`**, làm sau khi `FIX_77_R1` được duyệt. Lúc khảo sát, `FIX_77_R1` đang sửa dở trong thư mục làm việc và chạm cùng file `loop_rewards.go`, `lifecycle.go`.

## 1. Hiện trạng chi tiết

### 1.1. `SYS-004`: đã sạch

Truy vấn DB thật:

| Kiểm tra | Số dòng | Dòng hỏng |
|---|---|---|
| `data_tbl_map_creature` → map, creature | 1.180 | 0 |
| `data_tbl_creature_loot` → creature, vật phẩm | 1.678 | 0 |
| `data_tbl_npc_creature` → npc, creature | 2.085 | 0 |
| `boss_loot` → boss, vật phẩm | 30 | 0 |
| `schedule_boss` → npc, map khác 0 | 150 | 0 |

- 12 dòng map và dòng loot `5257` không còn. Seed `zzz_fix61_orphan_rows.sql` đã có trong `auto_apply_seeds.txt`, bản lưu ở `logs/fix61_orphan_rows.tsv`.
- 79 dòng `map_id=0`, `daily_only` còn nguyên và hợp lệ.
- Hai file seed gốc vẫn chứa 13 dòng cũ; seed `zzz` chạy sau và xóa chúng. Hiện chưa có test nào báo nếu dòng hỏng quay lại.

### 1.2. Kỹ năng chủ động trong trận: đã chạy

- **Code:** `application/combat/artifact_skill_profile.go` (18 kỹ năng, 54 ID), `domain/combat/artifact_skill_executor.go`, `debuff_resist.go`.
- **Debuff:** Khiên Chế, Trấn Áp, Phá Quân, Thiên Khiển, Độc Thần, Quỷ Phược; tung tỉ lệ riêng cho từng mục tiêu.
- **Hút MP:** Thiên Phệ lấy 50/70/90% MP tối đa, boss chịu một nửa, người dùng hồi lại phần hút được.
- **Hút SP:** Tiêu Lệ trừ 50/75/100, chỉ dùng trong PvP. Trong PvE, lệnh này thành đòn đánh thường và không tốn SP.
- **SP:** trừ thật và giữ sang trận sau từ `FIX_62`. Hồi bằng NPC trị liệu hoặc thuốc SP.

**Đã chạy thử trên bản sao:** 54 ID, PvE và PvP, 20 lượt mỗi loại, cả hai công thức sát thương: **4.320 trận, 0 lỗi nhịp** theo quy tắc `FIX_74`/`FIX_75`. ID nào cũng có hiệu ứng hình. Bài này kiểm nhịp phát lại, không kiểm hình ảnh trên client.

Hai điểm còn để ngỏ:

- Thiên Phệ và Tiêu Lệ vẫn hút khi đòn **trượt**.
- Tiêu Lệ làm nạn nhân PvP mất SP **thật**, còn thiếu cả sau trận.

### 1.3. Vòng đời Kết Tinh Thần Tu

`FIX_77` đã sửa 2336, 2795, 2992–2994. Dùng từ túi thì điểm vào DB đúng, và nâng cấp trừ đúng điểm.

**Lỗi chính: client giữ số điểm cũ.**

| | Flash 490 | H5 |
|---|---|---|
| Nơi client đọc điểm | `player.property.spirituality` | `player.property.spirituality` |
| Server gửi `onUPP {spirituality}` | Bỏ qua: `Player` không có trường này | Ghi sang chỗ khác (`data`) |
| Lệnh cập nhật đúng | `onInitViewProp` | `onInitViewProp` |

Hậu quả: sau khi dùng Kết Tinh, xong vòng Thần Tu hoặc tốn điểm trong Chế tạo, nhãn "Thần tu" có thể giữ số cũ. Client còn dùng số đó để chặn *Tái lập thuộc tính* (cần 40.000) và *Tăng vòng 8*, nên người đủ điểm vẫn bị báo thiếu. Đăng nhập lại thì đúng.

Các nơi gửi sai: `handlers/item/reward_callbacks.go:55`, `handlers/quest/lifecycle.go:417`, `handlers/magicweapon/handler.go:155`. Kết luận này từ đọc code hai client, chưa thử trong game.

**Vật phẩm còn sai:**

| ID | Tên | Hiện tại | Đúng theo mô tả |
|---|---|---|---|
| 2796 | Kết Tinh (5 cái/ngày) | 100.000 bạc khóa hoặc 100 vàng khóa | Điểm thần tu |
| 3251, 3252, 3253 | Kết Tinh ×20 / ×35 / ×50 | Như trên | 20 / 35 / 50 viên 2795 |
| 2480 | Kết Tinh Cao Cấp | 28 dòng nguyên liệu, sách | Điểm ngẫu nhiên theo cấp, đôi khi có quà |
| 5903 | Túi Quà Thần Tu Xa Hoa | Nguyên liệu | 30–200 triệu điểm |
| 2951 | Sách Tăng Thần Tu 2 Lần (1 giờ) | Mất sách, không có tác dụng | Gấp đôi điểm nhiệm vụ Thần Tu |
| 5919 | Huy Chương "Kỳ Tài Dị Năng" | Cấp danh hiệu 409, **không có trong DB** | x2 điểm, cộng dồn với sách |

Ngoài ra, giới hạn 3 viên/ngày (2795) và 5 viên/ngày (2796) chưa được kiểm, vì server chưa có bộ đếm lượt dùng theo ngày.

### 1.4. Chế tạo > Thần khí

18 RPC trong `handlers/magicweapon`, xử lý ở `application/magicweapon`. Mọi thao tác khóa nhân vật và hoàn đủ nguyên liệu, điểm khi lỗi.

| Tab | RPC chính | Kết quả |
|---|---|---|
| Thăng cấp | `getSpiritRequire`, `mWeaponUpgrade` | Khớp |
| Phân giải | `magicWeaponResolve` | Khớp |
| Chuyển thuộc tính | `MWTrans` | Khớp, phí 10% |
| Tái thiết kỹ năng | `getMWSkills`, `magicWeaponResetSkill` | Khớp |
| Tái lập thuộc tính | `magicWeaponResetProp`, `applyMWResetProp` | Khớp; vướng số điểm cũ (1.3) |
| Tẩy luyện phụ | `showMWInfo`, `succinctMW`, `activateMWPro` | Khớp |
| Tăng vòng 8 | `magicWeaponStage` | **Lệch giá** ở món có chỉ số nằm giữa hai mốc |
| Sửa chữa | `magicWeaponRepair`, `AllRepair`, `AutoRepair` | **Lệch số đá** ở nút sửa tất cả |

- **Tăng vòng 8:** client chỉ nhận ra giá khi chỉ số trùng một mốc trong bảng. Món đang có trong DB (mẫu 1349, chỉ số 1114/46) nằm giữa mốc 14 và 15. Client hiện giá mốc 1 (10 đá, 100.000 điểm, 100%), còn server tính mốc 15 (30 đá, 1.500.000 điểm, 50%). Món tạo bình thường chỉ đạt 80–90% nên không gặp; món cấp sẵn 100% thì gặp.
- **Sửa tất cả:** client tính đá theo tổng độ bền mất chia 500, còn server lấy 1 đá mỗi món. Sáu món mòn nhẹ có thể chỉ gửi đủ đá cho một món, các món sau bị bỏ qua mà không báo.

## 2. Phương án kỹ thuật và cân bằng

### A. Cập nhật điểm thần tu
Mỗi khi điểm đổi, gửi thêm `onInitViewProp` bằng hàm có sẵn `utils.SendInitViewProp`, một lần cho mỗi thao tác, sau khi đã lưu. Áp dụng cho ba nơi ở 1.3 và rà các nơi khác cộng hoặc trừ loại tiền 241. Giữ `onAddMoney` và `onUPP`. Không sửa client.

### B. Vật phẩm
Dùng một seed `zzz_fix78_spirit_items.sql`, chạy lại nhiều lần vẫn đúng, có tên trong `auto_apply_seeds.txt`.

- **2796:** 20.000 điểm, bằng 2795. **3251/3252/3253:** ra 20/35/50 viên 2795.
- **2480:** `cấp × 500 × ngẫu nhiên 1–3`; cấp 100 được 50.000–150.000. Thêm 10% cơ hội ra một món trong danh sách cũ.
- **5903:** 30 triệu (60%), 50 triệu (25%), 100 triệu (12%), 200 triệu (3%), trung bình 48,5 triệu. Để so sánh: nâng một món tới cấp 20 tốn 168,2 triệu; hoàn tất vòng 8 tốn thêm 127,5 triệu.
- **2951:** bật buff 278 trong 1 giờ, dùng thêm thì cộng giờ. Chỉ nhân đôi điểm vòng nhiệm vụ Thần Tu, không nhân Kết Tinh.
- **5919:** từ chối dùng và **không trừ vật phẩm**, cho tới khi có dữ liệu danh hiệu 409.
- **Giới hạn ngày:** thêm một bảng `player.*` và một hàm trừ lượt trong cùng giao dịch, reset theo giờ server như các hệ khác. Hết lượt thì báo và giữ vật phẩm.

Số của 2796, 2480 và tỉ lệ của 5903 là đề xuất của mình, không có nguồn gốc chính thức.

### C. Chế tạo > Thần khí
- **Tăng vòng 8:** khi món nằm giữa hai mốc, lần bấm đầu đưa chỉ số lên mốc kế tiếp, **không tốn gì**, và báo người chơi. Từ đó client hiện đúng giá. Mỗi món chỉ lợi một lần, khoảng 1% chỉ số.
- **Sửa tất cả:** giữ 1 đá mỗi món như mô tả trong game. Khi thiếu đá, báo số món chưa sửa.

### D. Trong trận
- Đòn trượt thì không hút MP/SP. Đòn trúng giữ nguyên.
- Giữ việc mất SP thật trong PvP, đúng quy tắc SP bạn đã chốt ở `FIX_62`.
- Không đổi nhịp, thứ tự hành động hay hệ số sát thương.

### E. Boss DB và tài liệu
- Thêm test chỉ đọc cho năm kiểm tra ở 1.1. Không thêm khóa ngoại, không xóa thêm dòng.
- Sửa `SYSTEMS_DUNGEONS_BOSSES_REFERENCE.md`, `FIX_56_ARTIFACT_SKILLS_OFFICIAL_GUIDE.md`, `docs/memory/magic-weapon.md`, `CHANGELOG_FIXES.md`.

## 3. Đề xuất cụm `FIX_78`

Thứ tự: **A → B → C → D → E**, mỗi phần một commit. Nền là commit `FIX_77_R1` đã duyệt.

### Test tự động
1. Dùng Kết Tinh, xong vòng Thần Tu, nâng cấp, tái lập, tăng vòng: mỗi thao tác gửi đúng một `onInitViewProp`, `spirituality` bằng số trong DB. Thử cả món đang mặc và món trong túi.
2. Thao tác thất bại: điểm và nguyên liệu nguyên vẹn, client nhận số đúng.
3. Seed: từng vật phẩm ở mục B ra đúng loại, đúng lượng; chạy seed hai lần không đổi kết quả.
4. 2480 và 5903: tỉ lệ đúng trong sai số, không vượt mức trần.
5. Giới hạn ngày: viên thứ 4 của 2795 và thứ 6 của 2796 bị từ chối và không mất; hai lệnh đồng thời không vượt mức; sang ngày dùng lại được.
6. 2951: nhân đôi trong 1 giờ, hết giờ thì thôi, không nhân các vòng khác. 5919: không bị trừ.
7. Tăng vòng 8: món 1114/46 lên 1123/46 miễn phí một lần, lần sau tính giá mốc 16.
8. Sửa tất cả 6 món với 1 đá: sửa 1, báo còn 5.
9. 54 kỹ năng × PvE/PvP × hai công thức: 0 lỗi nhịp; đòn trượt không đổi MP/SP; đòn trúng giữ kết quả cũ.
10. Năm kiểm tra dữ liệu ở 1.1.

### Test trong game, cả Flash và H5
1. Mở bảng nhân vật và Chế tạo > Thần khí, dùng một Kết Tinh 2795. Số "Thần tu" tăng 20.000 ở cả hai nơi, không cần đăng nhập lại.
2. Từ dưới 40.000 điểm, dùng Kết Tinh để vượt mức rồi bấm *Tái lập thuộc tính*: không bị báo thiếu.
3. Nâng cấp một món đang mặc và một món trong túi: điểm giảm ngay.
4. Dùng viên 2795 thứ tư trong ngày: bị từ chối, viên còn nguyên.
5. Dùng sách 2951, hoàn thành một nhiệm vụ Thần Tu: điểm gấp đôi, thấy biểu tượng buff.
6. Tăng vòng 8 món 1349 đang có: lần đầu chỉnh mốc miễn phí, sau đó giá hiện đúng.
7. Dùng Thiên Phệ trong PvE, Tiêu Lệ trong PvP: thanh MP/SP đổi đúng, trận không đứng hình.

## 4. Các điểm đã chốt (27/12/2026)

| # | Câu hỏi | Đã chốt |
|---|---|---|
| **Q1** | 2796 cho bao nhiêu điểm? | **20.000**, bằng 2795 |
| **Q2** | 2480 tính thế nào? | **Cấp × 500 × (1–3), kèm 10% quà** |
| **Q3** | 5903 theo mức nào? | **30/50/100/200 triệu, tỉ lệ 60/25/12/3%** |
| **Q4** | Có bật giới hạn 3 và 5 viên/ngày? | **Có**. Cần thêm một bảng DB |
| **Q5** | 5919 thiếu danh hiệu 409 thì sao? | **Khóa dùng, không trừ vật phẩm** |
| **Q6** | Món nằm giữa hai mốc vòng 8? | **Đưa lên mốc kế tiếp miễn phí, một lần** |
| **Q7** | Sửa tất cả tính đá thế nào? | **1 đá mỗi món, báo món còn thiếu** |
| **Q8** | Đòn trượt có hút MP/SP không? | **Không** |
| **Q9** | Tiêu Lệ làm mất SP thật sau PvP? | **Giữ nguyên** |

**Ngoài phạm vi, cần biết trước khi mở server:** shop thử nghiệm đang bán 2992–2994, 3251–3253, 2951 và 5919 với giá 1 vàng. Sau `FIX_78`, 3253 cho tới 1 triệu điểm, nên cần gỡ hoặc đổi giá các món này.
