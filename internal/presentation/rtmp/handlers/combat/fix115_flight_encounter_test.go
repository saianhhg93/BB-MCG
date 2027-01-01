// FIX_115 Part C tests: flight-based random encounter matrix (map 71 air-only vs ground-only elsewhere).
package combat

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appgroup "mcgame-server/internal/application/group"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	domainnpc "mcgame-server/internal/domain/npc"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix115FlightBuffLister struct {
	buffs map[int64][]*domainbuff.Buff
}

func (l *fix115FlightBuffLister) ListActive(_ context.Context, charID int64) ([]*domainbuff.Buff, error) {
	return l.buffs[charID], nil
}

func newFix115FlightEncounterBench(t *testing.T, mapID int, flying bool, buffs []*domainbuff.Buff, group *domaingroup.Group, leaderFlying bool) (*Handler, *rtmp.RPCContext, *domainchar.Character) {
	t.Helper()
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)

	rawMaps := []models.MapTemplate{
		{ID: 71, Name: "Thiên Đường Thần Thánh", SafeFlag: 0, AirSafe: -1, Flyable: 1, BasicBattleRate: 1000},
		{ID: 10, Name: "Map Thường", SafeFlag: 0, AirSafe: 1, Flyable: 1, BasicBattleRate: 1000},
		{ID: 2, Name: "Đông Xuất Vân", SafeFlag: 0, AirSafe: -1, Flyable: 1, BasicBattleRate: 1000},
		{ID: 9, Name: "Thành Chính", SafeFlag: 1, AirSafe: 1, Flyable: 1, BasicBattleRate: 1000},
	}
	mb, _ := json.Marshal(rawMaps)
	var mRows []json.RawMessage
	_ = json.Unmarshal(mb, &mRows)
	if err := gd.GetCache().LoadTable(models.TableMap, mRows); err != nil {
		t.Fatalf("load maps: %v", err)
	}

	rawMC := []models.MapCreatureTemplate{
		{ID: 1, Mid: 71, Cid: 101, Level: 10, StartRate: 0, EndRate: 100, BossFlag: 0, Exp: -1, ExpMulti: 1},
		{ID: 2, Mid: 10, Cid: 101, Level: 10, StartRate: 0, EndRate: 100, BossFlag: 0, Exp: -1, ExpMulti: 1},
		{ID: 3, Mid: 2, Cid: 101, Level: 10, StartRate: 0, EndRate: 100, BossFlag: 0, Exp: -1, ExpMulti: 1},
		{ID: 4, Mid: 9, Cid: 101, Level: 10, StartRate: 0, EndRate: 100, BossFlag: 0, Exp: -1, ExpMulti: 1},
	}
	mcb, _ := json.Marshal(rawMC)
	var mcRows []json.RawMessage
	_ = json.Unmarshal(mcb, &mcRows)
	if err := gd.GetCache().LoadTable(models.TableMapCreature, mcRows); err != nil {
		t.Fatalf("load map creatures: %v", err)
	}

	rawC := []models.CreatureTemplate{
		{ID: 101, Name: "Quái Test"},
	}
	cb, _ := json.Marshal(rawC)
	var cRows []json.RawMessage
	_ = json.Unmarshal(cb, &cRows)
	if err := gd.GetCache().LoadTable(models.TableCreature, cRows); err != nil {
		t.Fatalf("load creatures: %v", err)
	}

	char := domainchar.NewCharacter(uuid.New(), "FlyHero", 1, 0)
	char.ID = 201
	char.Level = 60
	char.MapID = mapID
	char.CurrentHP = 500
	char.MaxHP = 500
	char.CurrentMP = 200
	char.MaxMP = 200
	charRepo := memrepo.NewCharacters(char)
	charSvc := appchar.NewService(charRepo, logger)
	battleRepo := postgres.NewInMemoryBattleRepository()
	combatSvc := appcombat.NewService(battleRepo, kgNoopBattleLogRepo{}, nil, charRepo, nil, &handlerTestPetRepo{}, logger)
	combatSvc.SetGameDataManager(gd)
	h := NewHandler(combatSvc, nil, charSvc, nil, nil, nil, nil, logger)
	h.SetGameDataManager(gd)
	h.SetBuffService(&fix115FlightBuffLister{buffs: map[int64][]*domainbuff.Buff{char.ID: buffs}})

	srv := rtmp.NewServer(config.RTMPConfig{}, logger, rtmp.NewRPCDispatcher(logger))
	h.SetRTMPServer(srv)
	conn := rtmp.NewConnection(1, nil, nil, logger)
	conn.SetCharacter(strconv.FormatInt(char.ID, 10))
	conn.SetSceneInfo(mapID, char.ID)
	conn.SetFlying(flying)
	srv.RegisterConnection(conn)

	if group != nil {
		leader := domainchar.NewCharacter(uuid.New(), "Leader", 1, 0)
		leader.ID = group.LeaderID
		leader.Level = 60
		leader.MapID = mapID
		leader.CurrentHP = 500
		leader.MaxHP = 500
		lConn := rtmp.NewConnection(2, nil, nil, logger)
		lConn.SetCharacter(strconv.FormatInt(leader.ID, 10))
		lConn.SetSceneInfo(mapID, leader.ID)
		lConn.SetFlying(leaderFlying)
		srv.RegisterConnection(lConn)
		h.SetGroupService(appgroup.NewService(&staticCombatGroupRepo{g: group}))
	}

	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		Connection:  conn,
		CharacterID: strconv.FormatInt(char.ID, 10),
		ConnID:      1,
		Timestamp:   time.Now(),
	}
	return h, ctx, char
}

