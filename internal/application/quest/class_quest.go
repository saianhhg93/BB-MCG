// Class quest (type 3, FIX_84) categories, effective finish NPC lookup, daily state, and equal-category offer rolling.
package quest

import (
	"context"
	"encoding/json"
	"sort"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/pkg/gametime"
)

const (
	ClassQuestDailyLimit       = 10
	MsgClassQuestDailyLimit    = "Hôm nay bạn đã nhận đủ 10 nhiệm vụ gia tộc."
	MsgClassQuestAlreadyActive = "Bạn đã nhận được 1 nhiệm vụ gia tộc!"
	MsgClassQuestNotOffered    = "Nhiệm vụ gia tộc này chưa được Đạo Sư giao cho bạn."
	MsgClassQuestNoClan        = "Bạn chưa gia nhập gia tộc."
)

type ClassQuestCategory int

const (
	ClassQuestCatVisit ClassQuestCategory = iota + 1
	ClassQuestCatHerb
	ClassQuestCatSupply
	ClassQuestCatPet
	ClassQuestCatPatrol
	ClassQuestCatTraitor
)

var classQuestCategoryOrder = []ClassQuestCategory{
	ClassQuestCatVisit,
	ClassQuestCatHerb,
	ClassQuestCatSupply,
	ClassQuestCatPet,
	ClassQuestCatPatrol,
	ClassQuestCatTraitor,
}

type classQuestState struct {
	Day   string `json:"day"`
	N     int    `json:"n"`
	D     int    `json:"d"`
	Offer int    `json:"offer"`
}

type ClassQuestPeek struct {
	HasActive      bool
	ActiveQuest    *quest.QuestProgress
	RemainingTurns int
	OutOfTurns     bool
	HasEligible    bool
}

type ClassQuestOfferResult struct {
	Flag           int
	QuestID        int
	QuestRow       map[string]interface{}
	RemainingTurns int
	OutOfTurns     bool
}

func ClassQuestCategoryOf(questID int) (ClassQuestCategory, bool) {
	switch {
	case questID >= 6001 && questID <= 6018:
		return ClassQuestCatVisit, true
	case questID >= 6051 && questID <= 6056:
		return ClassQuestCatHerb, true
	case questID >= 6101 && questID <= 6184:
		return ClassQuestCatSupply, true
	case questID >= 6401 && questID <= 6557:
		return ClassQuestCatPet, true
	case questID >= 6701 && questID <= 6714:
		return ClassQuestCatPatrol, true
	case questID >= 6801 && questID <= 6806:
		return ClassQuestCatTraitor, true
	default:
		return 0, false
	}
}

func IsClassHerbQuest(questID int) bool {
	cat, ok := ClassQuestCategoryOf(questID)
	return ok && cat == ClassQuestCatHerb
}

func IsClassBattleQuest(questID int) bool {
	cat, ok := ClassQuestCategoryOf(questID)
	return ok && (cat == ClassQuestCatPatrol || cat == ClassQuestCatTraitor)
}

func IsClassQuestExcluded(questID int) bool {
	return questID == 6139 || (questID >= 6174 && questID <= 6184)
}

func FindClassMasterNPC(gd *gamedata.Manager, classID int) *models.NpcTemplate {
	if gd == nil || classID <= 0 {
		return nil
	}
	var best *models.NpcTemplate
	for _, npc := range gd.GetAllNPCs() {
		if npc == nil {
			continue
		}
		if int(npc.Type) != int(creature.NPCTypeClassQuest) {
			continue
		}
		if int(npc.ClassID) != classID {
			continue
		}
		if best == nil || npc.ID < best.ID {
			best = npc
		}
	}
	return best
}

func EffectiveFinishNPC(gd *gamedata.Manager, questTpl *models.QuestTemplate, classID int) int {
	if questTpl == nil {
		return 0
	}
	finishNPC := int(questTpl.FinishNPC)
	if int(questTpl.Type) == predef.QuestTypeClass && finishNPC == -1 {
		if master := FindClassMasterNPC(gd, classID); master != nil {
			return int(master.ID)
		}
		return 0
	}
	return finishNPC
}

func (s *Service) FindClassMasterNPC(classID int) *models.NpcTemplate {
	return FindClassMasterNPC(s.gameDataManager, classID)
}

func (s *Service) EffectiveFinishNPC(questTpl *models.QuestTemplate, classID int) int {
	return EffectiveFinishNPC(s.gameDataManager, questTpl, classID)
}

