# TASK: Đợt 1 — `FIX_52`: ẩn cánh, tên 4 túi phù văn, chữ Trung còn sót

**Người thực thi:** Gemini. **Trạng thái:** đã được người dùng duyệt ngày 2026-12-24.

**Thứ tự bắt buộc:** Bước 0 (sao lưu) → Task 1 → Task 2 → Task 3 → Kiểm tra tổng → Bàn giao. Task trước chưa đạt thì không sang task sau.

**Kết thúc:** viết `.handoff/RESULT.md` rồi dừng chờ nghiệm thu. **Không `git push`.**

## 1. Phạm vi

### Được sửa

| Task | File |
|---|---|
| 1 | `internal/application/item/`, `internal/application/scene/service.go`, `internal/presentation/rtmp/handlers/{item,wing,dress,auth}/`, `internal/infrastructure/rtmp/dispatcher.go`, test đi kèm |
| 2 | `scripts/patch_item_text/`, `frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027` |
| 3 | `scripts/patch_item_text/`, `supabase/seeds/zzz_fix52_remaining_chinese_text.sql` (mới), `supabase/seeds/auto_apply_seeds.txt`, `frontend/s/sv/6a41...`, `frontend/s/res/73d7c51b6d3b9dd6252ba98408212f90`, `frontend/h5/data/*.xml` và `.gz` |
| Chung | `docs/FIX_52_*.md` (mới), `docs/memory/*.md` liên quan, `docs/PROJECT_KNOWLEDGE_BASE.md` (chỉ thêm link), `docs/CHANGELOG_FIXES.md`, `.handoff/RESULT.md`, `temp/`, `logs/`, `bin/` |

### Cấm

- `git push`, `git reset --hard`, `git clean`, `git stash`, `make game reset`.
- Sửa file `.as`, migration cũ, seed cũ, hoặc `frontend/h5/assets/`.
- Sửa cân bằng trận, phần thưởng túi, activity ID, tiền tệ.
- Làm các mục đã hoãn trong `.handoff/REVIEW.md`: `P1-01`, `P1-03`, `P1-04`, Phase 2, Phase 3, sự kiện Giáng Sinh. Đặc biệt, **không gỡ `skillLearnByClient` khỏi `ws_notify_rpcs.go`**.
- In mật khẩu hoặc nội dung `docker/.env`.

### Quy tắc chung

- Tuân thủ `CLAUDE.md`: tool viết bằng Go, không comment trong thân file `.go` (chỉ ghi chú đầu file), file mới dưới 300 dòng.
- Commit local sau mỗi task đã đạt, chỉ `git add` đúng file của task. Không dùng `git add -A`. Không commit `.handoff/`, `temp/` và 2 tài liệu nghiên cứu đang untracked.
- Gặp điều trái với file này thì tin code và dữ liệu thật, rồi ghi khác biệt vào RESULT.
- Không ghi "đã test trên Flash/H5" nếu chưa thật sự mở game. Việc chưa làm được ghi `CHƯA KIỂM`.

## 2. Bước 0: Sao lưu

SWF và XML không nằm trong git. **Chưa có bản sao lưu đã kiểm hash thì không được sửa bất kỳ file nào.**

Chạy trong PowerShell tại `d:\MCG`:

