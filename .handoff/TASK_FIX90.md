# TASK `FIX_90`: Tự động hoàn thành nhiều phụ bản

**Trạng thái:** **ĐÃ DUYỆT** (29/12/2026). Người dùng chốt trọn Q1–Q9 theo đề xuất.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `8f4be4ae` (`FIX_89` đã đóng), trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`.
**Báo cáo:** `.handoff/RESULT_FIX90.md`.
**Cổng DB sandbox:** Postgres `55432`, Studio/MCP `55433`, đọc từ `docker/.env`. `CLAUDE.md` còn ghi 54322 và 54323, không dùng ở sandbox.
**DB:** một migration chỉ gồm ba hàm SQL, không bảng mới, không seed. **Client:** không sửa.
**Hạn:** nếu kịp thì nộp trước 16/01/2027 để chơi thử chung. Không kịp thì `FIX_85`–`FIX_89` vẫn đi trước.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Đổi phạm vi và các điểm đã chốt

**Đề bài cũ sai.** Roadmap ghi phải thêm `autoTaskSweepSure` và `autoTaskSweepCancel`. Hai lệnh này nằm trong đoạn code Flash không bao giờ chạy tới:

- Chúng chỉ có trong `turnSweep()` (`AutoTaskPanel.as:763`), và nơi duy nhất gọi hàm đó là `closePanel()` khi `sweepFlag` là `true`.
- `sweepFlag` của bảng này khởi tạo `false` và không có dòng nào gán lại. `onTaskSweepSure` là hàm rỗng. H5 không gọi hai lệnh này.

**Tính năng nhiều phụ bản đã có sẵn trên cả Flash và H5**, theo kiểu hàng đợi: bảng 8 phụ bản, bấm Bắt đầu ở từng ô, ô sau chờ ô trước. Server đã nhận các lệnh này nhưng làm sai so với hướng dẫn hiện ngay trong bảng (`TASKSWEEPPANEL_U[21]`). `FIX_90` sửa phần đó.

**Người dùng chốt.** Cột "Nguồn" cho biết điểm nào có căn cứ, điểm nào do Claude đặt.

| # | Chốt | Nguồn |
|---|---|---|
| **Q1** | Đổi phạm vi như trên, không làm `autoTaskSweepSure` và `autoTaskSweepCancel` | Code client |
| **Q2** | Thưởng bằng **thưởng boss cuối khi tự đánh**: EXP, bạc khoá và vật phẩm. Không gồm EXP từng trận và rương dọc đường | "Nhận phần thưởng tương ứng của phụ bản" (client). Chọn mức boss cuối là **tự đặt**; bảng EXP trong client cao hơn, xem mục 2 |
| **Q3** | Mỗi phụ bản **1 lần thưởng mỗi ngày**, chung cho tự đánh và tự động. Riêng Kho Báu Đại Mạc: tối đa 1 lần tự động mỗi ngày, còn tự đánh vẫn không giới hạn như hiện nay | **Tự đặt**, theo luật một ngày một lần đã có ở `FIX_80B` |
| **Q4** | Miễn phí **1 lần/ngày** ở cấp 100–119, **2 lần/ngày** từ cấp 120. Hết lượt, hoặc dưới cấp 100, thì tốn 1 Sách Tự Động Hoàn Thành Phụ Bản (3630) | Client và trang 4399 |
| **Q5** | Mỗi lần tốn thêm **1 vé vào cửa** của phụ bản đó và bạc. Phải từng thắng boss cuối phụ bản đó bằng tay | Client. "Thắng boss cuối" là cách hiểu câu "sau khi hoàn thành phụ bản" |
| **Q6** | Giá bạc theo bảng H5 (100.000–200.000). Flash ghi cao hơn tới 100.000 ở phần lớn phụ bản, nên người chơi Flash bị trừ ít hơn số đã hiện | Hai client ghi khác nhau. Chọn giá thấp là **tự đặt**, để không ai bị trừ quá số đã xác nhận |
| **Q7** | Giữ **tối đa 5 lần tự động/ngày** của U4 cho bảng này, đếm riêng với 5 lượt quét Tinh Cung | U4 đã duyệt là "giữ chung". Người dùng chốt đếm riêng, **thay thế U4**, vì hai bảng là hai hệ thống khác nhau |
| **Q8** | Hủy phụ bản **đang chạy**: nhận EXP theo số trận đã xong, không bạc, không vật phẩm, không hoàn phí. Hủy phụ bản **đang đợi**: hoàn bạc, lượt, sách, vé | EXP theo thời gian có trong client. Phần còn lại **tự đặt** |
| **Q9** | Hoàn thành nhanh: 9, 10 hoặc 12 vàng tùy phụ bản, giảm dần theo thời gian còn lại, ít nhất 1 vàng | Mức 9/10/12 giống nhau ở cả hai client. Giảm dần theo cách `CalcSweepRemainingGold` đang làm |

**Architect chốt khi khảo sát:**

| # | Chốt | Lý do |
|---|---|---|
| **K1** | Viết package mới `app/autodungeon`, chuyển sáu lệnh `autoTask*` và `getAutoTaskData` sang đó | `app/dungeonrun` đã phụ thuộc `app/quest`. Cho `quest` gọi lại `dungeonrun` sẽ thành vòng import |
| **K2** | Lưu trạng thái bằng khóa mới `auto_dungeon` trong `player.character_stat_features` | Khóa `auto_task` còn dùng cho quét Tinh Cung. Hai service ghi chung một khóa sẽ đè dữ liệu của nhau |
| **K3** | Rút thưởng **một lần lúc bắt đầu** rồi lưu lại | Rút lúc nhận thì người chơi để túi đầy để rút lại hộp 50% |
| **K4** | Thế Giới Số (tid 13–15) từ chối: "Phụ bản này chưa mở." | Server chưa có phụ bản này |
| **K5** | Liệt Diễm và Lang Huyệt chỉ nhận độ Dễ (tid 4 và 7). Tid 5, 6, 8, 9 từ chối: "Phụ bản này hiện chỉ có độ Dễ." | Server mới có một độ khó. Chỉ Quỷ Hút Máu có đủ ba |
| **K6** | Không sửa `task_sweep.go`, trừ lỗi đọc thiếu tham số ở phần D | Đó là quét Tinh Cung, việc khác |

## 1. Quy định

- Mỗi phần A–E một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không dùng worktree.
- **Không sửa** `.as`, SWF, bundle H5, `quietMethods`. **Không** `make game reset`. Không in mật khẩu DB.
- Không comment trong thân hàm Go, chỉ ghi chú đầu file. File dưới 400 dòng.
- Migration tạo bằng `supabase db diff --db-url`, không viết tay, không có `insert` dữ liệu chạy lúc migrate.
- Test 🔴 phải đỏ trên nền cũ trước khi sửa. Đỏ chỉ vì chưa có hàm hay file thì ghi rõ như vậy.
- Thấy hiện trạng khác mục 2 thì dừng và ghi vào báo cáo.

## 2. Kết quả khảo sát

**Bảng tid**

| tid | Phụ bản | Khóa `dungeonrun` | Độ khó | Số trận | Phút | Bạc | Vàng | Vé |
|---|---|---|---|---|---|---|---|---|
| 1 | Mê Huyễn Động | `me_huyen_dong` | – | 6 | 18 | 100.000 | 9 | 3018 |
| 2 | Kho Báu Đại Mạc | `kho_bau_dai_mac` | – | 6 | 18 | 100.000 | 9 | 293 |
| 3 | Lục Tiên Cảnh | `luc_tien_canh` | – | 6 | 18 | 100.000 | 9 | 1973 |
| 4 | Liệt Diễm Thâm Uyên | `liet_diem_tham_uyen` | – | 7 | 21 | 100.000 | 10 | 2845 |
| 7 | Trở Về Lang Huyệt | `lang_huyet` | – | 7 | 21 | 100.000 | 10 | 2016 |
| 10 | Quỷ Hút Máu (Dễ) | `quy_hut_mau` | 1 | 7 | 21 | 100.000 | 10 | 3444 |
| 11 | Quỷ Hút Máu (Thường) | `quy_hut_mau` | 2 | 7 | 21 | 150.000 | 10 | 3444 |
| 12 | Quỷ Hút Máu (Khó) | `quy_hut_mau` | 3 | 8 | 24 | 200.000 | 12 | 3444 |
| 16 | Thám Hiểm Di Tích | `tham_hiem_di_tich` | – | 8 | 24 | 200.000 | 12 | 6104 |

Mỗi trận 180 giây. Vé, tên và cấp tối thiểu lấy từ `DungeonSpec`, **không** chép số sang bảng mới.

**So mức thưởng ở cấp 120** (tính từ công thức, `BasicGetExp[120]` = 663.000)

| Phụ bản | Đang trả | Thưởng boss cuối (đề xuất) | Bảng `EXP_SWEEP` của client |
|---|---|---|---|
| Mê Huyễn Động | 45.000 EXP, 15.000 bạc | khoảng 2,21 triệu EXP, 0,96 triệu bạc khoá, vật phẩm | khoảng 5,97 triệu EXP |
| Quỷ Hút Máu (Dễ) | 100.000 EXP, 24.000 bạc | khoảng 4,42 triệu EXP, 1,93 triệu bạc khoá, vật phẩm | khoảng 9,93 triệu EXP |

Hiện người chơi trả 100.000 bạc cho Mê Huyễn Động mà chỉ nhận lại 15.000. Theo `EXP_SWEEP` thì bỏ đó cho máy chạy lại lời hơn thưởng boss cuối khi tự đánh, nên không dùng.

**Lỗi đang có ở server** (`app/quest/autotask_sweep.go`)

1. `CompleteAutoTask` chỉ đòi 3 phút, trong khi client đếm 18–24 phút. Gửi lệnh sớm là xong sớm.
2. `promoteQueue` chọn phụ bản kế tiếp bằng cách duyệt map Go, nên thứ tự ngẫu nhiên.
3. Offline thì hàng đợi đứng yên: phụ bản sau chỉ bắt đầu khi client báo xong phụ bản trước.
4. `loadDayState` luôn được gọi với cấp 120 khi hiện bảng, nên cấp 100–119 thấy 2 lượt nhưng dùng được 1. Dưới cấp 100 đang được 1 lượt.
5. Không kiểm đã từng qua phụ bản, không trừ vé, nhận cả Thế Giới Số chưa có.
6. Hủy không nhận EXP và không hoàn gì.
7. Hoàn thành nhanh luôn 10 vàng. Ô đang đợi cũng có nút này nhưng server không phản hồi.
8. `GetAutoTaskAward` xóa thưởng trước khi trao và bỏ qua lỗi lưu, nên lỗi DB là mất thưởng. Không trao vật phẩm.
9. `StartAutoTask` trừ sách trước khi lưu bạc, không hoàn khi lỗi. `saveState` nuốt lỗi.

**Dạng dữ liệu client cần** (giữ nguyên, cả hai client đọc như nhau)

```
{ todayNum, useNum, ct,
  data: { data: {id, st} | null, queue: {"<tid>": 1}, finish: {"<tid>": 1} } }
