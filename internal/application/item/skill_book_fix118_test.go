// FIX_118 Part B test: using a Lv1 skill book when Lv5 of the same family is owned refuses and keeps the book.
package item

import (
	"context"
	"encoding/json"
	"testing"

	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix118BookCharRepo struct {
	char *domainchar.Character
}

func (r *fix118BookCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}

func (r *fix118BookCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c
	return nil
}

func TestFIX118_SkillBookLv1KeepsBookWhenLv5Owned(t *testing.T) {
	ctx := context.Background()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	_ = mgr.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{
		json.RawMessage(`{"id":171,"name":"Sách Kỹ Năng - Ám Hồn","type":505,"use_type":1,"req_class":"|6|","req_level":40}`),
	})
	_ = mgr.GetCache().LoadTable("TBL_SKILL", []json.RawMessage{
		json.RawMessage(`{"id":2245,"name":"Ám Hồn","code_name":"SKILL116031","level":1,"req_level":40,"req_class":"|6|","use_env":0,"kind":1}`),
		json.RawMessage(`{"id":2249,"name":"Ám Hồn","code_name":"SKILL116031","level":5,"req_level":60,"req_class":"|6|","use_env":0,"kind":1}`),
	})

	char := domainchar.NewCharacter(uuid.New(), "tester", 80, 0)
	char.ID = 1
	char.ClassID = 6

	skillRepo := memrepo.NewSkills(1)
	_ = skillRepo.Create(ctx, &domainskill.CharacterSkill{CharacterID: 1, SkillID: 2249, Level: 5})
	skillSvc := appskill.NewService(skillRepo, zap.NewNop())
	skillSvc.SetGameDataManager(mgr)
	skillSvc.SetCharacterRepository(&fix118BookCharRepo{char: char})

	itemRepo := newItemServiceTestRepo()
	itemRepo.items[1] = &domainitem.Item{
		ID: 1, CharacterID: 1, TemplateID: 171, ItemType: domainitem.ItemTypeConsumable,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
	}
	svc := NewService(itemRepo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetSkillService(skillSvc)

	if _, _, err := svc.UseItem(ctx, char, 1, nil); err == nil {
		t.Fatal("expected error when using Lv1 book while Lv5 is already owned")
	}
	if itemRepo.items[1] == nil || itemRepo.items[1].StackCount != 1 {
		t.Fatalf("expected book preserved, got %+v", itemRepo.items[1])
	}
	rows, _ := skillRepo.FindByCharacterID(ctx, 1)
	if len(rows) != 1 || rows[0].SkillID != 2249 || rows[0].Level != 5 {
		t.Fatalf("expected single Lv5 skill row, got %+v", rows)
	}
}
