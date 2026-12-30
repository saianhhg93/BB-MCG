# REVIEW `FIX_86`: event Tết 2027

**Kết luận: NEED REVISION** (một lượt sửa nhỏ, `FIX_86_R1`)

- Phạm vi: `8d9cb47d..ab2d9d95` (4 commit, 29 file), đối chiếu `TASK_FIX86.md`. Ngày 28/12/2026.
- **Phần A đạt**, có thể đưa về bản gốc riêng.
- Phần B đạt về logic, thiếu một test. Phần C phải sửa R1 và R2. Phần D sửa một câu.
- **R1 do chính TASK gây ra:** mục C.4 của Claude yêu cầu trừ đồ trước khi trừ lượt. Gemini làm đúng theo đó. Thứ tự mới ở mục 1 thay cho C.4.

## 1. Phải sửa

### R1. Mất đồ khi DB lỗi ở bước trừ lượt

`internal/application/festival/service.go`, `executeClaim`.

Hiện tại: trừ đồ, rồi gọi `ConsumeDailyUse`, lỗi thì `Undo`. Xoá một chồng chỉ ghi vào cache, nhưng `Undo` tạo lại chồng đó bằng lệnh ghi **thẳng xuống DB**. DB đang lỗi thì `Undo` cũng lỗi. Code bỏ qua lỗi này (`_ = ledger.Undo(ctx)`).

**Đã chạy thử** với repo giả cho cả bộ đếm và `Create` cùng lỗi: 100 kẹo còn **0**, log không ghi việc mất đồ. Chữ cũng bị nếu trừ hết cả chồng.

**Thứ tự mới:**

1. Kiểm thời gian, map, cấp. **Đếm** đủ đồ trong túi nhiệm vụ, chưa trừ.
2. `Room`. Chữ và kẹo ở túi nhiệm vụ nên trừ trước không giúp có thêm chỗ ở túi thường.
3. `ConsumeDailyUse`. Lỗi hoặc hết lượt thì dừng. Chưa đụng vào đồ nên không cần `Undo`.
4. `Give`, rồi `Take`, rồi tiền, EXP và `Update`.
5. `SavePlayer`.

Lỗi ở bước 4: `Undo` và cộng lại lượt như hiện nay. Nếu `Undo` lỗi, ghi log `Error` kèm mã nhân vật, loại quà, mã vật phẩm và số lượng để bù tay.

🔴 Test:
- Bộ đếm lỗi và `Create` cũng lỗi: đủ 100 kẹo, đủ chữ.
- Hết lượt, túi đầy, bộ đếm lỗi: **ID và số lượng** của mọi chồng không đổi.
- `Take` lỗi: túi quà vừa trao bị thu lại, lượt được cộng lại.
- `Undo` lỗi: có log đủ thông tin.

### R2. Hoàn đồ xong không báo client

`Undo` tạo lại vật phẩm với **ID mới**, vì `ItemRepository.Create` luôn lấy ID từ DB. `execTetClaimScript` khi gặp lỗi chỉ gửi câu báo, không gửi thay đổi của túi.

**Đã chạy thử:** đổi chữ lần thứ 6 trong ngày bị từ chối, hai chồng chữ đổi ID từ 1, 2 thành 4, 5. Client vẫn giữ ID cũ. Mình chưa thử trên client xem hậu quả hiện ra thế nào.

Test hiện tại không thấy lỗi vì repo giả trong `mocks_fix86_test.go` giữ nguyên ID cũ khi tạo lại.

**Sửa:**
- R1 đã loại trường hợp hết lượt, túi đầy và lỗi bộ đếm.
- Với lỗi ở bước 4, trả `Ledger` kèm lỗi để handler gọi `SendLedger`, như `FinishQuest` làm với `ExtractRollbackLedger`.
- Sửa `Create` của repo giả để luôn cấp ID mới.

### R3. `gofmt`

4 file chưa định dạng: `festival/config.go`, `festival/mocks_fix86_test.go`, `combat/tet_drops_fix86_test.go`, `npc/tet_envoy_fix86_test.go`. TASK mục 4 yêu cầu sạch. Không amend không phải lý do để lại: thêm commit mới là được. Dòng `FIX_86` trong `CHANGELOG_FIXES.md` ghi "`gofmt` OK" là sai, sửa lại sau khi đã sạch.

### R4. Thiếu test cho cờ dã ngoại

Test hiện có chỉ gọi hàm `isWildEncounterEligibleMap`. **Đã chạy thử:** xoá dòng gán cờ ở `encounters.go:309` thì event không rơi đồ nào, mà test của `h/combat` và `app/combat` vẫn đạt. Thêm hai test đi qua handler thật:
- Gặp quái ngẫu nhiên ở map 40: trận có cờ.
- `HitNpc` do client gửi mã quái: trận không có cờ.

### Dọn thêm

`rules.go`: bỏ nhánh `Format("02/01/2027")`. Đây không phải mẫu ngày hợp lệ của Go và sẽ in sai nếu chạy tới.

## 2. Đã kiểm và đạt

| Phần | Kết quả |
|---|---|
| A | Khoá đủ 12 mã ở cả ba hàm service, cả nhân vật đang nhận dở. 5417 và nhiệm vụ ngày vẫn chạy |
| B | Gọi riêng sau `ApplyItemDrops`, không nhân hệ số, loại người chết và thiếu cấp, đồ khoá vào túi nhiệm vụ. Theo code, cờ chỉ gán ở một chỗ |
| B | 40 map có quái và `t = 1` đều là map ngoài, trừ 525 đã loại |
| C | Khoá đếm lì xì theo mã đợt riêng, chung cho bốn mức. Ngày đếm theo giờ Việt Nam, không có chỗ nào dọn dòng cũ |
| C | Không khoá lồng nhau. Kiểm map 9 ở mỗi lần bấm. EXP và mức cấp khớp DB |
| C | Ngoài event, NPC 243 đi tiếp đường cũ |
| Phạm vi | Không có migration, seed, `.as`, SWF, H5, `quietMethods` |

## 3. Kiểm chạy độc lập

| Lệnh | Kết quả |
|---|---|
| `go vet ./...`, `go test ./...` | Đạt |
| `-race`: `festival`, `combat`, `quest`, `h/npc`, `h/quest`, `h/combat` | Đạt |
| Test DB thật, hai lượt | Đạt cả hai. Sau đó: 2 nhân vật, 0 dòng khoá âm, 0 tài khoản `fix86*` |
| `gofmt` trên file của `FIX_86` | 4 file chưa sạch (R3) |

Chưa chạy lại `-race` cho `app/item`: gói này không đổi trong `FIX_86`. Chưa bấm thử trên Flash và H5.

## 4. Cách nộp lại

- Thêm commit mới trên `ab2d9d95`, không amend, không push. Báo cáo: `.handoff/RESULT_FIX86_R1.md`.
- Sửa mục 4 của `docs/memory/tet-event.md` theo thứ tự mới.
- Chạy lại mục 4 của `TASK_FIX86.md`, rồi rebuild `mcgame-server`.
- Chơi thử sau khi `FIX_86_R1` được PASS.
