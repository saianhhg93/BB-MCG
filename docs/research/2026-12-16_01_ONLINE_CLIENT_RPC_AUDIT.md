# Online Client RPC Audit (`mch5.beyonderluu.com` v0.16.7 & Local Flash SWF)

- **Audit Date**: 2026-12-16
- **Base Server Commit**: `da07d97` (HEAD `0dccf6d`)
- **FFDec CLI**: `C:\Program Files (x86)\FFDec\ffdec-cli.exe` (v26.6.0, in User `PATH`)
- **Downloaded Online Client**: `temp/online_client/` (`mch5_index.html`, `settings.d751d.json`, `index.0323b.js` 8.7 MB, `mcgame_index.html`, `ota_windows_app_map.json`)

## 1. Client Distribution & SWF Findings
- `mcgame.beyonderluu.com` serves the download portal only; `/s/sv/*.swf` and `/s/res/*.swf` return HTTP `404`.
- Live browser client is hosted at `https://mch5.beyonderluu.com/` (Cocos Creator 4.0 `v0.16.7`, OTA manifest `2026-12-16T10:04:46.394Z`, main bundle `assets/main/index.0323b.js`).
- Local Flash SWF `D:\MCG\frontend\s\sv\GameLoaders.swf` was decompiled with `ffdec-cli`: `GameLoader.as` / `DisplayLoader.as` XOR-decodes `6a41a5ba5c0006ab4e0c1321a2b05027` (`BUS\x08` -> `CWS\x08` via `byte ^ (idx % 3)`), and contains no RPC calls itself; the full Flash client AS3 is in `docs/client/`.

## 2. RPC Diff Summary
- **Base Go Server RPCs**: `662`
- **`mch5.beyonderluu.com` Rate Table**: `1,104` entries
- **Active `mch5` `ask`/`call`/`send`/`notify` RPCs**: `914` raw matches -> `392` missing active RPCs (`54` brand-new online-only not in `docs/client/`, `338` legacy RPCs active in `mch5`).
- **Implementation**: All `392` missing active RPCs are registered in `internal/presentation/rtmp/handlers/onlinecompat/` and wired in `cmd/gameserver/main.go`.

## 3. Brand-New Online RPCs (`54` RPCs)
| Domain | RPC Methods | Call Mode | Compat Response / Notes |
|---|---|---|---|
| PSV (Divine Pet Form) | `activatePSV`, `changePSVVisible` | `send` | `false` — TODO: persist PSV state & broadcast scene visibility |
| Pet Slots | `petOpenSlots` | `ask` | `false` — TODO: unlock carry slots with gold/items |
| Magic King | `magicKingGetData`, `magicKingEnroll`, `magicKingGetAward`, `magicKingMobai`, `magicKingPractice`, `magicKingPracticeQuit`, `magicKingReplay`, `magicKingSaveFormation`, `magicKingTransport` | `call` | `magicKingGetData` returns `{flag:true, state:0, enrolled:false, rank:[], myRank:-1, formation:[], awards:[]}`; actions return `{flag:false, code:-1, msg}` |
| Skill Gems | `skillGemInit`, `skillGemSet`, `skillGemRemove` | `ask` | `skillGemInit` returns `{flag:true, gems:[], list:[]}`; `Set`/`Remove` return `{flag:false, code:-1, msg}` |
| Sunken (CrossTeamFight) | `sunkenGetData`, `sunkenEnter`, `sunkenLeave`, `sunkenTopAwardTake` | `call` | `sunkenGetData` returns `{flag:true, rank:[], myRank:-1, team:[], awards:[]}`; `sunkenEnter` returns `{in:false, key:0}` |
| Voice Chat | `voiceJoin`, `voiceMsgUpload`, `voiceLeave` | `ask`, `notify` | `voiceJoin`/`voiceMsgUpload` return empty list/flag payload; `voiceLeave` returns `false` |
| Combat & Blood Bag | `battleRoundReady`, `bloodBagInfo`, `coverLongBuff` | `notify`, `ask`, `send` | `battleRoundReady` returns `true`; `bloodBagInfo` returns `{hp:0, mp:0, petHp:0, petMp:0, days:0}` |
| Flop Pass | `getFlopPassConf`, `flopCard`, `flopDelBoss`, `takeFlopRankAward`, `flopReborn`, `freshCharFlopPassItemByClient` | `call`, `notify` | `getFlopPassConf` returns empty list payload; actions return `false` |
| Mail & Auction | `checkMailReceiver`, `auctionExchange` | `ask`, `call` | `checkMailReceiver` returns `{index:0, name:""}`; `auctionExchange` returns `{flag:false, code:-1, msg}` |
| Wing & Appearance | `changeWingColor`, `changeRMBWingColor`, `updateTeamFlyState` | `notify`, `call` | `false` / empty payload |
| Social & Guild | `beginBrother`, `updateBrotherTitle`, `banChatByPlayer`, `releaseChat`, `checkPlayerIsBaned`, `refuseToAddFriend`, `inviteReturned`, `guwushiqiByDenfencer`, `updateDefencerMobai`, `upTeacher` | `send`, `call` | `false` — TODO: brotherhood, chat mute, teacher/friend flows |
| Misc / Events / Practice | `addPracticeExpBatch`, `checkLuckyTime`, `npcScriptSend`, `onAddNeedDragonBall`, `onResetHMTProgress`, `onUsePackageByMoney`, `openMWSJEmpolyePanel`, `startEmployeProcess`, `pmCertExchange`, `verifyAuthentication` | `send`, `call`, `ask`, `notify` | `checkLuckyTime` returns `{lastTime:0}`; `pmCertExchange`/`npcScriptSend` return map payload; others `false` |

