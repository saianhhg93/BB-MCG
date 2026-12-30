// Lockout after too many wrong passwords. It is kept per account in memory, so the account name and its e-mail count
// together and a restart clears it. The limits come from the GM settings on every try; 0 attempts switches it off.
package auth

import (
	"sync"
	"time"
)

type LockoutPolicy func() (attempts int, window time.Duration)

type failedTries struct {
	count int
	since time.Time
}

type lockout struct {
	mu     sync.Mutex
	policy LockoutPolicy
	now    func() time.Time
	failed map[string]failedTries
}

func (s *Service) SetLockoutPolicy(policy LockoutPolicy) {
	s.lockout = &lockout{policy: policy, now: time.Now, failed: make(map[string]failedTries)}
}

func (l *lockout) blocked(account string) bool {
	if l == nil {
		return false
	}
	attempts, window := l.policy()
	l.mu.Lock()
	defer l.mu.Unlock()
	tries, ok := l.failed[account]
	if ok && l.now().Sub(tries.since) >= window {
		delete(l.failed, account)
		return false
	}
	return attempts > 0 && tries.count >= attempts
}

func (l *lockout) fail(account string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	tries := l.failed[account]
	l.failed[account] = failedTries{count: tries.count + 1, since: l.now()}
}

func (l *lockout) clear(account string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failed, account)
}
