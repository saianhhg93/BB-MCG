// The question window of stage 2. Both clients draw questions from their own copy of the table, so only ids are sent, and a right
// answer earns nothing by itself: it only counts towards passing the stage. The list goes out keyed by number, H5 refuses a plain list.
package skypark

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/application/dungeonrun"
	app "mcgame-server/internal/application/skypark"
	"mcgame-server/internal/infrastructure/rtmp"
)

func quizView(leaderID int64, quiz *app.Quiz, members []int64) map[string]interface{} {
	process := make(map[string]interface{}, len(members))
	for _, id := range members {
		process[strconv.FormatInt(id, 10)] = quiz.Done[id]
	}
	questions := make(map[string]interface{}, len(quiz.Questions))
	for i, id := range quiz.Questions {
		questions[strconv.Itoa(i)] = id
	}
	return map[string]interface{}{"leader_cid": leaderID, "qList": questions, "process": process}
}

func (h *Handler) AnswerMQDT(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || len(args) < 3 {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	letter, _ := args[2].(string)
	run, park, ok := h.Park.RunOf(charID)
	if !ok || !h.crewOf(run, park).has(charID) || h.inBattle(charID, ctx.Connection) {
		return nil, nil
	}
	res, err := h.Park.Answer(ctx.Context, run.ID, charID, letter)
	if h.failed(ctx.Connection, run.ID, err) {
		return nil, nil
	}
	members := res.Run.ActiveMemberIDs()
	if quiz := res.Park.Quiz; quiz.Finished(charID) && charID != run.LeaderID {
		if ch, err := h.Chars.GetByID(ctx.Context, charID); err == nil && ch != nil {
			say(h.conn(run.LeaderID), fmt.Sprintf("%s đã trả lời xong, đúng %d/%d câu.", ch.Name, quiz.Right[charID], len(quiz.Questions)))
		}
	}
	view := quizView(run.LeaderID, res.Park.Quiz, members)
	view["isCorrect"] = res.Right
	return view, nil
}

func (h *Handler) CompleteMQDT(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return nil, nil
	}
	h.act(ctx, ctx.Connection.GetCharacterID(), "done", "")
	return true, nil
}

func (h *Handler) complete(ctx *rtmp.RPCContext, run *dungeonrun.Run, team crew) {
	res, err := h.Park.CompleteQuiz(ctx.Context, run.ID, team.present)
	if h.failed(ctx.Connection, run.ID, err) {
		return
	}
	if res.Fight == nil {
		h.tell(res.Run, res.Say)
		return
	}
	h.tell(res.Run, fmt.Sprintf("Cả đội sai %d câu, quá %d câu cho phép. Trận phạt bắt đầu!", res.Park.Quiz.Mistakes(team.present), app.QuizMistakes))
	h.fight(ctx, res.Run, res.Park, *res.Fight, team.present)
}
