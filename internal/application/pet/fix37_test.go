// Unit tests for FIX_37: Pet Fusion, TBL_SKILL_POOL pet skill books, and Super Skill tier rules.
package pet

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type fix37PetRepo struct {
	pets map[int64]*domainpet.Pet
}

func (r *fix37PetRepo) FindByID(ctx context.Context, id int64) (*domainpet.Pet, error) {
	p, ok := r.pets[id]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	return clonePetSnapshot(p), nil
}

func (r *fix37PetRepo) FindByCharacterID(ctx context.Context, charID int64) ([]*domainpet.Pet, error) {
	out := make([]*domainpet.Pet, 0)
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, clonePetSnapshot(p))
		}
	}
	return out, nil
}

func (r *fix37PetRepo) FindFollowingPet(ctx context.Context, charID int64) (*domainpet.Pet, error) {
	return nil, pkgerrors.ErrNotFound
}

func (r *fix37PetRepo) Count(ctx context.Context, charID int64) (int, error) {
	count := 0
	for _, p := range r.pets {
		if p.CharacterID == charID {
			count++
		}
	}
	return count, nil
}

func (r *fix37PetRepo) Save(ctx context.Context, p *domainpet.Pet) error {
	r.pets[p.ID] = clonePetSnapshot(p)
	return nil
}

func (r *fix37PetRepo) Delete(ctx context.Context, id int64) error {
	if _, ok := r.pets[id]; !ok {
		return pkgerrors.ErrNotFound
	}
	delete(r.pets, id)
	return nil
}

func (r *fix37PetRepo) UpdateFollowState(ctx context.Context, petID int64, isFollowing bool) error {
	return nil
}

func (r *fix37PetRepo) ClearFollowing(ctx context.Context, charID int64) error {
	return nil
}

func newFix37Pet(id, charID int64, tid int, grow float64) *domainpet.Pet {
	return &domainpet.Pet{
		ID:          id,
		CharacterID: charID,
		TemplateID:  tid,
		Level:       50,
		GrowRate:    grow,
		Property: map[string]interface{}{
			"skill1": 0, "skill2": 0, "skill3": 0, "skill4": 0, "skill5": 0,
			"skill6": -1, "skill7": -1, "skill8": -1, "skill9": -1, "skill10": -1,
			"skill11": -1, "skill12": -1, "skill13": -1, "skill14": -1, "skill15": -1,
		},
		CreatureData: map[string]interface{}{
			"classId":  2,
			"classIds": 10,
			"qLevel":   3,
		},
	}
}

func TestFusePetsBatch_100PercentDeletes4SubsAndUpgradesColor(t *testing.T) {
	repo := &fix37PetRepo{pets: map[int64]*domainpet.Pet{
		1: newFix37Pet(1, 100, 2290, 1.05),
		2: newFix37Pet(2, 100, 2290, 1.00),
		3: newFix37Pet(3, 100, 2290, 1.02),
		4: newFix37Pet(4, 100, 2290, 1.10),
		5: newFix37Pet(5, 100, 2290, 1.08),
	}}
	svc := NewService(repo, zap.NewNop())
	svc.SetFusionRollFunc(func(max int) int { return 99 })

	res, err := svc.FusePetsBatch(context.Background(), 100, 1, []int64{2, 3, 4, 5}, false)
	if err != nil {
		t.Fatalf("FusePetsBatch error: %v", err)
	}
	if !res.Success {
		t.Fatalf("expected 100%% rate fusion to succeed, got failure")
	}
	if len(res.DeletedSubPetIDs) != 4 {
		t.Fatalf("expected 4 deleted sub pets, got %d", len(res.DeletedSubPetIDs))
	}
	if domainpet.ColorByGrowRate(res.MainPet.GrowRate) != 1 {
		t.Fatalf("expected upgraded color 1 (Green), got %d (grow=%.2f)", domainpet.ColorByGrowRate(res.MainPet.GrowRate), res.MainPet.GrowRate)
	}
	if len(repo.pets) != 1 {
		t.Fatalf("expected only main pet remaining, got %d", len(repo.pets))
	}
}

func TestFusePetsBatch_FailureDeletes4SubsKeepsMain(t *testing.T) {
	repo := &fix37PetRepo{pets: map[int64]*domainpet.Pet{
		1: newFix37Pet(1, 100, 2290, 1.25),
		2: newFix37Pet(2, 100, 2290, 1.20),
		3: newFix37Pet(3, 100, 2290, 1.22),
		4: newFix37Pet(4, 100, 2290, 1.28),
		5: newFix37Pet(5, 100, 2290, 1.30),
	}}
	svc := NewService(repo, zap.NewNop())
	svc.SetFusionRollFunc(func(max int) int { return 95 })

	res, err := svc.FusePetsBatch(context.Background(), 100, 1, []int64{2, 3, 4, 5}, false)
	if err != nil {
		t.Fatalf("FusePetsBatch error: %v", err)
	}
	if res.Success {
		t.Fatalf("expected forced failure at roll=95 vs rate=80")
	}
	if len(res.DeletedSubPetIDs) != 4 {
		t.Fatalf("expected all 4 sub pets deleted on failure, got %d", len(res.DeletedSubPetIDs))
	}
	if repo.pets[1].GrowRate != 1.25 {
		t.Fatalf("expected main pet unchanged on failure, got grow=%.2f", repo.pets[1].GrowRate)
	}
	if len(repo.pets) != 1 {
		t.Fatalf("expected only main pet remaining, got %d", len(repo.pets))
	}
}

