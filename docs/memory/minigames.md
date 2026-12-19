# Mini-Games System (`FEAT_08B`)

- **Report:** [FEAT_08B_MINIGAMES.md](../FEAT_08B_MINIGAMES.md)
- **Migration:** `supabase/migrations/20261216172059_feat_08b_minigames.sql` (`player.minigame_rankings`, `player.quiz_tickets`, `5` `SET search_path TO ''` functions)
- **Stat Feature:** `FeatureMinigame = "minigame"` in `internal/domain/statfeature/statfeature.go`
- **Static Getters:** `GetAnswer` / `ListAnswers` in `internal/gamedata/phase6_getters.go` (`data_tbl_answer`, `3,627` rows)

## Clusters (52 RPCs across `application/minigame` & `handlers/minigame`)
1. **Duiduipeng (`5`) & Sudoku (`4`):** `onMinusTimeDuiduipengGame` MUST emit `flag: false` per both Flash & H5 wire checks.
2. **SmallGame (`4`), HorseRace (`4`), Monopoly (`3`):** SmallGame keys `"hideAndSeek"|"TwoSame"|"magicPower"|"speed"`; `saveSmallGame` returns both `state` (H5) and `flag` (AS3).
3. **Diabetes (`6`), Wasteland (`5`), XCDS (`7`):** `6×12` & `9×18` match-3 cascade boards, Wasteland water-source `index=3` exclusion, XCDS item IDs `6637..6642` + `CurrencyXcds2403p`.
4. **TripleTown (`4`) & Hula (`1`):** Map `87` (`tripleTwonSync`/`tripleTwonTurnInfo`, noting client typo `Twon`/`TrunInfo`) and Map `76` (`onGetHulaData`).
5. **Quiz / Tickets / MQDT / CardGame (`9`):** Uses `ListCharacterFeatureStates`/`UpsertCharacterFeatureState`, DB-backed `player.quiz_tickets`, `data_tbl_answer`, and `CurrencySummerGame` rewards.

## `FIX_18` Exploit Guards (2026-12-18)
- `SmallGame`: `SaveSmallGame` enforces `playTimes < playTotalTimes`; `GetSmallGameAward` grants only delta `(wins - rewardedWins, losses - rewardedLosses)`; `GetSmallGameStepAward` enforces once-per-day `smallgameStepClaimed`.
- `Monopoly`: `MonopolyBoxAward` requires & clears `pendingRoll`; `MonopolyStartAward` requires & clears `pendingStartAward` (set only when `MonopolyGo` wraps `>= 18`).
- `Duiduipeng` & `Sudoku`: track `claimedScore` and grant only positive score deltas (`claimed = false` reset on move removed).
- `TripleTownChangeTurn` rejects when `turnChance <= 0`; `XCDSEndThisRound` rejects duplicate `state == 2` calls; `XCDSStartNewRound` enforces `rounds < 20`.

## `FIX_24` Unified `CardGamePoker` ("Thẻ bài pha lê", 2026-12-18)
- Consolidated all 5 RPCs (`initCardPlayPanel`, `startGame`, `changeCard`, `getCardAward`, `addPlayTime`) from 3 packages (`phase6events`, `minigame`, `social`) into `internal/application/minigame/card_game.go` + `internal/presentation/rtmp/handlers/minigame/card_game.go` under a single per-day `FeatureMinigame["cardGame"]` state and `cardLocks` per-character lock (all Responder RPCs on Flash & H5).
- Fixed deal & swap face range to strictly **`1..6`** (`cardFaceCount = 6`; Flash `_cardImage[0..6]` and H5 `CARD_RES` only have 6 faces, fixing missing 4th card slot).
- Fixed `initCardPlayPanel` (`{"flag", "now", "max": 5, ...}`), `changeCard` swap cost (`changeTime * 5` gold, returns `nil` on error and `onUPP({"gold"})`), `addPlayTime` VIP-scaled cap (`10 + pmLevel*5`, gold `20..40`), and `getCardAward`:
  - Uses per-round `active` anti-dupe guard (allowing up to `max` plays/day rather than blocking after 1 claim/day).
  - Evaluates hand ranks `1..9`, credits `char.SoulPoints` (`ceil(base * (1 + (level-60)*0.0125) / 2)`), and emits `onAddMoney(charID, "soulPnt", award, char.SoulPoints)`.

## `FIX_27` `XCDS` Real Handlers & Scene Transport (2026-12-18)
- Removed `getXCDSData` / `XCDSGetRank` stubs from `handlers/activity/icon_panels.go` and implemented `XCDSGetData`, `XCDSGetRank` (querying `s.seasonKey()`, emitting `r/rank/cid/sn/name/s/score`), and `XCDSOpenShop` (`onOpenShop(127)`) in `application/minigame/xcds.go` + `handlers/minigame/summer_xcds.go`.
- `XCDSEndThisRound` uses explicit `roundSettled` flag instead of `state == 2` so ending after `leftNum == 0` still calculates and awards `score`.
- `HulaEntraHole` and `TripleTownEnter` in `handlers/minigame/tripletown_quiz.go` use `rtmputils.TransportToScene` (`onSceneEnter`) instead of `onChangeScene`.

## `FIX_28` TripleTown & Hula Gameplay Interactions (`2026-12-18`)
- Added `internal/application/minigame/tripletown_hula_actions.go` and registered `tripleTownNpcBattle`, `tripleTownNpcSwap`, `hulaAskBattle`, `hulaChangeColor`, `hulaNpcAward` in `handlers/minigame/{handler,tripletown_quiz}.go` (and suppressed WS `_result` in `ws_notify_rpcs.go`).

## `FIX_29` SummerGames Smoke Verification (`2026-12-19`)
- Added `internal/application/minigame/summer_games_fix29_test.go` verifying all 6 SummerGames (`ID 46`: `Duiduipeng`, `Sudoku`, `HorseRace`, `Monopoly`, `Diabetes`, `Wasteland`) run cleanly with `nil` repos (events kept `enable=false` in DB for GM toggle).
