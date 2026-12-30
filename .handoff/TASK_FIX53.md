# TASK FIX_53: Ẩn/hiện cánh, thời trang và popup Cài đặt

**Người thực thi:** Gemini. **Trạng thái:** ĐÃ DUYỆT ngày 24/12/2026, bắt đầu được ngay.
**Phạm vi được duyệt:** toàn bộ Bước 0–5; sửa 3 chỗ trong `frontend/h5/assets/main/index.0323f.js` và tạo lại `.gz`; dựng lại `mcgame-server`; khởi động lại `mcgame-rtmp-edge`; commit cục bộ. **Chưa được `git push`.**
**Nền:** `main` tại `9de8bdcf`. Chỉ tạo commit mới. Không `git push`, không viết lại lịch sử.

## 1. Nguyên nhân đã xác minh

Trong log 24/12, `conn 2` là **Flash** (RTMP, đóng lúc 17:13:16) và `conn 4` là **H5** (WebSocket, mở lúc 17:13:41).

| Lỗi | Nguyên nhân | Bằng chứng |
|---|---|---|
| 1. Popup `[Connection] invalid arguments` | Bấm Lưu khi không còn thay đổi, Flash vẫn gửi `us` với `{}`. `UpdateSettings` coi map rỗng là lỗi. | 17:10:07.411, `conn 2`, `us [{}]`. `UserSystemSetPanel.as:588` luôn gửi `_changeObj`. H5 tự bỏ qua map rỗng (`SettingChanges.take`). |
| 2. Bấm nhanh nút cánh | H5 tự chặn lần gọi cách lần trước dưới 500 ms (+25 ms) nhưng không trả lại dấu tick. Server cũng bỏ lần gọi dưới 400 ms mà không trả lời; lần này chỉ thấy ở Flash. | Bảng giới hạn của bundle: `'setWingHide':0x1f4`. `HideSetting.tick` có hàm xử lý lỗi rỗng. Log: `setWingHide` bị chặn 3 lần, đều ở `conn 2`. |
| 3a. Nút thời trang chỉ ăn 1–2 lần | Server giới hạn `setDressHide` 1100 ms, H5 cho bấm mỗi 525 ms. Lần bị chặn không có trả lời, tick và server lệch nhau. | `conn 4`, 17:13:59–17:14:03: 4 lần `true` được nhận, 4 lần `false` đều `Rate limited`. DB dừng ở `dressHide = 1`. |
| 3b. H5 không vẽ thời trang khi vào game | H5 dựng thân nhân vật chỉ từ `resCode` (`charLook`), không đọc `dressResCode`. Server gửi `resCode` thân gốc và để bộ đồ ở `dressResCode`. Flash tự đổi nên không bị. | H5 vào game lúc `dressHide = 0`, nhân vật đang mặc `1433`, nhưng edge chỉ thấy tải `PC_FEMALE_000006` và cánh. `DynamicItemContainer.as:70-84` là chỗ Flash tự đổi. |
| 3c. Vừa mặc hoặc cởi thời trang, hình không đổi | Server chỉ gửi `onEquipOn/onEquipOff {dressFlag:true}`. Hai callback này **không đổi thân** ở cả hai client; việc đó do `onSetRes`. | Reducer `appearance` trong bundle và pcode `CallBack.onEquipOn/onSetRes` của SWF đang phục vụ. |

File bộ đồ không thiếu: `2060100200043` là `NPC_CRE_200043`, H5 trả HTTP 200 qua cổng 8888.

## 2. Quy tắc

- Tuân theo `CLAUDE.md`: Go cho tool, không sửa `.as`, không comment trong thân `.go`, build bằng `-o bin/<tên>`, file mới dưới 300 dòng.
- Không đổi schema, seed, chỉ số, công thức chiến đấu.
- Không thêm `setWingHide` hoặc `setDressHide` vào `quietMethods` hay `ws_notify_rpcs.go`.
- Không đụng các file chưa track của người dùng: `.handoff/`, `docs/plans/UPGRADE_TO_OFFICIAL_PARITY_PLAN.md`, `docs/research/OFFICIAL_CLIENTS_ANALYSIS.md`.
- Code khác với mô tả ở đây thì dừng phần đó và ghi vào `RESULT.md`, không tự đoán.

## 3. Các bước

### Bước 0: Chuẩn bị

1. Ghi `git rev-parse HEAD` và `git status --short`.
2. Sao lưu `frontend/h5/assets/main/index.0323f.js` và `index.0323f.js.gz` vào `temp/backup_fix53/`, ghi SHA-256.

