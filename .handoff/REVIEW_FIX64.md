# REVIEW FIX_64, Phần 0: sửa luồng xây dựng bang

- **Phạm vi:** `f2fc5f91..646ee875` (`c5965269`, `646ee875`)
- **Kết luận: PASS.** Được chạy tiếp Phần A, B, C của Đợt 1. Bốn ghi chú N1–N4 không chặn; N1, N2 làm luôn trong Phần B.
- Reviewer không sửa code, không commit, không push.

## 1. Kết quả từng điểm

| Điểm | Kết quả | Căn cứ |
|---|---|---|
| `G9` `scanGuild` 19 cột | Đạt | Cả 3 truy vấn dùng chung `guildSelectColumns`, số cột khớp `Scan`. Test 19 cột pass. |
| `G10` ô đất | Đạt | Đã bỏ 5 công trình ghi cứng. `buildings={}` trả đủ 11 ô trống. Id công trình thống nhất `160 + ô`. |
| `G10` trạng thái | Đạt | Khoá theo `(GuildID, ExtendID)`. Hai bang cùng ô không ảnh hưởng nhau, bang khác không hoàn thành hay huỷ được. |
| `G10` điều kiện | Đạt | Kiểm cả lúc bắt đầu lẫn hoàn thành: cấp 1, đúng dòng, đúng cấp kế, `num_limit` (tính cả ô đang xây), `pre_building` (cấp cao hơn vẫn tính), chức vụ. Tài nguyên chỉ kiểm lúc hoàn thành, đúng thiết kế. |
| `G10` hàm SQL | Đạt | Tự chạy lại trên DB trong transaction rồi `ROLLBACK`: sai trạng thái ô, thiếu tiền, thiếu nguyên liệu đều bị từ chối; đủ thì trừ đúng một lần; gọi lại lần hai bị từ chối. Dữ liệu bang `Test` nguyên vẹn. |
| Cọc xây dựng Flash | Đạt | 11 NPC loại 18 lấy ô từ `qid`. Ô trống không gửi `onShowBuildInfo` nên hết lỗi #1009. |
| Hai SWF `000100`, `000101` | Đạt | Giải nén được, độ dài header đúng, đủ 783 tag tới `End`. Chỉ tag `DoABC` thay đổi (287 → 5.202 byte), có đủ `midX`, `headY`, `footY`, `dir`; mọi tag khác giống hệt bản cũ. |
| `onDelCharactorSlot` | Đạt | Trả nhiệm vụ gửi đủ `(id, sid)`. Rà các chỗ gọi khác: không còn chỗ nào gửi một tham số. |

## 2. Kiểm thử đã chạy lại

- `go vet ./...`: sạch.
- `go test ./...`: 155 gói pass, 0 fail.
- `-race` trên 5 gói (guild handler, guild service, npc, scene, postgres): pass.
- `gofmt` các file đã sửa: sạch. File mới đều dưới 400 dòng, không có chú thích trong thân file.
- `TestGuildRepository_LiveScanGuild1` **bị bỏ qua** khi chạy ở đây vì thiếu `MCGAME_TEST_DB_URL`. Bù lại, log trong game cho thấy bang `Test` đã xây và lưu được: `buildings = {"4": 5, "10": 2}` (Kho cấp 1, Đại sảnh cấp 1).

## 3. Ghi chú không chặn

- **N1 (làm ở Phần B).** `ExecBuildFunc` (`build_rpc.go`) mở `showGuildWarehouse`, `showDonatePanel`, `showGuildSkillPanel` mà không kiểm ô đó có công trình mang chức năng ấy; đường NPC thì có kiểm. Dùng lại `buildingHasFunc` cho cả hai đường, thêm test bang chưa có Kho hoặc Học viện bị từ chối.
- **N2 (làm ở Phần B).** `SaveGuildBuilding` không còn nơi nào gọi ngoài test cũ, và là đường trừ tiền thứ hai không khoá dòng. Xoá hàm này; xoá luôn `GetGuildBuildings` nếu không còn ai dùng.
- **N3.** Hai SWF giữ nguyên tên file, mà nginx phát `/s/res/` với `max-age` 1 năm và `immutable`. Máy đã tải bản cũ sẽ giữ bản cũ cho tới khi xoá cache; tải lại trang thường không đủ. Cần báo người chơi Flash xoá cache khi phát hành.
- **N4.** Trạng thái đang xây chỉ nằm trong RAM (đã thống nhất): khởi động lại server thì ô đang xây trở về trạng thái trước đó, không mất tài nguyên.

