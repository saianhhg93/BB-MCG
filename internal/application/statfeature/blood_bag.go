// Blood bag (ep) state encoding and persistence helpers shared between combat and auth login payload.
package statfeature

import (
	"context"
	"fmt"
	"strconv"

	domainfeature "mcgame-server/internal/domain/statfeature"
)

const BloodBagExpiryThreshold = int64(100000000000)

func EncodeBloodBagEP(state map[string]interface{}) string {
	vals := [4]int64{}
	if state != nil {
		for i := 1; i <= 4; i++ {
			vals[i-1] = ReadBloodBagSlot(state, i)
		}
	}
	return fmt.Sprintf("|%d|%d|%d|%d", vals[0], vals[1], vals[2], vals[3])
}

func ReadBloodBagSlot(state map[string]interface{}, slot int) int64 {
	if state == nil || slot < 1 || slot > 4 {
		return 0
	}
	key := strconv.Itoa(slot)
	switch v := state[key].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			return n
		}
	}
	return 0
}

func (s *Service) GetBloodBagEP(ctx context.Context, charID int64) string {
	if s == nil || s.repo == nil || charID <= 0 {
		return "|0|0|0|0"
	}
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return "|0|0|0|0"
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == domainfeature.FeatureBloodBag {
			return EncodeBloodBagEP(st.State)
		}
	}
	return "|0|0|0|0"
}
