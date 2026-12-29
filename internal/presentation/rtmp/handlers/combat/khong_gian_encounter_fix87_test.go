// FIX_87 Part B tests: Mysterious Monster 591 on map 577 random encounters, roll range, clamping, loot, and non-wild flags.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appfestival "mcgame-server/internal/application/festival"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

func sampleMap577Creatures() []*models.MapCreatureTemplate {
	return []*models.MapCreatureTemplate{
		{ID: 1330, Mid: 577, Cid: 587, Level: 100, StartRate: 0, EndRate: 4, BossFlag: 0, Exp: -1},
		{ID: 1331, Mid: 577, Cid: 587, Level: 99, StartRate: 4, EndRate: 9, BossFlag: 0, Exp: -1},
		{ID: 1332, Mid: 577, Cid: 587, Level: 98, StartRate: 9, EndRate: 18, BossFlag: 0, Exp: -1},
		{ID: 1333, Mid: 577, Cid: 587, Level: 97, StartRate: 18, EndRate: 24, BossFlag: 0, Exp: -1},
		{ID: 1334, Mid: 577, Cid: 588, Level: 100, StartRate: 24, EndRate: 29, BossFlag: 0, Exp: -1},
		{ID: 1335, Mid: 577, Cid: 588, Level: 99, StartRate: 29, EndRate: 34, BossFlag: 0, Exp: -1},
		{ID: 1336, Mid: 577, Cid: 588, Level: 98, StartRate: 34, EndRate: 43, BossFlag: 0, Exp: -1},
		{ID: 1337, Mid: 577, Cid: 588, Level: 97, StartRate: 43, EndRate: 49, BossFlag: 0, Exp: -1},
		{ID: 1338, Mid: 577, Cid: 589, Level: 100, StartRate: 49, EndRate: 54, BossFlag: 0, Exp: -1},
		{ID: 1339, Mid: 577, Cid: 589, Level: 99, StartRate: 54, EndRate: 59, BossFlag: 0, Exp: -1},
		{ID: 1340, Mid: 577, Cid: 589, Level: 98, StartRate: 59, EndRate: 68, BossFlag: 0, Exp: -1},
		{ID: 1341, Mid: 577, Cid: 589, Level: 97, StartRate: 68, EndRate: 74, BossFlag: 0, Exp: -1},
		{ID: 1342, Mid: 577, Cid: 590, Level: 100, StartRate: 74, EndRate: 79, BossFlag: 0, Exp: -1},
		{ID: 1343, Mid: 577, Cid: 590, Level: 99, StartRate: 79, EndRate: 84, BossFlag: 0, Exp: -1},
		{ID: 1344, Mid: 577, Cid: 590, Level: 98, StartRate: 84, EndRate: 93, BossFlag: 0, Exp: -1},
		{ID: 1345, Mid: 577, Cid: 590, Level: 97, StartRate: 93, EndRate: 99, BossFlag: 0, Exp: -1},
		{ID: 1346, Mid: 577, Cid: 591, Level: 102, StartRate: 99, EndRate: 100, BossFlag: 2, Exp: 10000},
	}
}

func loadKGJSONTable(t *testing.T, gd *gamedata.Manager, table string, v interface{}) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	if err := gd.GetCache().LoadTable(table, rows); err != nil {
		t.Fatalf("load %s: %v", table, err)
	}
}

func TestKhongGian_FilterAndRollRange(t *testing.T) {
	rows577 := append(sampleMap577Creatures(), &models.MapCreatureTemplate{ID: 9999, Mid: 577, Cid: 999, Level: 100, StartRate: 0, EndRate: 1, BossFlag: 1})
	got577 := filterRandomEncounterCreatures(577, rows577)
	if len(got577) != 17 {
		t.Fatalf("map 577 filtered len = %d, want 17", len(got577))
	}
	for _, mc := range got577 {
		if int(mc.Cid) == 999 {
			t.Fatal("unrelated boss 999 must be filtered out on map 577")
		}
	}

	otherMapRows := []*models.MapCreatureTemplate{
		{ID: 1, Mid: 55, Cid: 10, Level: 50, StartRate: 0, EndRate: 90, BossFlag: 0},
		{ID: 2, Mid: 55, Cid: 591, Level: 102, StartRate: 90, EndRate: 99, BossFlag: 2},
		{ID: 3, Mid: 55, Cid: 999, Level: 100, StartRate: 99, EndRate: 100, BossFlag: 1},
	}
	gotOther := filterRandomEncounterCreatures(55, otherMapRows)
	if len(gotOther) != 1 || int(gotOther[0].Cid) != 10 {
		t.Fatalf("other map must filter out both 591 and boss 999, got %+v", gotOther)
	}

	if pick := pickRandomMapCreature(got577, 98.99, 0); pick == nil || int(pick.Cid) != 590 || int(pick.Level) != 97 {
		t.Fatalf("roll 98.99 = %+v, want cid 590 lv 97", pick)
	}
	for _, roll := range []float64{99.0, 99.99} {
		if pick := pickRandomMapCreature(got577, roll, 0); pick == nil || int(pick.Cid) != 591 {
			t.Fatalf("roll %.2f = %+v, want cid 591", roll, pick)
		}
	}
}

