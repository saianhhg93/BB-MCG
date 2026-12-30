# REVIEW `FIX_84`: nhiệm vụ gia tộc

**Kết luận:** **`NEED REVISION`** (nhỏ). Khung nhận, trả, lượt ngày, dược liệu và seed đều đúng. Còn 1 lỗi hiển thị (R1), 1 vấn đề độ khó (R2, người dùng **đã chốt M34** ngày 27/12/2026) và 4 việc nhỏ (R3–R6).
**Người review:** Claude. **Ngày:** 27/12/2026. **Phạm vi:** `0424776b..7fa9a0bb`, 5 commit.
**Cách làm:** đọc diff, chạy lại test, chạy test thăm dò đặt ngoài repo bằng `go test -overlay`, đọc DB ở chế độ chỉ đọc. Không sửa code, không ghi DB. **Chưa chơi thử trong game.**

## 1. Kết quả 6 điểm

| # | Điểm | Kết quả |
|---|---|---|
| 1 | Phần A | **Đạt.** Q1, Q2, Q7 và chặn nhận thẳng đều đúng. Lỗi đọc trạng thái thì từ chối, không ghi đè. Thiếu một thông báo (R4) |
| 2 | Phần B | **Đạt phần tính toán.** Q3–Q6 đúng, kể cả nhận hôm qua trả hôm nay. Gọi trả 8 lần cùng lúc chỉ được tính 1. **Số vòng gửi client bị sai (R1)** |
| 3 | Phần C | **Đạt chức năng**, không hái dư khi bấm đồng thời. Khoá đang dùng là khoá riêng, không phải khoá túi đồ chung (R3) |
| 4 | Phần D | Menu, đúng Đạo Sư, đúng map, đúng mã quái: **đạt**. "Thông số 20 trận khớp DB": **không đúng (R2)** |
| 5 | Phần E | Seed **đạt**: DB hiện còn 0 dòng mồ côi, test canh chạy với DB thật đạt. Test đi trọn chưa đi trọn (R5). `gofmt` và tài liệu còn lỗi nhỏ (R6) |
| 6 | Kết luận | `NEED REVISION`. Chưa viết TASK cho `FIX_80` |

## 2. Cần sửa

### R1. Nhận xong, client luôn hiện "Số lần 1/10" và mức thưởng thấp nhất

- **Chỗ lỗi:** `internal/domain/quest/quest.go:121` gửi `clsData.num = CompletionCount`. Dòng tiến độ loại 3 bị xoá sau mỗi lần trả, nên số này luôn là 0. `OfferClassQuest` đã gửi đúng `d`, nhưng gói nhận nhiệm vụ và danh sách lúc đăng nhập thì không.
- **Client dùng số đó** để tính EXP, bạc và dòng "Số lần" (`QuestCanvas.as:1204-1236`, `QuestPanel.as:293`, `QuestManager.as:2009`; H5 cũng vậy).
- **Đã chạy thử, cấp 100:**

| Đã xong trong ngày | Lúc mời | Sau khi nhận | EXP thật nhận |
|---|---|---|---|
| 0 | 0 | 0 | 74.800 |
| 4 | 4 | **0** | 124.667 |
| 9 | 9 | **0** | 187.000 |

Người chơi vẫn nhận đúng thưởng, nhưng ở vòng 10 màn hình hiện 74.800 thay vì 187.000.

**Sửa:** trong `EnrichQuestDTO`, với loại 3 đặt `clsData.num = min(d, 9)` lấy từ trạng thái ngày. Hàm này được gọi cả khi đang giữ `lockChar`, nên không được khoá lại. Lỗi đọc thì giữ 0 và ghi log.
**Test 🔴:** với `d = 9`, cả gói `onAddChaQuest` lẫn `InitQuestManager` đều có `num = 9`.

### R2. Tuần Tra và Phản Đồ quá mạnh; bảng trong báo cáo là số giả

**Bảng sai nguồn.** Bảng ghi "thông số thực từ DB" nhưng máu và công trùng với quái giả trong `class_battle_fix84_test.go`, vốn thiếu `life` và các cột `apt_*`. Số tính từ dòng quái thật, và cũng là số trong trận thật:

