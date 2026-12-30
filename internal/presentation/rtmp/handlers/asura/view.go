// What the client is told, with the keys of DotaPanel.as. The whole field goes to a client a few seconds after it was first seen on the map,
// because loading the map wipes it, and again whenever the panel is opened. After that only changes are sent: the client reads units it does
// not know without checking, so nothing is sent to a client that has not got the whole field yet.
package asura

import (
	"fmt"
	"strconv"
	"time"

	appasura "mcgame-server/internal/application/asura"
	domain "mcgame-server/internal/domain/asura"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	loadingTime  = 4 * time.Second
	firstRankTab = 3
	playing      = 1
	finished     = 2
)

var camps = [3]string{"", "A", "B"}

type object = map[string]interface{}

func unitData(index int, u *domain.Unit) object {
	return object{
		"index": appasura.UnitID(index, u.Serial), "npcId": u.NPC, "group": u.Side, "lineId": u.Lane, "pIndex": u.Slot,
		"hp": float64(u.HP), "maxhp": float64(u.MaxHP()), "isDead": u.Dead(), "inBattle": u.Battle, "inAttack": u.Attack, "isBattle": u.Battle,
		"speed": -domain.Speed, "moveTime": float64(u.Walked.Milliseconds()), "startMoveTime": float64(u.Since.UnixMilli()),
		"nx": u.X() / 10, "ny": u.Y() / 10,
	}
}

func fieldData(index int, units []*domain.Unit) object {
	out := object{}
	for _, camp := range camps[1:] {
		out["npcs"+camp], out["towers"+camp], out["centers"+camp] = object{}, object{}, object{}
	}
	for _, u := range units {
		id, camp := strconv.Itoa(appasura.UnitID(index, u.Serial)), camps[u.Side]
		if u.Kind == domain.Soldier {
			out["npcs"+camp].(object)[id] = unitData(index, u)
			continue
		}
		list := out["towers"+camp].(object)
		if u.Kind == domain.City {
			list = out["centers"+camp].(object)
		}
		lane := strconv.Itoa(u.Lane)
		if list[lane] == nil {
			list[lane] = object{}
		}
		list[lane].(object)[id] = unitData(index, u)
	}
	return out
}

func springData(index int, out object) {
	for _, sp := range domain.Springs() {
		key, line := "recover"+camps[sp.Side], strconv.Itoa(sp.Line)
		if out[key] == nil {
			out[key] = object{}
		}
		out[key].(object)[line] = object{"0": object{"index": appasura.UnitID(index, sp.Serial), "npcId": sp.NPC, "group": sp.Side, "lineId": sp.Line, "pIndex": 0, "isDead": false}}
	}
}

func (h *Handler) sendField(conn *rtmp.Connection, index int, now time.Time) {
	view, there := h.War.View(index)
	if !there {
		return
	}
	data := fieldData(index, view.Units)
	springData(index, data)
	data["state"], data["HPA"], data["HPB"] = playing, float64(view.City[domain.Alliance]), float64(view.City[domain.Demons])
	if view.Winner != 0 {
		data["state"] = finished
	}
	data["totalScoreA"], data["totalScoreB"] = view.Kills[domain.Alliance], view.Kills[domain.Demons]
	_ = conn.SendCallback("onGetDotaData", object{"tData": data, "nt": float64(now.UnixMilli())})
	h.shown[conn.ID] = true
}

func (h *Handler) showField(now time.Time, stay []*rtmp.Connection) {
	seen, shown := make(map[uint32]time.Time, len(stay)), make(map[uint32]bool, len(stay))
	for _, conn := range stay {
		since, known := h.seen[conn.ID]
		if !known {
			since = now
		}
		seen[conn.ID], shown[conn.ID] = since, h.shown[conn.ID]
	}
	h.seen, h.shown = seen, shown
	for _, conn := range stay {
		if !shown[conn.ID] && now.Sub(seen[conn.ID]) >= loadingTime && !conn.IsInBattle() {
			h.sendField(conn, h.arenaOf(conn.GetChannelID()), now)
		}
	}
}

func (h *Handler) publish(r appasura.Report, now time.Time, stay []*rtmp.Connection) {
	sync := fieldData(r.Arena, r.Changed)
	sync["HPA"], sync["HPB"] = float64(r.City[domain.Alliance]), float64(r.City[domain.Demons])
	squads := map[int][]object{domain.Alliance: {}, domain.Demons: {}}
	for _, u := range r.Fresh {
		squads[u.Side] = append(squads[u.Side], unitData(r.Arena, u))
	}
	for _, conn := range stay {
		if h.arenaOf(conn.GetChannelID()) != r.Arena || !h.shown[conn.ID] {
			continue
		}
		if len(r.Changed) > 0 {
			_ = conn.SendCallback("onDotaSynchroData", sync)
		}
		if len(r.Fresh) > 0 {
			_ = conn.SendCallback("onGetDotaRefreshNpc", object{"npcA": squads[domain.Alliance], "npcB": squads[domain.Demons]})
		}
	}
	if r.Winner == 0 {
		return
	}
	text := fmt.Sprintf("Trận Tu La kết thúc, phe %s chiến thắng! Hãy mở bảng Chiến Trường Tula để nhận thưởng.", campNames[r.Winner])
	for _, conn := range stay {
		if h.arenaOf(conn.GetChannelID()) == r.Arena {
			_ = conn.SendCallback("onDotaGameEnd", object{"state": finished, "HPA": sync["HPA"], "HPB": sync["HPB"]})
			note(conn, text)
		}
	}
}

func (h *Handler) GetPanelData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID := player(ctx)
	if charID <= 0 {
		return nil, nil
	}
	index := max(h.arenaOf(ctx.Connection.GetChannelID()), 0)
	board, err := h.War.Board(ctx.Context, charID, index)
	if err != nil {
		h.Logger.Error("asura board not read", zap.Int64("char_id", charID), zap.Error(err))
		note(ctx.Connection, noteFailed)
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onDataGetPanelData", panelData(board))
	if onField(ctx.Connection) && !ctx.Connection.IsInBattle() {
		h.gate.Lock()
		defer h.gate.Unlock()
		h.sendField(ctx.Connection, h.arenaOf(ctx.Connection.GetChannelID()), h.War.Now())
	}
	return nil, nil
}

func panelData(b appasura.Board) object {
	towers := object{}
	for _, u := range b.Units {
		if u.Kind == domain.Tower {
			towers[fmt.Sprintf("%s%d%d", camps[u.Side], u.Lane, u.Slot)] = object{"now": float64(u.HP), "max": float64(u.MaxHP())}
		}
	}
	state := playing
	if b.Winner != 0 {
		state = finished
	}
	out := object{
		"battle": object{"scoreA": b.Scores[domain.Alliance], "scoreB": b.Scores[domain.Demons], "HPA": float64(b.City[domain.Alliance]), "HPB": float64(b.City[domain.Demons])},
		"tower":  towers, "npc": object{"lvlA": b.Level[domain.Alliance], "lvlB": b.Level[domain.Demons]}, "score": b.Mine, "state": state, "rank": nil,
	}
	if len(b.Ranks) == 0 {
		return out
	}
	ranks := object{}
	for index, list := range b.Ranks {
		rows := make([]object, 0, len(list))
		for _, f := range list {
			rows = append(rows, object{"rank": f.Rank - 1, "name": f.Name, "group": f.Side, "score": f.Score, "pvp": f.PVP})
		}
		ranks[strconv.Itoa(firstRankTab+index)] = rows
	}
	out["rank"] = ranks
	return out
}