func (s *Service) loadClassQuestState(ctx context.Context, charID int64) (*classQuestState, error) {
	today := gametime.DayKey(s.now())
	st := &classQuestState{Day: today}
	if s.featureRepo != nil {
		rows, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row == nil || row.FeatureKey != domainfeature.FeatureClassQuest || row.State == nil {
				continue
			}
			raw, err := json.Marshal(row.State)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(raw, st); err != nil {
				return nil, err
			}
			break
		}
	} else {
		s.classQuestMemMu.Lock()
		if saved := s.classQuestMem[charID]; saved != nil {
			cp := *saved
			st = &cp
		}
		s.classQuestMemMu.Unlock()
	}
	if st.Day != today {
		st.Day = today
		st.N = 0
		st.D = 0
		st.Offer = 0
	}
	return st, nil
}

func (s *Service) saveClassQuestState(ctx context.Context, charID int64, st *classQuestState) error {
	if st == nil {
		return nil
	}
	if s.featureRepo != nil {
		raw, err := json.Marshal(st)
		if err != nil {
			return err
		}
		var m map[string]interface{}
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  domainfeature.FeatureClassQuest,
			State:       m,
		})
	}
	s.classQuestMemMu.Lock()
	if s.classQuestMem == nil {
		s.classQuestMem = make(map[int64]*classQuestState)
	}
	cp := *st
	s.classQuestMem[charID] = &cp
	s.classQuestMemMu.Unlock()
	return nil
}

func (s *Service) findActiveClassQuestUnlocked(ctx context.Context, charID int64) (*quest.QuestProgress, error) {
	if s.questRepo == nil || s.gameDataManager == nil {
		return nil, nil
	}
	active, err := s.questRepo.FindActiveByCharacter(ctx, charID)
	if err != nil {
		return nil, err
	}
	for _, qp := range active {
		if qp == nil {
			continue
		}
		tpl := s.gameDataManager.GetQuest(qp.QuestID)
		if tpl != nil && int(tpl.Type) == predef.QuestTypeClass {
			return qp, nil
		}
	}
	return nil, nil
}

func (s *Service) GetActiveClassQuest(ctx context.Context, charID int64) (*quest.QuestProgress, error) {
	unlock := s.lockChar(charID)
	defer unlock()
	return s.findActiveClassQuestUnlocked(ctx, charID)
}

func (s *Service) eligibleClassQuests(ctx context.Context, char *character.Character, activeIDs, completedIDs map[int]bool) (map[int]bool, map[ClassQuestCategory][]int) {
	eligibleSet := make(map[int]bool)
	buckets := make(map[ClassQuestCategory][]int)
	if s.gameDataManager == nil || char == nil || char.ClassID <= 0 {
		return eligibleSet, buckets
	}
	for _, tpl := range s.gameDataManager.GetAllQuests() {
		if tpl == nil || int(tpl.Type) != predef.QuestTypeClass {
			continue
		}
		qid := int(tpl.ID)
		if IsClassQuestExcluded(qid) {
			continue
		}
		cat, ok := ClassQuestCategoryOf(qid)
		if !ok {
			continue
		}
		if can, _ := s.CanAcceptQuestWithSnapshot(ctx, char, tpl, activeIDs, completedIDs); !can {
			continue
		}
		eligibleSet[qid] = true
		buckets[cat] = append(buckets[cat], qid)
	}
	for cat := range buckets {
		sort.Ints(buckets[cat])
	}
	return eligibleSet, buckets
}

