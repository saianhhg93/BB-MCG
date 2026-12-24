// Wing level up. Every level multiplies the four main stats, so the stored numbers are scaled by the ratio of the two
// levels. At level 5 and 10 an orange wing also changes into the form it just unlocked.
package wing

import (
	"context"
	"math"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	wingFeatherFeedTID   = 3627
	wingCritCharmTID     = 3628
	wingLevelMinColor    = 3
	wingFormMinColor     = 4
	wingFeedExp          = 10
	levelUpFast          = 2
	noticeNoWing         = "Hãy mặc cánh trước khi thăng cấp."
	noticeWingUnsuitable = "Chỉ cánh đã khóa, phẩm chất tím trở lên mới có thể thăng cấp."
	noticeNoFeed         = "Không đủ Linh Vũ để thăng cấp cánh."
)

var wingMainStatKeys = []string{"mainPropNum1", "mainPropNum2", "propNum1", "propNum2"}

func wingBaseStatValues(tpl *models.EquiptTemplateTemplate) map[string]int {
	base := appitem.WingBaseStatsFromTemplate(tpl)
	return map[string]int{"mainPropNum1": base.MainPropNum1, "mainPropNum2": base.MainPropNum2, "propNum1": base.PropNum1, "propNum2": base.PropNum2}
}

func wingLevelBonus(level int) map[string]interface{} {
	percent := 0
	if level > 0 {
		percent = wingProTotalAdd[min(level, wingMaxAdvanceLvl)-1]
	}
	bonus := make(map[string]interface{}, len(wingMainStatKeys))
	for _, key := range wingMainStatKeys {
		bonus[key] = percent
	}
	return bonus
}

func scaleWingStats(wing *domainitem.Item, tpl *models.EquiptTemplateTemplate, from, to int) {
	oldFactor, newFactor := wingAdvanceMultiplier(from), wingAdvanceMultiplier(to)
	for key, base := range wingBaseStatValues(tpl) {
		current := wingPropInt(wing.Properties, key)
		low, high := domainitem.WingStatRange(base, wing.ColorCode, oldFactor)
		if current <= 0 {
			current = low
		}
		if current <= 0 {
			continue
		}
		scaled := int(math.Round(float64(current) * newFactor / oldFactor))
		if current >= low && current <= high {
			newLow, newHigh := domainitem.WingStatRange(base, wing.ColorCode, newFactor)
			scaled = min(max(scaled, newLow), newHigh)
		}
		wing.Properties[key] = scaled
	}
}

func (s *Service) WingGrowthItemNums(ctx context.Context, charID int64) (int, int) {
	return s.countBagItemByTID(ctx, charID, wingFeatherFeedTID), s.countBagItemByTID(ctx, charID, wingCritCharmTID)
}

func (s *Service) levelPanel(ctx context.Context, charID int64, wing *domainitem.Item, tpl *models.EquiptTemplateTemplate) map[string]interface{} {
	feed, crit := s.WingGrowthItemNums(ctx, charID)
	panel := map[string]interface{}{
		"flag": false, "eid": int64(0), "num1": feed, "num2": crit, "level": 0, "curExp": 0, "nextExp": wingEvolutionExpReq[0],
		"curAdd": wingLevelBonus(0), "nextAdd": wingLevelBonus(1), "basicPro": wingLevelBonus(0), "arr": []int64{}, "curRescode": int64(0),
	}
	if wing == nil || tpl == nil {
		return panel
	}
	flag := parseWingFlag(wing.Properties["flag"])
	level := wingPropInt(flag, "level")
	basic := make(map[string]interface{}, len(wingMainStatKeys))
	for _, key := range wingMainStatKeys {
		basic[key] = int(math.Round(float64(wingPropInt(wing.Properties, key)) / wingAdvanceMultiplier(level)))
	}
	nextExp := 0
	if level < wingMaxAdvanceLvl {
		nextExp = wingEvolutionExpReq[max(level, 0)]
	}
	panel["flag"], panel["eid"], panel["level"], panel["curExp"], panel["nextExp"] = true, wing.ID, level, wingPropInt(flag, "curExp"), nextExp
	panel["curAdd"], panel["nextAdd"], panel["basicPro"] = wingLevelBonus(level), wingLevelBonus(level+1), basic
	panel["arr"], panel["curRescode"] = wingFormList(tpl, flag), appitem.WingAppearanceResCode(wing.Properties, tpl)
	return panel
}

func (s *Service) ShowNewWingPro(ctx context.Context, charID int64) (map[string]interface{}, error) {
	wing, tpl, err := s.findEquippedWing(ctx, charID)
	if err != nil {
		wing, tpl = nil, nil
	}
	return s.levelPanel(ctx, charID, wing, tpl), nil
}

func (s *Service) critExp() int {
	rate := 20
	if s.rateProvider != nil {
		rate = s.rateProvider.WingEvoCritX5Rate()
	}
	if s.rollPercent() < rate {
		return wingFeedExp * 5
	}
	return wingFeedExp * 2
}

func (s *Service) NewWingAdvanced(ctx context.Context, charID int64, useCrit bool, mode int) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	wing, tpl, err := s.findEquippedWing(ctx, charID)
	if err != nil {
		return rejected(s.levelPanel(ctx, charID, nil, nil), noticeNoWing)
	}
	if !wing.IsBound || wing.ColorCode < wingLevelMinColor {
		return rejected(s.levelPanel(ctx, charID, wing, tpl), noticeWingUnsuitable)
	}
	flag := parseWingFlag(wing.Properties["flag"])
	start, exp := wingPropInt(flag, "level"), wingPropInt(flag, "curExp")
	if start >= wingMaxAdvanceLvl {
		return rejected(s.levelPanel(ctx, charID, wing, tpl), "")
	}
	feed, crit := s.WingGrowthItemNums(ctx, charID)
	if feed == 0 {
		return rejected(s.levelPanel(ctx, charID, wing, tpl), noticeNoFeed)
	}
	level, usedFeed, usedCrit := start, 0, 0
	for usedFeed < feed && level == start {
		usedFeed++
		gain := wingFeedExp
		if useCrit && usedCrit < crit {
			usedCrit++
			gain = s.critExp()
		}
		exp += gain
		for level < wingMaxAdvanceLvl && exp >= wingEvolutionExpReq[level] {
			exp -= wingEvolutionExpReq[level]
			level++
		}
		if mode != levelUpFast {
			break
		}
	}
	if level >= wingMaxAdvanceLvl {
		exp = 0
	}
	op := s.begin(charID)
	stored := cloneWing(wing)
	failed := func(cause error) (*Outcome, error) {
		outcome, undoErr := op.undo(ctx, nil, cause)
		outcome.Response = s.levelPanel(ctx, charID, stored, tpl)
		return outcome, undoErr
	}
	if err := op.takeTemplate(ctx, wingFeatherFeedTID, usedFeed, 0); err != nil {
		return failed(err)
	}
	if err := op.takeTemplate(ctx, wingCritCharmTID, usedCrit, 0); err != nil {
		return failed(err)
	}
	var newLook int64
	if level > start {
		scaleWingStats(wing, tpl, start, level)
		newLook = unlockedWingForm(wing, tpl, flag, start, level)
	}
	flag["level"], flag["curExp"] = level, exp
	if newLook > 0 {
		flag["curRescode"] = newLook
	}
	wing.Properties["flag"] = marshalWingFlag(flag)
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return failed(err)
	}
	outcome := op.finish(s.levelPanel(ctx, charID, wing, tpl), wing)
	outcome.LookCode = newLook
	return outcome, nil
}
