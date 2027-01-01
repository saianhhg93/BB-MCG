// FIX_111-4: Ghi Chép Vượt Ải drops only at the last round of three loop quests, by chance, while the park is open.
package quest

import (
	"testing"
	"time"

	"mcgame-server/internal/domain/skypark"
	"mcgame-server/pkg/gametime"
)

func TestSkyParkNoteDrop(t *testing.T) {
	t.Cleanup(func() { skypark.Apply(nil) })
	now := time.Date(2027, 2, 12, 12, 0, 0, 0, gametime.ICT)
	drops := func(loop, round, rolled int) bool {
		return len(skyParkNoteDrop(loop, round, now, func(int) int { return rolled })) == 1
	}
	if drops(4, 10, 0) {
		t.Fatal("a closed park drops nothing")
	}
	skypark.Apply([]byte(`{"enabled":true,"start":"2027-02-10T06:00","end":"2027-02-20T06:00"}`))
	if !drops(4, 10, 19) || !drops(16, 10, 0) || !drops(9, 200, 0) {
		t.Fatal("the three quests must drop at their last round")
	}
	if drops(4, 10, 20) || drops(4, 9, 0) || drops(9, 10, 0) || drops(2, 10, 0) {
		t.Fatal("dropped outside the rule")
	}
}
