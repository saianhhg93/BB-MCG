# TASK `FIX_78`: điểm thần tu, vật phẩm Thần Tu, Chế tạo > Thần khí

**Trạng thái:** **ĐÃ DUYỆT** ngày 27/12/2026, gồm cả Q1–Q9 trong `PLAN_ARTIFACT_AND_BOSS_DB.md`.
**Người thực thi:** Gemini. **Architect / Reviewer:** Claude.
**Nền:** `daae0aab` (`FIX_77_R1`), hoặc commit mới hơn nếu review `FIX_77_R1` có yêu cầu sửa thêm.
**Báo cáo:** `.handoff/RESULT_FIX78.md`.
**Có đổi DB:** 1 bảng, 2 function, 1 seed.

Đường dẫn rút gọn: `app/` = `internal/application/`, `h/` = `internal/presentation/rtmp/handlers/`.

## 0. Đã chốt

| # | Quyết định |
|---|---|
| Q1 | 2796 cho **20.000** điểm thần tu |
| Q2 | 2480 cho **cấp × 500 × (1–3)** điểm, kèm **10%** cơ hội ra 1 món quà |
| Q3 | 5903 cho **30 / 50 / 100 / 200 triệu**, tỉ lệ **60 / 25 / 12 / 3%** |
| Q4 | Bật giới hạn: 2795 **3 viên/ngày**, 2796 **5 viên/ngày** |
| Q5 | 5919 **không cho dùng, không trừ vật phẩm** |
| Q6 | Món nằm giữa hai mốc vòng 8: **lên mốc kế tiếp miễn phí, một lần** |
| Q7 | Sửa tất cả: **1 đá mỗi món**, báo số món còn thiếu |
| Q8 | Đòn trượt **không** hút MP/SP |
| Q9 | Tiêu Lệ làm mất SP thật sau PvP: **giữ nguyên** |

**Đã xong từ trước, không làm lại:** 13 dòng `SYS-004`, đổi màu 4/7/10/13, 18 kỹ năng chủ động, SP lưu sau trận, 2336, 2795, 2992–2994.

## 1. Quy định

- Mỗi phần A–E một commit cục bộ. **Không** `git push`, không amend, không stage `.handoff/`.
- Không sửa `.as`, bundle H5, `quietMethods`. File `.go` không có chú thích trong thân; mỗi file tạo mới dưới 400 dòng.
- Migration sinh bằng `supabase db diff --db-url "$DB_URL" -f <tên>`, không viết tay, không chứa `insert`. **Đọc file sinh ra**: nếu `db diff` kéo theo function không liên quan như lần `FIX_77`, ghi rõ trong báo cáo.
- Không chạy `make game reset`. Không in mật khẩu DB.
- Test phải **đỏ trước, xanh sau** cho A, B4, B6, C1, C2, D.

## A. Client nhận đúng điểm thần tu

**Lỗi:** cả Flash và H5 đọc điểm ở `player.property.spirituality`. Server gửi `onUPP {"spirituality"}`; Flash bỏ qua vì `Player` không có trường này, H5 ghi vào `data`. Chỉ `onInitViewProp` cập nhật đúng chỗ. `SendStatRefreshUPP` cũng không đủ: nó có kèm `property`, nhưng H5 không đưa vào đúng nơi và Flash không đổi nhãn trong bảng Chế tạo.

**Sửa:** sau khi DB đã lưu, gửi `rtmputils.SendInitViewProp` **một lần cho mỗi thao tác** có đổi điểm thần tu. Giữ `onAddMoney` và `onUPP` hiện có.

| Nơi | Lưu ý |
|---|---|
| `h/item/reward_callbacks.go` | Có sẵn một lần gọi khi học kỹ năng; không gửi hai lần |
| `h/item/paid_package.go` `openPackageBatch` | Hàm này gửi callback trong vòng lặp, **trước** khi `Update`. Gửi `onInitViewProp` một lần, sau `Update` |
| `h/quest/lifecycle.go` | Sau khi hoàn thành nhiệm vụ vòng Thần Tu |
| `h/magicweapon/handler.go` `push` | Khi `out.Wallet` có `spirituality`. Đúng cho cả món đang mặc và món trong túi |

