// Desert Treasure (Kho Báu Đại Mạc) M35 stat scaling, encounter metadata, and Pharaoh victory rewards.
package dungeonrun

import (
	"context"
	"math/rand"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata/predef"

	"go.uber.org/zap"
)

const (
	DesertTreasureM35MainBossHPPct  = 4
	DesertTreasureM35MainBossAtkPct = 8
	DesertTreasureM35MainBossDefPct = 10

	DesertTreasureM35MinionHPPct  = 12
	DesertTreasureM35MinionAtkPct = 15
	DesertTreasureM35MinionDefPct = 20

	DesertTreasureM35PharaohGuardHPPct  = 1
	DesertTreasureM35PharaohGuardAtkPct = 4
	DesertTreasureM35PharaohGuardDefPct = 8

	DesertTreasureM35TreasureHPPct  = 2
	DesertTreasureM35TreasureAtkPct = 4
	DesertTreasureM35TreasureDefPct = 5

	DesertTreasurePharaohNPCID    = 689
	DesertTreasureGuaranteedItem  = 4673
	DesertTreasureRareBoxItem     = 5122
	DesertTreasureRareBoxDropRate = 0.5
	DesertTreasureRewardLevelCap  = 160
	DesertTreasureRewardRounds    = 10
)

type DesertTreasureBossMeta struct {
	NPCID      int
	MapID      int
	QuestID    int
	CreatureID int
}

var DesertTreasureBosses = map[int]DesertTreasureBossMeta{
	684: {NPCID: 684, MapID: 500, QuestID: 1457, CreatureID: 324},
	685: {NPCID: 685, MapID: 500, QuestID: 1457, CreatureID: 323},
	686: {NPCID: 686, MapID: 501, QuestID: 1459, CreatureID: 326},
	687: {NPCID: 687, MapID: 502, QuestID: 1461, CreatureID: 325},
	688: {NPCID: 688, MapID: 502, QuestID: 5418, CreatureID: 327},
	689: {NPCID: 689, MapID: 504, QuestID: 1463, CreatureID: 321},
}

var DesertTreasureTreasureMaps = map[int]int{
	898: 501,
	899: 501,
	900: 501,
	901: 502,
	902: 502,
	903: 502,
	904: 502,
	905: 502,
	906: 503,
	907: 503,
	908: 504,
}

func DesertTreasureEncounterMap(npcID int) (int, bool) {
	if b, ok := DesertTreasureBosses[npcID]; ok {
		return b.MapID, true
	}
	if m, ok := DesertTreasureTreasureMaps[npcID]; ok {
		return m, true
	}
	return 0, false
}

func IsDesertTreasureTreasureNPC(npcID int) bool {
	_, ok := DesertTreasureTreasureMaps[npcID]
	return ok
}

func scaleM35Stat(val, pct int) int {
	if val <= 0 {
		return 0
	}
	out := val * pct / 100
	if out < 1 {
		return 1
	}
	return out
}

func ApplyDesertTreasureM35(npcID int, templates []appcombat.NPCTemplateData) []appcombat.NPCTemplateData {
	if _, ok := DesertTreasureEncounterMap(npcID); !ok || len(templates) == 0 {
		return templates
	}
	out := make([]appcombat.NPCTemplateData, len(templates))
	for i, tpl := range templates {
		hpPct, atkPct, defPct := 100, 100, 100
		if IsDesertTreasureTreasureNPC(npcID) {
			hpPct = DesertTreasureM35TreasureHPPct
			atkPct = DesertTreasureM35TreasureAtkPct
			defPct = DesertTreasureM35TreasureDefPct
		} else if meta, isBoss := DesertTreasureBosses[npcID]; isBoss {
			if tpl.ID == meta.CreatureID {
				hpPct = DesertTreasureM35MainBossHPPct
				atkPct = DesertTreasureM35MainBossAtkPct
				defPct = DesertTreasureM35MainBossDefPct
			} else if npcID == DesertTreasurePharaohNPCID {
				hpPct = DesertTreasureM35PharaohGuardHPPct
				atkPct = DesertTreasureM35PharaohGuardAtkPct
				defPct = DesertTreasureM35PharaohGuardDefPct
			} else if tpl.ID >= 316 && tpl.ID <= 320 {
				hpPct = DesertTreasureM35MinionHPPct
				atkPct = DesertTreasureM35MinionAtkPct
				defPct = DesertTreasureM35MinionDefPct
			}
		}
		if hpPct != 100 {
			tpl.Life = scaleM35Stat(tpl.Life, hpPct)
			tpl.Attack = scaleM35Stat(tpl.Attack, atkPct)
			tpl.MagicAttack = scaleM35Stat(tpl.MagicAttack, atkPct)
			tpl.Defense = scaleM35Stat(tpl.Defense, defPct)
			tpl.MagicDefense = scaleM35Stat(tpl.MagicDefense, defPct)
		}
		out[i] = tpl
	}
	return out
}

