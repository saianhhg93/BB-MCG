// FIX_80A Part A tests: instance isolation, instance 0 baseline parity, and leave-hook semantics.
package rtmp

import (
	"context"
	"reflect"
	"sort"
	"sync"
	"testing"
)

type spyTransport struct {
	mu       sync.Mutex
	messages []spyMsg
}

type spyMsg struct {
	callback string
	args     []any
}

func (s *spyTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]any, len(args))
	copy(cp, args)
	s.messages = append(s.messages, spyMsg{callback: method, args: cp})
	return nil
}

func (s *spyTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return s.WriteCommand(ctx, method, args)
}

func (s *spyTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error { return nil }
func (s *spyTransport) WriteError(_ context.Context, _ int64, _ error) error        { return nil }
func (s *spyTransport) Kind() string                                                { return "spy" }
func (s *spyTransport) Close() error                                                { return nil }

func newTestConn(id uint32, channelID, mapID int, charID, instanceID int64) (*Connection, *spyTransport) {
	conn := NewConnection(id, nil, nil, nil)
	st := &spyTransport{}
	conn.SetTransport(st)
	conn.SetChannelID(channelID)
	conn.SetSceneInfo(mapID, charID)
	conn.SetInstanceRunID(instanceID)
	return conn, st
}

func connIDs(conns []*Connection) []uint32 {
	out := make([]uint32, 0, len(conns))
	for _, c := range conns {
		out = append(out, c.ID)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func TestSceneManager_IsolatesPartiesOnSameChannelAndMap(t *testing.T) {
	sm := NewSceneManager()
	c1, s1 := newTestConn(1, 1, 500, 101, 10)
	c2, s2 := newTestConn(2, 1, 500, 102, 10)
	c3, s3 := newTestConn(3, 1, 500, 201, 20)
	c4, s4 := newTestConn(4, 1, 500, 202, 20)
	cTown, sTown := newTestConn(5, 1, 500, 301, 0)

	sm.AddToScene(1, 500, c1)
	sm.AddToScene(1, 500, c2)
	sm.AddToScene(1, 500, c3)
	sm.AddToScene(1, 500, c4)
	sm.AddToScene(1, 500, cTown)

	ids10 := sm.GetSceneCharacterIDs(1, 500, 10)
	if _, ok := ids10[101]; !ok {
		t.Fatalf("expected char 101 in run 10")
	}
	if _, ok := ids10[102]; !ok {
		t.Fatalf("expected char 102 in run 10")
	}
	if _, ok := ids10[201]; ok {
		t.Fatalf("run 10 must not see char 201 from run 20")
	}
	if _, ok := ids10[301]; ok {
		t.Fatalf("run 10 must not see char 301 from instance 0")
	}

	sm.BroadcastToScene(1, 500, c1.ID, "onCR", map[string]any{"id": 101})
	if len(s2.messages) != 1 || s2.messages[0].callback != "onCR" {
		t.Fatalf("expected run 10 peer c2 to receive onCR, got %+v", s2.messages)
	}
	if len(s1.messages) != 0 || len(s3.messages) != 0 || len(s4.messages) != 0 || len(sTown.messages) != 0 {
		t.Fatalf("movement leaked across instances: s1=%d s3=%d s4=%d town=%d", len(s1.messages), len(s3.messages), len(s4.messages), len(sTown.messages))
	}

	sm.BroadcastToSceneInstance(1, 500, 10, 0, "onSay", map[string]any{"msg": "hi"})
	if len(s1.messages) != 1 || len(s2.messages) != 2 {
		t.Fatalf("expected run 10 chat to reach both c1 and c2: s1=%d s2=%d", len(s1.messages), len(s2.messages))
	}
	if len(s3.messages) != 0 || len(s4.messages) != 0 || len(sTown.messages) != 0 {
		t.Fatalf("local chat leaked across instances: s3=%d s4=%d town=%d", len(s3.messages), len(s4.messages), len(sTown.messages))
	}

	sm.RemoveFromScene(1, 500, c1.ID)
	sm.BroadcastToScene(1, 500, c1.ID, "onCharLeaveScene", int64(101))
	if len(s2.messages) != 3 || s2.messages[2].callback != "onCharLeaveScene" {
		t.Fatalf("expected run 10 peer c2 to receive onCharLeaveScene after RemoveFromScene, got %+v", s2.messages)
	}
	if len(s3.messages) != 0 || len(s4.messages) != 0 || len(sTown.messages) != 0 {
		t.Fatalf("leave leaked across instances: s3=%d s4=%d town=%d", len(s3.messages), len(s4.messages), len(sTown.messages))
	}
	sm.ForgetConnection(c1.ID)
}

func TestSceneManager_InstanceZeroBaselineRegression(t *testing.T) {
	sm := NewSceneManager()
	c1, _ := newTestConn(10, 1, 9, 1001, 0)
	c2, _ := newTestConn(20, 1, 9, 1002, 0)
	c3, _ := newTestConn(30, 1, 9, 1003, 0)
	cOtherLine, _ := newTestConn(40, 2, 9, 1004, 0)

	sm.AddToScene(1, 9, c1)
	sm.AddToScene(1, 9, c2)
	sm.AddToScene(1, 9, c3)
	sm.AddToScene(2, 9, cOtherLine)

	if got := connIDs(sm.GetSceneConnections(1, 9, 0)); !reflect.DeepEqual(got, []uint32{10, 20, 30}) {
		t.Fatalf("join broadcast recipients mismatch: got %v", got)
	}
	if got := connIDs(sm.GetSceneConnections(1, 9, 10)); !reflect.DeepEqual(got, []uint32{20, 30}) {
		t.Fatalf("move broadcast recipients mismatch: got %v", got)
	}
	if got := connIDs(sm.GetSceneConnectionsForInstance(1, 9, 0, 0)); !reflect.DeepEqual(got, []uint32{10, 20, 30}) {
		t.Fatalf("local chat recipients mismatch: got %v", got)
	}

	sm.RemoveFromScene(1, 9, 10)
	if got := connIDs(sm.GetSceneConnections(1, 9, 10)); !reflect.DeepEqual(got, []uint32{20, 30}) {
		t.Fatalf("changeLine/backToCharSelect leave recipients mismatch: got %v", got)
	}
	sm.ForgetConnection(10)

	sm.RemoveFromScene(1, 9, 20)
	if got := connIDs(sm.GetSceneConnectionsForInstance(1, 9, 0, 0)); !reflect.DeepEqual(got, []uint32{30}) {
		t.Fatalf("disconnect leave recipients mismatch: got %v", got)
	}
	sm.ForgetConnection(20)
}

func TestSceneManager_LeaveHookSemantics(t *testing.T) {
	sm := NewSceneManager()
	type leaveEvent struct {
		runID    int64
		charID   int64
		oldMapID int
		newMapID int
	}
	var events []leaveEvent
	sm.SetInstanceHooks(
		func(runID int64, mapID int) bool {
			return runID == 77 && mapID >= 500 && mapID <= 504
		},
		func(runID, charID int64, oldMapID, newMapID int) {
			events = append(events, leaveEvent{runID, charID, oldMapID, newMapID})
		},
	)

	c, _ := newTestConn(1, 1, 500, 501, 77)
	sm.AddToScene(1, 500, c)
	if len(events) != 0 {
		t.Fatalf("entering run map must not trigger leave, got %+v", events)
	}

	c.SetSceneInfo(501, 501)
	sm.MoveToScene(1, 500, 501, c)
	if len(events) != 0 || c.GetInstanceRunID() != 77 {
		t.Fatalf("moving 500->501 must keep run 77, events=%+v runID=%d", events, c.GetInstanceRunID())
	}

	sm.MoveToScene(1, 501, 0, c)
	if len(events) != 0 {
		t.Fatalf("moving to map 0 must not trigger leave, got %+v", events)
	}

	sm.RemoveFromScene(1, 0, c.ID)
	if len(events) != 0 {
		t.Fatalf("RemoveFromScene must not trigger leave, got %+v", events)
	}

	c.SetInstanceRunID(77)
	c.SetSceneInfo(501, 501)
	sm.AddToScene(1, 501, c)
	c.SetSceneInfo(9, 501)
	sm.MoveToScene(1, 501, 9, c)
	if len(events) != 1 || events[0] != (leaveEvent{77, 501, 501, 9}) {
		t.Fatalf("moving 501->9 must trigger leave once, got %+v", events)
	}
	if c.GetInstanceRunID() != 0 {
		t.Fatalf("expected instanceRunID reset to 0 after leaving run, got %d", c.GetInstanceRunID())
	}
}