### Bước 1: `us` rỗng và quyền ghi hai cờ ẩn

File: `internal/presentation/rtmp/handlers/auth/interface_settings.go`

1. `UpdateSettings`: `normalizeSettingsMap` trả `nil` (tham số không phải map) thì vẫn `ErrInvalidArgs`. Map rỗng thì trả `{"success": true}`, không ghi DB.
2. `updateCharacterSettings`: bỏ qua key `dressHide` và `wingHide`. Hai cờ này chỉ do `setDressHide` và `setWingHide` ghi. Sau khi bỏ mà không còn key nào thì trả thành công, không ghi DB.

Lý do: khi tick, cả hai client đã gọi `setDressHide` riêng. Bản `us` gửi sau có thể ghi đè giá trị cũ và không cập nhật hình.

### Bước 2: Giới hạn tần suất

File: `internal/infrastructure/rtmp/dispatcher.go`

- `setDressHide`: 1100 ms → **50 ms**.
- `setWingHide`: 400 ms → **50 ms**.
- Cập nhật `wing_hide_fix52_test.go` theo giá trị mới, thêm `setDressHide`.

Mức 50 ms chỉ để chặn script gửi dồn dập. Người bấm tay không chạm tới.

### Bước 3: Một hàm chung cho hình thời trang

File: `internal/presentation/rtmp/handlers/item/appearance.go`, hoặc file mới `dress_appearance.go`.

Viết `pushDressState(ctx, char)` và dùng ở ba nơi: `SetDressHide`, nhánh thời trang của `sendEquipAppearanceCallbacks`, nhánh thời trang của `sendUnequipAppearanceCallbacks`. Hàm đọc trạng thái **sau khi đã lưu** và gửi cho bản thân cùng người trong map, đúng thứ tự:

| Trạng thái | Callback |
|---|---|
| Đang biến hình | Chỉ `onSetRes` với kết quả `ResolveCharacterResCode` |
| Thời trang đang hiện | `onEquipOn {cid, resCode, ee, ef, star, dressFlag:true}` rồi `onSetRes {id, res}`. `resCode` và `res` cùng là mã đã resolve, kể cả thời trang giả. |
| Đang ẩn, hoặc không mặc | `onEquipOff {cid, resCode, colorCode:0, dressFlag:true}`, rồi `onSetRes {id, res}` với thân gốc. Có vũ khí thì gửi tiếp `onEquipOn {cid, resCode, ee, ef, star, dressFlag:false}`. |

Lưu ý:

- `resCode` trong `onEquipOff` phải khác 0, vì client bỏ qua callback khi bằng 0. Dùng mã bộ đồ vừa cởi hoặc vừa ẩn. Không có bộ đồ nào thì bỏ `onEquipOff`, chỉ gửi `onSetRes`.
- `onEquipOff` đặt `dressResCode = -1` để client vẽ lại vũ khí. Trên H5 nó xóa cả `ef` và `star`, nên cần `onEquipOn` vũ khí ở cuối.
- `SetDressHide` vẫn trả đúng giá trị `bool` như hiện nay.
- Xóa code không còn dùng sau khi gộp.

### Bước 4: H5 thấy thời trang khi vào game và đổi map

File mới: `internal/infrastructure/rtmp/callback_appearance_ws.go`. Gọi trong `SendCallback` và `SendCallbackSync`, cạnh `adaptActivityCallbackArgs`.

1. Chỉ chạy khi `IsWebSocket()` là `true`. Payload Flash phải giữ nguyên.
2. Hàng nhân vật có `dressResCode > 0` thì đặt `resCode` bằng `dressResCode`. Giữ nguyên `dressResCode` và kiểu dữ liệu gốc của `resCode` (chuỗi hoặc `int64`).
3. Áp dụng cho:
   - `onChooseCharactor`: `args[0]["cData"]`
   - `onCreateChars`: cả hai dạng đang dùng, map theo ID và `[]map[string]interface{}`
   - `onScenePlayerEntered`: `args[0]`
4. **Phải sao chép** map trước khi sửa. `BroadcastToScene` dùng chung payload cho nhiều kết nối, sửa tại chỗ sẽ làm Flash nhận sai và gây data race.

### Bước 5: Bundle H5

File: `frontend/h5/assets/main/index.0323f.js`. Viết tool Go nhỏ trong `scripts/`, chạy lại lần hai không thay đổi gì. Mỗi chuỗi cũ phải xuất hiện **đúng một lần**, nếu không thì dừng.