```powershell
$ErrorActionPreference = 'Stop'
$bk = "temp/backups/phase1_$(Get-Date -Format yyyyMMdd)"
if (Test-Path $bk) { throw "Da co $bk. Khong ghi de ban sao luu goc." }
New-Item -ItemType Directory -Force "$bk/db","$bk/flash/sv","$bk/flash/res","$bk/h5_data" | Out-Null

git rev-parse HEAD | Out-File -Encoding utf8 "$bk/git_head.txt"
git status --short | Out-File -Encoding utf8 "$bk/git_status.txt"

docker exec supabase-db pg_dump -U postgres -d postgres -Fc -f /tmp/phase1_full.dump
if ($LASTEXITCODE) { throw 'pg_dump full loi' }
docker exec supabase-db pg_restore -l /tmp/phase1_full.dump | Out-File -Encoding utf8 "$bk/db/full_toc.txt"
if ($LASTEXITCODE) { throw 'ban dump khong doc duoc' }
docker exec supabase-db pg_dump -U postgres -d postgres --data-only --encoding=UTF8 -t data.data_tbl_skill -t data.data_tbl_buff -t data.data_tbl_quest -t data.data_tbl_npc -f /tmp/phase1_text.sql
if ($LASTEXITCODE) { throw 'pg_dump 4 bang loi' }
docker cp supabase-db:/tmp/phase1_full.dump "$bk/db/full.dump"
if ($LASTEXITCODE) { throw 'docker cp loi' }
docker cp supabase-db:/tmp/phase1_text.sql "$bk/db/text_tables.sql"
if ($LASTEXITCODE) { throw 'docker cp loi' }
docker exec supabase-db rm -f /tmp/phase1_full.dump /tmp/phase1_text.sql

Copy-Item frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027 "$bk/flash/sv/"
Copy-Item frontend/s/res/73d7c51b6d3b9dd6252ba98408212f90 "$bk/flash/res/"
Copy-Item frontend/h5/data/* "$bk/h5_data/" -Recurse

Get-ChildItem $bk -Recurse -File | Get-FileHash -Algorithm SHA256 | Select-Object Hash,Path | Export-Csv -NoTypeInformation -Encoding UTF8 "$bk/sha256.csv"
```

**Điều kiện đạt:**

- [ ] `full.dump` và `text_tables.sql` có dung lượng lớn hơn 0; `full_toc.txt` có các bảng `player` và `data`.
- [ ] Hash của 2 SWF và mọi file `h5_data` trong bản sao lưu trùng với file gốc.
- [ ] `git check-ignore temp/backups/x` xác nhận thư mục được bỏ qua. Bản dump chứa dữ liệu tài khoản, không được đưa ra ngoài.

Không dùng `scripts/backup_db.ps1` cho bước này, vì script tự xóa bản cũ khi có quá 7 bản.

**Lấy mốc trước khi sửa:** chạy `go vet ./...` và `go test -p 4 -count=1 ./...`, lưu vào `logs/fix52_baseline.log`. Test đã hỏng từ trước phải được ghi lại để không tính nhầm.

## 3. Task 1: Ẩn/hiện cánh (`setWingHide`)

### Hiện trạng

- **Flash:** `CharactorPanel.as:4169` gọi `setWingHide(selected:Boolean)` kiểu **Responder**. `onSetWingHide` coi `-1` là thất bại; giá trị khác được lưu vào `GLOBAL_SETTING["wingHide"]`.
- **H5:** gọi bằng `net.call('setWingHide', [...])` và chờ `_result`; `-1` cũng là thất bại. Sau đó H5 gọi `updateSetting('wingHide', value)`.
- **Server:** chưa đăng ký RPC này. Mẫu để theo là `SetDressHide` (`handlers/item/misc.go:112`).

### Yêu cầu

1. **Lưu cờ `wingHide`** trong `interfaceData`, cùng chỗ và cùng cách với `dressHide` (`PMProcessData` + `settingsRepo.Upsert`). Không cần migration.
   - Giữ nguyên mọi key khác khi ghi, nhất là `dressHide`.
   - Thêm `"wingHide": 0` vào `defaultInterfaceSettings()` trong `handlers/auth/settings.go`.
   - Khi đọc, chấp nhận `bool`, số và giá trị trống. H5 có thể ghi kiểu `bool` qua `updateSetting`. Dùng chung phần đọc với `DressHiddenFromSettings`, không chép lại cả khối `switch`.
2. **RPC `setWingHide`:**
   - Đăng ký cạnh `setDressHide` trong `handlers/item/handler.go`. Code mới đặt ở `handlers/item/wing_hide.go`.
   - Nhận `bool`, `float64`, `int`. Trả về `bool` trạng thái mới.
   - Lỗi nghiệp vụ hoặc lưu thất bại: trả `-1` để client bỏ dấu tích, và ghi log.
   - Thêm giới hạn **400ms** trong `dispatcher.go`. Không dùng 1100ms như `setDressHide`: H5 cho bấm lại sau 500ms, giới hạn dài hơn sẽ chặn nhầm (lỗi tương tự đã gặp ở `FIX_41`).
   - **Không** thêm vào `ws_notify_rpcs.go`: H5 cần `_result`.
   - Không thêm vào `quietMethods` khi người dùng chưa xác nhận.
