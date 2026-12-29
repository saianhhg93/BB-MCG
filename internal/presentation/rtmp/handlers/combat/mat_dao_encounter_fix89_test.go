// FIX_89 Part C tests: Mat Dao enemy level scaling to party max (excluding AFK), bosses 452/727, non-Mat Dao untouched, and stat table.
package combat

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appgroup "mcgame-server/internal/application/group"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type multiCharMemRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *multiCharMemRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	if c, ok := r.chars[id]; ok {
		return c.Clone(), nil
	}
	return nil, nil
}
func (r *multiCharMemRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *multiCharMemRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *multiCharMemRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *multiCharMemRepo) Create(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c.Clone()
	return nil
}
func (r *multiCharMemRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c.Clone()
	return nil
}
func (r *multiCharMemRepo) Delete(_ context.Context, id int64) error {
	delete(r.chars, id)
	return nil
}
func (r *multiCharMemRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *multiCharMemRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *multiCharMemRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *multiCharMemRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type staticCombatGroupRepo struct {
	g *domaingroup.Group
}

func (r *staticCombatGroupRepo) Create(_ context.Context, g *domaingroup.Group) (*domaingroup.Group, error) {
	r.g = g
	return g, nil
}
func (r *staticCombatGroupRepo) FindByID(context.Context, int64) (*domaingroup.Group, error) {
	return r.g, nil
}
func (r *staticCombatGroupRepo) FindByMember(context.Context, int64) (*domaingroup.Group, error) {
	return r.g, nil
}
func (r *staticCombatGroupRepo) Update(context.Context, *domaingroup.Group) error { return nil }
func (r *staticCombatGroupRepo) Delete(context.Context, int64) error              { return nil }
func (r *staticCombatGroupRepo) ListByMap(context.Context, int) ([]*domaingroup.Group, error) {
	return nil, nil
}

func loadMDJSON(t *testing.T, gd *gamedata.Manager, table string, v interface{}) {
	t.Helper()
	b, _ := json.Marshal(v)
	var rows []json.RawMessage
	_ = json.Unmarshal(b, &rows)
	if err := gd.GetCache().LoadTable(table, rows); err != nil {
		t.Fatalf("load %s: %v", table, err)
	}
}

func setupMatDaoCombat(t *testing.T, mapID int, chars []*domainchar.Character, group *domaingroup.Group, bossOnly bool) (*Handler, *appcombat.Service, *rtmp.RPCContext) {
	t.Helper()
	charMap := map[int64]*domainchar.Character{}
	for _, c := range chars {
		charMap[c.ID] = c
	}
	charRepo := &multiCharMemRepo{chars: charMap}
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	battleRepo := postgres.NewInMemoryBattleRepository()
	combatSvc := appcombat.NewService(battleRepo, kgNoopBattleLogRepo{}, nil, charRepo, nil, &handlerTestPetRepo{}, zap.NewNop())

	gd := gamedata.NewManager(nil, zap.NewNop())
	loadMDJSON(t, gd, models.TableMap, []models.MapTemplate{
		{ID: int64(mapID), Name: "MD", T: -1, SafeFlag: 0, BasicBattleRate: 1.0},
	})
	loadMDJSON(t, gd, models.TableCreature, []models.CreatureTemplate{
		{ID: 448, Name: "Thực Nhân Hoa Chiến Sĩ", GrowBase: 0.8, Life: 3500, AttStrength: 10, AptStrength: 1180, AttAgility: 10, AptAgility: 1370, AttStamina: 15, AptStamina: 2400, AttIntelligence: 12, AptIntelligence: 2150, AttEnergy: 18, AptEnergy: 2900},
		{ID: 452, Name: "Cự Lực Kim Cang Chiến Tướng", GrowBase: 0.8, Life: 3500, AttStrength: 100, AptStrength: 3500, AttAgility: 35, AptAgility: 2000, AttStamina: 160, AptStamina: 3500, AttIntelligence: 65, AptIntelligence: 2000, AttEnergy: 40, AptEnergy: 2000},
		{ID: 723, Name: "Mao Mao Cầu Chiến Sĩ", GrowBase: 0.8, Life: 3500, AttStrength: 10, AptStrength: 1180, AttAgility: 10, AptAgility: 1370, AttStamina: 15, AptStamina: 2400, AttIntelligence: 12, AptIntelligence: 2150, AttEnergy: 18, AptEnergy: 2900},
		{ID: 727, Name: "Mê Hồn Chiến Tướng", GrowBase: 0.8, Life: 3500, AttStrength: 100, AptStrength: 3500, AttAgility: 35, AptAgility: 2000, AttStamina: 160, AptStamina: 3500, AttIntelligence: 65, AptIntelligence: 2000, AttEnergy: 40, AptEnergy: 2000},
	})
	var mc []models.MapCreatureTemplate
	switch {
	case mapID == 140104 && bossOnly:
		mc = []models.MapCreatureTemplate{{ID: 1, Mid: 140104, Cid: 727, Level: 80, StartRate: 0, EndRate: 100, BossFlag: 2, Exp: -1, ExpMulti: 1}}
	case mapID == 140104:
		mc = []models.MapCreatureTemplate{{ID: 1, Mid: 140104, Cid: 723, Level: 80, StartRate: 0, EndRate: 100, BossFlag: 0, Exp: -1, ExpMulti: 1}}
	case bossOnly:
		mc = []models.MapCreatureTemplate{{ID: 1, Mid: float64(mapID), Cid: 452, Level: 38, StartRate: 0, EndRate: 100, BossFlag: 2, Exp: -1, ExpMulti: 1}}
	default:
		mc = []models.MapCreatureTemplate{{ID: 1, Mid: float64(mapID), Cid: 448, Level: 38, StartRate: 0, EndRate: 100, BossFlag: 0, Exp: -1, ExpMulti: 1}}
	}
	loadMDJSON(t, gd, models.TableMapCreature, mc)
	combatSvc.SetGameDataManager(gd)

	h := NewHandler(combatSvc, nil, charSvc, nil, nil, nil, nil, zap.NewNop())
	h.SetGameDataManager(gd)
	if group != nil {
		h.SetGroupService(appgroup.NewService(&staticCombatGroupRepo{g: group}))
	}
	srv := rtmp.NewServer(config.RTMPConfig{}, zap.NewNop(), rtmp.NewRPCDispatcher(zap.NewNop()))
	h.SetRTMPServer(srv)
	var firstConn *rtmp.Connection
	var firstIDStr string
	for _, c := range chars {
		idStr := strconv.FormatInt(c.ID, 10)
		conn := rtmp.NewConnection(uint32(c.ID), nil, nil, zap.NewNop())
		conn.SetCharacter(idStr)
		conn.SetSceneInfo(mapID, c.ID)
		srv.RegisterConnection(conn)
		if firstConn == nil {
			firstConn = conn
			firstIDStr = idStr
		}
	}
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: firstConn.ID, CharacterID: firstIDStr, Connection: firstConn}
	return h, combatSvc, ctx
}

