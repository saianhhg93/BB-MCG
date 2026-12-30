// What the panels draw: the three games as the client reads them, the rankings, the packs, and the envoy who sells for Điểm Chu Niên. His date
// in the NPC table is long over, so he is put on his old place in Đông Huyền Thành as an event NPC.
package magicparty

import (
	"context"
	"fmt"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	appmagicparty "mcgame-server/internal/application/magicparty"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/magicparty"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func pointKey() string {
	d, _ := domainchar.GameCurrencyDescriptor(domainchar.CurrencyAnniversary)
	return d.ClientKey
}

func endNote(points int) string {
	return fmt.Sprintf("Trò chơi kết thúc, bạn được %d điểm và %d Điểm Chu Niên.", points, points)
}

func playing(over bool) int {
	if over {
		return 0
	}
	return 1
}

func score[G any](t *appmagicparty.Table[G]) interface{} { return t.Points }

func farmView(t *farm) interface{} {
	g := t.Game
	return object{"map": g.Map(t.Over), "pos": []int{g.Row, g.Col}, "dir": g.Dir, "lastNum": g.Left, "totalNum": g.Total, "score": t.Points, "state": playing(t.Over)}
}

func dynamiteView(t *farm) interface{} { return object{"cnum": t.Game.Left, "lnum": t.Game.Total} }

func scaleView(t *scale) interface{} {
	g := t.Game
	return object{"steelyardArr": g.Kinds(), "targetWeight": g.Target, "steelyardWeight": g.Shown(t.Over), "openFlag": g.Seen || t.Over, "state": playing(t.Over),
		"stoneNum": g.Count(), "lastNum": g.Left, "totalNum": g.Total, "score": t.Points}
}

func cells(f domain.Face) [][]int {
	out := make([][]int, len(f))
	for i := range f {
		out[i] = f[i][:]
	}
	return out
}

func cubeView(t *cube) interface{} {
	g := t.Game
	return object{"middle": cells(g.Middle), "left": cells(g.West), "right": cells(g.East), "top": cells(g.North), "bottom": cells(g.South), "replaceCube": g.Spare,
		"lastNum": g.Left, "totalNum": g.Total, "score": t.Points, "state": playing(t.Over)}
}

func scope(args []interface{}) (int, bool) {
	list, ok := numbers(args, 1)
	if !ok || list[0] < 1 || list[0] > 2 {
		return 0, false
	}
	return list[0], true
}

func sendRank(conn *rtmp.Connection, kind int, rows []object) {
	_ = conn.SendCallback("onUpdateAnniRank", object{"type": kind, "rank": rows})
}

func (h *Handler) ownRank(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	kind, ok := scope(args)
	if player(ctx) <= 0 || !ok {
		return nil, nil
	}
	read, tab := h.Party.Today, 1
	if kind == 2 {
		read, tab = h.Party.Week, 4
	}
	list, err := read(ctx.Context)
	if err != nil {
		h.Logger.Error("magic party ranking not read", zap.Error(err))
		return nil, nil
	}
	rows := make([]object, 0, len(list))
	for i, e := range list {
		rows = append(rows, object{"rank": i + 1, "cid": e.CharacterID, "name": e.Name, "score": e.Points})
	}
	sendRank(ctx.Connection, tab, rows)
	return nil, nil
}

func emptyRank(tab int) rtmp.HandlerFunc {
	return func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
		if kind, ok := scope(args); ok && player(ctx) > 0 {
			sendRank(ctx.Connection, tab+3*(kind-1), []object{})
		}
		return nil, nil
	}
}

func (h *Handler) award(claim func(context.Context, int64) (*appitem.Ledger, error)) rtmp.HandlerFunc {
	return func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
		charID := player(ctx)
		list, ok := numbers(args, 1)
		if charID <= 0 || !ok {
			return nil, nil
		}
		if list[0] != 1 {
			note(ctx.Connection, "Xếp hạng liên server chưa mở, chỉ nhận được quà xếp hạng cống hiến của server này.")
			return nil, nil
		}
		ledger, err := claim(ctx.Context, charID)
		if err != nil {
			note(ctx.Connection, appitem.RefusalText(err, noteFailed))
			return nil, nil
		}
		rtmputils.SendLedger(ctx.Connection, ledger, h.Bag.BuildClientItemDTO)
		note(ctx.Connection, "Nhận quà xếp hạng Đại Tiệc Pháp Thuật thành công!")
		return nil, nil
	}
}

func (h *Handler) AddTo(list map[string]interface{}, mapID, _ int) {
	key := strconv.Itoa(domain.EnvoyNPC)
	if _, there := list[key]; there || mapID != domain.EnvoyMap {
		return
	}
	if npc := h.Data.GetNPC(domain.EnvoyNPC); npc != nil {
		list[key] = object{"nid": domain.EnvoyNPC, "x": int(npc.PosX), "y": int(npc.PosY), "name": npc.Name, "resCode": int64(npc.ResCode), "type": int(npc.Type)}
	}
}
