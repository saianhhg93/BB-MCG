// Fights of the hunt. A team is one player or the members of a group who share its leader's side and bracket. Guardians are attacked by a
// click; opponents are matched by the server, the closest in number and level first. After every fight the players are tired for 50 seconds.
package treasurehunt

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	appbuff "mcgame-server/internal/application/buff"
	appcombat "mcgame-server/internal/application/combat"
	apphunt "mcgame-server/internal/application/treasurehunt"
	domainbuff "mcgame-server/internal/domain/buff"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domain "mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const headWeight = 20

type duel struct {
	hunt    domain.Hunt
	bracket int
}

type team struct {
	ids   []int64
	level int
	top   int
}

func (h *Handler) fit(ctx context.Context, d day, charID int64) (level int, ok bool) {
	conn, e := h.conn(charID), d.entries[charID]
	line, _ := h.line(e.Bracket)
	if !d.allowed(charID) || conn == nil || !onField(conn) || conn.GetChannelID() != line.ID || h.fighting(charID, conn) {
		return 0, false
	}
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil || char.CurrentHP <= 0 {
		return 0, false
	}
	return char.Level, true
}

func (h *Handler) teamOf(ctx context.Context, d day, charID int64) (t team, leads bool) {
	level, ok := h.fit(ctx, d, charID)
	if !ok {
		return t, false
	}
	t = team{ids: []int64{charID}, level: level, top: level}
	group, err := h.Groups.GetGroupByMember(ctx, charID)
	if err != nil {
		h.Logger.Error("treasure hunt group not read", zap.Int64("char_id", charID), zap.Error(err))
	}
	if group == nil || slices.ContainsFunc(group.Members, func(m domaingroup.Member) bool { return m.CharID == charID && m.AFK }) {
		return t, true
	}
	mine, sum := d.entries[charID], level
	for _, m := range group.Members {
		other := d.entries[m.CharID]
		if m.CharID == charID || m.AFK || other.Side != mine.Side || other.Bracket != mine.Bracket {
			continue
		}
		if lv, ready := h.fit(ctx, d, m.CharID); ready && len(t.ids) < domain.MaxFighters {
			if m.CharID == group.LeaderID {
				return t, false
			}
			t.ids, sum, t.top = append(t.ids, m.CharID), sum+lv, max(t.top, lv)
		}
	}
	if charID != group.LeaderID {
		return team{ids: []int64{charID}, level: level, top: level}, true
	}
	t.level = sum / len(t.ids)
	return t, true
}

func (h *Handler) hunt(ctx *rtmp.RPCContext, charID int64, spawnID int) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	if !onField(ctx.Connection) {
		return apphunt.NoteGone
	}
	d, err := h.today(ctx.Context)
	if err != nil {
		return noteFailed
	}
	bracket, side := apphunt.BeastSide(spawnID)
	switch e := d.entries[charID]; {
	case !d.allowed(charID):
		return "Bạn không tham gia Đoạt Bảo Kỳ Binh."
	case e.Bracket != bracket:
		return "Thủ Hộ Thú này thuộc nhóm cấp khác."
	case e.Side == side:
		return "Không thể tấn công Thủ Hộ Thú của đội mình."
	}
	t, leads := h.teamOf(ctx.Context, d, charID)
	switch {
	case len(t.ids) == 0:
		return "Bạn chưa thể giao chiến, hãy hồi phục trước."
	case !leads:
		return "Chỉ nhóm trưởng mới có thể khiêu chiến."
	}
	enemies, err := h.Hunt.Enemy(t.top)
	if err != nil {
		h.Logger.Error("treasure hunt guardian not built", zap.Error(err))
		return noteFailed
	}
	boss, err := h.Hunt.Challenge(spawnID, t.ids)
	if err != nil {
		return reason(err)
	}
	if battle, err := h.Battles.StartStageBattle(ctx.Context, t.ids, domain.MapID, ctx.Connection.GetChannelID(), enemies, ctx.Connection.IsPlayerInFront(), boss); err != nil || battle == nil {
		h.Hunt.Release(spawnID)
		h.Logger.Error("treasure hunt guardian battle not started", zap.Int64s("roster", t.ids), zap.Error(err))
		return noteFailed
	}
	return ""
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	news := "Khiêu chiến Thủ Hộ Thú thất bại."
	if st, err := h.Hunt.BeastBattleEnded(ctx, ev); ev.Won {
		switch {
		case errors.Is(err, apphunt.ErrLate):
			news = "Đã hết giờ săn Thủ Hộ Thú, trận này không được tính điểm."
		case err != nil:
			h.Logger.Error("treasure hunt guardian not counted", zap.Error(err))
			news = noteFailed
		default:
			news = "Đã hạ Thủ Hộ Thú! " + tally(st) + "."
		}
	}
	h.tire(ev.PlayerIDs, func(int64) string { return news })
}

