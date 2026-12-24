// Fills in how a character looks in battle. Flash draws the map view of a character it already knows, while H5 falls
// back to the battle row for a team mate it has not seen on the map, so the row carries the same look as the map row.
package combat

import (
	"context"
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/combat"
)

const noDressResCode = int64(-2)

type battleAppearanceProvider interface {
	ResolveBattleAppearance(ctx context.Context, char *character.Character) appitem.CharacterAppearance
}

type VisualStateProvider interface {
	VisualState(ctx context.Context, charID int64) (decoInfo map[string]interface{}, prsUseID int)
}

func (s *Service) SetVisualStateProvider(provider VisualStateProvider) {
	s.visualStates = provider
}

func (s *Service) applyBattleAppearance(ctx context.Context, player *combat.Participant, char *character.Character) {
	player.Gender = char.Gender
	player.DressResCode = noDressResCode
	transformed, isTransformed := char.ActivePMTransformResCode(time.Now())
	if isTransformed {
		player.ResCode = int(transformed)
	}
	if s.visualStates != nil {
		player.DecoInfo, player.PrsUseID = s.visualStates.VisualState(ctx, char.ID)
	}
	if s.equipStatsProvider == nil {
		return
	}
	provider, ok := s.equipStatsProvider.(battleAppearanceProvider)
	if !ok {
		player.WeaponResCode, player.Star = s.equipStatsProvider.GetBattleEquipmentInfo(ctx, char.ID, char.Gender)
		return
	}
	look := provider.ResolveBattleAppearance(ctx, char)
	player.WeaponResCode, player.Star, player.WingResCode = look.WeaponResCode, look.Star, look.WingResCode
	if look.DressResCode > 0 && !isTransformed {
		player.DressResCode = look.DressResCode
	}
}
