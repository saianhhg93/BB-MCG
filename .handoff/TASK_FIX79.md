# TASK `FIX_79`: Hành Lang Vô Tận, Kiếp Nạn Vô Ưu, Thí Luyện phải đánh thật

**Trạng thái:** **ĐÃ DUYỆT** (27/12/2026): người dùng đồng ý cả K1–K7 theo đề xuất. **Chưa giao thi công:** chỉ bắt đầu sau khi `FIX_78` (`daae0aab..9caad3ab`) được Claude chốt PASS và người dùng giao việc.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude. **Ngày lập:** 27/12/2026.
**Nền:** commit cuối của `FIX_78` sau khi PASS (hiện là `9caad3ab`; nếu có vòng sửa thì lấy commit cuối của vòng đó). Bản khảo sát đọc code ở `daae0aab`–`eaf8b0c2`.
**Báo cáo:** `.handoff/RESULT_FIX79.md`. **Số cũ trong PLAN:** `FIX_68`. Theo D3–D6, D9 của `PLAN_DUNGEONS_AND_QUESTS.md`.
**Có đổi DB:** 1 seed sửa quà trong 24 vật phẩm. Không thêm bảng, cột, function hay migration.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Các điểm người dùng đã chốt

| # | Câu hỏi | Đã chốt |
|---|---|---|
| **K1** | Đội hình 9 tầng Kiếp Nạn và 5 ải Thí Luyện | Bảng K1a, K1b |
| **K2** | Có cân lại chỉ số boss không? | **Có.** Chỉ số trong DB làm độ khó đảo lộn (bảng K2) |
| **K3** | D5 áp dụng thế nào? | Qua tầng n lần đầu: nhận ngay **2 Linh Vũ**, thêm **2 Lông Vũ Ngũ Sắc** nếu n là 3, 6, 9. Mỗi ngày: nhận một lần, tầng n cho **n Linh Vũ** và **n÷3 Lông Vũ** (làm tròn xuống). Tầng 9 = 9 và 3 |
| **K4** | Túi ngày Hành Lang | Đã qua tầng 1–4: túi ☆ (4934) = **30 điểm Dũng Khí**. Tầng 5–8: túi ☆☆ (4935) = **60 điểm** |
| **K5** | Quà trong túi Thí Luyện (4725–4734) | Bảng K5 |
| **K6** | Luật Thí Luyện: map, giờ, mạng, sao | Bảng K6. Gồm việc **đổi map của 4 trong 5 ải** |
| **K7** | Sửa 4 vật phẩm Anh Linh và Ấn Thạch đi kèm quà Thí Luyện? | **Sửa** theo chữ trên vật phẩm: 4591 = 500 và 4592 = 1.500 điểm Anh Linh; 4673 = 10 và 4674 = 50 Bụi Ấn Thạch. Hiện 4591, 4673 dùng xong không được gì, 4592 ra 28 món linh tinh, 4674 không có quà |

**Có nguồn:** 9 boss Kiếp Nạn (9 thành tựu 6166–6174, 9 NPC 1823–1831), boss của 5 ải (VPT và client), chữ trên vật phẩm ở K7, túi lần đầu Hành Lang (VPT).
**Mình tự đặt:** mọi con số ở K2–K6, quái phụ đi kèm, và chỗ đánh dấu (?) ở K1a.

### K1a. Chín tầng Kiếp Nạn

Quái lấy theo nhãn "Kiếp Nạn Vô Ưu" trong DB. Số trong ngoặc là mã quái.