3. **Đẩy ngoại hình ngay sau khi lưu**, cho chính người chơi và người cùng map, bằng `sendAppearanceCallbackToSelfAndScene`:
   - Ẩn: `onWingOff` với `{"cid": id}`.
   - Hiện: `onWingOn` với `{"cid": id, "resCode": mã}`, chỉ khi đang mặc cánh có mã hợp lệ. `resCode` là `int64`.
4. **Áp cờ ở mọi nơi gửi ngoại hình.** Viết một hàm dùng chung trong `internal/application/item/wing_visibility.go`; `appearance.go` đã dài 407 dòng nên không thêm vào đó.

   | Nơi | Việc cần làm |
   |---|---|
   | `application/item/appearance.go:124` `ResolveBattleAppearance` | Ẩn cánh trong trận |
   | `application/scene/service.go:343` | Ẩn cánh với người khác khi vào map |
   | `handlers/auth/login_payload.go:134-136` | Dùng `effectiveInterfaceSettings` như `dressHide` |
   | `handlers/item/appearance.go:32,96` | Mặc cánh khi đang ẩn thì không gửi `onWingOn` |
   | `handlers/wing/outcome.go:66,115` `broadcastWingOn` | Nâng cấp hoặc nhuộm cánh khi đang ẩn thì không làm cánh hiện lại |
   | `handlers/dress/fake.go:106` | Giữ nhất quán |

   Rà lại bằng `grep -rn "BuildCharacterAppearance\|WingResCode\|onWingOn" internal`, vì danh sách trên có thể thiếu.
5. **Chỉ ẩn hình.** Không đổi chỉ số, lông vũ, kỹ năng, ô trang bị hay bảng cải tạo cánh. Không đặt việc ẩn bên trong `BuildCharacterAppearance` hoặc `WingAppearanceResCode`, vì bảng cánh cần mã thật.

### Test tự động

Test phải kiểm được các trường hợp:

- [ ] Ẩn rồi hiện: đúng giá trị trả về, đúng callback và payload, cho cả người bấm và người cùng map.
- [ ] Không mặc cánh: lưu được cờ, không gửi `onWingOn`.
- [ ] Đổi `wingHide` không làm mất `dressHide`, và ngược lại.
- [ ] Cờ kiểu `true`, `1`, `1.0`, `0`, trống đều đọc đúng.
- [ ] Lưu thất bại trả `-1`, không gửi callback.
- [ ] Đăng nhập, vào map và vào trận đều có `wingResCode = 0` khi ẩn.
- [ ] Mặc, nâng cấp, nhuộm cánh khi đang ẩn không gửi `onWingOn`.
- [ ] Chỉ số nhân vật trước và sau khi ẩn bằng nhau.
- [ ] `setWingHide` không nằm trong danh sách notify của WebSocket.

## 4. Task 2: Tên 4 túi phù văn trên Flash

### Hiện trạng

DB, H5, Lezi và bản Việt Nam đều thống nhất. Chỉ Flash cục bộ bị đảo:

| ID | Flash đang hiện | Tên đúng |
|---:|---|---|
| `5187` | Túi Quà Phù Văn Tăng Sát Thương MP Tím | Túi Quà Phù Văn Giảm STVL Tím |
| `5188` | Túi Quà Phù Văn Giảm Sát Thương VL Tím | Túi Quà Phù Văn Tăng STMP Tím |
| `5193` | Túi Quà Phù Văn Tăng Sát Thương MP Tím (Pet) | Túi Quà Phù Văn Giảm STVL Tím (Pet) |
| `5194` | Túi Quà Phù Văn Giảm Sát Thương VL Tím (Pet) | Túi Quà Phù Văn Tăng STMP Tím (Pet) |

### Cách làm

1. Mở rộng `scripts/patch_item_text`, đặt phần mới trong file riêng. Tên nằm ở SWF chính (`frontend/s/sv/6a41...`); mỗi tên có đúng một mục trong bảng chuỗi.
2. **Sửa theo ID, không thay chuỗi toàn cục.** Dùng cơ chế `editTables` trong `rows.go`, theo mẫu `setHandbookSkill`: tìm đúng dòng vật phẩm có ID đó, kiểm tên hiện tại, rồi đổi giá trị `name`.
   - Danh sách `phrases` thay theo chuỗi con. Tên không có "(Pet)" nằm gọn trong tên có "(Pet)", nên dùng `phrases` sẽ sửa nhầm.
   - Tên hiện tại không phải tên cũ cũng không phải tên đúng thì dừng, không ghi gì.
