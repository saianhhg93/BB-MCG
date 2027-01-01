// Table-driven NPC quiz quest handler (Tái Xuất Truyền Thuyết 11-6: quest 1951, NPC 489, item 3791).
// Answers stay strictly server-side with single-use tokens, no repeats inside a streak, and full re-check under LockCharacter on award.
package npc

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	questQuizStartPrefix  = "quest_quiz_start_"
	questQuizAnswerPrefix = "quest_quiz_ans_"
)

type questQuizSpec struct {
	questID int
	npcID   int
	itemID  int
	need    int
	streak  int
}

var questQuizSpecs = []questQuizSpec{
	{questID: 1951, npcID: 489, itemID: 3791, need: 1, streak: 3},
}

func questQuizByNPC(npcID int) (questQuizSpec, bool) {
	for _, spec := range questQuizSpecs {
		if spec.npcID == npcID {
			return spec, true
		}
	}
	return questQuizSpec{}, false
}

func questQuizByQuest(questID int) (questQuizSpec, bool) {
	for _, spec := range questQuizSpecs {
		if spec.questID == questID {
			return spec, true
		}
	}
	return questQuizSpec{}, false
}

type questQuizSession struct {
	token   int64
	questID int
	npcID   int
	mapID   int
	correct int
	streak  int
	asked   map[int]bool
}

type questQuizDesk struct {
	mu       sync.Mutex
	sessions map[int64]questQuizSession
}

func (d *questQuizDesk) put(charID int64, s questQuizSession) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sessions == nil {
		d.sessions = make(map[int64]questQuizSession)
	}
	d.sessions[charID] = s
}

func (d *questQuizDesk) take(charID, token int64) (questQuizSession, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s, ok := d.sessions[charID]
	if !ok || s.token != token {
		return questQuizSession{}, false
	}
	delete(d.sessions, charID)
	return s, true
}

func (d *questQuizDesk) clear(charID int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.sessions, charID)
}

func (d *questQuizDesk) clearForQuest(charID int64, questID int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if s, ok := d.sessions[charID]; ok && s.questID == questID {
		delete(d.sessions, charID)
	}
}

func (d *questQuizDesk) peek(charID int64) (questID, npcID, streak int, token int64, ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s, exists := d.sessions[charID]
	if !exists {
		return 0, 0, 0, 0, false
	}
	return s.questID, s.npcID, s.streak, s.token, true
}

func (h *Handler) ClearQuestQuiz(charID int64) {
	if h == nil || charID <= 0 {
		return
	}
	h.questQuiz.clear(charID)
}

func (h *Handler) ClearQuestQuizForQuest(charID int64, questID int) {
	if h == nil || charID <= 0 {
		return
	}
	h.questQuiz.clearForQuest(charID, questID)
}

func (h *Handler) quizSessionPeek(charID int64) (int, int, int, int64, bool) {
	return h.questQuiz.peek(charID)
}

func (h *Handler) questQuizActive(ctx context.Context, charID int64, questID int) bool {
	if h.questService == nil {
		return false
	}
	active, err := h.questService.GetActiveQuests(ctx, charID)
	if err != nil {
		return false
	}
	for _, qp := range active {
		if qp != nil && qp.QuestID == questID && qp.Status == domainquest.QuestStatusActive {
			return true
		}
	}
	return false
}

func (h *Handler) questQuizBagCount(ctx context.Context, charID int64, itemID int) int {
	n, err := h.countBagItem(ctx, charID, itemID)
	if err != nil {
		return 0
	}
	return n
}

func (h *Handler) tryHandleQuestQuizClick(ctx *rtmp.RPCContext, characterID int64, npcID int) bool {
	spec, ok := questQuizByNPC(npcID)
	if !ok || ctx == nil || ctx.Connection == nil {
		return false
	}
	if !h.questQuizActive(ctx.Context, characterID, spec.questID) {
		return false
	}
	if h.questQuizBagCount(ctx.Context, characterID, spec.itemID) >= spec.need {
		return false
	}
	npcName := h.npcDisplayName(npcID)
	prompt := fmt.Sprintf("Trả lời đúng %d câu hỏi liên tiếp để nhận vật phẩm nhiệm vụ.", spec.streak)
	options := []map[string]interface{}{
		{"label": "Nhận thử thách câu đố", "func": fmt.Sprintf("%s%d", questQuizStartPrefix, spec.questID)},
		{"label": "Đối thoại / nhiệm vụ khác", "func": npcInteractionFuncID(npcID)},
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, prompt, options); err != nil && h.logger != nil {
		h.logger.Error("Failed to send quest quiz menu", zap.Int("npc_id", npcID), zap.Error(err))
	}
	return true
}

