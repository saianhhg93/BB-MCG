// FIX_63(N2): verifies SendExpAndLevelUpCallbacks emits char.MaxVigor instead of hardcoded 110.
package utils

import (
	"testing"

	domainchar "mcgame-server/internal/domain/character"
)

type stubExpSender struct {
	calls map[string][]interface{}
}

func (s *stubExpSender) SendCallback(method string, args ...interface{}) error {
	if s.calls == nil {
		s.calls = map[string][]interface{}{}
	}
	s.calls[method] = args
	return nil
}

func (s *stubExpSender) AddExpSkill(amount int64) int64 {
	return amount
}

func TestFIX63N2_ExpHelperEmitsCharMaxVigor(t *testing.T) {
	for _, maxVigor := range []int{100, 135} {
		sender := &stubExpSender{}
		char := &domainchar.Character{ID: 7, Level: 20, MaxVigor: maxVigor, AttrPoints: 5}
		SendExpAndLevelUpCallbacks(sender, char, 1000, true)

		args, ok := sender.calls["onPlayerLevelUp"]
		if !ok || len(args) != 1 {
			t.Fatalf("missing onPlayerLevelUp callback for maxVigor=%d", maxVigor)
		}
		payload := args[0].(map[string]interface{})
		if payload["maxVigor"] != maxVigor {
			t.Fatalf("maxVigor = %v, want %d", payload["maxVigor"], maxVigor)
		}
		if payload["maxMovePnt"] != 110 || payload["maxAct"] != 1160 {
			t.Fatalf("maxMovePnt/maxAct changed unexpectedly: %v/%v", payload["maxMovePnt"], payload["maxAct"])
		}
	}
}