| Tầng | NPC | Boss | Quái phụ | Căn cứ cho số tầng |
|---|---|---|---|---|
| 1 | **1823** | Ma Chiến (1272) | Phân Thân Ma Chiến (1273, 1315) | Client tầng 1: "cận vệ" của Chu Ma Vương |
| 2 | 1824 | Quỷ Vương (1274) | Kẻ Vãng Lai, Lão Ông, Ma Bệnh, Tử Thần (1275–1278) | Client tầng 2: "sinh lão bệnh tử" |
| 3 | 1827 | Chu Ma Vương (1284) | 1285, 1286, 1287, 1288 | Client tầng 3: "đích thân xung trận" |
| 4 (?) | 1828 | Ma Hồn (1269) | Phong, Hỏa, Thủy, Địa (1292–1295) | Suy ra: còn lại Ma Hồn và Avatar; thành tựu xếp Ma Hồn trước |
| 5 (?) | 1826 | Avatar (1307) | 1308, 1309, 1310, 1311 | Suy ra, như trên |
| 6 | 1830 | Hydra (1300) | Phân Thân Hydra (1301 ×2) | Client tầng 6 |
| 7 | 1825 | Atula Vương (1306) | Thống Lĩnh Ma Điện (1289, 1290) | Client tầng 7. Quái phụ tự chọn |
| 8 | 1829 | **Mehdi và Mehdi Em** (1304, 1303), hai boss | Không | Client tầng 8: "2 anh em" |
| 9 | 1831 | Solomon (1312) | 72 Trụ Ma Thần (1313, 1316, 1317, 1318) | Client tầng 9 |

PLAN ghi thiếu NPC thứ 9 vì chỉ đếm 1824–1831; mã còn thiếu là **1823**.

### K1b. Năm ải Thí Luyện

| Ải | Boss | Quái phụ |
|---|---|---|
| 1 Dũng Khí | Thanatos (1814) | Bi Ai, Thù Hận, Tuyệt Vọng, Phẫn Nộ (1816–1819) |
| 2 Tín Niệm | Deeven (1846) | Bạo Phong Chi Yên, Chi Nộ, Sứ Giả, Chiến Sĩ (1837, 1843, 1847, 1840) |
| 3 Luân Hồi | Thánh Kiếm Orlando (1803) và Haka Leeds (1802), hai boss | 1794, 1795, 1796, 1797 |
| 4 Vận Mệnh | Pollux (1822) và Catos (1821), hai boss | 1827, 1828 |
| 5 Mê Đồ | Tà Thần Khakass (1833) | 1834, 1835, 1836 |

VPT yêu cầu hạ Pollux và Catos cách nhau không quá 1 phút. Bản này chỉ cần thắng trận.

### K2. Chỉ số boss

**Vấn đề:** đo bằng `CalculateCreatureStats` ở cấp 150, máu boss theo DB là:

| Hệ | Máu theo DB |
|---|---|
| Kiếp Nạn | Tầng 1: 2,59 triệu. Tầng 3 và 4: 0,51 triệu. **Tầng 6: 25 nghìn.** Tầng 9: 2,96 triệu |
| Thí Luyện | Ải 1: 1,04 triệu. Ải 2: 2,22 triệu. **Ải 3, 4, 5: 43 nghìn** |
| Hành Lang | Phần lớn tầng: 2,35 triệu. **Tầng 2: 79 nghìn.** Tầng 4: 0,51 triệu |

**Cách làm:** boss giữ tên, hình, hệ và lớp nhân vật của nó; máu, công, thủ, tốc độ lấy từ một quái mẫu cùng cấp. Máu và hai loại công nhân thêm hệ số theo tầng. Thủ và tốc độ không nhân.

| Hệ | Quái mẫu | Hệ số theo tầng (%) | Máu boss chính ở cấp 150 |
|---|---|---|---|
| Kiếp Nạn | Avatar (1307) | 50, 60, 75, 90, 100, 120, 150, 180, 220 | 0,62 → 2,72 triệu |
| Thí Luyện | Avatar (1307) | 60, 75, 90, 110, 140 | 0,74 → 1,73 triệu |
| Hành Lang | Kiếm Thánh (2192) | 30, 40, 50, 60, 70, 80, 90, 100 | 0,70 → 2,35 triệu |

- Quái phụ: 30% máu và 50% công của boss cùng tầng. Tầng có hai boss: mỗi con 70% hệ số của tầng.
- Cấp boss = người cấp cao nhất trong trận (Kiếp Nạn, Thí Luyện tối thiểu 130). Quái phụ thấp hơn 2 cấp.
- **Rủi ro:** chưa đo được sức đánh của người chơi thật, mà trận dài tối đa 30 vòng rồi tính thua. Hệ số nằm ở một bảng hằng số để chỉnh sau khi bạn chơi thử.

