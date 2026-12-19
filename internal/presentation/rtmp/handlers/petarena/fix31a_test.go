// FIX_31A tests verifying PetArena Activity RPC registration, friendly errors, and AMF0 encoding.
package petarena

import (
	"bytes"
	"context"
	"testing"

	apppetarena "mcgame-server/internal/application/petarena"
	domainchar "mcgame-server/internal/domain/character"
	domainarena "mcgame-server/internal/domain/petarena"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"github.com/yutopp/go-amf0"
	"go.uber.org/zap"
)

type paFix31ARepo struct {
	paFix27Repo
}

func (r *paFix31ARepo) GetTopRankings(context.Context, int, int, int) ([]*domainarena.ArenaRanking, error) {
	return nil, nil
}
func (r *paFix31ARepo) GetRank(context.Context, int64, int) (int, error) {
	return 1, nil
}
func (r *paFix31ARepo) ListEntries(context.Context, int, int) ([]*domainarena.Entry, error) {
	return nil, nil
}
func (r *paFix31ARepo) GetReward(context.Context, int64, int) (*domainarena.ArenaReward, error) {
	return nil, pkgerrors.ErrNotFound
}

func assertAMF0Encodable(t *testing.T, label string, v interface{}) {
	t.Helper()
	var buf bytes.Buffer
	if err := amf0.NewEncoder(&buf).Encode(v); err != nil {
		t.Fatalf("%s failed AMF0 encode: %v", label, err)
	}
}

func TestPetArenaFix31A_ActivityRPCsErrorsAndAMF0(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "PetTester", 1, 0)
	c.ID = 77
	svc := apppetarena.NewService(&paFix31ARepo{}, nil, zap.NewNop())
	svc.SetCharacterRepository(&dualEmitCharRepo{char: c})
	h := NewHandler(svc, zap.NewNop())

	dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(dispatcher)

	regConn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	regConn.SetCharacter("77")
	regConn.SetTransport(&paFix27Transport{})
	for _, rpc := range []string{
		"getPetArenaRankActivity",
		"getPetRankAwardActivity",
		"getPetArenaSysMsgActivity",
		"getPetArenaConfActivity",
		"getLastPetArenaRankActivity",
	} {
		if _, err := dispatcher.Dispatch(regConn, rpc, nil); err != nil {
			t.Fatalf("RPC %s dispatch failed: %v", rpc, err)
		}
	}

	for _, ws := range []bool{false, true} {
		tr := &paFix27Transport{}
		conn := rtmp.NewConnection(2, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		conn.SetCharacter("77")
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 2, CharacterID: "77", Connection: conn}

		d1, err := h.GetPetArenaData(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetPetArenaData err=%v", ws, err)
		}
		assertAMF0Encodable(t, "GetPetArenaData", d1)

		d2, err := h.GetPetArenaDataActivity(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetPetArenaDataActivity err=%v", ws, err)
		}
		assertAMF0Encodable(t, "GetPetArenaDataActivity", d2)

		info, err := h.GetPetArenaActivityInfo(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetPetArenaActivityInfo err=%v", ws, err)
		}
		assertAMF0Encodable(t, "GetPetArenaActivityInfo", info)

		r1, err := h.GetPetArenaRank(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetPetArenaRank err=%v", ws, err)
		}
		assertAMF0Encodable(t, "GetPetArenaRank", r1)

		r2, err := h.GetPetArenaRankActivity(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetPetArenaRankActivity err=%v", ws, err)
		}
		assertAMF0Encodable(t, "GetPetArenaRankActivity", r2)
		if _, ok := tr.find("onPetArenaRankActivity"); !ok {
			t.Fatalf("ws=%v expected onPetArenaRankActivity callback", ws)
		}

		sysMsg, err := h.GetPetArenaSysMsg(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetPetArenaSysMsg err=%v", ws, err)
		}
		assertAMF0Encodable(t, "GetPetArenaSysMsg", sysMsg)

		aw, err := h.GetPetRankAwardActivity(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetPetRankAwardActivity err=%v", ws, err)
		}
		if _, isRPCErr := aw.(*rtmp.RPCResponse); isRPCErr {
			t.Fatalf("ws=%v GetPetRankAwardActivity must not return ErrorToResponse on missing reward", ws)
		}
		if _, ok := tr.find("onSystemMidMsg"); !ok {
			t.Fatalf("ws=%v expected friendly onSystemMidMsg on missing reward", ws)
		}

		fRes, err := h.PetArenaFight(ctx, []interface{}{float64(999)})
		if err != nil {
			t.Fatalf("ws=%v PetArenaFight err=%v", ws, err)
		}
		if _, isRPCErr := fRes.(*rtmp.RPCResponse); isRPCErr {
			t.Fatalf("ws=%v PetArenaFight must not return ErrorToResponse on invalid input", ws)
		}

		if ev, ok := tr.find("onGetEnemies"); !ok || ev.args[0] != nil {
			t.Fatalf("ws=%v expected untyped nil onGetEnemies when unregistered, got ok=%v args=%#v", ws, ok, ev.args)
		}
	}
}
