// Grants one resolved award row (pet, currency, buff, title, skill, medal, fairy, mount or bag item) to a character.
package item

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

func resolveAwardRow(award *models.ItemAwardTemplate, count int) resolvedItemAward {
	return resolvedItemAward{
		AwardID:     int(award.AwardID),
		AwardType:   int(award.Type),
		Count:       count,
		ItemQuality: normalizeAwardQuality(int(award.Quality)),
		PetQuality:  normalizePetAwardQuality(award.Quality),
		PreNameType: domainitem.NormalizeEquipmentPrefixType(int(award.PreNameType)),
		Payload:     award.Payload,
	}
}

func (h *awardEffectHandler) grantResolvedAward(ctx context.Context, char *character.Character, award resolvedItemAward, result *ItemEffectResult) error {
	switch award.AwardType {
	case 12:
		pets, err := h.grantPetAward(ctx, char.ID, award.AwardID, award.Count, award.PetQuality)
		if err != nil {
			return err
		}
		result.Pets = append(result.Pets, pets...)
	case 30:
		descriptor, ok := character.BasicCurrencyDescriptor(award.AwardID)
		if !ok {
			return fmt.Errorf("unsupported basic currency id: %d", award.AwardID)
		}
		newTotal, applied := char.AddBasicCurrency(award.AwardID, int64(award.Count))
		if !applied {
			return fmt.Errorf("failed to add basic currency %d", award.AwardID)
		}
		result.GrantedCurrencies = append(result.GrantedCurrencies, GrantedCurrencyResult{
			ClientKey: descriptor.ClientKey,
			Delta:     int64(award.Count),
			Total:     float64(newTotal),
			Label:     descriptor.Label,
		})
		result.RefreshCharacterView = true
	case 31:
		char.Experience += int64(award.Count)
		result.RefreshCharacterView = true
		if result.Message == "" {
			result.Message = fmt.Sprintf("Nhận được %d kinh nghiệm.", award.Count)
		}
	case 32:
		buff, err := h.grantBuffAward(ctx, char.ID, award.AwardID, award.Count, award.Payload)
		if err != nil {
			return err
		}
		if buff != nil {
			result.GrantedBuffs = append(result.GrantedBuffs, buff)
			result.RefreshCharacterView = true
		}
		if result.Message == "" {
			result.Message = fmt.Sprintf("Đã áp dụng hiệu ứng %d.", award.AwardID)
		}
	case 33:
		titleGrant, err := h.grantTitleAward(ctx, char.ID, award.AwardID)
		if err != nil {
			return err
		}
		if titleGrant != nil && titleGrant.Added {
			result.GrantedTitles = append(result.GrantedTitles, *titleGrant)
			if result.Message == "" {
				titleName := fmt.Sprintf("danh hiệu %d", award.AwardID)
				if h.gameData != nil {
					if tpl := h.gameData.GetTitle(award.AwardID); tpl != nil && tpl.N != "" {
						titleName = tpl.N
					}
				}
				result.Message = fmt.Sprintf("Nhận được %s.", titleName)
			}
		}
	case 34:
		skillID, added, err := h.grantSkillAward(ctx, char.ID, award.AwardID)
		if err != nil {
			return err
		}
		if added {
			result.GrantedSkillIDs = append(result.GrantedSkillIDs, skillID)
			result.RefreshCharacterView = true
			if result.Message == "" {
				skillName := fmt.Sprintf("kỹ năng %d", award.AwardID)
				if h.gameData != nil {
					if tpl := h.gameData.GetSkill(award.AwardID); tpl != nil && tpl.Name != "" {
						skillName = tpl.Name
					}
				}
				result.Message = fmt.Sprintf("Học được %s.", skillName)
			}
		}
	case 35:
		descriptor, ok := character.GameCurrencyDescriptor(award.AwardID)
		if !ok {
			return fmt.Errorf("unsupported game currency id: %d", award.AwardID)
		}
		if err := h.grantGameCurrencyAward(char, award.AwardID, award.Count); err != nil {
			return err
		}
		newTotal, _ := char.GetGameCurrencyTotal(award.AwardID)
		result.GrantedCurrencies = append(result.GrantedCurrencies, GrantedCurrencyResult{
			ClientKey: descriptor.ClientKey,
			Delta:     int64(award.Count),
			Total:     float64(newTotal),
			Label:     descriptor.Label,
		})
		result.RefreshCharacterView = true
	case awardTypeMedal:
		granted, slot, total, err := h.grantMedalAward(ctx, char.ID, award.AwardID, award.Count)
		if err != nil {
			return err
		}
		if granted {
			result.GrantedMedals = append(result.GrantedMedals, GrantedMedalResult{Slot: slot, TemplateID: award.AwardID, Count: total})
			result.RefreshCharacterView = true
			if result.Message == "" {
				result.Message = "Nhận được Ấn Chương."
			}
		}
	case awardTypeFairy:
		if h.itemService == nil || h.itemService.fairyGranter == nil {
			return pkgerrors.ErrSystemError
		}
		fairyDTO, err := h.itemService.fairyGranter.Adopt(ctx, char.ID, award.AwardID)
		if err != nil {
			return err
		}
		if fairyDTO != nil {
			result.GrantedFairies = append(result.GrantedFairies, fairyDTO)
			if name, ok := fairyDTO["name"].(string); ok && name != "" {
				result.Message = fmt.Sprintf("Nhận được Tinh Linh %s.", name)
			} else if result.Message == "" {
				result.Message = "Nhận được Tinh Linh mới."
			}
		}
	case awardTypeRune:
		return h.grantRuneAward(ctx, char.ID, award, result)
	case awardTypeMount:
		if h.itemService == nil || h.itemService.mountGranter == nil {
			return pkgerrors.ErrSystemError
		}
		mount, err := h.grantMountAward(ctx, char.ID, award)
		if err != nil {
			return err
		}
		result.GrantedMounts = append(result.GrantedMounts, mount)
		if result.Message == "" {
			result.Message = awardPayloadString(award.Payload, awardPayloadNotice, "Nhận được thú cưỡi mới.")
		}
	default:
		if award.AwardType == 19 && hasDisplayColor(award) {
			pieces, err := h.grantColoredEquipment(ctx, char.ID, award)
			if err != nil {
				return err
			}
			result.GrantedItems = append(result.GrantedItems, pieces...)
			return nil
		}
		if award.AwardType == 19 && award.Tier > 0 {
			pieces, err := h.grantTierEquipment(ctx, char.ID, award.AwardID, award.Count, award.Tier)
			if err != nil {
				return err
			}
			result.GrantedItems = append(result.GrantedItems, pieces...)
			return nil
		}
		grantedItems, err := h.grantItemAward(ctx, char.ID, award.AwardID, award.AwardType, award.Count, award.ItemQuality, award.PreNameType, awardExpireMinutes(award.Payload))
		if err != nil {
			return err
		}
		result.GrantedItems = append(result.GrantedItems, grantedItems...)
	}
	return nil
}
