// FIX_86 Part B.2 & FIX_86_R1 R4 tests verifying wild encounter flag through real combat handlers.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

func TestFIX86B_IsWildEncounterEligibleMap(t *testing.T) {
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	maps := []models.MapTemplate{
		{ID: 40, Name: "Thiên Lục Châu", T: 1},
		{ID: 525, Name: "Thành Phố Chìm", T: 1},
		{ID: 500, Name: "Kho Báu Đại Mạc", T: 1},
		{ID: 2003, Name: "Mê Huyễn Động", T: 1},
		{ID: 69, Name: "Quỷ Hút Máu", T: 1},
		{ID: 510, Name: "Lang Huyệt", T: 1},
		{ID: 99, Name: "Bản Đồ Không Phải Dã Ngoại", T: 2},
	}
	raw := make([]json.RawMessage, 0, len(maps))
	for _, m := range maps {
		b, _ := json.Marshal(m)
		raw = append(raw, b)
	}
	if err := gd.GetCache().LoadTable(models.TableMap, raw); err != nil {
		t.Fatalf("load maps: %v", err)
	}

	cases := []struct {
		mapID int
		want  bool
	}{
		{40, true},
		{525, false},
		{500, false},
		{2003, false},
		{69, false},
		{510, false},
		{99, false},
	}
	for _, tc := range cases {
		if got := isWildEncounterEligibleMap(gd, tc.mapID); got != tc.want {
			t.Fatalf("map %d: got %v want %v", tc.mapID, got, tc.want)
		}
	}
	if isWildEncounterEligibleMap(nil, 40) {
		t.Fatal("nil gameData must return false")
	}
}

func setupFIX86R4CombatHandler(t *testing.T, mapID int) (*Handler, *rtmp.RPCContext) {
	t.Helper()
	char := domainchar.NewCharacter(uuid.New(), "TetWildHero", 1, 0)
	char.ID = 88
	char.Level = 30
	char.MapID = mapID
	char.PosX = 100
	char.PosY = 100

	charRepo := &p5CombatCharRepo{c: char}
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	battleRepo := postgres.NewInMemoryBattleRepository()
	combatSvc := appcombat.NewService(battleRepo, nil, nil, charRepo, nil, &handlerTestPetRepo{}, zap.NewNop())

	gd := gamedata.NewManager(nil, zap.NewNop())
	rawMap, _ := json.Marshal(models.MapTemplate{ID: int64(mapID), Name: "Thiên Lục Châu", T: 1, SafeFlag: 0, BasicBattleRate: 1.0})
	_ = gd.GetCache().LoadTable(models.TableMap, []json.RawMessage{rawMap})
	rawCreature, _ := json.Marshal(models.CreatureTemplate{ID: 43, Name: "Độc Nhãn Ốc Đảo", UseLv: 1})
	_ = gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{rawCreature})
	rawMC, _ := json.Marshal(models.MapCreatureTemplate{ID: 1, Mid: float64(mapID), Cid: 43, Level: 10, StartRate: 0, EndRate: 100})
	_ = gd.GetCache().LoadTable(models.TableMapCreature, []json.RawMessage{rawMC})
	rawNPC, _ := json.Marshal(models.NpcTemplate{ID: 43, Name: "Độc Nhãn Ốc Đảo", PosMapID: float64(mapID), Type: 2})
	_ = gd.GetCache().LoadTable(models.TableNpc, []json.RawMessage{rawNPC})
	rawNC, _ := json.Marshal(models.NpcCreatureTemplate{ID: 1, Nid: 43, Cid: 43, Level: 10})
	_ = gd.GetCache().LoadTable(models.TableNpcCreature, []json.RawMessage{rawNC})
	combatSvc.SetGameDataManager(gd)

	h := NewHandler(combatSvc, nil, charSvc, nil, nil, nil, nil, zap.NewNop())
	h.SetGameDataManager(gd)

	conn := rtmp.NewConnection(88, nil, nil, zap.NewNop())
	conn.SetCharacter("88")
	conn.SetSceneInfo(mapID, 1)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 88, CharacterID: "88", Connection: conn}
	return h, ctx
}

func TestFIX86R4_RandomEncounterOnMap40SetsWildFlag(t *testing.T) {
	h, ctx := setupFIX86R4CombatHandler(t, 40)
	var battleFound bool
	for i := 0; i < 32; i++ {
		if _, err := h.CheckBattleOnMove(ctx, []interface{}{float64(100), float64(100)}); err != nil {
			t.Fatalf("CheckBattleOnMove err: %v", err)
		}
		if b, _ := h.combatService.GetPlayerBattle(88); b != nil && b.IsActive() {
			if !b.IsWildEncounter {
				t.Fatal("random encounter on map 40 (t=1) must set IsWildEncounter=true")
			}
			battleFound = true
			break
		}
	}
	if !battleFound {
		t.Fatal("expected random encounter battle to start on map 40")
	}
}

func TestFIX86R4_HitNpcLeavesWildFlagFalse(t *testing.T) {
	h, ctx := setupFIX86R4CombatHandler(t, 40)
	if _, err := h.HitNpc(ctx, []interface{}{float64(43)}); err != nil {
		t.Fatalf("HitNpc err: %v", err)
	}
	b, _ := h.combatService.GetPlayerBattle(88)
	if b == nil || !b.IsActive() {
		t.Fatal("expected HitNpc(43) to start an active battle")
	}
	if b.IsWildEncounter {
		t.Fatal("HitNpc battle must leave IsWildEncounter=false")
	}
}