3. Kiểm mô tả của 4 ID trong `frontend/s/res/73d7...`. Nếu mô tả cũng bị đảo thì sửa theo DB; nếu đã đúng thì không đụng tới.
4. Ghi file theo cách sẵn có của tool: tính xong toàn bộ rồi mới ghi.

### Điều kiện đạt

- [ ] Đọc lại SWF sau khi ghi: 4 ID có tên trùng DB.
- [ ] So sánh toàn bộ bảng vật phẩm trước và sau: đúng 4 dòng đổi, chỉ ở trường `name` (thêm `description` nếu bước 3 cần).
- [ ] Các bảng khác của `GameData` không đổi.
- [ ] Chạy tool lần 2: hash file không đổi.
- [ ] `go test ./scripts/patch_item_text/...` đạt, có test cho trường hợp tên lạ.

### Không sửa phần thưởng

Trong `data_tbl_item_award`, cả 4 túi đang dùng **phần thưởng mặc định của nhóm 8** (nguyên liệu, bảo thạch, kim cương, tẩy tủy đan), không phải phù văn. Đây là vấn đề khác, chưa được duyệt. Ghi lại trong RESULT, không sửa.

## 5. Task 3: Chữ Trung còn sót

### 5.1. Phạm vi dữ liệu

Số liệu đếm ngày 2026-12-24 trong DB; `frontend/h5/data/*.xml` có cùng số dòng.

| Bảng | Cột | Số dòng |
|---|---|---:|
| `data_tbl_skill` | `description` | 86 |
| `data_tbl_skill` | `info` | 12 |
| `data_tbl_buff` | `name`, `description` | 10 |
| `data_tbl_quest` | `name` 4, `info` 11, `start_text` 21, `complete_text` 6, `a_script_text` 2 | 23 nhiệm vụ |
| `data_tbl_npc` | `on_service_text` | 1 (NPC `2279`) |

**Không sửa, chỉ liệt kê trong RESULT:**

- `data_tbl_npc.script_off` (192 dòng, là mã script) và `at` (3 dòng, chứa mã sự kiện). Sửa có thể làm hỏng logic.
- `data_tbl_quest.qtest` (1 dòng), trừ khi chứng minh được client có hiển thị.
- Bảng khác: `sceneitem_template` 390, `guide` 45, `skill_type` 11, `mineral_template` 10, `creature` 4, `skill_kind` 4, `quest_loop` 4, `maze` 1, `sceneitem_instance` 1. Ghi rõ cột nào có chữ Trung và client có hiển thị không, để người dùng quyết định sau.

### 5.2. Nguồn bản dịch

Theo thứ tự ưu tiên:

1. **Bản Việt Nam chính thức**, đối chiếu theo **bảng + ID + trường**. Dùng `temp/cn_research/web_data/vpt_client/main_decoded.swf` và `ChFields_decoded.swf`.
2. **Dòng khác trong DB** có cùng câu tiếng Trung gốc và đã được dịch. Tìm qua dữ liệu Lezi trong `temp/cn_research/extracted/lezi_tables/`.
3. **Tự dịch.**

> **Lưu ý quan trọng:** kiểm tra nhanh cho thấy bản Việt Nam **vẫn để nguyên tiếng Trung** ở hầu hết các câu này. 64/86 mô tả skill, toàn bộ 10 buff, 31/44 đoạn văn nhiệm vụ và lời thoại NPC `2279` xuất hiện y hệt trong SWF Việt Nam. Vì vậy phần lớn sẽ phải tự dịch. Không được ghi nguồn là "VPT" nếu không tìm thấy câu tiếng Việt thật ở đúng ID đó.

**Quy tắc dịch:**

- Giữ nguyên số, dấu %, số lượt, số mục tiêu, ID, mã màu, thẻ HTML, ký hiệu `★`, `◆`, xuống dòng.
- Dùng thuật ngữ đang có trong DB: "sát thương vật lý", "sát thương ma pháp", "lượt", "mục tiêu". Tên NPC, map, vật phẩm phải khớp tên trong DB.
- Câu trộn Trung–Việt: chỉ thay phần chữ Trung, giữ phần tiếng Việt.
- Không bịa nội dung. Ví dụ các skill `6432`–`6435`, `6437` có câu mô tả lạc đề (nói về lời tình tứ): dịch sát nghĩa và đánh dấu để người dùng xem.
- `4596`, `4597`, `5094`, `5095` là nhiệm vụ đổi chữ "魔力学堂...". SWF Việt Nam có các câu "Đổi Chữ [Vua Pháp Thuật ...]"; chỉ dùng khi xác nhận đúng ID. Phải kiểm vật phẩm yêu cầu của nhiệm vụ để tên chữ trong câu khớp với vật phẩm thật.