| Nhiệm vụ | Quái | Cấp | Máu báo cáo | Máu thật | Công báo cáo | Công thật |
|---|---|---|---|---|---|---|
| 6701 | 1068 | 10 | 1.410 | **3.858** | 555 | **1.886** |
| 6704 | 1071 | 25 | 6.345 | **17.361** | 1.162 | **3.139** |
| 6707 | 1074 | 40 | 12.690 | **34.722** | 1.770 | **4.392** |
| 6714 | 1081 | 72 | 30.938 | **84.653** | 3.066 | **7.066** |
| 6801–6806 | 635–640 | 40 | 19.575 | **63.558** | 1.156 | **3.013** |

**Hậu quả.** Ước tính một người chơi, dồn hết điểm vào Sức Mạnh, đánh thường, không trang bị, không pet:

| Cấp người chơi | Nhiệm vụ | Người chơi gục sau | Quái gục sau |
|---|---|---|---|
| 20 | 6701 | 0,4 lượt | 21,9 lượt |
| 80 | 6707 | 0,6 lượt | 37,2 lượt |
| 80 | 6801 | 1,0 lượt | 83,7 lượt |
| 150 | 6714 | 0,7 lượt | 44,8 lượt |

Trang bị, pet và kỹ năng sẽ giúp nhiều, nhưng khoảng cách này quá lớn, nhất là ở cấp thấp. Quái thường trên map ở cấp 20 chỉ có khoảng 330 máu và 43 công. Hai loại này chiếm 1/5 đến 2/5 số lần bốc, và bỏ nhiệm vụ thì mất lượt.

**Phần lỗi của Architect:** TASK yêu cầu giữ luật cấp của `FIX_66` và cấm chỉnh chỉ số, mà chưa tính thử độ khó. Gemini làm đúng TASK ở điểm này.

**Đã chốt (M34, người dùng duyệt 27/12/2026).** Chỉ số tính theo phần trăm số thật ở trên. Con số tự đặt, không có nguồn gốc:

| Loại | Máu | Công và công phép | Thủ và thủ phép |
|---|---|---|---|
| Tuần Tra | 20% | 15% | 25% |
| Phản Đồ | 20% | 25% | 25% |

Cùng cách ước tính trên, sau khi giảm:

| Cấp | Nhiệm vụ | Người chơi gục sau | Quái gục sau |
|---|---|---|---|
| 20 | 6701 | 4,4 lượt | 1,9 lượt |
| 80 | 6707 | 8,5 lượt | 3,8 lượt |
| 80 | 6801 | 6,9 lượt | 7,8 lượt |
| 150 | 6714 | 10,2 lượt | 4,8 lượt |

**Sửa:**
- Đặt 6 tỉ lệ thành hằng số có tên, gom một chỗ trong gói `h/npc`, để chỉnh lại sau khi thử trong game.
- Nhân tỉ lệ sau khi `BuildCreatureTemplateAtLevel` tính xong, trước khi mở trận. Tốc độ, chính xác, né, chí mạng giữ nguyên.
- Chỉ áp dụng cho 6701–6714 và 6801–6806. **Không** đổi 23 nhiệm vụ boss của `FIX_66` hay công thức chung.
**Test:**
- 🔴 Dữ liệu giả phải chép đủ `life` và `apt_*` từ DB. Kiểm máu, công, thủ của quái **trong trận đã tạo** đúng tỉ lệ, cho cả hai loại.
- Một nhiệm vụ boss của `FIX_66` giữ nguyên chỉ số.
- In lại bảng 20 dòng từ dữ liệu thật vào báo cáo: số gốc và số sau khi giảm. Ví dụ 6701: máu 3.858 → 771, công 1.886 → 282.

### R3. Dược liệu dùng khoá riêng

`class_herb.go` khoá bằng `classHerbLocks`. Các thao tác túi khác, gồm cả `instance_run.go` cùng gói, dùng `itemService.LockCharacter`. Vì vậy hái thuốc cùng lúc với dùng đồ vẫn có thể tranh nhau một ô túi. Khả năng xảy ra thấp, sửa đơn giản.

