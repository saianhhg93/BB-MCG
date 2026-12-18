// Unit tests for FIX_25 OnConnectAuth ID and Email login flows on global and scene RTMP connections.
package auth

import (
	"context"
	"strings"
	"testing"
	"time"

	appauth "mcgame-server/internal/application/auth"
	domainauth "mcgame-server/internal/domain/auth"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type authFix25CapturedCall struct {
	name string
	args []interface{}
}

type authFix25CaptureTransport struct {
	calls []authFix25CapturedCall
}

func (t *authFix25CaptureTransport) WriteCommand(_ context.Context, name string, args []interface{}) error {
	t.calls = append(t.calls, authFix25CapturedCall{name: name, args: args})
	return nil
}

func (t *authFix25CaptureTransport) WriteCommandSync(_ context.Context, name string, args []interface{}) error {
	t.calls = append(t.calls, authFix25CapturedCall{name: name, args: args})
	return nil
}

func (t *authFix25CaptureTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error {
	return nil
}

func (t *authFix25CaptureTransport) WriteError(_ context.Context, _ int64, _ error) error {
	return nil
}

func (t *authFix25CaptureTransport) Kind() string { return "rtmp" }
func (t *authFix25CaptureTransport) Close() error { return nil }

type fix25AccountRepo struct {
	accounts []*domainauth.Account
}

func (r *fix25AccountRepo) FindByID(_ context.Context, id uuid.UUID) (*domainauth.Account, error) {
	for _, a := range r.accounts {
		if a.ID == id {
			cp := *a
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrAccountNotFound
}

func (r *fix25AccountRepo) FindByUsername(_ context.Context, raw string) (*domainauth.Account, error) {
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

func (r *fix25AccountRepo) Create(_ context.Context, a *domainauth.Account) error {
	cp := *a
	r.accounts = append(r.accounts, &cp)
	return nil
}

func (r *fix25AccountRepo) Update(_ context.Context, a *domainauth.Account) error {
	for i, existing := range r.accounts {
		if existing.ID == a.ID {
			cp := *a
			r.accounts[i] = &cp
			return nil
		}
	}
	return pkgerrors.ErrAccountNotFound
}

func (r *fix25AccountRepo) ExistsByUsername(_ context.Context, raw string) (bool, error) {
	_, err := r.FindByUsername(context.Background(), raw)
	return err == nil, nil
}

func (r *fix25AccountRepo) UpdateLastLogin(_ context.Context, id uuid.UUID) error {
	for _, a := range r.accounts {
		if a.ID == id {
			a.LastLogin = time.Now()
		}
	}
	return nil
}

type fix25SessionRepo struct {
	sessions map[string]*domainauth.Session
}

func (r *fix25SessionRepo) Get(_ context.Context, sid string) (*domainauth.Session, error) {
	s, ok := r.sessions[sid]
	if !ok {
		return nil, pkgerrors.ErrSessionExpired
	}
	return s, nil
}

func (r *fix25SessionRepo) GetByAccountID(_ context.Context, accountID uuid.UUID) (*domainauth.Session, error) {
	for _, s := range r.sessions {
		if s.AccountID == accountID {
			return s, nil
		}
	}
	return nil, pkgerrors.ErrSessionExpired
}

func (r *fix25SessionRepo) Save(_ context.Context, s *domainauth.Session) error {
	if r.sessions == nil {
		r.sessions = make(map[string]*domainauth.Session)
	}
	r.sessions[s.ID] = s
	return nil
}

func (r *fix25SessionRepo) Delete(_ context.Context, sid string) error {
	delete(r.sessions, sid)
	return nil
}

func (r *fix25SessionRepo) DeleteByAccountID(_ context.Context, accountID uuid.UUID) error {
	for k, s := range r.sessions {
		if s.AccountID == accountID {
			delete(r.sessions, k)
		}
	}
	return nil
}

func (r *fix25SessionRepo) Refresh(_ context.Context, _ string) error { return nil }

func TestOnConnectAuth_IDAndEmailLoginCanonicalSessionAndCallbacks(t *testing.T) {
	acc, err := domainauth.NewAccount("heroUser", "md5pass123", "Hero.User@Example.COM")
	if err != nil {
		t.Fatalf("NewAccount failed: %v", err)
	}
	accRepo := &fix25AccountRepo{accounts: []*domainauth.Account{acc}}
	sessRepo := &fix25SessionRepo{sessions: make(map[string]*domainauth.Session)}
	authSvc := appauth.NewService(accRepo, sessRepo, zap.NewNop())
	h := NewHandler(authSvc, nil, nil, nil, nil, nil, accRepo, zap.NewNop())

	globalTransport := &authFix25CaptureTransport{}
	globalConn := rtmp.NewConnection(1, nil, rtmp.NewRPCDispatcher(zap.NewNop()), zap.NewNop())
	globalConn.SetAppName("master/test")
	globalConn.SetTransport(globalTransport)

	globalCtx := &rtmp.RPCContext{
		Context:    context.Background(),
		ConnID:     1,
		Connection: globalConn,
	}
	if _, err := h.OnConnectAuth(globalCtx, []interface{}{float64(0), "  HERO.user@example.com ", "md5pass123"}); err != nil {
		t.Fatalf("OnConnectAuth global email login failed: %v", err)
	}
	sess := globalConn.GetSession()
	if sess == nil || sess.Username != "heroUser" || sess.AccountID != acc.ID.String() {
		t.Fatalf("expected canonical session username heroUser, got %+v", sess)
	}
	if len(globalTransport.calls) != 1 || globalTransport.calls[0].name != "updateAccount" {
		t.Fatalf("expected updateAccount callback, got %+v", globalTransport.calls)
	}
	payload, ok := globalTransport.calls[0].args[0].(map[string]interface{})
	if !ok || payload["email"] != "heroUser" {
		t.Fatalf("expected canonical username in updateAccount email field, got %+v", globalTransport.calls[0].args)
	}

	sceneTransport := &authFix25CaptureTransport{}
	sceneConn := rtmp.NewConnection(2, nil, rtmp.NewRPCDispatcher(zap.NewNop()), zap.NewNop())
	sceneConn.SetAppName("tcn/line1")
	sceneConn.SetTransport(sceneTransport)
	sceneCtx := &rtmp.RPCContext{
		Context:    context.Background(),
		ConnID:     2,
		Connection: sceneConn,
	}
	if _, err := h.OnConnectAuth(sceneCtx, []interface{}{float64(0), "heroUser", "md5pass123"}); err != nil {
		t.Fatalf("OnConnectAuth scene username login failed: %v", err)
	}
	if len(sceneTransport.calls) != 1 || sceneTransport.calls[0].name != "onLogin" {
		t.Fatalf("expected onLogin callback on scene connection, got %+v", sceneTransport.calls)
	}

	if _, err := h.OnConnectAuth(sceneCtx, []interface{}{float64(0), "hero.user@example.com", "wrongpass"}); !pkgerrors.Is(err, pkgerrors.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for wrong email password, got %v", err)
	}
}
