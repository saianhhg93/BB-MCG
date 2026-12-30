# TASK `FIX_84`: nhiệm vụ gia tộc và dọn dữ liệu mồ côi

**Trạng thái:** **ĐÃ DUYỆT** (27/12/2026). Người dùng đã duyệt M29–M33 và giao việc.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `0424776b` (cuối `FIX_79_R2`, đã PASS).
**Báo cáo:** `.handoff/RESULT_FIX84.md`. **Thiết kế gốc:** mục 6 của `PLAN_DUNGEONS_FIX80_TO_84.md`; chỗ nào khác nhau thì theo file này.
**Có đổi DB:** 1 seed xoá 123 dòng mồ côi. Không thêm bảng, cột, function hay migration.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.
"Đạo Sư của mình" = NPC loại 11 có `class_id` bằng `ClassID` của nhân vật.

## 0. Các điểm đã chốt

### Người dùng đã duyệt

| # | Chốt |
|---|---|
| **M29** | **10 lượt** nhiệm vụ gia tộc mỗi ngày |
| **M30** | Bốc **loại** trước, các loại ngang nhau, rồi bốc nhiệm vụ trong loại đó |
| **M31** | 18 nhiệm vụ thiếu NPC (1686–1689, 1691–1693, 1762–1765, 5004–5010): **để ẩn**, không đụng tới |
| **M32** | Xoá dòng mồ côi bằng seed, thêm test canh dữ liệu |
| **M33** | Làm `FIX_84` trước `FIX_80A` |

### Architect chốt thêm sau khi khảo sát code

Người dùng có thể đổi các điểm này. Gemini **không** tự đổi; thấy vướng thì dừng và ghi vào báo cáo.

| # | Chốt | Lý do |
|---|---|---|
| **Q1** | Nhiệm vụ đã bốc được **giữ nguyên** tới khi nhận hoặc sang ngày. Bấm lại vẫn ra nhiệm vụ đó | Không thì bấm lại nhiều lần để chọn việc dễ, trái ý "bỏ vẫn tính lượt" |
| **Q2** | Lượt tính **lúc nhận**. Bỏ nhiệm vụ không hoàn lượt. Mỗi lúc chỉ giữ 1 nhiệm vụ gia tộc | Plan 6.2 mục 7; client có sẵn thông báo cho trường hợp đang giữ một nhiệm vụ |
| **Q3** | Hệ số thưởng theo số nhiệm vụ **đã xong** hôm nay, tối đa ở mức vòng 10 | Bỏ nhiệm vụ thì mất lượt nhưng không được nhảy hệ số |
| **Q4** | Trả nhiệm vụ phải **ở cùng map** với NPC nhận trả. Sai map thì báo cần gặp ai, ở đâu | Client có nút trả từ xa cho nhiệm vụ `finishNpc ≤ 0`. Thăm Hỏi không có mục tiêu nên nếu không kiểm thì xong ngay lập tức |
| **Q5** | Vẫn gửi `finishNpc = -1` cho client. Chỉ **server** hiểu −1 là Đạo Sư của mình | Flash và H5 đã tự xử lý −1 theo gia tộc. Đổi số này làm sai cách client liệt kê nhiệm vụ |
| **Q6** | Khi tính thưởng, cấp trên 160 coi như **160** | Bảng EXP hết ở 160; cấp 200 hiện ra gần 0 thưởng |
| **Q7** | **Không bốc** 12 nhiệm vụ: 6139 và 6174–6184 | Xem mục 2, dòng 9. Mỗi lượt có hạn, không nên ra việc gần như không làm được |

## 1. Quy định

- Mỗi phần A–E một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không dùng worktree.
- **Không sửa** `.as`, bundle H5, `quietMethods`. Không `make game reset`. Không in mật khẩu DB. Không đụng dữ liệu nhân vật thật.
- Không comment trong thân hàm Go. File mới dưới 400 dòng. `app/quest/service.go` và `h/npc/npc_click.go` đã quá dài: logic mới đặt ở file mới, hai file đó chỉ thêm lời gọi.
- Test 🔴 phải **đỏ trên nền cũ** trước khi sửa. Ghi kết quả đỏ vào báo cáo. Test nào chỉ đỏ vì chưa có hàm mới thì ghi rõ như vậy.
- Lỗi đọc hoặc ghi trạng thái ngày thì **từ chối thao tác**, không coi như trạng thái rỗng rồi ghi đè.
- `lockChar` không khoá lồng được. Hàm gọi bên trong `AcceptQuestWithFeeInfo`, `CompleteQuestWithChoice`, `AbandonQuest` không được khoá lại.