**Sửa:** thay bằng `h.itemService.LockCharacter(characterID)` và bỏ `classHerbLocks`. Kiểm trước rằng không hàm nào bên trong khoá lại khoá này. Báo cáo nên sửa câu "lockChar" cho đúng.

### R4. Hết lượt mà không báo

Khi hết 10 lượt, câu "Hôm nay bạn đã nhận đủ 10 nhiệm vụ gia tộc." chỉ hiện nếu Đạo Sư không có nhiệm vụ nào khác. Cả 6 Đạo Sư đều có nhiệm vụ loại khác, nên người chơi có thể không hiểu vì sao mục nhận biến mất. TASK A4 yêu cầu luôn gửi.

**Sửa:** ở `tryHandleClassMasterClick`, nhánh `hasOther` cũng gửi câu này khi `OutOfTurns`.

### R5. Hai test chưa kiểm đúng đường chạy thật

- `TestClassQuest_RoundMultiplier` gọi `applyRewards`, hàm chỉ test cũ dùng. Đường thật là `CompleteQuestWithChoice`. Test thăm dò của mình cho thấy đường thật đang đúng, nhưng chưa có test nào giữ nó.
- `TestClassQuest_AllSixCategoriesEndToEnd` ghi "from master click" nhưng tự đặt `offer` vào trạng thái, và cộng thẳng số quái đã hạ, không vào trận. `CreatureTemplate` trong test cũng là số giả.

**Sửa:** test hệ số trả qua `CompleteQuestWithChoice` với `d` = 0 và 9, thêm cấp 200. Test đi trọn bắt đầu từ `ClickNpc` ở Đạo Sư (cố định bộ bốc số), và Tuần Tra, Phản Đồ đi qua menu vào trận.

### R6. Dọn nhỏ

- `gofmt`: `class_quest_e2e_fix84_test.go:220` lệch thật, kể cả trong commit. Hai file `npc_interaction.go` và `quest_reward.go` chỉ báo do xuống dòng kiểu Windows ở máy, nội dung trong git sạch.
- `docs/memory/npc-quest-system.md`: mục `FIX_84` bị chèn **vào giữa** danh sách phí nhận của `FIX_77`, làm dòng `rt=13` rơi xuống cuối mục `FIX_84`. Chuyển mục xuống sau dòng đó.
- Cùng file và CHANGELOG: trạng thái ngày nằm ở `class_quest_state.go`, không phải `class_quest.go`.
- Xoá các dòng giữ chỗ `_ = predef.QuestTypeClass` và `_ = domainquest.QuestStatusActive` trong test.

## 3. Đã kiểm và chạy lại

| Việc | Kết quả |
|---|---|
| `go vet ./...`, `go test ./...` | Đạt |
| `-race` cho `app/quest`, `h/quest`, `h/npc`, `h/combat` | Đạt |
| Test canh E2 với DB thật, chế độ chỉ đọc | Đạt |
| Dòng mồ côi còn lại: yêu cầu, thưởng, điều kiện | 0, 0, 0 |
| Seed chạy 2 lần | Không chạy lại vì sẽ ghi DB. Đọc SQL: xoá theo mã cố định và có kiểm nhiệm vụ không tồn tại, chạy lại an toàn |
| Container | Dựng sau commit cuối, nạp 177.216 bản ghi, không có log lỗi |
| Quy định repo | Không đụng `.as`, H5, `quietMethods`. `git status` chỉ còn `.handoff/` |

`class_quest.go` có 420 dòng ở commit A, đã tách ở commit E. Báo cáo có nêu; chấp nhận.

## 4. Việc tiếp theo

1. M34 đã chốt.
2. Gemini làm trọn `FIX_84_R1` (R1–R6) trên nền `7fa9a0bb`: **một** commit cục bộ, không amend, không push. Báo cáo: `.handoff/RESULT_FIX84_R1.md`. Cập nhật tài liệu và CHANGELOG, chạy lại vet, test, `-race` 4 gói và `make game up` như mục 4 của `TASK_FIX84.md`, rồi dừng chờ review.
3. Claude review. PASS xong mới viết `TASK_FIX80A.md`: theo M33, `FIX_80` tách thành `80A` (khung phiên, Kho Báu) và `80B`.