### 5.3. Không được làm thay đổi trận đấu

**Đây là rủi ro lớn nhất của Task 3.** Server đọc hiệu ứng từ chính câu mô tả:

- `resolveDescriptionMultiplier(tpl.Description)` (`application/combat/skill_adapter.go`) lấy hệ số sát thương.
- `cleanSkillText`, `buildBuffSpec`, `describedBuff`, `propsFromText` tìm các cụm như "hấp thu tất cả", "phản xạ", "vô địch".

Một câu dịch đúng nghĩa vẫn có thể làm skill quái hoặc Boss mạnh lên nhiều lần.

**Quy trình bắt buộc:**

1. **Trước khi dịch**, chụp kết quả mà server tính ra cho **mọi** skill và buff: hệ số, loại, số mục tiêu, số đòn, hiệu ứng buff, hồ sơ pet, hiệu ứng mỗi lượt. Bỏ qua trường chữ thuần như `Description`. Lưu JSON vào `temp/fix52/combat_before.json`.
2. Áp bản dịch lên bản sao trong bộ nhớ, chụp lại, so sánh.
3. Với từng dòng:
   - **Không đổi:** đưa vào seed.
   - **Có đổi:** thử câu khác cùng nghĩa. Vẫn đổi thì **giữ nguyên mô tả trong DB**, chỉ sửa chữ trong file client. Flash và H5 đọc mô tả từ file của mình nên người chơi vẫn thấy tiếng Việt.
4. Liệt kê các dòng "chỉ sửa ở client" trong RESULT. Trước khi chọn cách này, kiểm xem server có gửi `description` của skill đó cho client hay không (`internal/domain/skill/skill.go:174`), và ghi lại kết quả.
5. Kết quả sau cùng: `combat_before` và `combat_after` **giống hệt nhau** cho mọi skill và buff.

Viết phần chụp dưới dạng test trong `internal/application/combat/`, để lần sau dùng lại được. Test không được bắt buộc phải có DB; không có DB thì bỏ qua.

### 5.4. Cập nhật DB

Tạo `supabase/seeds/zzz_fix52_remaining_chinese_text.sql`, UTF-8 không BOM, theo mẫu `zzz_fix48_attribute_gear_skills.sql`:

- Bọc trong `begin; ... commit;`.
- Mỗi lệnh `update` xác định theo `id` và kiểm giá trị cũ. Dòng đã bị admin sửa thì không ghi đè.
- Không `insert`, không `delete`, không đổi cột số.
- Thêm `apply zzz_fix52_remaining_chinese_text.sql` vào cuối `supabase/seeds/auto_apply_seeds.txt`.

Trước khi chạy, tạo `temp/fix52/rollback_text.sql` từ dữ liệu hiện tại: chỉ trả lại đúng các dòng và cột sẽ sửa.

Chạy bằng `docker cp` rồi `psql -f`. Không truyền tiếng Việt qua pipe của PowerShell, vì dễ hỏng mã hóa:

```powershell
docker cp supabase/seeds/zzz_fix52_remaining_chinese_text.sql supabase-db:/tmp/fix52.sql
docker exec supabase-db psql -U postgres -d postgres -v ON_ERROR_STOP=1 -f /tmp/fix52.sql
```

**Kiểm tra chạy 2 lần:**

1. Trước lần 1: lưu số dòng và mã băm của 4 bảng.
2. Sau lần 1: số dòng không đổi; chỉ đúng các ID và cột trong danh sách thay đổi.
3. Sau lần 2: mọi lệnh báo `UPDATE 0`, mã băm giống hệt sau lần 1.

Mẫu tính mã băm, dùng cho từng bảng:

```sql
select count(*), md5(string_agg(md5(to_jsonb(t)::text), '' order by id)) from data.data_tbl_skill t;
```

