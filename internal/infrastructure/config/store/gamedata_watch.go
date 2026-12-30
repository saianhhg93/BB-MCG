// Watches for edits of the game data tables. The database sends one notice per changed table and transaction; notices
// that come close together cause a single reload.
package store

import (
	"sync"
	"time"

	"mcgame-server/pkg/guard"
)

const (
	NoticeGameData    = "gamedata"
	gameDataQuietTime = 1500 * time.Millisecond
)

type gameDataWatch struct {
	mu      sync.Mutex
	running sync.Mutex
	reload  func()
	quiet   time.Duration
	timer   *time.Timer
}

func (s *Store) SetGameDataHandler(reload func()) {
	s.gameData.mu.Lock()
	defer s.gameData.mu.Unlock()
	s.gameData.reload, s.gameData.quiet = reload, gameDataQuietTime
}

func (s *Store) gameDataChanged() {
	w := &s.gameData
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.reload == nil {
		return
	}
	if w.timer != nil {
		w.timer.Stop()
	}
	reload := w.reload
	w.timer = time.AfterFunc(w.quiet, func() {
		w.running.Lock()
		defer w.running.Unlock()
		guard.Do(s.log, "game data reload", reload)
	})
}
