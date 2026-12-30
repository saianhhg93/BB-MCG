# TASK: Chỉnh câu chữ `FIX_52` trước khi push

**Người thực thi:** Gemini. **Trạng thái:** người dùng đã duyệt ngày 2026-12-24.
**Mốc bắt đầu:** `7b3643cb`. **Căn cứ:** `.handoff/REVIEW.md`, mục 3, 4 và 6.

**Thứ tự bắt buộc:** Sao lưu → Khôi phục client → Rollback chữ trong DB → Sửa bản dịch → So sánh trận đấu → Seed 2 lần → Tool 2 lần → Test → Commit mới.

Làm xong thì cập nhật `.handoff/RESULT.md` và dừng. **Không `git push`.**

## 1. Phạm vi

**Được sửa:**

- `scripts/patch_item_text/fix52_translations.json`
- `supabase/seeds/zzz_fix52_remaining_chinese_text.sql`
- 12 file client ở Bước 2, chỉ qua khôi phục và tool vá
- `gofmt` cho `internal/application/combat/text_translation_snapshot_test.go` và `scripts/patch_item_text/main.go`
- `docs/CHANGELOG_FIXES.md`, `docs/FIX_52_WING_HIDE_RUNE_BAGS_AND_CHINESE_TEXT.md`, và `docs/memory/vietnamese-data-sync.md` nếu cần
- `.handoff/RESULT.md`, `temp/`, `logs/`, `bin/`

**Cấm:**

- `git push`, `git commit --amend`, `git rebase`, `git reset`, `git stash`, `git clean`. Bốn commit `f3834996`, `030a9ae1`, `d5e09f19`, `7b3643cb` phải giữ nguyên.
- Khôi phục `full.dump` lên DB đang chạy, `make game reset`.
- Sửa logic Go, công thức trận, phần thưởng, hoặc bổ sung hiệu ứng còn thiếu của skill `3696`, `3701`, `3820`–`3822`, `10201`–`10210`. Việc đó chờ duyệt riêng.
- Sửa câu ngoài danh sách ở Bước 4. Thấy lỗi khác thì ghi vào RESULT.
- Commit `.handoff/`, `temp/`, hai tài liệu nghiên cứu đang untracked. Không dùng `git add -A`.

**Dừng và báo lại** nếu một điều kiện kiểm tra không đạt. Không tự sửa điều kiện để đi tiếp.

## 2. Ba điểm dễ sai

1. **`core.autocrlf` đang là `true`.** `git restore` thông thường sẽ đổi XML từ LF sang CRLF, làm lệch `.gz` và mã trong `index.xml`. Phải dùng đúng lệnh ở Bước 2 và kiểm hash.
2. **`temp/fix52/genseed` ghi lại cả `rollback_text.sql`.** File rollback hiện tại khớp với chữ đang có trong DB. Phải sao lưu và chạy nó **trước khi** sửa JSON hoặc chạy `genseed`.
3. **JSON được nhúng vào tool lúc build.** Sửa JSON xong phải build lại `bin/patch_item_text.exe`, nếu không tool sẽ ghi bản dịch cũ.

## 3. Các bước

### Bước 1: Sao lưu

Tạo thư mục mới `temp/backups/fix52b_<yyyyMMdd_HHmm>/`. Không đụng tới `phase1_20261224/`. Nội dung:

- `db/full.dump` (`pg_dump -Fc`) và `db/text_tables.sql` (4 bảng `skill`, `buff`, `quest`, `npc`). Lấy bằng `docker cp`, không pipe qua PowerShell.
- 2 SWF và toàn bộ `frontend/h5/data/`.
- Bản sao `fix52_translations.json`, file seed, và `temp/fix52/rollback_text.sql` (đổi tên thành `rollback_v1.sql`).
- `sha256.csv` và mã commit hiện tại.

**Kiểm tra:** `git status --short` không có file tracked nào đang sửa. Hash bản sao khớp file gốc. `pg_restore -l` đọc được bản dump. Mã băm 4 bảng trong DB đúng với cột "V1" ở Bước 3; không đúng thì dừng, vì có người đã sửa dữ liệu.

### Bước 2: Khôi phục client về `030a9ae1`

```powershell
$files = @(
  'frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027',
  'frontend/s/res/73d7c51b6d3b9dd6252ba98408212f90',
  'frontend/h5/data/skill.xml','frontend/h5/data/skill.xml.gz',
  'frontend/h5/data/buff.xml','frontend/h5/data/buff.xml.gz',
  'frontend/h5/data/quest.xml','frontend/h5/data/quest.xml.gz',
  'frontend/h5/data/npc.xml','frontend/h5/data/npc.xml.gz',
  'frontend/h5/data/index.xml','frontend/h5/data/index.xml.gz'
)
git -c core.autocrlf=false restore --source=030a9ae1 --worktree -- $files
```