type kgNoopBattleLogRepo struct{}

func (kgNoopBattleLogRepo) CreateInitial(context.Context, *combatdomain.Battle) (int64, error) {
	return 1, nil
}
func (kgNoopBattleLogRepo) Save(context.Context, *combatdomain.Battle) error { return nil }
func (kgNoopBattleLogRepo) FindByID(context.Context, int64) (*combatdomain.BattleLog, error) {
	return nil, nil
}
func (kgNoopBattleLogRepo) FindByParticipant(context.Context, string, int) ([]*combatdomain.BattleLog, error) {
	return nil, nil
}
func (kgNoopBattleLogRepo) FindRecent(context.Context, int) ([]*combatdomain.BattleLog, error) {
	return nil, nil
}

func setupMap577CombatHandler(t *testing.T, mapID, playerLevel int, mapT int64, withLoot bool) (*Handler, *appcombat.Service, *rtmp.RPCContext, *appitem.Service) {
	t.Helper()
	char := domainchar.NewCharacter(uuid.New(), "KGHero", 1, 0)
	char.ID = 77
	char.Level = playerLevel
	char.MapID = mapID
	char.PosX = 100
	char.PosY = 100
	char.BagSlots = 60

	charRepo := &p5CombatCharRepo{c: char}
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	battleRepo := postgres.NewInMemoryBattleRepository()
	combatSvc := appcombat.NewService(battleRepo, kgNoopBattleLogRepo{}, nil, charRepo, nil, &handlerTestPetRepo{}, zap.NewNop())
	combatSvc.SetItemService(itemSvc)

	gd := gamedata.NewManager(nil, zap.NewNop())
	loadKGJSONTable(t, gd, models.TableMap, []models.MapTemplate{
		{ID: int64(mapID), Name: "KG", T: float64(mapT), SafeFlag: 0, BasicBattleRate: 1.0},
	})
	loadKGJSONTable(t, gd, models.TableCreature, []models.CreatureTemplate{
		{ID: 591, Name: "Quái Vật Thần Bí", UseLv: 120, Life: 3500, GrowBase: 0.8, AttAgility: 60, AttStamina: 180, AttIntelligence: 240, AttEnergy: 240},
		{ID: 832, Name: "Quái Bay", UseLv: 50, Life: 1000, GrowBase: 1.0, AttStrength: 100, AttStamina: 100},
	})
	if mapID == 577 {
		loadKGJSONTable(t, gd, models.TableMapCreature, []models.MapCreatureTemplate{
			{ID: 1346, Mid: 577, Cid: 591, Level: 102, StartRate: 0, EndRate: 100, BossFlag: 2, Exp: 10000, ExpMulti: 1},
		})
	} else {
		loadKGJSONTable(t, gd, models.TableMapCreature, []models.MapCreatureTemplate{
			{ID: 1155, Mid: float64(mapID), Cid: 832, Level: 50, StartRate: 0, EndRate: 100, BossFlag: 0, Exp: 1000, ExpMulti: 1},
		})
	}
	if withLoot {
		loadKGJSONTable(t, gd, models.TableItemTemplate, []models.ItemTemplateTemplate{
			{ID: 5683, Name: "Bảo Vật Thần Bí", StackMax: 99, Type: 29},
		})
		loadKGJSONTable(t, gd, models.TableCreatureLoot, []models.CreatureLootTemplate{
			{ID: 5849, Cid: 591, ItemID: 5683, Rate: 50000, QtyMin: 1, QtyMax: 1, Type: 29, Qid: -1},
		})
	}
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)
	combatSvc.SetGameDataManager(gd)

	cfg := appfestival.DefaultTetConfig()
	cfg.LetterCommonRate = appfestival.TetDropRateDenom
	cfg.LetterRareRate = appfestival.TetDropRateDenom
	cfg.CandyRate = appfestival.TetDropRateDenom
	combatSvc.SetTetDropConfig(cfg)
	combatSvc.SetTetDropRandFunc(func(n int) int { return 0 })

	h := NewHandler(combatSvc, nil, charSvc, nil, nil, nil, nil, zap.NewNop())
	h.SetGameDataManager(gd)
	h.SetItemService(itemSvc)

	conn := rtmp.NewConnection(77, nil, nil, zap.NewNop())
	conn.SetCharacter("77")
	conn.SetSceneInfo(mapID, 1)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 77, CharacterID: "77", Connection: conn}
	return h, combatSvc, ctx, itemSvc
}

