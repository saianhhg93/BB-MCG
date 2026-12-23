// Open-sourced by BaoLT

// Pet Stone inlay operations: petStoneSet, removePetStone, getPetStoneByEid,
// changePetStoneEnergy.
//
// Inlay state is stored per pet-equipment-instance under feature_key
// 'pet_stone_inlay'. petStoneSet moves a stone out of the bag into the named slot of
// a pet equipment the character owns; removePetStone moves it back. Slot 1 only takes
// energy (Tụ Linh) stones, a refined skill stays with its stone in both directions,
// and one equipment holds each propType once. getPetStoneByEid answers -1 only for an
// item that is not pet equipment: both clients drop the equipment slot on -1.
//
// The equData field of the petStoneSet / removePetStone responses is a minimal
// stub ({}). Full TBL_EQUIPT_INSTANCE integration (writing inlay state onto the
// equipment-instance record the client mirrors via updateData) is deferred — the
// client's PetStonePanel re-reads inlay state through getPetStoneByEid, so the
// panel stays consistent without the equData blob.
//
// changePetStoneEnergy refines a skill onto one energy (Tụ Linh) stone for energyStone:
// 500 for a passive stone skill (type 1, skills 60901-60938), 1000 for a pet attribute
// skill (type 2, a base skill whose ex_stone_sid names its "Bảo Thạch*" version, which
// is how both clients tell the two apart). A stacked stone is split into its own slot
// first. The data has no weights, so the draw is uniform.
package petstone

import (
	"context"
	"strconv"

	"go.uber.org/zap"
)

const (
	skillTypePassive = 1
	skillTypeSpecial = 2
)

type SetResult struct {
	BagData []interface{}
	SlotID  int
	NewID   int
	SkillID int
	EquData map[string]interface{}
}

