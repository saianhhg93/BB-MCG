// What the gatekeepers and the hosts say, and which choices they offer. The choices come back as sky_* scripts.
//
// Flash has no yes/no window for these questions, so both clients get a second list instead.
package skypark

import (
	"fmt"
	"strconv"
	"strings"

	app "mcgame-server/internal/application/skypark"
	domain "mcgame-server/internal/domain/skypark"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const scriptPrefix = "sky_"

const rulesText = `1. Đội từ 1 đến 5 người, mỗi người cấp 50 trở lên. Vào ra bất kỳ lúc nào, màn chưa qua thì lần sau chơi tiếp.
2. Có sáu màn. Mỗi màn mỗi người được mở rương một lần mỗi tuần.
3. Nếu tiến độ trong đội không giống nhau, đội chơi tiếp từ tiến độ cao nhất. Màn bị bỏ qua không thể quay lại nhận rương, hãy lập đội với người có tiến độ gần nhau.
4. Ghi Chép Vượt Ải giúp giảm độ khó một số màn. Trong thời gian lễ hội, hoàn thành 10 vòng nhiệm vụ học viện, 10 vòng trị an hoặc nhiệm vụ 200 vòng đều có cơ hội nhận được.
5. Tiến độ đặt lại vào 6 giờ sáng thứ Năm hằng tuần.
6. Vé Hội Vui Chơi chỉ dùng trong thời gian lễ hội, kết thúc lễ hội sẽ bị thu hồi.`

var stageTexts = [app.StageCount]string{
	"Các ngươi phải hạ hết đối thủ trong vòng 3 lượt. Nhanh lên nào!",
	"Mỗi người trả lời 10 câu hỏi. Cả đội chỉ được sai tối đa 3 câu, sai nhiều hơn thì phải thắng một trận phạt.",
	"Hãy thắng cả ta lẫn ảnh ảo của ta. Số lượt của hai trận chỉ được chênh nhau tối đa 3 lượt.",
	"Trong 15 hộp quà chỉ có một hộp thật. Mở nhầm sẽ gặp Vận Xui. Các ngươi có thể tách đội để tìm cho nhanh.",
	"Chỉ hạ Diễn Viên có tên màu đỏ. Hạ nhầm một người ngây thơ là thua ngay!",
	"Đây là thử thách cuối cùng, hãy đánh bại tất cả!",
}

type choice struct{ label, script string }

func (h *Handler) list(conn *rtmp.Connection, npcID int, text string, choices ...choice) {
	options := make([]map[string]interface{}, 0, len(choices))
	for _, c := range choices {
		options = append(options, map[string]interface{}{"label": c.label, "func": scriptPrefix + c.script})
	}
	if err := conn.SendCallbackSync("onList", npcID, h.Park.NPCName(npcID), text, options); err != nil {
		h.Logger.Error("sky park menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func (h *Handler) GateMenu() (string, []map[string]interface{}) {
	text := noteClosed
	choices := []choice{{"Quy tắc", "rules"}}
	if setting, open := domain.Open(h.Runs.Now()); open {
		text = fmt.Sprintf("Lễ hội Công Viên Trên Không đang mở đến %s. Sáu màn thử thách đang chờ các ngươi!", setting.End.Format("15:04 ngày 02/01/2006"))
		choices = []choice{{"Vào Công Viên Trên Không", "enter"}, {"Tiến độ tuần này", "status"}, {"Quy tắc", "rules"}, {"Cửa hàng vé", "shop"}}
	}
	options := make([]map[string]interface{}, 0, len(choices))
	for _, c := range choices {
		options = append(options, map[string]interface{}{"label": c.label, "func": scriptPrefix + c.script})
	}
	return text, options
}

func (h *Handler) Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool {
	if npcID == app.GateNPC {
		text, options := h.GateMenu()
		if err := ctx.Connection.SendCallbackSync("onList", npcID, h.Park.NPCName(npcID), text, options); err != nil {
			h.Logger.Error("sky park menu not sent", zap.Int("npc_id", npcID), zap.Error(err))
		}
		return true
	}
	if !app.IsHost(npcID) {
		return false
	}
	run, park, ok := h.Park.RunOf(charID)
	if !ok || !park.HostOf(npcID) {
		say(ctx.Connection, noteOutside)
		return true
	}
	h.hostMenu(ctx.Connection, npcID, park, run.LeaderID == charID, charID)
	return true
}

func (h *Handler) hostMenu(conn *rtmp.Connection, npcID int, park *app.Park, leader bool, charID int64) {
	out := choice{"Thoát", "exit"}
	host := strconv.Itoa(npcID)
	switch {
	case park.Cleared && !leader:
		h.list(conn, npcID, "Chúc mừng, các ngươi đã qua màn! Hãy mở rương của mình rồi chờ đội trưởng đi tiếp.", out)
	case park.Cleared && park.Stage == app.StageCount:
		h.list(conn, npcID, "Chúc mừng, các ngươi đã qua hết sáu màn! Nhớ mở rương trước khi về nhé.", out)
	case park.Cleared:
		h.list(conn, npcID, "Chúc mừng, các ngươi đã qua màn! Nhớ mở rương trước khi đi tiếp nhé.", choice{"Màn tiếp", "next"}, out)
	case !leader:
		h.list(conn, npcID, stageTexts[park.Stage-1]+"\nHãy để đội trưởng nói chuyện với ta.", out)
	case park.Hunt != nil && park.Hunt.Finder != 0:
		h.list(conn, npcID, "Các ngươi đã tìm thấy hộp thật! Mọi người vào lại nhóm rồi ta sẽ cho qua màn.", choice{"Qua màn", "pass_" + host}, out)
	case park.Hunt != nil:
		h.list(conn, npcID, "Hộp thật vẫn đang chờ các ngươi, mau đi tìm đi!", out)
	case park.Quiz != nil && park.Quiz.Penalty:
		h.list(conn, npcID, "Các ngươi sai quá nhiều, phải thắng trận phạt mới được qua.", append(h.ease(park, host), choice{"Đánh trận phạt", "fight_" + host}, out)...)
	case park.Quiz != nil && park.Quiz.Finished(charID):
		h.list(conn, npcID, "Ngươi đã trả lời xong. Ai chưa trả lời sẽ bị tính là sai, nộp bài chứ?", choice{"Nộp bài", "done"}, out)
	default:
		h.list(conn, npcID, stageTexts[park.Stage-1], append(append([]choice{{"Thách đấu", "fight_" + host}}, h.ease(park, host)...), out)...)
	}
}

func (h *Handler) ease(park *app.Park, host string) []choice {
	if !park.CanEase() {
		return nil
	}
	return []choice{{"Giảm độ khó", "easy_" + host}}
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	rest, ok := strings.CutPrefix(funcID, scriptPrefix)
	if !ok {
		return false
	}
	name, tail, _ := strings.Cut(rest, "_")
	switch name {
	case "enter":
		say(ctx.Connection, h.enter(ctx, charID))
	case "rules":
		_ = ctx.Connection.SendCallback("a", rulesText)
	case "status":
		h.status(ctx, charID)
	case "shop":
		h.shop(ctx)
	case "stay":
	default:
		h.act(ctx, charID, name, tail)
	}
	return true
}

func (h *Handler) shop(ctx *rtmp.RPCContext) {
	if !domain.IsOpen(h.Runs.Now()) {
		say(ctx.Connection, noteClosed)
		return
	}
	if err := ctx.Connection.SendCallbackSync("openShopById", app.ShopID); err != nil {
		h.Logger.Error("sky park shop not opened", zap.Error(err))
	}
}

func (h *Handler) status(ctx *rtmp.RPCContext, charID int64) {
	week, err := h.Park.Week(ctx.Context, []int64{charID})
	if err != nil {
		h.Logger.Error("sky park week not read", zap.Int64("char_id", charID), zap.Error(err))
		say(ctx.Connection, noteFailed)
		return
	}
	rec := week[charID]
	var text strings.Builder
	for stage := 1; stage <= app.StageCount; stage++ {
		state := "chưa qua"
		switch {
		case rec.Took(stage):
			state = "đã nhận rương"
		case stage <= rec.Passed:
			state = "đã qua, không nhận rương"
		}
		fmt.Fprintf(&text, "Màn %d, %s: %s\n", stage, app.StageName(stage), state)
	}
	text.WriteString("Tiến độ đặt lại vào 6 giờ sáng thứ Năm.")
	_ = ctx.Connection.SendCallback("a", text.String())
}
