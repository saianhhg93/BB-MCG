// Questions asked on a floor: one per player at a time, answered once, and only by the player it was asked to on the same stage.
package sunken

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
)

type question struct {
	token   int64
	runID   int64
	stage   int
	slot    int
	correct int
}

type Asked struct {
	Text    string
	Choices []string
	Token   int64
}

func (s *Service) Ask(run *dungeonrun.Run, c *City, who int64, slot int) (Asked, bool) {
	q, correct, ok := dungeonrun.PickQuestion(s.data.ListAnswers())
	if !ok {
		return Asked{}, false
	}
	out := Asked{Text: q.T, Token: rand.Int63()}
	for i, choice := range []string{q.A, q.B, q.C, q.D} {
		out.Choices = append(out.Choices, fmt.Sprintf("%c. %s", dungeonrun.QuizLetters[i], strings.TrimSpace(choice)))
	}
	s.mu.Lock()
	s.questions[who] = question{token: out.Token, runID: run.ID, stage: c.Stage, slot: slot, correct: correct}
	s.mu.Unlock()
	return out, true
}

func (s *Service) Answer(ctx context.Context, runID, who, token int64, choice int, present []int64) (Result, error) {
	s.mu.Lock()
	q, ok := s.questions[who]
	if ok && q.token == token {
		delete(s.questions, who)
	}
	s.mu.Unlock()
	if !ok || q.token != token || q.runID != runID {
		return Result{}, ErrGone
	}
	m := &move{who: who, at: q.slot, present: present, right: choice == q.correct}
	res, err := s.play(ctx, runID, m, func(rule *floorRule) error {
		if m.city.Cleared || m.city.Stage != q.stage || rule.answered == nil || !rule.visible(m.f, m.at) {
			return ErrGone
		}
		rule.answered(m)
		return nil
	})
	res.Right = m.right
	return res, err
}

func (s *Service) Speaker(c *City, slot int) (int, string) {
	npcID := floorRules[c.FloorNo()].layout[slot].NPC
	if npcID == 2654 {
		return npcID, "Hồn Ma Thủy Thủ"
	}
	return npcID, "Trưởng Lão Nhân Ngư"
}
