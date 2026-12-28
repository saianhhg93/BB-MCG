# Ảo Ma Tháp (`FIX_83`)

- **Code:** `internal/application/tower` (rules, numbers in `balance_m43.go`), `internal/presentation/rtmp/handlers/tower` (menus), `internal/application/instance/hmt_reset.go` (weekly reset), `hmt_rooms.go` (cultivation).
- **Database:** `player.tower_records` (highest floor, this week's floor, last reset), migration `20261228001807_fix83_tower_records.sql`, seed `zzz_fix83_dungeons.sql`.
- **Runs on:** the dungeon run frame (`dungeonrun`), key `ao_ma_thap`, one player, 180 minutes, map 515.

## Rules

- Keeper NPC 1135 on map 38. Level 60+, alone, 1 ticket that has not expired, merit of level × 2. Ticket and merit come back together when the entry fails. The 200.000 silver is the accept fee of quest 4702, it is not charged at the door.
- One guardian per floor, six in rotation. It has its own copy per visit and is gone once beaten. NPC 1136 leads up, saves and lets the player out.
- The floor is saved when the guardian falls. If the save fails, going up and leaving are refused until it succeeds, so a passed floor is never lost.
- Highest floor 400. Floor 252 can be reached directly once it was passed before.
- Challenge form: beat (level − 50) floors in the visit for double floor EXP. Leaving early or running out of time pays no floor EXP, the floors stay saved.
- Ranking only shows the floors of this week (Monday 00:00), it pays nothing (`M25`).
- Weekly reset: 999 gold, once a week, not while climbing, cultivating or with an unclaimed reward. Gold and reset are one trade.
- Cultivation rewards grow by 1% per floor ever passed, at most ×5 (`M23`). `lev` in `onHMTXLSData` comes from the highest floor / 100, not from the character level.

## Numbers (`M43`)

Floor N has (1 + N/20)% health, (5 + N/10)% attack and (6 + N/20)% defence of creature 2192 at the player's level. Each floor pays 5% of `BasicGetExp[level]`.
