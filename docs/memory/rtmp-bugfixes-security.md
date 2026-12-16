# RTMP Bugfixes, Secondary Password Security & Launcher

- **Secondary password F4 hardening (`internal/domain/auth/account.go`):** Removed `DefaultSecondaryPasswordMD5` fallback (`"123456"`). New accounts start with empty `SecondaryPassword`, `CheckSecondaryPassword` rejects unset accounts and supports both bcrypt (`IsBcryptHash`) and constant-time MD5 comparison.
- **4 Flash/RTMP fixes:**
  - `internal/infrastructure/rtmp/db_line_provider.go` (`buildLineListDTOs`): normalizes 1-based line IDs to 0-based `wireID` unless a `0` ID exists.
  - `internal/presentation/rtmp/handlers/auth/characters.go` (`GetLineInfo`): does not emit `onIcl` on the global `tcn/` connection.
  - `internal/presentation/rtmp/handlers/auth/login_callbacks.go` (`sendLoginStateCallbacks`): omits premature `updateWSPPanel` push before the client WSP UI is initialized.
  - `internal/presentation/rtmp/handlers/activity/icon_panels.go` (`sendActivityCallback`): guards `method == ""` to prevent `ReferenceError #1069`.
- **Windows builds & launcher:** Host Go on 32-bit `windows/386` requires `GOARCH=amd64` for `go build` / `go test` due to 64-bit item/RTMP constants. `cmd/launcher` launches `flashplayer_32_sa.exe` / `flashplayer_32_sa_debug.exe` with `launcher.json`.
