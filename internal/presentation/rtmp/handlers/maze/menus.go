// What the player sees of the open cell: panels pushed to the H5 client, NPC menus for Flash and for the guide.
package maze

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/application/dungeonrun"
	appmaze "mcgame-server/internal/application/maze"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type choice struct {
	label  string
	script string
	arg    int
}

func (h *Handler) list(conn *rtmp.Connection, run *dungeonrun.Run, w *appmaze.Walk, text string, choices ...choice) {
	options := make([]map[string]interface{}, 0, len(choices))
	for _, c := range choices {
		options = append(options, map[string]interface{}{"label": c.label, "func": fmt.Sprintf("%s%s_%d_%d", scriptPrefix, c.script, w.Step, c.arg)})
	}
	if err := conn.SendCallbackSync("onList", appmaze.GuideID(run.ID), appmaze.GuideName, text, options); err != nil {
		h.Logger.Error("maze menu not sent", zap.Int64("run_id", run.ID), zap.Error(err))
	}
}

func (h *Handler) present(conn *rtmp.Connection, run *dungeonrun.Run, w *appmaze.Walk) {
	if w.End != "" {
		return
	}
	if conn.IsWebSocket() {
		h.showWalk(conn, w)
		switch w.Phase {
		case appmaze.PhaseShop:
			_ = conn.SendCallback("showMazeShopPanel")
			note(conn, "Mua xong hãy gặp Người Dẫn Đường Mê Trận để đi tiếp.")
			return
		case appmaze.PhaseLottery:
			_ = conn.SendCallback("showMazeLotteryPanel", w.LotteryWire())
			return
		case appmaze.PhaseAsk, appmaze.PhaseFight:
			_ = conn.SendCallback("showMazeDiscPanel", map[string]interface{}{"type": w.Cell})
			return
		}
	}
	h.menu(conn, run, w)
}

func (h *Handler) showWalk(conn *rtmp.Connection, w *appmaze.Walk) {
	if !conn.IsWebSocket() {
		return
	}
	_ = conn.SendCallback("updateMazeInfoData", w.Wire())
	if w.Lucky {
		h.Later(settleDelay, func() {
			_ = conn.SendCallback("upMazeBuff", map[string]interface{}{strconv.Itoa(luckBuff): luckBuff})
		})
	}
}

func headline(w *appmaze.Walk) string {
	return fmt.Sprintf("Ô %d/%d. Lực Hành Động: %d. Bỏ qua: %d. Hồi phục: %d.\n[%s] %s",
		appmaze.Route[w.Pos], appmaze.Route[appmaze.End], w.Acts, w.Skips, w.Recovers, appmaze.CellName(w.Cell), appmaze.CellWhat(w.Cell))
}

func (h *Handler) menu(conn *rtmp.Connection, run *dungeonrun.Run, w *appmaze.Walk) {
	var choices []choice
	switch {
	case w.Phase == appmaze.PhaseShop:
		for i, offer := range appmaze.Offers {
			if !w.HasBought(i + 1) {
				choices = append(choices, choice{fmt.Sprintf("Mua %s: %d vàng (giá gốc %d)", h.itemName(offer.ItemID), offer.After, offer.Before), "buy", i + 1})
			}
		}
		choices = append(choices, choice{"Đi tiếp", "pass", 0})
	case w.Phase == appmaze.PhaseLottery:
		choices = append(choices, choice{"Rút thưởng", "draw", 0}, choice{"Xem và loại bớt vật phẩm", "drops", 0})
	case w.Phase == appmaze.PhaseQuiz:
		choices = append(choices, choice{fmt.Sprintf("Trả lời câu %d/%d", w.Asked+1, appmaze.QuizTotal), "ask", 0})
	case w.Phase == appmaze.PhaseFight:
		choices = append(choices, choice{"Vào trận", "confirm", 0})
	default:
		choices = append(choices, choice{"Xác nhận", "confirm", 0}, choice{fmt.Sprintf("Bỏ qua (còn %d lượt)", w.Skips), "skip", 0})
	}
	choices = append(choices, choice{"Hồi phục và mua thêm lượt", "kit", 0}, choice{"Rời Mê Trận", "exit", 0})
	h.list(conn, run, w, headline(w), choices...)
}

func (h *Handler) kitMenu(v *visit) {
	h.list(v.Connection, v.run, v.walk, fmt.Sprintf("Lượt Bỏ qua: %d. Lượt Hồi phục: %d.", v.walk.Skips, v.walk.Recovers),
		choice{"Hồi phục đầy HP cho nhân vật và pet", "heal", 0},
		choice{fmt.Sprintf("Mua 1 lượt Hồi phục: %d vàng", appmaze.ExtraRecover), "moreheal", 0},
		choice{fmt.Sprintf("Mua 1 lượt Bỏ qua: %d vàng", appmaze.ExtraSkipGold), "moreskip", 0},
		choice{"Quay lại", "back", 0})
}

func (h *Handler) dropMenu(v *visit) {
	if v.walk.Phase != appmaze.PhaseLottery {
		return
	}
	choices := []choice{{"Rút thưởng", "draw", 0}}
	for _, p := range v.walk.OpenPrizes() {
		choices = append(choices, choice{fmt.Sprintf("Loại %s: %d vàng", h.itemName(p.ItemID), v.walk.DropCost()), "drop", p.Seat})
	}
	h.list(v.Connection, v.run, v.walk, fmt.Sprintf("Loại bớt vật phẩm không muốn nhận, tối đa %d lần. Đã loại %d.", appmaze.MaxDrops, len(v.walk.Dropped)), choices...)
}