1. `'setDressHide':0x1f4` → `'setDressHide':0x96`
2. `'setWingHide':0x1f4` → `'setWingHide':0x96`
3. Trong `HideSetting.tick`, khi lời gọi bị từ chối thì trả tick về giá trị trước:

```text
cũ:  'value':x});},function(){});}},{'key':'reset'
mới: 'value':x});},function(){v['apply']({'type':'tick','box':p,'on':!q});});}},{'key':'reset'
```

Sau đó:

- Chạy `node --check` với file mới.
- **Tạo lại `index.0323f.js.gz`.** Nginx bật `gzip_static` nên trình duyệt nhận file này. Giải nén và so hash với file `.js`.

## 4. Test bắt buộc

| Phần | Trường hợp |
|---|---|
| `us` | `{}` thành công và không ghi DB; tham số không phải map vẫn lỗi; chỉ có `dressHide` thì không ghi; key khác vẫn lưu; `dressHide`/`wingHide` đang có không bị đổi |
| Giới hạn | Hai RPC đều 50 ms; hai lần gọi cách 60 ms đều được nhận |
| `pushDressState` | Hiện, ẩn, không mặc, thời trang giả, biến hình, có và không có vũ khí. Kiểm tra **thứ tự** callback và payload. |
| Bật/tắt liên tiếp | `true,false,true,false`: DB và callback cuối khớp lần bấm cuối |
| Adapter | WS đổi `resCode`; RTMP giữ nguyên; map gốc không bị sửa; đủ ba callback và hai dạng `onCreateChars`; `dressResCode` bằng `-2`, `0` hoặc thiếu thì không đổi |
| Bundle | Tool chạy lần hai cho 0 thay đổi; `.gz` khớp `.js` |

Chạy và ghi kết quả thật vào `RESULT.md`:

```text
gofmt -l (các file đã sửa)
go vet ./...
make build
go test ./...
go test -race (các package đã sửa)
```

## 5. Triển khai và tài liệu

1. `make game up` để dựng lại server.
2. Khởi động lại `mcgame-rtmp-edge`, vì bundle vừa đổi. Tải `index.0323f.js` qua cổng 8888 hai lần, có và không có `Accept-Encoding: gzip`. Hash nội dung phải khớp file trong repo.
3. Tạo `docs/FIX_53_DRESS_WING_TOGGLE_AND_SETTINGS.md`; cập nhật `docs/CHANGELOG_FIXES.md` và `docs/memory/dress-system.md` (đang ghi `setDressHide = 1100ms`). Kiểm tra link trong `docs/PROJECT_KNOWLEDGE_BASE.md`.
4. Commit cục bộ, tách riêng: server, bundle H5, tài liệu. Chỉ `git add` đúng file của task.
5. Viết `.handoff/RESULT.md`: file đã sửa, kết quả test, hash, commit, điểm khác với TASK. Sau đó dừng, chờ nghiệm thu.

**Rollback:** `git revert` các commit `FIX_53`, `make game up`, khởi động lại edge. Không có thay đổi DB.

## 6. Người dùng test lại

Trước khi test: xóa cache trình duyệt (bundle được cache một năm) và tải lại trang. Nếu đang ẩn thời trang từ lần trước, bỏ tick một lần.

| # | Client | Thao tác | Kết quả mong đợi |
|---:|---|---|---|
| 1 | Flash | Cài đặt: đổi một mục, Lưu, rồi Lưu lần nữa | Không có popup |
| 2 | Cả hai | Tick ẩn thời trang trong Cài đặt, Lưu | Hình đổi ngay, không có popup |
| 3 | Cả hai | Bấm nút cánh 10 lần thật nhanh | Hình cuối khớp dấu tick |
| 4 | Cả hai | Bấm nút thời trang 10 lần thật nhanh | Hình cuối khớp dấu tick |
| 5 | Cả hai | Mặc rồi cởi thời trang | Hình đổi ngay |
| 6 | H5 | Vào lại game và đổi map khi đang mặc thời trang | Thấy thời trang |
| 7 | Cả hai | Ẩn thời trang khi đang cầm vũ khí | Hiện thân gốc và vũ khí |
| 8 | Flash và H5 cùng map | Một bên bật/tắt thời trang, cánh | Bên kia thấy đúng |

## 7. Ngoài phạm vi

Hình thời trang của nhân vật H5 **trong trận đấu** chưa được xác minh. Không sửa trong task này; ghi lại nếu thấy lỗi khi test.
