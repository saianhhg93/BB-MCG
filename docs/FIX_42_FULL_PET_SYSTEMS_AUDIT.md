# Báo Cáo Kỹ Thuật - FIX_42 (2026-12-23)

Tổng kiểm toán 19 hạng mục pet trên Flash và H5. **3 mục đạt sẵn, 16 mục có lỗi và đã sửa.** Không đổi schema, không có seed mới.

Nguồn đối chiếu: `docs/client/*.as`, bundle H5 `frontend/h5/assets/main/index.*.js`, `ws_notify_rpcs.go` và dữ liệu trong `supabase-db`.

**Phạm vi kiểm tra:** unit test, race test, mô phỏng trận đấu bằng dữ liệu game thật và khởi động container. Chưa bấm thử từng nút trên client Flash/H5 thật.

## 1. Bảng kiểm toán

"Lưu DB" ghi nơi lưu: `pets` = `player.character_pets`, `feature` = `player.character_stat_features`, `arena` = các bảng và hàm `player.*pet_arena*`.

| Cụm | Tính năng | RPC Flash/H5 | Trừ/Lưu DB | Cộng Stat & Combat | Live Push | Trạng thái |
|---|---|---|---|---|---|---|
| 1. Luyện Pet | Cường Hóa | `petStar`, `petStarClear` | Nội đơn; `pets` | Phẩm chất và mốc 9-12 sao | `onUpdatePet`, `onRefreshPetProp` | OK (FIX_41) |
| 1 | Dung Hợp | `petJoin`, `seniorPetJoin` | Pet phụ, vật phẩm; `pets` | Phẩm chất pet chính | Kết quả RPC, thông báo lý do | Đã sửa |
| 1 | Tẩy Luyện | `petXsd` | 1 đan (type 507, propType 2); `pets` | Tư chất gốc | Kết quả RPC, `onRefreshPetProp` | Đã sửa |
| 1 | Phục Sinh | `petPzXsd` | 1 đan (propType 4); `pets` | Phẩm chất trong dải màu | Như trên | Đã sửa |
| 1 | Tẩy Tủy | `petXd` | 1 đan (propType 1); `pets` | Hoàn điểm thuộc tính | Như trên | Đã sửa |
| 1 | Kỹ Năng | `petBook`, `petUpSkill`, `petDelSkill`, `petOpenSkill` | Sách; `pets` | Kỹ năng và bị động | `onUpdatePet` | OK (FIX_37/41) |
| 1 | Ảo Hóa | `petEat`, `ensurePetEat` | Pet phụ, Đá May Mắn; `pets` | Tư chất ảo hóa | Kết quả RPC, `onRefreshPetProp` | Đã sửa |
| 1 | Nguyên Tố | `elementPet` | Bạc; `pets` | Hệ của pet | `onRefreshPetProp` | Đã sửa |
| 2. Tiến Hóa | Sách Tiến Hóa (ID 29) | `activePet`, `activePetGold` | Pet hoặc Vàng; `feature` | `active_pet` | `onRefreshPetProp` | OK (FIX_32) |
| 2 | Tiến Hóa | `toPetEnvolution` | `pets` | Tư chất gốc x1.2 | `onRefreshPetProp` | Đã sửa |
| 2 | Vũ Hóa | `toPetFeather`, `toPetFeatherNextStep` | Điểm `npPnt`, bùa, Vàng; `pets` | Tư chất tiến hóa | `onUPP`, `onRefreshPetProp` | Đã sửa |
| 2 | Khế Ước | `contractPet`, `contractPetTen`, `ensureBuyContractPet` | Đá 4979 hoặc Vàng; `feature` | `contract_pet` | `onRefreshPetProp` | Đã sửa |
| 3. Thiên Phú | Thiên Phú Pet (ID 35) | `initTalentPanelData`, `upTalentSlotLv`, `resetTalentSlot`, `upTalentStone`, `fillTalentStone`, `takeOffTalentStone`, `breakTalentStone`, `arrangeTalentBag`, `moveStoneBagToBag` | Điểm, Vàng, linh thạch, phù 4181; `feature` | `pet_talent` | `onFillOrTakeOffTalentStone`, `onRefreshPetProp` | Đã sửa |
| 4. Tụ Linh (ID 71) | Dung Hợp | `composePetStone` | Đá, Ng.phiếu trước rồi bạc; `feature` | Đá cấp cao hơn | Kết quả RPC, `onUPP` | Đã sửa |
| 4 | Tụ Linh | `changePetStoneEnergy` | 500 hoặc 1000 năng lượng; `feature` | Kỹ năng đá (đủ 2 viên) | Kết quả RPC, `onRefreshPetProp` | Đã sửa |
| 4 | Khảm | `petStoneSet`, `removePetStone`, `getPetStoneByEid` | Đá trong túi; `feature` | `pet_stone_inlay`, kỹ năng đá | `onRefreshPetProp` | Đã sửa |
| 4 | Luyện, Phân Giải | `absorbPetStone`, `resolvePetStone`, `initPetStonePanel` | Đá ra năng lượng hoặc tinh hoa; `feature` | Không có | Kết quả RPC, `onUPP` | Đã sửa |
| 5. Đấu Pet | PetArena | Xem mục 6 | Lượt, Vàng; `arena` | Đội hình 1-5 pet | Đủ callback, báo cả người thủ | Đã sửa |
| 5 | Pet PVE | `initPPVEPanel`, `savePPVEConf`, `challengeNextFloor`, `replayPetPVEFight`, `increaseChallengeTimeByGold`, `exchangeKP`, `exchangeKPByGold`, `ppLevelUpPetIcon`, `getPPVERank` | Lượt, Vàng, KP; `feature` | Đội hình và Khắc Văn | `onUpdatePPVEPanel`, `onAddItem` | Đã sửa |