func runEncounterUntilMatch(h *Handler, ctx *rtmp.RPCContext, char *domainchar.Character) bool {
	for i := 0; i < 64; i++ {
		res := h.runRandomEncounterCheck(ctx, char, char.ID, 100, 100)
		if got, _ := res["encountered"].(bool); got {
			return true
		}
	}
	return false
}

func TestFix115_FlightEncounterMatrix(t *testing.T) {
	cases := []struct {
		name      string
		mapID     int
		flying    bool
		buffs     []*domainbuff.Buff
		wantBlock bool
	}{
		{name: "map 71 flying encounters", mapID: 71, flying: true, wantBlock: false},
		{name: "map 71 walking blocked", mapID: 71, flying: false, wantBlock: true},
		{name: "normal map flying blocked", mapID: 10, flying: true, wantBlock: true},
		{name: "normal map walking encounters", mapID: 10, flying: false, wantBlock: false},
		{name: "other airSafe=-1 map flying blocked", mapID: 2, flying: true, wantBlock: true},
		{name: "other airSafe=-1 map walking encounters", mapID: 2, flying: false, wantBlock: false},
		{name: "safe map stays safe walking", mapID: 9, flying: false, wantBlock: true},
		{name: "buff 1203 cannot bypass flying on normal map", mapID: 10, flying: true, buffs: []*domainbuff.Buff{{BuffID: domainbuff.FullEnemyFieldBuffID}}, wantBlock: true},
		{name: "constant encounter cannot bypass walking on map 71", mapID: 71, flying: false, buffs: []*domainbuff.Buff{{BuffID: domainbuff.ConstantEncounterID}}, wantBlock: true},
		{name: "buff 313 still blocks walking on normal map", mapID: 10, flying: false, buffs: []*domainbuff.Buff{{BuffID: noEncounterBuffID}}, wantBlock: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, ctx, char := newFix115FlightEncounterBench(t, tc.mapID, tc.flying, tc.buffs, nil, false)
			got := runEncounterUntilMatch(h, ctx, char)
			if tc.wantBlock && got {
				t.Fatalf("expected encounter blocked")
			}
			if !tc.wantBlock && !got {
				t.Fatalf("expected encounter allowed/triggered")
			}
		})
	}
}

func TestFix115_TeamFollowerUsesLeaderFlightState(t *testing.T) {
	grp := &domaingroup.Group{
		ID:       10,
		LeaderID: 300,
		Members: []domaingroup.Member{
			{CharID: 300, AFK: false},
			{CharID: 201, AFK: false},
		},
	}
	h, ctx, char := newFix115FlightEncounterBench(t, 71, false, nil, grp, true)
	if !runEncounterUntilMatch(h, ctx, char) {
		t.Fatalf("follower on map 71 with flying leader should encounter")
	}

	h2, ctx2, char2 := newFix115FlightEncounterBench(t, 71, true, nil, grp, false)
	if runEncounterUntilMatch(h2, ctx2, char2) {
		t.Fatalf("follower on map 71 with grounded leader should be blocked")
	}

	grpAFK := &domaingroup.Group{
		ID:       11,
		LeaderID: 300,
		Members: []domaingroup.Member{
			{CharID: 300, AFK: false},
			{CharID: 201, AFK: true},
		},
	}
	h3, ctx3, char3 := newFix115FlightEncounterBench(t, 71, true, nil, grpAFK, false)
	if !runEncounterUntilMatch(h3, ctx3, char3) {
		t.Fatalf("AFK member on map 71 flying should use own flight state and encounter")
	}
}

type fix115FlightNpcRepo struct {
	npc *domainnpc.NPC
}

func (r *fix115FlightNpcRepo) FindByID(context.Context, int) (*domainnpc.NPC, error) {
	return r.npc, nil
}
func (r *fix115FlightNpcRepo) FindByMapID(context.Context, int) ([]*domainnpc.NPC, error) {
	return []*domainnpc.NPC{r.npc}, nil
}
func (r *fix115FlightNpcRepo) FindByTemplateID(context.Context, int) ([]*domainnpc.NPC, error) {
	return []*domainnpc.NPC{r.npc}, nil
}
func (r *fix115FlightNpcRepo) Create(context.Context, *domainnpc.NPC) error { return nil }
func (r *fix115FlightNpcRepo) Update(context.Context, *domainnpc.NPC) error { return nil }
func (r *fix115FlightNpcRepo) Delete(context.Context, int) error            { return nil }
func (r *fix115FlightNpcRepo) SetActive(context.Context, int, bool) error   { return nil }

func TestFix115_R4_HitNpcWhileFlyingStillStartsBattle(t *testing.T) {
	h, ctx, char := newFix115FlightEncounterBench(t, 10, true, nil, nil, false)
	logger := zap.NewNop()
	charRepo := memrepo.NewCharacters(char)
	battleRepo := postgres.NewInMemoryBattleRepository()
	gd := h.gameData
	npcRepo := &fix115FlightNpcRepo{npc: &domainnpc.NPC{ID: 101, Name: "Boss Test", MapID: 10, IsActive: true}}
	combatSvc := appcombat.NewService(battleRepo, kgNoopBattleLogRepo{}, nil, charRepo, npcRepo, &handlerTestPetRepo{}, logger)
	combatSvc.SetGameDataManager(gd)
	h.combatService = combatSvc

	res, err := h.HitNpc(ctx, []interface{}{float64(101)})
	if err != nil {
		t.Fatalf("HitNpc while flying returned error: %v", err)
	}
	resMap, ok := res.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map response from HitNpc, got %T (%v)", res, res)
	}
	if success, _ := resMap["success"].(bool); !success {
		t.Fatalf("HitNpc while flying must succeed, got %v", resMap)
	}
	if battleID, _ := resMap["battleId"].(string); battleID == "" {
		t.Fatalf("HitNpc while flying must return non-empty battleId, got %v", resMap)
	}
}
