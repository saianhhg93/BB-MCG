// Tests that wrong passwords lock the account for the configured time and that the limits can change while running.
package auth

import (
	"testing"
	"time"
)

func TestLockout(t *testing.T) {
	now := time.Unix(0, 0)
	attempts, window := 3, 15*time.Minute
	s := &Service{}
	if s.lockout.blocked("a") {
		t.Fatal("blocked without a policy")
	}
	s.SetLockoutPolicy(func() (int, time.Duration) { return attempts, window })
	s.lockout.now = func() time.Time { return now }
	for range 2 {
		s.lockout.fail("a")
	}
	if s.lockout.blocked("a") {
		t.Fatal("blocked too early")
	}
	s.lockout.fail("a")
	if !s.lockout.blocked("a") || s.lockout.blocked("b") {
		t.Fatal("only account a must be blocked")
	}
	attempts = 0
	if s.lockout.blocked("a") {
		t.Fatal("0 attempts must switch the lockout off")
	}
	attempts = 3
	now = now.Add(window)
	if s.lockout.blocked("a") {
		t.Fatal("still blocked after the window")
	}
	s.lockout.fail("a")
	s.lockout.clear("a")
	if len(s.lockout.failed) != 0 {
		t.Fatal("a good login must clear the count")
	}
}
