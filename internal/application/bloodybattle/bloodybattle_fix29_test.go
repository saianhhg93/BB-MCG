// Regression tests for FIX_29 BloodyBattle ICT countdown, strict entry gate, and EndEvent mail rewards.
package bloodybattle

import (
	"context"
	"testing"
	"time"

	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type stubBBMailSender struct {
	sent []int64
}

func (s *stubBBMailSender) SendSystemMail(_ context.Context, recipientID int64, _, _ string, _ int64, _ int, _ []domainmail.Attachment) (*domainmail.Mail, error) {
	s.sent = append(s.sent, recipientID)
	return &domainmail.Mail{ID: int64(len(s.sent))}, nil
}

func TestBloodyBattle_FIX29CountdownGateAndMailRewards(t *testing.T) {
	ctx := context.Background()
	svc := NewService(nil, nil, zap.NewNop())
	mailer := &stubBBMailSender{}
	svc.SetMailSender(mailer)
	svc.SetStrictWindowProvider(func() bool { return true })
	svc.nowFn = func() time.Time {
		return time.Date(2026, 12, 19, 19, 0, 0, 0, gametime.ICT)
	}

	info := svc.GetInfo(ctx)
	lastTime, _ := info["lastTime"].(int)
	if lastTime != 1200 {
		t.Fatalf("expected 1200s until 19:20 ICT, got %d", lastTime)
	}
	if svc.EnterArena(ctx, 1) {
		t.Fatalf("expected strict window to reject entry while inactive")
	}

	svc.StartEvent(ctx)
	if !svc.EnterArena(ctx, 1) {
		t.Fatalf("expected entry allowed while active")
	}
	svc.AddScore(ctx, 10, "Top1", 500, 5, 0, 1000)
	svc.AddScore(ctx, 20, "Top2", 300, 3, 0, 600)
	svc.EndEvent(ctx)
	if len(mailer.sent) != 2 {
		t.Fatalf("expected 2 system reward mails on EndEvent, got %v", mailer.sent)
	}
}
