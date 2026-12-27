// FIX_27 regression tests for dxdGetIn registration/transport (ID 17) and initNineFloorPanel split-store (ID 13).
package instance

import (
	"context"
	"testing"

	appinstance "mcgame-server/internal/application/instance"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestDXDGetInGateAndSceneEnterFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		c := domainchar.NewCharacter(uuid.New(), "DXDHero", 1, 0)
		c.ID, c.Level, c.MoneyBind = 88, 120, 500000
		charRepo := &instHandlerCharRepo{c: c}
		featRepo := &instHandlerFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
		svc := appinstance.NewService(featRepo, charRepo, nil, zap.NewNop())
		h := NewHandler(svc, charRepo, rtmp.NewSceneManager(), nil)
		tr := &instHandlerTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(9, c.ID)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "88", Connection: conn}

		res, err := h.DXDGetIn(ctx, nil)
		if err != nil || res != false {
			t.Fatalf("ws=%v unregistered DXDGetIn got res=%v err=%v", ws, res, err)
		}
		if _, ok := tr.findCmd("onSceneEnter"); ok {
			t.Fatalf("ws=%v unregistered DXDGetIn must not send onSceneEnter", ws)
		}

		tr.reset()
		_, _ = h.DXDRegister(ctx, []interface{}{float64(88), true})
		res, err = h.DXDGetIn(ctx, nil)
		if err != nil || res != true {
			t.Fatalf("ws=%v registered DXDGetIn got res=%v err=%v", ws, res, err)
		}
		if _, bad := tr.findCmd("onChangeScene"); bad {
			t.Fatalf("ws=%v DXDGetIn must not send onChangeScene", ws)
		}
		cmd, ok := tr.findCmd("onSceneEnter")
		if !ok || len(cmd.args) == 0 || cmd.args[0] != appinstance.DXDMapID {
			t.Fatalf("ws=%v DXDGetIn expected onSceneEnter(%d), got %+v", ws, appinstance.DXDMapID, cmd)
		}
	}
}

func TestInitNineFloorPanelReadsFeatureNineFloor(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "NineHero", 1, 0)
	c.ID, c.Level = 77, 135
	charRepo := &instHandlerCharRepo{c: c}
	featRepo := &instHandlerFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := appinstance.NewService(featRepo, charRepo, nil, zap.NewNop())
	h := NewHandler(svc, charRepo, rtmp.NewSceneManager(), nil)
	tr := &instHandlerTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetSceneInfo(9, c.ID)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "77", Connection: conn}

	_, _ = h.AttachThisFloorBoss(ctx, []interface{}{float64(1)})
	if featRepo.states[domainfeature.FeatureNineFloor] != nil {
		t.Fatalf("AttachThisFloorBoss without battle win must not mutate FeatureNineFloor")
	}

	featRepo.states[domainfeature.FeatureNineFloor] = &domainfeature.CharacterFeatureState{
		CharacterID: c.ID,
		FeatureKey:  domainfeature.FeatureNineFloor,
		State:       map[string]interface{}{"v": 2, "day": gametime.DayKey(gametime.Now()), "f": 2, "claimed": 0, "digits": "12"},
	}
	res, err := h.InitNineFloorPanel(ctx, nil)
	if err != nil {
		t.Fatalf("InitNineFloorPanel err=%v", err)
	}
	payload := res.(map[string]interface{})
	if payload["f"] != 2 {
		t.Fatalf("InitNineFloorPanel f=%v, want 2", payload["f"])
	}
	df, ok := payload["df"].(map[string]interface{})
	if !ok || df["2"] != "12" {
		t.Fatalf("InitNineFloorPanel df=%#v, want digits=12", payload["df"])
	}
}
