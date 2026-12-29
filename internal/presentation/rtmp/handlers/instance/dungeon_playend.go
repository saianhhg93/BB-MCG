// Dungeon battle play end: pending rewards, debts such as gems and chest money, guard notices, and the queued NPC list.
package instance

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	owedItemBagFull  = "Túi đồ đã đầy, không nhận được bảo thạch. Hãy dọn túi và đánh lại."
	owedNamedBagFull = "Túi đồ đã đầy, [%s] được giữ lại. Hãy dọn túi rồi bấm vào phong ấn để nhận."
	owedItemDefault  = "Bạn nhận được một viên bảo thạch nguyên tố."
)

func (h *Handler) onDungeonBattlePlayEnd(ctx *rtmp.RPCContext, charID int64, spec dungeonrun.DungeonSpec, boss *combatdomain.BossContext) {
	if h.dungeonRewards != nil && h.charRepo != nil {
		if ch, err := h.charRepo.FindByID(ctx.Context, charID); err == nil && ch != nil {
			if bagFull, notice := h.dungeonRewards.FlushPendingForChar(ctx.Context, ctx.Connection, ch, true); bagFull && notice != "" {
				_ = ctx.Connection.SendCallback("onSystemMidMsg", notice)
			}
		}
		if notice := h.dungeonRewards.runs.BattleNotice(boss.InstanceRunID, boss.BossNID); notice != "" {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", notice)
		}
	}
}

func (s *DungeonRewardService) settleOwed(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character, sendCallbacks bool) string {
	run, ok := s.runs.ActiveRunForChar(char.ID)
	if !ok {
		return ""
	}
	spec, ok := dungeonrun.SpecByKey(run.Dungeon)
	if !ok {
		return ""
	}
	notice := ""
	for _, npcID := range slices.Sorted(maps.Keys(run.Progress.Owed)) {
		if !run.Progress.Owes(npcID, char.ID) {
			continue
		}
		taken, err := s.runs.TakeOwed(ctx, run.ID, npcID, char.ID)
		if err != nil || !taken {
			if err != nil {
				s.logger.Error("dungeon owed reward not taken", zap.Int64("char_id", char.ID), zap.Int("npc_id", npcID), zap.Error(err))
			}
			continue
		}
		if !sendCallbacks {
			conn = nil
		}
		rule := spec.Battles[npcID]
		if rule.Share != nil {
			err = s.giveWinShare(ctx, conn, char, *rule.Share)
		} else if rule.GrantItemID > 0 {
			err = s.giveOwedItem(ctx, conn, char.ID, rule)
		} else {
			err = s.GiveChestMoney(ctx, conn, char)
		}
		if err == nil {
			continue
		}
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			notice = owedItemBagFull
			if rule.GrantName != "" {
				notice = fmt.Sprintf(owedNamedBagFull, rule.GrantName)
			}
		} else {
			s.logger.Error("dungeon owed reward failed", zap.Int64("char_id", char.ID), zap.Int("npc_id", npcID), zap.Error(err))
		}
		if rErr := s.runs.RestoreOwed(ctx, run.ID, npcID, char.ID); rErr != nil {
			s.logger.Error("dungeon owed reward not restored", zap.Int64("char_id", char.ID), zap.Int("npc_id", npcID), zap.Error(rErr))
		}
	}
	return notice
}

func (s *DungeonRewardService) giveOwedItem(ctx context.Context, conn *rtmp.Connection, charID int64, rule dungeonrun.BattleRule) error {
	grant := appitem.BagGrant{TemplateID: rule.GrantItemID, ItemType: domainitem.ItemTypeConsumable, Count: 1}
	unlock := s.itemSvc.LockCharacter(charID)
	ledger := s.itemSvc.OpenLedger(charID)
	err := ledger.Room(ctx, grant)
	if err == nil {
		if _, err = ledger.Give(ctx, grant); err != nil {
			_ = ledger.Undo(ctx)
		}
	}
	changes := ledger.Drain()
	unlock()
	if err != nil {
		return err
	}
	if conn != nil {
		rtmputils.SendLedgerBagUpdates(ctx, conn, s.itemSvc, charID, changes)
		msg := owedItemDefault
		if rule.GrantName != "" {
			msg = fmt.Sprintf("Bạn nhận được [%s].", rule.GrantName)
		}
		_ = conn.SendCallback("onSystemMidMsg", msg)
	}
	return nil
}

func (s *DungeonRewardService) GiveChestMoney(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character) error {
	unlock := s.itemSvc.LockCharacter(char.ID)
	fresh, err := s.charSvc.GetByID(ctx, char.ID)
	if err != nil || fresh == nil {
		unlock()
		return errors.Join(errors.New("character not loaded"), err)
	}
	fresh = fresh.Clone()
	amount := dungeonrun.ChestMoney(fresh.Level)
	fresh.MoneyBind += amount
	err = s.charSvc.Update(ctx, fresh)
	unlock()
	if err != nil {
		return err
	}
	*char = *fresh
	if conn != nil {
		_ = conn.SendCallback("onAddMoney", float64(char.ID), "moneyBind", float64(amount), fresh.MoneyBind)
		_ = conn.SendCallback("onSystemMidMsg", fmt.Sprintf("Trong rương có %d bạc khoá.", amount))
	}
	return nil
}

func (d *DungeonLifecycle) SetNPCListPusher(p NPCListPusher) {
	d.npcPusher = p
}

func (d *DungeonLifecycle) NotifyVisibility(run *dungeonrun.Run, mapID int, revealed map[int]struct{}) {
	if d == nil || run == nil || d.npcPusher == nil {
		return
	}
	for _, charID := range run.ActiveMemberIDs() {
		conn := d.lookupConn(charID)
		if conn == nil {
			continue
		}
		if curMap, _ := conn.GetSceneInfo(); curMap != mapID {
			continue
		}
		if conn.IsInBattle() {
			d.queueNPCList(charID, mapID, revealed)
			continue
		}
		d.npcPusher.PushNPCList(context.Background(), conn, charID, mapID, revealed)
	}
}

func (d *DungeonLifecycle) queueNPCList(charID int64, mapID int, revealed map[int]struct{}) {
	d.npcMu.Lock()
	defer d.npcMu.Unlock()
	pending, ok := d.npcQueue[charID]
	if !ok || pending.mapID != mapID {
		pending = npcListUpdate{mapID: mapID, revealed: map[int]struct{}{}}
	}
	for id := range revealed {
		pending.revealed[id] = struct{}{}
	}
	d.npcQueue[charID] = pending
}

func (d *DungeonLifecycle) takeNPCList(charID int64) (npcListUpdate, bool) {
	d.npcMu.Lock()
	defer d.npcMu.Unlock()
	pending, ok := d.npcQueue[charID]
	delete(d.npcQueue, charID)
	return pending, ok
}

func (d *DungeonLifecycle) FlushNPCList(ctx context.Context, charID int64) {
	if d == nil {
		return
	}
	d.flushSpawns(charID)
	if d.npcPusher == nil {
		return
	}
	pending, ok := d.takeNPCList(charID)
	if !ok {
		return
	}
	conn := d.lookupConn(charID)
	if conn == nil {
		return
	}
	if curMap, _ := conn.GetSceneInfo(); curMap != pending.mapID {
		return
	}
	if run, inRun := d.runs.ActiveRunForChar(charID); !inRun || !slices.Contains(run.ActiveMemberIDs(), charID) {
		return
	}
	d.npcPusher.PushNPCList(ctx, conn, charID, pending.mapID, pending.revealed)
}
