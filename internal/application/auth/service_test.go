// Unit tests for FIX_25 ID and Email authentication, trimming, password verification, legacy rehash, and canonical username.
package auth

import (
	"context"
	"strings"
	"testing"
	"time"

	domainauth "mcgame-server/internal/domain/auth"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type memAccountRepo struct {
	accounts []*domainauth.Account
}

func (r *memAccountRepo) FindByID(_ context.Context, id uuid.UUID) (*domainauth.Account, error) {
	for _, a := range r.accounts {
		if a.ID == id {
			cp := *a
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrAccountNotFound
}

func (r *memAccountRepo) FindByUsername(_ context.Context, raw string) (*domainauth.Account, error) {
	trimmed := strings.TrimSpace(raw)
	for _, a := range r.accounts {
		if strings.EqualFold(a.Username, trimmed) {
			cp := *a
			return &cp, nil
		}
	}
	for _, a := range r.accounts {
		if strings.TrimSpace(a.Email) != "" && strings.EqualFold(strings.TrimSpace(a.Email), trimmed) {
			cp := *a
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrAccountNotFound
}

func (r *memAccountRepo) Create(_ context.Context, a *domainauth.Account) error {
	cp := *a
	r.accounts = append(r.accounts, &cp)
	return nil
}

func (r *memAccountRepo) Update(_ context.Context, a *domainauth.Account) error {
	for i, existing := range r.accounts {
		if existing.ID == a.ID {
			cp := *a
			r.accounts[i] = &cp
			return nil
		}
	}
	return pkgerrors.ErrAccountNotFound
}

func (r *memAccountRepo) ExistsByUsername(_ context.Context, raw string) (bool, error) {
	_, err := r.FindByUsername(context.Background(), raw)
	return err == nil, nil
}

func (r *memAccountRepo) UpdateLastLogin(_ context.Context, id uuid.UUID) error {
	for _, a := range r.accounts {
		if a.ID == id {
			a.LastLogin = time.Now()
		}
	}
	return nil
}

type memSessionRepo struct {
	sessions map[string]*domainauth.Session
}

func (r *memSessionRepo) Get(_ context.Context, sid string) (*domainauth.Session, error) {
	s, ok := r.sessions[sid]
	if !ok {
		return nil, pkgerrors.ErrSessionExpired
	}
	return s, nil
}

func (r *memSessionRepo) GetByAccountID(_ context.Context, accountID uuid.UUID) (*domainauth.Session, error) {
	for _, s := range r.sessions {
		if s.AccountID == accountID {
			return s, nil
		}
	}
	return nil, pkgerrors.ErrSessionExpired
}

func (r *memSessionRepo) Save(_ context.Context, s *domainauth.Session) error {
	if r.sessions == nil {
		r.sessions = make(map[string]*domainauth.Session)
	}
	r.sessions[s.ID] = s
	return nil
}

func (r *memSessionRepo) Delete(_ context.Context, sid string) error {
	delete(r.sessions, sid)
	return nil
}

func (r *memSessionRepo) DeleteByAccountID(_ context.Context, accountID uuid.UUID) error {
	for k, s := range r.sessions {
		if s.AccountID == accountID {
			delete(r.sessions, k)
		}
	}
	return nil
}

func (r *memSessionRepo) Refresh(_ context.Context, _ string) error { return nil }

func TestLogin_IDAndCaseInsensitiveTrimmedEmail(t *testing.T) {
	ctx := context.Background()
	acc, err := domainauth.NewAccount("playerOne", "md5pass123", "Hero.User@Example.COM")
	if err != nil {
		t.Fatalf("NewAccount err: %v", err)
	}
	accRepo := &memAccountRepo{accounts: []*domainauth.Account{acc}}
	sessRepo := &memSessionRepo{sessions: make(map[string]*domainauth.Session)}
	svc := NewService(accRepo, sessRepo, zap.NewNop())

	resID, err := svc.Login(ctx, &LoginRequest{Username: "playerOne", Password: "md5pass123"})
	if err != nil || resID.Username != "playerOne" || resID.AccountID != acc.ID.String() {
		t.Fatalf("ID login failed: res=%+v err=%v", resID, err)
	}

	resEmail, err := svc.Login(ctx, &LoginRequest{Username: "  hero.user@example.com \t", Password: "md5pass123"})
	if err != nil || resEmail.Username != "playerOne" || resEmail.AccountID != acc.ID.String() {
		t.Fatalf("Email login failed or non-canonical username: res=%+v err=%v", resEmail, err)
	}

	if _, err := svc.Login(ctx, &LoginRequest{Username: "hero.user@example.com", Password: "wrong"}); !pkgerrors.Is(err, pkgerrors.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for wrong password on email, got %v", err)
	}

	if _, err := svc.Login(ctx, &LoginRequest{Username: "   ", Password: "md5pass123"}); !pkgerrors.Is(err, pkgerrors.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for blank input, got %v", err)
	}

	legacyAcc := &domainauth.Account{
		ID:           uuid.New(),
		Username:     "legacy99",
		Email:        "legacy@example.com",
		PasswordHash: "e10adc3949ba59abbe56e057f20f883e",
	}
	accRepo.accounts = append(accRepo.accounts, legacyAcc)
	resLegacy, err := svc.Login(ctx, &LoginRequest{Username: "LEGACY@EXAMPLE.COM", Password: "e10adc3949ba59abbe56e057f20f883e"})
	if err != nil || resLegacy.Username != "legacy99" {
		t.Fatalf("legacy MD5 email login failed: res=%+v err=%v", resLegacy, err)
	}
	if !domainauth.IsBcryptHash(accRepo.accounts[1].PasswordHash) {
		t.Fatalf("expected legacy MD5 hash to rehash to bcrypt on email login")
	}

	accRepo.accounts[0].IsBanned = true
	if _, err := svc.Login(ctx, &LoginRequest{Username: "hero.user@example.com", Password: "md5pass123"}); !pkgerrors.Is(err, pkgerrors.ErrAccountBanned) {
		t.Fatalf("expected ErrAccountBanned via email login, got %v", err)
	}
}