## 2. Kết quả khảo sát

Đọc code và DB ở chế độ chỉ đọc, chưa chơi thử trong game.

| # | Hiện trạng | Bằng chứng |
|---|---|---|
| 1 | Cả 285 nhiệm vụ `type 3` có `start_npc = -1`, nên không NPC nào giao | DB |
| 2 | Chỉ NPC 489 được xử lý riêng, và chỉ báo "không có nhiệm vụ gia tộc" | `h/npc/quest_boss_override.go`, `tryHandleNPC489` |
| 3 | Server chưa bao giờ gửi `onClassQuest`, dù Flash và H5 đều có hàm nhận | grep `internal/` không có kết quả; `QuestPanel.as:395` |
| 4 | Gọi thẳng `takeQuest` hoặc `takeBuildQuest` với mã loại 3 thì nhận được, không cần gặp NPC | `app/quest/accept_fee.go`, `AcceptQuestWithFeeInfo` |
| 5 | Nhiệm vụ đã xong bị chặn vĩnh viễn | `app/quest/daily_quest.go`, `isDailyResetQuestType` chỉ có loại 6 và 9 |
| 6 | `finish_npc = -1` bị bỏ qua ở mọi chỗ so NPC | `h/npc/npc_interaction.go:91`; `h/quest/notify.go:46,66,135,162`; `h/combat/battle.go:406`; `h/quest/lifecycle.go:90-94,190-194`; `app/quest/service.go:254-265` |
| 7 | Hệ số thưởng lấy theo `QuestN`, là tổng **mọi** nhiệm vụ từng làm | `app/quest/complete_rewards.go:32-34`; `service.go:1024-1027` |
| 8 | NPC dược liệu 1681–1686 bấm không cho gì. Quái Tuần Tra và Phản Đồ không có trên map hay trong đội hình nào | DB |
| 9 | 6174–6184 đòi nguyên liệu đúng **màu 2** (`q = 6`). Shop chỉ bán màu 0, 1, 3, 4, 5. Nguồn có `quality 6` chỉ là vài túi quà, và quái rơi hiếm ở 7 trong 11 món. 6139 đòi Hải Sản Xào (1638): không shop bán, không quái rơi, chỉ có trong 4 túi quà | DB |
| 10 | 6163–6173 đòi **màu 1** (`q = 1`): làm được. Shop 5–10 bán `quality 1`, làm tròn lên thành màu 1; NPC 41–46 mở các shop này. Riêng Kim Cương (16) màu 1 chỉ có ở shop 36 | DB; `app/shop/service.go:308` |
| 11 | Cả 6 Đạo Sư còn giao và nhận **nhiều nhiệm vụ loại khác** (loại 1, 2, 4, 6, 7, 10) | DB |

### Dữ liệu 6 loại

| Loại | Mã | Số | Cấp | NPC trả | Mục tiêu |
|---|---|---|---|---|---|
| Thăm Hỏi | 6001–6018 | 18 | 20–49 | NPC thật, ghi trong `finish_npc` | Không có |
| Thu Thập Đặc Sản | 6051–6056 | 6 | 20–160 | −1 | 3 dược liệu × 2 |
| Tìm Vật Tư | 6101–6184 | 84, bốc 72 | 30–160 | −1 | 1 món × 2 |
| Bắt Pet | 6401–6557 | 157 | 20–200 | −1 | 1 pet |
| Tuần Tra Gia Tộc | 6701–6714 | 14 | 20–160 | −1 | Hạ quái 1068–1081, 2 con |
| Truy Bắt Phản Đồ | 6801–6806 | 6 | 80–160 | −1 | Hạ quái 635–640, 1 con |

