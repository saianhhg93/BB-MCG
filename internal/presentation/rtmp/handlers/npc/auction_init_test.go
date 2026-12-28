// FIX_85 A.4 test verifying onInitViewAuctionP sends real myAuctionList for the seller.
package npc

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type stubAuctionListProvider struct {
	gotSellerID int64
	list        map[string]interface{}
}

func (s *stubAuctionListProvider) BuildMyAuctionList(_ context.Context, sellerID int64) (map[string]interface{}, error) {
	s.gotSellerID = sellerID
	return s.list, nil
}

type stubAuctionNPCGDRepo struct {
	npcs []json.RawMessage
}

func (r *stubAuctionNPCGDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *stubAuctionNPCGDRepo) GetAllByTable(_ context.Context, name string) ([]json.RawMessage, error) {
	if name == models.TableNpc {
		return r.npcs, nil
	}
	return nil, nil
}
func (r *stubAuctionNPCGDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}
func (r *stubAuctionNPCGDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *stubAuctionNPCGDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error {
	return nil
}
func (r *stubAuctionNPCGDRepo) DeleteAllByTable(_ context.Context, _ string) error { return nil }
func (r *stubAuctionNPCGDRepo) CountByTable(_ context.Context, _ string) (int, error) {
	return 0, nil
}
func (r *stubAuctionNPCGDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableNpc}, nil
}

func TestFIX85A_NpcFuncClickAuctionSendsMyAuctionList(t *testing.T) {
	gd := gamedata.NewManager(&stubAuctionNPCGDRepo{
		npcs: []json.RawMessage{json.RawMessage(`{"id":283,"name":"Quản Lý Đấu Giá","type":5,"shop_id":0}`)},
	}, zap.NewNop())
	if err := gd.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}

	var sentMethod string
	var sentData map[string]interface{}
	disp := rtmp.NewRPCDispatcher(zap.NewNop())
	conn := rtmp.NewConnection(1, nil, disp, zap.NewNop())

	h := NewHandler(nil, nil, nil, nil, nil, zap.NewNop())
	h.callbackFn = func(_ *rtmp.Connection, method string, args ...interface{}) error {
		sentMethod = method
		if len(args) > 0 {
			sentData, _ = args[0].(map[string]interface{})
		}
		return nil
	}
	h.SetGameDataManager(gd)
	prov := &stubAuctionListProvider{
		list: map[string]interface{}{
			"77": map[string]interface{}{"id": float64(77)},
		},
	}
	h.SetAuctionProvider(prov)

	rpcCtx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "42", Connection: conn}
	if _, err := h.NpcFuncClick(rpcCtx, []interface{}{float64(283)}); err != nil {
		t.Fatalf("NpcFuncClick: %v", err)
	}
	if prov.gotSellerID != 42 {
		t.Fatalf("gotSellerID = %d, want 42", prov.gotSellerID)
	}
	if sentMethod != "onInitViewAuctionP" {
		t.Fatalf("sentMethod = %q, want onInitViewAuctionP", sentMethod)
	}
	myList := sentData["myAuctionList"].(map[string]interface{})
	if _, ok := myList["77"]; !ok {
		t.Fatalf("expected listing 77 in myAuctionList, got %+v", myList)
	}
}
