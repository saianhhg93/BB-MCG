// Picks a usable question for dungeon examiners; the right answer is returned apart and must stay on the server.
package dungeonrun

import (
	"math/rand"
	"strings"

	"mcgame-server/internal/gamedata/models"
)

const QuizLetters = "ABCD"

func usableQuestion(q *models.AnswerTemplate) (int, bool) {
	if q == nil || strings.TrimSpace(q.T) == "" {
		return 0, false
	}
	for _, choice := range []string{q.A, q.B, q.C, q.D} {
		if strings.TrimSpace(choice) == "" {
			return 0, false
		}
	}
	letter := strings.ToUpper(strings.TrimSpace(q.R))
	if len(letter) != 1 {
		return 0, false
	}
	correct := strings.Index(QuizLetters, letter)
	return correct, correct >= 0
}

func PickQuestion(all []*models.AnswerTemplate) (*models.AnswerTemplate, int, bool) {
	if len(all) == 0 {
		return nil, 0, false
	}
	start := rand.Intn(len(all))
	for i := range all {
		q := all[(start+i)%len(all)]
		if correct, ok := usableQuestion(q); ok {
			return q, correct, true
		}
	}
	return nil, 0, false
}