func (s *Service) Set(ctx context.Context, charID, equGiid int64, slotIndex, stoneBagSlot int) (*SetResult, error) {
	defer s.lockCharacter(charID)()
	if slotIndex < MinInlaySlot || slotIndex > MaxInlaySlot {
		return nil, ErrInvalidInlaySlot
	}
	if !s.isOwnedPetEquipment(ctx, charID, equGiid) {
		return nil, ErrNotPetEquipment
	}
	bag, err := s.loadBag(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry, ok := bag.Slots[stoneBagSlot]
	if !ok || entry == nil || entry.Giid <= 0 {
		return nil, ErrStoneNotFound
	}
	stone := s.stone(entry.Giid)
	if stone == nil {
		return nil, ErrStoneNotFound
	}
	if slotIndex == EnergySlot && stone.energyFlag != 1 {
		return nil, ErrEnergySlotOnly
	}
	inlay, err := s.loadInlay(ctx, charID)
	if err != nil {
		return nil, err
	}
	slots := inlay.slots(equGiid)
	if slots[slotIndex].Giid > 0 {
		return nil, ErrInlaySlotTaken
	}
	for _, placed := range slots {
		if other := s.stone(placed.Giid); other != nil && other.propType == stone.propType {
			return nil, ErrDuplicateProp
		}
	}

	set := InlayStone{Giid: entry.Giid, SkillID: entry.SkillID}
	if !bag.removeFromSlot(stoneBagSlot, 1) {
		return nil, ErrInsufficientQty
	}
	slots[slotIndex] = set

	if err := s.saveBag(ctx, charID, bag); err != nil {
		return nil, err
	}
	if err := s.saveInlay(ctx, charID, inlay); err != nil {
		return nil, err
	}
	return &SetResult{
		BagData: bag.toArray(),
		SlotID:  slotIndex,
		NewID:   set.Giid,
		SkillID: set.SkillID,
		EquData: map[string]interface{}{},
	}, nil
}

func (s *Service) Remove(ctx context.Context, charID, equGiid int64, slotIndex int) (*SetResult, error) {
	defer s.lockCharacter(charID)()
	if slotIndex < MinInlaySlot || slotIndex > MaxInlaySlot {
		return nil, ErrInvalidInlaySlot
	}
	inlay, err := s.loadInlay(ctx, charID)
	if err != nil {
		return nil, err
	}
	slots := inlay.slots(equGiid)
	placed := slots[slotIndex]
	if placed.Giid <= 0 {
		return nil, ErrInlaySlotEmpty
	}
	bag, err := s.loadBag(ctx, charID)
	if err != nil {
		return nil, err
	}

	bag.addStone(placed.Giid, 1, placed.SkillID)
	delete(slots, slotIndex)
	if len(slots) == 0 {
		delete(inlay.Equip, equGiid)
	}

	if err := s.saveInlay(ctx, charID, inlay); err != nil {
		return nil, err
	}
	if err := s.saveBag(ctx, charID, bag); err != nil {
		return nil, err
	}
	return &SetResult{
		BagData: bag.toArray(),
		SlotID:  slotIndex,
		EquData: map[string]interface{}{},
	}, nil
}

func (s *Service) GetByEid(ctx context.Context, charID, equGiid int64) (interface{}, error) {
	inlay, err := s.loadInlay(ctx, charID)
	if err != nil {
		return nil, err
	}
	slots := inlay.Equip[equGiid]
	if len(slots) == 0 && !s.isOwnedPetEquipment(ctx, charID, equGiid) {
		return -1, nil
	}
	out := map[string]interface{}{}
	for slot, placed := range slots {
		if placed.Giid > 0 {
			out[strconv.Itoa(slot)] = []interface{}{placed.Giid, 0, placed.SkillID}
		}
	}
	return out, nil
}

type EnergyResult struct {
	Sid     int
	SkillID int
	BagData []interface{}
	NewSid  int
}

func (s *Service) ChangeEnergy(ctx context.Context, charID int64, energyBagSlot, skillType int) (*EnergyResult, error) {
	defer s.lockCharacter(charID)()
	if skillType != skillTypePassive && skillType != skillTypeSpecial {
		return nil, ErrInvalidSkillType
	}
	bag, err := s.loadBag(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry, ok := bag.Slots[energyBagSlot]
	if !ok || entry == nil || entry.Giid <= 0 {
		return nil, ErrStoneNotFound
	}
	stone := s.stone(entry.Giid)
	if stone == nil || stone.energyFlag != 1 {
		return nil, ErrNotEnergyStone
	}

	skillID, err := s.drawEnergySkill(skillType)
	if err != nil {
		return nil, err
	}

	cost := energyCostPassive
	if skillType == skillTypeSpecial {
		cost = energyCostSpecial
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char.EnergyStone < cost {
		return nil, ErrInsufficientEnergyStone
	}
	if err := char.DeductCurrency(currencyEnergyStone, cost); err != nil {
		return nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}

	slot := energyBagSlot
	if entry.StackNum > 1 {
		entry.StackNum--
		slot = bag.freeSlot()
		bag.Slots[slot] = &BagEntry{Giid: entry.Giid, StackNum: 1, SkillID: skillID}
	} else {
		entry.SkillID = skillID
	}
	if err := s.saveBag(ctx, charID, bag); err != nil {
		s.logger.Error("petstone: energyStone deducted but bag save failed",
			zap.Int64("char_id", charID), zap.Int("cost", cost), zap.Int("skill_id", skillID), zap.Error(err))
		return nil, err
	}
	return &EnergyResult{
		Sid:     energyBagSlot,
		SkillID: skillID,
		BagData: bag.toArray(),
		NewSid:  slot,
	}, nil
}

func (s *Service) drawEnergySkill(skillType int) (int, error) {
	if s.gameData == nil {
		return 0, ErrNoSkillPool
	}
	passive, special := s.gameData.PetStoneSkillPools()
	pool := passive
	if skillType == skillTypeSpecial {
		pool = special
	}
	skillID := s.pick(pool)
	if skillID <= 0 {
		return 0, ErrNoSkillPool
	}
	return skillID, nil
}
