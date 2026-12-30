# TASK `FIX_103`: Thiên Sứ Hạ Phàm (nhiệm vụ kỳ ngộ)

**Trạng thái:** chờ người dùng duyệt các mục Q. Người dùng giao prompt cho Gemini nghĩa là đã duyệt theo đề xuất.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** commit cuối của `FIX_102` sau khi Claude duyệt, trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`.
**Báo cáo:** `.handoff/RESULT_FIX103.md`.
**DB:** không migration, không seed. **Client:** không sửa.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 1. Trò chơi

Đang đánh quái ngoài dã ngoại, thỉnh thoảng Thiên Sứ Eva hiện ra sau trận và giao một nhiệm vụ kỳ ngộ. Làm xong thì đem tới NPC ở Đông Huyền Thành nhận thưởng.

## 2. Hiện trạng và nguồn

- DB có sẵn 92 nhiệm vụ loại 12 (`9000`–`9091`), chia bốn mốc cấp, mỗi mốc 23 nhiệm vụ liền nhau: 20 (`9000`–`9022`), 30 (`9023`–`9045`), 40 (`9046`–`9068`), 50 (`9069`–`9091`). `max_level` của cả bốn mốc là 160.

| Bậc | `sub_type` | Mỗi mốc | Việc phải làm | Nộp cho |
|---|---|---|---|---|
| Bình thường | `12-1` | 11 | 6 giết 10 quái, 4 bắt 1 pet, 1 nộp 5 Thăng Tinh Thạch | 272, 280, 304 |
| Trung cấp | `12-2` | 6 | Nộp 1 Liệt Văn Thạch hoặc 1 Thăng Tinh Thạch | 304 |
| Cao cấp | `12-3` | 6 | Nộp 2 Liệt Văn Thạch hoặc 10 Thăng Tinh Thạch | 304 |

- Yêu cầu nằm đủ trong `data_tbl_quest_require`. **Không có dòng thưởng nào**: `award_exp_re = -1`, `money_num = 0`, không có `data_tbl_quest_award`. Client cố ý ghi "Phần thưởng chưa biết".
- VPT 4258: gặp khi phiêu lưu ngoài map, "xác suất ngẫu nhiên nhận được một trong 3 loại", thưởng "kinh nghiệm hoặc phần thưởng giá trị tùy mức độ". **Không có tỉ lệ, không có bảng thưởng.**
- `start_npc = -1`: không có đường giao. Nhưng `takeQuest(9000)` gọi thẳng hiện **được chấp nhận**. Lúc chưa có thưởng thì vô hại, có thưởng rồi thì thành lỗ hổng.
- `GetCompletedQuestIDs` coi loại 12 là nhiệm vụ một lần. Không sửa thì mỗi nhiệm vụ chỉ gặp được một lần trong đời nhân vật.

## 3. Các điểm chốt

### 3.1 Tự đặt, chờ duyệt

| # | Đề xuất | Lý do |
|---|---|---|
| **Q1** | Mỗi trận **thắng** quái ngẫu nhiên ngoài map có **2%** gặp Thiên Sứ, tính riêng từng người trong nhóm, từ cấp 20 | Đủ hiếm để là kỳ ngộ, vẫn gặp được trong một buổi treo máy |
| **Q2** | Tối đa nhận **3 lần/ngày**; đang có một nhiệm vụ kỳ ngộ thì không gặp thêm | Chặn treo máy cả ngày |
| **Q3** | Bậc: Bình thường 70%, Trung cấp 22%, Cao cấp 8%. Trong bậc thì rút đều | Nguồn chỉ nói ngẫu nhiên |
| **Q4** | Dùng mốc cấp **cao nhất** nhân vật đạt được | Quái mốc thấp cho người cấp cao là quá dễ |
| **Q5** | Thưởng theo bảng dưới, tính theo cấp lúc **nộp**, tối đa cấp 160 | Không có nguồn |
| **Q6** | Lời mời có hiệu lực 10 phút. Từ chối thì không mất lượt trong ngày. Nhận rồi hủy thì **mất** lượt | Chặn hủy đi rút lại tới khi ra bậc cao |

| Bậc | EXP (nhân vật, và pet đang theo như nhiệm vụ thường) | Bạc khoá | Vật phẩm khoá |
|---|---|---|---|
| Bình thường | `1,5 × BasicGetExp` | `0,5 × BasicGetMoney` | không |
| Trung cấp | `3 ×` | `1 ×` | 3 Kim Cương (16) |
| Cao cấp | `6 ×` | `2 ×` | 5 Kim Cương (16), 2 Mảnh Vụn Ấn Thạch (4673) |

Trung bình một ngày đủ 3 lần được khoảng `6,6 × BasicGetExp`, tức 4,4 triệu EXP ở cấp 120, gấp đôi thưởng boss cuối Mê Huyễn Động. Đá phải nộp mua ở shop giá 50.000 bạc một viên Liệt Văn, nên ở cấp thấp phần bạc nhận lại ít hơn tiền mua đá, bù bằng EXP và vật phẩm.

### 3.2 Architect chốt

| # | Chốt | Lý do |
|---|---|---|
| **K1** | Package mới `app/angel` giữ lời mời, tỉ lệ, bảng thưởng (`balance_m53.go`) | `app/quest` đã lớn |
| **K2** | Tung xúc xắc lúc trận kết thúc, cạnh chỗ gọi `ApplyTetFestivalDrops` trong `app/combat/service.go`, qua một interface nhỏ. **Chỉ** khi `IsWildEncounter` và người chơi thắng. Menu gửi trong `SetPostBattleClearHook` | `AfterBattle` không biết thắng thua hay loại trận. Gửi menu giữa trận sẽ bị màn hình trận che |
| **K3** | Lời mời lưu trong bộ nhớ: nhân vật, mã nhiệm vụ, hạn. Đã có lời mời còn hạn thì không tung lại, trận thắng sau chỉ hiện lại đúng lời mời đó | Khởi động lại server mất lời mời là chấp nhận được |
| **K4** | Service nhiệm vụ **chỉ** nhận loại 12 khi mã trùng lời mời còn hạn. Đặt trong `AcceptQuestWithFeeInfo`, nên chặn cả `takeQuest`, `takeBuildQuest` và mọi đường khác | Theo mẫu `cqState.Offer` của nhiệm vụ nghề |
| **K5** | Đếm lượt bằng `ConsumeDailyUse`, khoá `-9000`, trừ khi nhận. Nhận lỗi thì hoàn lượt và giữ lời mời | Không cần bảng mới |
| **K6** | Loại 12 bị bỏ khỏi `GetCompletedQuestIDs` giống loại vòng lặp | Để gặp lại được |
| **K7** | Biến môi trường `ANGEL_TEST_RATE` (1–100) đổi tỉ lệ gặp khi chơi thử, theo mẫu `SUNKEN_TEST_ROUTE` | 2% thì khó thử |

## 4. Quy định

Giống mục 3 của `TASK_FIX102.md`: commit cục bộ từng phần, không push, không `make game up`, không comment trong thân code, file dưới 400 dòng, `export GOARCH=amd64`, thấy khác tài liệu thì dừng phần đó và báo.

## 5. Phần A: Gặp Thiên Sứ

- Chọn mốc cấp, bậc, nhiệm vụ. Danh sách lấy từ game data theo `type = 12`, `sub_type`, `min_level`, không chép 92 mã vào code.
- Bỏ qua khi: dưới cấp 20, đang có nhiệm vụ loại 12, đã hết 3 lượt. Đọc lượt đã dùng mà không trừ; nếu repository chưa có hàm đọc thì thử trừ lúc nhận và báo hết lượt, **không** viết SQL nối chuỗi trong Go.
- Menu `onList` tên "Thiên Sứ Eva", mã NPC 104 để client có chân dung, nội dung là `start_text` của nhiệm vụ. Hai lựa chọn: "Nhận lời chúc phúc", "Để lúc khác".
- Script nhận phải mang mã nhiệm vụ và được đối chiếu với lời mời; menu cũ không nhận được lời mời mới.
- Nhận xong thì gửi đúng các callback như `TakeQuest`. Tách phần gửi callback thành hàm dùng chung, không chép.

**Test 🔴:** trận dã ngoại thắng có tung, thua thì không; trận boss, phụ bản, PVP, `HitNpc` không tung; nhóm ba người tung riêng từng người; cấp 19, 20, 29, 30, 49, 50, 160 ra đúng mốc; tỉ lệ bậc với xúc xắc giả ở đúng các mốc biên; 100% và 0%; đang có nhiệm vụ kỳ ngộ thì không có lời mời; menu chỉ gửi sau khi màn hình trận đóng.

## 6. Phần B: Nhận và lặp lại

**Test 🔴:** `takeQuest` và `takeBuildQuest` với 9000 khi không có lời mời, khi lời mời là mã khác, khi quá 10 phút: đều bị từ chối, không trừ lượt; nhận hai lần song song chỉ được một; nhận lần thứ tư trong ngày bị từ chối, sang ngày mới được lại; lưu nhiệm vụ lỗi thì hoàn lượt và lời mời còn; hủy nhiệm vụ không hoàn lượt; làm xong 9013 rồi gặp lại 9013 vẫn nhận được và tiến độ bắt đầu từ 0.

## 7. Phần C: Thưởng

- Thêm nhánh loại 12 vào chỗ tính thưởng của `CompleteQuestWithChoice`. Vật phẩm đi chung với bước kiểm chỗ trống và `Ledger`, theo mẫu `callBoardExtras`.
- Template ghi `money_type = 2`, tức bạc **thường**. Phải trả bạc **khoá**, đừng để rơi vào `switch` theo `MoneyType`.
- `award_exp_re = -1` không được lọt ra thành EXP âm ở callback hay log.
- Popup phần thưởng hiện đúng EXP, bạc và vật phẩm như nhiệm vụ thường.

**Test 🔴:** thưởng từng bậc ở cấp 20, 120, 160; lên cấp giữa lúc nhận và nộp thì tính theo cấp lúc nộp; túi đầy: từ chối, đá đã nộp và pet còn nguyên; lưu nhân vật lỗi: hoàn đá, nhiệm vụ vẫn nộp lại được; nộp hai lần song song trả một lần; bốn kiểu yêu cầu (giết, bắt pet, Liệt Văn, Thăng Tinh) đi trọn từ gặp tới nhận thưởng; NPC 272, 280, 304 mở được khung nộp dù 280 và 304 là NPC có shop; thưởng nhiệm vụ loại khác không đổi.

## 8. Phần D: Kiểm tra và tài liệu

- `go vet ./...`, `go test ./...`, `-race` cho gói đã đụng, build `bin/gameserver`. Dán kết quả thật vào báo cáo.
- `docs/memory/angel-blessing.md`, link trong `docs/PROJECT_KNOWLEDGE_BASE.md`, một dòng trong `docs/CHANGELOG_FIXES.md`, `RESULT_FIX103.md`.

**Chơi thử sau khi triển khai (người dùng):** menu có hiện sau trận trên Flash và H5 không, chân dung Eva, treo máy tự đánh có bị menu làm đứng không, mục "[Kỳ Ngộ]" trong bảng nhiệm vụ.

## 9. Ngoài phạm vi

Nhiệm vụ bang `11-1`, Tu hành gia tộc (NPC 1153), sửa chính tả trong câu thoại gốc.
