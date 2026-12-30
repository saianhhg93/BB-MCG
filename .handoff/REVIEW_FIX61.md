# REVIEW `FIX_61`: Thần Khí và 13 dòng mồ côi

## Kết luận hiện tại: **PASS** (sau bản sửa `R1` + `N1` + `N5`, 2026-12-25)

Được phép commit cục bộ bản sửa. `git push` chỉ khi người dùng thử trong game đạt và yêu cầu push. Phần dưới, từ "Lần 1", là kết quả review trước đó và được giữ làm lịch sử.

### Lần 2: kiểm tra bản sửa (working tree trên `62ca1074`)

| Mục | Kết quả | Bằng chứng |
|---|---|---|
| `R1` vào trận | **PASS** | `grep` ra đúng 6 chỗ `onBattleStart`; cả 6 gửi `currentSp` ngay trước. Trận nhiệm vụ gồm cả đá triệu hồi và phó bản cổ điển |
| `R1` PvP | **PASS** | Helper chỉ khớp đúng id và đúng loại nhân vật. Test hai người có SP khác nhau: mỗi người nhận một lần, đúng SP của mình |
| `R1` hết trận | **PASS** | `EndBattle` gửi SP đã lưu sau khối tải/lưu, nên lỗi tải/lưu không chặn; đứng trước nhánh `return` của WebSocket |
| `N1` | **PASS** | Xét miễn sát thương trước `ProcessTurnStart`. Test 2/3/4 lượt với độc kiểu cũ và buff trừ máu: không mất máu ở mọi lượt trói, hết trói thì mất máu lại |
| `N5` | **PASS** | `canPaySkill` xét SP Thần Khí. Kỹ năng 50 SP: cần 50, còn 8 khi có Vô Tận Thiên Khung (49 và 7 bị từ chối) |
| Phạm vi | **PASS** | Chỉ các file được phép. Chưa commit, chưa push |

**Tôi tự chạy lại:**
- `go test -count=1 ./...` và `go vet ./...` đạt; race 8 package đạt; gofmt sạch.
- Gỡ thử từng lệnh gửi SP bằng overlay (không sửa repo): cả 5 test tương ứng đều fail, nên chúng thật sự canh được lỗi.
- `mcgame-server` được dựng lại sau lần sửa code cuối cùng.

**Ghi chú, không chặn:**
- `N7`: nếu trận đã bị dọn trước khi client gọi `battlePlayEnd`, server không còn dữ liệu để gửi lại SP. Thanh SP ngoài trận có thể sai tạm thời; trận sau vẫn đúng vì mọi đường vào trận đều gửi SP.
- `N8`: trong `docs/FIX_61_ARTIFACT_SKILLS_AND_ORPHANS.md`, mục 4 đứng trước mục 3. Chỉ là thứ tự.

**Commit:** 19 file: 14 file đã sửa và 5 file mới trong `internal/`. Thêm từng đường dẫn, không dùng `git add -A`. Không đưa vào `.handoff/`, `logs/`, `docs/research/`.

**Còn chờ người dùng:** thử trong game theo mục 4 bên dưới.

---

# Lần 1 (đã được thay bằng kết luận ở trên)


**Ngày:** 2026-12-25 · **Phạm vi:** `d68ca8a6..62ca1074`, cùng `.gitignore` trong `d68ca8a6` · **Cách làm:** chỉ đọc, chạy lại test, không sửa code

## Kết luận: **NEED REVISION** (một lỗi nhỏ, `R1`)

| Phần | Kết quả |
|---|---|
| `.gitignore` | **PASS** |
| A: màu 4/7/10/13 | **PASS** |
| C: 13 dòng mồ côi | **PASS** |
| B2, B3: 18 kỹ năng / 54 ID | **PASS**, có ghi chú |
| B1: SP mỗi trận | **Chưa đạt**: PvP thật, boss ngày, trận nhiệm vụ/đá triệu hồi, phó bản cổ điển và phó bản sao chưa đồng bộ SP cho Flash |

