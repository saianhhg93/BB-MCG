// Unit tests for admin grant_pet and grant_title player actions.
package adminhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"

	apptitle "mcgame-server/internal/application/title"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/pet"
)

type fakeGrantCharProvider struct {
	char *character.Character
}

func (f *fakeGrantCharProvider) FindByID(_ context.Context, id int64) (*character.Character, error) {
	if f.char != nil && f.char.ID == id {
		return f.char, nil
	}
	return nil, nil
}

type fakePetGranter struct {
	lastCharID  int64
	lastIDs     []int
	lastQuality float64
	pets        []*pet.Pet
	err         error
}

func (f *fakePetGranter) ContractPetsWithAwardQuality(_ context.Context, charID int64, templateIDs []int, quality float64) ([]*pet.Pet, error) {
	f.lastCharID = charID
	f.lastIDs = templateIDs
	f.lastQuality = quality
	if f.err != nil {
		return nil, f.err
	}
	return f.pets, nil
}

type fakeTitleGranter struct {
	lastCharID  int64
	lastTitleID int
	result      apptitle.GrantResult
	err         error
}

func (f *fakeTitleGranter) GrantTitle(_ context.Context, characterID int64, titleID int) (apptitle.GrantResult, error) {
	f.lastCharID = characterID
	f.lastTitleID = titleID
	return f.result, f.err
}

func TestPlayerAction_GrantPetAndTitle(t *testing.T) {
	char := &character.Character{ID: 7, AccountID: uuid.New(), Name: "Tester"}
	petGranter := &fakePetGranter{
		pets: []*pet.Pet{{ID: 501, TemplateID: 152, Name: "Tiểu Hổ", GrowRate: 1.5}},
	}
	titleGranter := &fakeTitleGranter{
		result: apptitle.GrantResult{Added: true, TitleID: 16, Titles: "16"},
	}

	srv := &Server{
		logger:            zap.NewNop(),
		characterProvider: &fakeGrantCharProvider{char: char},
		petGranter:        petGranter,
		titleGranter:      titleGranter,
	}

	petBody := bytes.NewBufferString(`{"action":"grant_pet","targetId":7,"payload":{"creatureId":152,"quality":1.5,"count":2}}`)
	reqPet := httptest.NewRequest(http.MethodPost, "/api/admin/players/action", petBody)
	recPet := httptest.NewRecorder()
	srv.handlePlayerAction(recPet, reqPet)
	if recPet.Code != http.StatusOK {
		t.Fatalf("grant_pet status = %d, body = %s", recPet.Code, recPet.Body.String())
	}
	if len(petGranter.lastIDs) != 2 || petGranter.lastIDs[0] != 152 || petGranter.lastQuality != 1.5 {
		t.Fatalf("unexpected pet granter args: ids=%v quality=%v", petGranter.lastIDs, petGranter.lastQuality)
	}

	titleBody := bytes.NewBufferString(`{"action":"grant_title","targetId":7,"payload":{"titleId":16}}`)
	reqTitle := httptest.NewRequest(http.MethodPost, "/api/admin/players/action", titleBody)
	recTitle := httptest.NewRecorder()
	srv.handlePlayerAction(recTitle, reqTitle)
	if recTitle.Code != http.StatusOK {
		t.Fatalf("grant_title status = %d, body = %s", recTitle.Code, recTitle.Body.String())
	}
	var resp adminActionResponse
	if err := json.Unmarshal(recTitle.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal title resp: %v", err)
	}
	if !resp.OK || titleGranter.lastTitleID != 16 {
		t.Fatalf("unexpected title response: %+v", resp)
	}
}
