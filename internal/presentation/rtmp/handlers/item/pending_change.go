// Results of "Đổi ng.tố", "Đổi hồn", "Đổi khóa" and "Đổi chất lượng" that were already paid for and wait for the
// player's answer (sureChange*(1 or -1)). One slot per character and page, taken out on the first answer, dropped when the
// gear moves to another template. The store is safe for concurrent use.
package item

import "sync"

type pendingChanges[T any] struct {
	mu   sync.Mutex
	rows map[int64]T
}

func (p *pendingChanges[T]) put(charID int64, value T) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.rows == nil {
		p.rows = make(map[int64]T)
	}
	p.rows[charID] = value
}

func (p *pendingChanges[T]) take(charID int64) (T, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	value, ok := p.rows[charID]
	delete(p.rows, charID)
	return value, ok
}

func (h *Handler) dropPendingChanges(charID int64) {
	h.pendingBinds.take(charID)
	h.pendingElements.take(charID)
	h.pendingSouls.take(charID)
	h.pendingPrefixes.take(charID)
}
