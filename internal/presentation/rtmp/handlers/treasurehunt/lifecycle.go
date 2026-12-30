// The hunt as the server drives it: announcements, winners at 20:00, refunds, guardians and treasure put out and taken away. A hunt that
// was still open when it closed, because the server was down at 20:00, is cancelled and refunded on the next start.
package treasurehunt

import (
	"context"
	"fmt"
	"strconv"
	"time"

	apphunt "mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const tickInterval = 5 * time.Second

func (h *Handler) Run(ctx context.Context) {
	guard.Every(ctx, h.Logger, "treasure hunt event", tickInterval, func() { h.Tick(ctx) })
}

func (h *Handler) Tick(ctx context.Context) {
	h.gate.Lock()
	defer h.gate.Unlock()
	present := h.present()
	if h.done == h.Hunt.Hunt().Key() && len(present) == 0 {
		return
	}
	d, err := h.today(ctx)
	if err != nil {
		return
	}
	h.announce(d)
	pending := h.settle(ctx, d)
	h.sweep(ctx, d, present)
	h.Hunt.ReleaseStale(h.Battles.IsCharacterInBattle)
	if d.hunt.Matching(d.now) {
		h.pair(ctx, d)
	}
	h.refresh(d)
	if d.hunt.Over(d.now) && !pending {
		h.done = d.hunt.Key()
		h.rest()
	}
}

func (h *Handler) rest() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.away, h.said = map[int64]time.Time{}, map[string]bool{}
	h.duels, h.parcels, h.tired = map[string]duel{}, map[int64][]string{}, map[int64]time.Time{}
}

func (h *Handler) announce(d day) {
	phase, text := "", ""
	switch {
	case d.hunt.Entering(d.now):
		phase, text = "enter", activitytime.Text(activitytime.TreasureHunt, "Đấu Trường Đoạt Bảo đã mở! Người chơi cấp 40 trở lên hãy gặp Sứ Giả Đoạt Bảo Kỳ Binh ở Đông Huyền Thành trước 19:15.")
	case d.hunt.Beasts(d.now):
		phase, text = "beasts", activitytime.Text(activitytime.TreasureHunt, "Thủ Hộ Thú đã xuất hiện! Hãy hạ Thủ Hộ Thú của đội đối phương trước 19:30.")
	case d.hunt.Matching(d.now):
		phase, text = "match", activitytime.Text(activitytime.TreasureHunt, "Thủ Hộ Thú đã biến mất. Hệ thống bắt đầu ghép cặp hai đội để giao chiến đến 20:00.")
	}
	if phase == "" || h.said[phase] {
		return
	}
	h.said[phase] = true
	if phase == "enter" {
		h.Server.BroadcastToAll("onSystemMidMsg", text)
		return
	}
	for bracket, st := range d.standings {
		if st.State == apphunt.BracketOpen {
			h.tell(d, bracket, text)
		}
	}
}

func (h *Handler) tell(d day, bracket int, text string) {
	for charID, e := range d.entries {
		if conn := h.conn(charID); e.In && e.Bracket == bracket && conn != nil && onField(conn) {
			_ = conn.SendCallback("onSystemMidMsg", text)
		}
	}
}

func (h *Handler) settle(ctx context.Context, d day) (pending bool) {
	for bracket, st := range d.standings {
		v := h.Hunt.Judge(d.hunt, st, d.entries)
		if v.Ruling == apphunt.Waiting {
			pending = pending || st.State == apphunt.BracketOpen
			continue
		}
		done, err := h.Hunt.Settle(ctx, d.hunt, bracket, v)
		if err != nil || !done {
			h.Logger.Error("treasure hunt not settled", zap.String("hunt", d.hunt.Key()), zap.Int("bracket", bracket), zap.Error(err))
			pending = true
			continue
		}
		h.Logger.Info("treasure hunt settled", zap.String("hunt", d.hunt.Key()), zap.Int("bracket", bracket), zap.Any("verdict", v), zap.Ints("score", st.Score[:]))
		st.State = apphunt.BracketCancelled
		if v.Ruling == apphunt.Decided {
			st.State, st.Winner = apphunt.BracketWon, v.Winner
			h.proclaim(d, st, v)
		}
		d.standings[bracket] = st
	}
	for _, e := range d.entries {
		if e.Refunded || d.standings[e.Bracket].State != apphunt.BracketCancelled {
			continue
		}
		if err := h.Hunt.Refund(ctx, d.hunt, e); err != nil {
			h.Logger.Error("treasure hunt fee not refunded", zap.Int64("char_id", e.CharacterID), zap.Error(err))
			pending = true
		}
	}
	return pending
}

