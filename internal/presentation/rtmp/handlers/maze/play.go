// Settling the open cell: moves, health, battles, questions, and the EXP won. News of a battle waits until it is played.
package maze

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appmaze "mcgame-server/internal/application/maze"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type parcel struct {
	say       string
	exp       int64
	leveledUp bool
	lost      bool
	before    appmaze.Vitals
}

type question struct {
	runID   int64
	step    int
	asked   int
	token   int
	correct int
}

func share(maxHP, pct int) int { return maxHP * pct / 100 }

func (h *Handler) later(charID int64, wait time.Duration) {
	h.Later(wait, func() {
		v := h.visitOf(charID)
		if v == nil || !h.hold(charID) {
			return
		}
		defer h.release(charID)
		if h.enterable(v) == "" {
			h.goOn(v)
		}
	})
}

func (h *Handler) goOn(v *visit) {
	if !h.over(v) {
		h.present(v.Connection, v.run, v.walk)
	}
}

func (h *Handler) confirm(v *visit) interface{} {
	if !h.ready(v) {
		return h.wire(v)
	}
	if h.over(v) {
		return nil
	}
	if v.walk.IsFight() {
		h.fight(v)
		return h.wire(v)
	}
	if v.walk.Phase != appmaze.PhaseAsk {
		h.present(v.Connection, v.run, v.walk)
		return h.wire(v)
	}
	w, out, err := h.Maze.Confirm(v.Context, v.run.ID, v.walk)
	if errors.Is(err, appmaze.ErrGone) {
		return h.wire(v)
	}
	if err != nil {
		h.failed(v, "cell not settled", err)
		return h.wire(v)
	}
	v.walk = w
	if out.VitalsPct != 0 {
		if err := h.Battles.ChangeVitals(v.Context, v.charID, func(_ int64, hp, maxHP int) int {
			return max(1, min(hp+share(maxHP, out.VitalsPct), maxHP))
		}); err != nil {
			h.Logger.Error("maze health not changed", zap.Int64("char_id", v.charID), zap.Int("pct", out.VitalsPct), zap.Error(err))
		}
	}
	note(v.Connection, out.News)
	if w.Phase == appmaze.PhaseQuiz {
		h.ask(v)
	} else {
		h.goOn(v)
	}
	return h.wire(v)
}

func (h *Handler) wire(v *visit) interface{} {
	if v.walk == nil || v.walk.End != "" {
		return nil
	}
	return v.walk.Wire()
}

func (h *Handler) skip(v *visit) interface{} {
	if !h.ready(v) {
		return h.wire(v)
	}
	if h.over(v) {
		return nil
	}
	w, err := h.Maze.Skip(v.Context, v.run.ID)
	switch {
	case errors.Is(err, appmaze.ErrNoneLeft):
		note(v.Connection, "Đã hết lượt Bỏ qua, bạn có thể mua thêm.")
		h.present(v.Connection, v.run, v.walk)
	case errors.Is(err, appmaze.ErrGone):
		h.present(v.Connection, v.run, v.walk)
	case err != nil:
		h.failed(v, "cell not skipped", err)
	default:
		v.walk = w
		h.goOn(v)
	}
	return h.wire(v)
}

func (h *Handler) passShop(v *visit) {
	w, err := h.Maze.Finish(v.Context, v.run.ID, appmaze.PhaseShop)
	if errors.Is(err, appmaze.ErrGone) {
		return
	}
	if err != nil {
		h.failed(v, "shop not left", err)
		return
	}
	v.walk = w
	h.goOn(v)
}

func (h *Handler) fight(v *visit) {
	var before appmaze.Vitals
	if err := h.Battles.ChangeVitals(v.Context, v.charID, func(petID int64, hp, _ int) int {
		if petID == 0 {
			before.HP = hp
		} else {
			before.PetID, before.PetHP = petID, hp
		}
		return hp
	}); err != nil {
		h.failed(v, "health not read", err)
		return
	}
	if before.HP <= 0 {
		note(v.Connection, "Bạn đã hết máu, hãy hồi phục trước.")
		return
	}
	enemies, err := h.Maze.Enemies(v.walk)
	if err != nil {
		h.failed(v, "enemies not built", err)
		return
	}
	w, err := h.Maze.BeginFight(v.Context, v.run.ID, before)
	if err != nil {
		h.failed(v, "battle not saved", err)
		return
	}
	v.walk = w
	_, err = h.Battles.StartStageBattle(v.Context, []int64{v.charID}, appmaze.MapID, v.Connection.GetChannelID(), enemies,
		v.Connection.IsPlayerInFront(), h.Maze.BattleContext(v.run.ID, w))
	if err != nil {
		if w, undoErr := h.Maze.CancelFight(v.Context, v.run.ID); undoErr == nil {
			v.walk = w
		}
		h.failed(v, "battle not started", err)
	}
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	if len(ev.PlayerIDs) == 0 {
		return
	}
	charID := ev.PlayerIDs[0]
	before, err := h.Maze.BattleEnded(ctx, ev)
	if err != nil {
		if !errors.Is(err, appmaze.ErrGone) && !errors.Is(err, dungeonrun.ErrRunNotFound) {
			h.Logger.Error("maze battle result not saved", zap.Int64("run_id", ev.InstanceRunID), zap.Error(err))
		}
		return
	}
	p := parcel{lost: !ev.Won, before: before, say: "Chiến thắng! Tiếp tục đi trong Mê Trận."}
	if p.lost {
		p.say = "Thua trận, nhân vật và pet mất 20% HP."
	}
	h.mu.Lock()
	h.parcels[charID] = p
	h.mu.Unlock()
	h.payExp(ctx, ev.InstanceRunID, charID)
}

