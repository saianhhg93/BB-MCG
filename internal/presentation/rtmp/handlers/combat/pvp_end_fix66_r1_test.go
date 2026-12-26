package combat

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appevents "mcgame-server/internal/application/events"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type r1CharRepo struct {
	domainchar.Repository
	mu    sync.Mutex
	chars map[int64]*domainchar.Character
}

func (r *r1CharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := r.chars[id]
	if c == nil {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}
func (r *r1CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *c
	r.chars[c.ID] = &cp
	return nil
}

type r1EventBus struct {
	mu          sync.Mutex
	battleEnded []r1BattleEvent
	kills       []int64
}

type r1BattleEvent struct {
	charID int64
	won    bool
}

func (e *r1EventBus) OnBattleEnded(_ context.Context, charID int64, _ int, won bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.battleEnded = append(e.battleEnded, r1BattleEvent{charID: charID, won: won})
	return nil
}
func (e *r1EventBus) OnMonsterKilled(_ context.Context, charID, _ int64, _ int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.kills = append(e.kills, charID)
	return nil
}

func makeR1PvPBattle(id string, teamA, teamB []int64, winner combatdomain.Side) *combatdomain.Battle {
	started := time.Now().Add(-5 * time.Second)
	b := combatdomain.NewBattle(combatdomain.BattleTypePVP, 9)
	b.ID = id
	b.StartedAt = &started
	rewards := make(map[int64]*combatdomain.CharacterReward)
	for _, cid := range teamA {
		p := combatdomain.NewParticipant(fmt.Sprintf("%d", cid), "A", combatdomain.SidePlayer, false)
		p.EntityID = cid
		p.EntityType = combatdomain.ParticipantTypeCharacter
		p.CurrentHP, p.MaxHP = 432, 1000
		b.AddParticipant(p)
		rewards[cid] = &combatdomain.CharacterReward{}
	}
	for _, cid := range teamB {
		p := combatdomain.NewParticipant(fmt.Sprintf("%d", cid), "B", combatdomain.SideEnemy, false)
		p.EntityID = cid
		p.EntityType = combatdomain.ParticipantTypeCharacter
		p.CurrentHP, p.MaxHP = 210, 1000
		b.AddParticipant(p)
		rewards[cid] = &combatdomain.CharacterReward{}
	}
	b.End(&combatdomain.BattleResult{
		WinnerSide:       winner,
		CharacterRewards: rewards,
		ItemRewards:      []combatdomain.ItemDrop{},
		PetRewards:       []combatdomain.PetReward{},
	})
	return b
}

func newR1PvPHandler(b *combatdomain.Battle, ids []int64) (*Handler, *r1CharRepo, *r1EventBus) {
	chars := make(map[int64]*domainchar.Character, len(ids))
	for _, id := range ids {
		chars[id] = &domainchar.Character{ID: id, Name: "Hero", Level: 80, MaxHP: 1000, CurrentHP: 999, MaxMP: 500, CurrentMP: 200}
	}
	charRepo := &r1CharRepo{chars: chars}
	battleRepo := postgres.NewInMemoryBattleRepository()
	_ = battleRepo.Store(b)
	combatSvc := appcombat.NewService(battleRepo, nil, nil, charRepo, nil, &handlerTestPetRepo{}, zap.NewNop())
	listener := &r1EventBus{}
	bus := appevents.NewBus(zap.NewNop())
	bus.Register(listener)
	h := &Handler{
		combatService: combatSvc,
		charService:   appchar.NewService(charRepo, zap.NewNop()),
		gameData:      gamedata.NewManager(nil, zap.NewNop()),
		eventBus:      bus,
		logger:        zap.NewNop(),
	}
	return h, charRepo, listener
}

func newR1RPCContext(charID string, battleID string) (*rtmp.RPCContext, *fix54CaptureTransport) {
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	tr := &fix54CaptureTransport{}
	conn.SetTransport(tr)
	conn.SetCharacter(charID)
	conn.SetBattleID(battleID)
	return &rtmp.RPCContext{
		Context:     context.Background(),
		ConnID:      1,
		CharacterID: charID,
		Connection:  conn,
		Timestamp:   time.Now(),
	}, tr
}

func TestFIX66R1_N1_PvP1v1AndTeamBothSidesCleanedUp(t *testing.T) {
	b1 := makeR1PvPBattle("b-r1-pvp-1v1", []int64{7}, []int64{8}, combatdomain.SidePlayer)
	h1, repo1, bus1 := newR1PvPHandler(b1, []int64{7, 8})
	ctx7, tr7 := newR1RPCContext("7", b1.ID)
	ctx8, tr8 := newR1RPCContext("8", b1.ID)

	res7, err := h1.EndBattle(ctx7, []interface{}{b1.ID})
	if err != nil || res7.(map[string]interface{})["success"] != true {
		t.Fatalf("SidePlayer EndBattle failed: res=%#v err=%v", res7, err)
	}
	res8, err := h1.EndBattle(ctx8, []interface{}{b1.ID})
	if err != nil || res8.(map[string]interface{})["success"] != true {
		t.Fatalf("SideEnemy EndBattle failed: res=%#v err=%v", res8, err)
	}
	if ctx8.Connection.GetBattleID() != "" {
		t.Fatalf("SideEnemy battleID was not cleared: %q", ctx8.Connection.GetBattleID())
	}
	if !tr7.hasMethod("onSetCharState") || !tr8.hasMethod("onSetCharState") {
		t.Fatalf("both sides must receive onSetCharState")
	}
	if repo1.chars[8].CurrentHP != 210 {
		t.Fatalf("SideEnemy HP not saved: got %d want 210", repo1.chars[8].CurrentHP)
	}
	if len(bus1.battleEnded) != 2 || !bus1.battleEnded[0].won || bus1.battleEnded[1].won {
		t.Fatalf("expected char 7 won=true and char 8 won=false, got %#v", bus1.battleEnded)
	}

	bTeam := makeR1PvPBattle("b-r1-pvp-team", []int64{7, 9}, []int64{8, 10}, combatdomain.SidePlayer)
	hT, repoT, busT := newR1PvPHandler(bTeam, []int64{7, 8, 9, 10})
	for _, cid := range []string{"7", "8", "9", "10"} {
		c, tr := newR1RPCContext(cid, bTeam.ID)
		res, err := hT.EndBattle(c, []interface{}{bTeam.ID})
		if err != nil || res.(map[string]interface{})["success"] != true || c.Connection.GetBattleID() != "" || !tr.hasMethod("onSetCharState") {
			t.Fatalf("team member %s failed cleanup: res=%#v bid=%q err=%v", cid, res, c.Connection.GetBattleID(), err)
		}
		_, _ = hT.EndBattle(c, []interface{}{bTeam.ID})
	}
	if len(busT.battleEnded) != 4 {
		t.Fatalf("expected 4 battleEnded events (once per member), got %d", len(busT.battleEnded))
	}
	if repoT.chars[10].CurrentHP != 210 {
		t.Fatalf("team B member 10 HP not saved: got %d want 210", repoT.chars[10].CurrentHP)
	}
}

func TestFIX66R1_N1_LateReplayDoesNotClearNewBattleAndOutsiderClearsStaleConn(t *testing.T) {
	b := makeR1PvPBattle("b-r1-old", []int64{7}, []int64{8}, combatdomain.SidePlayer)
	h, _, _ := newR1PvPHandler(b, []int64{7, 8, 999})
	ctxA, trA := newR1RPCContext("7", b.ID)
	if _, err := h.EndBattle(ctxA, []interface{}{b.ID}); err != nil {
		t.Fatalf("first EndBattle err=%v", err)
	}
	ctxA.Connection.SetBattleID("b-r1-new")
	trA.mu.Lock()
	trA.calls = nil
	trA.mu.Unlock()

	if _, err := h.EndBattle(ctxA, []interface{}{b.ID}); err != nil {
		t.Fatalf("late replay EndBattle err=%v", err)
	}
	if ctxA.Connection.GetBattleID() != "b-r1-new" {
		t.Fatalf("late replay cleared new battleID: got %q", ctxA.Connection.GetBattleID())
	}
	if trA.hasMethod("onSetCharState") {
		t.Fatalf("late replay must not send onSetCharState while in new battle")
	}

	ctxOut, trOut := newR1RPCContext("999", b.ID)
	resOut, err := h.EndBattle(ctxOut, []interface{}{b.ID})
	if err != nil || resOut.(map[string]interface{})["success"] != false {
		t.Fatalf("outsider must receive success=false: res=%#v err=%v", resOut, err)
	}
	if ctxOut.Connection.GetBattleID() != "" {
		t.Fatalf("outsider stale battleID was not cleared: %q", ctxOut.Connection.GetBattleID())
	}
	if !trOut.hasMethod("onSetCharState") {
		t.Fatalf("outsider with stale conn must receive onSetCharState")
	}
}
