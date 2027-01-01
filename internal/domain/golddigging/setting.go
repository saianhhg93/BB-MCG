// Opening of Đào Kim Ma Lực. The dashboard writes the setting gold_digging; without it, or with a broken one, the shelf is closed.
// The times are Vietnamese wall clock times.
package golddigging

import (
	"encoding/json"
	"sync/atomic"
	"time"

	"mcgame-server/pkg/gametime"
)

const clockLayout = "2006-01-02T15:04"

type window struct {
	start, end time.Time
}

type setting struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"`
	End     string `json:"end"`
}

var current atomic.Pointer[window]

func Apply(raw []byte) {
	current.Store(parse(raw))
}

func parse(raw []byte) *window {
	var saved setting
	if json.Unmarshal(raw, &saved) != nil || !saved.Enabled {
		return nil
	}
	start, startErr := time.ParseInLocation(clockLayout, saved.Start, gametime.ICT)
	end, endErr := time.ParseInLocation(clockLayout, saved.End, gametime.ICT)
	if startErr != nil || endErr != nil || !end.After(start) {
		return nil
	}
	return &window{start: start, end: end}
}

func OpenUntil(now time.Time) (time.Time, bool) {
	w := current.Load()
	if w == nil || now.Before(w.start) || !now.Before(w.end) {
		return time.Time{}, false
	}
	return w.end, true
}