Xác định loại theo **khoảng mã** ở bảng này. Cấp 161–199 không có nhiệm vụ nào: đúng theo dữ liệu, không tự thêm.

### Đạo Sư và dược liệu

Thứ tự mã Đạo Sư **không** theo thứ tự gia tộc. Tìm Đạo Sư theo loại 11 và `class_id`, không viết cứng mã. Dược liệu thì nối theo bảng này.

| Gia tộc | `class_id` | Đạo Sư | Map | NPC dược liệu | Vật phẩm |
|---|---|---|---|---|---|
| Bàn Địa | 1 | 310 | 12 | 1681 | 3260 |
| Liêu Vân | 2 | 312 | 13 | 1682 | 3261 |
| Linh Vũ | 3 | 311 | 11 | 1683 | 3262 |
| Thiên Khung | 4 | 489 | 32 | 1684 | 3263 |
| Huyền Lâm | 5 | 427 | 39 | 1685 | 3264 |
| Lưu Hỏa | 6 | 639 | 25 | 1686 | 3265 |

## A. Nhận nhiệm vụ

**A1. NPC trả thực tế.** Viết một hàm dùng chung: nhận mẫu nhiệm vụ và `ClassID`, trả về mã NPC nhận trả.
- Loại 3 với `finish_npc = -1`: trả Đạo Sư của mình. Mọi trường hợp khác: giữ nguyên `finish_npc`.
- Dùng hàm này ở **mọi** chỗ trong dòng 6 mục 2.
- `EnrichQuestDTO`: điền `pos` và `fName` theo Đạo Sư của mình, nhưng `finishNpc` gửi đi vẫn là −1 (Q5).

**A2. Trạng thái ngày.** Thêm khoá `class_quest` vào `statfeature`, lưu trong `player.character_feature_states`:

| Trường | Nghĩa |
|---|---|
| `day` | Ngày, theo `gametime.DayKey` |
| `n` | Số lượt đã nhận hôm nay |
| `d` | Số nhiệm vụ đã xong hôm nay |
| `offer` | Mã nhiệm vụ đang mời, 0 nếu không có |

- Sang ngày mới thì cả ba số về 0. Nhiệm vụ nhận hôm qua vẫn trả được hôm nay, tính vào `d` của hôm nay.
- Mẫu cách lưu: `app/quest/callboard_colors.go`. **Khác mẫu đó một điểm:** JSON hỏng phải trả lỗi, không nuốt lỗi.

**A3. Bốc.** Dùng `s.roll` để test cố định được kết quả.
1. Lọc nhiệm vụ hợp cấp, chưa xong hôm nay, không nằm trong Q7.
2. Gom theo loại, bỏ loại rỗng, bốc loại với tỉ lệ ngang nhau, rồi bốc nhiệm vụ trong loại.
3. Lưu vào `offer`. Nếu `offer` cũ không còn hợp cấp thì bốc lại.

**A4. Bấm Đạo Sư.** Thay thân `tryHandleNPC489` (đổi tên cho hợp) để xử lý mọi NPC loại 11.

Đạo Sư gia tộc khác, hoặc nhân vật chưa có gia tộc: có nhiệm vụ loại khác thì mở `npcFuncInit` như thường, không thì gửi `flag 3`.

Đạo Sư của mình, xét từ trên xuống:

| Tình trạng | Xử lý |
|---|---|
| Đang giữ nhiệm vụ gia tộc, đủ điều kiện trả tại đây | `npcFuncInit` |
| Đang giữ Tuần Tra hoặc Phản Đồ chưa xong | Menu vào trận, xem phần D |
| Đang giữ nhiệm vụ gia tộc khác | Có nhiệm vụ loại khác **hoặc** nhiệm vụ gia tộc trả tại đây thì `npcFuncInit`; không thì `flag 2` |
| Không giữ, còn lượt, có nhiệm vụ để bốc, NPC **có** nhiệm vụ loại khác | `onList` hai mục: "Nhận nhiệm vụ gia tộc (còn X lượt)" và "Nhiệm vụ khác" |
| Như trên nhưng NPC không có nhiệm vụ loại khác | Gửi luôn `flag 1` |
| Hết lượt hoặc không có nhiệm vụ hợp cấp | Có nhiệm vụ loại khác thì `npcFuncInit`; không thì `flag 3` |

