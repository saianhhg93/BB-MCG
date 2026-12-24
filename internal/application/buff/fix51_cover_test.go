// FIX_51: one long buff per codeName group. Rows in testdata are copied from data.data_tbl_buff.
package buff

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

const (
	purpleBlessing = 2507
	yellowBlessing = 2509
	heroID         = int64(7)
)

func newCoverService(t *testing.T) (*Service, *memrepo.Buffs) {
	t.Helper()
	raw, err := os.ReadFile("testdata/long_buffs.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	repo := memrepo.NewBuffs()
	return NewService(repo, memrepo.GameData(t, map[string][]string{"TBL_BUFF": strings.Split(strings.TrimSpace(string(raw)), "\n")}), zap.NewNop()), repo
}

func add(t *testing.T, svc *Service, id int, duration time.Duration) (*domainbuff.Buff, error) {
	t.Helper()
	buffType := domainbuff.TypePermanent
	if duration > 0 {
		buffType = domainbuff.TypeTimed
	}
	return svc.AddOrRefresh(context.Background(), heroID, AddRequest{BuffID: id, BuffType: buffType, Duration: duration})
}

func active(t *testing.T, svc *Service) []int {
	t.Helper()
	buffs, err := svc.ListActive(context.Background(), heroID)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int, 0, len(buffs))
	for _, b := range buffs {
		ids = append(ids, b.BuffID)
	}
	return ids
}

func maxHPPercent(svc *Service) int {
	bonuses := svc.AggregateCharacterStatBonuses(context.Background(), heroID)
	hero := &domainchar.Character{MaxHP: 1000}
	hero.ApplyEquipmentBonuses(bonuses)
	return (hero.MaxHP - 1000) / 10
}

func TestFix51_HigherBlessingReplacesLower(t *testing.T) {
	svc, repo := newCoverService(t)
	purple, err := add(t, svc, purpleBlessing, 0)
	if err != nil || maxHPPercent(svc) != 6 {
		t.Fatalf("purple alone gives %d%%, %v", maxHPPercent(svc), err)
	}
	yellow, err := add(t, svc, yellowBlessing, 0)
	if err != nil || len(yellow.Replaced) != 1 || yellow.Replaced[0] != purple.ID {
		t.Fatalf("yellow over purple: %+v %v", yellow, err)
	}
	if ids := active(t, svc); len(ids) != 1 || ids[0] != yellowBlessing || repo.Count() != 1 || maxHPPercent(svc) != 8 {
		t.Fatalf("active %v, %d rows, %d%%", ids, repo.Count(), maxHPPercent(svc))
	}
}

func TestFix51_LowerBlessingIsRefused(t *testing.T) {
	svc, repo := newCoverService(t)
	if _, err := add(t, svc, yellowBlessing, 0); err != nil {
		t.Fatal(err)
	}
	_, err := add(t, svc, purpleBlessing, time.Hour)
	var weaker *WeakerBuffError
	if !errors.As(err, &weaker) || weaker.Current.BuffID != yellowBlessing || repo.Count() != 1 || maxHPPercent(svc) != 8 {
		t.Fatalf("%v, %d rows, %d%%", err, repo.Count(), maxHPPercent(svc))
	}
}

func TestFix51_OldDuplicatesAreHealedOnLoad(t *testing.T) {
	ctx := context.Background()
	svc, repo := newCoverService(t)
	later, soon := time.Now().Add(3*time.Hour), time.Now().Add(time.Hour)
	for _, row := range []domainbuff.Buff{
		{BuffID: purpleBlessing, BuffType: domainbuff.TypePermanent},
		{BuffID: yellowBlessing, BuffType: domainbuff.TypePermanent},
		{BuffID: 763, BuffType: domainbuff.TypeTimed, ExpiresAt: &soon},
		{BuffID: 762, BuffType: domainbuff.TypeTimed, ExpiresAt: &later},
		{BuffID: 313, BuffType: domainbuff.TypeTimed, ExpiresAt: &soon},
		{BuffID: 314, BuffType: domainbuff.TypeTimed, ExpiresAt: &later},
		{BuffID: 2688, BuffType: domainbuff.TypePermanent},
	} {
		row.CharacterID = heroID
		if _, err := repo.Upsert(ctx, &row); err != nil {
			t.Fatal(err)
		}
	}
	if maxHPPercent(svc) != 8 {
		t.Fatalf("%d%% before the list was read, want 8", maxHPPercent(svc))
	}
	want := map[int]bool{yellowBlessing: true, 763: true, 314: true, 2688: true}
	ids := active(t, svc)
	if len(ids) != len(want) || repo.Count() != len(want) {
		t.Fatalf("kept %v, %d rows", ids, repo.Count())
	}
	for _, id := range ids {
		if !want[id] {
			t.Fatalf("kept %v", ids)
		}
	}
	buffs, _ := svc.ListActive(ctx, heroID)
	if payload := svc.BuildInitLongBuffPayload(buffs); len(payload) != len(want) {
		t.Fatalf("login payload %v", payload)
	}
}