Luyện và Phân Giải gộp một hàng vì cùng một lỗi: chưa khóa chống nhân đôi. Hàng Thiên Phú gồm cả mở panel, nâng cấp và tẩy.

Kiểm thêm ngoài 19 mục: **sửa trang bị pet** (`repairPetEqu`, `repairPetEquAll`) chưa được đăng ký trên server. Đã thêm.

## 2. Cụm 1 - Luyện Pet

| Mục | Nguyên nhân | Đã sửa |
|---|---|---|
| Tẩy Luyện, Phục Sinh, Tẩy Tủy | RPC giả: không trừ đan, cộng chỉ số tùy ý | Kiểm tra đúng loại đan, pet đã khóa; trừ 1 đan; kết quả kém hơn thì giữ chỉ số cũ |
| Ảo Hóa | Luôn thành công, cộng số tự đặt vào tư chất gốc; `ensurePetEat` không làm gì | Pet tím/cam; nhận 10-15% hoặc 25-30% tư chất pet phụ; đã có giá trị thì chờ `ensurePetEat` |
| Dung Hợp | Lý do từ chối không tới người chơi; pet phụ đang có Chân Hồn vẫn bị tiêu hao | Kiểm tra pet phụ, trả lý do cụ thể |
| Nguyên Tố | Giá tự đặt theo `level²`; đổi sang chính hệ hiện tại vẫn mất bạc | Giá = 10% bảng bạc theo cấp; chặn trùng hệ |

"Ảo Hóa" ở đây là ảo hóa **tư chất**, không phải đổi ngoại hình.

## 3. Cụm 2 - Tiến Hóa

- **Tiến Hóa:** trước đây không cần kích hoạt Sách Tiến Hóa hay khóa pet. Nay bắt buộc cả hai.
- **Vũ Hóa:** luôn thành công 100%, bùa bảo hộ không có tác dụng, bước nhảy bằng Vàng miễn phí và sai mốc. Nay dùng bảng tỉ lệ, bùa 3911 và giá Vàng của client; thất bại lùi về bội số 3 gần nhất.
- **Khế Ước:** mỗi lần cộng 100 exp thay vì 20. Nay cộng 20, có cơ hội x2, x3.

## 4. Cụm 3 - Thiên Phú

- Ô 10, 11 không nâng được và mở sai điều kiện. Nay ô 10 cần ô 1-4 đủ 20 cấp, ô 11 cần ô 1-9 đủ 35 cấp.
- Khảm không kiểm tra cấp và phẩm chất đá.
- Tẩy từ một viên duy nhất vẫn được tính là hai viên. Hợp đá nhận cả mã đá giả.
- Không trừ Định Hướng Phù 4181 khi hợp có định hướng.
- Không khóa theo nhân vật, bấm nhanh có thể nhận hai lần.

## 5. Cụm 4 - Tụ Linh Bảo Thạch

- Luyện kỹ năng lên một chồng đá làm cả chồng cùng có kỹ năng. Nay tách riêng 1 viên.
- Khảm rồi tháo làm mất kỹ năng của đá.
- Kỹ năng đá không có tác dụng trong trận. Nay đủ 2 viên cùng kỹ năng thì kích hoạt, cả bị động và chủ động.
- `getPetStoneByEid` trả `-1` cho trang bị chưa khảm, khiến client bỏ món đồ khỏi ô.
- Khảm được vào đồ không phải của mình và khảm trùng thuộc tính.
- Phí Dung Hợp chỉ trừ bạc, trong khi panel ghi Ng.phiếu.
- **Nguồn đá:** Túi Thiên Phú Thạch và Túi Thú Thạch mở ra không cho đá. Nay cho đúng loại, cấp và thuộc tính ghi trên túi.

## 6. Cụm 5 - Đấu Pet

**PetArena** (mỗi RPC có bản thường và bản `...Activity`): `getPetArenaData`, `petArenaTicket`, `petArenaFight`, `petFightConf`, `getPetConf`, `getPetArenaConf`, `getPetArenaRank`, `getLastPetArenaRank`, `getPetRankAward`, `getPetArenaSysMsg`, `addPetFightNum`, `clearArenaCD`, `replayPetFight`, `petFightResultActivity`.