- Gửi `onClassQuest({flag, data}, npcId)`. Với `flag 1`, `data` phải có `qid`, `state = 102`, và cùng hình dạng với dòng nhiệm vụ mà server gửi khi nhận (kèm `data` là mẫu nhiệm vụ).
- Mục menu "Nhận nhiệm vụ gia tộc" phải **kiểm lại toàn bộ** điều kiện khi được chọn, gồm đúng map và đúng gia tộc.
- Hết lượt thì gửi kèm `onSystemMidMsg`: "Hôm nay bạn đã nhận đủ 10 nhiệm vụ gia tộc."

**A5. Chặn nhận sai.**
- Trong `AcceptQuestWithFeeInfo`, với loại 3: phải khớp `offer`, `n < 10`, và không giữ nhiệm vụ loại 3 nào khác. Sai thì trả `QuestRuleError` có câu tiếng Việt.
- Handler `TakeQuest` và `TakeBuildQuest`: với loại 3 phải đang ở map của Đạo Sư của mình.
- Ghi `n+1` và `offer = 0` **trước** khi tạo tiến độ. Tạo tiến độ lỗi thì trả lại trạng thái cũ.
- Nhận xong đẩy dấu trên đầu cho Đạo Sư và NPC trả.

**Test:**
- 🔴 `TestClassQuest_SixClansOwnMaster`: 6 gia tộc nhận được ở Đạo Sư của mình, bị từ chối ở 5 Đạo Sư còn lại.
- 🔴 `TestClassQuest_DirectAcceptRefused`: gọi thẳng `takeQuest` và `takeBuildQuest` với mã không được mời thì bị từ chối, không tạo tiến độ, không mất lượt.
- 🔴 `TestClassQuest_OfferKept`: bấm 5 lần ra cùng một mã. Nhận xong, bấm lại ra `flag 2`.
- 🔴 `TestClassQuest_DailyLimit`: lượt 11 ra `flag 3`; hôm sau nhận lại được.
- `TestClassQuest_CategoryFirst`: cấp 100, bốc nhiều lần với nguồn ngẫu nhiên cố định, mỗi loại hợp cấp xấp xỉ ngang nhau; không bao giờ ra 12 mã ở Q7.
- `TestClassQuest_MasterKeepsOtherQuests`: Đạo Sư có nhiệm vụ loại khác thì vẫn mở được nhiệm vụ đó, ở mọi dòng của bảng A4.
- `TestClassQuest_StateErrorKeepsState`: lỗi đọc trạng thái thì từ chối và không ghi đè.
- Mỗi lần nhận chỉ có **một** callback thêm nhiệm vụ.
- `quest_boss_fix66_test.go:193-216` dựng NPC 489 với loại 1: **sửa** cho đúng loại 11, không xoá.

## B. Trả, thưởng, bỏ

**B1. Kiểm nơi trả.** Trong handler `FinishQuest`, với loại 3: map hiện tại phải là map của NPC trả thực tế (A1). Sai thì trả `{flag: false, info: "Hãy tới gặp <tên NPC> ở <tên map> để trả nhiệm vụ."}`. Lấy map từ server, **không tin** tham số `n` của client.

**B2. Làm lại theo ngày.** Thêm loại 3 vào `isDailyResetQuestType`. Trả xong thì xoá dòng tiến độ như loại 6 và 9. Trong cùng ngày không ra lại nhiệm vụ đã xong.

**B3. Thưởng.**
- Trong cả hai chỗ ở dòng 7 mục 2, thay `QuestN` bằng `min(d, 9)`, với `d` đọc **trước** khi cộng. Cấp dùng `min(cấp, 160)`.
- Đọc `d` trước khi lấy vật phẩm hay pet của người chơi. Đọc lỗi thì từ chối trả nhiệm vụ.
- Trả thành công mới tăng `d`. Hoàn tác thì `d` giữ nguyên.
- `QuestN` vẫn tăng như cũ. Loại tiền vẫn theo mẫu nhiệm vụ: 1 = bạc khoá, 2 = bạc.