func CalcDesertTreasurePharaohReward(level int, roll float64) PendingReward {
	if level < 1 {
		level = 1
	}
	if level > DesertTreasureRewardLevelCap {
		level = DesertTreasureRewardLevelCap
	}
	var exp, moneyBind int64
	for r := 0; r < DesertTreasureRewardRounds; r++ {
		exp += predef.CalcClassQuestExp(level, r)
		moneyBind += predef.CalcClassQuestMoney(level, r)
	}
	items := []RewardItem{
		{TemplateID: DesertTreasureGuaranteedItem, Qty: 1, IsBound: true},
	}
	if roll < DesertTreasureRareBoxDropRate {
		items = append(items, RewardItem{TemplateID: DesertTreasureRareBoxItem, Qty: 1, IsBound: false})
	}
	return PendingReward{
		Exp:       exp,
		MoneyBind: moneyBind,
		Items:     items,
	}
}

func (s *Service) OnStageBattleEnd(
	ctx context.Context,
	ev appcombat.StageBattleResult,
	levelLookup func(context.Context, int64) int,
	rollFn func() float64,
) {
	if s == nil || !ev.Won || ev.StageKey != StageKeyDesertTreasure || ev.InstanceRunID <= 0 {
		return
	}
	if rollFn == nil {
		rollFn = rand.Float64
	}
	if _, err := s.MutateProgress(ctx, ev.InstanceRunID, func(p *Progress) bool {
		if IsDesertTreasureTreasureNPC(ev.BossNID) {
			if p.KilledTreasures == nil {
				p.KilledTreasures = make(map[int]bool)
			}
			if p.KilledTreasures[ev.BossNID] {
				return false
			}
			p.KilledTreasures[ev.BossNID] = true
			return true
		}
		if _, isBoss := DesertTreasureBosses[ev.BossNID]; isBoss {
			if p.KilledBosses == nil {
				p.KilledBosses = make(map[int]bool)
			}
			if p.KilledBosses[ev.BossNID] {
				return false
			}
			p.KilledBosses[ev.BossNID] = true
			return true
		}
		return false
	}); err != nil {
		s.log().Error("desert treasure battle progress update failed",
			zap.Int64("run_id", ev.InstanceRunID),
			zap.Int("npc_id", ev.BossNID),
			zap.String("stage_key", ev.StageKey),
			zap.Error(err))
	}

	if ev.BossNID == DesertTreasurePharaohNPCID {
		for _, charID := range ev.PlayerIDs {
			if charID <= 0 {
				continue
			}
			lv := 60
			if levelLookup != nil {
				if got := levelLookup(ctx, charID); got > 0 {
					lv = got
				}
			}
			reward := CalcDesertTreasurePharaohReward(lv, rollFn())
			if _, err := s.SetPendingReward(ctx, ev.InstanceRunID, charID, reward); err != nil {
				s.log().Error("desert treasure pending reward persist failed",
					zap.Int64("run_id", ev.InstanceRunID),
					zap.Int("npc_id", ev.BossNID),
					zap.Int64("char_id", charID),
					zap.Error(err))
			}
		}
	}
}