Chưa `git push`. Sửa `R1`, thử trong game, rồi mới push.

## 1. Phải sửa

### `R1`: Flash có thể từ chối kỹ năng Thần Khí dù server đã cho đủ 150 SP

**Vì sao không chấp nhận được:**
- `TASK_FIX61` §4.1 mục 5 yêu cầu trận đơn, tổ đội **và PvP**. Danh sách file được sửa ở mục 7 của TASK lại thiếu các file này; đó là thiếu sót của kế hoạch. Gemini dừng đúng phạm vi và báo lại là đúng.
- Flash kiểm tra `player.currentSp` trước khi gửi lệnh (Flash 490 `Core.as:1255-1268`). `initBattleView` không đặt lại giá trị này. H5 dùng `sp` của trận nên không bị.

**Khi nào gặp lỗi:**
1. Nhân vật có hoạt lực đã lưu thấp hơn giá kỹ năng (vừa trồng cây, câu cá). Sau khi đăng nhập hoặc sau một trận, Flash giữ số thấp đó, nên vào PvP hay boss ngày là bị báo thiếu SP.
2. Dùng kỹ năng ở **lượt cuối** của trận trước. Server gửi SP đã lưu ngay khi tính xong lượt (`commands.go:176`), trước khi client diễn lượt đó. Lúc diễn, `uSp` ghi đè lại `player.currentSp` (`BattleCreatureView.as:1519-1521`; `_gameObject` của mình chính là `player`). Số SP thừa, có thể là 0, còn nguyên tới trận sau. Nhân vật đầy hoạt lực cũng gặp.

Trường hợp 2 suy ra từ code client, chưa chạy lại trong game.

| Đường vào trận | Gửi `onUPP {currentSp}` trước trận |
|---|---|
| Quái, boss bản đồ, gặp ngẫu nhiên, tổ đội (`notifyBattleStarted`) | Có |
| PvP ngẫu nhiên (`autoBattleByRandom`) | Có |
| PvP thách đấu và phòng PvP (`pk/pvp_start.go:115`, `dispatchPVPBattleStart`) | **Không** |
| Boss hằng ngày (`activity/boss_daily.go:148`) | **Không** |
| Trận nhiệm vụ, đá triệu hồi, phó bản cổ điển (`npc/quest_battle.go:174`, `notifyQuestBattleStarted`) | **Không** |
| Phó bản sao (`starinstance/click.go:114`) | **Không** |

**Cách sửa:**
1. Đưa `sendBattleStartCharacterSPCallback` thành helper dùng chung trong `internal/presentation/rtmp/utils/`, rồi gọi ngay trước `onBattleStart` ở 4 file trên. Phòng PvP phải gửi cho từng người, đúng SP của người đó.
2. Trong `EndBattle` (`battlePlayEnd`, `handlers/combat/battle.go:463`), gửi thêm `onUPP {currentSp: SP đã lưu}`. Lệnh này đến sau khi client diễn xong nên thanh SP ngoài trận cũng đúng lại.
3. Test phải đi qua handler thật của từng đường. Ca `pvp` trong `battle_sp_fix61_test.go` chỉ gọi lại helper chung với dữ liệu PvP, nên không phát hiện được lỗi này.

**Mở thêm phạm vi cho lần sửa này:** 4 file ở trên, helper trong `rtmp/utils/`, test của các package đó. Commit mới, không sửa lịch sử.

## 2. Bằng chứng từng điểm

