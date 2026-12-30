// Daily ICT lifecycle ticker and round settlement for Dong Xuan Arena (DXD, Activity 17, map 59).
package instance

import (
	"context"
	"sync"
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

type DXDBroadcaster interface {
	BroadcastToAll(method string, data interface{})
}

const dxdSignUp = 30 * time.Minute

type DXDLifecycle struct {
	service     *Service
	broadcaster DXDBroadcaster
	mu          sync.Mutex
	lastPhase   int
	lastDate    string
}

func NewDXDLifecycle(service *Service, broadcaster DXDBroadcaster) *DXDLifecycle {
	return &DXDLifecycle{
		service:     service,
		broadcaster: broadcaster,
	}
}

func (d *DXDLifecycle) Tick(ctx context.Context, now time.Time) {
	if d == nil {
		return
	}
	today := gametime.DayKey(now)

	phase := 0
	if activitytime.Open(activitytime.DXD, now) {
		phase = 2
		if start, _ := activitytime.Today(activitytime.DXD, now); now.Before(start.Add(dxdSignUp)) {
			phase = 1
		}
	}

	d.mu.Lock()
	if d.lastDate == today && d.lastPhase == phase {
		d.mu.Unlock()
		return
	}
	prevPhase := d.lastPhase
	d.lastDate = today
	d.lastPhase = phase
	b := d.broadcaster
	d.mu.Unlock()

	if b == nil {
		return
	}
	switch phase {
	case 1:
		b.BroadcastToAll("updateActivityState", map[string]interface{}{"id": 17, "flag": 1})
		b.BroadcastToAll("onStartDXDRegister", map[string]interface{}{"canRegister": true})
		b.BroadcastToAll("onSystemMidMsg", activitytime.Text(activitytime.DXD, "Đã mở đăng ký Võ Đài Đông Huyền (19:30 - 20:00)."))
	case 2:
		b.BroadcastToAll("updateActivityState", map[string]interface{}{"id": 17, "flag": 2})
		b.BroadcastToAll("onStartDXDRegister", map[string]interface{}{"canRegister": false})
		b.BroadcastToAll("onSystemMidMsg", "Võ Đài Đông Huyền đã bắt đầu! Hãy vào đấu trường.")
	default:
		if prevPhase == 2 {
			b.BroadcastToAll("updateActivityState", map[string]interface{}{"id": 17, "flag": 1})
			b.BroadcastToAll("onStartDXDRegister", map[string]interface{}{"canRegister": false})
		}
	}
}