## 4. Còn phải test trong game

- [ ] NPC 1069: nhận và trả một vòng nhiệm vụ.
- [ ] Nhà cấp 1: hiện 192.000 EXP, 60.000 bạc, 300 / 100 nguyên liệu; nút hoàn thành khoá; huỷ thì về ô trống.
- [ ] Biển báo trên Flash đúng vị trí sau khi xoá cache.
- [ ] Làm lại cả bốn bước trên bản còn lại (Flash hoặc H5).

## 5. Lỗi bắt pet (ngoài phạm vi Phần 0): tách `FIX_65`

**Hiện tượng.** Tiểu Bảo, nhiệm vụ *Bắt Pet* 30635 (mục tiêu 608 *Chim Ưng Cổ*), dùng Kẹp 1481 rồi bắt: `rate = 0`, báo "Điểm bắt Pet của bạn là 150, quá thấp".

**Nguyên nhân.**

1. **`catch.go:54` hiểu sai `catchable`.** Code đòi `Catchable == 1`. Thực tế đây là **độ khó bắt 1–12**, 0 là không bắt được (client `TipCre.as:2334`: "Độ khó bắt pet:{value}"). *Chim Ưng Cổ* có độ khó 10 nên luôn bị chặn. 136 trên 156 pet mục tiêu của nhiệm vụ loại này cũng bị chặn như vậy.
2. **Kẹp không có tác dụng.** `battle_item.go` chỉ xử lý vật phẩm hồi máu, khí, nộ. Log ghi `no heal effect`; kỹ năng 2854 → buff 563 (prop 27, +2 điểm, 10 lượt) không được gắn.
3. **Số hiển thị sai.** `SelfCatch` đang gửi cấp nhân vật (150), không phải điểm năng lực bắt.
4. **`FIX_63` Phần F hiểu sai prop 27 (lỗi trong plan của Architect).** *Phục Pháp Thuật* cho 1–10 **điểm năng lực bắt**, đang bị cộng thẳng vào % tỉ lệ. Prop 39 mới là % tỉ lệ (*Thuật Bắt Thú* của bang).

Hai điều kiện chặn còn lại không liên quan: quái cấp 119 so với nhân vật 150, và 30 trên 36 ô pet.

**Vì sao tách.** Lỗi đang chặn nhiệm vụ, đụng cả dùng vật phẩm trong trận và nội tại Thợ Săn, không phụ thuộc kỹ năng bang. Phần E chỉ còn cộng prop 39 vào tỉ lệ; nên làm `FIX_65` trước Phần E vì cùng sửa `catch.go`.

**Đã chốt (26/12/2026): cách mềm.** Lớp nào cũng bắt được, mỗi điểm thiếu làm giảm tỉ lệ, sàn 5%. Chi tiết ở `TASK_FIX65.md`.

**Đính chính.** Bản đầu của mục này ghi chỉ Thợ Săn mới đủ điểm cho pet khó. Sai: *Tinh Linh Cầu Siêu Cấp* (29) cho +10 điểm và lớp nào cũng dùng được.

## 6. Đợt 1: Phần A, B, C và N1, N2

**Phạm vi:** `6490b14f..09a4bbdc` (`a6e54195` A, `73c121dd` B + N1/N2, `09a4bbdc` C). **Ngày:** 26/12/2026.
**Kết luận: PASS** cho phần thay đổi của Đợt 1. Được nạp một lần cho bang `Test` và chạy Đợt 2.

