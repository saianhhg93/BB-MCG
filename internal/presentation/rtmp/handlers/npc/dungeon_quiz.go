// Dungeon examiners: the question and its answer stay on the server, and each question accepts a single answer.
package npc

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	dungeonQuizPrefix = "dungeon_quiz_"
	quizLetters       = "ABCD"
	quizRewardedNote  = "Khảo Quan này đã công nhận bạn, hãy tìm Khảo Quan khác."
)

type quizQuestion struct {
	token   int64
	npcID   int
	runID   int64
	correct int
}

type quizDesk struct {
	mu      sync.Mutex
	pending map[int64]quizQuestion
}

func (d *quizDesk) put(charID int64, q quizQuestion) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.pending == nil {
		d.pending = make(map[int64]quizQuestion)
	}
	d.pending[charID] = q
}

func (d *quizDesk) take(charID, token int64) (quizQuestion, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	q, ok := d.pending[charID]
	if !ok || q.token != token {
		return quizQuestion{}, false
	}
	delete(d.pending, charID)
	return q, true
}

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
	correct := strings.Index(quizLetters, letter)
	return correct, correct >= 0
}

func pickQuestion(all []*models.AnswerTemplate) (*models.AnswerTemplate, int, bool) {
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

func (h *Handler) askDungeonQuestion(ctx *rtmp.RPCContext, act dungeonAction) {
	if msg := h.dungeonItemRefusal(ctx.Context, act, quizRewardedNote); msg != "" {
		_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, msg)
		return
	}
	if h.gameData == nil {
		return
	}
	question, correct, ok := pickQuestion(h.gameData.ListAnswers())
	if !ok {
		_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, "Hiện chưa có câu hỏi nào.")
		return
	}
	token := rand.Int63()
	h.quizDesk.put(act.charID, quizQuestion{token: token, npcID: act.npcID, runID: act.run.ID, correct: correct})
	options := make([]map[string]interface{}, 0, len(quizLetters))
	for i, choice := range []string{question.A, question.B, question.C, question.D} {
		options = append(options, map[string]interface{}{
			"label": fmt.Sprintf("%c. %s", quizLetters[i], strings.TrimSpace(choice)),
			"func":  fmt.Sprintf("%s%d_%d_%d", dungeonQuizPrefix, act.npcID, token, i),
		})
	}
	if err := ctx.Connection.SendCallbackSync("onList", act.npcID, h.npcDisplayName(act.npcID), question.T, options); err != nil {
		h.logger.Error("Failed to send dungeon question", zap.Int("npc_id", act.npcID), zap.Error(err))
	}
}

func parseQuizAnswer(funcID string) (npcID int, token int64, choice int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(funcID, dungeonQuizPrefix), "_")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	npcID, errNPC := strconv.Atoi(parts[0])
	token, errToken := strconv.ParseInt(parts[1], 10, 64)
	choice, errChoice := strconv.Atoi(parts[2])
	return npcID, token, choice, errNPC == nil && errToken == nil && errChoice == nil && choice >= 0 && choice < len(quizLetters)
}

func (h *Handler) answerDungeonQuestion(ctx *rtmp.RPCContext, charID int64, funcID string) {
	npcID, token, choice, ok := parseQuizAnswer(funcID)
	if !ok {
		h.dungeonNote(ctx, "Câu trả lời không hợp lệ.")
		return
	}
	asked, ok := h.quizDesk.take(charID, token)
	spec, rule, declared := dungeonrun.ActionByNPC(npcID)
	if !ok || !declared || asked.npcID != npcID || rule.Kind != dungeonrun.ActionQuiz || h.dungeonRuns == nil {
		h.dungeonNote(ctx, "Câu hỏi này đã hết hiệu lực, hãy hỏi lại Khảo Quan.")
		return
	}
	run, inRun := h.dungeonRuns.ActiveRunForChar(charID)
	if !inRun || run.ID != asked.runID || h.currentMap(ctx, charID) != rule.MapID {
		h.dungeonNote(ctx, "Bạn đã rời khỏi Khảo Quan.")
		return
	}
	act := dungeonAction{charID: charID, npcID: npcID, spec: spec, rule: rule, run: run}
	if choice != asked.correct {
		h.dungeonNote(ctx, "Sai rồi! Hãy thử một câu khác.")
		h.askDungeonQuestion(ctx, act)
		return
	}
	h.dungeonNote(ctx, "Chính xác! "+h.grantDungeonItem(ctx, act, quizRewardedNote))
}
