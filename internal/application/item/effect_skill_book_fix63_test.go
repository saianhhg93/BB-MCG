// FIX_63(C) tests: verifies book 1415 resolves and teaches passive skill 3422 (lv1) instead of 3430,
// while every other type=505 book resolves to the exact pre-FIX_63 skill ID.
package item

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type stubCharSkillRepo struct {
	learned []domainskill.CharacterSkill
}

func (r *stubCharSkillRepo) FindByID(context.Context, int64) (*domainskill.CharacterSkill, error) {
	return nil, nil
}
func (r *stubCharSkillRepo) FindByCharacterID(context.Context, int64) ([]*domainskill.CharacterSkill, error) {
	out := make([]*domainskill.CharacterSkill, 0, len(r.learned))
	for i := range r.learned {
		out = append(out, &r.learned[i])
	}
	return out, nil
}
func (r *stubCharSkillRepo) FindByCharacterAndSkill(_ context.Context, charID int64, skillID int) (*domainskill.CharacterSkill, error) {
	for i := range r.learned {
		if r.learned[i].CharacterID == charID && r.learned[i].SkillID == skillID {
			return &r.learned[i], nil
		}
	}
	return nil, nil
}
func (r *stubCharSkillRepo) FindBySlot(context.Context, int64, int) (*domainskill.CharacterSkill, error) {
	return nil, nil
}
func (r *stubCharSkillRepo) Create(_ context.Context, cs *domainskill.CharacterSkill) error {
	r.learned = append(r.learned, *cs)
	return nil
}
func (r *stubCharSkillRepo) Update(context.Context, *domainskill.CharacterSkill) error { return nil }
func (r *stubCharSkillRepo) Delete(context.Context, int64) error                       { return nil }
func (r *stubCharSkillRepo) UpdateSlot(context.Context, int64, *int) error             { return nil }
func (r *stubCharSkillRepo) UpdateCooldown(context.Context, int64, *string) error      { return nil }
func (r *stubCharSkillRepo) HasSkill(_ context.Context, charID int64, skillID int) (bool, error) {
	for _, cs := range r.learned {
		if cs.CharacterID == charID && cs.SkillID == skillID {
			return true, nil
		}
	}
	return false, nil
}

func TestFIX63C_Book1415Teaches3422AndOthersUnchanged(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "skillgem", "testdata", "books_db.json"))
	if err != nil {
		t.Fatalf("read books_db.json: %v", err)
	}
	var fix struct {
		Items  []json.RawMessage `json:"items"`
		Skills []json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(raw, &fix); err != nil {
		t.Fatalf("unmarshal books_db.json: %v", err)
	}
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, fix.Items); err != nil {
		t.Fatalf("load TBL_ITEM_TEMPLATE: %v", err)
	}
	if err := gd.GetCache().LoadTable(models.TableSkill, fix.Skills); err != nil {
		t.Fatalf("load TBL_SKILL: %v", err)
	}

	rawBase, err := os.ReadFile(filepath.Join("..", "skillgem", "testdata", "char_books_baseline.json"))
	if err != nil {
		t.Fatalf("read char_books_baseline.json: %v", err)
	}
	var baseline map[string]int
	if err := json.Unmarshal(rawBase, &baseline); err != nil {
		t.Fatalf("unmarshal char_books_baseline.json: %v", err)
	}

	for _, tpl := range gd.GetAllItemTemplates() {
		if tpl == nil || int(tpl.Type) != 505 {
			continue
		}
		sk := resolveCharacterSkillFromBook(gd, tpl, 2)
		got := 0
		if sk != nil {
			got = int(sk.ID)
		}
		if tpl.ID == 1415 {
			if got != 3422 {
				t.Fatalf("book 1415 resolved to %d, want 3422", got)
			}
			continue
		}
		want := baseline[strconv.FormatInt(tpl.ID, 10)]
		if got != want {
			t.Fatalf("book %d resolved to %d, want baseline %d", tpl.ID, got, want)
		}
	}

	char := &domainchar.Character{ID: 1, Name: "Musician", ClassID: 2, Level: 100}
	skillRepo := &stubCharSkillRepo{}
	skillSvc := appskill.NewService(skillRepo, zap.NewNop())
	skillSvc.SetCharacterRepository(memrepo.NewCharacters(char))
	skillSvc.SetGameDataManager(gd)

	itemSvc := NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetSkillService(skillSvc)

	handler := &skillBookEffectHandler{itemService: itemSvc, gameData: gd}
	res, err := handler.Apply(context.Background(), &UseContext{}, char, &domainitem.Item{ID: 10, TemplateID: 1415}, gd.GetItem(1415))
	if err != nil {
		t.Fatalf("Apply(1415) error = %v", err)
	}
	if len(res.GrantedSkillIDs) != 1 || res.GrantedSkillIDs[0] != 3422 || !res.RefreshCharacterView {
		t.Fatalf("Apply(1415) result = %+v, want GrantedSkillIDs=[3422] RefreshCharacterView=true", res)
	}
}
