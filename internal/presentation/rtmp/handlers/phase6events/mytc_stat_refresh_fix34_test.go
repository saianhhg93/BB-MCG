// Regression tests verifying live onUPP and onInitViewProp pushes when activating or upgrading MYTC suits.
package phase6events

import (
	"context"
	"encoding/json"
	"testing"

	appp6 "mcgame-server/internal/application/phase6events"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mytcStatRefreshStub struct {
	bonus int
}

func (s *mytcStatRefreshStub) ApplyCharacterElementState(context.Context, *domainchar.Character) {}
func (s *mytcStatRefreshStub) ApplyCharacterMakerSetState(context.Context, *domainchar.Character) {}
func (s *mytcStatRefreshStub) AggregateEquipmentStats(context.Context, int64) domainchar.EquipmentStatBonuses {
	b := domainchar.NewEquipmentStatBonuses()
	b.AddFlat(domainchar.PropAttack, s.bonus)
	return b
}

type mytcCharLoader struct {
	char *domainchar.Character
}

func (l *mytcCharLoader) GetByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *l.char
	return &cp, nil
}

type mytcFeatureRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *mytcFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *mytcFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *mytcFeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.states))
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *mytcFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[st.FeatureKey] = st
	return nil
}
func (r *mytcFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *mytcFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *mytcFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *mytcFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type mytcItemAdapter struct{}

func (mytcItemAdapter) GrantItem(context.Context, int64, int, int) error          { return nil }
func (mytcItemAdapter) GrantCurrency(context.Context, int64, string, int64) error { return nil }
func (mytcItemAdapter) HasPermanentEquip(context.Context, int64, int) bool        { return true }
func (mytcItemAdapter) ConsumeItemByTemplate(context.Context, int64, int, int) bool {
	return true
}

func TestMYTCActiveAndUpgradePushLiveStatRefresh(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "MytcHero", 1, 0)
	char.ID = 801
	char.Gold = 5000
	char.Attack = 200

	charRepo := &p6Fix24CharRepo{char: char}
	featRepo := &mytcFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}

	mgr := gamedata.NewManager(nil, zap.NewNop())
	suitRaw, _ := json.Marshal(models.MytcSuitTemplate{ID: 1, M1: 0, M2: 0, M3: 0})
	detailRaw, _ := json.Marshal(models.MytcDetailTemplate{ID: 1, Tid: 1, Lev: 2, Cost: 1})
	_ = mgr.GetCache().LoadTable(models.TableMytcSuit, []json.RawMessage{suitRaw})
	_ = mgr.GetCache().LoadTable(models.TableMytcDetail, []json.RawMessage{detailRaw})

	svc := appp6.NewService(featRepo, charRepo, nil, mgr, mytcItemAdapter{}, zap.NewNop())
	svc.SetItemConsumer(mytcItemAdapter{})
	h := NewHandler(svc)
	statSvc := &mytcStatRefreshStub{bonus: 15}
	h.SetItemService(statSvc)
	h.SetCharacterService(&mytcCharLoader{char: char})

	tr := &p6CapTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetSceneInfo(9, 801)
	ctx := &rtmp.RPCContext{ConnID: 1, CharacterID: "801", Context: context.Background(), Connection: conn}

	checkStatPush := func(label string) {
		t.Helper()
		hasFullUPP := false
		hasView := false
		for _, c := range tr.cmds {
			if c.method == "onInitViewProp" {
				hasView = true
			}
			if c.method == "onUPP" && len(c.args) > 0 {
				if m, ok := c.args[0].(map[string]interface{}); ok {
					if _, exists := m["finalAttack"]; exists {
						hasFullUPP = true
					}
				}
			}
		}
		if !hasFullUPP || !hasView {
			t.Fatalf("%s expected stat onUPP + onInitViewProp, got %+v", label, tr.cmds)
		}
	}

	if _, err := h.ActiveMYTCItem(ctx, []interface{}{float64(1)}); err != nil {
		t.Fatalf("ActiveMYTCItem err=%v", err)
	}
	checkStatPush("ActiveMYTCItem")

	tr.cmds = nil
	statSvc.bonus = 30
	if _, err := h.UpdateMYTCItem(ctx, []interface{}{float64(1)}); err != nil {
		t.Fatalf("UpdateMYTCItem err=%v", err)
	}
	checkStatPush("UpdateMYTCItem")
}