### K5. Quà trong túi Thí Luyện

Cả 10 túi đang dùng danh sách mặc định 30 món. Đổi lại: mỗi túi cho đủ cả ba món:

| Ải | Lần đầu (4725–4729): Tinh Hồn Linh Giáp / Đá Tẩy Luyện / Pha Lê Thần Giới | Tuần (4730–4734): cùng ba món |
|---|---|---|
| 1 | 4 / 30 / 10 | 1 / 10 / 3 |
| 2 | 6 / 40 / 15 | 2 / 15 / 5 |
| 3 | 8 / 50 / 20 | 3 / 20 / 8 |
| 4 | 10 / 60 / 25 | 4 / 25 / 10 |
| 5 | 12 / 80 / 30 | 5 / 30 / 15 |

Mã: 2335 / 3740 / 4758. Các món khác trong bảng quà của client (Anh Linh, Ấn Thạch, huy chương) giữ nguyên.

### K6. Luật Thí Luyện

**Map đang ghép sai.** Client mô tả ải 1 là Thanatos, VPT ghi Thanatos ở *Không Gian Dũng Khí*, nhưng server đưa ải 1 vào *Luân Hồi*. Client chỉ dùng `TRIALS_PASS_MAP` để biết map có thuộc Thí Luyện không, nên đổi ở server là đủ.

| Ải | Map hiện tại | Map đúng | NPC bắt đầu trận | Thời gian | Mạng |
|---|---|---|---|---|---|
| 1 Dũng Khí | 558 | **561** | 2098 | 15 phút | 3 |
| 2 Tín Niệm | 559 | 559 | 2100 | 15 phút | 3 |
| 3 Luân Hồi | 560 | **558** | 2102 | 20 phút | 3 |
| 4 Vận Mệnh | 562 | **560** | 2099 | 20 phút | 3 |
| 5 Mê Đồ | 561 | **576** (tầng 15, nơi có Huấn Luyện Viên) | 2101 | 25 phút | 3 |

- Bỏ qua mê cung 14 tầng 562–575 của ải 5; vào thẳng tầng cuối.
- Mỗi trận thua mất 1 mạng. Hết mạng hoặc hết giờ thì bị đưa về Đông Huyền Thành. Lượt đã vào không hoàn lại.
- Sao: không thua trận nào 3 sao, thua 1 trận 2 sao, thua 2 trận 1 sao. Giữ kết quả tốt nhất.

## 1. Quy định

- Mỗi phần A–E một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không worktree.
- Không sửa `.as`, bundle H5, `quietMethods`. Không chạy `make game reset`. Không in mật khẩu DB. Không đụng dữ liệu nhân vật thật.
- File `.go` không có chú thích trong thân; file mới dưới 400 dòng. `npc_script.go`, `npc_click.go`, `battle.go` đã quá dài: chỉ thêm lời gọi, đưa logic sang file mới.
- Test: `GOARCH=amd64`. Các test đánh dấu 🔴 phải đỏ trên nền cũ rồi mới xanh.

## 2. Kết luận khảo sát

