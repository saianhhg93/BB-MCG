// Quiz, Questioning Contest, GM Tickets, and CardGamePoker (7 RPCs).
package minigame

import (
	"context"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

func (s *Service) pickRandomQuestionIDs(count int) []int {
	if s.gameData == nil {
		return nil
	}
	all := s.gameData.ListAnswers()
	if len(all) == 0 {
		return nil
	}
	if count > len(all) {
		count = len(all)
	}
	out := make([]int, 0, count)
	used := map[int]bool{}
	for len(out) < count {
		q := all[s.randInt(len(all))]
		if q == nil {
			continue
		}
		id := int(q.ID)
		if !used[id] {
			used[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (s *Service) lookupQuestion(id int) *models.AnswerTemplate {
	if s.gameData == nil || id <= 0 {
		return nil
	}
	return s.gameData.GetAnswer(id)
}

func normalizeAnswerLetter(ans string) string {
	return strings.ToUpper(strings.TrimSpace(ans))
}

func (s *Service) SelAnswer(ctx context.Context, charID int64, choice string) (*domainchar.Character, int) {
	cNorm := normalizeAnswerLetter(choice)
	if cNorm != "A" && cNorm != "B" && cNorm != "C" && cNorm != "D" {
		return nil, 3
	}
	st := s.loadDayState(ctx, charID)
	ap := mapFromState(st, "answerPanel")
	answered := intFromMap(ap, "n", 0)
	if answered >= 50 {
		return nil, 4
	}
	qid := intFromMap(ap, "qid", 0)
	if qid <= 0 {
		ids := s.pickRandomQuestionIDs(1)
		if len(ids) > 0 {
			qid = ids[0]
		}
	}
	q := s.lookupQuestion(qid)
	ap["n"] = answered + 1
	next := s.pickRandomQuestionIDs(1)
	if len(next) > 0 {
		ap["qid"] = next[0]
	} else {
		ap["qid"] = 0
	}
	won, code := prize{money: 1500, exp: 4000}, 2
	if q == nil || normalizeAnswerLetter(q.R) == cNorm {
		won, code = prize{money: 5000, exp: 12000}, 1
	}
	c, ok := s.payout(ctx, charID, st, won)
	if !ok {
		return nil, 3
	}
	return c, code
}

func (s *Service) SubQuestionApply(ctx context.Context, charID int64) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	qt := mapFromState(st, "questioning")
	if boolFromMap(qt, "applied", false) {
		return map[string]interface{}{
			"apply": true,
			"f":     true,
			"rtime": 5000,
			"wtime": 15000,
			"qnum":  30,
			"sec":   1,
		}, nil, nil
	}
	qList := s.pickRandomQuestionIDs(30)
	qt["applied"] = true
	qt["idx"] = 0
	qt["score"] = 0
	qt["answered"] = false
	qt["qList"] = qList
	s.saveState(ctx, charID, st)
	firstQ := 0
	if len(qList) > 0 {
		firstQ = qList[0]
	}
	showPush := map[string]interface{}{"qnum": 0, "qid": firstQ}
	rankPush := s.buildQuestionRankPush(ctx, charID, 0)
	return map[string]interface{}{
		"apply": false,
		"f":     true,
		"rtime": 5000,
		"wtime": 15000,
		"qnum":  len(qList),
		"sec":   1,
	}, showPush, rankPush
}

func (s *Service) SubAnswer(ctx context.Context, charID int64, choice string) (*domainchar.Character, int, map[string]interface{}, map[string]interface{}, bool) {
	st := s.loadDayState(ctx, charID)
	qt := mapFromState(st, "questioning")
	if !boolFromMap(qt, "applied", false) {
		return nil, 3, nil, nil, false
	}
	qList := intSliceFromMap(qt, "qList")
	idx := intFromMap(qt, "idx", 0)
	if idx < 0 || idx >= len(qList) {
		return nil, 3, nil, nil, true
	}
	q := s.lookupQuestion(qList[idx])
	cNorm := normalizeAnswerLetter(choice)
	code := -1
	score := intFromMap(qt, "score", 0)
	if q == nil || normalizeAnswerLetter(q.R) == cNorm {
		code = 1
		score += 10
	}
	idx++
	qt["idx"] = idx
	qt["score"] = score
	finished := idx >= len(qList)
	if finished {
		qt["applied"] = false
	}
	won := prize{}
	if code == 1 {
		won = prize{money: 6000, exp: 10000}
	}
	char, ok := s.payout(ctx, charID, st, won)
	if !ok {
		return nil, 3, nil, nil, false
	}
	s.upsertRank(ctx, "questioning", charID, score)
	var nextShow map[string]interface{}
	if !finished && idx < len(qList) {
		nextShow = map[string]interface{}{"qnum": idx, "qid": qList[idx]}
	}
	rankPush := s.buildQuestionRankPush(ctx, charID, score)
	return char, code, nextShow, rankPush, finished
}

func (s *Service) buildQuestionRankPush(ctx context.Context, charID int64, selfScore int) map[string]interface{} {
	rankList := []interface{}{}
	selfOrder := 0
	if s.rankRepo != nil {
		if rows, err := s.rankRepo.ListRanks(ctx, "questioning", s.seasonKey(), 20); err == nil {
			for i, r := range rows {
				if r.CharacterID == charID {
					selfOrder = i
					selfScore = r.Score
				}
				rankList = append(rankList, map[string]interface{}{
					"cid":   r.CharacterID,
					"cName": r.CharName,
					"cl":    r.ClassID,
					"pnt":   r.Score,
				})
			}
		}
	}
	return map[string]interface{}{
		"self": map[string]interface{}{"order": selfOrder, "pnt": selfScore},
		"rank": rankList,
	}
}

func (s *Service) DropQuestion(ctx context.Context, charID int64) bool {
	st := s.loadDayState(ctx, charID)
	qt := mapFromState(st, "questioning")
	qt["applied"] = false
	s.saveState(ctx, charID, st)
	return true
}

func (s *Service) GetQuestionList(ctx context.Context, charID int64, state int) []interface{} {
	if s.rankRepo == nil || charID <= 0 {
		return []interface{}{}
	}
	rows, err := s.rankRepo.ListQuizTickets(ctx, charID, state)
	if err != nil {
		return []interface{}{}
	}
	out := make([]interface{}, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]interface{}{
			"id":         r.ID,
			"title":      r.Title,
			"contact":    r.Contact,
			"content":    r.Content,
			"submitTime": r.SubmitTime,
			"reply":      r.Reply,
			"handleTime": r.HandleTime,
			"state":      r.State,
		})
	}
	return out
}

func (s *Service) SubmitQuestion(ctx context.Context, charID int64, ticketID int64, title, contact, content string) []interface{} {
	if len(title) > 120 {
		title = title[:120]
	}
	if len(contact) > 80 {
		contact = contact[:80]
	}
	if len(content) > 1000 {
		content = content[:1000]
	}
	if s.rankRepo != nil && charID > 0 {
		_, _ = s.rankRepo.UpsertQuizTicket(ctx, ticketID, charID, title, contact, content, gametime.InICT(s.nowFn()).Format("2006-01-02 15:04:05"))
	}
	return s.GetQuestionList(ctx, charID, 0)
}