**B4. Bỏ nhiệm vụ.** `AbandonQuest` không giảm `n`, không tăng `d`. Đẩy lại dấu cho Đạo Sư.

**Test:**
- 🔴 `TestClassQuest_FinishAtOwnMaster`: trả được ở map Đạo Sư của mình; ở map khác bị từ chối, vật phẩm và pet còn nguyên.
- 🔴 `TestClassQuest_VisitCannotFinishRemotely`: Thăm Hỏi, nhận xong gọi `finishQuest` ngay ở làng thì bị từ chối; tới đúng NPC thì xong.
- 🔴 `TestClassQuest_RoundMultiplier`: vòng 1 hệ số 0,6; vòng 10 hệ số 1,5; `QuestN` lớn không ảnh hưởng.
- 🔴 `TestClassQuest_Level200Reward`: thưởng bằng cấp 160.
- 🔴 `TestClassQuest_RepeatNextDay`.
- 🔴 `TestClassQuest_AbandonKeepsTurn`: `n` giữ nguyên, hệ số lần sau không tăng.
- `TestClassQuest_AcceptYesterdayFinishToday`.
- Sửa các test cũ ở `service_test.go:573-690` theo luật mới, không xoá.

## C. Dược liệu

Hàm mới xử lý NPC 1681–1686, gọi từ `ClickNpc` cạnh `tryHandleHerbNPCClick`.

- Chỉ cho khi nhân vật đang giữ một nhiệm vụ Thu Thập Đặc Sản **cần đúng món đó** và chưa đủ. Mỗi lần bấm cho 1, không bao giờ vượt số cần.
- Đếm số đang có theo cùng cách `syncCollectObjectives` đếm.
- Phát qua `itemService.OpenLedger` (`Room` rồi `Give`), gửi ô túi bằng `rtmputils.SendLedger`, kèm một thông báo `onAddItem`.
- Đủ món thì cập nhật dấu ở Đạo Sư của mình. `PushCollectQuestNpcStates` đang bỏ qua `finish_npc ≤ 0`: sửa bằng hàm A1.
- Không cần thì báo "Bạn chưa cần dược liệu này." Túi đầy thì báo túi đầy và không phát.
- Hai lần bấm sát nhau không được phát quá số: kiểm và phát phải nằm trong cùng một khoá theo nhân vật.

**Test:**
- 🔴 `TestClassHerb_AllSixNPCs`: đúng 6 cặp NPC và vật phẩm.
- 🔴 `TestClassHerb_NotBeyondNeed`: bấm 5 lần vẫn chỉ có 2. Thêm bản bấm đồng thời, chạy với `-race`.
- `TestClassHerb_NoQuest`, `TestClassHerb_BagFull`: không phát gì.
- `TestClassHerb_EndToEnd`: 6051 từ lúc nhận tới lúc trả, món bị thu đúng số.

## D. Tuần Tra và Phản Đồ

- Bấm Đạo Sư của mình khi đang giữ nhiệm vụ chưa xong: gửi `onList` với "Vào trận: <tên nhiệm vụ>" và "Nhiệm vụ".
- Vào trận bằng `startQuestBattleForQuest`, với quái đúng theo mục tiêu. Giữ luật cấp quái của `FIX_66` (`min_level / 2`), không tự chỉnh chỉ số.
- Tuần Tra cần 2 con, mỗi trận 1 con, nên đánh **2 trận**. Thua thì không mất gì, đánh lại được.
- Dùng tiền tố script mới, ví dụ `class_quest_battle_<npc>_<quest>`. Khi chọn phải kiểm lại đúng map, đúng Đạo Sư và nhiệm vụ còn dở. Không nới `bossQuestOverrideIDs`.
- Thắng xong đẩy dấu "trả được" cho Đạo Sư của mình (`h/combat/battle.go:406`, dùng hàm A1).

