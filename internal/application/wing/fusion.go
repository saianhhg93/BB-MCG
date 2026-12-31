// Wing fusion and senior fusion. The whole operation runs under a per-character lock: the inputs are
// validated first, the sub wings are deleted for both outcomes, and any storage error puts every
// deleted sub wing and the main wing back, so a fusion never loses items without an outcome. The senior rates
// are the table the clients show (WING_ADVANCED_JOIN_RATE: colour, then number of sub wings).
package wing

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	wingJoinSubCount       = 4
	wingJoinMismatchCost   = 5
	wingJoinMinSuccessRate = 5
)

var seniorFusionRates = map[int]map[int]int{
	2: {4: 50, 5: 53, 6: 58, 7: 65, 8: 74, 9: 85, 10: 100},
	3: {4: 30, 5: 33, 6: 36, 7: 40, 8: 44, 9: 49, 10: 54, 11: 60, 12: 66, 13: 73, 14: 81, 15: 90, 16: 100},
}

var (
	ErrWingFusionMain = errors.New("Cánh chính không thể dung hợp.")
	ErrWingFusionSubs = errors.New("Cần đủ cánh phụ cùng màu trong túi để dung hợp.")
)

type RemovedWing struct {
	ID  int64
	SID int
}

type FusionOutcome struct {
	Response map[string]interface{}
	Main     *domainitem.Item
	Removed  []RemovedWing
	Restored []*domainitem.Item
}

func (s *Service) lockCharacter(charID int64) func() {
	value, _ := s.charLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) WingJoin(ctx context.Context, charID, mainID int64, subIDs []int64) (*FusionOutcome, error) {
	defer s.lockCharacter(charID)()
	mainWing, tpl, err := s.resolveWingItem(ctx, charID, mainID)
	if err != nil || mainWing.ColorCode < 0 || mainWing.ColorCode >= domainitem.WingMaxColor {
		return failedFusion(nil), ErrWingFusionMain
	}
	subs, mismatched, err := s.validateSubWings(ctx, charID, mainWing, subIDs, false)
	if errors.Is(err, pkgerrors.ErrItemGuarded) {
		return failedFusion(mainWing), err
	}
	if err != nil || len(subs) != wingJoinSubCount {
		return failedFusion(mainWing), ErrWingFusionSubs
	}
	rates := wingJoinRates
	if s.rateProvider != nil {
		configured := s.rateProvider.WingJoinRates()
		rates = configured[:]
	}
	rate := max(rates[mainWing.ColorCode]-wingJoinMismatchCost*mismatched, wingJoinMinSuccessRate)
	return s.fuse(ctx, mainWing, tpl, subs, rate)
}

func (s *Service) WingSeniorJoin(ctx context.Context, charID, mainID int64, subIDs []int64) (*FusionOutcome, error) {
	defer s.lockCharacter(charID)()
	mainWing, tpl, err := s.resolveWingItem(ctx, charID, mainID)
	if err != nil || (mainWing.ColorCode != 2 && mainWing.ColorCode != 3) {
		return failedFusion(nil), ErrWingFusionMain
	}
	subs, _, err := s.validateSubWings(ctx, charID, mainWing, subIDs, true)
	if errors.Is(err, pkgerrors.ErrItemGuarded) {
		return failedFusion(mainWing), err
	}
	if err != nil {
		return failedFusion(mainWing), ErrWingFusionSubs
	}
	rate, ok := seniorFusionRate(mainWing.ColorCode, len(subs))
	if !ok {
		return failedFusion(mainWing), ErrWingFusionSubs
	}
	return s.fuse(ctx, mainWing, tpl, subs, rate)
}

func seniorFusionRate(color, subs int) (int, bool) {
	rate, ok := seniorFusionRates[color][subs]
	return rate, ok
}

