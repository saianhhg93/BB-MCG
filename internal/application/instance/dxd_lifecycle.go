// Daily ICT lifecycle ticker and round settlement for Dong Xuan Arena (DXD, Activity 17, map 59).
package instance

import (
	"context"
	"sync"
	"time"

	"mcgame-server/pkg/gametime"
)

type DXDBroadcaster interface {
	BroadcastToAll(method string, data interface{})
}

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
	ict := gametime.InICT(now)
	today := ict.Format("2006-01-02")
	minOfDay := ict.Hour()*60 + ict.Minute()

	phase := 0
	if minOfDay >= 19*60+30 && minOfDay < 20*60 {
		phase = 1
	} else if minOfDay >= 20*60 && minOfDay < 20*60+30 {
		phase = 2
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
		b.BroadcastToAll("onSystemMidMsg", "Đã mở đăng ký Võ Đài Đông Huyền (19:30 - 20:00).")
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