Grep thêm các nơi khác đổi loại tiền `241` (thư, shop, công cụ GM). Nơi nào có thì sửa cùng cách và liệt kê trong báo cáo.

## B. Vật phẩm

Seed `supabase/seeds/zzz_fix78_spirit_items.sql`: chạy lại nhiều lần cho cùng kết quả, có dòng `apply` trong `auto_apply_seeds.txt` **sau** `zzz_fix77_...`. Dùng lại ID dòng có sẵn. ID mới phải kiểm là chưa dùng.

**B1. 2796:** còn 1 dòng, type `35`, award `241`, count `20000`, `{"guaranteed": true}`.

**B2. 3251 / 3252 / 3253:** mỗi món còn 1 dòng, type `29`, award `2795`, count `20` / `35` / `50`, `guaranteed`.

**B3. 5903:** xóa 30 dòng cũ, thay bằng 4 dòng type `35`, award `241`. Mỗi dòng thuộc một `group` riêng, `group_weight` là 60 / 25 / 12 / 3.
> **Không** đặt tỉ lệ vào cột `rate`. `awardPicker` dùng `rate` làm ngưỡng, không chia theo tỉ lệ: 60/25/12/3 ở cột đó chỉ ra 200 triệu khoảng 1,25%.

**B4. 2480:** luôn cho điểm, thêm 10% cơ hội ra **đúng 1 món**, chọn đều trong 28 dòng cũ.
- Lượng điểm: số nguyên ngẫu nhiên đều từ `cấp × 500` đến `cấp × 1.500`, cấp giới hạn 1–160.
- Luật payload hiện có chưa làm được: `chance` tung riêng từng dòng, còn `group` luôn ra quà. Thêm hai khóa payload nhỏ trong `app/item/award_rules.go`: `per_level_min` / `per_level_max` cho lượng theo cấp, và `pool_chance` (phần vạn) cho cả nhóm quà. Vật phẩm không có khóa mới phải ra kết quả y như cũ.
- Khi trúng quà mà túi đầy: từ chối, không mất vật phẩm, không cộng điểm.

**B5. Sách 2951:** thêm vào `levellingBooks`, buff `278`, 1 giờ; dùng tiếp thì cộng thời gian. Trong `app/quest/loop_rewards.go`, chỉ nhân đôi `lr.Spirituality` của `LoopSpiritualityID` khi buff 278 còn hiệu lực. Nối buff vào quest service qua interface nhỏ trong `cmd/gameserver/main.go`. Không nhân Kết Tinh, không nhân vòng khác, không ảnh hưởng buff EXP `762`.

**B6. 5919:** thêm vào `usageHints` (`app/item/usage_hint.go`) với câu: "Danh hiệu Kỳ Tài Dị Năng chưa mở, vật phẩm được giữ nguyên trong túi."
> `openPackageBatch` không kiểm vật phẩm có bị trừ hay không: hiện nó sẽ lặp đủ số lần, báo đã mở và phát `EmitItemUsed`. Sửa để dừng ngay và không phát sự kiện khi vật phẩm không bị trừ.

**B7. Giới hạn ngày.**
- Bảng `player.character_item_daily_use (character_id bigint, item_id integer, day date, used integer)`, khóa chính ba cột đầu. Bật RLS; quyền giống `player.character_daily_act`, chỉ `postgres` và `service_role`.
- Hàm `player.consume_item_daily_use(p_character_id, p_item_id, p_day, p_limit)` trả boolean: tăng 1 trong **một câu lệnh nguyên tử**, chỉ khi còn lượt. Hàm `player.refund_item_daily_use(...)` không để `used` dưới 0. Cả hai theo mẫu trong `CLAUDE.md` và thu quyền thực thi như N8 của `FIX_77_R1`.
- Ngày lấy bằng `gametime`, reset 0 giờ ICT. Khi hoàn lượt, dùng lại đúng ngày đã trừ.
- Thứ tự: trừ lượt → cộng quà → trừ vật phẩm. Bước sau lỗi thì hoàn lượt.
- Bảng giới hạn trong Go: `{2795: 3, 2796: 5}`. Hai loại đếm riêng.
- Hết lượt: vật phẩm còn nguyên, báo "Hôm nay bạn đã dùng đủ {n} viên, hãy quay lại vào ngày mai!". Câu này phải hiện cả khi dùng lẻ (`UseItem`) và dùng nhiều (`openPackageBatch`, hiện rơi vào câu báo lỗi chung).
- Dùng nhiều khi còn ít lượt hơn số yêu cầu: dùng hết lượt còn lại rồi báo.