func startBattleAt(t *testing.T, h *Handler, combatSvc *appcombat.Service, ctx *rtmp.RPCContext, charID int64) *combatdomain.Battle {
	t.Helper()
	for i := 0; i < 32; i++ {
		if _, err := h.CheckBattleOnMove(ctx, []interface{}{float64(100), float64(100)}); err != nil {
			t.Fatalf("CheckBattleOnMove: %v", err)
		}
		if b, _ := combatSvc.GetPlayerBattle(charID); b != nil && b.IsActive() {
			return b
		}
	}
	t.Fatal("expected battle to start")
	return nil
}

func TestMatDao_BossFilterAndRollRanges(t *testing.T) {
	rows1 := []*models.MapCreatureTemplate{
		{ID: 1, Mid: 140106, Cid: 448, Level: 38, StartRate: 0, EndRate: 99, BossFlag: 0},
		{ID: 2, Mid: 140106, Cid: 452, Level: 38, StartRate: 99, EndRate: 100, BossFlag: 2},
		{ID: 3, Mid: 140106, Cid: 999, Level: 38, StartRate: 0, EndRate: 1, BossFlag: 2},
	}
	for _, mapID := range []int{140106, 140105} {
		got := filterRandomEncounterCreatures(mapID, rows1)
		if len(got) != 2 {
			t.Fatalf("map %d filtered len=%d, want 2", mapID, len(got))
		}
		if p := pickRandomMapCreature(got, 99.0, 0); p == nil || int(p.Cid) != 452 {
			t.Fatalf("map %d roll 99.0 got %+v, want 452", mapID, p)
		}
		if p := pickRandomMapCreature(got, 98.99, 0); p == nil || int(p.Cid) != 448 {
			t.Fatalf("map %d roll 98.99 got %+v, want 448", mapID, p)
		}
	}

	rows3 := []*models.MapCreatureTemplate{
		{ID: 1, Mid: 140104, Cid: 723, Level: 80, StartRate: 0, EndRate: 96, BossFlag: 0},
		{ID: 2, Mid: 140104, Cid: 727, Level: 80, StartRate: 96, EndRate: 100, BossFlag: 2},
		{ID: 3, Mid: 140104, Cid: 452, Level: 80, StartRate: 0, EndRate: 1, BossFlag: 2},
	}
	got3 := filterRandomEncounterCreatures(140104, rows3)
	if len(got3) != 2 {
		t.Fatalf("map 140104 filtered len=%d, want 2", len(got3))
	}
	if p := pickRandomMapCreature(got3, 96.0, 0); p == nil || int(p.Cid) != 727 {
		t.Fatalf("map 140104 roll 96.0 got %+v, want 727", p)
	}
	if p := pickRandomMapCreature(got3, 95.99, 0); p == nil || int(p.Cid) != 723 {
		t.Fatalf("map 140104 roll 95.99 got %+v, want 723", p)
	}

	other := filterRandomEncounterCreatures(15, rows1)
	if len(other) != 1 || int(other[0].Cid) != 448 {
		t.Fatalf("ordinary map 15 must reject 452, got %+v", other)
	}
}