Lệnh này chỉ đổi file trên đĩa, không đổi lịch sử.

**Kiểm tra:**

- 10 file H5 có hash trùng với bản trong `temp/backups/phase1_20261224/h5_data/`.
- Hai SWF có SHA-256 đúng như sau. **Không** lấy SWF từ `phase1_20261224`, vì bản đó chưa có Task 2.

| File | SHA-256 tại `030a9ae1` |
|---|---|
| `sv/6a41a5ba...` | `6fcf7a722c9feff83626cb6de4bf22421cba5bb621097f67e1bda36b68adb633` |
| `res/73d7c51b...` | `98659bbd4ca0f6ad34788225088c142c5491a1f72d381aaeff7e03c7eac2a382` |

### Bước 3: Rollback chữ trong DB

File rollback không có `begin`/`commit`, nên phải chạy với `--single-transaction`:

```powershell
docker cp temp/fix52/rollback_text.sql supabase-db:/tmp/fix52_rollback.sql
docker exec supabase-db psql -U postgres -d postgres -v ON_ERROR_STOP=1 --single-transaction -f /tmp/fix52_rollback.sql
```

**Kiểm tra:** đủ 149 lệnh báo `UPDATE 1`, và mã băm 4 bảng trở về cột "Gốc":

| Bảng | Số dòng | V1 (trước rollback) | Gốc (sau rollback) |
|---|---:|---|---|
| `data_tbl_skill` | 4934 | `520735bc22ceb6b8ea4b5a30721a290d` | `948a92277fc9a5bd964aaf6d699bb593` |
| `data_tbl_buff` | 3218 | `b1c7e557348f17d724ed753d08e9f386` | `ff22104a3c433d001a9f4418234fdefd` |
| `data_tbl_quest` | 5532 | `5614ae2895a083198d4f68bd1e3e1645` | `c4086c0f6ccb9cea01174b2b8f7ec91a` |
| `data_tbl_npc` | 2015 | `b5f52575c9d711a6e8b69511cabc8dee` | `91ba17d78c0b3acde59770696a0546dd` |

```sql
select count(*), md5(string_agg(md5(to_jsonb(t)::text), '' order by id)) from data.data_tbl_skill t;
```

Không khởi động lại server ở giữa quy trình. Server giữ dữ liệu tĩnh trong bộ nhớ, nên người chơi không thấy trạng thái tạm này.

### Bước 4: Sửa bản dịch

Sửa trong `fix52_translations.json`, đúng **22 trường**. Mỗi trường sửa cả `new_db`, `new_flash`, `new_h5`. Không đụng `old_*`, `client_only`, `flash_target`. Giữ nguyên ký tự xuống dòng riêng của từng bản: 26 trường có `new_flash` dùng `\n` trong khi `new_db` dùng `\r`, gồm skill `3774`.

**Nhóm A: 10 trường, sửa bắt buộc**

| Trường | Thay | Bằng |
|---|---|---|
| quest `5094`, `5095` `start_text` | `Mới, Xuân, Tiết, Như, Ý` | `Mới, Vạn, Sự, Như, Ý` |
| quest `4596`, `4597` `start_text` | `Sứ Giả Sự Kiện đổi` | `Sứ Giả Sự Kiện Tết đổi` |
| quest `14501` `start_text` | `Hướng Dẫn Tân Thủ` | `Tân Thủ Sứ` |
| buff `2805` `name` | `Giọng Hát Hay VPT` | `Ma Lực Âm Nhạc` |
| skill `3774` `description` | `Anh Vũ Tiên Cảnh` | `Anh Vũ Cảnh` |
| skill `4956` `info` | xem bên dưới | xem bên dưới |
| quest `50300` `info` | `Ngọc Vinh Dự`; `Quả Nguyên Tố` | `Ngọc Vinh Quang`; `Nguyên Tố Quả Thực` |
| quest `50301` `info` | `Túi Chìa Khóa`; `Thuốc Tinh Lực`; `Nội Đan Huyền Thú`; `Lông Chúc Phúc` | `Túi Quà Chìa Khóa`; `Dược Thủy Sức Sống`; `Nội Đơn Huyền Thú`; `Lông Vũ Chúc Phúc` |

Chữ "Xuân, Tiết" trong `4596` và `4597` là **đúng**, giữ nguyên ở cả `name`, `info`, `start_text`. Không đổi số lượng vật phẩm.

