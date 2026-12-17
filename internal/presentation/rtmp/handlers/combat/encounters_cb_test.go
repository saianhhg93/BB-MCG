// Unit tests verifying CheckBattle (cb) registration, LongBuff 1203 gating, and repel buff 313 handling.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type stubCombatBuffLister struct {
	buffs []*domainbuff.Buff
}

func (s *stubCombatBuffLister) ListActive(_ context.Context, _ int64) ([]*domainbuff.Buff, error) {
	return s.buffs, nil
}

func setupCombatCBHandler(t *testing.T, safeFlag float64) (*Handler, *rtmp.RPCDispatcher, *rtmp.Connection) {
	t.Helper()
	char := domainchar.NewCharacter(uuid.New(), "StandingHero", 1, 0)
	char.ID = 77
	char.Level = 10
	char.MapID = 3
	char.PosX = 120
	char.PosY = 240

	charRepo := &p5CombatCharRepo{c: char}
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	battleRepo := postgres.NewInMemoryBattleRepository()
	combatSvc := appcombat.NewService(battleRepo, nil, nil, charRepo, nil, &handlerTestPetRepo{}, zap.NewNop())

	gd := gamedata.NewManager(nil, zap.NewNop())
	rawMap, err := json.Marshal(models.MapTemplate{ID: 3, SafeFlag: safeFlag, BasicBattleRate: 1.0})
	if err != nil {
		t.Fatalf("marshal map template: %v", err)
	}
	if err := gd.GetCache().LoadTable(models.TableMap, []json.RawMessage{rawMap}); err != nil {
		t.Fatalf("load map table: %v", err)
	}
	rawCreature, err := json.Marshal(models.CreatureTemplate{ID: 4, Name: "WildSlime"})
	if err != nil {
		t.Fatalf("marshal creature template: %v", err)
	}
	if err := gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{rawCreature}); err != nil {
		t.Fatalf("load creature table: %v", err)
	}
	rawMC, err := json.Marshal(models.MapCreatureTemplate{ID: 1, Mid: 3, Cid: 4, Level: 3, StartRate: 0, EndRate: 100})
	if err != nil {
		t.Fatalf("marshal map creature template: %v", err)
	}
	if err := gd.GetCache().LoadTable(models.TableMapCreature, []json.RawMessage{rawMC}); err != nil {
		t.Fatalf("load map creature table: %v", err)
	}

	h := NewHandler(combatSvc, nil, charSvc, nil, nil, nil, nil, zap.NewNop())
	h.SetGameDataManager(gd)

	d := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)

	conn := rtmp.NewConnection(99, nil, d, zap.NewNop())
	conn.SetCharacter("77")
	conn.SetSceneInfo(3, 1)
	return h, d, conn
}

func TestCheckBattleCBRequiresBuff1203AndRespectsRepel313(t *testing.T) {
	h, d, conn := setupCombatCBHandler(t, 0)

	res, err := d.Dispatch(conn, "cb", nil)
	if err != nil || res != nil {
		t.Fatalf("Dispatch(cb) without buffService expected (nil, nil), got (%#v, %v)", res, err)
	}
	if b, _ := h.combatService.GetPlayerBattle(77); b != nil {
		t.Fatalf("expected no battle when buffService is nil")
	}

	buffs := &stubCombatBuffLister{}
	h.SetBuffService(buffs)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "77", Connection: conn}

	if res, err := h.CheckBattle(ctx, nil); err != nil || res != nil {
		t.Fatalf("CheckBattle without buff 1203 expected (nil, nil), got (%#v, %v)", res, err)
	}
	if b, _ := h.combatService.GetPlayerBattle(77); b != nil {
		t.Fatalf("expected no battle without buff 1203")
	}

	buffs.buffs = []*domainbuff.Buff{
		{CharacterID: 77, BuffID: meetBattleOnStillBuffID},
		{CharacterID: 77, BuffID: noEncounterBuffID},
	}
	if res, err := h.CheckBattle(ctx, nil); err != nil || res != nil {
		t.Fatalf("CheckBattle with repel buff 313 expected (nil, nil), got (%#v, %v)", res, err)
	}
	if b, _ := h.combatService.GetPlayerBattle(77); b != nil {
		t.Fatalf("expected no battle when repel buff 313 is active")
	}

	buffs.buffs = []*domainbuff.Buff{
		{CharacterID: 77, BuffID: meetBattleOnStillBuffID},
	}
	var bReady bool
	for i := 0; i < 32; i++ {
		if res, err := h.CheckBattle(ctx, nil); err != nil || res != nil {
			t.Fatalf("CheckBattle with buff 1203 expected (nil, nil), got (%#v, %v)", res, err)
		}
		if b, _ := h.combatService.GetPlayerBattle(77); b != nil && b.IsActive() {
			bReady = true
			break
		}
	}
	if !bReady {
		t.Fatalf("expected active battle when buff 1203 is present")
	}
}
