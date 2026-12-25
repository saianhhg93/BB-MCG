# FIX_55 — Ấn Thạch, HP/MP khi relog, bộ sao, bộ chữ ký, skill thần khí (Flash + H5)

Ngày 2026-12-25. Không đổi DDL, không có seed: mọi lỗi nằm ở code. Cần chú ý nhất là mục 5: **danh sách skill trong các pool `7-N` là suy luận**, không có nguồn gốc nào ghi.

## 1. Ấn Thạch DURRAS
- **Nguyên nhân:** `applyStoneSealBonus` chỉ cộng thuộc tính kết ấn. Thuộc tính của chính viên đá trong thạch bia chưa bao giờ được cộng.
- **Sửa:** cộng `proplNum` của từng viên, 10 lỗ × 12 vị trí (`stoneseal_bonus.go`). Khảm, tháo, gỡ nhanh đẩy `onUPP` + `onInitViewProp`.
- **Luật của client (`StoneSealPanel.refreshSelectPropTxt`, H5 `selectedLines`):** đá thạch bia **cùng loại** với ngọc ở lỗ tương ứng trên trang bị cho 0 điểm (dòng "(giảm)"). Vị trí không mặc trang bị thì đá không tính.
- **Lỗi kèm theo:** ngọc loại 3 là "Nhẫn" (`JEWEL_PROP_STAMINA`) nhưng server cộng thẳng vào HP; loại 6–14 (may mắn, kháng) bị bỏ qua. Nay dùng chung `domain/character/jewel_props.go`. Kháng lửa (11) và kháng băng (12) không có trường nào ở client nên không cộng.

## 2. HP/MP tụt khi relog
- **Nguyên nhân:** `hydrateCharacterState` gọi `RefreshRuntimeStats`, kẹp HP/MP theo chỉ số gốc ngay lúc đọc DB.
- **Sửa:** lúc đọc DB chỉ tính lại chỉ số. Lúc đăng nhập mới kẹp, theo HP/MP tối đa đã gồm trang bị, statfeature và buff.
- **Cùng loại lỗi, đã sửa:** túi máu, hồi máu mê cung, về điểm an toàn, thao tác `set_combat_stats` của trang admin, danh sách Pet và Pet đi theo. Hai test cũ (`character_repository_scan_test`, `player_action_character_runtime_stats_test`) đòi đúng hành vi sai này nên đã đổi kỳ vọng.
- HP đã bị cắt trước bản vá không tự khôi phục; nhân vật cần hồi máu một lần.

## 3. Bộ lấp lánh 8/9/10 sao
- **Nguyên nhân:** `starType` luôn bằng 0 và không có phần cộng.
- **Sửa:** lấy sao thấp nhất của **12 vị trí trang bị thường** (sid 1–12). Không tính cánh, thời trang, phi hành, găng thu thập, thần khí.
- Công VL và MP / HP: 8★ +5%/+10%, 9★ +10%/+20%, 10★ +15%/+30%.
- Client chỉ hiển thị `starType`, không có hàm tính bộ. Danh sách 12 ô dựa trên `EQUIP_POSITION` 1–12 và bản server cũ trong `_old`.

## 4. Bộ chữ ký
- **Nguyên nhân:** (a) chỉ xét 11 ô; (b) Trác Việt chỉ đọc từ `q`, nên món có `q=0` và `preNameType=5`, hoặc `q` lưu dạng chữ, bị coi là thường, tức cam Trác Việt còn 30% HP; (c) bộ lẫn cam thường với tím Trác Việt bị hạ sai bậc.
- **Sửa:** mỗi món có bậc = (mã màu − 2) × 5 + tiền tố, lấy bậc thấp nhất, xét đủ 12 ô.

| Bậc | `qualityType` | Công | HP |
|---|---|---|---|
| Trác Việt Lam | 10 | 2% | 10% |
| Hỗn hợp Tím | 11 | 5% | 10% |
| Trác Việt Tím | 15 | 8% | 16% |
| Hỗn hợp Cam | 16 | 15% | 30% |
| Trác Việt Cam | 20 | 20% | 40% |

Phần trăm cùng chỉ số được cộng lại rồi nhân một lần: Trác Việt Cam + 10★ = Công +35%, HP +70%.

## 5. Skill thần khí
- **Nguyên nhân:** (a) so `SlotIndex` (14–19) với số vị trí (15–20) nên thần khí chính không bao giờ cấp skill; (b) thần khí phụ bị bỏ qua; (c) thần khí tạo ra không có skill ở `t1..t10`; (d) không chỗ nào cộng chỉ số của skill bị động; (e) đổi thần khí không gỡ skill của món cũ.
- **Sửa:** `SkillGranter.Sync` đưa danh sách skill về đúng những món đang mặc và còn độ bền, chạy khi mặc, tháo, đổi, sửa, phân giải, chuyển, đặt lại skill và đăng nhập. Skill bị động cộng vào chỉ số ở bảng nhân vật và trong trận.
- Thần khí cũ được gán skill một lần, ở lần đầu mặc hoặc đăng nhập khi đang mặc; sau đó giữ nguyên.
- `t1..t10` của thần khí không còn bị đọc như ngọc khảm.

### Phần suy luận
> Đã được thay bằng danh sách của cẩm nang chính thức: [FIX_56](FIX_56_ARTIFACT_SKILLS_OFFICIAL_GUIDE.md).

Cột `artifactSkill` ghi `4879|7-2|7-3|7-4` (chính) hoặc `7-11` (phụ). `7-N` là mã pool, nhưng nội dung pool không có trong bảng, client hay dữ liệu H5. Cách đang áp dụng:

| Loại | Cách gán | Căn cứ |
|---|---|---|
| Chính, `t1` | Skill ghi thẳng trong template | Dữ liệu |
| Chính, `t2..t4` | Ngẫu nhiên, không trùng, trong 13 bị động có chuỗi cấp 1–3, bắt đầu từ cấp 1 | Suy luận |
| Phụ, `t1` | Ngẫu nhiên trong 8 họ bị động, bậc theo màu (thường / Trung Cấp / Cao Cấp) | Suy luận |

Năm họ của thần khí phụ **không được gán** vì server chưa có hiệu ứng tương ứng: Nộ Mục, Tụ Tài, Tu Hành, Ảo Linh, Chiến Phách. Nếu có danh sách gốc, chỉ cần sửa bảng trong `internal/domain/magicweapon/skills.go`; món đã gán thì giữ skill cũ.

## Kiểm chứng
- `go vet`, `go build`: exit 0. `go test -p 4 -count=1 ./...`: PASS toàn bộ, gồm `deploytool`. `-race` trên các package đã chạm: 0 data race.
- Test `TestFIX55_*`: thạch bia ±10 Xảo (Flash và H5), 120 viên = +1200, HP 1.733.748 giữ nguyên qua đăng nhập, 8/9/10★ thiếu từng món, 5 bậc chữ ký, hai bộ cùng lúc, mặc/tháo thần khí (Flash và H5), tất cả các nguồn trong trận.
- `mcgame-server` đã rebuild, `Up`, log khởi động không có lỗi.
- **Chưa thử trong game.** DB cục bộ không có `donk666`, nên các con số trên lấy từ test.

Log: `logs/build_test_fix55_20261225.log`.
