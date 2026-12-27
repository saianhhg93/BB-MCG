// Part B handler tests for Endless Corridor NPC menus, portal gating, group level scaling, and map mismatch guards.
package npc

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appscene "mcgame-server/internal/application/scene"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type spyCorridorFeatureRepo struct {
	data map[int64]map[string]*domainfeature.CharacterFeatureState
}

func (r *spyCorridorFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *spyCorridorFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *spyCorridorFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.data[charID] {
		out = append(out, &domainfeature.CharacterFeatureState{CharacterID: st.CharacterID, FeatureKey: st.FeatureKey, State: stagerun.CloneMap(st.State)})
	}
	return out, nil
}
func (r *spyCorridorFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.data == nil {
		r.data = make(map[int64]map[string]*domainfeature.CharacterFeatureState)
	}
	if r.data[st.CharacterID] == nil {
		r.data[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.data[st.CharacterID][st.FeatureKey] = &domainfeature.CharacterFeatureState{CharacterID: st.CharacterID, FeatureKey: st.FeatureKey, State: stagerun.CloneMap(st.State)}
	return nil
}
func (r *spyCorridorFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *spyCorridorFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *spyCorridorFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *spyCorridorFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type spyCorridorStageCombat struct {
	inGroup     bool
	isLeader    bool
	isAFK       bool
	roster      []*domainchar.Character
	started     int
	lastEnemies []appcombat.NPCTemplateData
	lastBossCtx *combatdomain.BossContext
}

func (s *spyCorridorStageCombat) ResolveStageRoster(_ context.Context, _ int64, _ int) (bool, bool, bool, []*domainchar.Character, error) {
	return s.inGroup, s.isLeader, s.isAFK, s.roster, nil
}

func (s *spyCorridorStageCombat) StartStageBattle(_ context.Context, _ []int64, _, _ int, enemyTemplates []appcombat.NPCTemplateData, _ bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error) {
	s.started++
	s.lastEnemies = enemyTemplates
	s.lastBossCtx = bossCtx
	return combatdomain.NewBattle(combatdomain.BattleTypePVE, 79), nil
}

type spyCorridorTransport struct {
	calls []spyCorridorCall
}

type spyCorridorCall struct {
	name string
	args []interface{}
}

func (t *spyCorridorTransport) WriteCommand(_ context.Context, name string, args []interface{}) error {
	t.calls = append(t.calls, spyCorridorCall{name: name, args: args})
	return nil
}

func (t *spyCorridorTransport) WriteCommandSync(ctx context.Context, name string, args []interface{}) error {
	return t.WriteCommand(ctx, name, args)
}

func (t *spyCorridorTransport) WriteError(context.Context, int64, error) error { return nil }
func (t *spyCorridorTransport) WriteResult(context.Context, int64, interface{}) error {
	return nil
}

func (t *spyCorridorTransport) Close() error { return nil }
func (t *spyCorridorTransport) Kind() string { return "rtmp" }

type corridorTestCharRepo struct {
	fix66NPCCharRepo
	chars map[int64]*domainchar.Character
}

func (r *corridorTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}

func (r *corridorTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}

func (r *corridorTestCharRepo) UpdatePosition(_ context.Context, id int64, pos domainchar.Position) error {
	if c := r.chars[id]; c != nil {
		c.MapID, c.PosX, c.PosY = pos.MapID, pos.X, pos.Y
	}
	return nil
}

func (t *spyCorridorTransport) lastOf(name string) ([]interface{}, bool) {
	for i := len(t.calls) - 1; i >= 0; i-- {
		if t.calls[i].name == name {
			return t.calls[i].args, true
		}
	}
	return nil, false
}

func loadCorridorGM(t *testing.T) *gamedata.Manager {
	t.Helper()
	gm := gamedata.NewManager(nil, zap.NewNop())
	load := func(table, query string) {
		out, err := exec.Command("docker", "exec", "supabase-db", "psql", "-U", "postgres", "-d", "postgres", "-t", "-A", "-c", query).Output()
		if err != nil {
			t.Skipf("supabase-db unavailable: %v", err)
		}
		var rows []json.RawMessage
		if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &rows); err != nil {
			t.Fatalf("unmarshal %s: %v", table, err)
		}
		if err := gm.GetCache().LoadTable(table, rows); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	load(models.TableCreature, `SELECT json_agg(t) FROM (SELECT * FROM data.data_tbl_creature WHERE id IN (2182,2183,2184,2185,2186,2187,2189,2190,2191,2192,2193,2194,2195,2205,2208,2209,2213,2214,2215,2240,2241,2242,2243,2244,2245)) t`)
	load(models.TableNpcCreature, `SELECT json_agg(t) FROM (SELECT * FROM data.data_tbl_npc_creature WHERE nid BETWEEN 2301 AND 2308) t`)
	return gm
}

func TestCorridorHandlers_PortalLabelsGroupAndGuards(t *testing.T) {
	ctx := context.Background()
	gm := loadCorridorGM(t)
	featRepo := &spyCorridorFeatureRepo{data: map[int64]map[string]*domainfeature.CharacterFeatureState{}}
	store := stagerun.NewStateStore(featRepo)
	corridorSvc := stagerun.NewCorridorService(store, nil)

	c1 := domainchar.NewCharacter(uuid.New(), "Lead90", 1, 0)
	c1.ID, c1.Level, c1.MapID = 1, 90, 79
	c2 := domainchar.NewCharacter(uuid.New(), "Mate140", 1, 0)
	c2.ID, c2.Level, c2.MapID = 2, 140, 79
	charRepo := &corridorTestCharRepo{chars: map[int64]*domainchar.Character{1: c1, 2: c2}}

	charSvc := appchar.NewService(charRepo, zap.NewNop())
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, zap.NewNop())
	combatBridge := &spyCorridorStageCombat{inGroup: true, isLeader: true, roster: []*domainchar.Character{c1, c2}}

	h := NewHandler(sceneSvc, charSvc, nil, rtmp.NewSceneManager(), nil, zap.NewNop())
	h.SetGameDataManager(gm)
	h.SetCorridorService(corridorSvc)
	h.SetStageCombatStarter(combatBridge)

	tr := &spyCorridorTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetSceneInfo(79, c1.ID)
	conn.SetTransport(tr)
	rpcCtx := &rtmp.RPCContext{Context: ctx, ConnID: 1, CharacterID: "1", Connection: conn}

	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_max_cleared")
	if args, ok := tr.lastOf("a"); !ok || args[0] != "Chưa vượt tầng nào" {
		t.Fatalf("top=0 label mismatch: %v", args)
	}

	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_next_floor_2293")
	if _, moved := tr.lastOf("onSceneEnter"); moved {
		t.Fatal("fresh player must not enter floor 2 before clearing floor 1")
	}

	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_kick_out_2308")
	if combatBridge.started != 0 {
		t.Fatal("must reject hlvt_kick_out_2308 when standing on map 79")
	}

	combatBridge.isLeader = false
	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_kick_out_2301")
	if combatBridge.started != 0 {
		t.Fatal("non-leader must not start corridor battle")
	}
	if args, ok := tr.lastOf("onSystemMidMsg"); !ok || args[0] != stagerun.NotPartyLeaderMsg {
		t.Fatalf("expected non-leader message, got %v", args)
	}

	combatBridge.isLeader = true
	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_kick_out_2301")
	if combatBridge.started != 1 || combatBridge.lastBossCtx == nil || combatBridge.lastBossCtx.Source != "stage" || combatBridge.lastBossCtx.StageFloor != 1 {
		t.Fatalf("expected stage battle started for floor 1, got started=%d ctx=%+v", combatBridge.started, combatBridge.lastBossCtx)
	}
	if combatBridge.lastEnemies[0].Level != 140 {
		t.Fatalf("party (90,140) expected boss level 140, got %d", combatBridge.lastEnemies[0].Level)
	}

	corridorSvc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "b1", StageKey: stagerun.StageCorridor, StageFloor: 1, PlayerIDs: []int64{1, 2}, Won: true})
	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_next_floor_2293")
	if _, moved := tr.lastOf("onSceneEnter"); !moved {
		t.Fatal("after clearing floor 1, portal to floor 2 must succeed")
	}

	_ = store.Save(ctx, 1, domainfeature.FeatureCorridor, map[string]interface{}{"top": 5})
	_ = store.Save(ctx, 2, domainfeature.FeatureCorridor, map[string]interface{}{"top": 2})
	conn.SetSceneInfo(82, c1.ID)
	c1.MapID, c2.MapID = 82, 82
	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_kick_out_2304")
	if combatBridge.started != 1 {
		t.Fatal("party (5,2) must be rejected on floor 4")
	}
	if args, ok := tr.lastOf("onSystemMidMsg"); !ok || !strings.Contains(args[0].(string), "Mate140") {
		t.Fatalf("expected error naming Mate140, got %v", args)
	}

	_ = store.Save(ctx, 1, domainfeature.FeatureCorridor, map[string]interface{}{"top": 8})
	conn.SetSceneInfo(86, c1.ID)
	c1.MapID = 86
	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_max_cleared")
	if args, ok := tr.lastOf("a"); !ok || args[0] != "Tiến độ khiêu chiến: Tầng 8" {
		t.Fatalf("top=8 label mismatch: %v", args)
	}
	tr.calls = nil
	_, _ = h.handleCorridorScript(rpcCtx, c1.ID, "hlvt_next_floor_2300")
	if _, moved := tr.lastOf("onSceneEnter"); moved {
		t.Fatal("floor 8 portal must not teleport back to floor 1")
	}
	if args, ok := tr.lastOf("onSystemMidMsg"); !ok || args[0] != "Hiện chỉ mở 8 tầng" {
		t.Fatalf("expected floor 8 cap message, got %v", args)
	}
}
