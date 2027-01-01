// The Thú Vương panel of our client extension: everything it shows comes in one answer, so both clients only draw.
package petarena

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"mcgame-server/internal/domain/petarena"
)

const kingLogLines = 12

func (s *Service) KingView(ctx context.Context, charID int64) (map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	phase, now := s.KingPhase(), s.now()
	char, err := s.character(ctx, charID)
	if err != nil {
		return nil, err
	}
	const layout = "02/01/2006"
	view := map[string]interface{}{
		"state": phase.State, "ticketPrice": KingTicketPrice, "paid": false, "placed": false, "pnt": char.PetArenaPoint,
		"rows": []interface{}{}, "log": []interface{}{}, "rank": 0, "hours": kingHours(now),
	}
	switch phase.State {
	case KingIdle:
		view["time"] = fmt.Sprintf("Kỳ tới: %s đến %s", phase.Start.Format(layout), phase.End.AddDate(0, 0, -1).Format(layout))
		return view, nil
	case KingAwards:
		view["time"] = "Nhận thưởng đến hết ngày " + phase.AwardEnd.AddDate(0, 0, -1).Format(layout)
		rank, points, claimed, err := s.kingAward(ctx, charID, phase.Season)
		if err != nil {
			return nil, err
		}
		view["rank"], view["award"], view["claimed"] = rank, points, claimed
	default:
		view["time"] = fmt.Sprintf("Từ %s đến %s, khiêu chiến 9 giờ đến 21 giờ", phase.Start.Format(layout), phase.End.AddDate(0, 0, -1).Format(layout))
	}
	rows, err := s.kingBoard(ctx, phase.Season)
	if err != nil {
		return nil, err
	}
	self := boardIndex(rows, charID)
	start, end := 0, min(challengeWindow, len(rows))
	if phase.State == KingRunning && self >= 0 {
		start, end = kingWindow(self, len(rows))
	}
	list := make([]interface{}, 0, end-start)
	for i := start; i < end; i++ {
		list = append(list, kingRow(rows[i], i, i == self))
	}
	view["rows"] = list
	entry, err := s.loadEntry(ctx, charID, phase.Season)
	if errors.Is(err, ErrNotRegistered) {
		return view, nil
	}
	if err != nil {
		return nil, err
	}
	view["paid"], view["placed"], view["rank"] = true, self >= 0, self+1
	view["today"], view["max"], view["turnPrice"] = entry.UsedFights, entry.MaxFights, KingTurnPrice(entry.MaxFights)
	view["wait"] = int(max(entry.CooldownEndsAtMS-now.UnixMilli()+999, 0) / 1000)
	if self >= 0 {
		view["streak"] = rows[self].ranking.MaxWinStreak
	}
	if view["log"], err = s.kingLog(ctx, charID, phase.Season); err != nil {
		return nil, err
	}
	return view, nil
}

func kingRow(row boardRow, index int, me bool) map[string]interface{} {
	shown := enemyRow(row, index)
	return map[string]interface{}{
		"cid": shown["cid"], "name": shown["name"], "rate": shown["rate"], "rank": index + 1, "me": me,
	}
}

func (s *Service) kingLog(ctx context.Context, charID int64, season int) ([]interface{}, error) {
	battles, err := s.arenaRepo.GetBattleHistory(ctx, charID, kingLogLines*2)
	if err != nil {
		return nil, err
	}
	lines := make([]interface{}, 0, kingLogLines)
	for _, battle := range battles {
		if battle.Season == season && len(lines) < kingLogLines {
			lines = append(lines, map[string]interface{}{"bid": strconv.FormatInt(battle.ID, 10), "text": s.kingLogLine(ctx, charID, battle)})
		}
	}
	return lines, nil
}

func (s *Service) kingLogLine(ctx context.Context, charID int64, battle *petarena.ArenaBattle) string {
	other, text := battle.DefenderID, "%s: đánh %s"
	if other == charID {
		other, text = battle.AttackerID, "%s: %s đánh"
	}
	name := "người chơi"
	if char, err := s.character(ctx, other); err == nil {
		name = char.Name
	}
	result := "Thua"
	if battle.WinnerID != nil && *battle.WinnerID == charID {
		result = "Thắng"
	}
	return battle.CreatedAt.In(s.now().Location()).Format("15:04 ") + fmt.Sprintf(text, result, name)
}
