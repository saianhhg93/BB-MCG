// Character skill book effect handler (type=505) resolving target skills and persisting learns.
package item

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

type skillBookEffectHandler struct {
	itemService *Service
	gameData    *gamedata.Manager
}

var characterSkillBookIDOverrides = map[int]int{
	1415: 3422,
}

func (h *skillBookEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return int(tpl.Type) == 505
}

func (h *skillBookEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	result := NewEffectResult()

	if int(tpl.I1) > 0 {
		result.Message = fmt.Sprintf("Đã sử dụng %s.", tpl.Name)
		return result, nil
	}

	if char == nil || h.itemService == nil || h.itemService.skillService == nil || h.gameData == nil {
		result.Message = fmt.Sprintf("Đã học kỹ năng từ %s.", tpl.Name)
		return result, nil
	}

	if reqClass := strings.TrimSpace(tpl.ReqClass); reqClass != "" && !skillBookAllowsClass(reqClass, char.ClassID) {
		return nil, fmt.Errorf("nghề nghiệp không phù hợp để học %s", tpl.Name)
	}
	if int(tpl.ReqLevel) > 0 && char.Level < int(tpl.ReqLevel) {
		return nil, fmt.Errorf("cần đạt cấp %d để học %s", int(tpl.ReqLevel), tpl.Name)
	}

	skill := resolveCharacterSkillFromBook(h.gameData, tpl, char.ClassID)
	if skill == nil {
		result.Message = fmt.Sprintf("Không tìm thấy kỹ năng tương ứng cho %s.", tpl.Name)
		return nil, fmt.Errorf("không tìm thấy kỹ năng tương ứng cho %s", tpl.Name)
	}

	skillID := skill.GetID()
	has, err := h.itemService.skillService.HasSkill(ctx, char.ID, skillID)
	if err != nil {
		return nil, err
	}
	if has {
		return nil, fmt.Errorf("bạn đã học kỹ năng [%s]", skill.Name)
	}

	if _, err := h.itemService.skillService.LearnSkill(ctx, char.ID, skillID); err != nil {
		if pkgerrors.Is(err, pkgerrors.ErrAlreadyExists) {
			return nil, fmt.Errorf("bạn đã học kỹ năng [%s]", skill.Name)
		}
		return nil, err
	}

	result.GrantedSkillIDs = append(result.GrantedSkillIDs, skillID)
	result.RefreshCharacterView = true
	result.Message = fmt.Sprintf("Đã học kỹ năng [%s].", skill.Name)
	return result, nil
}

func resolveCharacterSkillFromBook(gd *gamedata.Manager, tpl *models.ItemTemplateTemplate, charClass int) *models.SkillTemplate {
	if gd == nil || tpl == nil {
		return nil
	}
	if overrideID, ok := characterSkillBookIDOverrides[int(tpl.ID)]; ok {
		if sk := gd.GetSkill(overrideID); sk != nil {
			return sk
		}
	}
	if int(tpl.SkillID) > 0 {
		if sk := gd.GetSkill(int(tpl.SkillID)); sk != nil {
			return sk
		}
	}

	raw := stripSkillBookPrefixes(tpl.Name)
	targetName, targetLevel := splitTrailingSkillLevel(raw)
	if targetLevel <= 0 {
		targetLevel = 1
	}

	all := gd.GetAllSkills()
	var best *models.SkillTemplate
	bestScore := -1

	for _, sk := range all {
		if sk == nil {
			continue
		}
		skName := strings.TrimSpace(sk.Name)
		if !strings.EqualFold(skName, targetName) {
			continue
		}
		score := 0
		if int(sk.Level) == targetLevel {
			score += 100
		} else if int(sk.Level) == 1 {
			score += 20
		}
		if skillBookAllowsClass(sk.ReqClass, charClass) {
			score += 50
		}
		if int(sk.Kind) == 1 || int(sk.Kind) == 2 {
			score += 10
		}
		if score > bestScore || (score == bestScore && best != nil && sk.GetID() < best.GetID()) {
			best = sk
			bestScore = score
		}
	}
	if bestScore < 100 {
		if bestScore >= 20 {
			return best
		}
		return nil
	}
	return best
}

func stripSkillBookPrefixes(name string) string {
	s := strings.TrimSpace(name)
	prefixes := []string{
		"Sách Kỹ Năng Tình Nhân - ",
		"Sách Kỹ Năng Tình Nhân -",
		"Sách Kỹ Năng - ",
		"Sách Kỹ Năng- ",
		"Sách Kỹ Năng -",
		"Sách Kỹ Năng ",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return strings.TrimSpace(strings.TrimPrefix(s, p))
		}
	}
	return s
}

func splitTrailingSkillLevel(name string) (string, int) {
	s := strings.TrimSpace(name)
	idx := strings.LastIndex(s, " ")
	if idx <= 0 {
		return s, 0
	}
	lvlStr := strings.TrimSpace(s[idx+1:])
	lvl, err := strconv.Atoi(lvlStr)
	if err != nil || lvl <= 0 || lvl > 30 {
		return s, 0
	}
	return strings.TrimSpace(s[:idx]), lvl
}

func skillBookAllowsClass(reqClass string, charClass int) bool {
	rc := strings.TrimSpace(reqClass)
	if rc == "" || rc == "0" || rc == "all" {
		return true
	}
	if charClass <= 0 {
		return true
	}
	needle := fmt.Sprintf("|%d|", charClass)
	if strings.Contains(rc, needle) {
		return true
	}
	return strings.Trim(rc, "|") == strconv.Itoa(charClass)
}
