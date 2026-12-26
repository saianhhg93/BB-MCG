// The battle order of the active fairy skills (Thiết lập): three lists of five places and the list in use, -1 for none.
// A place is used in rounds place, place+5, place+10 and so on (FAIRY_MANAGER_PANEL_U[107]). Only learned active skills
// are kept, each at most once in a list. The clients keep a skill's old id in the list after the skill is raised, so a
// place always stands for the level the fairy knows now.
package fairy

import (
	"context"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
)

const (
	activeSkillKind = 1
	skillLists      = 3
	skillListPlaces = 5
	noSkillList     = -1
	emptyPlace      = -1
)

func (s *Service) learnedActive(f *Fairy, skillID int) int {
	if skillID <= 0 || s.skillData == nil {
		return 0
	}
	for _, learned := range f.SkillFlag {
		if !s.sameSkill(learned, skillID) {
			continue
		}
		if tpl := s.skillData.GetSkill(learned); tpl != nil && int(tpl.Kind) == activeSkillKind {
			return learned
		}
	}
	return 0
}

func (s *Service) skillList(f *Fairy, raw interface{}) [skillListPlaces]int {
	var list [skillListPlaces]int
	entries, _ := raw.(map[string]interface{})
	used := map[int]bool{}
	for place := range list {
		id, _ := intFrom(entries["c"+strconv.Itoa(place)])
		if known := s.learnedActive(f, id); known > 0 && !used[known] {
			list[place], used[known] = known, true
		}
	}
	return list
}

func (s *Service) SetSkillConfig(ctx context.Context, charID, fairyID int64, config map[string]interface{}) error {
	defer s.lock(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return err
	}
	f, ok := state.fairy(fairyID)
	if !ok {
		return ErrFairyMissing
	}
	selected, _ := intFrom(config[skillConfigSel])
	clean := map[string]interface{}{skillConfigSel: clampInt(selected, noSkillList, skillLists-1)}
	for index := 0; index < skillLists; index++ {
		places := make(map[string]interface{}, skillListPlaces)
		for place, id := range s.skillList(f, config[strconv.Itoa(index)]) {
			if id == 0 {
				id = emptyPlace
			}
			places["c"+strconv.Itoa(place)] = id
		}
		clean[strconv.Itoa(index)] = places
	}
	f.Config = clean
	return s.saveState(ctx, charID, state)
}

func (s *Service) BattleSkills(ctx context.Context, charID int64) []int {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil
	}
	f := state.guarding()
	if f == nil {
		return nil
	}
	selected, _ := intFrom(f.Config[skillConfigSel])
	if selected < 0 || selected >= skillLists {
		return nil
	}
	list := s.skillList(f, f.Config[strconv.Itoa(selected)])
	if list == [skillListPlaces]int{} {
		return nil
	}
	return list[:]
}

func changedItems(changes []appitem.InventoryChange) []*domainitem.Item {
	items := make([]*domainitem.Item, 0, len(changes))
	for _, change := range changes {
		if change.Item == nil {
			continue
		}
		item := *change.Item
		if change.Deleted {
			item.StackCount = 0
		}
		items = append(items, &item)
	}
	return items
}
