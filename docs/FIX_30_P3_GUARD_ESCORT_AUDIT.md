# `FIX_30` — Đợt 4 (P3): Kiểm Tra Tính Năng Áp Tiêu / Hộ Tống (`Độc lập #10`)

> **Ngày hoàn tất:** 2026-12-19  
> **Phạm vi:** `1` mục P3 từ [`ACTIVITIES_AUDIT.md`](reports/ACTIVITIES_AUDIT.md) — `Độc lập #10` (**Guard / Escort — Áp Tiêu / Hộ Tống**).  
> **Kết luận:** **`NOT_APPLICABLE` / `NO_CLIENT_SUPPORT`** — Cả Flash client, H5 client, seed dữ liệu DB lẫn Go server đều **không có** UI/RPC/NPC cho hệ thống Áp Tiêu / Hộ Tống. Theo nguyên tắc Anti-Hallucination (`CLAUDE.md`), **không tự chế tạo code/RPC**.  
> **Log xác minh:** [`logs/build_test_fix30_20261218.log`](../logs/build_test_fix30_20261218.log)  
> **Rà soát `PRODUCTION_DESIGN.md`:** Không có thay đổi code, DB hay tài nguyên runtime; không ảnh hưởng tới kiến trúc chịu tải.

---

## 1. Hiện tượng

Trong [`ACTIVITIES_AUDIT.md`](reports/ACTIVITIES_AUDIT.md#L104), mục `[Độc lập #10]` ghi nhận chưa có handler/service/DB cho tính năng **Guard / Escort (Áp Tiêu / Hộ Tống)** và yêu cầu kiểm tra `docs/client/` cùng H5 client xem phiên bản game này có hỗ trợ hay không trước khi thiết kế.

---

## 2. Nguyên nhân gốc rễ / Kết quả khảo sát

Đã quét toàn bộ mã nguồn client và dữ liệu game theo bộ từ khóa đa ngôn ngữ (`Áp tiêu|Hộ tống|tiêu xa|vận tiêu|yabiao|husong|escort|convoy|押镖|护送|Tiêu sư|Biao|guard`):

| Nguồn sự thật | Số kết quả khớp thật | Kết quả khớp giả (false positive) & lý do loại trừ |
|---|---|---|
| Flash client (`docs/client/**/*.as`) | **0** | `Language.as` (`PANEL_PETGUARD`, `PANEL_PETGUARDINSIDE`, dòng `405-406`, `8605-8630`) là tính năng **Chiến Thú Hộ Vệ** (PetGuard — gắn thú hộ vệ, đã triển khai sẵn trong server). |
| H5 client (`frontend/h5/assets/main/index.*.js`) | **0** | Không có panel, RPC, callback hay string liên quan Áp Tiêu / Hộ Tống. |
| H5 XML (`frontend/h5/data/*.xml`) | **0** | `quest.xml:1724` (quest `3303` *Thất Lạc Thần Bí 14-11*, `type=4`) chỉ là lời thoại cốt truyện thông thường, không có cơ chế xe tiêu/hộ tống. |
| DB Seeds (`data_tbl_activity.sql`) | **0** | `id=55` (*Tiêu trừ hoàn lạc* — TripleTown) và `id=79` (*Đại tiêu trừ* — XCDS) là game ghép 3 (match-3). |
| DB Seeds (`data_tbl_npc.sql`) | **0** | Không có NPC *Áp Tiêu / Hộ Tống / Tiêu Sư / Vận Tiêu*. |
| Go Backend (`internal/**/*.go`) | **0** | Không có stub, handler hay hằng số cho `yabiao`/`husong`/`escort`/`convoy`. |

---

## 3. Giải pháp

- Đánh dấu mục `Độc lập #10` là **`NOT_APPLICABLE` (`NO_CLIENT_SUPPORT`)** trong Master Plan [`2026-12-18_02_ACTIVITIES_AUDIT_FIX_PLAN.md`](plans/2026-12-18_02_ACTIVITIES_AUDIT_FIX_PLAN.md).
- Giữ nguyên codebase và database — **không tạo RPC/UI/bảng DB giả** không có client hỗ trợ.

---

## 4. Cách kiểm tra

Các lệnh tìm kiếm PowerShell `Select-String` đã chạy trực tiếp trên workspace được lưu đầy đủ trong [`logs/build_test_fix30_20261218.log`](../logs/build_test_fix30_20261218.log). Không thay đổi file `.go` hay `.sql` nên không cần rebuild `mcgame-server` (đang chạy bản `FIX_29` ổn định với `92` bảng / `179,782` bản ghi).
