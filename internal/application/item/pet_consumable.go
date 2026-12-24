// Items used on a pet, by useItem and useMultiItem of both clients (target type 2): HP / MP potions, growth potions,
// life pills, the level card and loyalty water. An item that would do nothing is refused with the reason and stays in
// the bag, and a stack spends only as many as the pet can take.
//
// Growth amounts are the client's PET_GROW_ITEM_ADD_EXP and the item texts. Growth stops at the level both clients
// offer, the owner's level + 5 and at most 160. 1533 states no amount, so it fills the pet's life as every life item
// without a number does here. The server keeps loyalty at its maximum of 100, so loyalty water has nothing to restore.
package item

import (
	"context"
	"errors"
	"fmt"

	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

const (
	petLevelCardID      = 7250
	petGrowthLevelsOver = 5
)

var petGrowthExp = map[int]int64{
	961:  30_000,
	962:  150_000,
	964:  300_000,
	1139: 300_000,
	1173: 3_000_000,
	1451: 100_000_000,
	1585: 300_000,
	1586: 2_000_000,
	1587: 6_400_000,
	1836: 12_500_000,
	3339: 100_000_000,
}

var petLifePoints = map[int]int{1533: domainpet.MaxLife, 1534: 10_000}

var petItemRefusals = map[int]string{
	425:  "Độ trung thành của pet đang ở mức tối đa (100), không cần dùng thêm!",
	426:  "Độ trung thành của pet đang ở mức tối đa (100), không cần dùng thêm!",
	427:  "Độ trung thành của pet đang ở mức tối đa (100), không cần dùng thêm!",
	3390: "Vật phẩm này chỉ dùng cho Tiểu Tinh Linh!",
	3391: "Vật phẩm này chỉ dùng cho Tiểu Tinh Linh!",
	3392: "Vật phẩm này chỉ dùng cho Tiểu Tinh Linh!",
}

type PetItemRefusal struct {
	Message string
}

func (e *PetItemRefusal) Error() string { return e.Message }

func refusePetItem(format string, args ...interface{}) error {
	return &PetItemRefusal{Message: fmt.Sprintf(format, args...)}
}

func PetItemRefusalMessage(err error) (string, bool) {
	var refusal *PetItemRefusal
	if errors.As(err, &refusal) {
		return refusal.Message, true
	}
	return "", false
}

type petItemService interface {
	GetPetDetail(ctx context.Context, charID int64, petID int64) (*domainpet.Pet, error)
	GetActivePetForRecovery(ctx context.Context, charID int64) (*domainpet.Pet, error)
	Save(ctx context.Context, pet *domainpet.Pet) error
}

type petEnricher interface {
	EnrichPet(ctx context.Context, pet *domainpet.Pet)
}

func (u *UseContext) targetsPet() bool {
	return u != nil && u.TargetType == potionTargetPet
}

func (u *UseContext) quantity() int {
	if u == nil || u.Quantity < 1 {
		return 1
	}
	return u.Quantity
}

func IsPetConsumable(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil {
		return false
	}
	itemType := int(tpl.Type)
	return itemType == 501 || itemType == 502 || int(tpl.ID) == petLevelCardID
}

func (s *Service) targetPet(ctx context.Context, charID int64, uctx *UseContext) (petItemService, *domainpet.Pet, error) {
	var pets petItemService
	if s != nil && s.petService != nil {
		pets, _ = s.petService.(petItemService)
	}
	if pets == nil {
		return nil, nil, refusePetItem("Hiện không thể dùng vật phẩm cho pet!")
	}
	petID := uctx.PetID
	if petID <= 0 {
		petID = uctx.TargetID
	}
	if petID <= 0 {
		pet, err := pets.GetActivePetForRecovery(ctx, charID)
		if err != nil || pet == nil {
			return nil, nil, refusePetItem("Hãy chọn pet cần dùng vật phẩm!")
		}
		return pets, pet, nil
	}
	pet, err := pets.GetPetDetail(ctx, charID, petID)
	if err != nil || pet == nil {
		return nil, nil, refusePetItem("Không tìm thấy pet cần dùng vật phẩm!")
	}
	return pets, pet, nil
}

func (s *Service) applyPetConsumable(ctx context.Context, uctx *UseContext, char *character.Character, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	pets, pet, err := s.targetPet(ctx, char.ID, uctx)
	if err != nil {
		return nil, err
	}
	if required := int(tpl.ReqLevel); pet.Level < required {
		return nil, refusePetItem("Pet cần đạt cấp %d mới dùng được %s!", required, tpl.Name)
	}
	templateID := int(tpl.ID)
	if message, ok := petItemRefusals[templateID]; ok {
		return nil, &PetItemRefusal{Message: message}
	}

	result := NewEffectResult()
	result.UpdatedPets = []*domainpet.Pet{pet}
	if amount := petGrowthExp[templateID]; amount > 0 {
		result.ConsumedCount, err = growPet(char, pet, amount, uctx.quantity())
	} else if templateID == petLevelCardID {
		result.ConsumedCount, err = levelPet(char, pet, uctx.quantity())
	} else if points := petLifePoints[templateID]; points > 0 {
		result.ConsumedCount, err = extendPetLife(pet, points, uctx.quantity())
	} else {
		err = healPet(pet, templateID, uctx.quantity(), result)
	}
	if err != nil {
		return nil, err
	}
	if enricher, ok := s.petService.(petEnricher); ok {
		enricher.EnrichPet(ctx, pet)
	}
	if err := pets.Save(ctx, pet); err != nil {
		return nil, err
	}
	return result, nil
}

func petGrowthCap(char *character.Character) int {
	return min(char.Level+petGrowthLevelsOver, domainpet.MaxPetLevel)
}

func unitsFor(missing, amount int64, count int) int {
	return int(min((missing+amount-1)/amount, int64(count)))
}

func growPet(char *character.Character, pet *domainpet.Pet, amount int64, count int) (int, error) {
	levelCap := petGrowthCap(char)
	missing := domainpet.ExperienceForLevel(levelCap) - pet.ClientExperience()
	if pet.Level >= levelCap || missing <= 0 {
		return 0, refusePetItem("Pet đã đạt cấp %d, không thể tăng thêm kinh nghiệm (tối đa hơn nhân vật %d cấp)!", pet.Level, petGrowthLevelsOver)
	}
	used := unitsFor(missing, amount, count)
	pet.GainExperience(min(missing, amount*int64(used)))
	return used, nil
}

func levelPet(char *character.Character, pet *domainpet.Pet, count int) (int, error) {
	levels := min(petGrowthCap(char)-pet.Level, count)
	if levels <= 0 {
		return 0, refusePetItem("Pet đã đạt cấp %d, không thể tăng thêm cấp (tối đa hơn nhân vật %d cấp)!", pet.Level, petGrowthLevelsOver)
	}
	for range levels {
		pet.GainExperience(domainpet.LevelUpExperience(pet.Level))
	}
	return levels, nil
}

func extendPetLife(pet *domainpet.Pet, points, count int) (int, error) {
	missing := domainpet.MaxLife - pet.Life
	if missing <= 0 {
		return 0, refusePetItem("Thọ mệnh của pet đã đầy!")
	}
	used := unitsFor(int64(missing), int64(points), count)
	pet.Life = min(domainpet.MaxLife, pet.Life+points*used)
	return used, nil
}

func healPet(pet *domainpet.Pet, templateID, count int, result *ItemEffectResult) error {
	hpAmount, mpAmount, ok := PotionAmounts(templateID, pet.Level, pet.MaxHP, pet.MaxMP)
	if !ok {
		return refusePetItem("Vật phẩm này không có tác dụng với pet!")
	}
	if pet.CurrentHP < 1 && pet.MaxHP > 0 {
		pet.CurrentHP = 1
	}
	missingHP, missingMP := max(0, pet.MaxHP-pet.CurrentHP), max(0, pet.MaxMP-pet.CurrentMP)
	used := 0
	if hpAmount > 0 {
		used = unitsFor(int64(missingHP), int64(hpAmount), count)
	}
	if mpAmount > 0 {
		used = max(used, unitsFor(int64(missingMP), int64(mpAmount), count))
	}
	if used == 0 {
		switch {
		case hpAmount > 0 && mpAmount > 0:
			return refusePetItem("HP và MP của pet đã đầy!")
		case hpAmount > 0:
			return refusePetItem("HP của pet đã đầy!")
		default:
			return refusePetItem("MP của pet đã đầy!")
		}
	}
	result.HPHealed = min(missingHP, hpAmount*used)
	result.MPRestored = min(missingMP, mpAmount*used)
	pet.CurrentHP += result.HPHealed
	pet.CurrentMP += result.MPRestored
	result.ConsumedCount = used
	return nil
}