## 4. Legacy Active `mch5` RPCs Implemented (`338` RPCs)
Grouped across `onlinecompat/` domain files:
- `psv_pet_wing.go`: Pet equip/contract (`petEquLevelUp`, `petEquModBind`, `petEquModColor`, `petEquModPre`, `restrainPetEquip`, `sublimePetEquip`, `surePetEquModPre`, `surepetEquModBind`, `onValidateRestrainPet`, `onValidateSublimePet`, `elementPet`, `ensureBuyContractPet`, `ppLevelUpPetIcon`) and Wing/Feather (`addWingFeather`, `addWingHole`, `addWingStar`, `changeWingBind`, `changeWingPrefix`, `changeWingRes`, `sureChangeWingBind`, `sureChangeWingPrefix`, `onSureChangeWingColor`, `newWingAdvanced`, `showNewWingPro`, `wingJoin`, `wingSeniorJoin`, `featherDel`, `featherMix`, `featherUpdate`, `getFeatherData`).
- `magicking_pvp.go`: PVP Room (`initPVPRoom`, `createPVPRoom`, `leavePVPRoom`, `leftPVPGroup`, `addPVPGroup`, `PVPKickByLeader`, `readyOrStartPVP`, `quickEnterRoom`, `updatePVPGroupLimit`, `updatePVPGroupPass`, `getLastPVPRank`, `getCrossBattleRank`, `applyReplayInfoByBid`), Cross PK, Team Cross PK, Cross Contention.
- `combat_boss_instance.go`: World Boss (`wb*`, `takeWbAward`), Bloody Battle (`getBloodyBattleInfo`, `getBBPersonalScore`, `bbLeaveScene`, `bbTransToSafe`), Dota (`dotaGotoMap`, `dotaPlayerVSNPC`), Trials (`trials*`), Nine Floor/HMT/Adv Room (`attachThisFloorBoss`, `getNineBossAward`, `endHMTXLRoom`, `getHMTAward`, `enterAdvRoom`, `startWatch`, `dxdRegister`).
- `skill_equip_gem.go`: Equip Restrain/Sublime/ChongZhu/QiLing, Monster Heart holes/upgrade, Deco Show, Magic Weapon Auto Repair, Explorer Medal Gold, Transform Exp.
- `mail_auction_bank.go`: Mail (`showMailP`, `closeMail`, `delMail`, `delMails`, `setReadDate`, `takeMail`), Auction (`addAuction`, `addAuctionMoreByPM`, `cancelAuction`), Bank/TempBag (`bagToBank`, `bankSort`, `addAllToBag`, `addSingleItemToBag`, `setTbagDire`), Shop/Exchange/Items (`clickShop`, `buyLimitTimeItem`, `buyTreasureItemSer`, `buyCritItem`, `exchangeAwardToGoldBind`, `pmJewelExchage`, `lookFormula`, `treasureTake`, `useFDJ`, `useXLY`, `useXYX`).
- `social_voice_wedding.go`: Teacher/Student, Wedding (`bookWeddingHall`, `cancelWeddingHall`, `enterWeddingHall`, `proposalToSomeOne`, `getMyProposals`, `getProposalsRank`), Friends/Guild/Gifts (`getFriendOnlList`, `changeCard`, `inviteToMyGuild`, `quickInvite`, `sureInvite`, `submitInviter`, `sendGiftTo`, `serchForGift`, `assassinate`, `voteForShowTime`, `setCustomTitle`, `changeNameFree`, `changeColor`).
- `maze_sth_task.go`: Maze (`enterMaze`, `mazeLeave`, `getMaze*`, `maze*`, `refreshMaze`, `answerMazeQuestion`, `buyMazeShopItem`), Secret Treasure Hunt (`SecretTreasureHunt*`, `autoPlaySecretTreasureHunt`, `AutoPlaySecretTreasureHuntLiJi`, `autoSecretTeasureHuntComplete`, `stopAutoPlaySecretTreasureHunt`, `afterSTHPlayerStop`, `getSecretTreasureHunt*`, `getSTH*`, `STH*`, `setSTHIfCheck`, `buySecTreaHuntSZ`, `friendSecTreaHuntJiechu`, `getTreaHuntJiechuGold`, `SecTreaHuntGoldJiechu`), Auto Task & Task Sweep.
- `minigames.go`: Duiduipeng, Sudoku, SmallGame, HorseRace, Monopoly, Diabetes, Wasteland, XCDS, TripleTown, Hula, Quiz/MQDT.
- `events_lottery.go`: Lottery/LuckDraw/WaWa/Anniversary, JuHuaSuan, ManagePlan, ManJiuJian, MonthWelfare, RebateEveryday, MoJin, Groupon, Wishes, MYTC, TXKC, MCZD, Consume/Feast/Return/RedEnvelope/TreasureBowl.
