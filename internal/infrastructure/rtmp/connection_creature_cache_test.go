package rtmp

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestSkillTemplateCacheTracking(t *testing.T) {
	if !IsEmbeddedSWFSkillID(7050) {
		t.Fatalf("expected skill 7050 to be marked as embedded in SWF")
	}
	if IsEmbeddedSWFSkillID(7065) {
		t.Fatalf("expected skill 7065 to be marked as non-embedded post-SWF")
	}
	if IsEmbeddedSWFSkillID(7074) {
		t.Fatalf("expected skill 7074 to be marked as non-embedded post-SWF")
	}
	if IsEmbeddedSWFSkillID(72005) {
		t.Fatalf("expected skill 72005 to be marked as non-embedded post-SWF")
	}

	conn := NewConnection(1, nil, nil, nil)
	if !conn.HasLoadedSkillTemplate(7050) {
		t.Fatalf("expected embedded skill 7050 to be treated as loaded")
	}
	if conn.HasLoadedSkillTemplate(7065) {
		t.Fatalf("expected post-SWF skill 7065 not to be loaded initially")
	}

	done := make(chan bool, 1)
	go func() {
		done <- conn.WaitForSkillTemplateLoaded(7065, 500*time.Millisecond)
	}()

	time.Sleep(20 * time.Millisecond)
	conn.MarkSkillTemplateLoaded(7065)

	if !<-done {
		t.Fatalf("expected WaitForSkillTemplateLoaded(7065) to succeed after MarkSkillTemplateLoaded")
	}
	if !conn.HasLoadedSkillTemplate(7065) {
		t.Fatalf("expected skill 7065 to be cached")
	}
}

type capturedCommand struct {
	method string
	args   []interface{}
}

type captureTransport struct {
	mu       sync.Mutex
	commands []capturedCommand
}

func (t *captureTransport) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.commands = append(t.commands, capturedCommand{method: method, args: args})
	return nil
}

func (t *captureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *captureTransport) WriteResult(ctx context.Context, txID int64, result interface{}) error {
	return nil
}

func (t *captureTransport) WriteError(ctx context.Context, txID int64, err error) error {
	return nil
}

func (t *captureTransport) Kind() string {
	return "mock"
}

func (t *captureTransport) Close() error {
	return nil
}

func TestPreloadCreatureTemplates_SilentBattleChannel(t *testing.T) {
	tr := &captureTransport{}
	conn := NewConnection(1, &mockConn{}, nil, nil)
	conn.SetTransport(tr)

	PreloadCreatureTemplates(conn, map[int]string{2331: "Kim Lan Tinh Trạch"}, 15*time.Millisecond)

	tr.mu.Lock()
	defer tr.mu.Unlock()
	if len(tr.commands) != 1 {
		t.Fatalf("expected 1 callback command, got %d", len(tr.commands))
	}
	cmd := tr.commands[0]
	if cmd.method != "onSay" {
		t.Fatalf("expected onSay callback, got %q", cmd.method)
	}
	if len(cmd.args) != 1 {
		t.Fatalf("expected 1 arg in onSay, got %d", len(cmd.args))
	}
	payload, ok := cmd.args[0].(map[string]interface{})
	if !ok {
		t.Fatalf("expected map payload in onSay, got %T", cmd.args[0])
	}
	if payload["channelId"] != 4 {
		t.Fatalf("expected channelId=4 (MSG_CHANNEL_BATTLE), got %v", payload["channelId"])
	}
	if payload["msg"] != "" {
		t.Fatalf("expected empty msg to avoid chat spam, got %v", payload["msg"])
	}
}

func TestPreloadCreatureTemplates_SkippedOnWebSocket(t *testing.T) {
	tr := &captureTransport{}
	conn := NewConnection(2, &mockConn{}, nil, nil)
	conn.SetTransport(tr)
	conn.mutex.Lock()
	conn.session.Protocol = "ws"
	conn.mutex.Unlock()

	PreloadCreatureTemplates(conn, map[int]string{2331: "Kim Lan Tinh Trạch"}, 15*time.Millisecond)

	tr.mu.Lock()
	defer tr.mu.Unlock()
	if len(tr.commands) != 0 {
		t.Fatalf("expected 0 callbacks on WebSocket H5 connection, got %d", len(tr.commands))
	}
}
