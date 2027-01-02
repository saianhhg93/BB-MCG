// FIX_118 Track C2 tests for pet and character medal stat aggregation and preflag percent handling.
package statfeature

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type c2MedalRepo struct {
	states  []*domainfeature.CharacterFeatureState
	upserts int
}

func (r *c2MedalRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states, nil
}
func (r *c2MedalRepo) UpsertCharacterFeatureState(context.Context, *domainfeature.CharacterFeatureState) error {
	r.upserts++
	return nil
}
func (r *c2MedalRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *c2MedalRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *c2MedalRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *c2MedalRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *c2MedalRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func loadRealMedalManagerForStats(t *testing.T) *gamedata.Manager {
	t.Helper()
	path := filepath.Join("..", "..", "..", "docs", "database", "game_data", "TBL_MEDAL.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read TBL_MEDAL.json: %v", err)
	}
	var dump struct {
		Records []struct {
			ID       string `json:"id"`
			BasicTid string `json:"basicTid"`
			Clevel   string `json:"clevel"`
			Desc     string `json:"desc"`
			Exp      string `json:"exp"`
			IconCode string `json:"iconCode"`
			JoinTid  string `json:"joinTid"`
			Level    string `json:"level"`
			Name     string `json:"name"`
			Preflag  string `json:"preflag"`
			PropType string `json:"propType"`
			PropVal  string `json:"propVal"`
			Q        string `json:"q"`
			Sid      string `json:"sid"`
			UpExp    string `json:"upExp"`
		} `json:"records"`
	}
	if err := json.Unmarshal(data, &dump); err != nil {
		t.Fatalf("unmarshal TBL_MEDAL.json: %v", err)
	}
	parseF := func(s string) float64 {
		if s == "" {
			return 0
		}
		v, _ := strconv.ParseFloat(s, 64)
		return v
	}
	rows := make([]json.RawMessage, 0, len(dump.Records))
	for _, r := range dump.Records {
		id, _ := strconv.ParseInt(r.ID, 10, 64)
		tpl := models.MedalTemplate{
			ID:       id,
			BasicTid: parseF(r.BasicTid),
			Clevel:   parseF(r.Clevel),
			Desc:     r.Desc,
			Exp:      parseF(r.Exp),
			IconCode: parseF(r.IconCode),
			JoinTid:  r.JoinTid,
			Level:    parseF(r.Level),
			Name:     r.Name,
			Preflag:  parseF(r.Preflag),
			PropType: parseF(r.PropType),
			PropVal:  parseF(r.PropVal),
			Q:        parseF(r.Q),
			Sid:      parseF(r.Sid),
			UpExp:    parseF(r.UpExp),
		}
		raw, _ := json.Marshal(tpl)
		rows = append(rows, raw)
	}
	mgr := gamedata.NewManager(nil, zap.NewNop())
	if err := mgr.GetCache().LoadTable(models.TableMedal, rows); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	return mgr
}

func makeC2Pet(state domainpet.PetState) *domainpet.Pet {
	p := &domainpet.Pet{
		ID:              10,
		CharacterID:     1,
		Level:           100,
		AptStrength:     1000,
		AptAgility:      1000,
		AptStamina:      1000,
		AptIntelligence: 1000,
		AptEnergy:       1000,
		GrowRate:        1.0,
		Life:            10000,
		Property:        map[string]interface{}{"state": int(state)},
	}
	p.RecalculateStats()
	return p
}

func TestFix118C2_Red_FieldedPetGetsLucQuanNonFieldedDoesNot(t *testing.T) {
	mgr := loadRealMedalManagerForStats(t)
	for _, tc := range []struct {
		id      int
		wantDef float64
	}{
		{1, 554},
		{11, 46952},
	} {
		repo := &c2MedalRepo{states: []*domainfeature.CharacterFeatureState{{
			CharacterID: 1,
			FeatureKey:  domainfeature.FeatureMedal,
			State: map[string]interface{}{
				"bag": map[string]interface{}{
					"1002": map[string]interface{}{"i": 1002, "t": tc.id, "n": 1},
				},
			},
		}}}
		svc := NewService(repo, zap.NewNop())
		svc.SetGameDataManager(mgr)

		baseFielded := makeC2Pet(domainpet.PetStateBattle)
		fielded := makeC2Pet(domainpet.PetStateBattle)
		bonuses := svc.AggregateCharacterPetBonuses(context.Background(), 1, fielded)
		fielded.SetEquipmentBonuses(bonuses)
		fielded.RecalculateStats()

		gotDelta := fielded.GetCombatStats()["defense"] - baseFielded.GetCombatStats()["defense"]
		if gotDelta != int(tc.wantDef) {
			t.Fatalf("fielded pet with Lục Quân id=%d: defense delta=%d, want %d", tc.id, gotDelta, int(tc.wantDef))
		}
		fieldedEff := fielded.Effective()
		baseEff := baseFielded.Effective()
		if effDelta := fieldedEff.Get(stats.PropPhysDef) - baseEff.Get(stats.PropPhysDef); effDelta != int64(tc.wantDef) {
			t.Fatalf("fielded pet Effective PropPhysDef delta=%d, want %d", effDelta, int64(tc.wantDef))
		}

		rest := makeC2Pet(domainpet.PetStateRest)
		restBonuses := svc.AggregateCharacterPetBonuses(context.Background(), 1, rest)
		if !restBonuses.IsZero() {
			t.Fatalf("non-fielded pet must not get medal bonuses, got %+v", restBonuses)
		}
		if repo.upserts != 0 {
			t.Fatalf("stat read path must not write DB, got upserts=%d", repo.upserts)
		}
	}
}

