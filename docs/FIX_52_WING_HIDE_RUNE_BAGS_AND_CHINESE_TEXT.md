# FIX_52 — Ẩn Cánh (`setWingHide`), 4 Túi Phù Văn trên Flash & Dịch Chữ Trung Còn Lại

- **Ngày thực hiện:** `2026-12-24`
- **Các commit local:**
  - Task 1 (`setWingHide`): `f3834996`
  - Task 2 (4 túi phù văn trên Flash): `030a9ae1`
  - Task 3 (Dịch 163 trường chữ Trung/lỗi font còn lại + bất biến combat 100%): `d5e09f19`
- **Sao lưu trước khi sửa:** `temp/backups/phase1_20261224/` (DB `full.dump` + `text_tables.sql`, 2 SWF Flash, 170 file XML H5 + `sha256.csv`).

---

## 1. Task 1 — RPC `setWingHide` (Ẩn/Hiện Cánh)

- **Vấn đề:** Trước FIX_52, nút ẩn/hiện cánh trên client gọi `setWingHide` nhưng server chưa có handler (`docs/memory/wing-and-feather.md` ghi nhận thiếu), nên trạng thái ẩn cánh không được lưu và không áp dụng vào ngoại hình nhân vật.
- **Giải pháp:**
  - Thêm helper dùng chung `internal/application/item/wing_visibility.go` (`WingHiddenFromCharacter`, `WingHiddenFromSettings`, `ApplyWingVisibilityToAppearance`).
  - Thêm handler `internal/presentation/rtmp/handlers/item/wing_hide.go` (rate limit `400ms` trong `internal/infrastructure/rtmp/dispatcher.go`), lưu cờ `wingHide` vào `interfaceData`.
  - Áp dụng ẩn cánh nhất quán trên `ResolveBattleAppearance`, `scene/service.go`, `auth/settings.go`, `auth/login_payload.go`, `item/appearance.go`, `wing/outcome.go` (không tự broadcast hiện cánh khi đang ẩn sau nâng cấp/nhuộm), và `dress/fake.go`.
  - Chỉ ẩn phần hiển thị (`resCode`), **không** thay đổi chỉ số trang bị hay lông vũ.

## 2. Task 2 — Sửa Tên & Mô Tả 4 Túi Phù Văn Bị Đảo trên Flash

- **Vấn đề:** Trong client Flash (`frontend/s/sv/6a41a5ba5c0006ab4e0c1321a2b05027` và `ChFields.swf` `frontend/s/res/73d7c51b6d3b9dd6252ba98408212f90`), 4 túi phù văn (`5187, 5188, 5193, 5194`) bị đảo tên/mô tả so với DB và H5.
- **Giải pháp:**
  - Bổ sung `scripts/patch_item_text/rune_bags.go` (+ `rune_bags_test.go`), sửa `rows.go` (cập nhật offset khi splice làm đổi độ dài uvarint header), `swf.go` (chỉ chạy `patchRuneBagNames` trên SWF thật khi `skillXML != nil`, và bỏ qua `patchRuneBagDescriptions` trên SWF giả không chứa bảng `description`).
  - Đổi **đúng 4 dòng theo ID** trong `TBL_ITEM_TEMPLATE` (`6a41...`) và `fields[29]` (`73d7...`):
    - `5187`: `Túi Quà Phù Văn Giảm STVL Tím` / `Mở nhận 1  Phù Văn Giảm STVL Tím`
    - `5188`: `Túi Quà Phù Văn Tăng STMP Tím` / `Mở nhận 1  Phù Văn Tăng STMP Tím`
    - `5193`: `Túi Quà Phù Văn Giảm STVL Tím (Pet)` / `Mở nhận 1  Phù Văn Giảm STVL Tím (Pet)`
    - `5194`: `Túi Quà Phù Văn Tăng STMP Tím (Pet)` / `Mở nhận 1  Phù Văn Tăng STMP Tím (Pet)`
  - Không thay đổi `data_tbl_item_award`. Diff toàn bộ 86 bảng `GameData` chỉ có duy nhất `tbl_029.json` với đúng 4 dòng trên; diff `ChFields.as` chỉ có đúng 4 dòng mô tả trên.

## 3. Task 3 — Dịch 163 Trường Chữ Trung / Mojibake Còn Lại (Bất Biến Combat 100%)

- **Phạm vi:** 86 `skill.description`, 12 `skill.info`, 10 `buff.name`, 10 `buff.description`, 4 `quest.name`, 11 `quest.info`, 21 `quest.start_text`, 6 `quest.complete_text`, 2 `quest.a_script_text`, 1 `npc.on_service_text` (NPC `2279`).
- **Đối chiếu nguồn:**
  - Bản VPT VN chính thức (`vpt_tables` + `vpt_chfields/scripts/ChFields.as`) cũng chứa đúng nguyên văn chữ Trung/mojibake ở cả 163 ID này (`VPT_CLEAN=0`, `DONOR_HIT=0`).
  - Với các dòng bị cắt lỗi font (`2360, 2361, 2379, 3696, 3701, 3706, 3774, 3820-3822, 4019, 4029, 4030, 10201-10210, 5399, 5404`), đã khôi phục phần đuôi theo bản gốc `lezi_chfields/scripts/ChFields.as`.
  - Với 4 nhiệm vụ đổi chữ (`4596, 4597, 5094, 5095`), đã đối chiếu `data_tbl_quest_require` (`1848 Chúc`, `1849 Mừng`, `1850 Năm`, `1851 Mới`, `2090 Chữ (Xuân)`, `2091 Chữ (Tiết)`, `2065 Vạn`, `1854 Sự`, `2066 Như`, `2067 Ý`).
  - Với 7 skill (`6432–6435, 6437–6439`) có câu mô tả lạc đề (lời tình tứ), sau nghiệm thu đã thay bằng câu được người dùng duyệt: `"Kỹ năng đặc biệt dùng trong chiến trường công thành."` (không có trong nguồn chính thức; không làm lệch combat).
  - Sau nghiệm thu (`2026-12-24`), đã chỉnh **22 trường** (10 trường chuẩn hóa tên vật phẩm/NPC/địa danh/bộ chữ, 7 skill công thành, 5 cải thiện câu chữ `buff.2332–2334`, `skill.6398`, `skill.6424`); tất cả đều giữ `diffs=0` trong `TestFix52CombatInvariance` nên đã cập nhật đồng bộ cả DB lẫn Flash/H5.