func (h *Handler) resting(charID int64, d day) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, unread := h.parcels[charID]
	return unread || h.tired[charID].After(d.now)
}

func (h *Handler) pair(ctx context.Context, d day) {
	teams := map[int]*[2][]team{}
	for charID, e := range d.entries {
		if h.resting(charID, d) || d.standings[e.Bracket].State != apphunt.BracketOpen {
			continue
		}
		if t, leads := h.teamOf(ctx, d, charID); leads {
			if teams[e.Bracket] == nil {
				teams[e.Bracket] = &[2][]team{}
			}
			teams[e.Bracket][e.Side] = append(teams[e.Bracket][e.Side], t)
		}
	}
	for bracket, sides := range teams {
		slices.SortFunc(sides[domain.Red], func(a, b team) int { return cmp.Compare(len(b.ids)*headWeight+b.level, len(a.ids)*headWeight+a.level) })
		foes := sides[domain.Blue]
		for _, t := range sides[domain.Red] {
			if len(foes) == 0 {
				break
			}
			at := closest(t, foes)
			h.start(ctx, d, bracket, t, foes[at])
			foes = slices.Delete(foes, at, at+1)
		}
	}
}

func closest(t team, foes []team) int {
	gap := func(f team) int { return abs(len(f.ids)-len(t.ids))*headWeight + abs(f.level-t.level) }
	best := 0
	for i := range foes {
		if gap(foes[i]) < gap(foes[best]) {
			best = i
		}
	}
	return best
}

func abs(n int) int { return max(n, -n) }

func (h *Handler) start(ctx context.Context, d day, bracket int, red, blue team) {
	line, _ := h.line(bracket)
	battle, err := h.Duels.StartTeamBattle(ctx, red.ids, blue.ids, domain.MapID, line.ID)
	if err != nil || battle == nil {
		h.Logger.Error("treasure hunt duel not started", zap.Int64s("red", red.ids), zap.Int64s("blue", blue.ids), zap.Error(err))
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.duels[battle.ID] = duel{hunt: d.hunt, bracket: bracket}
}

func beaten(battle *combatdomain.Battle, winner combatdomain.Side) int {
	timeUp, lost := battle.CurrentRound >= battle.Rules().RoundLimit(), 0
	for _, p := range battle.Participants {
		if p == nil || p.EntityType != combatdomain.ParticipantTypeCharacter || p.Side == winner {
			continue
		}
		if timeUp && p.IsAlive {
			return 0
		}
		lost++
	}
	return lost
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
	side, lost, points, news := domain.Red, beaten(battle, winner), 0, ""
	if winner == combatdomain.SideEnemy {
		side = domain.Blue
	}
	if lost > 0 && du.hunt.Matching(h.Hunt.Now()) {
		st, open, err := h.Hunt.Score(ctx, du.hunt, du.bracket, side, lost*domain.DefeatPoints)
		if err != nil {
			h.Logger.Error("treasure hunt duel not counted", zap.String("battle_id", battle.ID), zap.Error(err))
		} else if open {
			points, news = lost*domain.DefeatPoints, " "+tally(st)+"."
		}
	}
	var ids []int64
	sides := map[int64]combatdomain.Side{}
	for _, p := range battle.Participants {
		if p != nil && p.EntityType == combatdomain.ParticipantTypeCharacter {
			ids, sides[p.EntityID] = append(ids, p.EntityID), p.Side
		}
	}
	h.tire(ids, func(id int64) string {
		switch {
		case points == 0:
			return "Trận đấu này không được tính điểm."
		case sides[id] == winner:
			return fmt.Sprintf("Chiến thắng! Đội của bạn được %d điểm.%s", points, news)
		}
		return fmt.Sprintf("Bạn đã thua, đội đối phương được %d điểm.%s", points, news)
	})
}

func (h *Handler) tire(ids []int64, news func(id int64) string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range ids {
		h.parcels[id] = append(h.parcels[id], news(id))
	}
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
		h.tired[charID] = h.Hunt.Now().Add(domain.Fatigue)
	}
	h.mu.Unlock()
	if !ok {
		return
	}
	for _, text := range news {
		note(conn, text)
	}
	if !onField(conn) {
		return
	}
	h.revive(ctx, charID, conn)
	buff, err := h.Buffs.AddOrRefresh(ctx, charID, appbuff.AddRequest{BuffID: domain.FatigueBuff, BuffType: domainbuff.TypeTimed, Source: "treasure_hunt", Duration: domain.Fatigue})
	if err != nil {
		h.Logger.Error("treasure hunt fatigue not shown", zap.Int64("char_id", charID), zap.Error(err))
		return
	}
	rtmputils.SendLongBuff(conn, h.Buffs, buff)
}