- Mùa giải là hằng số 1, nên không bao giờ có hạng hay thưởng tuần trước. Nay một mùa = một tuần.
- Lượt đấu không bị trừ, không có thời gian chờ, không làm mới theo ngày.
- Chỉ dùng 1 pet, bỏ qua đội hình 1-5 pet và lệnh AI đã lưu.
- Xóa chờ luôn mất 100 Vàng. Nay là `ceil(giây / 30)` như client hiển thị.
- Thưởng mùa 100000 Vàng là số tự đặt. Nay trả điểm đấu trường `round(hệ số × 1.02^(200 - hạng))`.
- Payload thiếu trường, sai nhóm cấp và sai điểm. `petArenaTicketActivity` và `petFightResultActivity` chưa đăng ký.

**Pet PVE**
- Kết quả dựa vào mốc lực chiến tự đặt, không dùng đội hình. Nay đấu thật bằng đội hình đã lưu.
- Khung replay sai định dạng.
- Khắc Văn không cộng chỉ số. Vật phẩm thưởng tầng chưa từng được phát.
- Giới hạn đổi KP bằng Vàng và mua lượt không khớp client; bấm nhanh đổi được hai lần.
- Lỗi không có thông báo.

## 7. Điểm do server tự quyết, cần bạn xem lại

Client không có số liệu cho những mục này:

1. **Khế Ước:** client chỉ ghi "có cơ hội x2, x3". Đang đặt x2 = 15%, x3 = 5%.
2. **Lính canh tháp:** cấp bằng số tầng, thêm 1 con mỗi 30 tầng, tối đa 5. Mô phỏng với đội 5 pet: cấp 20 qua tầng 90, cấp 60 qua 120, cấp 100 qua 143, cấp 150 qua 150. Pet cấp thấp leo khá cao, có thể cần tăng độ khó.
3. **Đấu trường sự kiện:** chu kỳ 4 tuần (3 tuần mở, 1 tuần nghỉ). Tên pet chủ lực trong các đoạn text của client không khớp nhau.
4. **Điểm:** giữ nguyên thắng +20, thua +5; trận sự kiện thêm +15/+5 điểm sự kiện.
5. **Kỹ năng Tụ Linh và mở túi ngẫu nhiên:** dữ liệu không có trọng số nên chia đều.

## 8. Chưa xử lý

- Câu "thạch kỹ năng thuộc tính chỉ khảm trên trang bị thuộc tính" không rõ nghĩa nên chưa áp dụng.
- Hộp trả phí 6667, 6671, 4595, 4596, 6516, 6736 và chìa khóa 4576: không có tỉ lệ trong dữ liệu, giữ nguyên.
- Mở nhiều túi cùng lúc: đá vẫn vào túi, nhưng panel đá chỉ cập nhật khi mở lại.
- Độ bền trang bị pet hiện không giảm trong trận, nên RPC sửa đồ hiếm khi cần.
- Ngoài phạm vi pet: replay của MCZD, Cross PK và PVP có cùng lỗi định dạng khung; minigame ghi nhầm nhật ký số 26.

## 9. File chính

- Cụm 1, 2: `internal/application/pet/{refine,virtualize,feather,evolution_feather,element_contract,fusion}.go`, `internal/domain/pet/attribute_points.go`, `handlers/pet/refine.go`
- Cụm 3: `internal/application/pettalent/`, `handlers/pettalent/`
- Cụm 4: `internal/application/petstone/`, `handlers/petstone/`, `statfeature/pet_stone_skill_bonus.go`, `domain/combat/skill_override.go`, `item/pet_stone_boxes.go`
- Cụm 5: `internal/application/petarena/`, `internal/domain/petarena/`, `application/combat/pet_duel.go`, `application/pet/{ppve_*,duel_team,carve_bonus}.go`, `handlers/{petarena,activity}/`
- Chung: `ws_notify_rpcs.go` (thêm 16 RPC notify của H5), `item/pet_repair.go`, `cmd/gameserver/main.go`

## 10. Kiểm tra

Log đầy đủ: `logs/build_test_fix42_20261223.log`.

- `go vet` và `go build` (amd64): đạt.
- `go test -p 4 -count=1`: 142 package đạt, 0 lỗi. Chạy trên `./cmd/... ./internal/... ./pkg/...` thay cho `./...`, vì `temp/cn_research/tools` (bị gitignore) vốn không biên dịch được.
- `go test -race -p 1` cho 19 package đã đổi: đạt.
- Comment nội tuyến trong `.go`: 0.
- Docker: `mcgame-server` Up, log không có lỗi.
- Test cũ của PetArena khẳng định luật sai (`fix27`, `fix31a`, `dual_emit`) đã được thay bằng `service_test.go`, `fix42_test.go` và `arena_contract_test.go`.
