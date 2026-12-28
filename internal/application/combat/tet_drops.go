// FIX_86 Part B.2: outdoor random-encounter drops for Tet letters (1161-1164) and candy (1288).
package combat

import (
	"context"
	"math/rand"
	"sort"

	appfestival "mcgame-server/internal/application/festival"
	domcombat "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

type tetDropKey struct {
	charID     int64
	templateID int
}

type tetLetterRoll struct {
	templateID int
	rate       int
}

func (s *Service) SetTetDropConfig(cfg appfestival.TetConfig) {
	cp := cfg
	s.tetDropConfig = &cp
}

func (s *Service) SetTetDropRandFunc(fn func(int) int) {
	s.tetDropRandFn = fn
}

func (s *Service) effectiveTetDropConfig() appfestival.TetConfig {
	if s != nil && s.tetDropConfig != nil {
		return *s.tetDropConfig
	}
	return appfestival.DefaultTetConfig()
}

func (s *Service) tetDropRandIntn(n int) int {
	if n <= 1 {
		return 0
	}
	if s != nil && s.tetDropRandFn != nil {
		return s.tetDropRandFn(n)
	}
	return rand.Intn(n)
}

func (s *Service) ApplyTetFestivalDrops(ctx context.Context, battle *domcombat.Battle, result *domcombat.BattleResult) {
	if battle == nil || result == nil || !battle.IsWildEncounter || result.WinnerSide != domcombat.SidePlayer || s.itemService == nil {
		return
	}
	cfg := s.effectiveTetDropConfig()
	if !cfg.IsDropAndLuckyMoneyOpen(s.now()) {
		return
	}

	letterEligible := make([]int64, 0)
	candyEligible := make([]int64, 0)
	for _, p := range battle.Participants {
		if p == nil || p.Side != domcombat.SidePlayer || p.EntityType != domcombat.ParticipantTypeCharacter || !p.IsAlive || p.EntityID <= 0 {
			continue
		}
		level := p.Level
		if s.charRepo != nil {
			if c, err := s.charRepo.FindByID(ctx, p.EntityID); err == nil && c != nil && c.Level > 0 {
				level = c.Level
			}
		}
		if level >= appfestival.TetLetterMinLevel {
			letterEligible = append(letterEligible, p.EntityID)
		}
		if level >= appfestival.TetCandyMinLevel {
			candyEligible = append(candyEligible, p.EntityID)
		}
	}
	if len(letterEligible) == 0 && len(candyEligible) == 0 {
		return
	}

	letterRolls := []tetLetterRoll{
		{templateID: appfestival.TetItemMoi, rate: cfg.LetterCommonRate},
		{templateID: appfestival.TetItemNam, rate: cfg.LetterCommonRate},
		{templateID: appfestival.TetItemVui, rate: cfg.LetterCommonRate},
		{templateID: appfestival.TetItemVe, rate: cfg.LetterRareRate},
	}

	counts := make(map[tetDropKey]int)
	for _, enemy := range battle.GetParticipantsBySide(domcombat.SideEnemy) {
		if enemy == nil || enemy.IsAlive {
			continue
		}
		if len(letterEligible) > 0 {
			for _, lr := range letterRolls {
				if lr.rate > 0 && s.tetDropRandIntn(appfestival.TetDropRateDenom) < lr.rate {
					recipient := letterEligible[s.tetDropRandIntn(len(letterEligible))]
					counts[tetDropKey{charID: recipient, templateID: lr.templateID}]++
				}
			}
		}
		if len(candyEligible) > 0 && cfg.IsCandyCreature(int(enemy.EntityID)) && cfg.CandyRate > 0 {
			if s.tetDropRandIntn(appfestival.TetDropRateDenom) < cfg.CandyRate {
				recipient := candyEligible[s.tetDropRandIntn(len(candyEligible))]
				counts[tetDropKey{charID: recipient, templateID: appfestival.TetItemCandy}]++
			}
		}
	}
	if len(counts) == 0 {
		return
	}

	keys := make([]tetDropKey, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].charID != keys[j].charID {
			return keys[i].charID < keys[j].charID
		}
		return keys[i].templateID < keys[j].templateID
	})

	for _, k := range keys {
		qty := counts[k]
		if qty <= 0 {
			continue
		}
		added, err := s.itemService.AddItemToSlot(ctx, k.charID, k.templateID, domainitem.ItemTypeQuest, qty, true, domainitem.SlotTypeQuestBag)
		if err != nil {
			s.logger.Warn("Failed to persist Tet festival drop",
				zap.String("battle_id", battle.ID),
				zap.Int64("character_id", k.charID),
				zap.Int("template_id", k.templateID),
				zap.Int("quantity", qty),
				zap.Error(err))
			continue
		}
		var itemData map[string]any
		if added != nil {
			itemData = added.ToDTO()
		}
		drop := domcombat.ItemDrop{
			CharacterID: k.charID,
			TemplateID:  k.templateID,
			Type:        29,
			Bound:       true,
			StackCount:  qty,
			ItemData:    itemData,
		}
		result.ItemRewards = append(result.ItemRewards, drop)
		reward := result.EnsureCharacterReward(k.charID)
		reward.ItemRewards = append(reward.ItemRewards, drop)
	}
}