**Cảnh báo:** review phát hiện một lỗi có từ bản gốc (N10): **góp nguyên liệu trong game mất đồ mà kho không nhận**. Chưa sửa xong thì đừng góp nguyên liệu.

### 6.1. Kết quả từng điểm

| Điểm | Kết quả | Bằng chứng |
|---|---|---|
| Migration | Đạt | Thân hai hàm trong DB trùng khớp với file (so md5). Chỉ có hàm và quyền, không có `insert` dữ liệu |
| `add_guild_resources`, `develop_guild_skill` | Đạt | Chạy thử trong giao dịch huỷ: cấp bang thấp, nhảy cấp, mở lại, thiếu tiền đều bị từ chối; cấp 1 rồi 2 trừ đúng; bang không tồn tại trả `false` |
| Thưởng vòng 2 | Đạt | 4.000k / 2.500k / 200k, chỉ khi `LoopID = 2` và còn trong bang. Cộng sau khi `applyRewards` đã lưu nhân vật nên không bị ghi đè |
| Cống hiến | Đạt | Quyên tiền, góp nguyên liệu, kỹ năng bang và đời sống đi qua `AdjustMemberContribution` (riêng góp nguyên liệu chưa chạy tới bước này vì N10). Thưởng tiền tệ 20/21 đi qua `SyncMemberContributionDelta`. Khi trừ: số âm, `p_total = 0` |
| `guildLevelUp` | Đạt | Luôn từ chối kèm câu ở Q6, không trừ gì |
| `developSkill` | Đạt | Đủ điều kiện ở mục 6 của plan. Bốn mã họ khoá khớp tên trong DB. SQL khoá dòng bang nên bấm hai lần chỉ trừ một lần |
| `getGuildPrivateSkillData` | Đạt | Trả thẳng `{id: 1}`; bảng của bang vẫn nhận `{gid, skillDevData}` |
| N1, N2 | Đạt | `ExecBuildFunc` xét công trình cho cả Kho, Quyên góp, Kỹ năng. `SaveGuildBuilding` và hai hàm đọc ghi kèm theo đã xoá |
| `addGuildSkill`, `improveGuildSkill` | Đạt | Đã đăng ký, không nằm trong `quietMethods`. EXP `int64`, khoá theo nhân vật, trừ trước rồi ghi, lỗi thì hoàn đủ. Nâng cấp sửa đúng dòng cũ |
| `G3` | Đạt | `LearnSkill` và `UpgradeSkill` cùng qua một chỗ chặn; test đủ 130 ID. Sách và vật phẩm thưởng cũng gọi `LearnSkill` nên bị chặn theo |

### 6.2. Kiểm thử chạy lại

- `go test ./...`: 155/155 package pass. `go vet`: sạch.
- `-race` trên 8 package có sửa và có test: pass.
- `gofmt` sạch trên mọi file `.go` đã đổi.

### 6.3. Ghi chú

- **N10 (phải sửa, commit riêng ngay sau 9.1; có từ trước Đợt 1):** `player.upsert_guild_warehouse_material` luôn lỗi `column reference "guild_id" is ambiguous`, vì cột trả về trùng tên cột của bảng trong câu `UPDATE`. `ContribMaterial` trừ món đồ **trước** rồi mới gọi hàm này và không hoàn lại, nên người chơi mất nguyên liệu, kho và cống hiến không tăng. Đây là đường duy nhất để bang có nguyên liệu, nên không sửa thì bang thật không xây được Nhà cấp 1. Test không bắt được vì dùng repo giả.
  - Sửa SQL: đặt bí danh `w` cho bảng trong câu `UPDATE`, theo quy trình `supabase db diff`. Thêm khoá dòng bang ở đầu hàm để hai người góp cùng lúc không tranh một ô.
  - Sửa `ContribMaterial`: lỗi ở kho hoặc ở cống hiến thì trả lại món đồ.
  - Kiểm: chạy hàm trên DB thật trong giao dịch huỷ, cả lần góp đầu (thêm ô mới) và lần góp sau (cộng dồn); một test Go cho kho lỗi thì đồ còn nguyên.
  - Quét bằng `plpgsql_check` thấy `player.upsert_character_farm_plot` cũng lỗi cùng kiểu (`id` nhập nhằng). Ngoài phạm vi `FIX_64`, để task riêng.