```

- `ct`, `st` là mili giây theo giờ server, kiểu `float64`. Số lượt miễn phí còn lại = `todayNum − useNum`.
- Trả lời lệnh qua `onAutoTaskStart` và `onAutoTaskCompleteByGold`. `getAutoTaskData` vừa trả kết quả vừa gửi `onAutoTaskLogin`. Giữ nguyên.
- **Chưa xác minh được trên Flash:** bản dịch ngược `CallBack.as` rỗng và SWF chính bị mã hoá, nên không tra được Flash có nhận ba tên callback này hay không. H5 thì có. Việc này nằm ở mục chơi thử.

**Code có sẵn để dùng lại**

- `dungeonrun.Service`: `RewardedToday`, `ActiveRunForChar`, `SpecByKey`, `DifficultyAt`.
- `h/instance/dungeon_rewards.go::flushRewards`: mẫu trao thưởng trọn gói bằng `Room` → `Give` → ghi nhận → cập nhật nhân vật, lỗi thì `Undo`.
- `h/npc/dungeon_entry.go::selectEntryTicket`: chọn vé trong túi thường và túi nhiệm vụ, có kiểm hạn vé.
- `player.instance_daily_rewards`: khóa chính (nhân vật, phụ bản, ngày), `run_id` bắt buộc nhưng không có khóa ngoại.
- Trên DB sandbox chưa có dòng `auto_task` nào, nên không cần chuyển dữ liệu cũ.

## 3. Phần A: Hàm SQL

Quy ước: `run_id = 0` nghĩa là suất do tự động hoàn thành giữ. Phiên thật luôn có `run_id > 0`.

| Hàm | Việc |
|---|---|
| `player.reserve_auto_dungeon(p_character_id, p_dungeon, p_day)` → boolean | Thêm dòng với `run_id = 0`, `on conflict do nothing`. Trả `true` khi thêm được |
| `player.release_auto_dungeon(p_character_id, p_dungeon, p_day)` → boolean | Xóa đúng dòng đó, **chỉ khi** `run_id = 0` |
| `player.has_cleared_dungeon(p_character_id, p_dungeon, p_min_difficulty)` → boolean | Có dòng `instance_run_members` nào với `reward_state <> 'none'` ở phụ bản đó, độ khó ≥ tham số. Tham số 0 là bỏ qua độ khó |

`security invoker`, `set search_path to ''`, quyền giống các hàm trong migration `fix80b`. Thêm ba phương thức tương ứng vào repository Postgres.

Hàm `set_instance_run_member_daily_reward` không đổi: gặp suất đã giữ thì nó trả `false`, nên tự đánh sau đó không có thưởng lần hai.

**Test 🔴 với DB thật** (cách chạy như `TestFix89A`, dọn sạch dữ liệu test):
- Giữ suất hai lần cùng ngày: lần hai `false`. Ngày khác: được.
- Giữ suất rồi gọi `set_instance_run_member_daily_reward`: `false`.
- Có dòng của phiên thật thì `release` trả `false` và dòng còn nguyên.
- `has_cleared_dungeon`: chưa đánh, đã vào nhưng chưa thắng, đã thắng độ 1 mà hỏi độ 3, đã thắng độ 3 mà hỏi độ 1.

## 4. Phần B: Package `app/autodungeon`

**Trạng thái lưu:** `day`, `freeUsed`, `startedToday`, `active`, `queue`, `finished`.

- `queue` là **mảng có thứ tự**, không phải map.
- Mỗi mục giữ: tid, ngày giữ suất, thời điểm bắt đầu, thưởng đã rút, và những gì đã trả (bạc khoá, bạc thường, dùng lượt miễn phí hay sách, vé).
- Dữ liệu hỏng hoặc thiếu trường: coi mục đó là rỗng, không panic.

**`advance(now)`**, chạy ở đầu mọi lệnh:
- Khi `active.start + số trận × 180 giây ≤ now`: chuyển sang `finished`, phụ bản kế tiếp bắt đầu từ **đúng lúc phụ bản trước xong**, rồi lặp lại. Nhờ vậy offline vẫn chạy hết hàng đợi.
- Sang ngày mới: `freeUsed` và `startedToday` về 0. `active`, `queue`, `finished` giữ nguyên.

**Số lượt miễn phí:** cấp dưới 100 là 0, 100–119 là 1, từ 120 là 2. Luôn dùng cấp thật của nhân vật, kể cả khi chỉ hiện bảng.

**Thưởng:** thêm một hàm công khai trong `dungeonrun` gọi `calcFinalReward` theo spec, độ khó và cấp. Không chép công thức.

**Hoàn thành nhanh:** `ceil(vàng gốc × thời gian còn lại / tổng thời gian)`, ít nhất 1. Ô đang đợi tính đủ vàng gốc. Phụ bản kế tiếp bắt đầu từ lúc này.

**Test 🔴:**
- Còn 4 giây thì chưa xong; đủ giờ thì xong. Giữ dung sai 3 giây hiện có, chỉ cho lệnh `autoTaskComplete`.
- Ba phụ bản 1, 16, 4 xếp theo thứ tự đó. Offline 2 giờ rồi mở bảng: cả ba đã xong. Offline 20 phút: 1 xong, 16 đang chạy với `st` = lúc 1 xong. Lặp test ít nhất 50 lần để bắt thứ tự ngẫu nhiên.
- Số lượt miễn phí ở cấp 99, 100, 119, 120.
- Qua nửa đêm: lượt về 0, thưởng chưa nhận còn nguyên.

## 5. Phần C: Bắt đầu và hủy

**Bắt đầu**, kiểm theo thứ tự này, mỗi lỗi một câu báo riêng và không trừ gì:

1. tid có trong bảng ở mục 2 (K4, K5).
2. Phụ bản chưa có trong `active`, `queue`, `finished`. Ba độ khó của Quỷ Hút Máu tính là **một** phụ bản.
3. Đủ cấp tối thiểu của phụ bản.
4. Không ở trong phiên phụ bản nào.
5. Đã từng thắng boss cuối. Quỷ Hút Máu phải thắng ở đúng độ khó đó hoặc cao hơn.
6. Chưa quá 5 lần trong ngày.
7. Hôm nay chưa nhận thưởng phụ bản này. `RewardedToday` bỏ qua Kho Báu Đại Mạc, nên kết quả cuối cùng dựa vào bước giữ suất.
8. Đủ bạc, có vé còn hạn, có lượt miễn phí hoặc có sách 3630.

Rồi làm: giữ suất → trừ vé và sách → trừ bạc → lưu trạng thái. **Lỗi ở bước nào thì hoàn mọi bước trước đó**, kể cả nhả suất. Bạc trừ bạc khoá trước, như `deductAutoSilver`.

**Hủy phụ bản đang chạy:** EXP = EXP đã rút × số trận đã xong / tổng số trận. Dưới 3 phút là 0. Suất trong ngày **không** nhả. Lưu trạng thái lỗi thì không cộng EXP.

**Hủy phụ bản đang đợi:** hoàn đúng loại và số bạc đã trừ, vé và sách (dạng khoá), nhả suất, giảm `startedToday`. Lượt miễn phí chỉ hoàn nếu còn trong ngày đã dùng. Túi đầy thì từ chối hủy và báo người chơi.

**Test 🔴:**
- Mỗi điều kiện 1–8 một ca bị từ chối, kiểm bạc, vé, sách, suất không đổi.
- Làm hỏng lần lượt từng bước (giữ suất, trừ vé, trừ bạc, lưu trạng thái): mọi thứ về như trước.
- Hai lệnh bắt đầu cùng tid chạy song song (`-race`): chỉ một lệnh được, trừ phí một lần.
- Hủy lúc 0, 2 phút 59, 3 phút, và giữa chừng. Hủy hai lần không nhận hai lần EXP.
- Hủy ô đang đợi: hoàn đủ. Hủy khi túi đầy: vẫn ở hàng đợi.

## 6. Phần D: Nhận thưởng và handler

- `autoTaskGetAward`: kiểm chỗ trống cho **toàn bộ** vật phẩm trước, trao, lưu trạng thái, rồi cộng EXP và bạc khoá. Lỗi ở đâu thì trả lại hết và thưởng vẫn còn để nhận. Túi đầy: "Túi đồ đã đầy, phần thưởng được giữ lại."
- Gửi callback cập nhật túi, bạc, EXP và lên cấp như `flushRewards`.
- `autoTaskCompleteByGold`: báo đúng lý do. Hiện mọi lỗi đều báo "Vàng không đủ".
- `wire` dùng dạng ở mục 2. Không gửi thưởng đã rút xuống client.
- Handler mới đặt ở `h/quest/auto_dungeon.go`. Bỏ code `autoTask*` cũ trong `app/quest` và handler cũ. Test cũ của phần này (`autotask_sweep_test.go`, `autotask_sweep_fix66_test.go`): chuyển các điều còn đúng sang package mới, và **liệt kê trong báo cáo** từng kiểm tra đã bỏ hoặc đổi số, kèm lý do. Test của quét Tinh Cung giữ nguyên.
- `TaskSweepSure` đọc `args[2]` khi mới kiểm có 1 tham số. Thêm kiểm độ dài, thiếu thì trả `{"taskId": 0}`.

**Test 🔴:**
- Túi đầy: không mất gì. Dọn túi nhận lại: **đúng** thưởng đã rút, không rút lại.
- Hai lệnh nhận song song: trao một lần.
- Lỗi lưu trạng thái và lỗi cập nhật nhân vật: thưởng còn nguyên, túi không có vật phẩm thừa.
- Thưởng tid 1, 4, 10, 11, 12 ở cấp 120 bằng thưởng boss cuối cùng độ khó.
- Tự động xong Mê Huyễn Động rồi tự đánh trong ngày: không có thưởng boss cuối lần hai. Và ngược lại.
- `taskSweepSure` với 1 và 2 tham số không panic.

## 7. Phần E: Nối dây và tài liệu

- Nối ở `cmd/gameserver/main.go`. File này đã rất dài, chỉ thêm vài dòng.
- Cập nhật `docs/memory/maze-sth-autotask.md`: phần Auto Task đang ghi tên lệnh không có thật (`autoTaskQuick`, `taskSweepStart`...). Sửa theo `h/quest/handler.go`. Thêm một mục vào `docs/CHANGELOG_FIXES.md`.

## 8. Không làm

- Không thêm `autoTaskSweepSure`, `autoTaskSweepCancel`.
- Không đổi Tinh Cung, NV Thần Tu, giá sách 3630, thưởng và luật vào cửa khi tự đánh.
- Không cấm Đấu Trường, Chiến Trường khi đang chạy tự động, dù hướng dẫn client có nói. Để sau nếu cần.
- Không đụng `quietMethods`.

## 9. Kiểm trước khi nộp

- `go vet`, `gofmt -l`, toàn bộ test với `GOARCH=amd64`. `-race` (`CGO_ENABLED=1`) cho `autodungeon`, `dungeonrun`, `quest`, và hai package handler `quest`, `instance`.
- Migration áp được vào DB sandbox; chạy `supabase db diff` lần nữa không còn khác biệt.
- Báo cáo ghi: commit từng phần, test nào đỏ trước khi sửa và đỏ vì sao, việc gì **chưa** làm hay chưa kiểm được.

## 10. Người dùng chơi thử

Chạy `make game up` trong `MCG-Copy` trước. Làm trên **cả Flash và H5**:

1. Mở bảng Tự Động Hoàn Thành Phụ Bản. Cấp 120 thấy 2 lượt miễn phí.
2. Bấm Bắt đầu phụ bản chưa từng qua: bị từ chối, có câu giải thích.
3. Bắt đầu hai phụ bản đã qua. **Trên Flash, xem bảng có tự cập nhật ngay không**, hay phải đóng rồi mở lại. Đây là điểm chưa tra được từ code.
4. Bấm Hoàn thành nhanh ở ô đang chạy, xem số vàng hỏi và số vàng bị trừ.
5. Thoát game hơn 25 phút rồi vào lại: phụ bản sau đã chạy hoặc đã xong.
6. Nhận thưởng, xem EXP, bạc khoá và vật phẩm.
7. Hủy một ô đang chạy và một ô đang đợi.