func (h *Handler) handleQuestQuizScript(ctx *rtmp.RPCContext, characterID int64, funcID string) bool {
	if strings.HasPrefix(funcID, questQuizStartPrefix) {
		questID, err := strconv.Atoi(strings.TrimPrefix(funcID, questQuizStartPrefix))
		spec, ok := questQuizByQuest(questID)
		if err != nil || !ok {
			return true
		}
		h.startQuestQuiz(ctx, characterID, spec)
		return true
	}
	if strings.HasPrefix(funcID, questQuizAnswerPrefix) {
		h.answerQuestQuiz(ctx, characterID, funcID)
		return true
	}
	return false
}

func (h *Handler) startQuestQuiz(ctx *rtmp.RPCContext, charID int64, spec questQuizSpec) {
	if !h.questQuizActive(ctx.Context, charID, spec.questID) {
		h.dungeonNote(ctx, "Bạn hiện không có nhiệm vụ này.")
		return
	}
	if h.questQuizBagCount(ctx.Context, charID, spec.itemID) >= spec.need {
		h.dungeonNote(ctx, "Bạn đã có đủ vật phẩm nhiệm vụ.")
		return
	}
	if h.itemService != nil {
		grant := appitem.BagGrant{TemplateID: spec.itemID, ItemType: domainitem.ItemTypeQuest, Count: spec.need}
		if err := h.itemService.OpenLedger(charID).Room(ctx.Context, grant); err != nil {
			h.dungeonNote(ctx, "Túi đồ đã đầy, hãy dọn trống trước khi làm thử thách.")
			return
		}
	}
	h.askQuestQuizQuestion(ctx, charID, spec, 0, map[int]bool{})
}

func pickUnseenQuizQuestion(all []*models.AnswerTemplate, asked map[int]bool) (*models.AnswerTemplate, int, bool) {
	if len(all) == 0 {
		return nil, 0, false
	}
	candidates := make([]int, 0, len(all))
	for i, q := range all {
		if _, ok := dungeonrun.UsableQuestion(q); !ok {
			continue
		}
		if !asked[int(q.ID)] {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) == 0 {
		return dungeonrun.PickQuestion(all)
	}
	q := all[candidates[rand.Intn(len(candidates))]]
	correct, ok := dungeonrun.UsableQuestion(q)
	return q, correct, ok
}

func (h *Handler) askQuestQuizQuestion(ctx *rtmp.RPCContext, charID int64, spec questQuizSpec, streak int, asked map[int]bool) {
	if h.gameData == nil {
		h.dungeonNote(ctx, "Hiện chưa có câu hỏi nào.")
		return
	}
	question, correct, ok := pickUnseenQuizQuestion(h.gameData.ListAnswers(), asked)
	if !ok {
		h.dungeonNote(ctx, "Hiện chưa có câu hỏi nào.")
		return
	}
	nextAsked := make(map[int]bool, len(asked)+1)
	for k, v := range asked {
		nextAsked[k] = v
	}
	nextAsked[int(question.ID)] = true

	token := rand.Int63()
	mapID := h.currentMap(ctx, charID)
	h.questQuiz.put(charID, questQuizSession{
		token:   token,
		questID: spec.questID,
		npcID:   spec.npcID,
		mapID:   mapID,
		correct: correct,
		streak:  streak,
		asked:   nextAsked,
	})

	options := make([]map[string]interface{}, 0, len(quizLetters))
	for i, choice := range []string{question.A, question.B, question.C, question.D} {
		options = append(options, map[string]interface{}{
			"label": fmt.Sprintf("%c. %s", quizLetters[i], strings.TrimSpace(choice)),
			"func":  fmt.Sprintf("%s%d_%d_%d", questQuizAnswerPrefix, spec.questID, token, i),
		})
	}
	prompt := fmt.Sprintf("Câu %d/%d\n%s", streak+1, spec.streak, question.T)
	if err := ctx.Connection.SendCallbackSync("onList", spec.npcID, h.npcDisplayName(spec.npcID), prompt, options); err != nil && h.logger != nil {
		h.logger.Error("Failed to send quest quiz question", zap.Int("quest_id", spec.questID), zap.Error(err))
	}
}

func parseQuestQuizAnswer(funcID string) (questID int, token int64, choice int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(funcID, questQuizAnswerPrefix), "_")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	questID, errQ := strconv.Atoi(parts[0])
	token, errT := strconv.ParseInt(parts[1], 10, 64)
	choice, errC := strconv.Atoi(parts[2])
	return questID, token, choice, errQ == nil && errT == nil && errC == nil && choice >= 0 && choice < len(quizLetters)
}

