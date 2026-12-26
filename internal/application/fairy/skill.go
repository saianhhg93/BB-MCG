// Open-sourced by BaoLT

// Kỹ Năng / Học skill.
//
//	onSkill(fairyId, slotId)          learns the skill of a book -> {flag,id,sindex,skill}
//	upFairySkill(fairyId, index)      raises a learned skill 1->2->3 with item 3583 (1 book, then 3)
//	fairySkillConfigChange(id, cfg)   stores the battle order {select, "0".."2": {c0..c4}}
//
// index counts from 1 over the five tabs (tab*4 + button) and is stored as "s1".."s20". A refused call carries the
// number the clients turn into a message in sindex: 1 "Học kỹ năng thất bại", 2 "Thăng cấp kỹ năng thất bại".
// Learning needs the grow level written in the book's req_level (FairySkillCanvas.as) and a skill can be known only once,
// whatever its level. Neither client has a call to remove, lock or replace a learned skill.
package fairy

import (
	"context"
	"errors"
	"strconv"

	domainfairy "mcgame-server/internal/domain/fairy"
	domainitem "mcgame-server/internal/domain/item"
)

const (
	ItemFairySkillUpItem = 3583

	skillMaxLevel   = 3
	skillSlots      = 20
	codeLearnFailed = 1
	codeRaiseFailed = 2
)

var ErrSkillMaxLevel = errors.New("tinh linh: kỹ năng đã đạt cấp tối đa")

type SkillResult struct {
	Flag     bool
	ID       int64
	Sindex   string
	Skill    int
	Code     int
	Guarding bool
	Changed  []*domainitem.Item
}

func skillIndexToSindex(skillIndex int) string {
	return "s" + strconv.Itoa(max(skillIndex, 1))
}

func (s *Service) sameSkill(a, b int) bool {
	if a == b {
		return true
	}
	if s.skillData == nil || a <= 0 || b <= 0 {
		return false
	}
	first, second := s.skillData.GetSkill(a), s.skillData.GetSkill(b)
	return first != nil && second != nil && first.CodeName != "" && first.CodeName == second.CodeName
}

func (s *Service) bookGrowLevel(templateID int) int {
	if s.gameData == nil {
		return 0
	}
	if tpl := s.gameData.GetItem(templateID); tpl != nil {
		return int(tpl.ReqLevel)
	}
	return 0
}

func (s *Service) OnSkill(ctx context.Context, charID, fairyID, skillBookSlotID int64) (*SkillResult, error) {
	defer s.lock(charID)()
	refused := &SkillResult{Code: codeLearnFailed}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	f, ok := state.fairy(fairyID)
	if !ok {
		return refused, ErrFairyMissing
	}
	item := s.bagItem(ctx, charID, skillBookSlotID)
	if item == nil {
		return refused, ErrItemNotFound
	}
	skillID, mapped := SkillItemToTblSkill[item.TemplateID]
	if !mapped {
		return refused, ErrItemNotFound
	}
	if domainfairy.GrowLevel(f.Gexp) < s.bookGrowLevel(item.TemplateID) {
		return refused, ErrGrowLevelLow
	}
	for _, learned := range f.SkillFlag {
		if s.sameSkill(learned, skillID) {
			return refused, ErrSkillDuplicate
		}
	}
	sindex := nextSkillSlot(f)
	if sindex == "" {
		return refused, ErrSkillFailed
	}
	rest, _, err := s.items.ConsumeItemStackByID(ctx, charID, skillBookSlotID, 1)
	if err != nil {
		return refused, err
	}
	f.SkillFlag[sindex] = skillID
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return &SkillResult{
		Flag: true, ID: fairyID, Sindex: sindex, Skill: skillID,
		Guarding: f.State == fairyStateGuard, Changed: []*domainitem.Item{rest},
	}, nil
}

func (s *Service) nextSkillLevel(currentID int) (next, books int, err error) {
	current := s.skillData.GetSkill(currentID)
	if current == nil {
		return 0, 0, ErrSkillFailed
	}
	level := int(current.Level)
	if level >= skillMaxLevel {
		return 0, 0, ErrSkillMaxLevel
	}
	books = 1
	if level == 2 {
		books = 3
	}
	for _, sk := range s.skillData.GetAllSkills() {
		if sk.CodeName == current.CodeName && int(sk.Level) == level+1 {
			return int(sk.ID), books, nil
		}
	}
	return 0, 0, ErrSkillFailed
}

func (s *Service) UpSkill(ctx context.Context, charID, fairyID int64, skillIndex int) (*SkillResult, error) {
	defer s.lock(charID)()
	refused := &SkillResult{Code: codeRaiseFailed}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	f, ok := state.fairy(fairyID)
	if !ok {
		return refused, ErrFairyMissing
	}
	sindex := skillIndexToSindex(skillIndex)
	currentID := f.SkillFlag[sindex]
	if skillIndex < 1 || skillIndex > skillSlots || currentID <= 0 || s.skillData == nil {
		return refused, ErrSkillFailed
	}
	newID, books, err := s.nextSkillLevel(currentID)
	if err != nil {
		return refused, err
	}
	changes, err := s.items.ConsumeCarriedItemsByTemplateID(ctx, charID, ItemFairySkillUpItem, books)
	if err != nil {
		return refused, err
	}
	f.SkillFlag[sindex] = newID
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return &SkillResult{
		Flag: true, ID: fairyID, Sindex: sindex, Skill: newID,
		Guarding: f.State == fairyStateGuard, Changed: changedItems(changes),
	}, nil
}

func nextSkillSlot(f *Fairy) string {
	for i := 1; i <= skillSlots; i++ {
		if key := skillIndexToSindex(i); f.SkillFlag[key] <= 0 {
			return key
		}
	}
	return ""
}
