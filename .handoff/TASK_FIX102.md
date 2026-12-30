# TASK `FIX_102`: Sào Huyệt Cương Thi (Binh Đoàn Cương Thi, Lễ Vu Lan)

**Trạng thái:** chờ người dùng duyệt các mục Q. Người dùng giao prompt cho Gemini nghĩa là đã duyệt theo đề xuất.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `64fb7868`, trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`.
**Báo cáo:** `.handoff/RESULT_FIX102.md`.
**DB:** không migration, không bảng mới. Một file seed sửa đúng một cột của vật phẩm 3901. **Client:** không sửa.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 1. Trò chơi

Trong ba ngày Vu Lan, người chơi cấp 50 trở lên gặp Kẻ Gác Cổng Địa Ngục (NPC 1633, map 9), nhận Giấy Chiêu Mộ rồi vào Sào Huyệt **một mình**. Mỗi tầng có 10 cương thi tên na ná nhau, phải tìm đúng 5 con trong 10 phút. Đúng thì được thưởng và 1 Cổ Đồng, sai thì mất 1. Xong tầng 3, nộp 12 Cổ Đồng để gọi Vua Cương Thi.

## 2. Các điểm chốt

### 2.1 Có nguồn

| Điểm | Nguồn |
|---|---|
| Cấp 50+; 3 tầng; 10 con, 5 con đúng, 10 phút; hết giờ thì quái biến mất; 12 Cổ Đồng gọi Vua | VPT 10422, 4399, Lezi |
| Giấy Chiêu Mộ (3902): nhận miễn phí 1 lần/ngày, hạn 24 giờ, mua thêm ở shop 117 giá 88 vàng | VPT, `data_tbl_shop_slot`, `t = 1440` |
| Con đúng tầng 1: EXP `1 × BasicGetExp`, bạc khoá `0,4 × BasicGetMoney`, 1 Cổ Đồng (3901) | `script_off` của NPC 1927 |
| Tầng 2: `1,5` và `0,75`. Tầng 3: `3` và `1,5`, kèm quà | Như trên. Script chia theo biến `times`, `times2`, `times3`; gán nhánh nào cho tầng nào là **suy luận** từ câu "từ tầng 3 mới có đạo cụ" |
| Con sai: không thưởng, trừ 1 Cổ Đồng, chỉ khi **thắng trận** | `script_off` của NPC 1928 |
| Vua Cương Thi: EXP `6 ×`, bạc khoá `2 ×`, kèm Túi Quà Tết Trung Nguyên Kinh Hỷ (6741) | `script_off` của NPC 1942, VPT |
| Quái: tầng 1, 2, 3 dùng creature 1405, 1406, 1430. Vua dùng creature **1431** | `data_tbl_creature`. 1942 là mã NPC, không phải mã quái |
| Cổ Đồng dư đổi EXP nhân vật hoặc pet, mất khi hết sự kiện | VPT, nhiệm vụ 5469, 5472 |

### 2.2 Tự đặt, chờ duyệt

| # | Đề xuất | Lý do |
|---|---|---|
| **Q1** | Mở `2027-08-16 00:00` đến hết `2027-08-18` giờ Việt Nam. Ngoài lịch thì NPC ẩn | Bản 2024 mở 18–20/08, đúng từ rằm tháng 7. Rằm tháng 7 năm 2027 là 16/08 |
| **Q2** | Gợi ý là **tên đúng**: Tiểu Cương Thi nói "Hãy tìm 5 *Cương Thi Tham Ăn*", năm con đúng mang tên đó, năm con sai mang tên lệch một dấu hoặc một chữ | Nguồn chỉ nói "tên rất giống nhau" và "dựa vào gợi ý" |
| **Q3** | Mỗi phiên tối đa 60 phút. Hết 10 phút của một tầng thì được Bắt Đầu lại tầng đó, chỉ tìm tiếp số con còn thiếu | Nguồn không nói. Giữ số đã tìm để không cày lại thưởng |
| **Q4** | Quà tầng 3: chỉ con đúng **thứ năm** cho 1 Túi Quà Tết Trung Nguyên (291) | Script gọi gói 1277 cho mỗi con, nhưng ruột gói không còn trong dữ liệu |
| **Q5** | Mỗi phiên gọi Vua 1 lần. Thua Vua thì được đánh lại trong phiên, không trả thêm Cổ Đồng | Nguồn không nói |
| **Q6** | 1 Cổ Đồng đổi `0,3 × BasicGetExp` theo cấp nhân vật, cho nhân vật hoặc pet đang theo | 15 đồng đổi được 4,5 lần, thấp hơn thưởng Vua |
| **Q7** | Sức mạnh quái theo bảng M52, mục 6 | Chỉ số gốc trong DB là 2 và 5, không dùng được |

Tổng thưởng một phiên trọn vẹn là `33,5 × BasicGetExp`, khoảng 22,2 triệu EXP ở cấp 120. Phần này theo script gốc, cao hơn hẳn thưởng boss cuối phụ bản thường (khoảng 2,2 triệu).

### 2.3 Architect chốt

| # | Chốt | Lý do |
|---|---|---|
| **K1** | Dùng khung `dungeonrun` theo mẫu **Mê Trận** (`app/maze`, `h/maze`): phiên một người, trạng thái trong `Progress.Ext`, NPC qua `SetSpawnSource`, click qua `AddSpawnRunner` | Đã có cách ly phiên, khôi phục sau khi khởi động lại server |
| **K2** | Cả 10 con gửi xuống client với **cùng** NPC mẫu 1927, cùng hình, chỉ khác tên và mã bản sao | Dùng 1927 cho con đúng và 1928 cho con sai là lộ đáp án |
| **K3** | Nhiệm vụ 5468, 5469, 5471, 5472 chỉ làm qua menu của mình và **khoá** ở tầng service, cả nhận lẫn nộp, theo mẫu `tet_lock.go` | Hiện ai gọi thẳng `takeQuest(5468)` cũng lấy được vé quanh năm; 5469 và 5472 nuốt Cổ Đồng mà không trả gì |
| **K4** | Đếm lượt nhận vé miễn phí bằng `ConsumeDailyUse` với khoá `-5468` | Theo mẫu sự kiện Tết, không cần bảng mới |
| **K5** | Seed `supabase/seeds/zzz_fix102_zombie_lair.sql` đổi cột `t` của vật phẩm 3901 thành `202708182359` | Cột này đang là `202408202359`, nên đồng nào phát ra cũng hết hạn ngay |
| **K6** | Shop 117 chỉ bán khi sự kiện mở, chặn trong service mua | Client gọi thẳng được lệnh mua dù NPC ẩn |
| **K7** | Biến môi trường `ZOMBIE_LAIR_TEST_OPEN=1` mở sự kiện để chơi thử, theo mẫu `SUNKEN_TEST_ROUTE` (kể cả dòng trong `docker-compose.yml`), ghi log cảnh báo khi bật | Nếu không phải chờ tới tháng 8/2027 mới thử được |

## 3. Quy định

- Mỗi phần A–D một commit cục bộ. Cuối commit ghi dòng đồng tác giả của chính bạn nếu có. **Không** `git push`, không amend, không stage `.handoff/`, không worktree.
- Không sửa `.as`, SWF, bundle H5, `quietMethods`. Không `make game reset`, **không `make game up`**: Claude triển khai sau khi duyệt.
- Chỉ dùng Go. Không comment trong thân code, chỉ ghi chú đầu file. File dưới 400 dòng. Build chỉ bằng `go build -o bin/<tên> ./<pkg>`.
- Máy này mặc định Go 386: chạy `export GOARCH=amd64` trước. `-race` cần thêm `CGO_ENABLED=1`.
- Cổng DB đọc từ `docker/.env`, không in mật khẩu.
- Test 🔴 phải đỏ trước khi sửa. Đỏ chỉ vì chưa có hàm thì ghi rõ.
- Hiện trạng khác tài liệu này thì **dừng phần đó** và ghi vào báo cáo, không tự đổi luật.

## 4. Phần A: Luật thuần, `app/zombielair`

File: `spec.go`, `config.go` (lịch), `balance_m52.go` (mọi số tự đặt), `names.go`, `lair.go` (trạng thái).

- Spec: khoá `sao_huyet_cuong_thi`, map 2010, 2011, 2012, `EntryMap` 2010, `ExitMap` 9, `MinLevel` 50, `MinPlayers` 1, 60 phút, vé 3902, `CheckTicketExpiry`.
- Trạng thái lưu: tầng, pha (`idle`, `hunt`, `cleared`), hạn của tầng, số con đúng đã tìm ở từng tầng, tên đúng, danh sách 10 con (vị trí, tên, đúng/sai, đã hạ), Vua đã gọi chưa, Vua đã hạ chưa, thưởng còn nợ.
- **Bắt đầu tầng:** rút một bộ tên không trùng bộ của tầng trước, xếp `5 − đã tìm` con đúng và 5 con sai vào các vị trí ngẫu nhiên.
- **Tìm đủ 5 con đúng:** pha thành `cleared`, mọi con còn lại biến mất.
- **Hết 10 phút:** quái biến mất, pha về `idle`, giữ số đã tìm. Trận bắt đầu trước hạn mà xong sau hạn thì vẫn tính.
- Thua trận: con đó còn nguyên, không mất Cổ Đồng.
- Hạ một con hai lần (hai kết quả trận đến cùng lúc) chỉ tính một lần.

**Bộ tên** (thêm tiền tố "Cương Thi "; cột đầu là tên đúng):

| Đúng | Sai |
|---|---|
| Tham Ăn | Tham Ân, Tham Án, Than Ăn, Thăm Ăn, Tham Anh |
| Mê Ngủ | Mê Ngũ, Mê Ngư, Mẹ Ngủ, Mê Ngụ, Mê Người |
| Nhảy Nhót | Nhảy Nhọt, Nhẩy Nhót, Nháy Nhót, Nhảy Nhột, Nhạy Nhót |
| Lắm Lời | Lắm Lợi, Lắm Lỗi, Lầm Lời, Lắm Lờ, Làm Lời |
| Ham Vui | Hâm Vui, Ham Vùi, Ham Vai, Hàm Vui, Ham Tui |
| Sợ Ma | Sờ Ma, Sợ Mã, Sợ Má, Sợ Mưa, Sơ Ma |

**Vị trí** (từ `pl_battle` của ba map, ba điểm cuối là trung điểm): (320,370) (520,420) (730,550) (1010,600) (1050,700) (1250,710) (900,530) (420,395) (625,485) (870,575).

**Test 🔴:** luôn đúng 5 con sai và `5 − đã tìm` con đúng; trong một bộ, sáu tên khác nhau từng đôi sau chuẩn hoá NFC; hết giờ rồi bắt đầu lại không cho quá 5 con đúng mỗi tầng; chạy 1000 lần không treo với xúc xắc luôn trả 0; lưu rồi đọc lại `Ext` ra đúng trạng thái; lịch mở đúng từng mốc biên theo giờ Việt Nam.

## 5. Phần B: NPC 1633, vé, vào cửa, đổi Cổ Đồng

- Đưa NPC 1633 vào map 9 bằng `AddEventSpawns` khi sự kiện mở (mẫu: `h/magicparty/view.go`, `AddTo`). Toạ độ lấy từ template (3145, 1180). Người đang đứng sẵn ở map 9 không cần thấy ngay.
- Thêm bước click trong `ClickNpc`, đặt cạnh `warSpace`, trước `resolveDungeonSpawn`. Không để rơi xuống nhánh mở shop chung.
- Menu `onList`: Nhận Giấy Chiêu Mộ, Vào Sào Huyệt, Đổi Cổ Đồng lấy EXP nhân vật, Đổi Cổ Đồng lấy EXP pet, Cửa hàng, Thể lệ.
- Mọi `npcScript` phải kiểm lại: sự kiện đang mở, đang đứng ở map 9, không trong trận. Không tin menu đã gửi.
- **Nhận vé:** kiểm cấp và chỗ trống trước, rồi trừ lượt, rồi phát vé khoá. Phát lỗi thì hoàn lượt. `stack_max` của 3902 là 1.
- **Vào cửa:** đang có nhóm thì từ chối "Hãy rời nhóm trước, Sào Huyệt chỉ đi một mình." Trừ vé còn hạn sắp hết trước; tạo phiên lỗi thì trả lại vé.
- **Đổi Cổ Đồng:** hai lựa chọn "đổi 1" và "đổi hết". Trừ đồng rồi mới cộng EXP, cộng lỗi thì trả đồng. Đổi cho pet mà không có pet đang theo thì từ chối trước khi trừ.
- **K3, K5, K6** nằm ở phần này. Seed chỉ có một câu `update` có `where id = 3901`; áp tay vào DB sandbox bằng `docker exec -i supabase-db psql`, vì server không nạp lại seed khi DB đã có. Một test so hạn của 3901 với ngày kết thúc trong `config.go`, để năm sau không quên đổi một trong hai chỗ.

**Test 🔴:** ngoài lịch: NPC ẩn, script bị từ chối, shop 117 không bán được cả 3902 lẫn 6741; `takeQuest`, `takeBuildQuest`, `finishQuest` với bốn nhiệm vụ ở K3 bị từ chối; hai lệnh nhận vé song song chỉ được một vé; vé hết hạn không vào được; tạo phiên lỗi thì còn vé; túi đầy không mất lượt nhận vé; đổi Cổ Đồng khi lưu nhân vật lỗi thì còn nguyên đồng.

## 6. Phần C: Trong hang, trận đấu, thưởng

- Tiểu Cương Thi 1938, 1939, 1940 là NPC **tĩnh** có sẵn trên ba map, không tạo thêm bản sao. Menu theo pha: Bắt Đầu; nhắc gợi ý kèm số đã tìm và phút còn lại; Chuyển Tiếp tầng sau; ở tầng 3 là Triệu Tập Vua (12 Cổ Đồng); Rời Sào Huyệt (hỏi lại một lần).
- Bấm vào cương thi thì đánh ngay, không menu. Trận dùng `StartStageBattle` với `BossContext{Source: "stage", ...}` như Mê Trận.
- **Trước khi vào trận** kiểm túi còn đủ chỗ cho mọi vật phẩm có thể nhận, để không có quà nào rơi vào Túi Tạm Thời. Câu báo giống nhau cho con đúng và con sai, nếu không sẽ lộ đáp án.
- **Vua:** trừ 12 đồng, lưu trạng thái "đã gọi", lưu lỗi thì trả đồng. Vua hiện bằng NPC mẫu 1942 ở (900,530).
- **Trả thưởng:** kết quả trận ghi khoản nợ vào `Ext` trong cùng lần lưu với "đã hạ". `AfterBattle` mới trả và báo người chơi. Trả lỗi thì khoản nợ còn nguyên, thử lại ở lần bấm NPC, trận sau hoặc lần đăng nhập sau. Không trả hai lần.
- Hạ con sai mà không còn đồng nào thì không trừ, chỉ báo.
- Phiên hết giờ, rời hang hoặc hạ Vua xong: trả nợ còn lại trước khi đóng phiên. Hạ Vua xong thì về map 9 sau khi bấm Rời, không tự đẩy ra.
- Hạn 10 phút cần vòng tick riêng (mẫu `Run` của `h/sunken`) để quái biến mất đúng lúc, và nhắc khi còn 5 phút, 1 phút.
- Rớt mạng thì vào lại đúng tầng, đúng 10 con cũ. Đồng hồ vẫn chạy.

**Bảng M52** (phần trăm của creature 2192 ở cấp nhân vật, qua `dungeonrun.BuildFormation`):

| | HP | Công | Thủ | Đi kèm |
|---|---|---|---|---|
| Tầng 1 | 2 | 5 | 8 | không |
| Tầng 2 | 2 | 6 | 8 | không |
| Tầng 3 | 3 | 6 | 8 | không |
| Vua | 4 | 7 | 8 | 2 × 1430 |

**Nối dây trong `cmd/gameserver/main.go`, dễ sai:**
- `dungeonLifecycle.SetLeaveHook` chỉ giữ **một** hàm và Mê Trận đang dùng. Phải gọi cả hai, không ghi đè.
- Đăng ký `stageDispatcher` cho khoá của mình **sau** vòng lặp `AllSpecs()`, vì vòng đó đã gắn hàm mặc định.
- Thêm vào `SetPostBattleClearHook` và `SetStageLoginHook`.

**Test 🔴** (qua handler thật, mẫu ở `h/npc/fix83_maze_harness_test.go`):
- Payload của 10 con: mẫu NPC, hình, loại đều giống nhau, và không có trường nào khác theo đúng/sai.
- Thưởng EXP, bạc, Cổ Đồng ở từng tầng cấp 50, 120, 160 khớp mục 2.1. Quà 291 chỉ ra ở con đúng thứ năm tầng 3.
- Con sai: 0 đồng, 1 đồng, nhiều đồng. Thua trận: không đổi gì.
- Bấm mã bản sao của phiên người khác, của tầng khác, hoặc con đã hạ: bị từ chối.
- 11 đồng không gọi được Vua; 12 đồng gọi được một lần; thua rồi đánh lại không trừ thêm; thắng hai lần kết quả trùng chỉ trả một túi.
- Trả thưởng lỗi rồi thử lại: nhận đúng một lần. Khởi động lại service giữa chừng: khoản nợ và 10 con còn nguyên.
- Trận xong sau hạn 10 phút vẫn tính. Phiên hết 60 phút giữa trận: thưởng trận đó không mất.
- Rời Mê Trận vẫn chạy hàm dọn của Mê Trận.

## 7. Phần D: Kiểm tra và tài liệu

- `go vet ./...`, `go test ./...`, `-race` cho các gói đã đụng, `go build -o bin/gameserver ./cmd/gameserver`. Dán kết quả thật vào báo cáo, kể cả chỗ đỏ.
- `docs/memory/zombie-lair.md` (luật, số tự đặt, cách mở lại cho năm sau, cách bật chơi thử), link trong `docs/PROJECT_KNOWLEDGE_BASE.md`, một dòng trong `docs/CHANGELOG_FIXES.md`.
- `RESULT_FIX102.md`: commit từng phần, test 🔴 đã đỏ thế nào, điều khác TASK, điều chưa chắc.

**Chơi thử sau khi triển khai (người dùng):** Flash và H5 có hiện đúng tên từng con không, chữ có dấu có dễ phân biệt không, 10 vị trí có đi tới được không, độ khó Vua, nhạc và hình trận.

## 8. Ngoài phạm vi

- Các nhiệm vụ Vu Lan khác ở NPC 1633: `5246`–`5249`, `5447`. Không hiện trong menu, không sửa.
- Ruột túi 291 và 6741 giữ như DB. Mô tả 6741 có nhắc thời trang và vật phẩm phi hành, nhưng ruột hiện tại không có.
- Dòng "yêu cầu hối lộ tối đa 5 lần/ngày" trong bài VPT: không rõ thuộc phần nào, không làm.
