// Dynamic CallBoard bounty color assignment for NPC 568/569 and Đông Huyền Lệnh Kỳ items.
package quest

import (
	"math/rand"
	"sync"
)

type CallBoardColorStore struct {
	mu     sync.RWMutex
	byChar map[int64]map[int]int
	rollFn func(int) int
}

var defaultCallBoardColors = &CallBoardColorStore{
	byChar: make(map[int64]map[int]int),
}

func SetCallBoardRollFunc(fn func(int) int) {
	defaultCallBoardColors.mu.Lock()
	defer defaultCallBoardColors.mu.Unlock()
	defaultCallBoardColors.rollFn = fn
}

func rollRandomCallBoardColor() int {
	defaultCallBoardColors.mu.RLock()
	fn := defaultCallBoardColors.rollFn
	defaultCallBoardColors.mu.RUnlock()
	roll := 0
	if fn != nil {
		roll = fn(100)
	} else {
		roll = rand.Intn(100)
	}
	if roll < 50 {
		return 0
	}
	if roll < 85 {
		return 1
	}
	return 2
}

func resolveCallBoardRefreshSpec(refreshType int) (itemID int, fixedColor int, isRandom bool, ok bool) {
	switch refreshType {
	case 0:
		return 731, 0, true, true
	case 1:
		return 1330, 0, false, true
	case 2:
		return 1331, 1, false, true
	case 3:
		return 1332, 2, false, true
	case 4:
		return 1333, 3, false, true
	case 5:
		return 1335, 4, false, true
	default:
		return 0, 0, false, false
	}
}

func (s *Service) SaveCallBoardColors(charID int64, colors map[int]int) {
	copied := make(map[int]int, len(colors))
	for k, v := range colors {
		copied[k] = v
	}
	defaultCallBoardColors.mu.Lock()
	defaultCallBoardColors.byChar[charID] = copied
	defaultCallBoardColors.mu.Unlock()
}

func (s *Service) GetCallBoardColorOrDefault(charID int64, questID int, fallback int) int {
	defaultCallBoardColors.mu.RLock()
	m := defaultCallBoardColors.byChar[charID]
	color, ok := m[questID]
	defaultCallBoardColors.mu.RUnlock()
	if ok {
		return color
	}
	return fallback
}
