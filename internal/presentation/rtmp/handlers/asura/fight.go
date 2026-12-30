// Fights on the field. A player attacks a soldier, a tower or a city with the PK button, or is attacked by coming close; players of the two
// camps attack each other. A tower near the fight shoots the opponent of its camp at every turn. After a fight nobody attacks for 15 seconds.
package asura

import (
	"context"
	"errors"
	"fmt"
	"time"

	appasura "mcgame-server/internal/application/asura"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/asura"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) guard(charID int64, now time.Time) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.parcels[charID]) > 0 || h.guarded[charID].After(now)
}

func (h *Handler) ready(ctx context.Context, charID int64, conn *rtmp.Connection) (*domainchar.Character, appasura.Seat, bool) {
	seat, seated := h.War.Seat(charID)
	if !seated || conn == nil || !onField(conn) || h.arenaOf(conn.GetChannelID()) != seat.Arena || h.fighting(charID, conn) {
		return nil, seat, false
	}
	char, err := h.Chars.GetByID(ctx, charID)
	return char, seat, err == nil && char != nil && char.CurrentHP > 0
}

func (h *Handler) strike(ctx context.Context, charID int64, conn *rtmp.Connection, id int) string {
	char, seat, ok := h.ready(ctx, charID, conn)
	if !ok {
		return "Bạn chưa thể giao chiến."
	}
	bout, err := h.War.Challenge(charID, char.Level, id, char.PosX, char.PosY)
	if err != nil {
		return reason(err)
	}
	battle, err := h.Battles.StartStageBattle(ctx, []int64{charID}, domain.MapID, conn.GetChannelID(), bout.Enemies, conn.IsPlayerInFront(), bout.Boss)
	if err != nil || battle == nil {
		h.War.Release(charID)
		h.Logger.Error("asura battle not started", zap.Int64("char_id", charID), zap.Int("unit", id), zap.Error(err))
		return noteFailed
	}
	if bout.Kind == domain.Soldier {
		h.support(battle, seat, char)
	}
	return ""
}

func (h *Handler) support(battle *combatdomain.Battle, seat appasura.Seat, char *domainchar.Character) {
	switch h.War.SupportAt(seat.Arena, char.PosX, char.PosY) {
	case 0:
	case seat.Side:
		battle.SetSupport(combatdomain.SupportFire{For: combatdomain.SidePlayer, Pct: domain.SupportPct})
	default:
		battle.SetSupport(combatdomain.SupportFire{For: combatdomain.SideEnemy, Pct: domain.SupportPct})
	}
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	out, err := h.War.BattleEnded(ctx, ev)
	news := "Bạn đã rút khỏi trận đánh."
	switch {
	case errors.Is(err, appasura.ErrLate):
		news = "Trận này không được tính điểm."
	case err != nil:
		h.Logger.Error("asura score not counted", zap.Error(err))
		news = noteFailed
	case out.Points > 0:
		news = fmt.Sprintf("Đã hạ %s! Bạn được %d điểm.", h.unitName(out.NPC), out.Points)
	case out.Felled:
		news = "Đã phá hủy " + h.unitName(out.NPC) + "!"
	case out.Kind != domain.Soldier:
		news = h.unitName(out.NPC) + " đã bị tổn hại."
	}
	h.leaveParcel(news, ev.PlayerIDs...)
}

func (h *Handler) unitName(npcID int) string {
	if npc := h.Data.GetNPC(npcID); npc != nil && npc.Name != "" {
		return npc.Name
	}
	return "mục tiêu"
}

func (h *Handler) leaveParcel(news string, ids ...int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range ids {
		h.parcels[id] = append(h.parcels[id], news)
	}
}

func (h *Handler) Attack(ctx *rtmp.RPCContext, charID, targetID int64) bool {
	h.gate.Lock()
	defer h.gate.Unlock()
	refusal := h.duel(ctx, charID, targetID)
	if refusal != "" {
		note(ctx.Connection, refusal)
	}
	return refusal == ""
}

func (h *Handler) duel(ctx *rtmp.RPCContext, charID, targetID int64) string {
	contest, now, target := h.War.Contest(), h.War.Now(), h.conn(targetID)
	if !contest.Fighting(now) {
		return activitytime.Text(activitytime.Asura, "Chưa đến giờ giao chiến, trận Tu La bắt đầu lúc 16:00.")
	}
	me, mine, ok := h.ready(ctx.Context, charID, ctx.Connection)
	if !ok {
		return "Bạn chưa thể giao chiến."
	}
	foe, theirs, ok := h.ready(ctx.Context, targetID, target)
	if winner, _, _ := h.War.State(mine.Arena); winner != 0 {
		return "Trận chiến đã kết thúc."
	}
	switch {
	case !ok || theirs.Arena != mine.Arena:
		return "Đối thủ chưa thể giao chiến."
	case theirs.Side == mine.Side:
		return "Không thể tấn công người cùng phe."
	case h.guard(targetID, now):
		return "Đối thủ đang được bảo hộ, hãy chờ một lát."
	case !domain.Near(me.PosX, me.PosY, foe.PosX, foe.PosY):
		return "Đối thủ quá xa, hãy đến gần hơn."
	}
	battle, err := h.Duels.StartTeamBattle(ctx.Context, []int64{charID}, []int64{targetID}, domain.MapID, ctx.Connection.GetChannelID())
	if err != nil || battle == nil {
		h.Logger.Error("asura duel not started", zap.Int64("char_id", charID), zap.Int64("target_id", targetID), zap.Error(err))
		return noteFailed
	}
	h.support(battle, mine, foe)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.duels[battle.ID] = contest
	return ""
}

func (h *Handler) OnPVPEnd(ctx context.Context, battle *combatdomain.Battle, winner combatdomain.Side) {
	h.mu.Lock()
	contest, ours := h.duels[battle.ID]
	delete(h.duels, battle.ID)
	h.mu.Unlock()
	if !ours {
		return
	}
	if battle.HasPlayerFled() {
		winner = combatdomain.SideEnemy
	}
	timeUp, drawn := !battle.HasPlayerFled() && battle.CurrentRound >= battle.Rules().RoundLimit(), false
	var won, lost int64
	for _, p := range battle.Participants {
		switch {
		case p == nil || p.EntityType != combatdomain.ParticipantTypeCharacter:
		case p.Side == winner:
			won = p.EntityID
		default:
			lost, drawn = p.EntityID, timeUp && p.IsAlive
		}
	}
	if drawn {
		h.leaveParcel("Hết lượt mà không phân thắng bại.", won, lost)
		return
	}
	news := "Đã hạ một người chơi phe địch, phe bạn được 1 điểm!"
	if err := h.War.DuelWon(ctx, contest, won); err != nil {
		news = "Trận này không được tính điểm."
		if !errors.Is(err, appasura.ErrLate) {
			h.Logger.Error("asura duel not counted", zap.Int64("char_id", won), zap.Error(err))
		}
	}
	h.leaveParcel(news, won)
	h.leaveParcel("Bạn đã thua, phe địch được 1 điểm.", lost)
}

func (h *Handler) AfterBattle(ctx context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	h.mu.Lock()
	news, ok := h.parcels[charID]
	delete(h.parcels, charID)
	if ok {
		h.guarded[charID] = h.War.Now().Add(domain.Protected)
	}
	h.mu.Unlock()
	for _, text := range news {
		note(conn, text)
	}
	if ok && onField(conn) {
		h.revive(ctx, charID, conn)
	}
}
