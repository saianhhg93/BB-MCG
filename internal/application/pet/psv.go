// PSV (Pet Special View) activation, visibility toggling, and PetGuardData normalization.
package pet

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	psvCardItemTID = appitem.PetSpecialViewCardID
	psvCardReqNum  = 5
	psvStateShown  = 1
	psvStateHidden = 2
	psvMaxUnlock   = 4
)

var psvResCodeByTid = map[int]int64{
	2277: 2060100100066,
	2278: 2060100100066,
	2279: 2060100100068,
	2280: 2060100100068,
	2281: 2060100100067,
	2282: 2060100100067,
	2290: 2060100100065,
	2291: 2060100100065,
	2292: 2060100100064,
	2293: 2060100100064,
	2331: 2060100100063,
	2332: 2060100100063,
}

type PSVResult struct {
	GuardPayload map[string]interface{}
	Pet          *domainpet.Pet
	Consumed     []appitem.MaterialDelta
	IsFollowing  bool
}

func normalizePSVIntoGuardState(state *petGuardState, source map[string]interface{}) {
	if state == nil {
		return
	}
	if state.PSVData == nil {
		state.PSVData = make(map[string]int)
	}
	if source == nil {
		return
	}
	forEachPetGuardEntry(source["PSVData"], func(key string, value interface{}) {
		if parsed, ok := parsePetGuardNumber(value); ok && (parsed == psvStateShown || parsed == psvStateHidden) {
			state.PSVData[key] = int(parsed)
		}
	})
	if rawUnlock, ok := parsePetGuardNumber(source["unlockNum"]); ok && rawUnlock > 0 {
		state.UnlockNum = int(rawUnlock)
	} else {
		state.UnlockNum = len(state.PSVData)
	}
	if state.UnlockNum > psvMaxUnlock {
		state.UnlockNum = psvMaxUnlock
	}
}

func toPSVWireMap(psv map[string]int) map[string]interface{} {
	out := make(map[string]interface{}, len(psv))
	for k, v := range psv {
		out[k] = v
	}
	return out
}

func (s *Service) ActivatePSV(ctx context.Context, charID, petID int64, petTid int) (*PSVResult, error) {
	if s.petRepo == nil || s.itemService == nil {
		return nil, pkgerrors.ErrSystemError
	}
	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	if petTid > 0 && petTid != p.TemplateID {
		return nil, pkgerrors.ErrInvalidInput
	}
	resCode, ok := psvResCodeByTid[p.TemplateID]
	if !ok {
		return nil, newPetOperationError("Pet này không có dị tướng!", pkgerrors.ErrInvalidInput)
	}

	char, state, err := s.loadPetGuardCharacterState(ctx, charID)
	if err != nil {
		return nil, err
	}
	petKey := strconv.FormatInt(petID, 10)
	if state.PSVData[petKey] > 0 {
		return nil, newPetOperationError("Pet này đã kích hoạt dị tướng!", pkgerrors.ErrInvalidInput)
	}
	if len(state.PSVData) >= psvMaxUnlock {
		return nil, newPetOperationError(fmt.Sprintf("Chỉ kích hoạt được tối đa %d dị tướng!", psvMaxUnlock), pkgerrors.ErrInvalidInput)
	}

	bagItems, err := s.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return nil, err
	}
	var matching []*domainitem.Item
	total := 0
	for _, it := range bagItems {
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == psvCardItemTID && it.StackCount > 0 {
			matching = append(matching, it)
			total += it.StackCount
		}
	}
	if total < psvCardReqNum {
		return nil, newPetOperationError(fmt.Sprintf("Cần %d Thẻ Kích Hoạt Dị Tướng, hiện có %d!", psvCardReqNum, total), pkgerrors.ErrInsufficientFunds)
	}
	sort.SliceStable(matching, func(i, j int) bool { return matching[i].SlotIndex < matching[j].SlotIndex })

	var deltas []appitem.MaterialDelta
	left := psvCardReqNum
	consumedTotal := 0
	refundCards := func() {
		if consumedTotal > 0 {
			_, _ = s.itemService.AddItem(ctx, charID, psvCardItemTID, domainitem.ItemTypeMaterial, consumedTotal)
		}
	}
	for _, it := range matching {
		if left <= 0 {
			break
		}
		take := left
		if it.StackCount < take {
			take = it.StackCount
		}
		updated, deleted, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, it.ID, take)
		if consErr != nil {
			refundCards()
			return nil, consErr
		}
		consumedTotal += take
		rem := 0
		if !deleted && updated != nil {
			rem = updated.StackCount
		}
		deltas = append(deltas, appitem.MaterialDelta{Item: it, Deleted: deleted, Remaining: rem})
		left -= take
	}

	state.PSVData[petKey] = psvStateShown
	prevUnlock := state.UnlockNum
	if state.UnlockNum < len(state.PSVData) {
		state.UnlockNum = len(state.PSVData)
	}
	if state.UnlockNum > psvMaxUnlock {
		state.UnlockNum = psvMaxUnlock
	}
	char.PetGuardData = state.toStoredData()
	if err := s.charRepo.Update(ctx, char); err != nil {
		refundCards()
		return nil, err
	}

	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	p.Property["isShowPSV"] = resCode
	if err := s.petRepo.Save(ctx, p); err != nil {
		delete(state.PSVData, petKey)
		state.UnlockNum = prevUnlock
		char.PetGuardData = state.toStoredData()
		_ = s.charRepo.Update(ctx, char)
		refundCards()
		return nil, err
	}
	s.enrichPetPreservingVitals(ctx, p)

	return &PSVResult{
		GuardPayload: state.toPayload(),
		Pet:          p,
		Consumed:     deltas,
		IsFollowing:  domainpet.PetState(p.ClientState()) == domainpet.PetStateFollowing,
	}, nil
}

func (s *Service) ChangePSVVisible(ctx context.Context, charID, petID int64, petTid int) (*PSVResult, error) {
	if s.petRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	defer s.lockPetUpgrade(charID)()
	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	if petTid > 0 && petTid != p.TemplateID {
		return nil, pkgerrors.ErrInvalidInput
	}
	resCode, ok := psvResCodeByTid[p.TemplateID]
	if !ok || resCode == 0 {
		return nil, pkgerrors.ErrInvalidInput
	}

	char, state, err := s.loadPetGuardCharacterState(ctx, charID)
	if err != nil {
		return nil, err
	}
	petKey := strconv.FormatInt(petID, 10)
	cur := state.PSVData[petKey]
	if cur == 0 {
		return nil, pkgerrors.ErrInvalidInput
	}

	next := psvStateHidden
	var propRes int64 = -1
	if cur == psvStateHidden {
		next = psvStateShown
		propRes = resCode
	}
	state.PSVData[petKey] = next
	char.PetGuardData = state.toStoredData()
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}

	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	p.Property["isShowPSV"] = propRes
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}
	s.enrichPetPreservingVitals(ctx, p)

	return &PSVResult{
		GuardPayload: state.toPayload(),
		Pet:          p,
		IsFollowing:  domainpet.PetState(p.ClientState()) == domainpet.PetStateFollowing,
	}, nil
}
