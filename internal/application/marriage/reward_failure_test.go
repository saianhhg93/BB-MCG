// A wedding booking and a proposal under failures: silver and cards come back, and invitations go to the mail when the
// bag is full.
package marriage

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmarriage "mcgame-server/internal/domain/marriage"
	"mcgame-server/internal/testsupport/rewardfake"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type downRepo struct {
	wedTestRepo
	down bool
}

func (r *downRepo) UpsertBooking(ctx context.Context, b *domainmarriage.WeddingBooking) (int64, error) {
	if r.down {
		return 0, rewardfake.ErrDown
	}
	return r.wedTestRepo.UpsertBooking(ctx, b)
}

func (r *downRepo) InsertProposal(ctx context.Context, p *domainmarriage.ProposalRecord) (int64, error) {
	if r.down {
		return 0, rewardfake.ErrDown
	}
	return r.wedTestRepo.InsertProposal(ctx, p)
}

func TestWeddingFailuresGiveEverythingBack(t *testing.T) {
	cases := []struct {
		name              string
		down, full, noFit bool
		booked, mailed    bool
	}{
		{name: "booking not saved", down: true},
		{name: "bag full", full: true, booked: true, mailed: true},
		{name: "bag full and no mail", full: true, noFit: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			groom := domainchar.NewCharacter(uuid.New(), "Groom", 1, 0)
			groom.ID, groom.MoneyBind = 10, 5000000
			bride := domainchar.NewCharacter(uuid.New(), "Bride", 2, 1)
			bride.ID = 11
			chars := &wedTestCharRepo{chars: map[int64]*domainchar.Character{10: groom, 11: bride}}
			repo := &downRepo{down: c.down}
			items := &wedItemPort{items: []*domainitem.Item{{ID: 1, CharacterID: 10, TemplateID: proposalCardTID, SlotType: domainitem.SlotTypeBag, StackCount: 10}}}
			delivery, bag, mails := rewardfake.Delivery()
			bag.Full, mails.Fail = c.full, c.noFit
			svc := NewService(chars, &wedTestMarriageRepo{rec: &domainmarriage.MarriageRecord{Partner1ID: 10, Partner2ID: 11, RingType: 2}}, nil, zap.NewNop())
			svc.SetWeddingRepository(repo)
			svc.SetWeddingItemPort(items)
			svc.SetInvitationDelivery(delivery)

			_, _, _, err := svc.BookWeddingHall(ctx, 10, 1, 20, 30, 1)
			paid := chars.chars[10].MoneyBind != 5000000
			if (err == nil) != c.booked || paid != c.booked || (len(repo.bookings) == 1) != c.booked || (mails.Count(1692) == 5) != c.mailed {
				t.Fatalf("err=%v paid=%v bookings=%d mail=%v", err, paid, len(repo.bookings), mails.Sent)
			}
			if err := svc.ProposalToSomeOne(ctx, 10, "Yes", "Bride", 4); (err != nil) != c.down {
				t.Fatalf("proposal err=%v", err)
			}
			if c.down && (items.items[0].StackCount != 6 || bag.Items[proposalCardTID] != 4) {
				t.Fatalf("cards left=%d returned=%d", items.items[0].StackCount, bag.Items[proposalCardTID])
			}
		})
	}
}