func TestMatDao_SoloAndPartyScalingExcludingAFK(t *testing.T) {
	c1 := &domainchar.Character{ID: 1, Name: "Solo100", Level: 100, MapID: 140106, CurrentHP: 5000, MaxHP: 5000}
	h1, svc1, ctx1 := setupMatDaoCombat(t, 140106, []*domainchar.Character{c1}, nil, false)
	b1 := startBattleAt(t, h1, svc1, ctx1, 1)
	if got := b1.GetParticipantsBySide(combatdomain.SideEnemy)[0].Level; got != 100 {
		t.Fatalf("solo lv100 on 140106 got enemy lv %d, want 100", got)
	}

	c2 := &domainchar.Character{ID: 2, Name: "Solo30", Level: 30, MapID: 140104, CurrentHP: 5000, MaxHP: 5000}
	h2, svc2, ctx2 := setupMatDaoCombat(t, 140104, []*domainchar.Character{c2}, nil, false)
	b2 := startBattleAt(t, h2, svc2, ctx2, 2)
	if got := b2.GetParticipantsBySide(combatdomain.SideEnemy)[0].Level; got != 30 {
		t.Fatalf("solo lv30 on 140104 got enemy lv %d, want 30", got)
	}

	p1 := &domainchar.Character{ID: 1, Name: "Lead30", Level: 30, MapID: 140106, CurrentHP: 5000, MaxHP: 5000}
	p2 := &domainchar.Character{ID: 2, Name: "Mem100", Level: 100, MapID: 140106, CurrentHP: 5000, MaxHP: 5000}
	p3 := &domainchar.Character{ID: 3, Name: "AFK160", Level: 160, MapID: 140106, CurrentHP: 5000, MaxHP: 5000}
	g := &domaingroup.Group{
		ID:       1,
		LeaderID: 1,
		Members: []domaingroup.Member{
			{CharID: 1, IsLeader: true},
			{CharID: 2},
			{CharID: 3, AFK: true},
		},
	}
	hp, svcp, ctxp := setupMatDaoCombat(t, 140106, []*domainchar.Character{p1, p2, p3}, g, false)
	bp := startBattleAt(t, hp, svcp, ctxp, 1)
	if got := bp.GetParticipantsBySide(combatdomain.SideEnemy)[0].Level; got != 100 {
		t.Fatalf("party (lead 30, mem 100, afk 160) got enemy lv %d, want 100", got)
	}

	hb, svcb, ctxb := setupMatDaoCombat(t, 140106, []*domainchar.Character{p1, p2, p3}, g, true)
	bb := startBattleAt(t, hb, svcb, ctxb, 1)
	enemyBoss := bb.GetParticipantsBySide(combatdomain.SideEnemy)[0]
	if enemyBoss.Level != 100 || enemyBoss.BossFlag != 2 {
		t.Fatalf("boss 452 got lv=%d bossFlag=%d, want 100/2", enemyBoss.Level, enemyBoss.BossFlag)
	}

	cm := &domainchar.Character{ID: 4, Name: "Norm100", Level: 100, MapID: 15, CurrentHP: 5000, MaxHP: 5000}
	hm, svcm, ctxm := setupMatDaoCombat(t, 15, []*domainchar.Character{cm}, nil, false)
	bm := startBattleAt(t, hm, svcm, ctxm, 4)
	if got := bm.GetParticipantsBySide(combatdomain.SideEnemy)[0].Level; got != 38 {
		t.Fatalf("ordinary map 15 must keep fixed enemy lv 38, got %d", got)
	}

	ck := &domainchar.Character{ID: 5, Name: "KG100", Level: 100, MapID: 516, CurrentHP: 5000, MaxHP: 5000}
	hk, svck, ctxk := setupMatDaoCombat(t, 516, []*domainchar.Character{ck}, nil, false)
	bk := startBattleAt(t, hk, svck, ctxk, 5)
	if got := bk.GetParticipantsBySide(combatdomain.SideEnemy)[0].Level; got != 38 {
		t.Fatalf("map 516 must keep fixed enemy lv 38, got %d", got)
	}
}