func TestKhongGian_MysteriousMonsterClampAndBossFlag(t *testing.T) {
	for _, tc := range []struct {
		playerLv int
		wantLv   int
	}{
		{playerLv: 50, wantLv: 55},
		{playerLv: 100, wantLv: 102},
	} {
		h, combatSvc, ctx, _ := setupMap577CombatHandler(t, 577, tc.playerLv, -1, false)
		var b *combatdomain.Battle
		for i := 0; i < 32; i++ {
			if _, err := h.CheckBattleOnMove(ctx, []interface{}{float64(100), float64(100)}); err != nil {
				t.Fatalf("CheckBattleOnMove err: %v", err)
			}
			if cur, _ := combatSvc.GetPlayerBattle(77); cur != nil && cur.IsActive() {
				b = cur
				break
			}
		}
		if b == nil {
			t.Fatalf("lv %d: expected battle with 591 to start", tc.playerLv)
		}
		enemies := b.GetParticipantsBySide(combatdomain.SideEnemy)
		if len(enemies) == 0 || int(enemies[0].EntityID) != 591 {
			t.Fatalf("lv %d: expected enemy 591, got %+v", tc.playerLv, enemies)
		}
		if enemies[0].Level != tc.wantLv || enemies[0].BossFlag != 2 {
			t.Fatalf("lv %d: enemy 591 level=%d bossFlag=%d, want level=%d bossFlag=2", tc.playerLv, enemies[0].Level, enemies[0].BossFlag, tc.wantLv)
		}
	}
}

func TestKhongGian_MysteriousMonsterExpAndLoot(t *testing.T) {
	h, combatSvc, ctx, itemSvc := setupMap577CombatHandler(t, 577, 100, -1, true)
	var b *combatdomain.Battle
	for i := 0; i < 32; i++ {
		if _, err := h.CheckBattleOnMove(ctx, []interface{}{float64(100), float64(100)}); err != nil {
			t.Fatalf("CheckBattleOnMove err: %v", err)
		}
		if cur, _ := combatSvc.GetPlayerBattle(77); cur != nil && cur.IsActive() {
			b = cur
			break
		}
	}
	if b == nil {
		t.Fatal("expected battle with 591 to start")
	}
	for _, enemy := range b.GetParticipantsBySide(combatdomain.SideEnemy) {
		enemy.CurrentHP = 0
		enemy.IsAlive = false
	}
	res := combatSvc.EndBattle(context.Background(), b, combatdomain.SidePlayer)
	if res == nil || res.ExpReward <= 0 {
		t.Fatalf("expected positive EXP reward from 591, got %+v", res)
	}
	items, err := itemSvc.GetInventory(context.Background(), 77)
	if err != nil {
		t.Fatal(err)
	}
	found5683 := false
	for _, it := range items {
		if it != nil && it.TemplateID == 5683 {
			found5683 = true
		}
		if it != nil && ((it.TemplateID >= 1161 && it.TemplateID <= 1164) || it.TemplateID == 1288) {
			t.Fatalf("unexpected Tet drop %d on map 577", it.TemplateID)
		}
	}
	if !found5683 {
		t.Fatalf("expected loot item 5683 from 591, got %+v", items)
	}
}

func TestKhongGian_NotWildEncounterNoTetDrops(t *testing.T) {
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	loadKGJSONTable(t, gd, models.TableMap, []models.MapTemplate{
		{ID: 516, Name: "KG1", T: 1},
		{ID: 577, Name: "KG2", T: 1},
	})
	for _, mapID := range []int{516, 577} {
		if isWildEncounterEligibleMap(gd, mapID) {
			t.Fatalf("map %d must not be eligible for wild encounters", mapID)
		}
		h, combatSvc, ctx, itemSvc := setupMap577CombatHandler(t, mapID, 80, 1, false)
		var b *combatdomain.Battle
		for i := 0; i < 32; i++ {
			if _, err := h.CheckBattleOnMove(ctx, []interface{}{float64(100), float64(100)}); err != nil {
				t.Fatalf("CheckBattleOnMove err: %v", err)
			}
			if cur, _ := combatSvc.GetPlayerBattle(77); cur != nil && cur.IsActive() {
				b = cur
				break
			}
		}
		if b == nil {
			t.Fatalf("map %d: expected battle to start", mapID)
		}
		if b.IsWildEncounter {
			t.Fatalf("map %d: battle.IsWildEncounter must be false", mapID)
		}
		for _, enemy := range b.GetParticipantsBySide(combatdomain.SideEnemy) {
			enemy.CurrentHP = 0
			enemy.IsAlive = false
		}
		combatSvc.EndBattle(context.Background(), b, combatdomain.SidePlayer)
		items, _ := itemSvc.GetInventory(context.Background(), 77)
		for _, it := range items {
			if it != nil && ((it.TemplateID >= 1161 && it.TemplateID <= 1164) || it.TemplateID == 1288) {
				t.Fatalf("map %d dropped Tet item %d", mapID, it.TemplateID)
			}
		}
	}
}