| # | Lỗi | Bằng chứng |
|---|---|---|
| **T1** | Thí Luyện ghi đã qua, 3 sao ngay lúc vào | `app/instance/trials_nine.go` `TrialsStart` |
| **T2** | Chưa qua ải nào vẫn nhận được quà tuần ải 1 | `TrialsAwardTake`: `topFloor := 1` |
| **T3** | Lượt đặt lại theo tuần; không kiểm cấp 130 | `applyTrialsWeeklyReset`; client `TRIALS_MAIN_PANEL[20]` ghi mỗi ngày |
| **N1** | Kiếp Nạn bấm là thắng | `AttachNineFloorBoss` |
| **N2** | Trực tiếp nhận được khi chưa qua tầng nào; 3 lượt thay vì 1; trả ngân phiếu | `GetNineBossAward`; client `NINE_BOSS[32]`, `[33]` |
| **H1** | Hành Lang không lưu gì; chữ "Tầng 11", "Tầng 12" ghi cứng; quà ngày luôn báo đã nhận | `h/npc/npc_script.go`, `npc_click.go` |
| **H2** | Đi thẳng tới tầng 8 không cần thắng | `hlvt_next_floor_*`, `hlvt_explore_more_*` |
| **H3** | Hành Lang chỉ đánh một mình, dù menu ghi luật nhóm | `startNPCBattle` luôn dùng một nhân vật |
| **S1** | **Đọc DB lỗi thì mất tiến độ:** `loadFeatureMap` trả map rỗng khi lỗi, lần lưu sau ghi đè lên dữ liệu thật; `saveFeatureMap` bỏ qua lỗi | `app/instance/service.go` |
| **S2** | Đọc rồi ghi không có khoá: hai lần bấm cùng lúc nhận quà hai lần | Như trên |
| **S3** | `grantPairs` bỏ qua lỗi túi đầy: đánh dấu đã nhận nhưng mất quà | Như trên |
| **S4** | Mốc thắng của phó bản chỉ ghi khi client gửi `battlePlayEnd`; rớt mạng sau khi thắng là mất | `h/combat/battle.go`, `instance_victory.go` |

## A. Khung chung

Gói mới `app/stagerun`, để `FIX_80`–`FIX_83` dùng lại. Gói không biết RTMP và không biết luật riêng của từng hệ.

**A1. Nhận diện trận.** Thêm vào `combat.BossContext` hai trường `StageKey` (`corridor`, `nine_floor`, `trials`) và `StageFloor`. `Source = "stage"`, `BossNID` là NPC của tầng. Gán **trước** khi gửi `onBattleStart`. Chỉ trận có `Source = "stage"` do server tạo mới được ghi tiến độ; trận mở bằng cách gửi thẳng mã NPC thì không.

**A2. Ghi kết quả ở server.** `combat.Service.EndBattle` gọi `StageRecorder.OnStageBattleEnd` với mã trận, hệ, tầng, danh sách nhân vật phe người chơi, thắng hay thua, giờ kết thúc.
- Mỗi mã trận chỉ ghi **một lần**, kể cả khi `EndBattle` bị gọi lại.
- Thắng: ghi cho mọi nhân vật có trong trận, kể cả người đã gục hoặc rớt mạng. Bỏ chạy, hết 30 vòng, cả đội rớt mạng: tính thua.
- `EndBattle` chạy khi đang giữ khoá vòng đấu. Trong hook **chỉ ghi tiến độ và danh sách quà chờ**, không phát vật phẩm, không dịch chuyển, không gọi `LockCharacter` của item service, để tránh khoá chéo.

**A3. Trả quà chờ.** Quà lần đầu nằm trong trạng thái của nhân vật cho tới khi vào được túi. Thử trả ở `battlePlayEnd`, lúc đăng nhập, và khi mở bảng hoặc bấm NPC của hệ đó. Túi đầy: giữ nguyên, báo "Túi đồ đã đầy, quà vượt tầng được giữ lại". Dùng `item.Ledger`: trả đủ cả gói hoặc không trả gì; lưu trạng thái lỗi thì hoàn tác.

**A4. Lưu trữ.** Dùng `player.character_stat_features` có sẵn qua `statfeature.Repository`. Thêm khoá `FeatureCorridor = "corridor"`; hai hệ kia giữ `trials`, `nine_floor`.
- Sửa S1–S3 cho cả ba hệ: lỗi đọc thì dừng và báo lỗi, **không ghi**; lỗi lưu phải trả về; mỗi nhân vật một khoá bao trọn đọc, sửa, ghi. Không giữ khoá này khi chờ khoá của trận đấu.
- Các hệ khác đang dùng `loadFeatureMap` (Dota, Ảo Ma Tháp, DXD) không đổi hành vi.

**A5. Nhóm.** Dùng lại `eligibleBattleRoster` và `notifyBattleStarted` của combat qua một interface nhỏ, không chép code.
- Người trong nhóm mà không phải trưởng nhóm và không AFK: báo "Chỉ trưởng nhóm mới có thể khiêu chiến". Đi một mình được phép (D4), để hằng số `StageMinPlayers = 1`.
- Có thành viên cùng map chưa đủ điều kiện (cấp, tầng, lượt): từ chối cả trận và nêu tên người đó.

