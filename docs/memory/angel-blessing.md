# Thiên Sứ Hạ Phàm — Nhiệm Vụ Kỳ Ngộ (`FIX_103`)

Hệ thống kỳ ngộ khi đánh quái ngẫu nhiên ngoài dã ngoại (nhiệm vụ loại `12`, `9000`–`9091`).

## 1. Dữ liệu & Luật chơi (Q1–Q6)

- Nguồn danh sách lấy động từ game data (`type = 12`, `sub_type` ∈ `12-1`, `12-2`, `12-3`, `min_level`), không chép cứng 92 mã.
- Bốn mốc cấp: `20`, `30`, `40`, `50` (`max_level = 160`). Luôn chọn mốc cấp **cao nhất** mà nhân vật đạt được.
- **Q1:** mỗi trận **thắng** quái ngẫu nhiên ngoài map (`IsWildEncounter == true`, không chạy trốn, không boss/stage/PVP) có **2%** gặp Thiên Sứ Eva, tung riêng cho từng người trong nhóm từ cấp `20`.
- **Q2:** tối đa **3 lần/ngày** (khoá `ConsumeDailyUse` = `-9000`). Đang giữ một nhiệm vụ loại `12` thì không gặp thêm.
- **Q3:** tỉ lệ bậc: Bình thường (`12-1`) **70%**, Trung cấp (`12-2`) **22%**, Cao cấp (`12-3`) **8%**. Trong bậc rút đều.
- **Q4:** chọn mốc cấp cao nhất `<= char.Level`.
- **Q5:** thưởng tính theo cấp lúc **nộp**, kẹp tối đa cấp `160`:

| Bậc | `sub_type` | EXP (nhân vật + pet đang theo) | Bạc khoá | Vật phẩm khoá |
|---|---|---|---|---|
| Bình thường | `12-1` | `1,5 × BasicGetExp` | `0,5 × BasicGetMoney` | không |
| Trung cấp | `12-2` | `3 × BasicGetExp` | `1 × BasicGetMoney` | `3` Kim Cương (`16`) |
| Cao cấp | `12-3` | `6 × BasicGetExp` | `2 × BasicGetMoney` | `5` Kim Cương (`16`), `2` Mảnh Vụn Ấn Thạch (`4673`) |

- **Q6:** lời mời hết hạn sau **10 phút**. Từ chối không mất lượt ngày. Nhận rồi huỷ **mất** lượt.

## 2. Kiến trúc (K1–K7)

- `internal/application/angel/`:
  - `balance_m53.go`: toàn bộ hằng số, tỉ lệ, TTL, bảng thưởng `CalcReward`.
  - `pool.go`: gom danh sách nhiệm vụ loại `12` động từ `gamedata`.
  - `service.go`: lưu lời mời trong bộ nhớ (`Offer{CharID, QuestID, ExpiresAt}`), tung xúc xắc `OnWildBattleVictory`, `TakePendingOffer`, `ClaimOfferForAccept`, `RollbackAccept`. Có sẵn lời mời còn hạn thì trận thắng sau hiện lại đúng lời mời đó, không tung lại.
- `internal/application/combat/angel_encounter.go`: interface `AngelEncounterRoller`, gọi trong `EndBattle` ngay sau `ApplyTetFestivalDrops`.
- `internal/presentation/rtmp/handlers/angel/handler.go`: gửi menu `onList` (NPC `104` — *Thiên Sứ Eva*, nội dung `start_text`, 2 lựa chọn `angel_accept_<qid>` / `angel_decline`) **chỉ trong `SetPostBattleClearHook`** sau khi màn hình trận đã đóng.
- `internal/presentation/rtmp/handlers/quest/accept_callbacks.go`: tách `PushQuestAcceptedCallbacks` dùng chung cho `TakeQuest`, `TakeBuildQuest` và `angel_accept_<qid>`.
- `internal/application/quest/angel_quest.go` & `accept_fee.go`: chặn nhận loại `12` ở tầng service (`AcceptQuestWithFeeInfo`) khi không có lời mời, sai mã hoặc quá hạn 10 phút. Khi lưu DB lỗi thì hoàn lượt và giữ lời mời.
- `internal/application/quest/daily_quest.go` & `complete_quest.go`: bỏ loại `12` khỏi `GetCompletedQuestIDs` và xoá dòng `character_quests` khi hoàn thành để gặp lại được từ tiến độ `0`.
- `internal/application/quest/complete_rewards.go`: tính thưởng động từ `appangel.CalcReward`, chặn `award_exp_re = -1` thành EXP âm, **luôn** trả `moneyBind` bất kể `money_type = 2`. Vật phẩm đi chung bước `ledger.Room` và rollback đầy đủ.
- `internal/application/quest/rule_errors.go`: tách từ `accept_fee.go` để giữ file dưới 400 dòng.
- **Lưu ý đọc lượt ngày:** `postgres.ItemDailyUseRepository` hiện không có hàm đọc không trừ lượt (và `FIX_103` không thêm migration DB), nên `app/angel.Service` dùng interface tuỳ chọn `DailyUseReader` kèm bộ đếm trong bộ nhớ `usedByChar` (và vẫn kiểm nguyên tử qua `ConsumeDailyUse` lúc nhận). Sau khi khởi động lại server mà chưa gặp lại, việc chặn quá 3 lượt vẫn chính xác lúc bấm nhận.

## 3. Chơi thử (`ANGEL_TEST_RATE`)

- Đặt `ANGEL_TEST_RATE=100` (giá trị `1`–`100`) trong môi trường server / `docker/.env` rồi khởi động lại để tăng tỉ lệ gặp khi chơi thử. Bỏ dòng này trước khi mở thật (mặc định `2%`).
- Checklist chơi thử Flash/H5:
  1. Menu `onList` có hiện sau khi màn hình trận đóng không?
  2. Chân dung Thiên Sứ Eva (`104`) có hiển thị đúng không?
  3. Treo máy tự đánh có bị menu làm đứng không?
  4. Mục `[Kỳ Ngộ]` trong bảng nhiệm vụ có hiện đúng không?