- **N5 (nên sửa, commit riêng sau 9.1):** nâng kỹ năng **đời sống** trừ cống hiến và lưu ngay (`life_skill.go`), sau đó mới ghi kỹ năng. Nếu lệnh ghi kỹ năng lỗi, cống hiến mất mà không hoàn. Trước Đợt 1 không có tình huống này vì mọi thứ lưu cùng lúc ở cuối. Hoàn lại như `guild_skill.go`, thêm một test ghi lỗi.
- **N6 (nên sửa, cùng commit N5):** `guild_skill.go` đọc lại nhân vật sau khi trừ cống hiến nhưng không xét lại EXP và bạc; khi hoàn thì gán lại số cũ thay vì cộng lại phần đã trừ. Nếu một lệnh khác đổi EXP hoặc bạc đúng lúc đó, số có thể âm hoặc mất phần vừa nhận. Khoảng hở rất ngắn. Xét lại sau khi đọc, và hoàn bằng phép cộng.
- **N7 (nên làm trong Đợt 2):** `SyncMemberContributionDelta` lỗi thì bị bỏ qua không ghi log, ở `quest/service.go` và `effect_award_special.go`. Thêm `Warn`. Cửa hàng trừ tiền loại 20/21 qua `DeductCurrency` cũng chưa đồng bộ sang `guild_members`; kiểm tra dữ liệu shop có món nào bán bằng hai loại này không, có thì nối thêm.
- **N8 (có từ trước):** đổi tên bang, sửa thông báo, tăng số thành viên và mở trang kho vẫn dùng `update_guild` ghi đè cả dòng. Trùng thời điểm với một lần cộng EXP bang thì mất lần cộng đó. Để task riêng.
- **N9 (có từ trước):** `ContribMoney` cộng quỹ bang trước rồi mới cộng cống hiến. Bước sau lỗi thì người chơi được hoàn bạc nhưng quỹ bang vẫn giữ. Để cùng task với N8.
- **Tài liệu:** `docs/memory/guild-system.md` và `docs/CHANGELOG_FIXES.md` chưa có gì về `FIX_64`. Plan mục 10 có yêu cầu; phải xong trong Đợt 2.

### 6.4. Nạp một lần cho bang `Test` (Q7)

Đã chạy thử trong giao dịch huỷ, không để lại gì. Sau khi nạp, thử tiếp Nhà 1, Đại sảnh 2, Học viện 1 bằng `complete_guild_building`: cả ba đạt, bang lên cấp 2, nguyên liệu còn đúng 0.

Chạy **đúng một lần**, không đưa vào code hay seed. Ghi thẳng vào kho vì hàm góp nguyên liệu đang hỏng (N10). Lệnh chỉ dùng khi kho của bang còn trống, như hiện tại; chạy lại ngay sẽ lỗi trùng ô và không nạp gì, nhưng khi nguyên liệu đã dùng hết thì không còn gì chặn.

```sql
begin;
insert into player.guild_warehouse (guild_id, slot_index, template_id, stack_count)
values (1, 0, 2026, 4800), (1, 1, 2027, 2400), (1, 2, 2039, 3100);
select * from player.add_guild_resources(1, 3811200, 0);
commit;
```

| Khoản | EXP bang | Tiền bang |
|---|---|---|
| Nhà 1 | 192.000 | 60.000 |
| Đại sảnh 2 | 2.016.000 | 1.260.000 |
| Học viện 1 | 1.008.000 | 630.000 |
| *Cự Man Lực* cấp 1 | 192.000 | 120.000 |
| *Cự Man Lực* cấp 2 | 403.200 | 252.000 |
| **Tổng** | **3.811.200** | **2.322.000** |

