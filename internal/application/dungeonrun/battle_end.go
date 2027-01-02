// Stage battle results for every declared dungeon: progress, per-member debts, stat scaling, and the final boss reward.
package dungeonrun

import (
	"context"
	"math/rand"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata/predef"

	"go.uber.org/zap"
)

func scaleStat(val, pct int) int {
	if val <= 0 {
		return 0
	}
	out := val * pct / 100
	if out < 1 {
		return 1
	}
	return out
}

func ApplyEncounterScale(npcID int, templates []appcombat.NPCTemplateData) []appcombat.NPCTemplateData {
	_, rule, ok := BattleByNPC(npcID)
	if !ok || len(templates) == 0 {
		return templates
	}
	out := make([]appcombat.NPCTemplateData, len(templates))
	for i, tpl := range templates {
		scale := rule.OtherMinions
		if tpl.ID == rule.CreatureID || rule.Treasure {
			scale = rule.Boss
		} else if m, found := rule.Minions[tpl.ID]; found {
			scale = m
		}
		if scale.HP > 0 {
			tpl.Life = scaleStat(tpl.Life, scale.HP)
			tpl.Attack = scaleStat(tpl.Attack, scale.Atk)
			tpl.MagicAttack = scaleStat(tpl.MagicAttack, scale.Atk)
			tpl.RawDefense, tpl.Defense = appcombat.ScaleRawDefenseForLevel(tpl.RawDefenseOrDefense(), tpl.Level, scale.Def)
			tpl.RawMagicDefense, tpl.MagicDefense = appcombat.ScaleRawDefenseForLevel(tpl.RawMagicDefenseOrDefense(), tpl.Level, scale.Def)
		}
		out[i] = tpl
	}
	return out
}

func clampRewardLevel(level int) int {
	return min(max(level, 1), FinalRewardLevelCap)
}

func ChestMoney(level int) int64 {
	return predef.CalcClassQuestMoney(clampRewardLevel(level), 0)
}

func CalcFinalReward(final *FinalReward, level int, rollFn func() float64) PendingReward {
	return calcFinalReward(final, level, FullPercent, rollFn)
}

func CalcFinalRewardForSpec(spec DungeonSpec, difficulty, level int, rollFn func() float64) PendingReward {
	if rollFn == nil {
		rollFn = rand.Float64
	}
	return calcFinalReward(spec.Final, level, spec.DifficultyAt(difficulty).RewardPct, rollFn)
}

func calcFinalReward(final *FinalReward, level, rewardPct int, rollFn func() float64) PendingReward {
	var reward PendingReward
	if final == nil {
		return reward
	}
	level = clampRewardLevel(level)
	for r := 0; r < final.Rounds; r++ {
		reward.Exp += predef.CalcClassQuestExp(level, r)
		reward.MoneyBind += predef.CalcClassQuestMoney(level, r)
	}
	reward.Exp = reward.Exp * int64(final.Percent) / 100 * int64(rewardPct) / 100
	reward.MoneyBind = reward.MoneyBind * int64(final.Percent) / 100 * int64(rewardPct) / 100
	for _, drop := range final.Drops {
		if chance := drop.chance(); chance < 1 && rollFn() >= chance {
			continue
		}
		reward.Items = append(reward.Items, RewardItem{TemplateID: drop.TemplateID, Qty: max(1, drop.Qty*rewardPct/100), IsBound: drop.IsBound})
	}
	return reward
}

func recordWin(rule BattleRule, p *Progress, playerIDs []int64, rollFn func() float64) bool {
	if rule.Treasure {
		return setFlag(&p.KilledTreasures, rule.NPCID)
	}
	changed := false
	firstWin := !p.KilledBosses[rule.NPCID]
	if rule.WinsNeeded() > 1 && firstWin {
		if p.Wins == nil {
			p.Wins = make(map[int]int)
		}
		p.Wins[rule.NPCID]++
		changed = true
	}
	if firstWin && (rule.WinsNeeded() == 1 || p.Wins[rule.NPCID] >= rule.WinsNeeded()) {
		changed = setFlag(&p.KilledBosses, rule.NPCID) || changed
	}
	for _, charID := range playerIDs {
		if charID <= 0 || rule.Share == nil && p.Claimed(rule.NPCID, charID) {
			continue
		}
		owed := rule.GrantItemID > 0 || rule.Share != nil && firstWin || (firstWin && rule.MoneyChance > 0 && rollFn() < rule.MoneyChance)
		if owed && setMemberFlag(&p.Owed, rule.NPCID, charID) {
			changed = true
		}
	}
	return changed
}

func (s *Service) OnStageBattleEnd(
	ctx context.Context,
	ev appcombat.StageBattleResult,
	levelLookup func(context.Context, int64) int,
	rollFn func() float64,
) {
	if s == nil || !ev.Won || ev.InstanceRunID <= 0 {
		return
	}
	spec, ok := SpecByStageKey(ev.StageKey)
	if !ok {
		return
	}
	rule, ok := spec.Battles[ev.BossNID]
	if !ok {
		return
	}
	if rollFn == nil {
		rollFn = rand.Float64
	}
	run, err := s.MutateProgress(ctx, ev.InstanceRunID, func(p *Progress) bool {
		return s.recordBattleWin(spec, rule, ev.InstanceRunID, ev.SpawnSlot, p, ev.PlayerIDs, rollFn)
	})
	if err != nil {
		s.log().Error("dungeon battle progress update failed",
			zap.Int64("run_id", ev.InstanceRunID),
			zap.Int("npc_id", ev.BossNID),
			zap.String("stage_key", ev.StageKey),
			zap.Error(err))
	}
	if spec.Final == nil || spec.Final.BossNPCID != ev.BossNID {
		return
	}
	if (err != nil && rule.WinsNeeded() > 1) || (err == nil && !run.Progress.KilledBosses[ev.BossNID]) {
		return
	}
	rewardPct := FullPercent
	if run == nil {
		run, _ = s.GetRun(ev.InstanceRunID)
	}
	if run != nil {
		rewardPct = spec.DifficultyAt(run.Difficulty).RewardPct
	}
	for _, charID := range ev.PlayerIDs {
		if charID <= 0 {
			continue
		}
		lv := spec.MinLevel
		if levelLookup != nil {
			if got := levelLookup(ctx, charID); got > 0 {
				lv = got
			}
		}
		reward := calcFinalReward(spec.Final, lv, rewardPct, rollFn)
		if _, err := s.setFinalReward(ctx, spec, ev.InstanceRunID, charID, reward); err != nil {
			s.log().Error("dungeon pending reward persist failed",
				zap.String("dungeon", spec.Key),
				zap.Int64("run_id", ev.InstanceRunID),
				zap.Int("npc_id", ev.BossNID),
				zap.Int64("char_id", charID),
				zap.Error(err))
		}
	}
	s.recordDailyTask(ctx, spec, ev.PlayerIDs)
}
