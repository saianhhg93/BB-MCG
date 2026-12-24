package star

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	appstar "mcgame-server/internal/application/star"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type recordedCall struct {
	method string
	args   []interface{}
}

type captureTransport struct {
	mu    sync.Mutex
	calls []recordedCall
}

func (t *captureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, recordedCall{method: method, args: args})
	return nil
}

func (t *captureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *captureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *captureTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *captureTransport) Kind() string                                          { return "mock" }
func (t *captureTransport) Close() error                                          { return nil }

type memCharRepo struct {
	domainchar.Repository
	char *domainchar.Character
}

func (r *memCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}

func (r *memCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c
	return nil
}

type memFeatureRepo struct {
	domainfeature.Repository
	states map[int64]*domainfeature.CharacterFeatureState
}

func (r *memFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	if st, ok := r.states[charID]; ok {
		return []*domainfeature.CharacterFeatureState{st}, nil
	}
	return nil, nil
}

func (r *memFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[int64]*domainfeature.CharacterFeatureState{}
	}
	r.states[st.CharacterID] = st
	return nil
}

func loadTestStarManager(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	raw, err := json.Marshal(map[string]interface{}{
		"id": 1, "type": 1, "level": 1, "req_level": 1, "req_money": 300, "req_seconds": 30, "req_star_level": 0,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := mgr.GetCache().LoadTable(models.TableStarsTemplate, []json.RawMessage{raw}); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	return mgr
}

func TestBeginStarLvUp_SilverPaymentAndOnMinusMoney(t *testing.T) {
	cases := []struct {
		name              string
		selectedMoneyType int
		money             int64
		moneyBind         int64
		gold              int64
		wantCurrency      string
		wantMoney         int64
		wantMoneyBind     int64
		wantNewBalance    float64
		wantSuccess       bool
	}{
		{
			name:              "selected money type 2 deducts money and keeps gold",
			selectedMoneyType: 2,
			money:             1000,
			moneyBind:         500,
			gold:              999,
			wantCurrency:      "money",
			wantMoney:         700,
			wantMoneyBind:     500,
			wantNewBalance:    700,
			wantSuccess:       true,
		},
		{
			name:              "default deducts moneyBind and keeps gold",
			selectedMoneyType: 1,
			money:             500,
			moneyBind:         1000,
			gold:              999,
			wantCurrency:      "moneyBind",
			wantMoney:         500,
			wantMoneyBind:     700,
			wantNewBalance:    700,
			wantSuccess:       true,
		},
		{
			name:              "insufficient silver rejects without mutating char or state",
			selectedMoneyType: 2,
			money:             200,
			moneyBind:         1000,
			gold:              999,
			wantMoney:         200,
			wantMoneyBind:     1000,
			wantSuccess:       false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			char := &domainchar.Character{
				ID:                42,
				Level:             80,
				SelectedMoneyType: tc.selectedMoneyType,
				Money:             tc.money,
				MoneyBind:         tc.moneyBind,
				Gold:              tc.gold,
			}
			charRepo := &memCharRepo{char: char}
			featRepo := &memFeatureRepo{}
			svc := appstar.NewService(featRepo, charRepo, loadTestStarManager(t), zap.NewNop())
			tr := &captureTransport{}
			conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
			conn.SetTransport(tr)
			conn.SetCharacter("42")
			h := NewHandler(svc, zap.NewNop())
			ctx := &rtmp.RPCContext{
				Context:     context.Background(),
				ConnID:      1,
				CharacterID: "42",
				Connection:  conn,
				Timestamp:   time.Now(),
			}

			resp, err := h.BeginStarLvUp(ctx, []interface{}{float64(1)})
			if err != nil {
				t.Fatalf("BeginStarLvUp err: %v", err)
			}
			if char.Gold != tc.gold {
				t.Fatalf("Gold = %d, want unchanged %d", char.Gold, tc.gold)
			}
			if char.Money != tc.wantMoney || char.MoneyBind != tc.wantMoneyBind {
				t.Fatalf("balances = (money=%d, bind=%d), want (%d, %d)", char.Money, char.MoneyBind, tc.wantMoney, tc.wantMoneyBind)
			}
			if !tc.wantSuccess {
				if resp != false {
					t.Fatalf("resp = %#v, want false", resp)
				}
				if len(tr.calls) != 0 {
					t.Fatalf("unexpected callbacks on failure: %#v", tr.calls)
				}
				if len(featRepo.states) != 0 {
					t.Fatalf("feature state must not be saved on insufficient silver")
				}
				return
			}
			if len(tr.calls) != 1 || tr.calls[0].method != "onMinusMoney" {
				t.Fatalf("callbacks = %#v, want single onMinusMoney", tr.calls)
			}
			args := tr.calls[0].args
			if len(args) != 4 || args[0] != float64(42) || args[1] != tc.wantCurrency || args[2] != float64(300) || args[3] != tc.wantNewBalance {
				t.Fatalf("onMinusMoney args = %#v", args)
			}
		})
	}
}