func (s *Service) loadClassQuestContextUnlocked(ctx context.Context, charID int64) (*character.Character, map[int]bool, map[int]bool, *quest.QuestProgress, error) {
	if s.charRepo == nil {
		return nil, nil, nil, nil, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	activeIDs := make(map[int]bool)
	var activeCQ *quest.QuestProgress
	if s.questRepo != nil {
		active, aErr := s.questRepo.FindActiveByCharacter(ctx, charID)
		if aErr != nil {
			return nil, nil, nil, nil, aErr
		}
		for _, qp := range active {
			if qp == nil {
				continue
			}
			activeIDs[qp.QuestID] = true
			if activeCQ == nil && s.gameDataManager != nil {
				if tpl := s.gameDataManager.GetQuest(qp.QuestID); tpl != nil && int(tpl.Type) == predef.QuestTypeClass {
					_ = s.syncCollectObjectives(ctx, qp)
					activeCQ = qp
				}
			}
		}
	}
	completedIDs := make(map[int]bool)
	if s.questRepo != nil {
		ids, cErr := s.GetCompletedQuestIDs(ctx, charID)
		if cErr != nil {
			return nil, nil, nil, nil, cErr
		}
		for _, id := range ids {
			completedIDs[id] = true
		}
	}
	return char, activeIDs, completedIDs, activeCQ, nil
}

func (s *Service) PeekClassQuestStatus(ctx context.Context, charID int64) (ClassQuestPeek, error) {
	unlock := s.lockChar(charID)
	defer unlock()

	var peek ClassQuestPeek
	char, activeIDs, completedIDs, activeCQ, err := s.loadClassQuestContextUnlocked(ctx, charID)
	if err != nil {
		return peek, err
	}
	st, err := s.loadClassQuestState(ctx, charID)
	if err != nil {
		return peek, err
	}
	rem := ClassQuestDailyLimit - st.N
	if rem < 0 {
		rem = 0
	}
	peek.RemainingTurns = rem
	peek.OutOfTurns = st.N >= ClassQuestDailyLimit
	if activeCQ != nil {
		peek.HasActive = true
		peek.ActiveQuest = activeCQ
		return peek, nil
	}
	eligibleSet, _ := s.eligibleClassQuests(ctx, char, activeIDs, completedIDs)
	peek.HasEligible = len(eligibleSet) > 0
	return peek, nil
}

func (s *Service) OfferClassQuest(ctx context.Context, charID int64) (*ClassQuestOfferResult, error) {
	unlock := s.lockChar(charID)
	defer unlock()

	char, activeIDs, completedIDs, activeCQ, err := s.loadClassQuestContextUnlocked(ctx, charID)
	if err != nil {
		return nil, err
	}
	st, err := s.loadClassQuestState(ctx, charID)
	if err != nil {
		return nil, err
	}
	rem := ClassQuestDailyLimit - st.N
	if rem < 0 {
		rem = 0
	}
	if activeCQ != nil {
		return &ClassQuestOfferResult{Flag: 2, RemainingTurns: rem}, nil
	}
	if st.N >= ClassQuestDailyLimit {
		return &ClassQuestOfferResult{Flag: 3, RemainingTurns: 0, OutOfTurns: true}, nil
	}
	eligibleSet, buckets := s.eligibleClassQuests(ctx, char, activeIDs, completedIDs)
	if len(eligibleSet) == 0 {
		return &ClassQuestOfferResult{Flag: 3, RemainingTurns: rem}, nil
	}

	offerID := st.Offer
	if offerID <= 0 || !eligibleSet[offerID] {
		nonEmpty := make([]ClassQuestCategory, 0, len(classQuestCategoryOrder))
		for _, cat := range classQuestCategoryOrder {
			if len(buckets[cat]) > 0 {
				nonEmpty = append(nonEmpty, cat)
			}
		}
		pickedCat := nonEmpty[s.roll(len(nonEmpty))]
		bucket := buckets[pickedCat]
		offerID = bucket[s.roll(len(bucket))]
		st.Offer = offerID
		if err := s.saveClassQuestState(ctx, charID, st); err != nil {
			return nil, err
		}
	}

	qp := &quest.QuestProgress{
		CharacterID: char.ID,
		QuestID:     offerID,
		Status:      quest.QuestStatusActive,
		Objectives:  s.GetInitialObjectives(offerID),
	}
	row := s.EnrichQuestDTO(ctx, qp)
	row["qid"] = offerID
	row["state"] = 102
	if data, ok := row["data"].(map[string]interface{}); ok {
		data["color"] = row["c"]
	}
	row["clsData"] = map[string]interface{}{"num": st.D}
	return &ClassQuestOfferResult{
		Flag:           1,
		QuestID:        offerID,
		QuestRow:       row,
		RemainingTurns: rem,
	}, nil
}

func (s *Service) CanShowClassQuestMarker(ctx context.Context, char *character.Character, activeIDs, completedIDs map[int]bool) bool {
	if s == nil || char == nil || char.ClassID <= 0 || s.gameDataManager == nil {
		return false
	}
	for qid := range activeIDs {
		if tpl := s.gameDataManager.GetQuest(qid); tpl != nil && int(tpl.Type) == predef.QuestTypeClass {
			return false
		}
	}
	st, err := s.loadClassQuestState(ctx, char.ID)
	if err != nil || st.N >= ClassQuestDailyLimit {
		return false
	}
	eligibleSet, _ := s.eligibleClassQuests(ctx, char, activeIDs, completedIDs)
	return len(eligibleSet) > 0
}
