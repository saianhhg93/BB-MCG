// Unit tests for FIX_22 Pet Guard costType polarity (1=Gold, 2=Token), outer max 5, inner max 30 without sid shift.
package pet

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestPetGuard_CostTypeAndMaxLevel(t *testing.T) {
	ctx := context.Background()
	gd := gamedata.NewManager(nil, zap.NewNop())
	var rows []json.RawMessage
	for lev := 1; lev <= 30; lev++ {
		for sid := 1; sid <= 4; sid++ {
			b, _ := json.Marshal(models.PetGuardTemplate{
				ID: int64(sid*100 + lev), Sid: float64(sid), Lev: float64(lev), Num: float64(lev * 10), Gold: float64(lev * 100),
			})
			rows = append(rows, b)
		}
	}
	_ = gd.GetCache().LoadTable(models.TablePetGuard, rows)

	c := &domainchar.Character{
		ID:          11,
		Name:        "GuardTamer",
		Gold:        100000,
		PetGuardOut: 1000,
		PetGuardIn:  2000,
		PetGuardData: map[string]interface{}{
			"lvData": map[string]interface{}{"0": 1, "1": 1, "2": 1, "3": 1, "4": 29},
		},
	}
	repo := &petGuardCharacterRepo{characters: map[int64]*domainchar.Character{11: c}}
	svc := NewService(nil, zap.NewNop())
	svc.SetCharacterRepository(repo)
	svc.SetGameDataManager(gd)

	resOuter, err := svc.UpgradePetGuardSid(ctx, 11, 0, PetGuardCostTypeToken)
	updatedC := repo.characters[11]
	if err != nil || updatedC.PetGuardOut != 925 || resOuter.CurrencyKey != "petguardout" {
		t.Fatalf("expected outer guard token upgrade deducting 75 PetGuardOut, got out=%d err=%v", updatedC.PetGuardOut, err)
	}

	resInner, err := svc.UpgradePetGuardSid(ctx, 11, 4, PetGuardCostTypeGold)
	if err != nil || resInner.GoldSpent != 2900 {
		t.Fatalf("expected sid=4 lv 29->30 upgrade via Gold (2900), got spent=%v err=%v", resInner, err)
	}
	if _, err := svc.UpgradePetGuardSid(ctx, 11, 4, PetGuardCostTypeGold); err == nil {
		t.Fatalf("expected error exceeding inner guard max level 30")
	}
}
