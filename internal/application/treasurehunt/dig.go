// Digging. A dig is claimed first, then drawn from plan 5-2 by weight; the claim and the treasure go back when nothing could be handed over.
// A free bag slot and a free pet slot are asked for before the draw, so a full bag never gets a second roll.
package treasurehunt

import (
	"cmp"
	"context"
	"errors"
	"math"
	"slices"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

const (
	petKind       = 12
	equipmentKind = 19
	weightPerUnit = 10000
)

type Find struct {
	Name   string
	Count  int
	Rare   bool
	Pet    *domainpet.Pet
	Ledger *appitem.Ledger
}

func weight(p *models.PlanTemplate) int { return int(math.Round(p.R * weightPerUnit)) }

func (s *Service) known(p *models.PlanTemplate) bool {
	switch int(p.Ti) {
	case petKind:
		return s.Data.GetCreature(int(p.Ii)) != nil
	case equipmentKind:
		return s.Data.GetEquipment(int(p.Ii)) != nil
	}
	return s.Data.GetItem(int(p.Ii)) != nil
}

func (s *Service) plan() []*models.PlanTemplate {
	var rows []*models.PlanTemplate
	for _, p := range s.Data.PlansByType(planKind) {
		if p.St == treasurePlan && weight(p) > 0 && s.known(p) {
			rows = append(rows, p)
		}
	}
	slices.SortFunc(rows, func(a, b *models.PlanTemplate) int { return cmp.Compare(a.ID, b.ID) })
	return rows
}

func (s *Service) draw() *models.PlanTemplate {
	rows, total := s.plan(), 0
	for _, p := range rows {
		total += weight(p)
	}
	if total == 0 {
		return nil
	}
	at := s.Roll(total)
	for _, p := range rows {
		if at -= weight(p); at < 0 {
			return p
		}
	}
	return nil
}

func (s *Service) take(id, channelID int) bool {
	hunt, now := s.Hunt(), s.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.turn(hunt)
	slot := id - treasureIDBase - channelID*perChannel - hunt.Wave(now)*perWave
	if !hunt.Digging(now) || slot < 0 || slot >= treasuresEach || s.taken[id] {
		return false
	}
	s.taken[id] = true
	return true
}

func (s *Service) putBack(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.taken, id)
}

func (s *Service) Dig(ctx context.Context, charID int64, id, channelID int) (*Find, error) {
	defer s.Items.LockCharacter(charID)()
	if err := s.roomy(ctx, charID); err != nil {
		return nil, err
	}
	if !s.take(id, channelID) {
		return nil, appitem.Refusal("Kho báu này không còn nữa.")
	}
	key := s.Hunt().Key()
	ok, err := s.Store.Dig(ctx, key, charID, DigsEach)
	if err != nil {
		s.putBack(id)
		return nil, s.fail("dig not claimed", charID, err)
	}
	if !ok {
		s.putBack(id)
		return nil, appitem.Refusal("Chỉ người của đội thắng mới được đào kho báu, mỗi người 10 lần.")
	}
	find, err := s.hand(ctx, charID)
	if err != nil {
		s.putBack(id)
		if undoErr := s.Store.Undig(context.WithoutCancel(ctx), key, charID); undoErr != nil {
			s.Logger.Error("treasure hunt: dig not given back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		return nil, s.fail("treasure not handed over", charID, err)
	}
	return find, nil
}

func (s *Service) roomy(ctx context.Context, charID int64) error {
	for _, p := range s.plan() {
		if int(p.Ti) == equipmentKind {
			if s.Items.OpenLedger(charID).Room(ctx, grantOf(p)) != nil {
				return appitem.Refusal("Túi đồ đã đầy, hãy chừa một ô trống rồi đào kho báu.")
			}
			break
		}
	}
	free, err := s.Pets.HasPetCapacity(ctx, charID, 1)
	if err != nil {
		return s.fail("pet bag not read", charID, err)
	}
	if !free {
		return appitem.Refusal("Hãy chừa một ô trống trong túi pet rồi đào kho báu.")
	}
	return nil
}

func grantOf(p *models.PlanTemplate) appitem.BagGrant {
	kind := domainitem.ItemTypeConsumable
	if int(p.Ti) == equipmentKind {
		kind = domainitem.ItemTypeEquipment
	}
	return appitem.BagGrant{TemplateID: int(p.Ii), ItemType: kind, Count: max(1, int(p.N)), IsBound: p.B == 1, ColorCode: domainitem.EquipmentColorCodeFromQuality(int(p.Q))}
}

func (s *Service) hand(ctx context.Context, charID int64) (*Find, error) {
	p := s.draw()
	if p == nil {
		return nil, errors.New("plan " + treasurePlan + " is empty")
	}
	kind := int(p.Ti)
	find := &Find{Count: max(1, int(p.N)), Rare: kind == petKind || kind == equipmentKind || p.R <= rareRate && p.Q == 0}
	if kind == petKind {
		pets, err := s.Pets.ContractPetsWithQuality(ctx, charID, []int{int(p.Ii)}, int(p.Q))
		if err != nil || len(pets) == 0 {
			return nil, errors.Join(errors.New("pet not granted"), err)
		}
		find.Pet, find.Name = pets[0], pets[0].Name
		return find, nil
	}
	find.Ledger = s.Items.OpenLedger(charID)
	var err error
	if kind == equipmentKind {
		find.Name = s.Data.GetEquipment(int(p.Ii)).Name
		err = find.Ledger.GiveEquipment(ctx, grantOf(p), int(p.Q))
	} else {
		find.Name = s.Data.GetItem(int(p.Ii)).Name
		_, err = find.Ledger.Give(ctx, grantOf(p))
	}
	if err != nil {
		return nil, errors.Join(err, find.Ledger.Undo(context.WithoutCancel(ctx)))
	}
	return find, nil
}