Nguyên liệu vừa đủ cho ba công trình. Tiền bang quyên góp trong game: 1 bạc được 1, 1 vàng được 2.000. Quyên đủ 2.322.000 được khoảng 290.000 cống hiến, thừa cho hai cấp (17.280 + 22.431).

### 6.5. Phải test trong game (Flash và H5)

- [ ] Trả một vòng nhiệm vụ bang: hiện dòng cộng EXP bang, tiền bang và cống hiến; số trong bảng bang tăng.
- [ ] Bấm nâng cấp bang trong bảng: báo "Hãy nâng cấp Đại sảnh trong lãnh địa bang".
- [ ] Xây Nhà 1, Đại sảnh 2 (cấp bang thành 2), Học viện 1.
- [ ] Bảng Học viện: mở *Cự Man Lực* cấp 1, cả bang thấy thông báo. Mở một họ khoá: báo "Kỹ năng này chưa mở".
- [ ] Đăng nhập lại, không mở bảng bang, vào bảng kỹ năng: nút Học sáng; học xong cống hiến giảm 17.280.
- [ ] Cấp 2: cần thêm 302.741 EXP và 367.815 bạc của nhân vật.

**Chỉ số chưa tăng là đúng:** phần cộng công, thủ nằm ở Phần D của Đợt 2.

## 7. Đợt 2 (`9.1`, `N10`, `N5–N7`, D, E)

- **Phạm vi:** `09a4bbdc..db6616cf` (5 commit cục bộ). Review ngày 26/12/2026.
- **Kết luận: PASS.** Đủ điều kiện để người dùng test trong game. Các ghi chú N11–N14 không chặn.
- Reviewer không sửa code, không commit, không push.

### 7.1. Kết quả từng điểm

| Điểm | Kết quả | Căn cứ |
|---|---|---|
| 9.1 công thức | Đạt | Đúng nền 50/36/5, thưởng máu 65, trừ 2 mỗi điểm thiếu, kẹp [5, 95]. Test đủ 36 ô, khớp bảng trong TASK. Vẫn chặn độ khó 0, quái hơn quá 5 cấp, túi đầy |
| 9.1 cấu hình | Đạt | DB còn dòng `pet_catch_base_rate = 20`, code không đọc nữa. 4 khoá mới chưa có trong DB nên dùng mặc định; Dashboard tự tạo dòng khi lưu |
| N3 của `FIX_65` | Đạt | Không còn hàm hay hằng thừa nào |
| N10 SQL | Đạt | Chạy trên DB thật trong giao dịch huỷ: thêm ô mới, cộng dồn 100 → 150, dùng lại ô trống ở giữa đều đúng |
| N10 hoàn trả | Đạt | Lỗi kho: trả đồ. Lỗi cống hiến: trả đồ và rút lại kho. Test cả khi chồng đồ còn và đã hết |
| N5, N6, N7 | Đạt | Xét lại số dư sau khi trừ cống hiến, hoàn bằng phép cộng. Shop đồng bộ loại tiền 20/21 sau khi lưu nhân vật; mua lỗi thì không đồng bộ |
| Phần D | Đạt | 54 ID đối chiếu trực tiếp với DB: đúng cấp, `use_env = 4`; 36 ID chỉ số đúng prop và giá trị ở mục 4.1. Không đụng `classpassive`. Không xét bang hiện tại. Cấp 7–10 và 4 họ khoá không có trong bảng nên cho 0. Test RPC: +100 rồi +150, panel, PvE và PvP khớp |
| *Pet Nhanh Nhẹn* | Đạt | Cộng prop 11 trong `enrichPet`, có cho pet đầu trận và pet gọi giữa trận. `combatHandler` có nối `petService` nên `onRefreshPetProp` được gửi thật |
| *Thuật Bắt Thú* | Đạt | Cộng vào tỉ lệ, cộng chung với vật phẩm, vẫn kẹp 95 |
| *Sức Lực Tràn Trề* | Đạt | Trên DB thật trong giao dịch huỷ: 100 → 340, gọi lại vẫn 340, sức lực hiện tại giữ nguyên, sang ngày mới đầy 340. Client có đọc `maxVigor` |
| Tài liệu | Đạt | Đủ `guild-system.md`, `class-passive-skills.md`, `CHANGELOG_FIXES.md` |

