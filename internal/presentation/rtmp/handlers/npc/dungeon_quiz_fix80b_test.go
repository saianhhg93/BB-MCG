// FIX_80B part B: one question accepts one answer, and only from the player and token it was asked with.
package npc

import "testing"

func TestQuizDesk_EachQuestionTakesOneAnswer(t *testing.T) {
	var desk quizDesk
	desk.put(1, quizQuestion{token: 7, npcID: 973, correct: 2})
	if _, ok := desk.take(1, 8); ok {
		t.Fatal("accepted another token")
	}
	if _, ok := desk.take(2, 7); ok {
		t.Fatal("accepted another player")
	}
	if q, ok := desk.take(1, 7); !ok || q.correct != 2 {
		t.Fatalf("refused the first answer: %v %v", q, ok)
	}
	if _, ok := desk.take(1, 7); ok {
		t.Fatal("accepted a second answer")
	}
}