**A6. Đội hình.** Một file bảng hằng số chứa K1a, K1b, K2. Hành Lang lấy đội hình từ `data_tbl_npc_creature` (2301–2308), chỉ thay cấp và chỉ số; `boss_flag = 1` là boss chính. Đặt `BossFlag > 0` cho mọi quái để `NormalizeEncounterTemplateForPlayer` không hạ cấp. Mã quái thiếu trong dữ liệu: không mở trận, ghi log lỗi, không thay bằng quái khác.

**Test A**
- 🔴 Thắng nhưng client không gửi `battlePlayEnd`: tiến độ vẫn có.
- 🔴 Repository trả lỗi khi đọc: dữ liệu cũ không bị ghi đè.
- 🔴 20 lần nhận quà song song: đúng 1 lần thành công (chạy với `-race`).
- Thua, bỏ chạy, hết 30 vòng: không đổi tiến độ. Gọi `EndBattle` hai lần: ghi một lần.
- Túi đầy: quà giữ lại, dọn túi rồi nhận đúng một lần.
- Tạo service mới trên cùng repository (giả lập khởi động lại): tiến độ và quà chờ còn nguyên.
- Đủ 9 + 5 + 8 đội hình đều dựng được từ dữ liệu DB, không thiếu mã quái; máu và công của từng con khớp hệ số ở K2, kể cả tầng có hai boss.

## B. Hành Lang Vô Tận

Đưa toàn bộ `hlvt_*` sang file mới `h/npc/corridor.go`. Trạng thái: `top` (0–8), `day` (ngày đã nhận túi), quà chờ.

**Tiến độ nhóm** = tầng thấp nhất trong các thành viên đang online, không AFK. **Tầng vào được** = tiến độ nhóm + 1, tối đa 8.

| Nút | Hành vi mới |
|---|---|
| `hlvt_start` | Vào map 79 |
| `hlvt_prev_progress` | Vào thẳng tầng vào được. Nhãn: "Đến: Tiến độ trước (Tầng N)" với N thật |
| `hlvt_max_possible` | "Tiến độ nhóm khiêu chiến: Tầng N" (tầng vào được) |
| `hlvt_max_cleared` | "Tiến độ khiêu chiến: Tầng N"; chưa qua tầng nào thì ghi "Chưa vượt tầng nào" |
| `hlvt_daily_reward` | Trả quà chờ, rồi trả túi ngày theo K4. Chưa qua tầng nào hoặc đã nhận: báo rõ |
| `hlvt_next_floor_*`, `hlvt_explore_more_*` | Tầng của cổng lấy theo **map đang đứng**, không theo số client gửi. Chỉ sang tầng kế khi tầng vào được ≥ tầng đó. Tầng 8: báo "Hiện chỉ mở 8 tầng", không đưa về tầng 1 |
| `hlvt_boss_current_*` | Tên boss, tầng và cấp của trận sắp đánh |
| `hlvt_kick_out_*`, `hlvt_continue_*` | Vào trận. NPC phải thuộc map đang đứng, và tầng ≤ tầng vào được |

- Nhãn cổng đang ghi tầng 2 đến 8 rồi nhảy sang "tầng 10" ở NPC 2300: sửa theo map.
- Luật được kiểm lại **lúc vào trận**, nên vào map bằng phù hoặc đi theo nhóm không lách được.
- Đánh lại tầng đã qua: được, không có quà lần đầu. Không giới hạn số trận.
- Thắng tầng n: `top = max(top, n)`. Lần đầu: xếp túi `4925 + n` vào quà chờ.
- Bỏ `corridorFallbackCreatures` và mọi giá trị mặc định 2301, 2293. Bỏ các case `hlvt_*` không có mã NPC nếu không menu nào còn gọi.

