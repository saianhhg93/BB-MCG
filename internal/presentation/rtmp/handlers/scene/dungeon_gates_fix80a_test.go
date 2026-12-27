// FIX_80A Part B/C tests: block ToMovable into/across dungeon maps and lock SceneChange gates.
package scene

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap/zaptest"
)

func TestToMovable_BlocksDungeonEntryAndFloorJump(t *testing.T) {
	logger := zaptest.NewLogger(t)
	charRepo := &movementGroupCharacterRepo{
		chars: map[int64]*domainchar.Character{
			1: {ID: 1, Name: "Outsider", MapID: 9, PosX: 500, PosY: 500},
			2: {ID: 2, Name: "Insider", MapID: 500, PosX: 1000, PosY: 1000},
		},
	}
	charService := appchar.NewService(charRepo, logger)
	sceneService := appscene.NewService(charRepo, nil, nil, nil, logger)
	sm := infrartmp.NewSceneManager()
	handler := NewHandler(charService, sceneService, sm, logger)

	connOut := infrartmp.NewConnection(1, nil, nil, logger)
	connOut.SetChannelID(1)
	connOut.SetSceneInfo(9, 1)
	sm.AddToScene(1, 9, connOut)

	ctxOut := &infrartmp.RPCContext{
		Context:     context.Background(),
		ConnID:      1,
		CharacterID: "1",
		Connection:  connOut,
	}
	resp, _ := handler.ToMovable(ctxOut, []interface{}{float64(501), float64(866), float64(3516)})
	if charRepo.chars[1].MapID != 9 {
		t.Fatalf("RED: outsider ToMovable(501) moved char to map %d (resp=%+v), want map 9 unchanged", charRepo.chars[1].MapID, resp)
	}

	connIn := infrartmp.NewConnection(2, nil, nil, logger)
	connIn.SetChannelID(1)
	connIn.SetSceneInfo(500, 2)
	connIn.SetInstanceRunID(99)
	sm.AddToScene(1, 500, connIn)

	ctxIn := &infrartmp.RPCContext{
		Context:     context.Background(),
		ConnID:      2,
		CharacterID: "2",
		Connection:  connIn,
	}
	resp2, _ := handler.ToMovable(ctxIn, []interface{}{float64(501), float64(866), float64(3516)})
	if charRepo.chars[2].MapID != 500 {
		t.Fatalf("RED: insider ToMovable(501) jumped floor to map %d (resp=%+v), want map 500 unchanged", charRepo.chars[2].MapID, resp2)
	}
}