func (s *Service) validateSubWings(ctx context.Context, charID int64, mainWing *domainitem.Item, subIDs []int64, requireSameTID bool) ([]*domainitem.Item, int, error) {
	seen := map[int64]bool{mainWing.ID: true}
	subs := make([]*domainitem.Item, 0, len(subIDs))
	mismatched := 0
	for _, id := range subIDs {
		if id <= 0 || seen[id] {
			return nil, 0, pkgerrors.ErrInvalidInput
		}
		seen[id] = true
		sub, _, err := s.resolveWingItem(ctx, charID, id)
		if err != nil {
			return nil, 0, err
		}
		if sub.Guarded() {
			return nil, 0, pkgerrors.ErrItemGuarded
		}
		if sub.SlotType != domainitem.SlotTypeBag || sub.ColorCode != mainWing.ColorCode {
			return nil, 0, pkgerrors.ErrInvalidInput
		}
		if sub.TemplateID != mainWing.TemplateID {
			if requireSameTID {
				return nil, 0, pkgerrors.ErrInvalidInput
			}
			mismatched++
		}
		subs = append(subs, sub)
	}
	return subs, mismatched, nil
}

func (s *Service) fuse(ctx context.Context, mainWing *domainitem.Item, tpl *models.EquiptTemplateTemplate, subs []*domainitem.Item, rate int) (*FusionOutcome, error) {
	outcome := failedFusion(mainWing)
	snapshots := make([]*domainitem.Item, 0, len(subs))
	for _, sub := range subs {
		snapshot := cloneWing(sub)
		if err := s.itemRepo.Delete(ctx, sub.ID); err != nil {
			return s.rollbackFusion(ctx, outcome, snapshots, fmt.Errorf("delete sub wing %d: %w", sub.ID, err))
		}
		snapshots = append(snapshots, snapshot)
		outcome.Removed = append(outcome.Removed, RemovedWing{ID: snapshot.ID, SID: snapshot.CalculateSID()})
	}
	if s.rollPercent() >= rate {
		return outcome, nil
	}

	promoted := cloneWing(mainWing)
	for _, sub := range snapshots {
		promoted.IsBound = promoted.IsBound || sub.IsBound
	}
	promoteWing(promoted, tpl)
	if err := s.itemRepo.Update(ctx, promoted); err != nil {
		return s.rollbackFusion(ctx, outcome, snapshots, fmt.Errorf("promote wing %d: %w", mainWing.ID, err))
	}
	outcome.Main = promoted
	outcome.Response = map[string]interface{}{
		"f":   true,
		"i":   promoted.ID,
		"e":   promoted.ID,
		"sid": promoted.CalculateSID(),
		"n":   s.buildWingDTO(promoted),
	}
	return outcome, nil
}

func (s *Service) rollbackFusion(ctx context.Context, outcome *FusionOutcome, snapshots []*domainitem.Item, cause error) (*FusionOutcome, error) {
	for _, snapshot := range snapshots {
		if err := s.itemRepo.Create(ctx, snapshot); err != nil {
			cause = errors.Join(cause, fmt.Errorf("restore sub wing %d: %w", snapshot.ID, err))
			continue
		}
		outcome.Restored = append(outcome.Restored, snapshot)
	}
	return outcome, cause
}

func failedFusion(mainWing *domainitem.Item) *FusionOutcome {
	return &FusionOutcome{Response: map[string]interface{}{"f": false}, Main: mainWing}
}

func promoteWing(wing *domainitem.Item, tpl *models.EquiptTemplateTemplate) {
	wing.ColorCode = domainitem.ClampWingColor(wing.ColorCode + 1)
	advance := wingAdvanceMultiplier(wingPropInt(parseWingFlag(wing.Properties["flag"]), "level"))
	for key, value := range domainitem.RollWingStats(appitem.WingBaseStatsFromTemplate(tpl), wing.ColorCode, advance, rand.Intn) {
		wing.Properties[key] = value
	}
	wing.Properties["color"] = fmt.Sprintf("%d", wing.ColorCode)
	if wing.IsBound {
		wing.Properties["binded"] = "1"
	}
	domainitem.StripWingQualityKeys(wing.Properties)
}

func cloneWing(wing *domainitem.Item) *domainitem.Item {
	clone := *wing
	clone.Properties = make(map[string]interface{}, len(wing.Properties)+12)
	for key, value := range wing.Properties {
		clone.Properties[key] = value
	}
	return &clone
}
