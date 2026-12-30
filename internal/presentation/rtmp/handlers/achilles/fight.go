// Fights in the arena, always one against one. Every two minutes the players who are not tired are paired with the closest in level; when the
// number is odd, one of them drawn by lot waits. Between rounds anybody can be attacked with a Gai Achilles, except for 20 seconds after a fight.
package achilles

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	appachilles "mcgame-server/internal/application/achilles"
	appbuff "mcgame-server/internal/application/buff"
	domain "mcgame-server/internal/domain/achilles"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type duel struct {
	contest domain.Contest
	bySpike bool
}

type parcel struct {
	text  string
	pay   appachilles.Pay
	wins  int
	tired bool
}

type fighter struct {
	id    int64
	level int
}

func (h *Handler) ready(ctx context.Context, conn *rtmp.Connection) *domainchar.Character {
	if !h.inArena(conn) || h.fighting(conn.GetCharacterID(), conn) {
		return nil
	}
	char, err := h.Chars.GetByID(ctx, conn.GetCharacterID())
	if err != nil || char == nil || char.CurrentHP <= 0 {
		return nil
	}
	return char
}

func (h *Handler) held(charID int64, until map[int64]time.Time) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.parcels[charID]) > 0 || until[charID].After(h.Arena.Now())
}

func (h *Handler) pair(ctx context.Context, contest domain.Contest, stay []*rtmp.Connection) {
	var list []fighter
	for _, conn := range stay {
		if char := h.ready(ctx, conn); char != nil && !h.held(char.ID, h.tired) {
			list = append(list, fighter{char.ID, char.Level})
		}
	}
	h.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	if len(list)%2 == 1 {
		note(h.conn(list[0].id), "Lượt này không còn đối thủ để ghép cặp với bạn, hãy chờ lượt sau.")
		list = list[1:]
	}
	slices.SortStableFunc(list, func(a, b fighter) int { return cmp.Compare(a.level, b.level) })
	for i := 0; i+1 < len(list); i += 2 {
		if err := h.start(ctx, contest, list[i].id, list[i+1].id, false); err != nil {
			h.Logger.Error("achilles duel not started", zap.Int64("a", list[i].id), zap.Int64("b", list[i+1].id), zap.Error(err))
		}
	}
}

func (h *Handler) start(ctx context.Context, contest domain.Contest, a, b int64, bySpike bool) error {
	line, _ := h.line()
	battle, err := h.Duels.StartTeamBattle(ctx, []int64{a}, []int64{b}, domain.MapID, line.ID)
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.duels[battle.ID] = duel{contest: contest, bySpike: bySpike}
	return nil
}

func (h *Handler) Attack(ctx *rtmp.RPCContext, charID, targetID int64) bool {
	h.gate.Lock()
	defer h.gate.Unlock()
	refusal := h.attack(ctx, charID, targetID)
	if refusal != "" {
		note(ctx.Connection, refusal)
	}
	return refusal == ""
}

func (h *Handler) attack(ctx *rtmp.RPCContext, charID, targetID int64) string {
	contest, target := h.Arena.Contest(), h.conn(targetID)
	switch {
	case !contest.Open(h.Arena.Now()) || !h.inArena(ctx.Connection):
		return "Chỉ có thể truy sát trong Chiến Trường Achilles khi trận chiến đang diễn ra."
	case charID == targetID:
		return "Không thể truy sát chính mình."
	case target == nil || !h.inArena(target):
		return "Đối thủ không còn ở Chiến Trường Achilles."
	case h.fighting(targetID, target):
		return "Đối thủ đang giao chiến."
	case h.held(targetID, h.guarded):
		return "Đối thủ đang được Bảo Hộ Tấn Công, hãy chờ một lát."
	}
	me := h.ready(ctx.Context, ctx.Connection)
	if me == nil {
		return "Bạn chưa thể giao chiến, hãy hồi phục trước."
	}
	if h.ready(ctx.Context, target) == nil {
		return "Đối thủ chưa thể giao chiến."
	}
	a, err := h.Arena.Prepare(ctx.Context, charID, targetID)
	if err != nil {
		return reason(err)
	}
	if err := h.start(ctx.Context, contest, charID, targetID, true); err != nil {
		h.Logger.Error("achilles attack not started", zap.Int64("char_id", charID), zap.Int64("target_id", targetID), zap.Error(err))
		h.Arena.Cancel(ctx.Context, a)
		rtmputils.SendLedger(ctx.Connection, a.Ledger, h.Items.BuildClientItemDTO)
		return noteFailed
	}
	h.Arena.Launched(ctx.Context, a)
	rtmputils.SendLedger(ctx.Connection, a.Ledger, h.Items.BuildClientItemDTO)
	note(target, me.Name+" dùng Gai Achilles truy sát bạn!")
	return ""
}