Skill `4956`, toàn văn mới (4 dòng, nối bằng `\r` như hiện tại):

```text
Đàn cá cấp 1 phân bố ở [Lê Dương Bắc], có thể câu [Cá Bống] và [Cá Chạch]
Đàn cá cấp 2 phân bố ở [Lê Dương Bắc], có thể câu [Cá Trê] và [Lươn]
Đàn cá cấp 3 phân bố ở [Lê Dương Bắc], có thể câu [Cá Đổng Quéo] và [Cá Bơn]
Đàn cá cấp 4 phân bố ở [Lê Dương Bắc], có thể câu [Cá Trích] và [Cá Hồi]
```

**Nhóm B: 7 trường, câu thay thế cho skill lạc đề**

Skill `6432`, `6433`, `6434`, `6435`, `6437`, `6438`, `6439`, trường `description`:

`Kỹ năng đặc biệt dùng trong chiến trường công thành.`

Đây là câu do người dùng duyệt, không có trong nguồn chính thức. Sửa `note` tương ứng nếu có.

**Nhóm C: 5 trường, chỉ áp dụng nếu trận đấu không đổi**

| Trường `description` | Câu mới |
|---|---|
| buff `2332` | `Tăng 5% phòng thủ vật lý và phòng thủ ma pháp cho nhân vật.` |
| buff `2333` | `Tăng 7% phòng thủ vật lý và phòng thủ ma pháp cho nhân vật.` |
| buff `2334` | `Tăng 10% phòng thủ vật lý và phòng thủ ma pháp cho nhân vật.` |
| skill `6398` | `Tăng tốc độ và tấn công, có xác suất khiến kẻ địch chịu thêm sát thương.` |
| skill `6424` | `Gây 6 đòn sát thương ma pháp quần thể, mỗi đòn 80%.` |

**Kiểm tra:** so JSON mới với bản sao lưu theo `table` + `id` + `field`. Đúng 22 mục thay đổi, tổng vẫn là 163 mục, 14 mục `client_only`.

### Bước 5: So sánh trận đấu

```powershell
$env:GOARCH = 'amd64'; $env:CGO_ENABLED = '1'
go test -count=1 -v -run TestFix52CombatInvariance ./internal/application/combat
```

Phải thấy `COMBAT_INVARIANCE_OK skills=4934 buffs=6436 diffs=0`. Kết quả `SKIP` là **không đạt**. Không tạo lại `temp/fix52/combat_tables.json`: file này phải là dữ liệu gốc trước `FIX_52`.

**Nếu có câu làm lệch kết quả** (nhóm B hoặc C):

1. Trả `new_db` của riêng câu đó về bản dịch cũ trong bản sao lưu. Bản cũ đã được xác nhận là 0 khác biệt.
2. Giữ câu mới ở `new_flash` và `new_h5`, để người chơi vẫn thấy câu mới.
3. **Không** đặt `client_only: true`. Cờ đó làm DB giữ lại chữ Trung và làm sai số đếm trong test.
4. Chạy lại cho tới khi 0 khác biệt, rồi ghi các câu này vào RESULT.

Câu thuộc nhóm A mà làm lệch thì dừng và báo lại.

### Bước 6: Tạo và chạy seed 2 lần

1. Chạy `go run ./temp/fix52/genseed` từ `d:\MCG` để tạo lại seed và file rollback mới.
2. So seed mới với bản cũ: chỉ các dòng thuộc 22 trường được khác. Seed vẫn có 149 lệnh `update`, có `begin`/`commit`, UTF-8 không BOM, không có `insert`, `delete`.
3. Chạy lần 1 bằng `docker cp` + `psql -v ON_ERROR_STOP=1 -f`: đủ 149 `UPDATE 1`. Lưu mã băm 4 bảng.
4. Chạy lần 2: đủ 149 `UPDATE 0`, mã băm giống hệt lần 1.
5. Số dòng 4 bảng không đổi. Mã băm `data_tbl_npc` phải đúng cột "V1", vì bảng này không có câu nào sửa.
6. Truy vấn lại 22 trường trong DB và so với `new_db`.
7. Thử file rollback mới trong `begin; ... rollback;`: mã băm phải về cột "Gốc".

`auto_apply_seeds.txt` đã có dòng của seed này. Không thêm lần nữa.

### Bước 7: Build và chạy tool 2 lần

```powershell
go build -o bin/patch_item_text.exe ./scripts/patch_item_text
bin/patch_item_text.exe -root .
```

