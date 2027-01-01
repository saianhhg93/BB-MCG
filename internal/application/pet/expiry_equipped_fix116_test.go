// Tests for FIX_116 Part C pet equipped gear expiry: reject equip, skip stats, hard-delete & clear equ<N>.
package pet

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type memPetRepoFix116 struct {
	pets []*domainpet.Pet
}

func (r *memPetRepoFix116) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	for _, p := range r.pets {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}
func (r *memPetRepoFix116) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *memPetRepoFix116) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *memPetRepoFix116) Create(_ context.Context, p *domainpet.Pet) error {
	r.pets = append(r.pets, p)
	return nil
}
func (r *memPetRepoFix116) Save(_ context.Context, p *domainpet.Pet) error {
	for i, cur := range r.pets {
		if cur.ID == p.ID {
			r.pets[i] = p
			return nil
		}
	}
	return nil
}
func (r *memPetRepoFix116) Delete(context.Context, int64) error { return nil }
func (r *memPetRepoFix116) Count(_ context.Context, charID int64) (int, error) {
	list, _ := r.FindByCharacterID(context.Background(), charID)
	return len(list), nil
}
func (r *memPetRepoFix116) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (r *memPetRepoFix116) ClearFollowing(context.Context, int64) error          { return nil }

func TestFix116PetExpiredGearRejectAndPurge(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	itemRepo := memrepo.NewItems()
	p := &domainpet.Pet{
		ID:          101,
		CharacterID: 1,
		TemplateID:  1,
		Name:        "PetTest",
		Level:       50,
	}
	petRepo := &memPetRepoFix116{pets: []*domainpet.Pet{p}}
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		json.RawMessage(`{"id":8001,"name":"Vòng Cổ Hết Hạn","kind":9,"position":50,"main_prop1":1,"main_prop_num1":300,"stack_max":1,"color_code":2,"t":60}`),
	}); err != nil {
		t.Fatalf("load equipt: %v", err)
	}

	svc := NewService(petRepo, zap.NewNop())
	svc.SetItemRepository(itemRepo)
	svc.SetGameDataManager(gd)
	svc.SetNowFunc(func() time.Time { return now })

	expiredBag := domainitem.NewItem(1, 8001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
	expiredBag.Properties = map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()}
	_ = itemRepo.Create(context.Background(), expiredBag)

	if _, err := svc.EquipPetItem(context.Background(), 1, p.ID, expiredBag.ID); !errors.Is(err, pkgerrors.ErrItemExpired) {
		t.Fatalf("EquipPetItem err = %v, want ErrItemExpired", err)
	}

	expiredWorn := domainitem.NewItem(1, 8001, domainitem.ItemTypeEquipment, domainitem.SlotTypePetEquipped, 0)
	expiredWorn.Properties = map[string]interface{}{
		"mainProp1":    1,
		"mainPropNum1": 300,
		"t":            now.Add(-time.Minute).UnixMilli(),
	}
	_ = itemRepo.Create(context.Background(), expiredWorn)
	p.SetEquipmentItemID(1, expiredWorn.ID)

	svc.syncPetEquipmentBonuses(context.Background(), p)
	if p.EquipmentBonuses().Flat[1] != 0 {
		t.Fatalf("expired pet gear still gave HP bonus %d, want 0", p.EquipmentBonuses().Flat[1])
	}

	purged, err := svc.PurgeExpiredPetEquipment(context.Background(), 1)
	if err != nil {
		t.Fatalf("PurgeExpiredPetEquipment err: %v", err)
	}
	if len(purged) != 1 || purged[0].Item.ID != expiredWorn.ID {
		t.Fatalf("purged = %+v, want [%d]", purged, expiredWorn.ID)
	}
	if itemRepo.Get(expiredWorn.ID) != nil {
		t.Fatalf("expired pet gear was not deleted")
	}
	if p.EquipmentItemID(1) != 0 {
		t.Fatalf("pet equ1 = %d, want 0", p.EquipmentItemID(1))
	}
	if itemRepo.Get(expiredBag.ID) == nil {
		t.Fatalf("expired pet gear in bag was wrongly deleted")
	}
}
