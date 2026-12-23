// Wire rows for the arena panels of both clients.
package petarena

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/domain/petarena"
)

const (
	fightWon  = 1
	fightLost = 2
)

func enemyRow(row boardRow, rank int) map[string]interface{} {
	total := row.ranking.Wins + row.ranking.Losses
	rate := "0"
	if total > 0 {
		rate = fmt.Sprintf("%d%%", (row.ranking.Wins*100+total-1)/total)
	}
	return map[string]interface{}{
		"cid":   strconv.FormatInt(row.entry.CharacterID, 10),
		"name":  fmt.Sprintf("[%d]%s", entryInt(row.entry, entryLevelKey), entryText(row.entry, entryNameKey)),
		"tName": row.entry.TeamName,
		"win":   row.ranking.Wins,
		"total": total,
		"rate":  rate,
		"rank":  rank,
		"label": "Khiêu chiến",
	}
}

func addSelfFields(row map[string]interface{}, entry *petarena.Entry, ranking *petarena.ArenaRanking, points int) {
	delete(row, "label")
	row["cid"] = entry.CharacterID
	row["today"] = entry.UsedFights
	row["max"] = entry.MaxFights
	row["cd"] = float64(entry.CooldownEndsAtMS)
	row["pnt"] = points
	row["maxCombo"] = ranking.MaxWinStreak
	row["lrank"] = entry.LastRank
	row["rid"] = entryInt(entry, entryRegionKey)
}

func rankRows(rows []boardRow, limit int) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, min(len(rows), limit))
	for i, row := range rows[:min(len(rows), limit)] {
		out = append(out, map[string]interface{}{
			"rank":  i,
			"name":  entryText(row.entry, entryNameKey),
			"tName": row.entry.TeamName,
			"level": entryInt(row.entry, entryLevelKey),
		})
	}
	return out
}

func streakRows(rows []boardRow, limit int) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, min(len(rows), limit))
	for _, row := range rows[:min(len(rows), limit)] {
		if row.ranking.MaxWinStreak <= 0 {
			break
		}
		out = append(out, map[string]interface{}{
			"name":  entryText(row.entry, entryNameKey),
			"tName": row.entry.TeamName,
			"level": entryInt(row.entry, entryLevelKey),
			"combo": row.ranking.MaxWinStreak,
		})
	}
	return out
}

func fightResult(won bool) int {
	if won {
		return fightWon
	}
	return fightLost
}
