# TASK `FIX_87`: Không Gian Đa Chiều, và nối NPC Bí Cảnh

**Trạng thái:** **ĐÃ DUYỆT** (29/12/2026). Người dùng chốt S1–S4 theo đề xuất.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `33448bb7`, làm trong `D:\MCG\MCG-Copy`, nhánh `sandbox/fix85`.
**Báo cáo:** `.handoff/RESULT_FIX87.md`.
**DB:** không có migration, không sửa seed. **Client:** không sửa.
**Hạn:** nộp trước 16/01/2027, để chơi thử chung với `FIX_85` và `FIX_86`.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Các điểm đã chốt

**Người dùng chốt:**

| # | Chốt |
|---|---|
| **S1** | Đi nhóm: **mỗi người một Sách** (2352) |
| **S2** | Quái Vật Thần Bí (591) gặp được ở tầng 2, **1% mỗi con quái**, theo DB |
| **S3** | Tầng 1 cần vật phẩm bay: **chỉ nhắc trong lời thoại, không chặn** |
| **S4** | Giữ phí 50.000 bạc và toàn bộ tỉ lệ rơi trong DB |

**Architect chốt khi khảo sát:**

| # | Chốt | Lý do |
|---|---|---|
| **K1** | Sách quá hạn 1 ngày **không dùng được**. Chỉ áp cho phó bản này | VPT `4219` ghi hạn 1 ngày. Khung hiện không kiểm hạn vé, nên có thể tích Sách nhiều ngày |
| **K2** | Vé vào cửa nhận cả ở **túi nhiệm vụ**, áp cho mọi phó bản trong khung | Người chơi có thể tự chuyển vé sang túi nhiệm vụ, khi đó khung báo thiếu vé |
| **K3** | 591 được hạ cấp theo người chơi **như quái thường** (tối đa cấp người chơi + 5) | Giữ nguyên thứ tự xử lý hiện có trong `encounters.go` |
| **K4** | Mục "Vào thám hiểm" của NPC 2351: **H5 mở bảng, Flash hiện lời chỉ dẫn** | Flash không có hàm nhận lệnh mở bảng từ server (mục 2, dòng 10) |

## 1. Quy định

