# TASK `FIX_61`: Thần Khí (`SYS-005`) và 13 dòng dữ liệu mồ côi (`SYS-004`)

**Trạng thái:** ĐÃ DUYỆT ngày 25/12/2026, cả 5 phần A, B1, B2, B3, C. **CHƯA ĐƯỢC CHẠY:** chờ `FIX_60` nghiệm thu và commit xong.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 25/12/2026, nền là commit của `FIX_60`.
**Báo cáo:** `.handoff/RESULT_FIX61.md`.
**Điều kiện bắt đầu:** `git log` đã có commit của `FIX_60`, và `git status` không còn file nào của `FIX_60` chưa commit. Hai task cùng sửa `auto_apply_seeds.txt` và `CHANGELOG_FIXES.md`, chạy chồng sẽ xung đột. Chưa đủ điều kiện thì dừng, không tự commit `FIX_60`.

## 1. Các phần đã duyệt

Mỗi phần làm và test riêng để rollback riêng được.

| Phần | Nội dung | Ảnh hưởng cân bằng | Duyệt |
|---|---|---|---|
| **A** | Đổi màu thần khí chính ở cấp 4/7/10/13 | Không, chỉ hiển thị | ✅ |
| **B1** | Trừ SP khi dùng kỹ năng thần khí | Có: mỗi trận khoảng 3 lần dùng, hiện không giới hạn | ✅ |
| **B2** | 12 kỹ năng trưởng thành chủ động chạy đúng mô tả | Có | ✅ |
| **B3** | 6 kỹ năng thiên phú, mỗi nghề 1 cái | Có | ✅ |
| **C** | Xóa 13 dòng mồ côi (`SYS-004`) | Không | ✅ |

### Quyết định của người dùng

| # | Vấn đề | Đã chốt |
|---|---|---|
| Q1 | SP trong trận | Đầy 150 khi vào mỗi trận, **không lưu lại** sau trận. Hoạt lực trồng cây, câu cá không bị trừ |
| Q2 | "Hiệu quả giảm đi nếu là boss" | Giảm một nửa (50%) |
| Q3 | Tuyệt Mệnh | Hạ gục ngay mục tiêu dưới 30% HP, **kể cả PvP**. Vẫn cấm dùng lên boss |

## 2. Hiện trạng đã kiểm chứng