**Test B**
- 🔴 Người mới bấm cổng sang tầng 2 bị từ chối; thắng tầng 1 thì qua được.
- 🔴 Chữ tiến độ đúng với người đã qua 0, 3 và 8 tầng.
- Nhóm có người qua 5 và người qua 2 tầng: vào được tầng 3; trận tầng 4 bị từ chối.
- Nhóm cấp 90 và 140: boss cấp 140.
- Túi lần đầu nhận một lần; túi ngày nhận một lần, sang 00:00 giờ Việt Nam nhận lại được.
- Gửi `hlvt_kick_out_2308` khi đang đứng ở map 79: không vào trận.

## C. Kiếp Nạn Vô Ưu

Trạng thái: `f` (tầng cao nhất), `day`, `claimed`, `digits` (các tầng thắng trong ngày), `v`, quà chờ. Payload giữ `{f, df:{1,2,3}}`, trong đó `df[3] = 1`.

**C1. `attachThisFloorBoss(n)`:** kiểm cấp 130, `n ≤ f + 1` cho từng người trong trận, không đang trong trận khác, không đứng trong map phó bản hoặc PvP. Đạt thì vào trận ngay tại chỗ. Chỉ ghi `f` và `digits` khi thắng. Nhiệm vụ năng nổ `"38"` cũng chuyển sang lúc thắng.

**C2. Nhận thường** (`awardType = 2`): bỏ qua số tầng client gửi, vì cả Flash và H5 luôn gửi 9. Lấy tầng cao nhất trong `digits`. H5 bật nút này cả khi hôm nay chưa đánh, nên server phải báo "Hôm nay bạn chưa vượt tầng nào".

**C3. Trực tiếp nhận** (`floorID = 10, awardType = 1`): cần `f ≥ 1`, trừ 20 vàng, quà theo `f`. **Dùng chung một lượt mỗi ngày** với C2.
Thứ tự cho cả C2 và C3: kiểm điều kiện, kiểm chỗ trống, trừ vàng, trả quà, đánh dấu. Bước nào lỗi thì hoàn lại vàng và vật phẩm. VPT ghi túi đầy sẽ mất vàng; bản này từ chối và không trừ.

**C4.** Quà theo K3. Bỏ hoàn toàn 25.000 và 15.000 × tầng ngân phiếu. Mở `NineFloorOpen`.

**Test C**
- 🔴 Bấm khiêu chiến rồi thua: `f` không đổi, không nhận được quà.
- 🔴 `f = 0`: trực tiếp nhận bị từ chối, vàng không đổi.
- 🔴 Đã nhận thường thì trực tiếp nhận bị từ chối, và ngược lại.
- `f = 9`, hôm nay chỉ thắng tầng 2: nhận thường 2 Linh Vũ; trực tiếp nhận 9 Linh Vũ và 3 Lông Vũ.
- Túi đầy hoặc thiếu vàng: không mất gì, vẫn còn lượt.
- Cấp 129 bị từ chối. Tầng 5 khi `f = 3` bị từ chối.

## D. Thí Luyện

Trạng thái giữ khoá cũ (`kt`, `a`, `at`, `sc`, `n`, `nf`, `ut`, `endAt`, `life`), thêm `day` cho lượt trong ngày, `run` (ải đang đi), `v`. Khoá `ut` và dạng `tháng|ngày|1` giữ nguyên vì client so chuỗi này.

**D1. Vào ải.** Kiểm từng thành viên: cấp 130, còn lượt, ải trước đã qua. Mỗi người trừ 1 lượt của mình. Đặt `run`, `endAt`, `life`, rồi đưa cả nhóm vào map ở điểm an toàn, thay cho tọa độ cố định 500,500. **Không** ghi `kt`, `sc`. Nhóm có người không đủ điều kiện thì không ai mất lượt. Lượt về 0 lúc 00:00 giờ Việt Nam.

**D2. Vào trận.** Bấm Huấn Luyện Viên: menu có tên boss, "Khiêu chiến" và "Rời khỏi". Chỉ vào trận khi `run` đúng ải của map này, còn giờ và còn mạng.