### 5.5. Cập nhật client

1. Mở rộng `scripts/patch_item_text` để sửa cả Flash và H5 từ **một** bảng dịch duy nhất. Nên để bảng dịch trong file dữ liệu cạnh tool, không viết thẳng hàng trăm câu trong file `.go`.
2. **Flash:** mô tả nằm chủ yếu trong `frontend/s/res/73d7...` (ChFields); tên buff và một phần nhiệm vụ còn nằm ở SWF chính. Thay khi **cả mục chuỗi trùng khớp hoàn toàn**, không thay chuỗi con. Mục chuỗi dùng chung với dòng ngoài danh sách thì phải sửa theo dòng, hoặc ghi lại lý do bỏ qua.
3. Có 22 mô tả skill trong DB không khớp nguyên văn với Flash. Tìm theo ID, không đoán.
4. **H5:** sửa `skill.xml`, `buff.xml`, `quest.xml`, `npc.xml`; cập nhật `.gz` và `index.xml` (mã `v` là 12 ký tự đầu của SHA-256) bằng cơ chế sẵn có. Tool hiện chưa xử lý `quest.xml` và `npc.xml`, cần bổ sung.
5. Kiểm `scripts/sync_h5_xml` có ghi đè `skill.xml` từ DB không. Nếu có, các dòng "chỉ sửa ở client" sẽ mất khi chạy lại; ghi cảnh báo này vào `docs/memory/vietnamese-data-sync.md`.

**Điều kiện đạt:**

- [ ] XML đọc được; số dòng và mọi thuộc tính ngoài danh sách không đổi.
- [ ] File `.gz` giải nén trùng file `.xml`; `index.xml` đúng mã.
- [ ] Các trường trong phạm vi 5.1 không còn chữ Trung, trừ dòng có lý do được ghi lại.
- [ ] Chạy tool lần 2: hash mọi file không đổi.
- [ ] Kết quả của Task 2 vẫn còn.

## 6. Kiểm tra tổng

Go trên máy này mặc định là `386`. Dùng `amd64` cho `-race`:

```powershell
$env:GOARCH = 'amd64'; $env:CGO_ENABLED = '1'
go vet ./...
go build -o bin/gameserver.exe ./cmd/gameserver
go build -o bin/patch_item_text.exe ./scripts/patch_item_text
go test -p 4 -count=1 ./...
go test -race -count=1 ./internal/application/item/... ./internal/application/scene/... ./internal/application/combat/... ./internal/presentation/rtmp/handlers/item/... ./internal/presentation/rtmp/handlers/wing/... ./internal/presentation/rtmp/handlers/dress/... ./internal/presentation/rtmp/handlers/auth/... ./internal/infrastructure/rtmp/... ./scripts/patch_item_text/...
gofmt -l internal scripts
```

- Thêm mọi gói khác đã sửa vào lệnh `-race`.
- Lưu toàn bộ log vào `logs/build_test_fix52_<ngày>.log`.
- Có test hỏng thì so với `logs/fix52_baseline.log`. Hỏng do đợt này thì phải sửa. Hỏng từ trước thì ghi lại, không sửa ngoài phạm vi. `gofmt` cũng chỉ sửa file thuộc đợt này.
- Chạy `make game up` để dựng lại server (dữ liệu tĩnh nạp lúc khởi động), rồi kiểm log `mcgame-server` không có lỗi mới.

### Kiểm tra trong game

Làm trên **cả Flash và H5**. nginx cho cache `/s/res/` tới một năm, nên phải xóa cache Flash trước khi xem mô tả. Không mở được client thì ghi `CHƯA KIỂM` và để lại bảng này cho người dùng.

| # | Thao tác | Kết quả mong đợi |
|---:|---|---|
| 1 | Bật rồi tắt "ẩn cánh" | Cánh mất và hiện lại ngay |
| 2 | Nhìn từ nhân vật thứ hai cùng map | Thấy giống người bấm |
| 3 | Ẩn cánh, đổi map, vào trận, đăng nhập lại | Cánh vẫn ẩn, ô tích đúng trạng thái |
| 4 | Ẩn cánh rồi mặc, nâng cấp, nhuộm cánh | Cánh không tự hiện lại |
| 5 | So chỉ số trước và sau khi ẩn | Không đổi |
| 6 | Bật/tắt ẩn thời trang | Vẫn chạy như trước |
| 7 | Flash: xem tên 4 túi `5187`, `5188`, `5193`, `5194` | Trùng bảng ở Task 2 |
| 8 | Xem vài skill, buff, nhiệm vụ đã dịch | Đúng dấu tiếng Việt, không còn chữ Trung |
| 9 | H5: theo dõi console và log server | Không có `method not found`, `unknown txid` |