func (h *Handler) answerQuestQuiz(ctx *rtmp.RPCContext, charID int64, funcID string) {
	questID, token, choice, ok := parseQuestQuizAnswer(funcID)
	if !ok {
		h.dungeonNote(ctx, "Câu trả lời không hợp lệ.")
		return
	}
	session, valid := h.questQuiz.take(charID, token)
	spec, declared := questQuizByQuest(questID)
	if !valid || !declared || session.questID != questID {
		h.dungeonNote(ctx, "Câu hỏi này đã hết hiệu lực, hãy nhận lại thử thách.")
		return
	}
	if !h.questQuizActive(ctx.Context, charID, spec.questID) || h.currentMap(ctx, charID) != session.mapID {
		h.dungeonNote(ctx, "Bạn không còn đủ điều kiện làm thử thách này.")
		return
	}
	if choice != session.correct {
		h.dungeonNote(ctx, "Sai rồi! Chuỗi trả lời đúng quay về 0, hãy thử lại.")
		h.askQuestQuizQuestion(ctx, charID, spec, 0, map[int]bool{})
		return
	}
	nextStreak := session.streak + 1
	if nextStreak < spec.streak {
		h.askQuestQuizQuestion(ctx, charID, spec, nextStreak, session.asked)
		return
	}
	h.awardQuestQuizItem(ctx, charID, spec, session.mapID)
}

func (h *Handler) awardQuestQuizItem(ctx *rtmp.RPCContext, charID int64, spec questQuizSpec, expectedMapID int) {
	if h.itemService == nil {
		h.dungeonNote(ctx, "Hệ thống túi đồ chưa sẵn sàng.")
		return
	}
	unlock := h.itemService.LockCharacter(charID)
	defer unlock()

	if !h.questQuizActive(ctx.Context, charID, spec.questID) {
		h.dungeonNote(ctx, "Bạn hiện không có nhiệm vụ này.")
		return
	}
	if h.currentMap(ctx, charID) != expectedMapID {
		h.dungeonNote(ctx, "Bạn đã rời khỏi vị trí NPC.")
		return
	}
	if h.questQuizBagCount(ctx.Context, charID, spec.itemID) >= spec.need {
		h.dungeonNote(ctx, "Bạn đã có đủ vật phẩm nhiệm vụ.")
		return
	}
	grant := appitem.BagGrant{TemplateID: spec.itemID, ItemType: domainitem.ItemTypeQuest, Count: spec.need}
	ledger, err := h.giveLocked(ctx.Context, charID, grant)
	if err != nil {
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			h.dungeonNote(ctx, "Túi đồ đã đầy, hãy dọn trống rồi thử lại.")
			return
		}
		if h.logger != nil {
			h.logger.Error("Failed to award quest quiz item", zap.Int64("char_id", charID), zap.Int("quest_id", spec.questID), zap.Error(err))
		}
		h.dungeonNote(ctx, "Không thể trao vật phẩm nhiệm vụ.")
		return
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, charID, ledger.Drain())

	itemName := h.getItemTemplateName(spec.itemID)
	itemKind := 0
	if tpl := h.getItemTemplate(spec.itemID); tpl != nil {
		itemKind = int(tpl.Kind)
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onAddItem", domainitem.BuildAddItemNotice(spec.itemID, spec.need, spec.need, 0, domainitem.TableItemTemplate, itemName, itemKind))
	}
	if h.questService != nil {
		_, _ = h.questService.OnItemCollected(ctx.Context, charID, spec.itemID, spec.need)
	}
	if h.questNotify != nil {
		h.questNotify.PushCollectQuestNpcStates(ctx, charID)
	}
	h.dungeonNote(ctx, fmt.Sprintf("Chính xác! Bạn đã hoàn thành thử thách và nhận [%s].", itemName))
}
