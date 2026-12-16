# RTMP Bugfixes, Secondary Password Security & Launcher

- **Secondary password F4 hardening (`internal/domain/auth/account.go`):** Removed `DefaultSecondaryPasswordMD5` fallback (`"123456"`). New accounts start with empty `SecondaryPassword`, `CheckSecondaryPassword` rejects unset accounts and supports both bcrypt (`IsBcryptHash`) and constant-time MD5 comparison.
- **4 Flash/RTMP fixes:**
  - `internal/infrastructure/rtmp/db_line_provider.go` (`buildLineListDTOs`): normalizes 1-based line IDs to 0-based `wireID` unless a `0` ID exists.
  - `internal/presentation/rtmp/handlers/auth/characters.go` (`GetLineInfo`): does not emit `onIcl` on the global `tcn/` connection.
  - `internal/presentation/rtmp/handlers/auth/login_callbacks.go` (`sendLoginStateCallbacks`): omits premature `updateWSPPanel` push before the client WSP UI is initialized.
  - `internal/presentation/rtmp/handlers/activity/icon_panels.go` (`sendActivityCallback`): guards `method == ""` to prevent `ReferenceError #1069`.
- **Windows builds & launcher:** Host Go on 32-bit `windows/386` requires `GOARCH=amd64` for `go build` / `go test` due to 64-bit item/RTMP constants. `cmd/launcher` launches `flashplayer_32_sa.exe` / `flashplayer_32_sa_debug.exe` with `launcher.json`.

- **Initial secondary password & GiftBox/Activity fixes (`FIX_07`):**
  - `NewAccount`, `/api/register`, and `/api/accounts` initialize `secondary_password` to `InitialSecondaryPasswordMD5` (`md5("123456")`), while `CheckSecondaryPassword` continues to reject empty/unset strings (preserving F4 hardening).
  - `internal/application/item/effect_gift_box.go` supports Vietnamese named creature boxes, item-selection boxes (`TableType: 29` via `GetAllItems()`), and generic pet-tier boxes such as ID `6050` (`"12 pet lam"` -> 12 preferred classic pets at quality `15`), returning `ErrCannotUseItem` if unmatched.
  - `internal/presentation/rtmp/handlers/activity/`: added `getJXHDAward` (`onGetJXHDAward`) and `getMonthlyWelfare` (`onGetMonthlyWelfare`), and disabled 37 unimplemented rows in `data.data_tbl_activity` via `supabase/seeds/zz_activity_enable_defaults.sql`.
- **JXHD Responder & `itemMultitoSel` Key (`FIX_08`):**
  - `GetJXHDAward` returns `[]interface{}{activityKey, []interface{}{}}` directly for `JXHD.as` `Responder` without calling `SendCallback("onGetJXHDAward", ...)` (which does not exist on `CallBack`).
  - `UseItem` sends `usedItem.ID` (the `_core.data.sList[id]` key) as the 2nd arg of `itemMultitoSel` instead of `slotSID` so `MultiItemPanel.setItemList` renders choices properly.