**Kiểm tra:**

- Lần 2: hash cả 12 file giống hệt lần 1.
- XML vẫn dùng LF, `.gz` giải nén trùng `.xml`, mã trong `index.xml` đúng.
- So XML với `phase1_20261224`: vẫn đúng 98 dòng skill, 10 buff, 22 nhiệm vụ, 1 NPC thay đổi; không có thuộc tính nào ngoài danh sách.
- Tên 4 túi `5187`, `5188`, `5193`, `5194` trên Flash vẫn đúng như Task 2.
- Đọc lại 22 trường trong SWF và XML. Không còn các tên cũ của nhóm A tại đúng những trường đó.

### Bước 8: `gofmt`, tài liệu

1. Chạy `gofmt -w` cho đúng 2 file ở mục 1. Không format file khác.
2. `docs/CHANGELOG_FIXES.md`: xóa dòng trống trước mục `FIX_52` để bảng liền nhau, và bổ sung ngắn vào chính mục đó rằng đã chỉnh 22 trường sau nghiệm thu.
3. `docs/FIX_52_*.md`: sửa đoạn 4 nhiệm vụ đổi chữ (thêm `2065` Vạn, `1854` Sự trong bộ chữ của `5094`/`5095`), sửa đoạn 7 skill lạc đề, và liệt kê câu nào chỉ sửa ở client nếu có.

### Bước 9: Test

Các lệnh dưới đây độc lập, nên chạy song song thành 2–3 nhóm. Lưu log vào `logs/build_test_fix52b_<ngày>.log`.

- `go vet ./...`
- `go build -o bin/gameserver.exe ./cmd/gameserver`
- `go test -p 4 -count=1 ./...`
- `go test -race -count=1 ./internal/application/combat ./scripts/patch_item_text`

Sau đó khởi động lại `mcgame-server` để nạp chữ mới. Nếu người dùng đang test trong game thì báo trước khi khởi động lại. Kiểm log: nạp đủ dữ liệu, không có lỗi mới.

### Bước 10: Commit mới

1. `git add` đúng từng file trong mục 1. Xem lại `git diff --cached --stat` trước khi commit.
2. Tạo **một** commit mới: `fix(i18n): FIX_52 align translated names with game data after review`.
3. Kiểm tra sau commit:
   - `git log --oneline 1331adad..HEAD` có đúng 5 commit, 4 mã đầu không đổi.
   - `git show HEAD:<file> | gofmt -l` không báo gì cho 2 file ở mục 1.
   - `origin/main` vẫn ở `1331adad`.
   - `git status --short` chỉ còn `.handoff/` và 2 tài liệu nghiên cứu.

## 4. Nếu hỏng giữa chừng

- **Client:** chép lại 12 file từ bản sao lưu ở Bước 1, kiểm hash.
- **DB:** nếu đã rollback mà chưa chạy seed mới, chạy seed cũ trong bản sao lưu để về V1. Nếu đã chạy seed mới, chạy file rollback mới trước, rồi chạy seed cũ. Mã băm phải về cột "V1".
- **JSON, seed:** chép lại từ bản sao lưu.

## 5. Cập nhật `.handoff/RESULT.md`

Thêm mục "Chỉnh câu chữ sau nghiệm thu" ở đầu file và giữ nội dung cũ, trừ các dòng cần sửa ở §7:

1. Đường dẫn bản sao lưu, mã commit mới, đường dẫn log.
2. Bảng 22 trường: ID, câu cũ, câu mới, có trong DB hay chỉ ở client.
3. Kết quả so sánh trận đấu, seed 2 lần, tool 2 lần, thử rollback, kèm mã băm mới của 4 bảng.
4. Kết quả từng lệnh test.
5. Sửa bảng §7 cho khớp câu mới.
6. Bảng 9 mục test trong game vẫn ghi `CHƯA KIỂM`, trừ mục người dùng đã xác nhận.

## 6. Tiêu chí nghiệm thu

- [ ] Có bản sao lưu mới, tạo trước mọi thay đổi, hash khớp.
- [ ] Đúng 22 trường thay đổi ở client; DB khớp `new_db`.
- [ ] So sánh trận đấu: 0 khác biệt, không bị bỏ qua.
- [ ] Seed và tool chạy lần 2 không sinh thay đổi.
- [ ] `go vet`, `go build`, `go test`, `-race` đạt; `gofmt` sạch cho 2 file.
- [ ] Một commit mới, 4 commit cũ giữ nguyên mã, chưa push.
- [ ] `RESULT.md` đã cập nhật và đã dừng chờ nghiệm thu.
