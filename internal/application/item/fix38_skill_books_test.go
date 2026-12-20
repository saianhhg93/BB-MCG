// Unit tests for FIX_38 character skill books (type=505) resolution and learning.
package item

import (
	"context"
	"encoding/json"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type fix38SkillService struct {
	learned map[int]bool
}

func (s *fix38SkillService) HasSkill(ctx context.Context, charID int64, skillID int) (bool, error) {
	return s.learned[skillID], nil
}

func (s *fix38SkillService) LearnSkill(ctx context.Context, charID int64, skillID int) (*domainskill.CharacterSkill, error) {
	if s.learned == nil {
		s.learned = make(map[int]bool)
	}
	s.learned[skillID] = true
	return &domainskill.CharacterSkill{CharacterID: charID, SkillID: skillID, Level: 1}, nil
}

func newFix38SkillBookGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	raws := []json.RawMessage{
		json.RawMessage(`{"id":2032,"name":"Thôi Miên Khúc","level":1,"kind":1,"type":6,"req_class":"|2|","req_level":15}`),
		json.RawMessage(`{"id":2100,"name":"Trọng Kim Chi Hồn","level":1,"kind":1,"type":6,"req_class":"|2|","req_level":45}`),
		json.RawMessage(`{"id":4158,"name":"Luyện Sinh Mệnh Cao Cấp","level":8,"kind":2,"type":5,"req_class":"|1|2|3|4|5|6|","req_level":130}`),
	}
	if err := mgr.GetCache().LoadTable(models.TableSkill, raws); err != nil {
		t.Fatalf("LoadTable(TableSkill): %v", err)
	}
	return mgr
}

func TestSkillBookEffectHandler_LearnClassSkillsAndRejectsInvalid(t *testing.T) {
	mgr := newFix38SkillBookGameData(t)
	skillSvc := &fix38SkillService{learned: make(map[int]bool)}
	itemSvc := &Service{skillService: skillSvc, gameDataRec: mgr}
	h := &skillBookEffectHandler{itemService: itemSvc, gameData: mgr}

	char := &character.Character{ID: 10, ClassID: 2, Level: 50}
	tplHypno := &models.ItemTemplateTemplate{ID: 147, Name: "Sách Kỹ Năng - Thôi Miên Khúc", Type: 505, ReqClass: "|2|", ReqLevel: 15}
	tplMetal := &models.ItemTemplateTemplate{ID: 153, Name: "Sách Kỹ Năng - Trọng Kim Chi Hồn", Type: 505, ReqClass: "|2|", ReqLevel: 45}
	it := &domainitem.Item{ID: 1, CharacterID: 10, TemplateID: 147, StackCount: 1}

	res, err := h.Apply(context.Background(), nil, char, it, tplHypno)
	if err != nil {
		t.Fatalf("Apply(Thôi Miên Khúc) error = %v", err)
	}
	if len(res.GrantedSkillIDs) != 1 || res.GrantedSkillIDs[0] != 2032 {
		t.Fatalf("GrantedSkillIDs = %v, want [2032]", res.GrantedSkillIDs)
	}
	if !skillSvc.learned[2032] {
		t.Fatal("expected skill 2032 learned")
	}

	if _, err := h.Apply(context.Background(), nil, char, it, tplHypno); err == nil {
		t.Fatal("expected duplicate skill learn to fail")
	}

	res2, err := h.Apply(context.Background(), nil, char, it, tplMetal)
	if err != nil {
		t.Fatalf("Apply(Trọng Kim Chi Hồn) error = %v", err)
	}
	if len(res2.GrantedSkillIDs) != 1 || res2.GrantedSkillIDs[0] != 2100 {
		t.Fatalf("GrantedSkillIDs = %v, want [2100]", res2.GrantedSkillIDs)
	}

	wrongClassChar := &character.Character{ID: 11, ClassID: 1, Level: 50}
	if _, err := h.Apply(context.Background(), nil, wrongClassChar, it, tplMetal); err == nil {
		t.Fatal("expected wrong class rejection")
	}

	tplLvl8 := &models.ItemTemplateTemplate{ID: 1935, Name: "Sách Kỹ Năng - Luyện Sinh Mệnh Cao Cấp 8", Type: 505, ReqClass: "|1|2|3|4|5|6|", ReqLevel: 130}
	sk := resolveCharacterSkillFromBook(mgr, tplLvl8, 2)
	if sk == nil || sk.GetID() != 4158 {
		t.Fatalf("resolveCharacterSkillFromBook(lvl8) = %v, want 4158", sk)
	}
}