func (h *Handler) proclaim(d day, st apphunt.Standing, v apphunt.Verdict) {
	dice := ""
	if v.Dice[domain.Red] > 0 {
		dice = fmt.Sprintf(" Hai đội hòa, đổ xúc xắc: Đội Đỏ %d, Đội Xanh %d.", v.Dice[domain.Red], v.Dice[domain.Blue])
	}
	h.tell(d, st.Bracket, fmt.Sprintf(activitytime.Text(activitytime.TreasureHunt, "%s.%s %s thắng! Đội thắng hãy đào kho báu trước 20:10, mỗi người %d lần."), tally(st), dice, sideNames[v.Winner], apphunt.DigsEach))
}

func (h *Handler) spawns(d day) map[int]map[int]apphunt.Spawn {
	out := map[int]map[int]apphunt.Spawn{}
	put := func(channel int, list ...apphunt.Spawn) {
		if out[channel] == nil {
			out[channel] = map[int]apphunt.Spawn{}
		}
		for _, sp := range list {
			out[channel][sp.ID] = sp
		}
	}
	if !d.hunt.Open(d.now) {
		return out
	}
	for bracket := range domain.Brackets {
		line, ok := h.line(bracket)
		if !ok {
			continue
		}
		put(line.ID, apphunt.Spawn{ID: apphunt.GateID, NPCID: domain.EnvoyNPC, X: apphunt.Gate[0], Y: apphunt.Gate[1]})
		switch d.standings[bracket].State {
		case apphunt.BracketOpen:
			put(line.ID, h.Hunt.Beasts(bracket)...)
		case apphunt.BracketWon:
			put(line.ID, h.Hunt.Treasures(line.ID)...)
		}
	}
	return out
}

func (h *Handler) refresh(d day) {
	want, scenes := h.spawns(d), h.Server.GetSceneManager()
	h.mu.Lock()
	defer h.mu.Unlock()
	for channel, list := range h.shown {
		for id := range list {
			if _, stays := want[channel][id]; !stays {
				scenes.BroadcastToScene(channel, domain.MapID, 0, "onNpcOff", id)
			}
		}
	}
	for channel, list := range want {
		for id, sp := range list {
			if _, known := h.shown[channel][id]; !known {
				scenes.BroadcastToScene(channel, domain.MapID, 0, "onNpcOn", h.arrival(sp))
			}
		}
	}
	h.shown = want
}

func (h *Handler) hide(channelID, id int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, there := h.shown[channelID][id]; there {
		delete(h.shown[channelID], id)
		h.Server.GetSceneManager().BroadcastToScene(channelID, domain.MapID, 0, "onNpcOff", id)
	}
}

func (h *Handler) payload(sp apphunt.Spawn) map[string]interface{} {
	name := h.npcName(sp.NPCID)
	if apphunt.IsBeast(sp.ID) {
		name += " (" + levels(sp.Bracket) + ")"
	}
	entry := map[string]interface{}{"nid": sp.NPCID, "x": sp.X, "y": sp.Y, "name": name, "resCode": int64(0), "type": 1}
	if tpl := h.Data.GetNPC(sp.NPCID); tpl != nil {
		entry["resCode"] = int64(tpl.ResCode)
	}
	return entry
}

func (h *Handler) arrival(sp apphunt.Spawn) map[string]interface{} {
	on := h.payload(sp)
	on["id"], on["map"] = sp.ID, strconv.Itoa(domain.MapID)
	return on
}

func (h *Handler) AddTo(list map[string]interface{}, mapID, channelID int) {
	if mapID != domain.MapID {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, sp := range h.shown[channelID] {
		list[strconv.Itoa(id)] = h.payload(sp)
	}
}

func (h *Handler) showAll(conn *rtmp.Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, sp := range h.shown[conn.GetChannelID()] {
		_ = conn.SendCallback("onNpcOff", id)
		_ = conn.SendCallback("onNpcOn", h.arrival(sp))
	}
}