func TestFix51_ExperienceBooksShareOneSlot(t *testing.T) {
	ctx := context.Background()
	svc, _ := newCoverService(t)
	if _, err := add(t, svc, 281, time.Hour); err != nil {
		t.Fatal(err)
	}
	if character, pet := svc.BattleExpMultipliers(ctx, heroID); character != 1.5 || pet != 1.5 {
		t.Fatalf("x1.5 gives %v/%v", character, pet)
	}
	if _, err := svc.ExtendTimed(ctx, heroID, 762, time.Hour, "book"); err != nil {
		t.Fatal(err)
	}
	if character, pet := svc.BattleExpMultipliers(ctx, heroID); character != 3 || pet != 3 || len(active(t, svc)) != 1 {
		t.Fatalf("x3 over x1.5 gives %v/%v with %v", character, pet, active(t, svc))
	}
	if _, err := add(t, svc, 281, 5*time.Hour); err == nil {
		t.Fatal("x1.5 replaced x3")
	}
	if maxHPPercent(svc) != 0 {
		t.Fatal("an experience rate leaked into stats")
	}
}

func TestFix51_EncounterBuffsSwitchAndGroupsStayApart(t *testing.T) {
	svc, _ := newCoverService(t)
	for _, id := range []int{314, 1365, 2688, yellowBlessing, 313} {
		if _, err := add(t, svc, id, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	ids := active(t, svc)
	if len(ids) != 4 {
		t.Fatalf("active %v, only 313 and 314 share a group", ids)
	}
	for _, id := range ids {
		if id == 314 {
			t.Fatal("constant and no encounters are both on")
		}
	}
}

func TestFix51_InspirationOnlyRemovesItsOwnGroup(t *testing.T) {
	ctx := context.Background()
	svc, _ := newCoverService(t)
	_, _ = add(t, svc, yellowBlessing, 0)
	first, _, err := svc.CoverLongBuff(ctx, heroID, 2435, AddRequest{BuffType: domainbuff.TypePermanent, Duration: time.Hour})
	if err != nil || len(first) != 0 {
		t.Fatalf("removed %v, %v", first, err)
	}
	removed, _, err := svc.CoverLongBuff(ctx, heroID, 2439, AddRequest{BuffType: domainbuff.TypePermanent, Duration: time.Hour})
	if err != nil || len(removed) != 1 || len(active(t, svc)) != 2 {
		t.Fatalf("removed %v, active %v, %v", removed, active(t, svc), err)
	}
}

func TestFix51_CoverNeedsAServerOffer(t *testing.T) {
	ctx := context.Background()
	svc, _ := newCoverService(t)
	_, _ = add(t, svc, yellowBlessing, 0)
	if _, _, err := svc.AcceptCover(ctx, heroID, 3309); !errors.Is(err, ErrNoCoverOffer) {
		t.Fatalf("a client named its own buff: %v", err)
	}
	paid := 0
	svc.OfferCover(heroID, AddRequest{BuffID: purpleBlessing, Duration: time.Hour}, func(context.Context) (func(context.Context), error) {
		paid++
		return nil, nil
	})
	if _, _, err := svc.AcceptCover(ctx, heroID, 3309); !errors.Is(err, ErrNoCoverOffer) || paid != 0 {
		t.Fatalf("another buff was accepted: %v", err)
	}
	removed, stored, err := svc.AcceptCover(ctx, heroID, purpleBlessing)
	if err != nil || stored.BuffID != purpleBlessing || len(removed) != 1 || paid != 1 || maxHPPercent(svc) != 6 {
		t.Fatalf("accepted offer: %v %+v %v, paid %d", removed, stored, err, paid)
	}
	if _, _, err := svc.AcceptCover(ctx, heroID, purpleBlessing); !errors.Is(err, ErrNoCoverOffer) || paid != 1 {
		t.Fatal("an offer was used twice")
	}
}

func TestFix51_ParallelGrantsLeaveOneBuff(t *testing.T) {
	svc, repo := newCoverService(t)
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_, _ = svc.AddOrRefresh(context.Background(), heroID, AddRequest{BuffID: id})
			_ = svc.AggregateCharacterStatBonuses(context.Background(), heroID)
		}([]int{2504, purpleBlessing, yellowBlessing, 2510}[i%4])
	}
	wg.Wait()
	if ids := active(t, svc); len(ids) != 1 || ids[0] != 2510 || repo.Count() != 1 {
		t.Fatalf("active %v, %d rows", ids, repo.Count())
	}
}
