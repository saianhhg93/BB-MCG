// Open-sourced by BaoLT

package auth

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type lineInfoCaptureTransport struct {
	callbacks []string
}

func (t *lineInfoCaptureTransport) WriteCommand(_ context.Context, name string, _ []interface{}) error {
	t.callbacks = append(t.callbacks, name)
	return nil
}

func (t *lineInfoCaptureTransport) WriteCommandSync(_ context.Context, name string, _ []interface{}) error {
	t.callbacks = append(t.callbacks, name)
	return nil
}

func (t *lineInfoCaptureTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error {
	return nil
}

func (t *lineInfoCaptureTransport) WriteError(_ context.Context, _ int64, _ error) error {
	return nil
}

func (t *lineInfoCaptureTransport) Kind() string { return "rtmp" }
func (t *lineInfoCaptureTransport) Close() error { return nil }

type stubLineListProvider struct {
	lines []map[string]interface{}
}

func (s *stubLineListProvider) GetLineList(_ context.Context) ([]map[string]interface{}, error) {
	return s.lines, nil
}

func TestGetLineInfoDoesNotSendOnIcl(t *testing.T) {
	accountID := uuid.New()
	charRepo := &authTestCharacterRepo{
		char: &domainchar.Character{ID: 1, AccountID: accountID, Name: "Hero"},
	}
	charService := appchar.NewService(charRepo, zap.NewNop())
	h := NewHandler(nil, charService, nil, nil, nil, nil, nil, zap.NewNop())
	h.SetLineListProvider(&stubLineListProvider{
		lines: []map[string]interface{}{
			{"id": 0, "name": "Channel 1"},
		},
	})

	transport := &lineInfoCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, rtmp.NewRPCDispatcher(zap.NewNop()), zap.NewNop())
	conn.SetTransport(transport)

	ctx := &rtmp.RPCContext{
		Context:    context.Background(),
		ConnID:     1,
		AccountID:  accountID.String(),
		Connection: conn,
	}

	res, err := h.GetLineInfo(ctx, nil)
	if err != nil {
		t.Fatalf("GetLineInfo returned error: %v", err)
	}
	lines, ok := res.([]map[string]interface{})
	if !ok || len(lines) != 1 {
		t.Fatalf("expected 1 line, got %#v", res)
	}
	for _, cb := range transport.callbacks {
		if cb == "onIcl" {
			t.Fatalf("GetLineInfo must not emit onIcl on global connection, got callbacks=%v", transport.callbacks)
		}
	}
}
