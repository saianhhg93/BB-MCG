// Tests for RefreshAndPushCharacterStats ordering, single aggregation, clone isolation, and nil safety.
package utils

import (
	"context"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
)

type recordedCallback struct {
	method string
	args   []interface{}
}

type recordingTransport struct {
	mu    sync.Mutex
	calls []recordedCallback
}

func (t *recordingTransport) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	copied := make([]interface{}, len(args))
	copy(copied, args)
	t.calls = append(t.calls, recordedCallback{method: method, args: copied})
	return nil
}

func (t *recordingTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *recordingTransport) WriteResult(ctx context.Context, txID int64, result interface{}) error {
	return nil
}

func (t *recordingTransport) WriteError(ctx context.Context, txID int64, err error) error {
	return nil
}

func (t *recordingTransport) Kind() string {
	return "rtmp"
}

func (t *recordingTransport) Close() error {
	return nil
}

type spyStatRefreshService struct {
	order     []string
	aggCount  int
	bonuses   domainchar.EquipmentStatBonuses
	setEe     string
	setEn     int
	setEf     bool
	setMaker  bool
	seenChars []*domainchar.Character
}

func (s *spyStatRefreshService) ApplyCharacterElementState(_ context.Context, char *domainchar.Character) {
	s.order = append(s.order, "element")
	s.seenChars = append(s.seenChars, char)
	char.Ee = s.setEe
	char.En = s.setEn
	char.Ef = s.setEf
}

func (s *spyStatRefreshService) ApplyCharacterMakerSetState(_ context.Context, char *domainchar.Character) {
	s.order = append(s.order, "maker")
	char.MakerActive = s.setMaker
}

func (s *spyStatRefreshService) AggregateEquipmentStats(_ context.Context, _ int64) domainchar.EquipmentStatBonuses {
	s.order = append(s.order, "aggregate")
	s.aggCount++
	return s.bonuses
}

func TestRefreshAndPushCharacterStats_OrderSingleAggregateCloneAndNilSafety(t *testing.T) {
	bonuses := domainchar.NewEquipmentStatBonuses()
	bonuses.AddFlat(domainchar.PropAttack, 123)
	spy := &spyStatRefreshService{
		bonuses:  bonuses,
		setEe:    "6",
		setEn:    7,
		setEf:    true,
		setMaker: true,
	}

	char := &domainchar.Character{
		ID:        42,
		Name:      "hero",
		Level:     20,
		Strength:  30,
		CurrentHP: 55,
		CurrentMP: 22,
		Ee:        "0",
		En:        0,
		Ef:        false,
	}

	tr := &recordingTransport{}
	conn := infrartmp.NewConnection(1, nil, nil, nil)
	conn.SetTransport(tr)
	ctx := &infrartmp.RPCContext{Context: context.Background(), Connection: conn}

	RefreshAndPushCharacterStats(ctx, spy, char)

	if spy.aggCount != 1 {
		t.Fatalf("AggregateEquipmentStats called %d times, want 1", spy.aggCount)
	}
	wantOrder := []string{"element", "maker", "aggregate"}
	if len(spy.order) != len(wantOrder) {
		t.Fatalf("call order = %v, want %v", spy.order, wantOrder)
	}
	for i := range wantOrder {
		if spy.order[i] != wantOrder[i] {
			t.Fatalf("call order[%d] = %s, want %s (full=%v)", i, spy.order[i], wantOrder[i], spy.order)
		}
	}

	if char.Ee != "0" || char.En != 0 || char.Ef || char.CurrentHP != 55 || char.CurrentMP != 22 {
		t.Fatalf("caller char mutated: ee=%q en=%d ef=%v hp=%d mp=%d", char.Ee, char.En, char.Ef, char.CurrentHP, char.CurrentMP)
	}

	if len(tr.calls) != 2 {
		t.Fatalf("callbacks emitted = %d, want 2", len(tr.calls))
	}
	if tr.calls[0].method != "onUPP" || tr.calls[1].method != "onInitViewProp" {
		t.Fatalf("callback order = [%s, %s], want [onUPP, onInitViewProp]", tr.calls[0].method, tr.calls[1].method)
	}

	upp, ok := tr.calls[0].args[0].(map[string]interface{})
	if !ok {
		t.Fatalf("onUPP payload type = %T", tr.calls[0].args[0])
	}
	viewProp, ok := tr.calls[1].args[0].(map[string]interface{})
	if !ok {
		t.Fatalf("onInitViewProp payload type = %T", tr.calls[1].args[0])
	}

	if upp["ee"] != "6" || upp["en"] != 7 || upp["ef"] != true {
		t.Fatalf("onUPP element = (%v, %v, %v), want (6, 7, true)", upp["ee"], upp["en"], upp["ef"])
	}
	if viewProp["ee"] != "6" || viewProp["en"] != 7 || viewProp["ef"] != true {
		t.Fatalf("onInitViewProp element = (%v, %v, %v), want (6, 7, true)", viewProp["ee"], viewProp["en"], viewProp["ef"])
	}
	if upp["finalAttack"] != viewProp["finalAttack"] {
		t.Fatalf("finalAttack mismatch: onUPP=%v onInitViewProp=%v", upp["finalAttack"], viewProp["finalAttack"])
	}

	RefreshAndPushCharacterStats(nil, spy, char)
	RefreshAndPushCharacterStats(&infrartmp.RPCContext{Context: context.Background()}, spy, char)
	RefreshAndPushCharacterStats(ctx, spy, nil)
	RefreshAndPushCharacterStats(ctx, nil, char)
}
