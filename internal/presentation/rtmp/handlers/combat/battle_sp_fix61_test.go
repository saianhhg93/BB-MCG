// FIX_61 Part B1 tests: battle start sends onUPP {currentSp: MaxSP} before onBattleStart across solo, group, and PvP
// battles, and battle end restores the character's saved SP without persisting battle SP spending.
package combat

import (
	"context"
	"errors"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestFIX61_BattleStartSendsFullSPCallback(t *testing.T) {
	for _, tc := range []struct {
		name  string
		parts []*combatdomain.Participant
	}{
		{
			name: "solo_pve",
			parts: []*combatdomain.Participant{
				{ID: "1", EntityID: 1, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 42, HasSavedSP: true},
				{ID: "100", EntityID: 100, EntityType: combatdomain.ParticipantTypeCreature, Side: combatdomain.SideEnemy, IsAlive: true},
			},
		},
		{
			name: "group_pve",
			parts: []*combatdomain.Participant{
				{ID: "1", EntityID: 1, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 20, HasSavedSP: true},
				{ID: "2", EntityID: 2, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 80, HasSavedSP: true},
			},
		},
		{
			name: "pvp",
			parts: []*combatdomain.Participant{
				{ID: "1", EntityID: 1, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 10, HasSavedSP: true},
				{ID: "2", EntityID: 2, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SideEnemy, IsAlive: true, MaxSP: 150, CurrentSP: 150, SavedSP: 90, HasSavedSP: true},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := &callbackRecorder{}
			sendBattleStartCallbacks(rec, "1", tc.parts, zap.NewNop())
			if len(rec.calls) < 2 {
				t.Fatalf("expected onUPP and onSetCharState, got %v", rec.calls)
			}
			first := rec.calls[0]
			if first.method != "onUPP" {
				t.Fatalf("first callback = %q, want onUPP", first.method)
			}
			payload, ok := first.args[0].(map[string]interface{})
			if !ok || payload["currentSp"] != 150 {
				t.Fatalf("onUPP payload = %#v, want currentSp=150", first.args[0])
			}
		})
	}
}

func TestFIX61_PersistedSPDoesNotUseBattleSP(t *testing.T) {
	p := &combatdomain.Participant{
		ID:         "1",
		EntityID:   1,
		EntityType: combatdomain.ParticipantTypeCharacter,
		Side:       combatdomain.SidePlayer,
		MaxSP:      150,
		CurrentSP:  0,
		SavedSP:    77,
		HasSavedSP: true,
	}
	if got := p.PersistedSP(); got != 77 {
		t.Fatalf("PersistedSP() = %d, want 77", got)
	}
}

type fix61SaveErrCharRepo struct {
	domainchar.Repository
	char    *domainchar.Character
	saveErr error
}

func (r *fix61SaveErrCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *fix61SaveErrCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.char = c
	return nil
}

func TestFIX61_R1_EndBattleRestoresSavedSP(t *testing.T) {
	for _, tc := range []struct {
		name     string
		protocol string
		saveErr  error
	}{
		{name: "rtmp_ok", protocol: "rtmp"},
		{name: "ws_early_return", protocol: "ws"},
		{name: "save_error_still_sends", protocol: "rtmp", saveErr: errors.New("db error")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			battle := combatdomain.NewBattle(combatdomain.BattleTypePVE, 1)
			battle.ID = "fix61-sp-" + tc.name
			battle.State = combatdomain.BattleStateEnded
			battle.Result = &combatdomain.BattleResult{WinnerSide: combatdomain.SidePlayer}
			battle.AddParticipant(&combatdomain.Participant{
				ID: "7", EntityID: 7, EntityType: combatdomain.ParticipantTypeCharacter, Side: combatdomain.SidePlayer,
				IsAlive: true, MaxHP: 1000, CurrentHP: 800, MaxMP: 500, CurrentMP: 300,
				MaxSP: 150, CurrentSP: 0, SavedSP: 77, HasSavedSP: true,
			})
			charRepo := &fix61SaveErrCharRepo{
				char:    &domainchar.Character{ID: 7, Name: "Hero", Level: 80, MaxHP: 1000, CurrentHP: 800, MaxMP: 500, CurrentMP: 300, MaxSP: 150, CurrentSP: 77},
				saveErr: tc.saveErr,
			}
			battleRepo := postgres.NewInMemoryBattleRepository()
			if err := battleRepo.Store(battle); err != nil {
				t.Fatal(err)
			}
			combatSvc := appcombat.NewService(battleRepo, nil, nil, charRepo, nil, &handlerTestPetRepo{}, zap.NewNop())
			tr := &fix54CaptureTransport{}
			conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
			conn.SetTransport(tr)
			conn.SetProtocol(tc.protocol)
			conn.SetCharacter("7")
			conn.SetBattleID(battle.ID)
			h := &Handler{
				combatService: combatSvc,
				charService:   appchar.NewService(charRepo, zap.NewNop()),
				gameData:      gamedata.NewManager(nil, zap.NewNop()),
				logger:        zap.NewNop(),
			}
			ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "7", Connection: conn}
			if _, err := h.EndBattle(ctx, []interface{}{battle.ID}); err != nil {
				t.Fatalf("EndBattle err: %v", err)
			}
			if charRepo.char.CurrentSP != 77 {
				t.Fatalf("DB CurrentSP = %d, want 77", charRepo.char.CurrentSP)
			}
			foundSP := false
			for _, c := range tr.calls {
				if c.method == "onUPP" {
					if p, ok := c.args[0].(map[string]interface{}); ok && p["currentSp"] == 77 {
						foundSP = true
					}
				}
			}
			if !foundSP {
				t.Fatalf("expected onUPP {currentSp: 77}, got %v", tr.calls)
			}
		})
	}
}
