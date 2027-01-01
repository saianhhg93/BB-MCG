// Unit tests for coverLongBuff handler and overlapping long buff replacement.
package buff

import (
	"context"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type p5BuffRepo struct {
	nextID int64
	items  map[int64]*domainbuff.Buff
}

func (r *p5BuffRepo) ListByCharacter(_ context.Context, cid int64) ([]*domainbuff.Buff, error) {
	var out []*domainbuff.Buff
	for _, b := range r.items {
		if b.CharacterID == cid {
			out = append(out, b)
		}
	}
	return out, nil
}
func (r *p5BuffRepo) GetByID(_ context.Context, id int64) (*domainbuff.Buff, error) {
	return r.items[id], nil
}
func (r *p5BuffRepo) Upsert(_ context.Context, b *domainbuff.Buff) (*domainbuff.Buff, error) {
	cp := *b
	for id, old := range r.items {
		if old.CharacterID == b.CharacterID && old.BuffID == b.BuffID {
			cp.ID = id
		}
	}
	if cp.ID == 0 {
		r.nextID++
		cp.ID = r.nextID
	}
	r.items[cp.ID] = &cp
	return &cp, nil
}
func (r *p5BuffRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *p5BuffRepo) DeleteExpired(_ context.Context, cid int64, now time.Time) (int64, error) {
	var removed int64
	for id, b := range r.items {
		if b.CharacterID == cid && b.IsExpired(now) {
			delete(r.items, id)
			removed++
		}
	}
	return removed, nil
}
func (r *p5BuffRepo) DecrementBattleTurn(context.Context, int64) error { return nil }

func TestCoverLongBuffReplacesSameBuff(t *testing.T) {
	repo := &p5BuffRepo{nextID: 1, items: map[int64]*domainbuff.Buff{
		1: {ID: 1, CharacterID: 5, BuffID: 2435, BuffType: domainbuff.TypePermanent},
	}}
	svc := appbuff.NewService(repo, nil, zap.NewNop())
	h := NewHandler(svc, nil, nil, zap.NewNop())

	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("5")
	conn.SetSceneInfo(9, 5)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "5", Connection: conn}

	forged := []interface{}{map[string]interface{}{"0": map[string]interface{}{"bid": float64(3309)}}}
	if _, err := h.CoverLongBuff(ctx, forged); err != nil || len(repo.items) != 1 || repo.items[1] == nil {
		t.Fatalf("a buff the server never offered was granted: %v", repo.items)
	}
	svc.OfferCover(5, appbuff.AddRequest{BuffID: 2435, BuffType: domainbuff.TypeTimed, Duration: 30 * time.Minute}, nil)
	_, err := h.CoverLongBuff(ctx, []interface{}{map[string]interface{}{"0": map[string]interface{}{"bid": float64(2435), "timeLeft": float64(1800)}}})
	if err != nil {
		t.Fatalf("CoverLongBuff failed: %v", err)
	}
	if kept := repo.items[1]; kept == nil || kept.ExpiresAt == nil {
		t.Fatalf("expected the buff to be renewed, got %+v", kept)
	}
	if len(repo.items) != 1 {
		t.Fatalf("expected 1 active buff after cover, got %d", len(repo.items))
	}
}