func (h *Handler) AfterBattle(ctx context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	h.mu.Lock()
	p, ok := h.parcels[charID]
	delete(h.parcels, charID)
	h.mu.Unlock()
	if !ok {
		return
	}
	if err := h.Battles.ChangeVitals(ctx, charID, func(petID int64, hp, maxHP int) int {
		if p.lost && petID == 0 {
			hp = p.before.HP - share(maxHP, appmaze.VitalsPct)
		}
		if p.lost && petID > 0 && petID == p.before.PetID {
			hp = p.before.PetHP - share(maxHP, appmaze.VitalsPct)
		}
		return max(1, min(hp, maxHP))
	}); err != nil {
		h.Logger.Error("maze health not settled after battle", zap.Int64("char_id", charID), zap.Error(err))
	}
	note(conn, p.say)
	h.tellExp(charID, p.exp, p.leveledUp)
	v := h.visitOf(charID)
	if v == nil || !h.hold(charID) {
		return
	}
	defer h.release(charID)
	if h.enterable(v) == "" {
		h.goOn(v)
	}
}

func (h *Handler) payExp(ctx context.Context, runID, charID int64) bool {
	exp, err := h.Maze.TakeExp(ctx, runID)
	if err != nil {
		h.Logger.Error("maze exp not taken", zap.Int64("run_id", runID), zap.Error(err))
		return false
	}
	if exp <= 0 {
		return true
	}
	leveledUp, err := h.addExp(ctx, charID, exp)
	if err != nil {
		h.Logger.Error("maze exp not paid", zap.Int64("char_id", charID), zap.Int64("exp", exp), zap.Error(errors.Join(err, h.Maze.ReturnExp(ctx, runID, exp))))
		return false
	}
	h.mu.Lock()
	p, waiting := h.parcels[charID]
	if waiting {
		p.exp, p.leveledUp = p.exp+exp, p.leveledUp || leveledUp
		h.parcels[charID] = p
	}
	h.mu.Unlock()
	if !waiting {
		h.tellExp(charID, exp, leveledUp)
	}
	return true
}

func (h *Handler) addExp(ctx context.Context, charID, exp int64) (bool, error) {
	defer h.Items.LockCharacter(charID)()
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return false, errors.Join(errors.New("character not loaded"), err)
	}
	char = char.Clone()
	leveledUp := char.GainExperience(exp)
	return leveledUp, h.Chars.Update(ctx, char)
}

func (h *Handler) tellExp(charID, exp int64, leveledUp bool) {
	conn := h.conn(charID)
	if conn == nil || exp <= 0 {
		return
	}
	char, err := h.Chars.GetByID(context.Background(), charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendExpAndLevelUpWithRefresh(context.Background(), conn, h.Items, char, exp, leveledUp)
	note(conn, fmt.Sprintf("Nhận %d EXP Mê Trận.", exp))
}

func (h *Handler) ask(v *visit) {
	if v.walk.Phase != appmaze.PhaseQuiz {
		return
	}
	q, correct, ok := dungeonrun.PickQuestion(h.Data.ListAnswers())
	if !ok {
		note(v.Connection, "Hiện chưa có câu hỏi nào.")
		return
	}
	token := rand.Intn(1<<20) + 1
	h.mu.Lock()
	h.questions[v.charID] = question{runID: v.run.ID, step: v.walk.Step, asked: v.walk.Asked, token: token, correct: correct}
	h.mu.Unlock()
	choices := make([]choice, 0, len(dungeonrun.QuizLetters))
	for i, text := range []string{q.A, q.B, q.C, q.D} {
		choices = append(choices, choice{fmt.Sprintf("%c. %s", dungeonrun.QuizLetters[i], strings.TrimSpace(text)), "answer", token*len(dungeonrun.QuizLetters) + i})
	}
	h.list(v.Connection, v.run, v.walk, fmt.Sprintf("Câu %d/%d: %s", v.walk.Asked+1, appmaze.QuizTotal, q.T), choices...)
}

func (h *Handler) answer(v *visit, arg int) {
	token, pick := arg/len(dungeonrun.QuizLetters), arg%len(dungeonrun.QuizLetters)
	h.mu.Lock()
	q, ok := h.questions[v.charID]
	ok = ok && q.token == token && q.runID == v.run.ID && q.step == v.walk.Step && q.asked == v.walk.Asked
	if ok {
		delete(h.questions, v.charID)
	}
	h.mu.Unlock()
	if !ok {
		return
	}
	right := pick == q.correct
	w, err := h.Maze.Answer(v.Context, v.run.ID, q.asked, right)
	if err != nil {
		h.failed(v, "answer not saved", err)
		return
	}
	v.walk = w
	news := "Trả lời đúng!"
	if !right {
		news = fmt.Sprintf("Trả lời sai. Đáp án đúng là %c.", dungeonrun.QuizLetters[q.correct])
	}
	note(v.Connection, news)
	h.payExp(v.Context, v.run.ID, v.charID)
	if w.Phase == appmaze.PhaseQuiz {
		h.ask(v)
		return
	}
	h.goOn(v)
}