- Mỗi phần A–D một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`, không dùng worktree.
- **Không sửa** `.as`, SWF, bundle H5, `quietMethods`. Không `make game reset`. Không in mật khẩu DB.
- Không comment trong thân hàm Go. File mới dưới 400 dòng. `encounters.go`, `npc_click.go`, `npc_script.go`, `main.go` đã dài: chỉ thêm lời gọi.
- Test 🔴 phải đỏ trên nền cũ trước khi sửa. Đỏ chỉ vì chưa có hàm hay khai báo thì ghi rõ như vậy.
- Phiên thu thập dữ liệu chạy song song không được sửa code hay DB trong lúc làm TASK này.
- Thấy hiện trạng khác mục 2 thì dừng và ghi vào báo cáo.

## 2. Kết quả khảo sát

Đọc code, client và DB. **Chưa chơi thử.**

| # | Hiện trạng | Bằng chứng |
|---|---|---|
| 1 | **Lỗi đang có:** người chơi trả 50.000 bạc cho nhiệm vụ 5001 để nhận Sách, nhưng không chỗ nào dùng Sách | Không có code nào nhắc 1172, 2199, 2200, 2201 hay map 516, 577 |
| 2 | Luật nguồn: cấp 50 trở lên, 60 phút, hai tầng, Sách hạn 1 ngày. Quái tầng 2 ở dưới đất | VPT `4219`, `temp/cn_research/web_data/vpt_guides/f317703d07028058.html` |
| 3 | 5001: mỗi ngày 1 lần, cấp 50–160, nhận và trả ở Reck (1166). Thưởng 1 Sách vào **túi thường** | `data.data_tbl_quest`; `app/quest/complete_rewards.go:110` |
| 4 | Lão Ông 1172 và Reck ở map 55. 2199 (xuống) và 2201 (rời) ở map 516. 2200 (lên) ở map 577 | `data.data_tbl_npc` |
| 5 | Điểm an toàn: 516 là (1500, 1300), **trùng chỗ đứng của 2199**. 577 là (1225, 700) | `data.data_tbl_map` |
| 6 | 516: 4 loại quái cấp 50. 577: 4 loại cấp 97–100, khoảng quay 0–99; 591 cấp 102, khoảng 99–100, `boss_flag = 2`. Cả 9 loại đều có bảng rơi | `data.data_tbl_map_creature`, `data_tbl_creature_loot` |
| 7 | Trận ngẫu nhiên bỏ mọi quái có cờ boss, nên 591 không bao giờ ra. Lượt quay 99–100 rơi vào một quái thường bất kỳ | `h/combat/encounters.go:224`, `selectRandomMapCreatures` |
| 8 | Quái được hạ cấp **trước** khi gán `BossFlag`, nên cho 591 vào danh sách là tự có K3 | `encounters.go:268-271`; `app/combat/npc_stats.go:40` |
| 9 | Tìm và trừ vé chỉ xét túi thường, không xét hạn. Hai hàm này còn dùng cho chìa khóa cổng và vật phẩm trong phó bản | `h/npc/dungeon_entry.go:246`, `:259` |
| 10 | H5 mở bảng Mạo Hiểm Bí Cảnh khi nhận `onSTHShowPanel`. **Flash không có hàm này**; icon trên Flash tự mở bảng ở client | bundle H5; `ActivityCanvas.as:788` |
| 11 | `inst_door_enter_*` và `inst_exit_*` không kiểm người gọi đang ở map nào. Gọi thẳng `npcScript` là dùng được từ xa | `h/npc/instance_doors.go`, `handleInstanceDoorScript` |

## A. Phó bản

### A.1 Khai báo

File mới `app/dungeonrun/khong_gian.go`, theo mẫu `luc_tien.go`:

| Trường | Giá trị |
|---|---|
| `Key` / `Name` | `khong_gian_da_chieu` / `Không Gian Đa Chiều` |
| `StageKey` | `dungeon_khong_gian_da_chieu` |
| `Maps`, `EntryMap`, `ExitMap` | 516 và 577; vào 516; ra 55 |
| `MinLevel`, `MinPlayers`, `Duration` | 50; 1; 60 phút |
| Vé | 2352, `Sách Không Gian Đa Chiều`, có kiểm hạn |
| `Gates` | 2199: 516 → 577. 2200: 577 → 516. Không điều kiện |
| Để trống | `Battles`, `Final`, `QuestIDs`, `EnemyLevel`, `Rejoin` |

- **Không** đưa 5001 vào `QuestIDs`: khung sẽ đòi phải ở trong phiên mới trả được nhiệm vụ, còn Reck ở map 55.
- Đây là phó bản đầu tiên không có `Final` lẫn `Battles`. Soát mọi chỗ đọc hai trường này, kể cả bộ dọn phiên và các test chung của khung.
- Không giới hạn số lượt vào mỗi ngày. Giới hạn thật là mỗi ngày một Sách.

### A.2 Cửa vào và cửa ra

Trong `h/npc/instance_doors.go`:
- **1172:** `TargetMap` 516. Lời thoại: `Không Gian Đa Chiều có hai tầng, mỗi chuyến 60 phút. Yêu cầu cấp 50, mỗi người mang theo một [Sách Không Gian Đa Chiều]. Tầng 1 toàn quái bay, nhớ chuẩn bị vật phẩm bay.`
- **2201:** về map 55. Lời thoại: `Bước qua vết nứt này sẽ rời khỏi Không Gian Đa Chiều. Muốn vào lại phải có Sách khác.`
- Với hai NPC này, script vào chỉ chạy khi người gọi ở map 55, script ra chỉ chạy khi ở map 516. Sai map thì không trừ vé, không dịch chuyển. Các phó bản khác giữ nguyên, ghi nhận để xét riêng.

### A.3 Vé

- Vé vào cửa nhận cả túi thường và túi nhiệm vụ (K2). Có ở cả hai thì trừ túi thường trước.
- Thêm một cờ trong `DungeonSpec` để bật kiểm hạn vé (K1), chỉ bật cho phó bản này. Tính hạn bằng `ResolveItemExpiryMs` có sẵn.
- Có một Sách quá hạn và một Sách còn hạn: bỏ qua Sách quá hạn, trừ Sách còn hạn. **Không xoá** Sách quá hạn.
- Chỉ có Sách quá hạn: báo `[tên]: [Sách Không Gian Đa Chiều] đã hết hạn`, khác câu thiếu vé.
- Lúc kiểm và lúc trừ phải dùng cùng một quy tắc chọn vé.
- Chìa khóa cổng và vật phẩm trong phó bản (`dungeon_actions.go`, `dungeon_chest.go`, `dungeon_scripts.go`) giữ hành vi cũ.

🔴 Test, đi qua `ClickNpc` và `NpcScript` thật:
- Đủ điều kiện: mất đúng 1 Sách, vào map 516, phiên hạn 60 phút.
- Nhóm 3 người: cả ba mất 1 Sách và cùng vào. Một người thiếu Sách, dưới cấp 50 hoặc Sách quá hạn: không ai mất gì, câu báo nêu đúng tên.
- Người không phải trưởng nhóm bấm: bị từ chối.
- Trừ vé người thứ hai lỗi, hoặc tạo phiên lỗi: trả đủ Sách, đúng túi cũ, đúng hạn cũ.
- Vé ở túi nhiệm vụ: vào được. Chạy thêm với một phó bản cũ.
- Phó bản cũ có vé quá hạn: hành vi không đổi.
- 2199 và 2200: đi lên, xuống được, cả nhóm theo trưởng nhóm. Không ở trong phiên hoặc sai map: bị từ chối.
- Gọi thẳng `inst_door_enter_khong_gian_da_chieu` từ map 9, `inst_exit_2201` từ map 9 và 577: không có tác dụng.
- `toMovable` thẳng vào 516 hoặc 577 bị từ chối.
- Rời qua 2201, và hết 60 phút: về map 55, phiên đóng, không lỗi vì thiếu `Final`. Vào lại phải có Sách khác.
- Hai nhóm cùng map 516 không thấy nhau.
- Nhiệm vụ 5001 nhận và trả bình thường ở Reck khi không ở trong phiên.

## B. Quái Vật Thần Bí

- File mới trong `h/combat/`: hàm lọc quái cho trận ngẫu nhiên. `encounters.go` chỉ gọi hàm này thay cho vòng lọc hiện có.
- Chỉ **cặp map 577 và quái 591** được qua dù có cờ boss. Map khác, quái có cờ boss khác: vẫn bị bỏ.
- Không đổi cách quay, số quái mỗi trận, chỉ số hay thứ tự hạ cấp.

🔴 Test:
- Lọc map 577: có đủ 16 dòng quái thường và 591. Lọc một map khác có quái cờ boss: danh sách y như cũ.
- Khoảng quay: 98,99 ra quái thường; 99 và 99,99 ra 591. Cần cách đưa số quay vào để test không phụ thuộc may rủi.
- Người cấp 50 gặp 591: quái cấp 55, vẫn giữ `BossFlag = 2`. Người cấp 100: quái cấp 102.
- Thắng 591: có EXP và đồ rơi theo bảng loot của nó.
- Trận ở 516 và 577 không được tính là dã ngoại, không rơi chữ và kẹo Tết.

## C. NPC Sứ Giả Bí Cảnh (2351)

Chỉ đổi mục `enter_secret_realm`:
- **H5** (`IsWebSocket()`): gửi `onSTHShowPanel`.
- **Flash:** gửi `onNpcMsg` với câu `Hãy bấm biểu tượng [Thám Hiểm Bí Cảnh] ở khu hoạt động để tham gia.` Icon này là mã 59 trong `data.data_tbl_activity`, đang bật. Kiểm server có gửi nó cho client Flash không; nếu không, dừng phần Flash và ghi vào báo cáo.
- Ba mục còn lại giữ nguyên câu "Tính năng đang phát triển".

🔴 Test: H5 nhận đúng một `onSTHShowPanel`, không kèm `onNpcMsg`; Flash nhận câu chỉ dẫn, không nhận `onSTHShowPanel`; ba mục kia không đổi trên cả hai client.

## D. Tài liệu

- `docs/memory/dungeon-runs.md`: thêm mục Không Gian Đa Chiều, quy tắc hai túi và cờ kiểm hạn vé.
- `docs/memory/maze-sth-autotask.md`: thêm lối vào từ NPC 2351 và khác biệt Flash/H5.
- Thêm một dòng vào `docs/CHANGELOG_FIXES.md`.

## 3. Không làm trong đợt này

- Chặn người không có vật phẩm bay (S3).
- Kiểm hạn vé hoặc kiểm map cho các phó bản cũ.
- Sửa phí, tỉ lệ rơi, chỉ số quái.
- Thưởng xếp hạng ở NPC 2351: chưa có nguồn phần thưởng.
- Hoàn bạc cho người đã mua Sách trước đây.
- Thêm ảnh nền H5 cho map 516 và 577. Chờ kết quả chơi thử.

## 4. Kiểm trước khi nộp

- `gofmt -l` trên các file đã đổi **phải rỗng**. `make vet`, `make build`, `GOARCH=amd64 go test ./...`. Dán kết quả thật.
- `CGO_ENABLED=1 go test -race` cho `app/dungeonrun`, `app/item`, `h/npc`, `h/combat`, `h/instance`, `h/scene`.
- Test DB thật của `app/dungeonrun` (`TestFix80B_RealDBStatsTable`, `TestFix80B_NPCsStandOnTheirDeclaredMaps`, `TestFix81_*`) chạy hai lượt, không bị skip.
- Sau đó DB vẫn còn đúng 2 nhân vật, không còn phiên phó bản của test.
- Thử bỏ từng phần: kiểm hạn vé, kiểm map của script, điều kiện "chỉ map 577". Mỗi lần phải có test đỏ. Ghi tên test vào báo cáo.
- `git diff --name-only 33448bb7` không có `supabase/`, `.as`, SWF, bundle H5.
- Rebuild `mcgame-server` sau commit cuối, dán log khởi động.

## 5. Người dùng chơi thử sau khi PASS

Gộp với `FIX_85` và `FIX_86`, bắt buộc trước khi đưa về `D:\MCG`. Thử trên cả Flash và H5:
- [ ] Nhận nhiệm vụ của Reck: trừ 50.000 bạc, có Sách trong túi.
- [ ] Bấm Lão Ông Điêu Linh: lời thoại đúng, vào được tầng 1, mất 1 Sách.
- [ ] **Hình nền hai tầng hiện đủ trên H5.** Đường dẫn ảnh map 516 và 577 trả 404 khi thử riêng, nhưng phó bản cũ cũng vậy nên chưa kết luận được.
- [ ] Tầng 1: đi lại và gặp quái được, khi bay và khi không bay. Ghi lại nếu không bay thì kẹt.
- [ ] Xuống tầng 2, lên lại tầng 1. Đang bay mà xuống tầng 2 thì tự đáp.
- [ ] Đánh thắng có đồ rơi. Không có chữ hay kẹo Tết.
- [ ] Rời bằng Vết Nứt (Rời Khỏi): về Điêu Linh Thôn. Vào lại không có Sách thì bị từ chối.
- [ ] Đi nhóm 2 người: cả hai mất Sách, cùng vào, cùng xuống tầng.
- [ ] NPC Sứ Giả Bí Cảnh: H5 mở bảng Mạo Hiểm Bí Cảnh; Flash hiện câu chỉ dẫn và có icon đó để bấm.
