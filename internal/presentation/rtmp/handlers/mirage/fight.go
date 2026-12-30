// Fights on the floors and what they paid. The leader clicks a monster and the members on the floor join; the pay is shown once the battle
// screen has closed. Lured monsters pay experience and silver but no keys or charms.
package mirage

import (
	"context"
	"errors"
	"fmt"

	appcombat "mcgame-server/internal/application/combat"
	appmirage "mcgame-server/internal/application/mirage"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type parcel struct {
	news []string
	pays []*appmirage.Payout
}

func (h *Handler) attack(ctx *rtmp.RPCContext, charID int64, spawnID int) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	ids, floor, refusal := h.climbers(ctx, charID)
	if refusal != "" {
		return refusal
	}
	if floor == 0 || floor != appmirage.FloorOf(spawnID) {
		return "Quái vật này không còn ở đây."
	}
	boss, err := h.Maze.Challenge(spawnID, ids)
	if err != nil {
		return reason(err)
	}
	if err := h.engage(ctx.Context, ids, floor, ctx.Connection.IsPlayerInFront(), boss); err != nil {
		h.Maze.Release(spawnID)
		return reason(err)
	}
	return ""
}

func (h *Handler) engage(ctx context.Context, ids []int64, floor int, inFront bool, boss *combatdomain.BossContext) error {
	level := domain.MinLevel
	for _, id := range ids {
		if char, err := h.Chars.GetByID(ctx, id); err == nil && char != nil {
			level = max(level, char.Level)
		}
	}
	enemies, err := h.Maze.Enemies(floor, level)
	if err == nil {
		_, err = h.Battles.StartStageBattle(ctx, ids, domain.MapOf(floor), h.line().ID, enemies, inFront, boss)
	}
	if err != nil {
		h.Logger.Error("mirage battle not started", zap.Int64s("roster", ids), zap.Int("floor", floor), zap.Error(err))
	}
	return err
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	lured, err := h.Maze.BattleEnded(ctx, ev)
	news := ""
	switch {
	case errors.Is(err, appmirage.ErrLate):
		news = "Ảo Cảnh đã đóng cửa trước khi trận đấu kết thúc, trận này không có thưởng."
	case !ev.Won:
		news = "Khiêu chiến thất bại, hãy hồi phục rồi thử lại."
	}
	leader := h.leaderOf(ctx, ev.PlayerIDs)
	for _, id := range ev.PlayerIDs {
		if news != "" {
			h.deliver(ctx, id, parcel{news: []string{news}})
			continue
		}
		pay, err := h.Maze.PayWin(ctx, id, ev.BossNID, id == leader && !lured)
		if err != nil {
			h.Logger.Error("mirage win not paid", zap.Int64("char_id", id), zap.Error(err))
			h.deliver(ctx, id, parcel{news: []string{noteFailed}})
			continue
		}
		h.deliver(ctx, id, parcel{pays: []*appmirage.Payout{pay}})
	}
	h.refreshFloor(ev.StageFloor)
}

func (h *Handler) leaderOf(ctx context.Context, ids []int64) int64 {
	if len(ids) == 0 {
		return 0
	}
	if group, err := h.Groups.GetGroupByMember(ctx, ids[0]); err == nil && group != nil {
		for _, id := range ids {
			if id == group.LeaderID {
				return id
			}
		}
	}
	return ids[0]
}

func (h *Handler) deliver(ctx context.Context, charID int64, p parcel) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	if !conn.IsInBattle() {
		h.hand(ctx, charID, conn, p)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	old := h.parcels[charID]
	h.parcels[charID] = parcel{news: append(old.news, p.news...), pays: append(old.pays, p.pays...)}
}

func (h *Handler) AfterBattle(ctx context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	h.mu.Lock()
	p := h.parcels[charID]
	delete(h.parcels, charID)
	h.mu.Unlock()
	h.hand(ctx, charID, conn, p)
}

func (h *Handler) hand(ctx context.Context, charID int64, conn *rtmp.Connection, p parcel) {
	for _, text := range p.news {
		note(conn, text)
	}
	for _, pay := range p.pays {
		h.show(ctx, charID, conn, pay)
	}
}

func (h *Handler) show(ctx context.Context, charID int64, conn *rtmp.Connection, pay *appmirage.Payout) {
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		char = pay.Char
	}
	if pay.Ledger != nil {
		rtmputils.SendLedger(conn, pay.Ledger, h.Items.BuildClientItemDTO)
	}
	_ = conn.SendCallback("onAddMoney", float64(charID), "moneyBind", float64(pay.Silver), float64(char.MoneyBind))
	h.Items.ApplyCharacterElementState(ctx, char)
	h.Items.ApplyCharacterMakerSetState(ctx, char)
	bonuses := h.Items.AggregateEquipmentStats(ctx, charID)
	rtmputils.SendExpAndLevelUpCallbacksWithEquipment(conn, char, pay.Exp, pay.LeveledUp, &bonuses)
	if pay.LeveledUp && h.Levels != nil {
		h.Levels.EmitLevelUp(ctx, charID, pay.OldLevel, pay.Char.Level)
	}
	text := fmt.Sprintf("Nhận %d kinh nghiệm, %d bạc khóa", pay.Exp, pay.Silver)
	for _, it := range pay.Items {
		text += fmt.Sprintf(", %d %s", it.Count, h.itemName(it.ID))
		if it.Lost {
			text += " (túi đầy nên bị mất)"
		}
	}
	note(conn, text+".")
}