## 7. Tài liệu

- `docs/FIX_52_WING_HIDE_RUNE_BAGS_AND_CHINESE_TEXT.md`: vấn đề, nguyên nhân, file đã sửa, cách kiểm tra, giới hạn còn lại.
- Cập nhật `docs/memory/wing-and-feather.md`, `docs/memory/vietnamese-data-sync.md`.
- Thêm một mục vào `docs/CHANGELOG_FIXES.md`.
- Vì SWF và XML không nằm trong git, ghi rõ trong `FIX_52`: sau khi triển khai ở máy khác phải chạy `bin/patch_item_text.exe`.

## 8. Rollback

| Phần | Cách làm |
|---|---|
| Code | `git revert` commit của task đó, build lại, `make game up` |
| DB | Chạy `temp/fix52/rollback_text.sql`, rồi khởi động lại server. **Không** khôi phục `full.dump` lên DB đang chạy, vì sẽ mất tiến trình người chơi; chỉ dùng khi DB hỏng và người dùng đồng ý. |
| SWF, XML | Chép lại từ `temp/backups/phase1_<ngày>/`, kiểm hash theo `sha256.csv`, xóa cache client |

Cờ `wingHide` còn trong `interfaceData` sau rollback là vô hại.

**Thử rollback DB trước khi bàn giao:** chạy `rollback_text.sql` trong transaction, xác nhận mã băm 4 bảng trở về như ban đầu, rồi `rollback;`.

## 9. Bàn giao: `.handoff/RESULT.md`

1. Trạng thái từng bước: `ĐẠT`, `ĐẠT MỘT PHẦN` hoặc `KHÔNG ĐẠT`.
2. Đường dẫn bản sao lưu, dung lượng và hash các file chính.
3. File đã sửa và mã commit local của từng task.
4. Kết quả `go vet`, `go build`, `go test`, `-race`, kèm đường dẫn log.
5. Bằng chứng chạy seed 2 lần và thử rollback.
6. Kết quả so sánh trận đấu trước và sau.
7. **Bảng câu tự dịch để người dùng rà soát.** Bắt buộc, đủ mọi câu không có nguồn chính thức:

   | # | Bảng | ID | Tên | Trường | Nguyên văn | Bản dịch | Ghi chú |
   |---:|---|---:|---|---|---|---|---|

   - Gộp các dòng có nguyên văn và bản dịch giống nhau, liệt kê đủ ID.
   - Ghi nguyên văn đầy đủ, không cắt bớt.
   - Đánh dấu câu chưa chắc nghĩa và câu lạc đề.
8. Bảng riêng cho câu lấy từ bản Việt Nam hoặc từ dòng đã dịch sẵn trong DB, kèm vị trí nguồn.
9. Dòng chỉ sửa ở client, dòng bỏ qua, và chữ Trung ngoài phạm vi.
10. Bảng kiểm tra trong game, ghi `ĐẠT` / `LỖI` / `CHƯA KIỂM` cho từng client.
11. `git status --short` và `git log --oneline` từ mốc ban đầu.

## 10. Tiêu chí nghiệm thu

- [ ] Có bản sao lưu đủ DB, 2 SWF và XML H5, tạo trước mọi thay đổi, đã kiểm hash.
- [ ] `setWingHide` chạy đúng ở mọi nơi trong bảng Task 1, không đổi chỉ số.
- [ ] Đúng 4 túi được đổi tên trên Flash; phần thưởng không đổi.
- [ ] Kết quả tính trận trước và sau Task 3 giống hệt nhau.
- [ ] Seed và tool client chạy 2 lần không sinh thay đổi.
- [ ] `go vet`, `go build`, `go test`, `-race` đạt, không có lỗi mới so với mốc ban đầu.
- [ ] Bảng câu tự dịch đầy đủ trong RESULT.
- [ ] Không `git push`, không sửa ngoài phạm vi.
- [ ] Đã dừng chờ nghiệm thu.
