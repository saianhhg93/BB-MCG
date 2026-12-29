// Contest bait, lamp and the special catches of Thi Câu Cá. Bait and lamp start a timed buff and only work for entrants during
// the contest. Piranha gives experience, the shark bound silver and the Nika turtle its own buff; the mermaid and the crab
// monster change the look of the player in the original game, which this server cannot do yet, so they are kept in the bag.
package item

import (
	"context"
	"errors"
	"fmt"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/domain/character"
	domainfishing "mcgame-server/internal/domain/fishing"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	contestBaitTime    = 5 * time.Minute
	contestLampTime    = 3 * time.Minute
	turtleTime         = time.Hour
	piranhaExpPerLevel = 500
	sharkSilverPerLv   = 100
	contestBuffSource  = "fishing_contest"
)

type FishingContestGate interface {
	CanUse(ctx context.Context, charID int64, it *domainitem.Item) error
}

func (s *Service) SetFishingContestGate(gate FishingContestGate) { s.fishingGate = gate }

func keepWithNotice(notice string) *ItemEffectResult {
	result := NewEffectResult()
	result.ConsumeItem = false
	result.Message = notice
	return result
}

func (s *Service) useContestBait(ctx context.Context, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if s == nil || s.fishingGate == nil || char == nil {
		return keepWithNotice("Chỉ dùng được trong cuộc thi câu cá."), nil
	}
	if err := s.fishingGate.CanUse(ctx, char.ID, it); err != nil {
		var refusal Refusal
		if errors.As(err, &refusal) {
			return keepWithNotice(string(refusal)), nil
		}
		return nil, err
	}
	buffID, lasts := domainfishing.LampBuff, contestLampTime
	if domainfishing.IsBait(int(tpl.ID)) {
		buffID, lasts = domainfishing.BaitBuff(int(tpl.ID)), contestBaitTime
	}
	return s.startContestBuff(ctx, char.ID, tpl.Name, buffID, lasts)
}

func (s *Service) startContestBuff(ctx context.Context, charID int64, name string, buffID int, lasts time.Duration) (*ItemEffectResult, error) {
	if s == nil || s.buffService == nil {
		return nil, pkgerrors.ErrSystemError
	}
	stored, err := s.buffService.AddOrRefresh(ctx, charID, appbuff.AddRequest{
		BuffID: buffID, BuffType: domainbuff.TypeTimed, Source: contestBuffSource, Duration: lasts, StackCount: 1,
	})
	if err != nil {
		return nil, err
	}
	result := NewEffectResult()
	result.GrantedBuffs = append(result.GrantedBuffs, stored)
	result.Message = fmt.Sprintf("Đã sử dụng %s.", name)
	return result, nil
}

func (h *questItemEffectHandler) tryUseContestCatch(ctx context.Context, char *character.Character, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, bool, error) {
	if char == nil {
		return nil, false, nil
	}
	switch int(tpl.ID) {
	case domainfishing.MermaidID, domainfishing.CrabID:
		return keepWithNotice(fmt.Sprintf("Hiệu ứng biến thân của %s chưa được hỗ trợ, vật phẩm được giữ lại.", tpl.Name)), true, nil
	case domainfishing.TurtleID:
		result, err := h.service.startContestBuff(ctx, char.ID, tpl.Name, domainfishing.TurtleBuff, turtleTime)
		return result, true, err
	case domainfishing.PiranhaID:
		gained := int64(char.Level) * piranhaExpPerLevel
		char.GainExperience(gained)
		result := NewEffectResult()
		result.RefreshCharacterView = true
		result.Message = fmt.Sprintf("Nhận được %d điểm kinh nghiệm.", gained)
		return result, true, nil
	case domainfishing.SharkID:
		gained := int64(char.Level) * sharkSilverPerLv
		char.AddBasicCurrency(character.BasicCurrencyMoneyBind, gained)
		result := NewEffectResult()
		result.GrantedCurrencies = append(result.GrantedCurrencies, GrantedCurrencyResult{
			ClientKey: "moneyBind", Delta: gained, Total: float64(char.MoneyBind), Label: "Bạc khóa",
		})
		result.Message = fmt.Sprintf("Nhận được %d bạc khóa.", gained)
		return result, true, nil
	}
	return nil, false, nil
}
