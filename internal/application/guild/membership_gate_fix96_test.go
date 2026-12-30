// While a guild is at war nobody joins, leaves, is kicked out or disbands it; other guilds are not affected.
package guild

import (
	"context"
	"errors"
	"testing"

	domainguild "mcgame-server/internal/domain/guild"
)

type warRepo struct {
	*partAGuildRepo
	changed int
}

func (r *warRepo) AddMember(context.Context, int64, int64, int) error { r.changed++; return nil }
func (r *warRepo) RemoveMember(context.Context, int64, int64) error   { r.changed++; return nil }
func (r *warRepo) Delete(context.Context, int64) error                { r.changed++; return nil }
func (r *warRepo) GetApplicationByID(context.Context, int64) (*domainguild.GuildApplication, error) {
	return &domainguild.GuildApplication{ID: 5, GuildID: 1, CharacterID: 2}, nil
}
func (r *warRepo) GetMembers(context.Context, int64) ([]*domainguild.GuildMember, error) {
	return []*domainguild.GuildMember{{GuildID: 1, CharacterID: 1, Rank: domainguild.RankLeader}, {GuildID: 1, CharacterID: 3, Rank: domainguild.RankMember}}, nil
}
func (r *warRepo) LoadRankSettings(context.Context, int64) ([]map[string]interface{}, error) {
	return nil, nil
}
func (r *warRepo) LoadBankPageCount(context.Context, int64) (int, error) { return 1, nil }

func TestFix96_MembersAreFrozenDuringTheWar(t *testing.T) {
	_, base, chars := newPartAFixture()
	base.g.MaxPopulation = 50
	repo := &warRepo{partAGuildRepo: base}
	svc, ctx := NewService(repo, chars, nil), context.Background()
	asked := int64(0)
	answer, fail := true, error(nil)
	svc.SetWarGate(func(_ context.Context, guildID int64) (bool, error) {
		asked = guildID
		return answer, fail
	})
	changes := map[string]func() error{
		"invite":  func() error { return svc.InviteMember(ctx, 1, 1, 2) },
		"kick":    func() error { return svc.KickMember(ctx, 1, 1, 3) },
		"leave":   func() error { return svc.LeaveMember(ctx, 1, 3) },
		"disband": func() error { return svc.DisbandGuild(ctx, 1, 1) },
		"approve": func() error { _, _, err := svc.ApproveApplication(ctx, 5, 1); return err },
	}
	for name, change := range changes {
		asked, answer, fail = 0, true, nil
		if err := change(); !errors.Is(err, ErrGuildAtWar) || asked != 1 {
			t.Fatalf("%s: %v, asked about %d", name, err, asked)
		}
		fail = errors.New("db down")
		if err := change(); !errors.Is(err, fail) {
			t.Fatalf("%s hides the failure: %v", name, err)
		}
	}
	if repo.changed != 0 {
		t.Fatalf("%d changes during the war", repo.changed)
	}
	answer, fail = false, nil
	if err := svc.frozen(ctx, 1); err != nil {
		t.Fatal(err)
	}
	svc.SetWarGate(nil)
	if err := svc.frozen(ctx, 1); err != nil {
		t.Fatal(err)
	}
}
