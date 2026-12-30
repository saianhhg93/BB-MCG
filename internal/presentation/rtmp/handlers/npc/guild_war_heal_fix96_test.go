// The healer of Bang Hội Chiến works for free on the field only; called from anywhere else it charges like every other healer.
package npc

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestFix96_FreeHealingOnTheFieldOnly(t *testing.T) {
	data := gamedata.NewManager(nil, zap.NewNop())
	healer := &models.NpcTemplate{ID: 388, Name: "Y Si", PosMapID: 54, Type: float64(creature.NPCTypeHeal)}
	other := &models.NpcTemplate{ID: 430, Name: "Bac Si", PosMapID: 2, Type: float64(creature.NPCTypeHeal)}
	envoy := &models.NpcTemplate{ID: 47, Name: "Su Gia", PosMapID: 9, Type: 1}
	guide := &models.NpcTemplate{ID: 2071, Name: "Ao Canh", PosMapID: 9, Type: 1}
	gate := &models.NpcTemplate{ID: 1523, Name: "Dich Chuyen", PosMapID: 60, Type: 1}
	if err := data.GetCache().LoadTable(models.TableNpc, []json.RawMessage{mustNPCJSON(t, healer), mustNPCJSON(t, other), mustNPCJSON(t, envoy), mustNPCJSON(t, guide), mustNPCJSON(t, gate)}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		npcID, mapID int
		free         bool
	}{{388, 54, true}, {388, 9, false}, {430, 54, false}, {47, 101, true}, {47, 9, false}, {388, 101, false}, {2071, 540, true}, {2071, 9, false}, {1523, 60, true}, {1523, 9, false}} {
		char := &domainchar.Character{ID: 1, Level: 100, CurrentHP: 0, MaxHP: 5000, MaxMP: 80, MoneyBind: 1_000_000}
		h := NewHandler(nil, appchar.NewService(&npcHealCharacterRepo{char: char}, zap.NewNop()), nil, nil, nil, zap.NewNop())
		h.SetGameDataManager(data)
		conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
		conn.SetCharacter("1")
		conn.SetSceneInfo(c.mapID, 1)
		if err := h.HealFree(context.Background(), conn, c.npcID); err != nil {
			t.Fatal(err)
		}
		if char.CurrentHP <= 0 || (char.MoneyBind == 1_000_000) != c.free {
			t.Fatalf("npc %d on map %d: hp %d, money %d", c.npcID, c.mapID, char.CurrentHP, char.MoneyBind)
		}
	}
}
