// Open-sourced by BaoLT
// "Tái thiết kỹ năng": one Thâm Hồng Tinh replaces a grown skill of a main artifact with a random level 1 skill the piece
// does not have yet. The template's own skill and empty positions cannot be reset.
package magicweapon

import (
	"context"
	"slices"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
)

const SkillUseEnvMW = 5

func (s *Service) Skills(ctx context.Context, charID, itemID int64) (map[string]int, error) {
	gear, tpl, err := s.view(ctx, charID, itemID)
	if err != nil {
		return nil, err
	}
	if !domainmw.IsMainTemplate(tpl) {
		return map[string]int{}, nil
	}
	return domainmw.TSlotMap(gear), nil
}

func (s *Service) ResetSkill(ctx context.Context, charID, itemID, stoneID int64, position int) (int, *Outcome, error) {
	oldSkill, newSkill := 0, 0
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		gear, tpl, err := s.mainArtifact(ctx, bench, itemID)
		if err != nil {
			return nil, err
		}
		if oldSkill = domainmw.TSlotValue(gear, position); oldSkill <= 0 {
			return nil, appitem.Refusal("Chọn kỹ năng thiết lập lại")
		}
		pool := s.newSkills(collectMWSkillIDs(gear, tpl))
		if len(pool) == 0 {
			return nil, refuseWrongItem
		}
		if err := bench.TakeStone(ctx, stoneID, domainmw.StoneSkill, 1, string(refuseWrongItem)); err != nil {
			return nil, err
		}
		newSkill = pool[s.pick(len(pool))]
		domainmw.SetTSlot(gear, position, newSkill)
		return gear, bench.Save(ctx, gear)
	})
	if err != nil {
		return 0, out, err
	}
	out.StoneLeft = out.Ledger.Left(stoneID)
	if domainmw.IsMainEquipped(out.Gear) && s.skillGranter != nil {
		_ = s.skillGranter.RevokeSkillByID(ctx, charID, oldSkill)
		_ = s.skillGranter.GrantSkillByID(ctx, charID, newSkill)
		out.SkillsChanged = true
	}
	return newSkill, out, nil
}

func (s *Service) newSkills(known []int) []int {
	pool := make([]int, 0, 64)
	for _, id := range s.gameData.GetSkillIDsByUseEnv(SkillUseEnvMW) {
		if tpl := s.gameData.GetSkill(id); tpl != nil && int(tpl.Level) == 1 && !slices.Contains(known, id) {
			pool = append(pool, id)
		}
	}
	slices.Sort(pool)
	return pool
}
