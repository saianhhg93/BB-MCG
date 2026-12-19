# FIX_31C — Rà soát & xử lý 8 nút hoạt động "chưa hoạt động"

- **Ngày:** 2026-12-19
- **Phạm vi:** Rà soát toàn bộ `ActivityCanvas.as` (`ACTIVITY_STYLE_ARR` IDs `0..83`), `GamePredef.as`, `Language.as`, H5 `index.0323f.js`, và `data.data_tbl_activity` cho nhóm 8 nút người dùng báo chưa hoạt động.
- **Đánh giá `PRODUCTION_DESIGN.md`:** Đã rà soát — chỉ thêm 4 file XML tĩnh nhỏ, tắt 7 slot legacy chết trong DB, và chuẩn hóa schema JSON/AMF0 của `ExtractCard`; không thêm goroutine/ticker/bảng DB mới, không cần điều chỉnh.

---

## 1. Hiện tượng

Người dùng test trên Flash Client báo 8 nút trên thanh hoạt động bấm không có phản hồi / không hoạt động:
Thượng Viện, Tích lũy tiêu hao (`ID 4`), Sự kiện (rương ngọc), Heo đất tiết kiệm (`ID 11` / `36`), Quà tân thủ (`ID 10`), Gian hàng tranh mua (`ID 8`), Tranh bá liên server (`ID 31`), và Lật chữ nhận quà (`ID 37`).

---

## 2. Nguyên nhân gốc rễ & Kết quả phân loại

Quét toàn bộ `ActivityCanvas.as::activityClick` (`0..83`) xác định **chính xác 7 ID không có `case` xử lý click** (bấm vào không phát RPC và không mở panel trên Flash):

| Nút / Tên | ID | `ACTIVITY_STYLE_ARR` | Có `case`? | Nguyên nhân & Xử lý |
|---|---|---|---|---|
| **Sự kiện** (rương mở có ngọc) | `3` | `BtnTestAct` | Không | `DEAD_SLOT` → tắt `enable = false`. |
| **Tích lũy tiêu hao** | `4` | `BtnConsumeAct` | Không | `DEAD_SLOT` → tắt `enable = false`. |
| **Thượng Viện** (bàn tính + thỏi vàng) | `6` | `BtnBussinessAct` | Không | `DEAD_SLOT` → tắt `enable = false`. |
| *(Boss Thế Giới cũ)* | `7` | `BtnWBAct` | Không | `DEAD_SLOT` → tắt `enable = false` (Boss Thế Giới thật là `ID 15`). |
| **Gian hàng tranh mua** | `8` | `BtnLimitAct` | Không | `DEAD_SLOT` → tắt `enable = false`. |
| **Quà tân thủ** | `10` | `BtnNewPlayerAct` | Không | `DEAD_SLOT` → tắt `enable = false`. |
| **Heo đất tiết kiệm** (Quỹ đầu tư) | `11` | `BtnFundAct` | Không | `DEAD_SLOT` → tắt `enable = false` (`ManagePlan` thực tế nằm ở `WelfarePanel` = `ID 1`). |
| **Tranh bá liên server** | `31` | `BtnKuaFuJingJi` | **Có** | `CrossFightPanel.getRemoteInfo()` 404 vì thiếu `frontend/s/sv/profile/pk/{5v5,5v5charactor,vs,pkconfig}.txt` nên `onGetLastScore` không bao giờ bật `visible = true`. |
| **Đào Kho Báu** (Tụ Bảo Bồn) | `36` | `Jubaopen` | **Có** | Mở bình thường; gỡ push thừa `onFreshCharTreasureBowl` sai schema trong `InitTreasureBowl`. |
| **Lật chữ nhận quà** | `37` | `Fanpai` | **Có** | `extractCardActivityGetData` thiếu `{date, freeTime, config, rule, flag, award}`; `ExtractCardActivityExtract` trả item ID thay vì `gid` `1..18` trong `rule` và không miễn phí lượt đầu; `ExtractCardActivityGetAward` chặn `lvl == 0` và thiếu `data`/`award` đầy đủ. |

---

## 3. Giải pháp

1. **Seed tắt 7 slot legacy chết:** `supabase/seeds/zzz_fix31c_disable_dead_activity_slots.sql` đặt `enable = false` cho `ID IN (3, 4, 6, 7, 8, 10, 11)`.
2. **`ID 31` — Tranh bá liên server:** Tạo 4 file XML tĩnh dưới `frontend/s/sv/profile/pk/`: `5v5.txt`, `5v5charactor.txt`, `vs.txt`, và `pkconfig.txt` (`<type>0</type>` để `loadCompleteConfig` gọi `crossPKMobaiGetScore` → `onGetLastScore` → `visible = true`).
3. **`ID 37` — Lật chữ nhận quà (`internal/application/phase6events/treasure_card_frontline.go`, `panel_inits.go`):**
   - Thêm `extractCardRule` (18 chữ câu đối `"1".."18"`), `buildExtractCardConfig` (`key: "1"`, `str_up/down/left/right`), `extractCardAwardCatalog` (tầng `0..3`), `buildExtractCardFlag`, `buildExtractCardAwardMap`.
   - `ExtractCardActivityGetData`: trả đủ `{date, day, left, freeTime: 1, config, rule, flag, award}`.
   - `ExtractCardActivityExtract`: lượt đầu miễn phí mỗi ngày ICT (`freeUsed < 1`), các lượt sau trừ 20 vàng; trả `gid` trong `1..18` khớp `rule` kèm `flag`.
   - `ExtractCardActivityGetAward`: chấp nhận `lvl` `0..3`, kiểm tra `drawn >= lvl` và `dbuy < limit`, cấp đúng vật phẩm từ catalog, trả `{flag: true, data, award}`.
4. **`ID 36` — Tụ Bảo Bồn (`internal/presentation/rtmp/handlers/phase6events/panel_inits.go`):** Gỡ bỏ `_ = ctx.Connection.SendCallback("onFreshCharTreasureBowl", payload)` trong `InitTreasureBowl`.

---

## 4. Cách kiểm tra

- **SQL live verification:** `ID 3, 4, 6, 7, 8, 10, 11` = `f`; `ID 31, 36, 37` = `t`.
- **HTTP live verification:** `curl` trả `200` cho cả 4 file `http://localhost:8888/s/sv/profile/pk/{5v5,5v5charactor,vs,pkconfig}.txt`.
- **Unit & Regression Tests:** `internal/application/phase6events/fix31c_test.go`, `internal/presentation/rtmp/handlers/phase6events/fix31b_test.go`.
- **Log build & test:** `logs/build_test_fix31c_20261219.log`.
- **Docker rebuild:** `docker compose -f docker/docker-compose.yml up -d --build mcgame-server`.