**D3. Kết quả.**
- Thắng trước `endAt`: ghi `kt[ải]` = mã tuần, `sc[ải]` = 70 / 60 / 40 cho 3 / 2 / 1 sao (thang của `setStarLev`: trên 65, trên 50, trên 1), xoá `run`. Sau `battlePlayEnd`: gửi `onUpdateTrialsCharData`, tắt đồng hồ, đưa ra ngoài.
- Thắng sau `endAt`: không tính.
- Thua: mỗi người trong trận mất 1 mạng, gửi lại đồng hồ và mạng. Hết mạng: xoá `run`, đưa ra ngoài.

**D4. Đồng hồ thật.** `endAt` lưu DB và chạy cả khi offline. Bộ hẹn giờ 30 giây (`events/lifecycle_scheduler.go`) đưa người hết giờ ra ngoài; đang trong trận thì chờ trận xong. Đăng nhập ở map Thí Luyện: còn `run` hợp lệ thì gửi lại đồng hồ, không thì đưa về map 9. `trialsTimerAward` trả số thật; không có `run` thì trả `num: 0`.

**D5. Quà.** Tuần: ải cao nhất **qua trong tuần này**, đúng điều kiện bật nút của client; chưa qua thì từ chối. Lần đầu: giữ bảng quà của client. Cả hai trả đủ gói hoặc không trả. `trialsAwardTakeByGold` chưa có handler: đăng ký và trả "Tính năng này chưa mở.", không trừ vàng.

**D6. Mở `TrialsOpen`.** `DotaOpen` và `HMTResetOpen` giữ `false`.

**D7. Xoá mốc cũ (D9), cho cả Thí Luyện và Kiếp Nạn.** Trạng thái không có `v = 2` thì khi đọc lần đầu: xoá `kt`, `sc`, `nf`, `endAt`, `life`, `n` hoặc `f`, `digits`, `claimed`, rồi đặt `v = 2`. **Giữ** `a` và `at`, để quà lần đầu và quà tuần đã nhận không nhận lại được. Không sửa bằng SQL. DB cục bộ hiện không có dòng nào của hai hệ này.

**Test D**
- 🔴 Vào ải rồi thoát: `kt` rỗng, không nhận được quà lần đầu, mất 1 lượt.
- 🔴 Chưa qua ải nào: quà tuần bị từ chối.
- 🔴 Dùng 5 lượt hôm nay, hôm sau còn 5. Sang ngày mới trong cùng tuần vẫn giữ `kt`.
- Thua 3 trận bị đưa ra ngoài. Thua 1 rồi thắng được 2 sao. Hết giờ giữa trận: thắng không tính.
- Khởi động lại server giữa ải: vào lại còn đúng giờ và mạng.
- Trạng thái cũ không có `v`: mốc bị xoá, `a` còn nguyên; đọc lần hai không xoá tiếp.
- Nhóm có người hết lượt: từ chối, không ai mất lượt.

## E. Dữ liệu quà, test cũ, tài liệu

**E1. Seed `supabase/seeds/zzz_fix79_stage_rewards.sql`**, thêm dòng `apply` vào cuối `auto_apply_seeds.txt`. Chạy lại nhiều lần cho cùng kết quả. Mỗi túi xoá dòng cũ và dùng lại ID trong dải của nó; 4591, 4673, 4674 chưa có dòng nào nên cần ID mới, phải kiểm là chưa dùng. Mọi dòng `guaranteed`.

Túi lần đầu Hành Lang, theo bảng VPT:

| Túi | 3012 Sách KN | 2335 Linh Giáp | 4758 Pha Lê | 3740 Tẩy Luyện | 3911 Bùa Cầu Nguyện | Thêm |
|---|---|---|---|---|---|---|
| 4926 | 1 | 6 | 50 | 50 | 3 | |
| 4927 | 1 | 6 | 50 | 75 | 3 | 3017 ×1 |
| 4928 | 1 | 6 | 50 | 80 | 3 | 3017 ×1 |
| 4929 | 2 | 12 | 50 | 85 | 3 | 4979 ×50 |
| 4930 | 2 | 12 | 60 | 90 | 5 | 4979 ×50 |
| 4931 | 2 | 12 | 60 | 95 | 5 | 3837 ×1, 4979 ×50 |
| 4932 | 3 | 16 | 60 | 100 | 5 | 3837 ×1, 4979 ×50 |
| 4933 | 3 | 16 | 60 | 100 | 5 | 3837 ×1, 4979 ×50 |

