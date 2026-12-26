// Hồn Khí Vương Tộc fixtures: the three deco tables as both clients ship them (frontend/h5/data), plus in-memory pet and
// stat feature repositories that hand out copies like the player cache does. Model codes are left out of the rows.
package memrepo

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	pkgerrors "mcgame-server/pkg/errors"
)

var camelBoundary = regexp.MustCompile(`([a-z])([A-Z])`)

func DecoGameData(t testing.TB) *gamedata.Manager {
	t.Helper()
	return GameData(t, map[string][]string{
		"TBL_DECO_HOLE": ClientTable(t, "deco_hole"),
		"TBL_DECO_RUNE": ClientTable(t, "deco_rune"),
		"TBL_DECO_SHOW": ClientTable(t, "deco_show"),
	})
}

func ClientTable(t testing.TB, name string) []string {
	t.Helper()
	_, self, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(self), "../../../frontend/h5/data", name+".xml"))
	if err != nil {
		t.Skipf("client data not present: %v", err)
	}
	var table struct {
		Rows []struct {
			Attrs []xml.Attr `xml:",any,attr"`
		} `xml:"r"`
	}
	if err := xml.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	rows := make([]string, 0, len(table.Rows))
	for _, r := range table.Rows {
		row := make(map[string]interface{}, len(r.Attrs))
		for _, attr := range r.Attrs {
			key := strings.ToLower(camelBoundary.ReplaceAllString(attr.Name.Local, "${1}_${2}"))
			if attr.Value == "" || strings.HasPrefix(attr.Name.Local, "resCode") {
				continue
			}
			if number, err := strconv.ParseFloat(attr.Value, 64); err == nil {
				row[key] = number
			} else {
				row[key] = attr.Value
			}
		}
		encoded, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, string(encoded))
	}
	return rows
}

type StatFeatures struct {
	domainfeature.Repository
	mu     sync.Mutex
	states map[string]domainfeature.CharacterFeatureState
}

func NewStatFeatures() *StatFeatures {
	return &StatFeatures{states: map[string]domainfeature.CharacterFeatureState{}}
}

func (r *StatFeatures) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.states))
	for _, state := range r.states {
		out = append(out, &state)
	}
	return out, nil
}

func (r *StatFeatures) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.states[state.FeatureKey] = *state
	return nil
}

func (r *StatFeatures) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}

func (r *StatFeatures) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}

func (r *StatFeatures) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}

type Pets struct {
	domainpet.Repository
	mu   sync.Mutex
	pets map[int64]*domainpet.Pet
}

func NewPets(pets ...*domainpet.Pet) *Pets {
	r := &Pets{pets: map[int64]*domainpet.Pet{}}
	for _, p := range pets {
		r.pets[p.ID] = p.Clone()
	}
	return r
}

func (r *Pets) Save(_ context.Context, p *domainpet.Pet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pets[p.ID] = p.Clone()
	return nil
}

func (r *Pets) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.pets[id]; p != nil {
		return p.Clone(), nil
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *Pets) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, p.Clone())
		}
	}
	return out, nil
}