## C. Chế tạo > Thần khí

**C1. Tăng vòng 8** (`app/magicweapon/stage.go`)
- "Đúng mốc" nghĩa là hai chỉ số bằng đúng mức sàn 90%, hoặc bằng đúng một dòng `data_tbl_artifact`.
- Món không đúng mốc: chọn dòng **thấp nhất** có `prop_num1 ≥` và `prop_num2 ≥` chỉ số hiện tại, gán cả hai chỉ số theo dòng đó. Không được làm giảm chỉ số nào.
- Lần này không trừ đá, không trừ điểm, không tung tỉ lệ, giữ nguyên `StageAdd`. Báo: "Đã đưa Thần khí về đúng mốc, lần sau sẽ tính phí như hiển thị."
- Giữ nguyên các điều kiện từ chối hiện có. Không có dòng phù hợp thì từ chối như cũ.
> **Bẫy:** `Ledger.Left(stoneID)` trả `0` khi chưa trừ đá. Trả thẳng số này ở trường `num` sẽ khiến client tưởng hết đá. Phải trả số đá thật đang có.

Ví dụ: mẫu 1349, chỉ số 1114/46 → lên mốc 15 (1123/46) miễn phí. Lần sau tính phí mốc 16: 50 đá, 1.600.000 điểm, 45%.

**C2. Sửa tất cả** (`app/magicweapon/repair.go`, `h/magicweapon/repair.go`): vẫn 1 đá 2330 mỗi món. `RepairAll` trả thêm số món cần sửa mà chưa sửa được vì thiếu đá. Nếu lớn hơn 0, báo một lần: "Không đủ đá, còn {n} Thần khí chưa sửa." Món không cần sửa không được tính.

## D. Kỹ năng trong trận

Trong `executeArtifactDamage` (`internal/domain/combat/artifact_skill_executor.go`): chỉ hút MP (Thiên Phệ) hoặc SP (Tiêu Lệ) khi có **ít nhất một đòn trúng đúng mục tiêu đó**.

- Kỹ năng nhiều đòn, một trúng một trượt: vẫn hút, và chỉ một lần.
- Mục tiêu chết giữa chừng, đòn sau chuyển sang người khác: người mới không bị hút nhờ đòn của người cũ.
- Đòn trúng nhưng bị khiên hoặc phòng thủ giảm sát thương: vẫn tính là trúng.
- Người dùng vẫn mất SP khi trượt. Không thêm lần tung ngẫu nhiên nào, để đòn trúng cho kết quả giống hệt trước.

## E. Canh chừng dữ liệu và tài liệu

- Test chỉ đọc cho 5 quan hệ ở mục 1.1 của PLAN. Bỏ qua khi không có DB, theo cách các test DB hiện có đang làm. Không thêm khóa ngoại.
- Sửa mục `SYS-004`, `SYS-005` trong `docs/research/SYSTEMS_DUNGEONS_BOSSES_REFERENCE.md` và phần "Còn tồn tại" của `docs/FIX_56_ARTIFACT_SKILLS_OFFICIAL_GUIDE.md`.
- Cập nhật `docs/memory/magic-weapon.md`, `docs/memory/quest-loop-system.md`, `docs/CHANGELOG_FIXES.md`.

## 2. Test tự động bắt buộc

