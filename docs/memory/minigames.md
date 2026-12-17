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
