// Stage 2: the whole team gets the same ten questions, each member answers all of them, and the team may be wrong three times.
//
// Right answers are judged here only. The pool holds 1,186 different questions, so one set never shows the same text twice.
package skypark

import (
	"context"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
)

func (s *Service) drawQuestions() []int64 {
	all := s.data.ListAnswers()
	seen := make(map[string]bool, QuizQuestions)
	out := make([]int64, 0, QuizQuestions)
	order := make([]int, len(all))
	for i := range order {
		order[i] = i
	}
	for i := range order {
		j := i + s.roll(len(order)-i)
		order[i], order[j] = order[j], order[i]
		q := all[order[i]]
		if _, usable := dungeonrun.UsableQuestion(q); !usable || seen[strings.TrimSpace(q.T)] {
			continue
		}
		seen[strings.TrimSpace(q.T)] = true
		if out = append(out, int64(q.ID)); len(out) == QuizQuestions {
			return out
		}
	}
	return nil
}

func (s *Service) OpenQuiz(ctx context.Context, runID int64) (Result, error) {
	return s.play(ctx, runID, func(k *Park, res *Result) error {
		if k.Stage != StageQuiz || k.Cleared {
			return ErrGone
		}
		if k.Quiz != nil {
			if k.Quiz.Penalty {
				res.Fight = &Fight{Host: k.rule().Hosts[0], Slot: noSlot}
			}
			return nil
		}
		questions := s.drawQuestions()
		if questions == nil {
			return ErrGone
		}
		k.Quiz = &Quiz{Questions: questions}
		return nil
	})
}

func (s *Service) Answer(ctx context.Context, runID, charID int64, letter string) (Result, error) {
	return s.play(ctx, runID, func(k *Park, res *Result) error {
		q := k.Quiz
		if k.Stage != StageQuiz || k.Cleared || q == nil || q.Penalty || q.Finished(charID) {
			return ErrGone
		}
		at := strings.Index(dungeonrun.QuizLetters, strings.ToUpper(strings.TrimSpace(letter)))
		if at < 0 || len(strings.TrimSpace(letter)) != 1 {
			return ErrGone
		}
		correct, usable := dungeonrun.UsableQuestion(s.data.GetAnswer(int(q.Questions[q.Done[charID]])))
		res.Right = usable && correct == at
		if q.Done == nil {
			q.Done = map[int64]int{}
		}
		if q.Right == nil {
			q.Right = map[int64]int{}
		}
		q.Done[charID]++
		if res.Right {
			q.Right[charID]++
		}
		return nil
	})
}

func (s *Service) CompleteQuiz(ctx context.Context, runID int64, present []int64) (Result, error) {
	owners := s.owners(ctx, runID)
	return s.play(ctx, runID, func(k *Park, res *Result) error {
		q := k.Quiz
		if k.Stage != StageQuiz || k.Cleared || q == nil || len(present) == 0 {
			return ErrGone
		}
		if !q.Penalty && q.Mistakes(present) <= QuizMistakes {
			k.clear(res, owners)
			return nil
		}
		q.Penalty = true
		res.Fight = &Fight{Host: k.rule().Hosts[0], Slot: noSlot}
		return nil
	})
}