| # | Nội dung |
|---|---|
| 1 | Dùng Kết Tinh, xong vòng Thần Tu, nâng cấp món đang mặc, nâng cấp món trong túi, tái lập, chuyển thuộc tính, phân giải, tăng vòng: mỗi thao tác đúng **một** `onInitViewProp`, `spirituality` bằng số đã lưu |
| 2 | Mở 5 món một lượt: đúng một `onInitViewProp`, gửi sau `Update` |
| 3 | Thao tác lỗi: điểm, đá, vật phẩm nguyên vẹn |
| 4 | Seed chạy hai lần cho cùng kết quả; 2796, 3251–3253 ra đúng loại và số lượng |
| 5 | 5903, từ 20.000 lần: 60/25/12/3%, sai lệch không quá 1 điểm phần trăm |
| 6 | 2480 ở cấp 1, 100, 160: điểm trong khoảng; tỉ lệ quà 9–11%; không bao giờ ra quá 1 món; trúng quà khi túi đầy thì không mất gì |
| 7 | Vật phẩm không có khóa payload mới: kết quả giống hệt trước, cùng hạt ngẫu nhiên |
| 8 | Giới hạn: viên 2795 thứ 4 và 2796 thứ 6 bị từ chối, còn nguyên; đếm riêng; sang ngày dùng lại được; hoàn lượt khi lỗi |
| 9 | Hàm DB: 20 lệnh đồng thời với giới hạn 3 cho đúng 3 lần thành công. Dọn dữ liệu thử |
| 10 | 2951: nhân đôi trong giờ, hết giờ thì thôi, dùng 2 sách được 2 giờ, không nhân Kết Tinh hay vòng khác |
| 11 | 5919 dùng lẻ và dùng nhiều: còn nguyên, có thông báo, không phát `EmitItemUsed` |
| 12 | C1: ví dụ 1114/46 ở trên; đá, điểm và `StageAdd` không đổi; `num` đúng số đá thật; món đúng mốc vẫn tính phí như cũ; hai chỉ số lệch mốc nhau không bị giảm |
| 13 | C2: 6 món hỏng với 1 đá thì sửa 1, báo còn 5; đủ đá thì không báo |
| 14 | D: trượt hết, trúng một phần, mục tiêu chết giữa chừng, cả hai công thức sát thương |
| 15 | 54 ID × PvE/PvP × hai công thức, mỗi loại 20 hạt ngẫu nhiên: 0 lỗi nhịp theo `assertPlaybackContract` |
| 16 | Đòn trúng của 54 ID: kết quả giống hệt nền, cùng hạt ngẫu nhiên |
| 17 | 5 quan hệ dữ liệu ở phần E |

Chạy cuối với `GOARCH=amd64`: `make build`, `make vet`, `make test`. Ghi lại nguyên văn mọi test hỏng, kể cả lỗi có từ trước.

## 3. Test trong game (người dùng làm, cả Flash và H5)

1. Mở bảng nhân vật và Chế tạo > Thần khí, dùng một viên 2795: số "Thần tu" tăng 20.000 ở cả hai nơi.
2. Đang dưới 40.000 điểm, dùng Kết Tinh cho vượt mức rồi bấm *Tái lập thuộc tính*: không bị báo thiếu điểm.
3. Nâng cấp một món đang mặc và một món trong túi: điểm giảm ngay.
4. Dùng viên 2795 thứ tư trong ngày: bị từ chối, viên còn nguyên.
5. Dùng sách 2951 rồi xong một nhiệm vụ Thần Tu: điểm gấp đôi, có biểu tượng buff.
6. Dùng 5919: có thông báo, vật phẩm còn nguyên.
7. Tăng vòng 8 món mẫu 1349: lần đầu miễn phí, sau đó giá hiện đúng, số đá không đổi.
8. Dùng Thiên Phệ trong PvE, Tiêu Lệ trong PvP: thanh MP/SP đổi đúng, trận không đứng hình.

## 4. Ngoài phạm vi

- Shop thử nghiệm bán 2992–2994, 3251–3253, 2951, 5919 giá 1 vàng: **không sửa**, chỉ nhắc trong báo cáo.
- Phần thưởng 7011 và 6005, dữ liệu danh hiệu 409, các sách type 500 khác.

## 5. Báo cáo `RESULT_FIX78.md`

Danh sách commit; đỏ → xanh cho các mục bắt buộc; bảng 17 test kèm tên hàm test; kết quả build, vet, test; nội dung migration và quyền thực tế của bảng, hàm; các nơi khác đổi loại tiền 241; việc chưa làm được hoặc làm khác task, kèm lý do. Nếu task mâu thuẫn với code thật, dừng phần đó và ghi vào báo cáo, không tự đổi quyết định đã chốt.