### 7.2. Kiểm thử chạy lại

- `go test ./...`: 156/156 package có test đều pass. `go vet` và `gofmt`: sạch.
- `-race`: 25 package pass, gồm mọi package có sửa và có test, trừ `infrastructure/persistence/postgres` (không chạy lại lần này; đã pass trong `go test`).
- **Dashboard:** `pnpm build` trong Docker pass (Gemini chưa chạy được bước này). Chỉ build thử, chưa thay container đang chạy.
- DB sau khi thử: kho bang 0 ô, `max_vigor` 100, bang `Test` không đổi.

### 7.3. Ghi chú, không chặn

- **N11:** khi góp nguyên liệu lỗi mà chồng đồ đã bị xoá, server tạo lại món đồ với ID mới nhưng không báo client. Đồ không mất, nhưng ô trong túi giữ ID cũ tới khi đăng nhập lại. Nên gửi `onAddCharactorSlot` cho món vừa trả.
- **N12:** `SetMaxVigor` lỗi thì chỉ ghi `Warn`, kỹ năng vẫn học xong và không có chỗ nào đặt lại. `CharacterRepository.SetMaxVigor` cũng bỏ qua kết quả `false`. Hiện mọi nhân vật đều có dòng `character_resources` nên chưa xảy ra. Nên đặt lại khi đăng nhập.
- **N13:** các lệnh hoàn trả trong `life_skill.go` và `guild_skill.go` lỗi thì im lặng (`_ =`). Nên thêm `Warn`.
- **N14, nhỏ:** `contrib_material.go` dài 416 dòng, quá mốc 400. `battle-combat.md` còn ghi `guildRateBonusPct` "currently passed 0", nay đã nối.
- **N15 (có từ trước, để task riêng):** `make game up` hiện **dừng ở bước migration**. `supabase db push --dry-run` báo `DbPushMissingRemoteError`: 10 migration (từ `20261216032011` tới `20261226121500`) chưa ghi trong `supabase_migrations.schema_migrations`, vì trước nay áp thẳng bằng `psql`. **Không** chạy `--include-all`: `20261220013820` có `CREATE TABLE` cho bảng đã tồn tại nên sẽ lỗi. Cách đúng là kiểm từng file đã có trong DB rồi đánh dấu bằng `supabase migration repair --status applied`.

### 7.4. Dựng lại Dashboard

Không dùng `make game up` (N15). Dựng riêng, không đụng server và DB:

```bash
docker compose -f docker/docker-compose.yml up -d --build --no-deps dashboard
```

### 7.5. Phải test trong game (Flash và H5)

- [ ] Bắt quái độ khó 10 khi hơn cấp, còn đầy máu, chưa có gì: tỉ lệ hiện 30%.
- [ ] Góp nguyên liệu một lần: túi giảm, kho bang và cống hiến tăng. Làm **sau** khi nạp mục 6.4, vì lệnh nạp cần kho trống.
- [ ] Học *Cự Man Lực* cấp 1: công vật lý +100 ngay trên bảng. Lên cấp 2: tổng +150, không phải +250.
- [ ] Đăng nhập lại: chỉ số còn nguyên.
- [ ] Dashboard: thấy 5 ô "Bắt Pet", đổi một ô rồi bắt thử thì tỉ lệ đổi theo.
- [ ] Khi bang đủ điều kiện mở: *Pet Nhanh Nhẹn* tăng tốc pet, *Sức Lực Tràn Trề* cấp 1 hiện tối đa 140.
