// FIX_45: the summon stone battle starts against creature 591, scales to the player and refuses a second one.
package npc

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func TestFix45_SummonBattle(t *testing.T) {
	data := gamedata.NewManager(nil, zap.NewNop())
	beast := &models.CreatureTemplate{ID: 591, Name: "Quái Vật Thần Bí", UseLv: 120, Life: 3500, GrowBase: 0.8,
		AttStamina: 180, AttEnergy: 240, AttIntelligence: 240, AptStamina: 2400, AptEnergy: 2300, AptIntelligence: 2300, PropHit: 5, PropSpeed: 30}
	if err := data.GetCache().LoadTable(models.TableCreature, []json.RawMessage{mustQuestBattleJSON(t, beast)}); err != nil {
		t.Fatal(err)
	}
	battles := newQuestBattleRepo()
	combat := appcombat.NewService(battles, nil, nil, &questBattleCharacterRepo{char: newLoopBossClickTestCharacter()}, nil, &questBattlePetRepo{}, zap.NewNop())
	combat.SetGameDataManager(data)
	h := NewHandler(nil, nil, nil, infrartmp.NewSceneManager(), nil, zap.NewNop())
	h.SetGameDataManager(data)
	h.SetCombatService(combat)
	conn := infrartmp.NewConnection(1, &questBattleStubNetConn{}, nil, zap.NewNop())
	conn.SetSceneInfo(3, 1)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn, ConnID: 1}

	if err := h.StartSummonBattle(ctx, 1, 404); err == nil || len(battles.battles) != 0 {
		t.Fatalf("unknown creature: err %v, %d battles", err, len(battles.battles))
	}
	if err := h.StartSummonBattle(ctx, 1, 591); err != nil {
		t.Fatal(err)
	}
	battle, err := battles.GetByParticipant("1")
	if err != nil || conn.GetBattleID() != battle.ID {
		t.Fatalf("battle not attached: %v", err)
	}
	found := false
	for _, p := range battle.Participants {
		if p.Side == domaincombat.SideEnemy {
			found = p.EntityID == 591 && p.Level <= 25
		}
	}
	if !found {
		t.Fatal("creature 591 is missing or not scaled to the player")
	}
	if err := h.StartSummonBattle(ctx, 1, 591); !errors.Is(err, pkgerrors.ErrInBattle) {
		t.Fatalf("second battle: %v", err)
	}
}
