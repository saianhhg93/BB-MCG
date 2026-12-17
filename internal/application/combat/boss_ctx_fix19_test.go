// Regression tests ensuring schedule boss loot, kill dispatch, formation loading, and dead party disconnect behave safely.
package combat

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	appsb "mcgame-server/internal/application/scheduleboss"
	domainbossloot "mcgame-server/internal/domain/bossloot"
	domaincharacter "mcgame-server/internal/domain/character"
	domcombat "mcgame-server/internal/domain/combat"
	domainscheduleboss "mcgame-server/internal/domain/scheduleboss"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type spyScheduleBossStateRepo struct {
	mu     sync.Mutex
	killed []domainscheduleboss.BossKey
}

func (m *spyScheduleBossStateRepo) Upsert(context.Context, domainscheduleboss.BossState) error {
	return nil
}

func (m *spyScheduleBossStateRepo) Get(context.Context, int, int) (*domainscheduleboss.BossState, error) {
	return nil, nil
}

func (m *spyScheduleBossStateRepo) FetchDueSpawns(context.Context, time.Time) ([]domainscheduleboss.BossState, error) {
	return nil, nil
}

func (m *spyScheduleBossStateRepo) MarkAlive(context.Context, int, int, time.Time) (bool, error) {
	return true, nil
}

func (m *spyScheduleBossStateRepo) MarkKilled(_ context.Context, nid, ch int, _ int64, _ time.Time, _ time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.killed = append(m.killed, domainscheduleboss.BossKey{NID: nid, ChannelID: ch})
	return true, nil
}

func (m *spyScheduleBossStateRepo) ListAliveByChannel(context.Context, int) ([]domainscheduleboss.BossState, error) {
	return nil, nil
}

func (m *spyScheduleBossStateRepo) ListExistingKeys(context.Context) (map[domainscheduleboss.BossKey]struct{}, error) {
	return nil, nil
}

func (m *spyScheduleBossStateRepo) InsertMissing(context.Context, []domainscheduleboss.BossState) error {
	return nil
}

func (m *spyScheduleBossStateRepo) killedCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.killed)
}

func TestDetectBossKillsAndDispatch_IgnoresRegularCreatureMatchingScheduleNID(t *testing.T) {
	stateRepo := &spyScheduleBossStateRepo{}
	cfgCache := appsb.NewConfigCache([]domainscheduleboss.BossConfig{
		{
			NID:      184,
			Name:     "Schedule Boss 184",
			MapID:    3,
			Level:    70,
			Kind:     domainscheduleboss.Ground,
			Tier:     domainscheduleboss.TierNormal,
			IsActive: true,
		},
	})
	sbSvc := appsb.New(stateRepo, cfgCache, nil, nil, zap.NewNop())
	svc := &Service{
		scheduleBoss: sbSvc,
		logger:       zap.NewNop(),
	}

	b := domcombat.NewBattle(domcombat.BattleTypePVE, 3)
	b.ChannelID = 1
	p := domcombat.NewParticipant("1", "Hero", domcombat.SidePlayer, false)
	p.EntityType = domcombat.ParticipantTypeCharacter
	p.EntityID = 1
	p.IsAlive = true
	b.AddParticipant(p)

	mob := domcombat.NewParticipant("npc_10", "Regular Mob 184", domcombat.SideEnemy, true)
	mob.EntityType = domcombat.ParticipantTypeCreature
	mob.EntityID = 184
	mob.IsAlive = false
	b.AddParticipant(mob)

	if kills := svc.detectBossKills(b); len(kills) != 0 {
		t.Fatalf("expected 0 boss kills without BossCtx, got %+v", kills)
	}
	svc.dispatchScheduleBossKills(b)
	time.Sleep(40 * time.Millisecond)
	if stateRepo.killedCount() != 0 {
		t.Fatalf("expected 0 schedule boss notifications without BossCtx, got %d", stateRepo.killedCount())
	}

	b.BossCtx = &domcombat.BossContext{BossNID: 184, Source: "schedule", Tier: "normal"}
	kills := svc.detectBossKills(b)
	if len(kills) != 1 || kills[0].BossNID != 184 || kills[0].Source != domainbossloot.SourceSchedule || kills[0].Tier != "normal" {
		t.Fatalf("expected explicit BossCtx kill, got %+v", kills)
	}
	svc.dispatchScheduleBossKills(b)
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if stateRepo.killedCount() == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if stateRepo.killedCount() != 1 {
		t.Fatalf("expected MarkKilled for NID 184, got count %d", stateRepo.killedCount())
	}
}

func TestBuildNPCTemplatesForCharacter_LoadsNpcCreatureFormation(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		t.Helper()
		raws := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raws = append(raws, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(table, raws); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	load(models.TableCreature,
		`{"id":901,"name":"Boss Guard","use_lv":60}`,
		`{"id":902,"name":"World Boss 184","use_lv":70}`,
	)
	load(models.TableNpcCreature,
		`{"id":1,"nid":184,"cid":902,"level":70,"boss_flag":1}`,
		`{"id":2,"nid":184,"cid":901,"level":60,"boss_flag":0}`,
	)

	cfgCache := appsb.NewConfigCache([]domainscheduleboss.BossConfig{
		{
			NID:      184,
			MapID:    3,
			Level:    70,
			Kind:     domainscheduleboss.Ground,
			Tier:     domainscheduleboss.TierNormal,
			IsActive: true,
		},
	})
	sbSvc := appsb.New(&spyScheduleBossStateRepo{}, cfgCache, nil, nil, zap.NewNop())

	svc := &Service{
		charRepo:         &testCharacterRepo{character: &domaincharacter.Character{ID: 1, MapID: 3, Level: 70}},
		gamedataManager:  mgr,
		scheduleBoss:     sbSvc,
		logger:           zap.NewNop(),
	}

	templates, bossCtx, err := svc.BuildNPCTemplatesForCharacter(context.Background(), 1, 184)
	if err != nil {
		t.Fatalf("BuildNPCTemplatesForCharacter error: %v", err)
	}
	if len(templates) != 2 {
		t.Fatalf("expected 2 formation templates, got %d", len(templates))
	}
	if templates[0].ID != 902 || templates[0].BossFlag != 1 || templates[1].ID != 901 || templates[1].BossFlag != 0 {
		t.Fatalf("unexpected formation templates: %+v", templates)
	}
	if bossCtx == nil || bossCtx.BossNID != 184 || bossCtx.Source != "schedule" || bossCtx.Tier != "normal" {
		t.Fatalf("unexpected bossCtx: %+v", bossCtx)
	}
}