- **Bảo vệ công thức Combat (`internal/application/combat/text_translation_snapshot_test.go`):**
  - Chụp toàn bộ `4,934` skill và `3,218 × 2 = 6,436` buff spec trước và sau khi áp bản dịch.
  - Phát hiện **14 skill** (`3696, 3701, 6379, 6401, 6406, 6408, 6409, 6410, 6417, 6423, 6425, 6426, 6428, 6429`) làm thay đổi trường tính toán combat (ví dụ: `3696/3701` `KillHealLostPct: 0 -> 30`, `6428` `multiplier: 1 -> 3`, `6429` `multiplier: 1 -> 2`).
  - Đánh dấu 14 skill này là `"client_only": true` trong `scripts/patch_item_text/fix52_translations.json`: **giữ nguyên trong DB** (đảm bảo `combat_before.json` và `combat_after.json` trùng SHA-256 100%: `26E9159AD808E7520030B31FB43CEE95DA5F7E8ADD62E4461297E542734D6A7A`), chỉ dịch trên client Flash & H5. Đã kiểm tra `SkillTemplateToDTO` (`internal/domain/skill/skill.go:174`) có **0 caller** trong `internal/`.
- **Cơ sở dữ liệu:**
  - Seed `supabase/seeds/zzz_fix52_remaining_chinese_text.sql` (đã thêm vào `supabase/seeds/auto_apply_seeds.txt`) cập nhật đúng **149** câu, chạy lần 2 báo `UPDATE 0` toàn bộ `149` lệnh với MD5 4 bảng trùng khớp 100%.
  - Đã kiểm thử `temp/fix52/rollback_text.sql` trong transaction (`BEGIN ... ROLLBACK`): cả 4 bảng khôi phục đúng MD5 ban đầu.
- **Client Flash & H5 (`scripts/patch_item_text/`):**
  - Mở rộng `pool.go` (`int` constant pool + `pushID` hỗ trợ `opPushByte`/`opPushShort`/`opPushInt`), bổ sung `fix52_translations.json` (nhúng qua `//go:embed`), `fix52_text.go`, `fix52_text_test.go`, cập nhật `main.go` thêm `quest.xml` và `npc.xml`.
  - Vá theo đúng ID dòng (124 dòng `ChFields.swf`, 39 dòng main SWF `GameData`, 163 dòng H5 XML + `.gz` + `index.xml`). Chạy 2 lần cho SHA-256 giống hệt nhau trên cả 12 file.
  - Kiểm tra lại: **0** chữ Trung còn trong phạm vi ở H5 XML (`skill.xml`, `buff.xml`, `quest.xml`, `npc.xml`), **0** chữ Trung còn trong 124 dòng `ChFields.as`, **0** chữ Trung còn trong DB (ngoài đúng 14 skill `client_only`).

## 4. Lưu ý triển khai trên máy khác

Trong kho git này, các file SWF Flash và XML H5 đã được theo dõi (`tracked`) và đã được commit trực tiếp. Tuy nhiên, nếu triển khai ở môi trường mới giải nén lại SWF/XML gốc hoặc chạy lại `scripts/sync_h5_xml`, **bắt buộc phải chạy lại `bin/patch_item_text.exe -root .`** (và xóa cache trình duyệt/Flash do Nginx cache `/s/res/` dài hạn).

## 5. Rollback

- **Code:** `git revert` commit tương ứng (`d5e09f19`, `030a9ae1`, `f3834996`).
- **DB:** chạy `temp/fix52/rollback_text.sql` rồi khởi động lại server.
- **SWF/XML:** khôi phục từ `temp/backups/phase1_20261224/` và đối chiếu `sha256.csv`.

## 6. Giới hạn còn lại

- Các bước kiểm tra trực tiếp trong game trên Flash/H5 (`TASK.md §6`) chưa được chạy thủ công ở môi trường này — cần người dùng nghiệm thu trong game sau khi xóa cache Flash.
- Các bảng/cột chữ Trung ngoài phạm vi (`sceneitem_template.name=390`, `npc.script_off=192`, `guide.prompt_text=45`, `guide.sc_qname=34`, `skill_type.name=11`, `mineral_template.description=10`, `creature.msg=4`, `skill_kind.name=4`, `npc.at=3`, `quest.qtest=1`, `sceneitem_instance.name=1`) chưa nằm trong phạm vi FIX_52.