### `.gitignore`
- Bỏ 6 dòng chặn (`frontend/s/res/`, `frontend/s/sv/`, một file SWF, 3 thư mục H5); thêm `frontend/s/sv/profile/pk/`; giữ `config.xml`.
- `git check-ignore` xác nhận `docker/.env`, `config.xml` và `pk/` vẫn bị chặn. Không file nào bị chặn mà đang được theo dõi. Không còn file `frontend/` lạ nào chờ được thêm.
- Không có `.env`, khóa, chứng chỉ, IP nội bộ hay đường dẫn máy cá nhân trong `frontend/`. `config.xml` hiện chỉ chứa `localhost`; bản cũ từng nằm trong lịch sử git cũng vậy. `pk/` chỉ có dữ liệu mẫu.
- `d68ca8a6` có 59 file: 58 file đã thống nhất và `.gitignore`.

### A
- `DisplayColorAt` đúng 0/4/7/10/13, dùng cho cả `ColorCode` và `properties.color`. Test có đủ các mốc và lần nâng 3→4 qua service thật.

### C
- Seed khớp `id` cùng `mid`/`cid`, và chỉ xóa khi map/quái vẫn không tồn tại. Có trong manifest. Bản lưu đủ 13 dòng.
- DB hiện tại: `map_creature` 1.180, `creature_loot` 1.678, 0 dòng mồ côi còn lại. Chạy lại sẽ xóa 0 dòng vì không còn dòng nào khớp (đọc từ SQL và DB, không tự chạy lệnh xóa).

### B
- Vào trận SP = 150; SP đã lưu nằm riêng. Hết trận và mất kết nối đều ghi lại SP đã lưu. `uSp` gửi một lần ở action đầu.
- Đủ 54 ID, đối chiếu từng ID với mô tả trong DB: phần trăm, số lượt, đích và boss ½ đều đúng. Độc Thần không còn trừ máu. Khiên Chế giữ đủ hiệu lực trên boss.
- Tuyệt Mệnh: 300/300 lần hạ gục ở 29% HP, kể cả khi mục tiêu né rất cao; test có sẵn xác nhận 30% thì không và boss không bị chọn.
- Họa Địa trói đúng 2 / 3 / 4 lượt.
- Test: toàn bộ `go test ./...` đạt; race 4 package đạt; vet 3 package combat và gofmt sạch. Test pet không bị sửa.

## 3. Ghi chú, không chặn

| Mã | Nội dung | Đề nghị |
|---|---|---|
| `N1` | Mục tiêu bị Họa Địa trói **vẫn mất máu vì độc** (đo được 500 HP/lượt). Kế hoạch ghi "miễn sát thương" | Nên sửa cùng `R1` |
| `N2` | Thiên Phệ vẫn hút MP khi đòn **trượt** (150/150 lần trượt). Tiêu Lệ cũng theo cách này. Kế hoạch không quy định | Để nguyên, hoặc bạn chọn "trượt thì không hút" |
| `N3` | Họa Địa xóa buff trước khi tung tỉ lệ, nên trên boss trói hụt vẫn mất buff | Chấp nhận: mô tả chỉ gắn xác suất với phần trói |
| `N4` | Tuyệt Mệnh không hạ được mục tiêu đang có buff tăng HP tối đa, vì engine coi buff này là giảm sát thương | Chấp nhận |
| `N5` | `canPaySkill` chưa xét SP như TASK §4.1 mục 2. Hiện không ảnh hưởng: đường chạy Thần Khí tự kiểm tra SP | Bổ sung khi sửa `R1` |
| `N6` | Gemini commit trước khi nghiệm thu, trái mục 7 của TASK. Chưa push nên không gây hại | Lần sau chờ nghiệm thu |

## 4. Thử trong game

DB đang có 0 món Thần Khí, nên cần bạn cho phép và chỉ định nhân vật để cấp đồ thử. Ngoài checklist ở `RESULT_FIX61.md` §5, thêm hai ca cho `R1`, trên **Flash**:
- Dùng kỹ năng ở lượt kết liễu, rồi vào PvP thách đấu hoặc boss ngày: phải dùng được kỹ năng ngay.
- Câu cá hoặc trồng cây tới khi hoạt lực dưới 50, rồi vào PvP hoặc boss ngày: dùng được; ra trận, hoạt lực vẫn là số cũ.
