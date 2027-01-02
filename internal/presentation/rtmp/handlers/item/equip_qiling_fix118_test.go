// FIX_118 Part D handler tests: getQiLingProp/getChongZhuProp always reply AMF0 null when no valid data exists, and refusals unlock buttons.
package item

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	rtmpmsg "mcgame-server/pkg/rtmp/message"

	"github.com/yutopp/go-amf0"
	"go.uber.org/zap"
)

type fix118ResultTransport struct {
	kind    string
	results []struct {
		txID   int64
		result interface{}
	}
	notifies []string
}

func (f *fix118ResultTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	if method == "onSystemMidMsgOrNote" && len(args) > 0 {
		if s, ok := args[0].(string); ok {
			f.notifies = append(f.notifies, s)
		}
	}
	return nil
}

func (f *fix118ResultTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return f.WriteCommand(ctx, method, args)
}

func (f *fix118ResultTransport) WriteResult(_ context.Context, txID int64, result interface{}) error {
	f.results = append(f.results, struct {
		txID   int64
		result interface{}
	}{txID: txID, result: result})
	return nil
}

func (f *fix118ResultTransport) WriteError(context.Context, int64, error) error {
	return nil
}

func (f *fix118ResultTransport) Kind() string { return f.kind }
func (f *fix118ResultTransport) Close() error { return nil }

func TestFIX118_QiLingUnprayedSendsNullResult(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		char := &domainchar.Character{ID: 1, Name: "QL", Level: 160}
		unprayed := &domainitem.Item{
			ID: 500, CharacterID: 1, TemplateID: 900, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1, Properties: map[string]interface{}{},
		}
		corrupt := &domainitem.Item{
			ID: 501, CharacterID: 1, TemplateID: 900, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1, Properties: map[string]interface{}{"flag2": "{bad-json"},
		}
		partial := &domainitem.Item{
			ID: 502, CharacterID: 1, TemplateID: 900, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 1, Properties: map[string]interface{}{"flag2": `{"0":{"t":1,"v":100,"max":3000}}`},
		}
		repo := memrepo.NewItems(unprayed, corrupt, partial)
		h, _ := buildItemTestHandlerWithRepo(t, char, repo)

		rawEq, _ := json.Marshal(map[string]interface{}{
			"id": 900, "name": "Blade160", "kind": 1, "type": 100, "req_level": 160,
		})
		_ = h.gameData.GetCache().LoadTable("TBL_EQUIPT_TEMPLATE", []json.RawMessage{rawEq})

		dispatcher := infrartmp.NewRPCDispatcher(zap.NewNop())
		h.RegisterHandlers(dispatcher)
		dispatcher.Register("returnsNil", func(_ *infrartmp.RPCContext, _ []interface{}) (interface{}, error) {
			return nil, nil
		})

		conn := infrartmp.NewConnection(1, nil, dispatcher, zap.NewNop())
		conn.SetCharacter("1")
		tr := &fix118ResultTransport{kind: protocol}
		conn.SetTransport(tr)

		argCases := []struct {
			name string
			args []interface{}
		}{
			{"unprayed", []interface{}{float64(unprayed.ID)}},
			{"corrupt_flag2", []interface{}{float64(corrupt.ID)}},
			{"partial_flag2", []interface{}{float64(partial.ID)}},
			{"missing_item", []interface{}{float64(99999)}},
			{"bad_arg", []interface{}{"oops"}},
			{"no_args", nil},
		}

		for _, method := range []string{"getQiLingProp", "getChongZhuProp"} {
			for _, tc := range argCases {
				before := len(tr.results)
				var body bytes.Buffer
				enc := amf0.NewEncoder(&body)
				_ = enc.Encode(nil)
				for _, a := range tc.args {
					_ = enc.Encode(a)
				}
				cmd := &rtmpmsg.CommandMessage{
					CommandName:   method,
					TransactionID: int64(10 + before),
					Encoding:      rtmpmsg.EncodingTypeAMF0,
					Body:          bytes.NewReader(body.Bytes()),
				}
				if err := conn.OnUnknownCommandMessage(0, cmd); err != nil {
					t.Fatalf("%s/%s error: %v", method, tc.name, err)
				}
				if len(tr.results) != before+1 {
					t.Fatalf("%s/%s (%s): expected 1 _result, got %d", method, tc.name, protocol, len(tr.results)-before)
				}
				if tr.results[before].result != nil {
					t.Fatalf("%s/%s (%s): expected AMF0 null result, got %#v", method, tc.name, protocol, tr.results[before].result)
				}
			}
		}

		beforeNil := len(tr.results)
		_ = conn.OnUnknownCommandMessage(0, &rtmpmsg.CommandMessage{
			CommandName:   "returnsNil",
			TransactionID: 99,
			Encoding:      rtmpmsg.EncodingTypeAMF0,
			DecodedArgs:   []interface{}{nil},
		})
		if len(tr.results) != beforeNil {
			t.Fatalf("ordinary nil handler should send 0 _result frames, got %d", len(tr.results)-beforeNil)
		}
	})
}

func TestFIX118_QiLingAndChongZhuRefusalUnlocksButton(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		char := &domainchar.Character{ID: 1, Name: "QL", Level: 160}
		eq := &domainitem.Item{
			ID: 500, CharacterID: 1, TemplateID: 900, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1, Properties: map[string]interface{}{},
		}
		repo := memrepo.NewItems(eq)
		h, ctx := buildItemTestHandlerWithRepo(t, char, repo)
		tr := &fix118ResultTransport{kind: protocol}
		ctx.Connection.SetTransport(tr)
		h.sendCallbackFn = nil

		rawEq, _ := json.Marshal(map[string]interface{}{
			"id": 900, "name": "Blade160", "kind": 1, "type": 100, "req_level": 160,
		})
		_ = h.gameData.GetCache().LoadTable("TBL_EQUIPT_TEMPLATE", []json.RawMessage{rawEq})

		resQL, err := h.UpdateQiLingProp(ctx, []interface{}{float64(eq.ID), ""})
		if err != nil || resQL != true {
			t.Fatalf("UpdateQiLingProp refusal = (%#v, %v), want (true, nil)", resQL, err)
		}
		resCZ, err := h.UpdateChongZhu(ctx, []interface{}{float64(eq.ID), "lock", "", "", ""})
		if err != nil || resCZ != true {
			t.Fatalf("UpdateChongZhu refusal = (%#v, %v), want (true, nil)", resCZ, err)
		}
		if len(tr.notifies) < 2 {
			t.Fatalf("expected refusal notifications, got %v", tr.notifies)
		}
	})
}