func TestMatDao_CreatureStatsTable(t *testing.T) {
	creatures := []*models.CreatureTemplate{
		{ID: 448, Name: "Thực Nhân Hoa Chiến Sĩ", GrowBase: 0.8, Life: 3500, AttStrength: 10, AptStrength: 1180, AttAgility: 10, AptAgility: 1370, AttStamina: 15, AptStamina: 2400, AttIntelligence: 12, AptIntelligence: 2150, AttEnergy: 18, AptEnergy: 2900},
		{ID: 452, Name: "Cự Lực Kim Cang Chiến Tướng", GrowBase: 0.8, Life: 3500, AttStrength: 100, AptStrength: 3500, AttAgility: 35, AptAgility: 2000, AttStamina: 160, AptStamina: 3500, AttIntelligence: 65, AptIntelligence: 2000, AttEnergy: 40, AptEnergy: 2000},
		{ID: 723, Name: "Mao Mao Cầu Chiến Sĩ", GrowBase: 0.8, Life: 3500, AttStrength: 10, AptStrength: 1180, AttAgility: 10, AptAgility: 1370, AttStamina: 15, AptStamina: 2400, AttIntelligence: 12, AptIntelligence: 2150, AttEnergy: 18, AptEnergy: 2900},
		{ID: 727, Name: "Mê Hồn Chiến Tướng", GrowBase: 0.8, Life: 3500, AttStrength: 100, AptStrength: 3500, AttAgility: 35, AptAgility: 2000, AttStamina: 160, AptStamina: 3500, AttIntelligence: 65, AptIntelligence: 2000, AttEnergy: 40, AptEnergy: 2000},
	}
	for _, c := range creatures {
		for _, lv := range []int{30, 60, 100, 160} {
			st := appcombat.CalculateCreatureStats(c, lv)
			t.Logf("cid=%d (%s) lv=%d HP=%d Atk=%d MAtk=%d Def=%d MDef=%d", c.ID, c.Name, lv, st.Life, st.Attack, st.MagicAttack, st.Defense, st.MagicDefense)
		}
	}
}