- 3012 không xếp chồng: túi 4932 cần 3 ô riêng. Kiểm chỗ trống phải tính đúng.
- 4934, 4935 (K4): type `35`, award `214`. 4591, 4592: award `238`. 4673, 4674: award `239`. 4725–4734: bảng K5.
- Không sửa 4936–4938, 5276–5278, 5999, 6001, 6282, 4837: không hệ nào trong cụm này phát chúng.
- Sau khi mở 4934 và 4591, số điểm trên client phải đổi ngay, không cần đăng nhập lại. Kiểm Shop Dũng Khí (NPC 2318) trừ đúng điểm.

**E2. Kiểm hình ảnh.** Bản cài cục bộ không chứa ảnh map và quái, nên khi khảo sát chưa kiểm được. Trước khi làm D, xác nhận H5 và Flash tải được map 558, 559, 560, 561, 576 và hình của mọi quái ở K1a, K1b. Thiếu cái nào thì ghi vào báo cáo và dừng ở phần đó để hỏi, không tự thay.

**E3. Test cũ phải sửa, không xoá:** `feature_gate_fix66_test.go` (chỉ còn Dota và Ảo Ma Tháp bị khoá), `fix26_test.go` (lượt theo ngày), `service_test.go`, `dxd_ninefloor_fix27_test.go`.

**E4. Tài liệu:** tạo `docs/memory/stage-runs.md` và thêm link trong `PROJECT_KNOWLEDGE_BASE.md`; sửa mục khoá `FIX_66` trong `docs/memory/instance-runs.md`; sửa dòng Hành Lang, Thí Luyện, Cửu Tầng trong `SYSTEMS_DUNGEONS_BOSSES_REFERENCE.md`; thêm mục vào `docs/CHANGELOG_FIXES.md`.

## 3. Không làm trong cụm này

- Trao thành tựu 6166–6174, 6203–6212, 6277–6284. Hệ thành tựu chưa có cách hoàn thành theo tầng, và quà trong DB (30.000 bạc) khác với mô tả (Tinh Hồn Chi Thực, Huy Chương). Cần chốt riêng.
- Mê cung 14 tầng của ải 5, luật 1 phút của Pollux và Catos, Dota, Ảo Ma Tháp.
- Chuyển `instancerun`, Thành Phố Chìm Đắm và Tinh Cung sang khung mới: thuộc `FIX_80`, `FIX_82`.

## 4. Kiểm trước khi nộp

```
gofmt -l <file đã sửa>
GOARCH=amd64 go vet ./...
GOARCH=amd64 go test -p 4 -count=1 ./...
GOARCH=amd64 go test -race -count=1 ./internal/application/stagerun ./internal/application/instance ./internal/application/combat ./internal/presentation/rtmp/handlers/npc
GOARCH=amd64 go build -o bin/gameserver ./cmd/gameserver
```

Chạy seed hai lần trên DB compose và so kết quả. Báo cáo ghi output thật, danh sách test đỏ trên nền cũ, và mọi chỗ làm khác TASK. Xong thì **dừng chờ Claude review**.

## 5. Người dùng chơi thử

1. **Hành Lang:** nhân vật mới bấm sang tầng 2 bị chặn. Thắng tầng 1, nhận túi, mở ra đúng 5 món. Thoát game vào lại, NPC ghi đúng tầng.
2. **Kiếp Nạn:** cố ý thua tầng 1, tầng 2 vẫn khoá. Thắng thì có 2 Linh Vũ. Nhận thưởng ngày một lần, lần hai bị từ chối.
3. **Thí Luyện:** vào ải 1 thấy map Dũng Khí và Thanatos. Đồng hồ chạy, thua thì HP X3 còn X2. Thắng được đưa ra ngoài, ải 2 sáng.
4. **Độ khó:** ghi lại số vòng và máu còn lại ở tầng 1, 5, 9 của Kiếp Nạn để chỉnh hệ số K2.