**Nguồn:** cẩm nang VPT [Thăng Cấp 4316](https://vuaphapthuat.go.vn/bai-viet/thang-cap/4316.html), [Kỹ Năng Thần Khí 4312](https://vuaphapthuat.go.vn/bai-viet/ky-nang-than-khi/4312.html) (đọc lại ngày 25/12/2026); `data_tbl_skill`, `data_tbl_buff`; client Flash và H5. Bảng Lezi đã trích không có mô tả tiếng Trung để đối chiếu.

1. **Màu:** `displayColorAt` ở `internal/application/magicweapon/upgrade.go:74` đổi ở 6/11/16, và cho màu xanh lục ngay từ cấp 1.
2. **SP:** `executeSkill` (`internal/domain/combat/turn_executor.go:103`) chỉ trừ MP. Cả 55 kỹ năng có `use_sp` > 0 đều là kỹ năng thần khí (`use_env = 5`), không có `use_mp`, nên hiện dùng miễn phí. SP tối đa là 150 (`stats.FixedMaxSP`).
3. **Hiệu ứng bị đoán theo chữ:** `resolveBuffStatusEffect` (`skill_adapter.go:111`) dò từ khóa trong tên và mô tả:
   - **Độc Thần** có chữ "độc" nên thành **trúng độc, mất 5% HP tối đa mỗi lượt**, kể cả với boss. Đây là hiệu ứng sai và mạnh; B2 sẽ bỏ nó.
   - **Phá Quân**, **Trục Tà** thành trạng thái phòng thủ: có biểu tượng nhưng không đổi chỉ số.
   - **Khiên Chế**, **Trấn Áp**, **Thiên Khiển**, **Quỷ Phược** không khớp từ khóa nào nên không có tác dụng.
4. **Sát thương theo khoảng:** Toái Không (150%–210%) và Đoạn Không (220%–290%) luôn lấy số lớn nhất.
5. **Dữ liệu buff không đủ để đọc tự động:** `1578`–`1589` và `1611`–`1613` không có thuộc tính; `1584`–`1594` ghi thuộc tính `100 = -1`, engine không hiểu. Vì vậy B2 dùng **bảng viết tay theo ID**, không thêm từ khóa hay regex.
6. **DB cục bộ có 0 món thần khí và 0 kỹ năng thần khí của người chơi.** Muốn thử trong game phải cấp món thử.

## 3. Phần A: đổi màu

| Cấp thần khí | Màu hiển thị |
|---|---|
| 0–3 | 0, trắng |
| 4–6 | 1, xanh lục |
| 7–9 | 2, xanh dương |
| 10–12 | 3, tím |
| 13–20 | 4, cam |

- Chuyển bảng này sang `internal/domain/magicweapon/formulas.go`, `upgrade.go` gọi lại. Không đổi giá, chỉ số hay cấp mở kỹ năng.
- Món cấp 1–3 chuyển từ xanh lục sang trắng. Không cần sửa dữ liệu cũ ở máy này; trên máy có dữ liệu thật, món cấp 1–15 đổi màu đúng ở lần thăng cấp kế tiếp, cấp 16–20 vốn đã đúng. Nếu máy thật có món như vậy thì báo số lượng trước khi quyết định sửa bù.
- **Không đổi yêu cầu cấp nhân vật.** Cẩm nang tự mâu thuẫn: phần chữ ghi dưới cấp 100 thì tối đa thần khí cấp 16, bảng lại ghi cấp 13 cần nhân vật cấp 130. Server đang theo phần chữ.
- Test: từng mốc 3, 4, 6, 7, 9, 10, 12, 13, 20, cộng một lần thăng cấp thật 3→4 kiểm tra cả `ColorCode` và `properties.color`.

## 4. Phần B: kỹ năng chủ động

### Quy tắc chung

- Chỉ áp dụng khi **nhân vật** dùng kỹ năng `use_env = 5`. Pet và quái giữ đường cũ (creature `828` dùng `4891`).
- Tách profile riêng cho kỹ năng thần khí, dùng lại phần chạy của pet (`petDamage`, `petSupport`, `addPetBuffs`, `BuffSpec`) nếu hợp. Kết quả của kỹ năng pet không được đổi.
- Bảng hiệu ứng khóa theo ID, đủ 3 cấp, đặt trong file mới. Kỹ năng thần khí không đi qua `resolveBuffStatusEffect` nữa.
- Tỉ lệ trúng tung **riêng từng mục tiêu**, theo `buff_rate`. Không dùng `applySkillBuff`, vì hàm đó tung một lần cho tất cả.
- Mục tiêu, vùng và số lượt lấy từ DB.
- Phải chạy đúng với cờ mặc định; bật `COMBAT_PERMILLE_V2=1` thì không được panic.

### 4.1. B1: trừ SP (theo Q1)

1. Vào trận: `CurrentSP = MaxSP`. Giữ SP đã lưu trong một trường riêng của `Participant`.
2. Dùng kỹ năng: đủ SP mới chạy, rồi trừ. `use_sp` từ 0 đến 1 là tỉ lệ của SP tối đa, giống `Core.as:1181`. Thiếu SP thì đánh thường, giống khi thiếu MP. `canPaySkill` cũng phải xét SP.
3. Gửi `uSp` = SP **còn lại**, đúng một lần, ở action đầu của lượt dùng. Cả hai client đều đọc khóa này.
4. Hết trận hoặc mất kết nối: ghi lại SP **đã lưu**, không ghi SP trong trận. Hai chỗ phải sửa: `handlers/combat/battle.go:463` và `application/combat/service.go:387`. Test ở `service_test.go:954` và `:1055` đang đòi ghi SP trong trận, sửa theo và nêu trong báo cáo.
5. Đồng bộ client: Flash kiểm tra SP bằng `player.currentSp` (`Core.as:1193`), và `initBattleView` không đặt lại giá trị này. Trước `onBattleStart`, gửi `onUPP {currentSp: MaxSP}` cho từng người chơi; hết trận gửi lại SP đã lưu. Áp dụng cho trận đơn, tổ đội và PvP. Đã kiểm chứng: `onUPP` của Flash 490 gán thẳng mọi trường có sẵn trong `player` (`temp/cn_research/extracted/local490_full/scripts/com/qeedoo/game/system/CallBack.as`), và H5 cũng vậy. `docs/client/system/CallBack.as` chỉ là file 17 dòng, đừng tìm ở đó.
6. Kỹ năng chưa có hiệu ứng thì **không trừ SP**. Trong lúc B3 chưa xong, 6 kỹ năng thiên phú vẫn miễn phí.

Kết quả kèm theo: Nộ Mục không còn làm đầy hoạt lực sau trận.

### 4.2. B2: 12 kỹ năng trưởng thành

Cột "Cấp 1 / 2 / 3" là giá trị trong mô tả DB. Hiện người chơi chỉ nhận được cấp 1. "½ boss" theo Q2.

| Kỹ năng | ID cấp 1 / 2 / 3 | Cấp 1 / 2 / 3 | Cách chạy | Boss |
|---|---|---|---|---|
| Tuyệt Mệnh | 4795 / 4796 / 4797 | HP dưới 30 / 40 / 50% | Dưới ngưỡng: hạ gục ngay, xem ghi chú bên dưới. Từ ngưỡng trở lên: đòn 100% như hiện nay | Không chọn được boss |
| Khiên Chế | 4798 / 4799 / 4801 | −30 / 40 / 50% tốc độ | Thuộc tính 11 | Đủ |
| Trấn Áp | 4807 / 4806 / 4805 | −30 / 40 / 50% tấn công | Thuộc tính 4 và 5 | ½ |
| Phá Quân | 4814 / 4815 / 4816 | −50 / 75 / 100% phòng ngự | Thuộc tính 6 và 7 | ½ |
| Đoạn Không | 4826 / 4825 / 4824 | 220–290 / 280–350 / 340–450% | Vật lý, tung ngẫu nhiên trong khoảng | Đủ |
| Toái Không | 4823 / 4822 / 4821 | 150–210 / 200–260 / 250–350% | Ma pháp, tung ngẫu nhiên trong khoảng | Đủ |
| Thiên Phệ | 4802 / 4803 / 4804 | 50 / 70 / 90% tổng MP | Lấy phần trăm MP **tối đa**, không quá MP đang có; người dùng nhận đúng lượng đã lấy, không quá MP tối đa | ½ |
| Thiên Khiển | 4808 / 4809 / 4810 | −35 / 50 / 65 giảm sát thương | Trừ điểm phần trăm ở thuộc tính 15 và 16, thấp nhất 0 | ½ |
| Độc Thần | 4811 / 4812 / 4813 | −35 / 50 / 65 kháng hiệu ứng xấu | Thuộc tính 58. **Bỏ hẳn phần trúng độc** | ½ |
| Tiêu Lệ | 4840 / 4841 / 4842 | −50 / 75 / 100 SP | Chỉ nhắm người chơi (PvP). Trừ một lần mỗi mục tiêu dù có 2 đòn, thấp nhất 0 | – |
| Trục Tà | 4833 / 4832 / 4831 | +50% tốc độ; +35 / 50 / 65 kháng hiệu ứng xấu | Buff có lợi cho đồng đội, thuộc tính 11 và 58 | – |
| Quỷ Phược | 4859 / 4858 / 4857 | −35 / 55 / 80% hồi máu nhận được | Trường mới trong `BuffSpec`, áp trong `tp.heal` nên gồm cả thuốc và hồi máu theo lượt | ½ |

**Ghi chú:**
- **Tuyệt Mệnh:** xét HP hiện tại so với HP tối đa ngay trước đòn, chỉ tính khi **nhỏ hơn** ngưỡng. Mục tiêu đang phòng thủ vẫn bị hạ gục; `buildDamageActions` đang chia đôi sát thương khi phòng thủ nên phải xử lý riêng. Chặn đòn, khiên, miễn sát thương (kể cả Họa Địa Vi Lao) vẫn có tác dụng như thường.
- Mô tả Thiên Phệ và Tiêu Lệ không nói tới sát thương. Giữ đòn 100% đang có để không đổi thêm.
- Thiên Khiển trừ theo điểm phần trăm vì engine đang tính như vậy. Mục tiêu không có giảm sát thương thì kỹ năng này không có tác dụng.
- Đoạn Không và Toái Không cấp 1 sẽ yếu đi trung bình khoảng 12% và 14%, vì không còn luôn lấy số lớn nhất.

**Khóa gửi client:** MP bị lấy `hMp`, MP nhận `rMp`, SP bị trừ `hSp`; buff `buffAdd`/`buffDel` theo `stateAction` đang có.

### 4.3. B3: 6 kỹ năng thiên phú

Hiện không cái nào có tác dụng đúng.

| Kỹ năng (nghề) | ID cấp 1 / 2 / 3 | Mô tả DB | Cách chạy | Mức chắc chắn |
|---|---|---|---|---|
| Họa Địa Vi Lao (Chiến Binh) | 4879 / 4878 / 4877 | Xóa mọi buff; trói 2 / 3 / 4 lượt; mục tiêu bị trói không nhận sát thương; boss giảm nửa | Xóa buff có lợi, chặn hành động, miễn sát thương. Boss: tỉ lệ 50% | Khá |
| Thiên Hựu Quang (Danh Y) | 4861 / 4864 / 4866 | Giảm sát thương theo 100 / 150 / 200% MP tối đa của người dùng, 3 lượt | Khiên trừ lượng đó ở mỗi đòn, tối đa 3 đòn | Suy luận: theo cách khiên pet đang chạy |
| Hỗn Ma Âm (Nhạc Công) | 4867 / 4868 / 4869 | 90 / 95 / 100% gây hôn mê, 3 lượt, bị đánh thì tỉnh | Buff `16`, trạng thái ngủ có sẵn | Chắc |
| Vô Tận Thiên Khung (Xạ Thủ) | 4872 / 4871 / 4870 | SP dùng kỹ năng thần khí giảm 85%, 2 / 3 / 4 lượt | Trường giảm giá SP trong `BuffSpec` | Mâu thuẫn: cẩm nang ghi "khiến mục tiêu mất SP". Theo DB, vì đích là đồng đội |
| Sinh Tử Đồng Lộ (Thợ Săn) | 4881 / 4882 / 4883 | 50 / 75 / 100% sát thương chuyển giữa chủ và pet | `SharePct` có sẵn, giới hạn đúng cặp chủ–pet | Khá |
| Ngọc Thạch Thiêu (Hiệp Sĩ) | 4889 / 4888 / 4887 | Gây và nhận thêm 15 / 25 / 40% sát thương, 3 lượt | Hai trường mới: tăng sát thương gây ra và nhận vào | Chắc |

- Họa Địa có đích `11` (tất cả). Phải thu về **một mục tiêu đã chọn**; nếu để đường cũ, nó trúng cả hai phe.

## 5. Phần C: 13 dòng mồ côi (`SYS-004`)

**Đính chính:** đây không phải dữ liệu BB-MCG làm hỏng. Cả 13 dòng có y nguyên trong bảng của Lezi 532 và Flash 490 bản Việt; đó là phần thừa của bản gốc. Xóa đi không đổi gì trong game.

| Bảng | Dòng | Lý do mồ côi | Nếu xóa |
|---|---|---|---|
| `data_tbl_map_creature` | `1`, `2` (map `437`, quái `21`, `22`) | Không có map `437` | `21`, `22` không còn chỗ xuất hiện nào khác, nhưng không nhiệm vụ nào cần và không phải pet nhận được |
| `data_tbl_map_creature` | `1067`, `1069`–`1075` (map `620`) | Không có map `620` | 8 quái này vẫn ở Trấn Ma Tháp (map `48`) |
| `data_tbl_map_creature` | `1085`, `1086` (map `100`) | Không có map `100` | `714`, `715` vẫn ở map `510`–`514` |
| `data_tbl_creature_loot` | `5257` (quái `666`, vật phẩm `2004`) | Không có quái `666` | Vật phẩm `2004` vẫn rơi từ `655`–`663` |

1. Trước khi xóa, lưu đủ 13 dòng vào `logs/fix61_orphan_rows.tsv`.
2. Seed mới `supabase/seeds/zzz_fix61_orphan_rows.sql`, bọc `begin; ... commit;`. Chỉ xóa khi khớp cả `id` và `mid`/`cid` **và** map/quái đó vẫn không tồn tại.
3. Thêm `apply zzz_fix61_orphan_rows.sql` vào cuối `auto_apply_seeds.txt`. Không sửa seed gốc.
4. Chạy hai lần: lần đầu xóa 12 + 1, lần sau 0.

**Không làm:** 79 dòng `schedule_boss.map_id = 0` là boss hằng ngày, đúng thiết kế. Không tạo quái `666` (Nấm Vương Tiền Nhiệm): nhiệm vụ `3983` cần nó, nhưng nhiệm vụ này đặt cấp 200–200 và không có số liệu quái.

## 6. Ngoài phạm vi

- `SYS-007`: 553 thành tựu chỉ cho điểm. Không thêm quà.
- Nâng cấp kỹ năng thần khí lên cấp 2, 3.
- Thần Hựu và Tinh Diệu (kháng và chính xác hiệu ứng xấu) đã cộng vào bảng nhân vật nhưng trận đấu chưa dùng. Sửa sẽ ảnh hưởng mọi kỹ năng gây hiệu ứng, kể cả pet, nên cần task riêng.
- Thuốc hồi SP Kỳ Tích Thủy `2427`, Minh Tinh Dược Thủy `2430`, Ma Năng Dược Tễ `2431`: công thức ghi hồi 15 / 20 / 25 SP, nhưng xử lý thuốc trong trận chỉ có HP và MP.
- Tách hoạt lực khỏi SP khi trồng cây, câu cá.

## 7. Quy tắc

**Được sửa:**
- A: `internal/domain/magicweapon/formulas.go`, `internal/application/magicweapon/upgrade.go`.
- B: `internal/domain/combat/`, `internal/application/combat/`, `internal/presentation/rtmp/handlers/combat/`.
- C: seed mới và `auto_apply_seeds.txt`.
- Test của các package trên; `docs/FIX_61_*.md`, `docs/CHANGELOG_FIXES.md`, `docs/memory/magic-weapon.md`, `docs/memory/battle-combat.md`; `logs/fix61_*`.

**Cấm:** sửa `.as`; sửa schema; sửa `data_tbl_skill`, `data_tbl_buff`; đổi kết quả kỹ năng pet, quái hay nghề; `git add -A`; `git push`; commit trước khi nghiệm thu. File `.go` không có comment trong thân code; file trên 300–400 dòng thì tách.

## 8. Các bước

1. **Baseline:** ghi `HEAD`, `git status`, và kết quả test 4 package `internal/domain/combat`, `internal/application/combat`, `internal/application/magicweapon`, `internal/presentation/rtmp/handlers/combat`. Đặt `GOARCH=amd64`, vì Go trên máy là bản 32-bit.
2. Làm theo thứ tự **A → C → B1 → B2 → B3**. Xong phần nào chạy test phần đó.
3. `gofmt -l`, `go vet ./...`, `go test -p 4 -count=1 ./...`, `go test -race` cho package đã sửa.
4. Báo người dùng rồi mới `make game up`, vì server sẽ khởi động lại.
5. Viết `RESULT_FIX61.md` và **dừng** chờ nghiệm thu.

## 9. Kiểm tra

| # | Phần | Đạt khi |
|---:|---|---|
| 1 | A | Đủ các mốc ở mục 3 |
| 2 | B1 | 150 SP dùng được 3 lần 50 SP, lần 4 thành đánh thường; `uSp` lần lượt 100, 50, 0; hết trận và mất kết nối không đổi SP đã lưu |
| 3 | B1 | Vào trận thứ hai: server và gói gửi client đều là 150. Có test cho trận đơn, tổ đội, PvP |
| 4 | B2 | Mỗi kỹ năng một test: trúng, trượt, hết hạn, với boss (một nửa). Tuyệt Mệnh: 29% HP bị hạ gục, 30% thì không, cả PvP và khi đang phòng thủ; không chọn được boss. Riêng Độc Thần: HP mục tiêu **không** giảm theo lượt |
| 5 | B2 | Kỹ năng 2 mục tiêu: tỉ lệ trúng tính riêng từng mục tiêu |
| 6 | B3 | Mỗi kỹ năng một test. Họa Địa không trúng phe mình |
| 7 | B | Test pet hiện có (`pet_skill_fix47_test.go` và các file liên quan) đạt mà **không sửa** |
| 8 | B | Chuỗi action phát được tới hết: không có `bid` 11500, kết thúc bằng idle hoặc quay về |
| 9 | C | 13 dòng đã lưu; seed chạy hai lần cho 13 rồi 0; số dòng còn lại của hai bảng giảm đúng 12 và 1 |
| 10 | Chung | Test, vet, gofmt, race đạt; `git status` chỉ có file ở mục 7 |

### Thử trong game (người dùng làm, trước khi commit)

DB chưa có món thần khí nào, nên Gemini đề xuất cách cấp món thử cho **một** nhân vật thử và hỏi trước khi làm.

| Hạng mục | Flash | H5 |
|---|---|---|
| Thăng cấp 3→4, 6→7, 9→10, 12→13: màu đổi đúng | ☐ | ☐ |
| Dùng kỹ năng 3 lần, thanh SP giảm; lần 4 client báo thiếu SP | ☐ | ☐ |
| Thoát trận rồi vào trận mới: SP đầy, dùng lại được | ☐ | ☐ |
| Từng kỹ năng giảm chỉ số: có biểu tượng, biến mất đúng lượt, trận không treo | ☐ | ☐ |
| Thiên Phệ: MP hai bên đổi đúng | ☐ | ☐ |
| Kỹ năng thiên phú của từng nghề (B3) | ☐ | ☐ |
| Trồng cây và câu cá sau trận: hoạt lực không đổi vì trận đấu | ☐ | ☐ |

Gemini không tự đánh dấu các ô này.

## 10. Dừng và hỏi khi

SP trên client Flash hoặc H5 không khớp server khi vào trận; test pet hỏng; hiệu ứng cần sửa bảng `data`; số dòng mồ côi khác 13; hoặc cần sửa file ngoài mục 7.

## 11. Commit và rollback

- Sau khi nghiệm thu và thử xong: tối đa 3 commit cục bộ theo phần A, B, C, để rollback riêng được.
- Rollback code: `git revert` commit của phần đó. Rollback C: chèn lại 13 dòng từ `logs/fix61_orphan_rows.tsv`, bỏ seed và dòng `apply`.

## 12. Nội dung `RESULT_FIX61.md`

Commit nền của `FIX_60`; file đã sửa theo phần; kết quả 10 kiểm tra kèm output; test cũ nào phải sửa và vì sao; phần chưa thử trong game; mọi sai khác so với kế hoạch.