func TestFix118C2_Red_ThamPhanChungYenLv10Gives20PercentMaxHP(t *testing.T) {
	mgr := loadRealMedalManagerForStats(t)
	repo := &c2MedalRepo{states: []*domainfeature.CharacterFeatureState{{
		CharacterID: 1,
		FeatureKey:  domainfeature.FeatureMedal,
		State: map[string]interface{}{
			"bag": map[string]interface{}{
				"1001": map[string]interface{}{"i": 1001, "t": 55, "n": 1},
				"1002": map[string]interface{}{"i": 1002, "t": 22, "n": 1},
				"1003": map[string]interface{}{"i": 1003, "t": 132, "n": 1},
				"1004": map[string]interface{}{"i": 1004, "t": 99, "n": 1},
				"1005": map[string]interface{}{"i": 1005, "t": 77, "n": 1},
			},
		},
	}}}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)

	base := makeC2Pet(domainpet.PetStateBattle)
	p := makeC2Pet(domainpet.PetStateBattle)
	bonuses := svc.AggregateCharacterPetBonuses(context.Background(), 1, p)
	if math.Abs(bonuses.PercentFloat[1]-20.0) > 1e-9 {
		t.Fatalf("Thẩm Phán Chung Yên lv10 PercentFloat[1]=%v, want 20 (Flat[1]=%d)", bonuses.PercentFloat[1], bonuses.Flat[1])
	}
	p.SetEquipmentBonuses(bonuses)
	p.RecalculateStats()

	expectedHP := int(math.Round(float64(base.MaxHP+bonuses.Flat[1]) * 1.20))
	if p.MaxHP != expectedHP {
		t.Fatalf("Thẩm Phán Chung Yên lv10 pet MaxHP=%d, want %d (base=%d flat=%d +20%%)", p.MaxHP, expectedHP, base.MaxHP, bonuses.Flat[1])
	}
}

func TestFix118C2_EngraveProp59NotDoubleScaled(t *testing.T) {
	mgr := loadRealMedalManagerForStats(t)
	repo := &c2MedalRepo{states: []*domainfeature.CharacterFeatureState{{
		CharacterID: 1,
		FeatureKey:  domainfeature.FeatureMedal,
		State: map[string]interface{}{
			"bag": map[string]interface{}{
				"1001": map[string]interface{}{"i": 1001, "t": 143, "n": 1},
				"1002": map[string]interface{}{"i": 1002, "t": 22, "n": 1},
				"1003": map[string]interface{}{"i": 1003, "t": 110, "n": 1},
				"1004": map[string]interface{}{"i": 1004, "t": 33, "n": 1},
				"1005": map[string]interface{}{"i": 1005, "t": 88, "n": 1},
			},
		},
	}}}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)

	p := makeC2Pet(domainpet.PetStateBattle)
	bonuses := svc.AggregateCharacterPetBonuses(context.Background(), 1, p)
	if math.Abs(bonuses.Float[59]-12.0) > 1e-9 {
		t.Fatalf("Bảo Hộ Nữ Thần lv10 prop 59 Float[59]=%v, want 12", bonuses.Float[59])
	}
	p.SetEquipmentBonuses(bonuses)
	p.RecalculateStats()
	eff := p.Effective()
	if got := eff.Get(stats.PropFinalPhysDmgDown); got != 120 {
		t.Fatalf("Bảo Hộ Nữ Thần lv10 Effective PropFinalPhysDmgDown=%d, want 120 (12%%)", got)
	}
}
