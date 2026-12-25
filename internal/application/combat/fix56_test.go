// FIX_56: Tu Hành, Tụ Tài and Thần Phúc raise the reward of their wearer only and add up with the experience books.
package combat

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainmw "mcgame-server/internal/domain/magicweapon"

	"go.uber.org/zap"
)

type wearers map[int64]domainmw.BattleEffects

func (w wearers) BattleEffects(_ context.Context, id int64) domainmw.BattleEffects { return w[id] }

func TestFIX56_ArtifactRewardsAndTurnEffects(t *testing.T) {
	ctx := context.Background()
	repo := &expBookCharRepo{chars: map[int64]*domainchar.Character{1: {ID: 1, Level: 50}, 2: {ID: 2, Level: 50}}}
	svc := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, repo, nil, &testPetRepo{}, zap.NewNop())
	svc.SetExpBuffProvider(bookReaders{1: 3})
	svc.SetArtifactEffectProvider(wearers{1: {ExpPct: 6, SilverPct: 6, TurnSP: 5, BlockMagicPct: 3}})
	battle := domaincombat.NewBattle(domaincombat.BattleTypePVE, 20)
	for _, id := range []int64{1, 2} {
		battle.AddParticipant(&domaincombat.Participant{ID: string(rune('0' + id)), Side: domaincombat.SidePlayer, EntityType: domaincombat.ParticipantTypeCharacter, EntityID: id, IsAlive: true})
	}
	result := &domaincombat.BattleResult{ExpReward: 2000, MoneyReward: 400}
	svc.applyCharacterRewards(ctx, battle, result)
	wearer, mate := result.EnsureCharacterReward(1), result.EnsureCharacterReward(2)
	if wearer.ExpReward != 3060 || wearer.MoneyReward != 212 || mate.ExpReward != 1000 || mate.MoneyReward != 200 {
		t.Fatalf("wearer %d/%d mate %d/%d, want 3060/212 and 1000/200", wearer.ExpReward, wearer.MoneyReward, mate.ExpReward, mate.MoneyReward)
	}
	if repo.chars[1].MoneyBind != 212 || repo.chars[2].MoneyBind != 200 {
		t.Fatalf("silver paid %d and %d", repo.chars[1].MoneyBind, repo.chars[2].MoneyBind)
	}
	player, err := svc.buildPlayerParticipant(ctx, 1, 1)
	if err != nil || player.TurnSP != 5 || player.BlockMagicPct != 3 || player.BlockPhysicalPct != 0 {
		t.Fatalf("participant %+v %v", player, err)
	}
}