**Test:**
- 🔴 `TestClassPatrol_TwoBattles`: 6701, trận 1 được 1/2, trận 2 được 2/2, rồi trả được.
- 🔴 `TestClassTraitor_OneBattle`: 6801.
- `TestClassBattle_WrongMasterRefused`: gọi thẳng script ở Đạo Sư khác hoặc sai map thì không vào trận.
- `TestClassBattle_AllTargetsBuild`: cả 20 nhiệm vụ dựng được đội hình, đúng mã quái. In bảng nhiệm vụ, quái, cấp, máu, công vào báo cáo.

## E. Dữ liệu, test canh, tài liệu

**E1. Seed** `supabase/seeds/zzz_fix84_orphan_quest_rows.sql`, đăng ký ở dòng cuối `auto_apply_seeds.txt`. Mẫu: `zzz_fix61_orphan_rows.sql`.

| Bảng | Mã cần xoá | Số |
|---|---|---|
| `data.data_tbl_quest_require` | 8401–8513, 8522, 8548, 8780, 8949–8952 | 120 |
| `data.data_tbl_quest_award` | 2631, 2751 | 2 |
| `data.data_tbl_quest_pre` | 3675 | 1 |

- Xoá theo mã cố định **và** `NOT EXISTS` nhiệm vụ tương ứng. Có dòng `qid` rỗng, nhớ xử lý `NULL`.
- Trước khi chạy, đếm lại bằng `SELECT`. Khác 120, 2, 1 thì **dừng và báo**.
- Chạy 2 lần: lần đầu xoá 123, lần hai xoá 0.

**E2. Test canh dữ liệu:** không dòng yêu cầu, thưởng, điều kiện nào trỏ tới nhiệm vụ không tồn tại. Theo cách các test canh sẵn có trong repo; không có DB thì bỏ qua và ghi rõ là đã bỏ qua.

**E3. Tài liệu:** `docs/memory/npc-quest-system.md`, `docs/CHANGELOG_FIXES.md`. Nếu tạo file memory mới thì thêm link vào `docs/PROJECT_KNOWLEDGE_BASE.md`.

**Test đi trọn:** mỗi loại trong 6 loại có một test từ bấm Đạo Sư, nhận, làm, tới trả và nhận thưởng.

## 3. Không làm trong đợt này

- 18 nhiệm vụ ở M31. Nhiệm vụ cho cấp 161–199.
- Thêm nguồn nguyên liệu màu 2 hoặc Hải Sản Xào.
- Liên kết tới Đạo Sư trong chữ nhiệm vụ ở H5: bundle không hỗ trợ và không được sửa.
- Cân lại chỉ số quái Tuần Tra và Phản Đồ.

## 4. Kiểm trước khi nộp

1. `gofmt -l` sạch. `make vet`, `make test`, `make build` đạt. Chạy với `GOARCH=amd64`.
2. `-race` cho `app/quest`, `h/quest`, `h/npc`, `h/combat`.
3. Seed chạy 2 lần, ghi số dòng mỗi lần.
4. `git status` chỉ còn `.handoff/`.
5. `make game up`, xem log không có lỗi mới.
6. Báo cáo ghi: commit từng phần, test đỏ trước và xanh sau, bảng quái phần D, chỗ khác với TASK này và lý do, việc chưa kiểm được.
7. **Dừng lại, chờ Claude review.** Không tự làm tiếp `FIX_80A`.

## 5. Người dùng chơi thử sau khi PASS

1. Gặp Đạo Sư của gia tộc mình: nhận được nhiệm vụ, và các nhiệm vụ khác của NPC vẫn mở được.
2. Gặp Đạo Sư gia tộc khác: không nhận được nhiệm vụ gia tộc.
3. Thăm Hỏi: tới đúng NPC mới trả được.
4. Thu Thập Đặc Sản: lấy dược liệu ở 3 làng, không lấy dư được.
5. Tuần Tra: đánh 2 trận ở Đạo Sư rồi trả.
6. Bỏ một nhiệm vụ: số lượt còn lại không tăng.
7. Làm 2 nhiệm vụ liên tiếp cùng cấp: thưởng lần sau cao hơn lần trước.
8. Thử cả Flash và H5, ít nhất ca 1 và ca 3.
