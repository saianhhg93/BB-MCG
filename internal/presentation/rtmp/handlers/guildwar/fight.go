// Attacks on the field. The leader of a group brings everyone of the same guild who stands there; the attacked side answers the same way.
// A fight costs both leaders points when it starts, a fall costs the fallen when it ends. The fallen are healed, taken to their base and
// left alone for a minute once the battle screen closes.
package guildwar

import (
	"context"
	"fmt"
	"slices"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
	"mcgame-server/internal/domain/activitytime"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type parcel struct {
	news   []string
	fallen bool
	side   int
}

type muster struct {
	fighters map[int64]appguildwar.Fighter
	match    appguildwar.Match
	now      time.Time
}

func (h *Handler) Attack(ctx *rtmp.RPCContext, charID, targetID int64) bool {
	h.gate.Lock()
	defer h.gate.Unlock()
	if refusal := h.attack(ctx.Context, charID, targetID); refusal != "" {
		_ = ctx.Connection.SendCallback("onMidNote", refusal)
		return false
	}
	return true
}

func (h *Handler) attack(ctx context.Context, charID, targetID int64) string {
	war, now := h.War.War(), h.War.Now()
	if !war.Fighting(now) {
		return activitytime.Text(activitytime.GuildWar, "Chỉ có thể giao chiến từ 20:00 đến 20:50.")
	}
	matches, err := h.War.Matches(ctx, war)
	if err != nil {
		h.Logger.Error("guild war matches not read", zap.Error(err))
		return noteFailed
	}
	fighters, err := h.War.Fighters(ctx, war)
	if err != nil {
		h.Logger.Error("guild war fighters not read", zap.Error(err))
		return noteFailed
	}
	me, foe := fighters[charID], fighters[targetID]
	mu := muster{fighters: fighters, match: bySlot(matches)[me.Slot], now: now}
	if me.State != appguildwar.StateIn || mu.match.State != appguildwar.MatchOpen {
		return "Bạn không còn tư cách tham chiến."
	}
	if foe.State != appguildwar.StateIn || foe.Slot != me.Slot || foe.GuildID == me.GuildID {
		return "Chỉ có thể tấn công thành viên của bang đối địch."
	}
	if h.guardedUntil(targetID).After(now) {
		return "Đối phương vừa gục ngã và đang được bảo vệ."
	}
	if !h.fit(ctx, charID, mu) {
		return "Bạn chưa thể giao chiến, hãy hồi phục trước."
	}
	if !h.fit(ctx, targetID, mu) {
		return "Đối phương đang bận hoặc chưa thể giao chiến."
	}
	ours, led := h.team(ctx, charID, mu, false)
	if !led {
		return "Chỉ nhóm trưởng mới có thể tấn công."
	}
	theirs, _ := h.team(ctx, targetID, mu, true)
	if refusal := h.compare(ctx, charID, targetID, theirs[0]); refusal != "" {
		return refusal
	}
	return h.start(ctx, ours, theirs, mu.match, me.GuildID)
}

func (h *Handler) compare(ctx context.Context, charID, targetID, theirLeader int64) string {
	me, err := h.Chars.GetByID(ctx, charID)
	if err != nil || me == nil {
		return noteFailed
	}
	target, err := h.Chars.GetByID(ctx, targetID)
	if err != nil || target == nil {
		return noteFailed
	}
	if dx, dy := me.PosX-target.PosX, me.PosY-target.PosY; dx*dx+dy*dy > appguildwar.AttackRange*appguildwar.AttackRange {
		return "Mục tiêu quá xa, không thể tấn công."
	}
	leader, err := h.Chars.GetByID(ctx, theirLeader)
	if err != nil || leader == nil {
		return noteFailed
	}
	if leader.Level-me.Level >= domain.LevelGap {
		return "Bạn thấp hơn đối phương từ 30 cấp, không thể khiêu chiến."
	}
	return ""
}

func (h *Handler) fit(ctx context.Context, charID int64, mu muster) bool {
	f, conn := mu.fighters[charID], h.conn(charID)
	if f.State != appguildwar.StateIn || f.Slot != mu.match.Slot || conn == nil || !onField(conn) || conn.GetChannelID() != mu.match.ChannelID || h.fighting(charID, conn) {
		return false
	}
	char, err := h.Chars.GetByID(ctx, charID)
	return err == nil && char != nil && char.CurrentHP > 0
}

func (h *Handler) team(ctx context.Context, charID int64, mu muster, defending bool) (ids []int64, led bool) {
	alone := []int64{charID}
	group, err := h.Groups.GetGroupByMember(ctx, charID)
	if err != nil {
		h.Logger.Error("guild war group not read", zap.Int64("char_id", charID), zap.Error(err))
	}
	if group == nil {
		return alone, true
	}
	var ready []int64
	for _, m := range group.Members {
		if m.AFK || mu.fighters[m.CharID].GuildID != mu.fighters[charID].GuildID || !h.fit(ctx, m.CharID, mu) {
			continue
		}
		if !defending || !h.guardedUntil(m.CharID).After(mu.now) {
			ready = append(ready, m.CharID)
		}
	}
	if !slices.Contains(ready, charID) || !slices.Contains(ready, group.LeaderID) {
		return alone, true
	}
	if group.LeaderID != charID && !defending {
		return nil, false
	}
	ids = []int64{group.LeaderID}
	if group.LeaderID != charID {
		ids = append(ids, charID)
	}
	for _, id := range ready {
		if !slices.Contains(ids, id) && len(ids) < domain.MaxFighters {
			ids = append(ids, id)
		}
	}
	return ids, true
}

func (h *Handler) start(ctx context.Context, ours, theirs []int64, m appguildwar.Match, ourGuild int64) string {
	battle, err := h.Fights.StartTeamBattle(ctx, ours, theirs, domain.MapID, m.ChannelID)
	if err != nil || battle == nil {
		h.Logger.Error("guild war battle not started", zap.Int64s("attackers", ours), zap.Int64s("defenders", theirs), zap.Error(err))
		return noteFailed
	}
	side := m.Side(ourGuild)
	sides := map[int64]int{}
	h.mu.Lock()
	for _, id := range ours {
		sides[id] = side
		delete(h.guarded, id)
	}
	for _, id := range theirs {
		sides[id] = 1 - side
	}
	h.fights[battle.ID] = sides
	h.mu.Unlock()
	paid, err := h.War.PayFight(ctx, ours[0], theirs[0])
	if err != nil {
		h.Logger.Error("guild war fight not charged", zap.String("battle_id", battle.ID), zap.Error(err))
	}
	for _, f := range paid {
		h.keep(f.CharacterID, parcel{news: []string{fmt.Sprintf("Nhóm trưởng tốn %d điểm hành động, còn %d điểm.", domain.FightCost, f.Points)}})
	}
	return ""
}

func (h *Handler) guardedUntil(charID int64) time.Time {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.guarded[charID]
}

func (h *Handler) keep(charID int64, p parcel) {
	h.mu.Lock()
	defer h.mu.Unlock()
	old := h.parcels[charID]
	p.news = append(old.news, p.news...)
	if old.fallen && !p.fallen {
		p.fallen, p.side = true, old.side
	}
	h.parcels[charID] = p
}

func fallenOf(battle *combatdomain.Battle, winner combatdomain.Side) map[int64]bool {
	timeUp := battle.CurrentRound >= battle.Rules().RoundLimit()
	out := map[int64]bool{}
	for _, p := range battle.Participants {
		if p == nil || p.EntityType != combatdomain.ParticipantTypeCharacter {
			continue
		}
		fled := battle.HasPlayerFled() && p.Side == combatdomain.SidePlayer
		if !p.IsAlive || fled || p.Side != winner && !timeUp {
			out[p.EntityID] = true
		}
	}
	return out
}

func (h *Handler) OnPVPEnd(ctx context.Context, battle *combatdomain.Battle, winner combatdomain.Side) {
	h.mu.Lock()
	sides, ours := h.fights[battle.ID]
	delete(h.fights, battle.ID)
	h.mu.Unlock()
	if !ours {
		return
	}
	var fallen []int64
	for id := range fallenOf(battle, winner) {
		fallen = append(fallen, id)
	}
	paid, err := h.War.PayDeaths(context.WithoutCancel(ctx), fallen)
	if err != nil {
		h.Logger.Error("guild war deaths not charged", zap.String("battle_id", battle.ID), zap.Error(err))
	}
	left := map[int64]int{}
	for _, f := range paid {
		left[f.CharacterID] = f.Points
	}
	for _, id := range fallen {
		news := "Bạn đã gục ngã và được đưa về căn cứ, được bảo vệ 60 giây."
		if points, charged := left[id]; charged {
			news = fmt.Sprintf("Bạn đã gục ngã, mất %d điểm hành động, còn %d điểm. Được bảo vệ 60 giây.", domain.DeathCost, points)
		}
		h.keep(id, parcel{news: []string{news}, fallen: true, side: sides[id]})
	}
}

func (h *Handler) AfterBattle(ctx context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	h.mu.Lock()
	p, ok := h.parcels[charID]
	delete(h.parcels, charID)
	if p.fallen {
		h.guarded[charID] = h.War.Now().Add(domain.Protection)
	}
	h.mu.Unlock()
	if !ok {
		return
	}
	if p.fallen && onField(conn) {
		if err := h.Healer.HealFree(ctx, conn, domain.HealerNPC); err != nil {
			h.Logger.Error("guild war fallen not healed", zap.Int64("char_id", charID), zap.Error(err))
		}
		h.toBase(charID, p.side)
	}
	for _, text := range p.news {
		note(conn, text)
	}
}