func (h *Handler) OnPVPEnd(ctx context.Context, battle *combatdomain.Battle, winner combatdomain.Side) {
	h.mu.Lock()
	du, ours := h.duels[battle.ID]
	delete(h.duels, battle.ID)
	h.mu.Unlock()
	if !ours {
		return
	}
	if battle.HasPlayerFled() {
		winner = combatdomain.SideEnemy
	}
	f := appachilles.Fight{Contest: du.contest, BySpike: du.bySpike}
	timeUp := !battle.HasPlayerFled() && battle.CurrentRound >= battle.Rules().RoundLimit()
	for _, p := range battle.Participants {
		switch {
		case p == nil || p.EntityType != combatdomain.ParticipantTypeCharacter:
		case p.Side == winner:
			f.Winner = p.EntityID
		default:
			f.Loser, f.Drawn = p.EntityID, timeUp && p.IsAlive
		}
	}
	out := h.Arena.Settle(ctx, f)
	h.deliver(f, out)
	if out.Fighter != nil {
		h.Server.GetSceneManager().BroadcastToScene(battle.ChannelID, domain.MapID, 0, "onUpdateCrossDFRank", record(*out.Fighter))
	}
}

func (h *Handler) deliver(f appachilles.Fight, out appachilles.Outcome) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range []int64{f.Winner, f.Loser} {
		pay := out.Pays[id]
		p := parcel{pay: pay, tired: !f.BySpike, wins: -1}
		switch {
		case f.Drawn:
			p.text = "Hết lượt mà không phân thắng bại."
		case id == f.Winner:
			p.text = "Chiến thắng!"
			if out.Fighter != nil {
				p.wins = out.Fighter.Total
			}
		default:
			p.text = "Bạn đã thua."
		}
		if pay.Points > 0 {
			p.text += fmt.Sprintf(" Nhận %d Điểm Đấu Trường", pay.Points)
			if pay.Medals > 0 {
				p.text += fmt.Sprintf(" và %d Huy chương Achilles", pay.Medals)
			}
			p.text += "."
		}
		h.parcels[id] = append(h.parcels[id], p)
	}
}

func (h *Handler) AfterBattle(ctx context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	now, tired := h.Arena.Now(), false
	h.mu.Lock()
	parcels := h.parcels[charID]
	delete(h.parcels, charID)
	for _, p := range parcels {
		tired = tired || p.tired
	}
	if len(parcels) > 0 {
		h.guarded[charID] = now.Add(domain.Guard)
	}
	if tired {
		h.tired[charID] = now.Add(domain.Fatigue)
	}
	h.mu.Unlock()
	if len(parcels) == 0 {
		return
	}
	for _, p := range parcels {
		h.open(conn, charID, p)
	}
	if !inside(conn) {
		return
	}
	h.revive(ctx, charID, conn)
	h.showBuff(ctx, conn, charID, domain.GuardBuff, domain.Guard)
	if tired {
		h.showBuff(ctx, conn, charID, domain.FatigueBuff, domain.Fatigue)
	}
}

func (h *Handler) open(conn *rtmp.Connection, charID int64, p parcel) {
	note(conn, p.text)
	if p.pay.Points > 0 {
		_ = conn.SendCallback("onAddMoney", float64(charID), "btPnt", float64(p.pay.Points), float64(p.pay.Char.ArenaPoints))
	}
	if p.pay.Medals > 0 {
		_ = conn.SendCallback("onAddMoney", float64(charID), "cbM", float64(p.pay.Medals), float64(p.pay.Char.AchillesMedal))
	}
	if p.wins >= 0 && inside(conn) {
		_ = conn.SendCallback("DFUpdate", h.boardState(h.Arena.Contest(), h.Arena.Now(), p.wins))
	}
}

func (h *Handler) showBuff(ctx context.Context, conn *rtmp.Connection, charID int64, buffID int, lasts time.Duration) {
	buff, err := h.Buffs.AddOrRefresh(ctx, charID, appbuff.AddRequest{BuffID: buffID, BuffType: domainbuff.TypeTimed, Source: "achilles", Duration: lasts})
	if err != nil {
		h.Logger.Error("achilles buff not shown", zap.Int64("char_id", charID), zap.Int("buff_id", buffID), zap.Error(err))
		return
	}
	rtmputils.SendLongBuff(conn, h.Buffs, buff)
}
