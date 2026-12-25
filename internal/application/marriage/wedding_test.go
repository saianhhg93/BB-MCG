// Unit tests for wedding hall booking/cancellation/entry and confession proposals.
package marriage

import (
	"context"
	"strings"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmarriage "mcgame-server/internal/domain/marriage"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type wedTestCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *wedTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *wedTestCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *wedTestCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *wedTestCharRepo) FindByName(_ context.Context, name string) (*domainchar.Character, error) {
	for _, c := range r.chars {
		if c.Name == name {
			return c, nil
		}
	}
	return nil, nil
}
func (r *wedTestCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *wedTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}
func (r *wedTestCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *wedTestCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *wedTestCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *wedTestCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *wedTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type wedTestMarriageRepo struct {
	rec *domainmarriage.MarriageRecord
}

func (r *wedTestMarriageRepo) FindByPartner(context.Context, int64) (*domainmarriage.MarriageRecord, error) {
	return r.rec, nil
}
func (r *wedTestMarriageRepo) Create(context.Context, *domainmarriage.MarriageRecord) error {
	return nil
}
func (r *wedTestMarriageRepo) ListRanks(context.Context, int, int) ([]*domainmarriage.CoupleRank, error) {
	return nil, nil
}
func (r *wedTestMarriageRepo) AddIntimacy(_ context.Context, _ int64, delta int) (int, error) {
	if r.rec == nil {
		return -1, nil
	}
	r.rec.Intimacy += delta
	return r.rec.Intimacy, nil
}
func (r *wedTestMarriageRepo) Divorce(context.Context, int64) (bool, error) {
	if r.rec == nil {
		return false, nil
	}
	r.rec = nil
	return true, nil
}
func (r *wedTestMarriageRepo) UpgradeRing(_ context.Context, _ int64, ringType int) (bool, error) {
	if r.rec == nil || ringType <= r.rec.RingType {
		return false, nil
	}
	r.rec.RingType = ringType
	return true, nil
}

type wedTestRepo struct {
	bookings  []*domainmarriage.WeddingBooking
	proposals []*domainmarriage.ProposalRecord
}

func (r *wedTestRepo) UpsertBooking(_ context.Context, b *domainmarriage.WeddingBooking) (int64, error) {
	b.ID = 1
	r.bookings = []*domainmarriage.WeddingBooking{b}
	return 1, nil
}
func (r *wedTestRepo) CancelBooking(_ context.Context, cid int64) (bool, error) {
	if len(r.bookings) > 0 && (r.bookings[0].HostCID == cid || r.bookings[0].PartnerCID == cid) {
		r.bookings = nil
		return true, nil
	}
	return false, nil
}
func (r *wedTestRepo) ListBookings(context.Context) ([]*domainmarriage.WeddingBooking, error) {
	return r.bookings, nil
}
func (r *wedTestRepo) InsertProposal(_ context.Context, p *domainmarriage.ProposalRecord) (int64, error) {
	p.ID = int64(len(r.proposals) + 1)
	p.CreatedAt = time.Now()
	r.proposals = append(r.proposals, p)
	return p.ID, nil
}
func (r *wedTestRepo) ListProposalsForChar(_ context.Context, cid int64) ([]*domainmarriage.ProposalRecord, error) {
	var out []*domainmarriage.ProposalRecord
	for _, p := range r.proposals {
		if p.SenderCID == cid || p.TargetCID == cid {
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *wedTestRepo) GetProposalsRank(context.Context) ([]*domainmarriage.ProposalRankRow, error) {
	return []*domainmarriage.ProposalRankRow{{RankKind: 1, Name: "Groom", Gender: 0, TotalScore: 5}}, nil
}

type wedItemPort struct {
	items []*domainitem.Item
}

func (p *wedItemPort) GetAllItems(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range p.items {
		if it.CharacterID == cid {
			out = append(out, it)
		}
	}
	return out, nil
}
func (p *wedItemPort) ConsumeItemStackByID(_ context.Context, _ int64, id int64, cnt int) (*domainitem.Item, bool, error) {
	for _, it := range p.items {
		if it.ID == id {
			it.StackCount -= cnt
			return it, it.StackCount <= 0, nil
		}
	}
	return nil, true, nil
}
func (p *wedItemPort) AddItemWithBind(_ context.Context, cid int64, tid int, t domainitem.ItemType, cnt int, b bool) (*domainitem.Item, error) {
	it := &domainitem.Item{ID: int64(len(p.items) + 100), CharacterID: cid, TemplateID: tid, ItemType: t, SlotType: domainitem.SlotTypeBag, StackCount: cnt, IsBound: b}
	p.items = append(p.items, it)
	return it, nil
}

func TestWeddingAndProposals(t *testing.T) {
	ctx := context.Background()
	groom := domainchar.NewCharacter(uuid.New(), "Groom", 1, 0)
	groom.ID, groom.MoneyBind = 10, 5000000
	bride := domainchar.NewCharacter(uuid.New(), "Bride", 2, 1)
	bride.ID = 11
	guest := domainchar.NewCharacter(uuid.New(), "Guest", 3, 0)
	guest.ID = 12

	chars := &wedTestCharRepo{chars: map[int64]*domainchar.Character{10: groom, 11: bride, 12: guest}}
	mRepo := &wedTestMarriageRepo{rec: &domainmarriage.MarriageRecord{Partner1ID: 10, Partner2ID: 11, RingType: 2}}
	wRepo := &wedTestRepo{}
	items := &wedItemPort{items: []*domainitem.Item{
		{ID: 1, CharacterID: 10, TemplateID: proposalCardTID, SlotType: domainitem.SlotTypeBag, StackCount: 10},
		{ID: 2, CharacterID: 11, TemplateID: proposalCardTID, SlotType: domainitem.SlotTypeBag, StackCount: 3},
	}}

	svc := NewService(chars, mRepo, nil, zap.NewNop())
	svc.SetWeddingRepository(wRepo)
	svc.SetWeddingItemPort(items)

	list, ev, _, err := svc.BookWeddingHall(ctx, 10, 1, 20, 30, 1)
	if err != nil || len(list) != 1 || ev["t"] != 118 || groom.MoneyBind != 1010000 {
		t.Fatalf("BookWeddingHall got len=%d ev=%+v mb=%d err=%v", len(list), ev, groom.MoneyBind, err)
	}
	if _, err := svc.EnterWeddingHall(ctx, 12, 10); err == nil {
		t.Fatalf("expected uninvited guest blocked when flag=1")
	}
	if mid, err := svc.EnterWeddingHall(ctx, 10, 10); err != nil || mid != 63 {
		t.Fatalf("expected groom enter map 63, got %d err=%v", mid, err)
	}
	if list, ok, err := svc.CancelWeddingHall(ctx, 10); err != nil || !ok || len(list) != 0 {
		t.Fatalf("CancelWeddingHall got ok=%v len=%d err=%v", ok, len(list), err)
	}

	if err := svc.ProposalToSomeOne(ctx, 10, strings.Repeat("x", 41), "Bride", 1); err == nil {
		t.Fatalf("expected >40 char proposal rejected")
	}
	if err := svc.ProposalToSomeOne(ctx, 10, "Love forever", "Bride", 5); err != nil {
		t.Fatalf("ProposalToSomeOne groom->bride err=%v", err)
	}
	if err := svc.ProposalToSomeOne(ctx, 11, "Yes!", "Groom", 2); err != nil {
		t.Fatalf("ProposalToSomeOne bride->groom err=%v", err)
	}
	myRes, err := svc.GetMyProposals(ctx, 10)
	if err != nil || myRes["r1"] != 5 || myRes["r3"] != 1 {
		t.Fatalf("GetMyProposals got %+v err=%v", myRes, err)
	}
	ranks, err := svc.GetProposalsRank(ctx)
	if err != nil || len(ranks) != 1 {
		t.Fatalf("GetProposalsRank got %+v err=%v", ranks, err)
	}
}
