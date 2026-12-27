// Open-sourced by BaoLT
// "Sửa chữa": one Thâm Lam Tinh restores the full durability of one artifact.
package magicweapon

import (
	"context"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
)

const refuseNoRepair = appitem.Refusal("Thần khí không cần sửa chữa!")

func (s *Service) Repair(ctx context.Context, charID, itemID, stoneID int64) (*Outcome, error) {
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		gear, _, err := s.artifact(ctx, bench, itemID)
		if err != nil {
			return nil, err
		}
		if !gear.NeedsRepair() {
			return nil, refuseNoRepair
		}
		if err := bench.TakeStone(ctx, stoneID, domainmw.StoneRepair, 1, string(refuseWrongItem)); err != nil {
			return nil, err
		}
		full := *gear.MaxDurability
		gear.Durability = &full
		domainmw.SetPropString(gear, "endureLeft", strconv.Itoa(full))
		return gear, bench.Save(ctx, gear)
	})
	if err == nil {
		out.StoneLeft = out.Ledger.Left(stoneID)
		if out.Worn {
			s.syncSkills(ctx, charID, out)
		}
	}
	return out, err
}

func (s *Service) RepairAll(ctx context.Context, charID int64, itemIDs, stoneIDs []int64) ([]*Outcome, int) {
	done := make([]*Outcome, 0, len(itemIDs))
	missing := 0
	for _, itemID := range itemIDs {
		repaired := false
		for len(stoneIDs) > 0 {
			out, err := s.Repair(ctx, charID, itemID, stoneIDs[0])
			if err == nil {
				done = append(done, out)
				repaired = true
				if out.StoneLeft <= 0 {
					stoneIDs = stoneIDs[1:]
				}
				break
			}
			if appitem.RefusalText(err, "") != string(refuseWrongItem) {
				repaired = true
				break
			}
			if _, _, viewErr := s.view(ctx, charID, itemID); viewErr != nil {
				repaired = true
				break
			}
			stoneIDs = stoneIDs[1:]
		}
		if !repaired {
			if gear, _, viewErr := s.view(ctx, charID, itemID); viewErr == nil && gear.NeedsRepair() {
				missing++
			}
		}
	}
	return done, missing
}