func TestFusePetsBatch_ValidationRejectsWithoutDeleting(t *testing.T) {
	subWithGear := newFix37Pet(5, 100, 2290, 1.05)
	subWithGear.Property["equ1"] = 999
	repo := &fix37PetRepo{pets: map[int64]*domainpet.Pet{
		1: newFix37Pet(1, 100, 2290, 1.05),
		2: newFix37Pet(2, 100, 2290, 1.05),
		3: newFix37Pet(3, 100, 2290, 1.05),
		4: newFix37Pet(4, 100, 2290, 1.05),
		5: subWithGear,
		6: newFix37Pet(6, 100, 2291, 1.05),
		7: newFix37Pet(7, 100, 2290, 1.45),
	}}
	svc := NewService(repo, zap.NewNop())

	if _, err := svc.FusePetsBatch(context.Background(), 100, 1, []int64{2, 3, 4}, false); err == nil {
		t.Fatal("expected error with 3 sub pets")
	}
	if _, err := svc.FusePetsBatch(context.Background(), 100, 1, []int64{2, 3, 4, 6}, false); err == nil {
		t.Fatal("expected error with mismatched template")
	}
	if _, err := svc.FusePetsBatch(context.Background(), 100, 1, []int64{2, 3, 4, 7}, false); err == nil {
		t.Fatal("expected error with mismatched color")
	}
	if _, err := svc.FusePetsBatch(context.Background(), 100, 1, []int64{2, 3, 4, 5}, false); err == nil {
		t.Fatal("expected error with equipped gear on sub pet")
	}
	if len(repo.pets) != 7 {
		t.Fatalf("validation failure must delete 0 pets, got %d remaining", len(repo.pets))
	}
}

func TestSuperSkillPrerequisitesAndReplacement(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		t.Helper()
		raws := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raws = append(raws, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(table, raws); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}

	load(models.TableSkill,
		`{"id":4169,"name":"Ma Tâm","kind":2,"cre_kind":"0","level":1}`,
		`{"id":5443,"name":"Ma Tâm Trung Cấp","kind":2,"cre_kind":"0","level":1}`,
		`{"id":5864,"name":"Ma Tâm Cao Cấp","kind":2,"cre_kind":"0","level":1}`,
		`{"id":5867,"name":"Ma Tâm Siêu Cấp","kind":2,"cre_kind":"0","level":1}`,
		`{"id":5536,"name":"Cổ Long Chi Hồn Siêu Cấp","kind":2,"cre_kind":"6|3","level":1}`,
	)
	load(models.TableSkillPool,
		`{"id":1,"pi":253,"si":5867}`,
		`{"id":2,"pi":240,"si":5536}`,
		`{"id":3,"pi":101,"si":4169}`,
	)
	load(models.TableItemTemplate,
		`{"id":3471,"name":"Ma Tâm Siêu Cấp","type":506,"use_type":2,"prop_type":253,"req_class":"|1|2|3|4|5|6|","propl_num":3}`,
		`{"id":3219,"name":"Cổ Long Chi Hồn Siêu Cấp","type":506,"use_type":2,"prop_type":240,"req_class":"|1|2|3|4|5|6|","propl_num":3}`,
		`{"id":2243,"name":"Ma Tâm","type":506,"use_type":2,"prop_type":101,"req_class":"|1|2|3|4|5|6|","propl_num":1}`,
	)

	p := newFix37Pet(10, 100, 2290, 1.8)
	p.Property["skill1"] = 4169
	p.Property["skill2"] = 5443

	petRepo := &fix37PetRepo{pets: map[int64]*domainpet.Pet{10: p}}
	itemRepo := &bookSkillItemRepo{items: map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 100, TemplateID: 3471, StackCount: 1},
		2: {ID: 2, CharacterID: 100, TemplateID: 2243, StackCount: 1},
	}}
	svc := NewService(petRepo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetItemRepository(itemRepo)

	_, err := svc.LearnSkillFromBook(context.Background(), 100, 10, 1)
	if err == nil || !strings.Contains(err.Error(), "Cao Cấp") {
		t.Fatalf("expected missing Cao Cấp error, got %v", err)
	}
	if itemRepo.items[1].StackCount != 1 {
		t.Fatal("book must not be consumed when missing prerequisite tier")
	}

	petRepo.pets[10].Property["skill3"] = 5864
	res, err := svc.LearnSkillFromBook(context.Background(), 100, 10, 1)
	if err != nil {
		t.Fatalf("expected Super skill learn to succeed, got %v", err)
	}
	if res.RemainingStack != 0 {
		t.Fatalf("expected book consumed, got remaining=%d", res.RemainingStack)
	}
	saved := petRepo.pets[10]
	if petSkillSlotValue(saved, 1) != 5867 || petSkillSlotValue(saved, 2) != 0 || petSkillSlotValue(saved, 3) != 0 {
		t.Fatalf("expected compacted slots [5867, 0, 0], got [%d, %d, %d]",
			petSkillSlotValue(saved, 1), petSkillSlotValue(saved, 2), petSkillSlotValue(saved, 3))
	}

	_, err = svc.LearnSkillFromBook(context.Background(), 100, 10, 2)
	if err == nil || !strings.Contains(err.Error(), "Siêu Cấp") {
		t.Fatalf("expected downgrade block error, got %v", err)
	}
}
