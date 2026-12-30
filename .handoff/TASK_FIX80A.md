# TASK `FIX_80A`: khung phiên phó bản và Kho Báu Đại Mạc

**Trạng thái:** **ĐÃ DUYỆT** (27/12/2026). Người dùng đã duyệt M1–M8, M35 và giữ nguyên Q1–Q9. Gemini làm trọn bộ A–E.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `007c1a34` (cuối `FIX_84_R1`, đã PASS).
**Báo cáo:** `.handoff/RESULT_FIX80A.md`. **Thiết kế gốc:** mục 2.2 và 3.1 của `PLAN_DUNGEONS_FIX80_TO_84.md`; chỗ nào khác nhau thì theo file này.
**Có đổi DB:** 1 migration (2 bảng và function), 1 seed (11 dòng cấp quái).

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`, `infra/` = `internal/infrastructure/`.
"Phiên" = một lần vào phó bản của một nhóm. "Mã phiên 0" = đang ở ngoài phó bản.

## 0. Các điểm đã chốt

### Người dùng đã duyệt

| # | Chốt |
|---|---|
| **M1** | Lưu phiên bằng 2 bảng mới |
| **M2** | Kho Báu: **180 phút** |
| **M3** | Trưởng nhóm rời thì quyền mở cổng sang người còn lại vào sớm nhất |
| **M4** | Số người tối thiểu là hằng số, hiện = 1 |
| **M5, M6** | Hạ boss cuối nhận EXP và bạc khoá bằng tổng 10 vòng Trị An cùng cấp, hệ số ×1 |
| **M7** | Pharaoh (NPC 689): 5122 ×1 tỉ lệ 50%, và 4673 ×1. Mỗi người một phần mỗi phiên |
| **M8** | Bồi Táng Phẩm về cấp 60 |

### M35, chỉ số quái Kho Báu (người dùng duyệt 27/12/2026)

Chỉ số tính từ dòng quái thật trong DB thì **không nhóm nào thắng được**. Pharaoh cấp 60 có 422.994 máu, 15.593 công. Người chơi cấp 60 không đồ có khoảng 5.184 máu, 1.231 công. Trận còn bị giới hạn 30 hiệp, hết hiệp tính thua (`MaxRounds`, `internal/domain/combat/battle.go:65`).

Mức đã duyệt, tính theo phần trăm số thật:

| Vai trong trận | Máu | Công và công phép | Thủ và thủ phép |
|---|---|---|---|
| Boss chính (quái 321, 323–327 ở trận của mình) | 4% | 8% | 10% |
| Quái nhỏ đi kèm (316–320) | 12% | 15% | 20% |
| 7 tướng đi kèm Pharaoh | 1% | 4% | 8% |
| Bồi Táng Phẩm (204) | 2% | 4% | 5% |

Ước tính theo công thức sát thương, chỉ đánh thường, không pet, điểm chia đều Sức Mạnh và Thể Lực. "×2" là giả định trang bị nhân đôi máu, công và thủ:

| Trận | 5 người cấp 60, không đồ | 3 người cấp 80, không đồ | 1 người cấp 80, không đồ | 1 người cấp 80, ×2 |
|---|---|---|---|---|
| 684 | Thắng, 9 hiệp | Thắng, 12 | Thua | Thắng, 16 |
| 685 | Thắng, 11 | Thắng, 14 | Thua | Thắng, 18 |
| 686 | Thắng, 14 | Thắng, 16 | Thua | Thắng, 26 |
| 687 | Thắng, 13 | Thắng, 14 | Thua | Thắng, 18 |
| 688 | Thắng, 10 | Thắng, 13 | Thua | Thắng, 17 |
| 689 (Pharaoh) | Thắng, 21 | Thắng, 23 | Thua | Thắng, 23 |
| Bồi Táng Phẩm | Thắng, 7 | Thắng, 8 | Thắng, 23 | Thắng, 9 |

Phần trăm là số tự đặt, chưa đo bằng trận thật. Tách thành hằng số có tên để chỉnh sau khi chơi thử.

### Architect chốt thêm sau khi khảo sát code

Người dùng đã đồng ý giữ nguyên cả 9 điểm (27/12/2026). Gemini **không** tự đổi; thấy vướng thì dừng và ghi vào báo cáo.

| # | Chốt | Lý do |
|---|---|---|
| **Q1** | Cổng mở khi trưởng nhóm **trả nhiệm vụ trong phiên này**. Nếu trưởng nhóm đã trả **hôm nay ở phiên trước**, phải hạ lại boss của cổng đó trong phiên này (mục C2). Đã mở thì mở tới hết phiên | 8 nhiệm vụ này chỉ làm một lần mỗi ngày. Không có luật này thì vào lần hai trong ngày sẽ kẹt ở tầng 1, hoặc đi thẳng tới Pharaoh |
| **Q2** | Boss đánh **cả nhóm cùng trận**, trưởng nhóm bấm | Hiện `startNPCBattle` chỉ đưa một mình người bấm vào trận |
| **Q3** | Boss đã hạ trong phiên thì không đánh lại, **trừ khi** có người trong nhóm đang làm nhiệm vụ cần nó mà chưa đủ | Chặn cày lại, mà quên nhận nhiệm vụ trước khi đánh cũng không kẹt |
| **Q4** | Rời nhóm, bị mời ra hoặc nhóm giải tán khi đang trong phiên thì **ra khỏi phiên**. Riêng khi nhóm tan vì chỉ còn một người: người còn lại được ở lại | Người còn lại vẫn phải chơi tiếp được theo M3 |
| **Q5** | Thành viên đang AFK không bị kiểm, không vào cùng và không vào sau | AFK trong game này là tạm tách khỏi nhóm |
| **Q6** | Cả 5 rương tầng 4 (195, 196, 197, 201, 202) hoạt động như nhau. Mỗi người nhận **một** 295 mỗi phiên | 5 rương cùng dữ liệu. Plan chỉ nêu 195; để 4 rương kia thì vẫn ra Dược Thủy Tân Thủ |
| **Q7** | Thêm lựa chọn "Rời phó bản" ở NPC 190 (tầng 1) và 194 (tầng 5), về map 14 | Phó bản không có cổng ra |
| **Q8** | Bấm Bồi Táng Phẩm thì vào trận. Mỗi con một lần mỗi phiên, thưởng như quái thường | Hiện bấm **không có gì xảy ra**: NPC loại 1 nên không vào nhánh đánh boss. Plan ghi "gọi quái 204" là theo dữ liệu |
| **Q9** | Trả 8 nhiệm vụ này phải ở trong phiên và **cùng map** với NPC nhận trả | Hiện client gọi `finishQuest` ở đâu cũng được, nên có thể mở cổng từ xa |

## 1. Quy định

- Mỗi phần A–E một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không dùng worktree.
- **Không sửa** `.as`, bundle H5, `quietMethods`. Không `make game reset`. Không in mật khẩu DB. Không đụng dữ liệu nhân vật thật.
- Không comment trong thân hàm Go. File mới dưới 400 dòng. `h/npc/npc_click.go`, `h/npc/npc_script.go`, `h/npc/gathering.go`, `h/scene/movement.go`, `infra/rtmp/server.go` đã dài: chỉ thêm lời gọi, logic đặt ở file mới.
- Test 🔴 phải **đỏ trên nền cũ** trước khi sửa. Test nào chỉ đỏ vì chưa có hàm mới thì ghi rõ.
- Lỗi đọc hoặc ghi phiên thì **từ chối thao tác**, không coi như chưa có phiên.
- Migration tạo bằng `supabase db diff`, không viết tay. Truy vấn dài đi qua function, `security invoker`, `set search_path to ''`. Bảng mới bật RLS như `character_item_daily_use`.
- Không giữ khoá phiên khi dịch chuyển, gửi callback, hoặc gọi hàm có khoá túi đồ. `LockCharacter` không khoá lồng được.
- Phó bản khác (582–588, 2003–2004, các map còn lại) **giữ nguyên hành vi**. Chúng chuyển sang khung mới ở `FIX_80B`.

## 2. Kết quả khảo sát

Đọc code và DB ở chế độ chỉ đọc, chưa chơi thử.

| # | Hiện trạng | Bằng chứng |
|---|---|---|
| 1 | Phòng chỉ chia theo kênh và map. Hai nhóm vào cùng lúc thấy nhau | `infra/rtmp/scene_manager.go` |
| 2 | Lời gọi `excludeConnID = 0` có thể chạy trong phó bản: ngắt kết nối, chat gần, vật phẩm trêu chọc, thời trang thú cưỡi, pet, danh hiệu | `infra/rtmp/server.go:285`; `h/chat/say.go:321,331`; `h/item/friend_items.go:247`; `h/mount/dress.go:182`; `h/pet/helpers.go:206`; `h/title/activation.go:132` |
| 3 | `GetSceneCharacterIDs` không biết ai đang hỏi | `h/scene/login.go:309`; `internal/presentation/rtmp/utils/scene_population.go:25` |
| 4 | `ToMovable` nhận **mã map bất kỳ** từ client và dịch chuyển tới đó | `h/scene/movement.go:185` |
| 5 | Hồi nhóm sau AFK, và theo dấu người khác, đưa thẳng tới map của người kia | `h/group/afk_return.go:112`; `h/item/friend_items.go`, `trackToTarget` |
| 6 | `FollowLeaderToMap` kéo mọi thành viên online, từ mọi map và mọi kênh | `internal/presentation/rtmp/utils/group_transport.go:31` |
| 7 | Vào phó bản chỉ trừ vé và kiểm cấp của người bấm, rồi kéo cả nhóm | `h/npc/instance_doors.go`, `enterClassicInstance` |
| 8 | Bấm boss không kiểm người chơi có ở map của NPC đó không | `h/npc/classic_instances.go`, `tryHandleMapBossNPCClick` |
| 9 | Cổng thật (1418–1422, 1424–1426) đã đi đúng map. Cổng giả 1423, 1779 đã về 500. Chỉ 16 cổng nguyên tố đi sai: đều về một điểm ở 502 | DB; `app/scene/teleport_fallback.go` |
| 10 | Kênh có sẵn trên kết nối trước khi chọn nhân vật | `infra/rtmp/connection_handler.go:162` |
| 11 | Khi về màn chọn nhân vật, server gọi `SetSceneInfo(0, 0)` | `h/auth/characters.go:142` |
| 12 | Hồi sinh không đưa ai ra khỏi map: hoặc tại chỗ, hoặc về điểm an toàn của map đang đứng | `h/combat/relive.go` |
| 13 | Phù Văn Chú 294 đã có nguồn rơi: quái 318, tỉ lệ gốc 30%, khi đang làm 1458 | DB |

**Chuỗi nhiệm vụ** (cấp 60–160, loại 6: mỗi ngày một lần). Vé 293 lấy từ nhiệm vụ ngày 1464 ở NPC 200.

| Nhiệm vụ | Nhận → trả | Tầng trả | Việc |
|---|---|---|---|
| 1457 | 190 → 190 | 1 | Hạ 324 (NPC 684) và 323 (NPC 685) |
| 1458 | 191 → 191 | 2 | 6 Phù Văn Chú 294 |
| 1459 | 191 → 191 | 2 | Hạ 326 (NPC 686) |
| 1460 | 191 → 192 | 3 | Lên gặp NPC 192 |
| 1461 | 192 → 192 | 3 | Hạ 325 (NPC 687) |
| 5418 | 192 → 1706 | 3 | Hạ 327 (NPC 688) |
| 1462 | 193 → 193 | 4 | 1 Mảnh Vỡ Chìa Khóa 295; nhận Chìa Khóa Đá 300 |
| 1463 | 194 → 194 | 5 | Hạ 321 (NPC 689) |

## A. Bảng phiên và tách cảnh

**A1. Migration.** Tên bảng theo plan.

| Bảng | Cột |
|---|---|
| `player.instance_runs` | `id` bigint tự tăng, `dungeon` text, `leader_id`, `channel_id`, `difficulty` (mặc định 1), `started_at`, `end_at`, `status` (`active`, `ended`), `progress` jsonb |
| `player.instance_run_members` | `run_id`, `character_id`, `join_order`, `status` (`in`, `left`), `reward_state` (`none`, `pending`, `claimed`), `reward` jsonb |

- Khoá chính của bảng thành viên: (`run_id`, `character_id`). Mỗi nhân vật chỉ được có **một** dòng `in`: chặn bằng unique index có điều kiện.
- Function: tạo phiên kèm thành viên trong một lần gọi; đọc các phiên còn mở kèm thành viên; ghi `progress`; đánh dấu rời; đổi trưởng nhóm; kết thúc phiên; ghi thưởng chờ; nhận thưởng (chỉ trả `true` đúng một lần).
- Phiên không còn ai `in` thì thành `ended`.

**A2. Dịch vụ phiên.** Gói mới `app/dungeonrun`: khai báo phó bản (mã, các map, cấp, vé, số người tối thiểu, thời gian), giữ phiên mở trong bộ nhớ, ghi DB trước rồi mới đổi bộ nhớ. Khởi động server thì nạp lại phiên còn hạn. Thiết kế để `FIX_80B` và `FIX_81` chỉ cần thêm khai báo.

**A3. Tách cảnh trong `SceneManager`.**
- Mỗi kết nối mang mã phiên. Phòng chia theo kênh, map **và mã phiên**.
- Các hàm có `excludeConnID` khác 0 tự lấy mã phiên của kết nối đó, nên nơi gọi không phải sửa. Phải đúng cả khi kết nối vừa bị `RemoveFromScene`: `h/auth/misc.go:97` và `characters.go:140` xoá trước rồi mới phát.
- Thêm hàm phát theo mã phiên. Chuyển các chỗ ở mục 2 dòng 2 sang hàm này. `excludeConnID = 0` ở hàm cũ nghĩa là phát cho mã phiên 0.
- `GetSceneCharacterIDs` nhận thêm mã phiên; sửa 2 nơi gọi.

**A4. Vào và ra tại một chỗ.**
- Vào: chỉ luồng vào phó bản được gắn mã phiên cho kết nối. Mã có hiệu lực khi kết nối chuyển vào map của phiên. Báo rời cảnh cũ phải tới người ở thành, báo vào cảnh mới chỉ tới người cùng phiên.
- Ra: khi `MoveToScene` hoặc `AddToScene` đưa một kết nối đang có phiên tới map ngoài phiên, xoá mã phiên và báo dịch vụ đánh dấu `left`. Gọi báo **sau khi nhả khoá** của `SceneManager`.
- Về map 0 (chọn lại nhân vật) và mất mạng **không** tính là rời.

**Test A**
- 🔴 Hai nhóm khác phiên, cùng kênh, cùng map 500: không thấy nhau ở danh sách nhân vật, di chuyển, chat gần, rời cảnh.
- 🔴 Mã phiên 0: chạy cùng một chuỗi vào, đi, chat, rời, đổi kênh, ngắt kết nối và so đúng danh sách người nhận như hiện nay. Đây là rủi ro lớn nhất của đợt này.
- Chuyển từ 500 sang 501 giữ phiên; sang map 9 thì `left` đúng một lần; về map 0 thì không.
- Hai lần gọi nhận thưởng đồng thời: đúng một lần `true`.
- Khởi động lại: phiên còn hạn nạp đủ tiến độ và thành viên.

## B. Vào, di chuyển, rời, hết giờ

**B1. Vào** (cả NPC 198 và menu NPC 199, riêng Kho Báu):
1. Đang trong nhóm mà không phải trưởng nhóm thì từ chối. Không có nhóm thì đi một mình.
2. Kiểm từng người không AFK: online, cùng kênh, không trong trận, cấp từ 60, có vé 293 trong túi, không đang ở phiên khác. Nhiệm vụ chỉ nhận tới cấp 160 nhưng **không** chặn cấp trên khi vào.
3. Có người không đạt thì **không ai vào, không ai mất vé**. Báo cho trưởng nhóm tên và lý do của từng người.
4. Trừ vé từng người, tạo phiên, rồi dịch chuyển từng người tới điểm an toàn của map 500. Lỗi trước khi dịch chuyển thì trả lại mọi vé đã trừ và đẩy túi đồ.
5. Hai lần bấm sát nhau chỉ tạo một phiên.

**B2. Chặn đường vào khác.** Người không thuộc phiên không được tới map 500–504 bằng `ToMovable`, hồi nhóm AFK hoặc theo dấu. Kiểm **trước khi** trừ vật phẩm và ghi vị trí. Người trong phiên cũng không dùng ba đường này để nhảy tầng. Lệnh admin không bị chặn.

**B3. Đi theo trưởng nhóm.** `FollowLeaderToMap` chỉ kéo người có **cùng mã phiên** với trưởng nhóm sau khi di chuyển. Kết quả: trưởng nhóm rời phó bản thì không kéo ai ra; ở ngoài thì không kéo người đang trong phó bản. Ngoài phó bản giữ như hiện nay.

**B4. Rời**

| Cách rời | Xử lý |
|---|---|
| "Rời phó bản" (Q7), phù, bay, mọi cách tới map khác | `left`, không vào lại được |
| Rời nhóm, bị mời ra, nhóm giải tán (Q4) | Đưa về map 9, `left` |
| Đổi sang kênh khác | Đưa về map 9 trước, rồi đổi kênh, `left`. `changeLine` tới đúng kênh đang ở thì không ảnh hưởng |
| Mất mạng, vào lại cùng kênh, còn hạn | Về đúng tầng và toạ độ cũ, gắn lại phiên, báo số phút còn lại |
| Vào lại khác kênh, hoặc phiên đã hết | Về map 9 |

- Kiểm khi đăng nhập phải chạy trong bước trước `onChooseCharactor` (`SetStagePreLoginHook`), sửa cả nhân vật đang gửi, để client không tải nhầm map. Giữ nguyên việc xả quà chờ đang có ở bước này.
- NPC 190 và 194: thêm vào `instanceExitSpecs` với `KeepQuests`, vẫn vào được phần nhiệm vụ.
- Đang trong trận khi bị mời ra hoặc nhóm giải tán: đợi hết trận rồi đưa ra.

**B5. Hết giờ.** Dùng `LifecycleScheduler` 30 giây. Quá `end_at` thì đưa người không trong trận về map 9, người đang đánh đợi lượt quét sau. Người offline cũng thành `left`. Báo trước khi còn 10, 5 và 1 phút, mỗi mốc một lần.

**B6. Trưởng nhóm.** Quyền thuộc `leader_id` của phiên. Người đó `left` thì chuyển cho người `in` có `join_order` nhỏ nhất và báo cả phiên. Khi nhóm đổi trưởng bằng `GiveLeader`, phiên đổi theo nếu người mới đang trong phiên. Mất mạng thì chưa đổi.

**Test B**
- 🔴 Nhóm 3 người, một người thiếu vé: không ai vào, không ai mất vé, thông báo có tên người đó.
- 🔴 Gọi `ToMovable(501, x, y)` từ thành và từ map 500: bị từ chối, vị trí trong DB không đổi.
- 🔴 Trưởng nhóm dùng phù ra ngoài: thành viên ở lại, trưởng nhóm mới là người vào sớm nhất.
- Lỗi khi tạo phiên: đủ vé trả lại. Từng dòng của bảng B4. Hết giờ khi đang trong trận.
- Nhóm 2 người, một người rời nhóm: người còn lại vẫn ở trong phiên và mở được cổng.

## C. Cổng, rương, nhiệm vụ

**C1.** `SceneChange` ở map 500–504: phải có phiên, cổng thuộc map đang đứng, và tầng đích đã mở. Từ chối thì báo cần làm gì, không đổi vị trí. Thành viên thường vẫn tự đi qua cổng đã mở.

**C2. Bốn cổng khoá**

| Cổng | Nhiệm vụ | Việc phải làm lại khi đã trả hôm nay (Q1) |
|---|---|---|
| 1418 → 501 | 1457 | Hạ 684 và 685 |
| 1420 → 502 | 1459 | Hạ 686 |
| 1422 → 503 | 5418 | Hạ 688 |
| 1425 → 504 | 1462 | Một người trong phiên mở rương tầng 4 |

- Ghi nhận trả nhiệm vụ qua `OnQuestFinished` của event bus, kèm mã nhân vật, vào `progress`.
- Người nhận quyền trưởng nhóm sau (M3) mà đã trả trong phiên này thì cổng mở ngay.
- "Đã trả hôm nay" đọc từ `GetCompletedQuestIDs`. Qua nửa đêm, cổng đã mở không đóng lại.
- Cổng xuống tầng dưới và cổng giả 1423, 1779 luôn mở.

**C3. Cổng nguyên tố tầng 3.** Mỗi cổng tới cổng cùng tên, đích là toạ độ cổng kia cộng 100 như quy ước hiện có: 1427↔1428, 1429↔1430, 1431↔1432, 1433↔1434, 1435↔1436, 1437↔1438, 1439↔1440, 1441↔1442. Bỏ 16 dòng này khỏi `teleport_fallback.go`.

**C4. Rương tầng 4.** Đặt trước `tryHandleProductNPCClick`. Phải ở map 503 và có phiên.
- Đang làm 1462, chưa có 295, chưa nhận trong phiên: nhận 1 món 295 vào túi, đẩy túi và tiến độ nhiệm vụ. Không cần găng, không tốn MP.
- Đang làm 1462 nhưng làm mất 295 sau khi nhận: cho nhận lại.
- Không làm 1462, và cổng 1425 đang ở trường hợp Q1: tính là đã mở rương, không phát vật phẩm.
- Trường hợp khác: báo rương trống. Túi đầy thì báo và cho bấm lại.
- `OnProductReady` cũng phải từ chối 5 NPC này, để không gọi thẳng lấy vật phẩm 2.

**C5. Trả nhiệm vụ (Q9).** Kiểm trong `FinishQuest`, cùng kiểu `validateClassQuestFinishMap`.

**Test C**
- 🔴 Chưa trả 1457, gửi thẳng `sceneChange(1418)`: từ chối, vẫn ở 500.
- 🔴 Đủ 16 cổng nguyên tố ra đúng cổng cùng cặp.
- 🔴 Rương: có 1462 thì nhận 295, không nhận vật phẩm 2.
- 🔴 Trả 1457 khi đang ở thành: từ chối.
- Phiên thứ hai trong ngày: 1418 đóng cho tới khi hạ lại 684 và 685.

## D. Boss, chỉ số, thưởng

**D1. Vào trận.** NPC 684–689 và 898–908, chặn trước `tryHandleQuestBattleNPCClick` và `tryHandleMapBossNPCClick`:
- Có phiên và đang ở đúng map của NPC. Trưởng nhóm của phiên bấm; người khác bấm thì báo nhờ trưởng nhóm. Không có nhóm thì tự bấm.
- Người vào trận: thành viên cùng phiên, cùng map, không AFK, còn máu, không trong trận khác. Người còn lại một mình trong phiên cũng đánh được.
- Dùng `StartStageBattle` với `StageKey` mới. Thêm mã phiên vào `BossContext` và `StageBattleResult`, để khi trận kết thúc ghi đúng phiên dù có người đã rời.
- Đội hình lấy từ `data_tbl_npc_creature`. Giữ EXP, bạc và đồ rơi thường của trận, và tính quái cho nhiệm vụ, như khi bấm boss hiện nay.

**D2. Chỉ số.** Nhân theo bảng M35 sau `CalculateCreatureStats`, chỉ cho các trận ở D1. Quái thường gặp khi đi trong phó bản không đổi. Hằng số có tên. Chỉ nhân máu, công, công phép, thủ, thủ phép.

**D3. Seed** `zzz_fix80a_desert_treasure.sql`, thêm vào `auto_apply_seeds.txt`: đặt `level = 60` cho 11 dòng `data_tbl_npc_creature` id 48–58 (NPC 898–908). Chạy lại nhiều lần được.

**D4. Ghi thắng và thưởng**
- Thắng thì ghi `progress` ở bộ nhận kết quả trận. Thua, hết 30 hiệp hoặc bỏ chạy thì không ghi.
- Thắng 689: với mỗi người trong trận có `reward_state = none`, tính phần thưởng, bốc 50% cho 5122, lưu vào `reward` và đổi thành `pending`. Bốc **lúc này**, không bốc lại lúc nhận.
- Phát sau khi trận chiếu xong. Còn `pending` thì phát ở lần đăng nhập sau, trong bước trước `onChooseCharactor`.
- EXP, bạc khoá, vật phẩm và dấu `claimed` đi cùng nhau. Lỗi ở bước nào thì hoàn lại hết và vẫn `pending`. Túi đầy thì báo, giữ `pending`.
- Người chết trong trận mà nhóm thắng vẫn có thưởng. Người đang nhận mà đã rời phiên vẫn nhận được.

**EXP và bạc khoá** theo cấp nhân vật lúc thắng, cấp trên 160 tính như 160. Dùng `CalcClassQuestExp` và `CalcClassQuestMoney`, cộng 10 mức. Chỉ cho nhân vật, không cho pet.

| Cấp | EXP | Bạc khoá |
|---|---|---|
| 60 | 535.500 | 77.039 |
| 80 | 841.500 | 210.700 |
| 100 | 1.309.000 | 481.180 |
| 120 | 2.210.000 | 963.745 |

**Test D**
- 🔴 Nhóm 3 người, trưởng nhóm bấm 684: cả 3 vào cùng một trận, cả 3 được tính quái 324.
- Kiểm máu, công, thủ của quái **trong trận đã tạo**, dữ liệu giả chép đủ `life` và `apt_*` từ DB. Ví dụ Pharaoh: máu 422.994 → 16.919, công 15.593 → 1.247, thủ 15.129 → 1.512. Boss phó bản khác không đổi.
- Thắng 689 rồi ngắt kết nối trước khi chiếu xong: đăng nhập lại nhận đủ một phần. Thắng lần hai không thêm.
- Bốc đúng ở hai mép 50%. Túi đầy giữ `pending`.
- Q3: hạ 684 khi chưa nhận 1457, nhận xong vẫn đánh lại được; đủ rồi thì bị từ chối.
- 🔴 `clickNpc(689)` khi đang ở thành hoặc ở map 500: không vào trận.

## E. Đi trọn, tài liệu

**E1. Test đi trọn:** nhóm 2 người, vào từ NPC 198, làm đủ 8 nhiệm vụ từ 1457 tới 1463, qua đủ 4 cổng, nhận thưởng, rời bằng NPC 194. Dùng handler thật cho bấm NPC, qua cổng, vào trận, trả nhiệm vụ.

**E2. Tài liệu:** file mới `docs/memory/dungeon-runs.md` và link trong `docs/PROJECT_KNOWLEDGE_BASE.md`; một dòng ở `docs/CHANGELOG_FIXES.md`. Ghi rõ cách khai báo một phó bản mới.

**E3.** In vào báo cáo bảng chỉ số trước và sau khi nhân của cả 7 loại trận, tính từ dữ liệu thật.

## 3. Không làm trong đợt này

- Lục Tiên, Mê Huyễn, Di Tích (`FIX_80B`) và các phó bản khác. Không đổi `app/instancerun`.
- Đồng hồ đếm ngược trên màn hình: chưa thấy chỗ hiển thị phù hợp ở client, nên chỉ báo bằng chữ.
- Ẩn boss đã hạ khỏi map: Flash không gỡ được NPC cho tới lần tải cảnh sau, nên chỉ báo bằng chữ.
- Kịch bản Người Thần Bí xuất hiện có hẹn giờ. Hiện NPC 192 luôn đứng sẵn, vẫn trả được 1460.

## 4. Kiểm trước khi nộp

1. `gofmt -l` sạch. `make vet`, `make test`, `make build` đạt, với `GOARCH=amd64`.
2. `-race` cho `infra/rtmp`, `app/dungeonrun`, `app/quest`, `app/combat`, `h/npc`, `h/scene`, `h/group`, `h/quest`, `h/auth`.
3. Migration chạy sạch, `supabase db diff` sau đó không còn khác biệt ở schema `player`. Seed chạy 2 lần, ghi số dòng mỗi lần.
4. `make game up`, log không có lỗi mới. `git status` chỉ còn `.handoff/`.
5. Báo cáo ghi: commit từng phần, test đỏ trước và xanh sau, bảng E3, chỗ khác với TASK và lý do, việc chưa kiểm được.
6. Dừng, chờ Claude review.

## 5. Người dùng chơi thử sau khi PASS

1. Trong thành: thấy người khác, chat gần, đổi kênh như cũ. Thử trước tiên.
2. Vào một mình có vé và không có vé. Vào nhóm 2 người, một người thiếu vé.
3. Hai nhóm vào cùng lúc: không thấy nhau.
4. Bấm cổng tầng 2 khi chưa trả nhiệm vụ (1), rồi sau khi trả.
5. Đi các cổng nguyên tố tầng 3; mở rương tầng 4.
6. Đánh từng boss, ghi lại cấp, số người, số hiệp, máu còn lại để chỉnh M35.
7. Hạ Pharaoh, xem EXP, bạc khoá, vật phẩm. Thử với túi đầy.
8. Tắt game giữa phó bản rồi vào lại. Dùng phù ra ngoài rồi thử vào lại.
9. Trưởng nhóm rời, người còn lại đi tiếp.
