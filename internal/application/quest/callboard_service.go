// FIX_77 Part B1-B2: persists CallBoard state (day, board slots, refresh count, active colors)
// in player.character_feature_states under FeatureCallboard, enforcing daily limits and MAX_CALLBOARD_QUEST_NUM.
package quest

import (
	"context"
	"errors"
	"math/rand"
	"strconv"

	"mcgame-server/internal/domain/character"
	pkgitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	MaxCallBoardActiveQuests = 4
	MaxCallBoardRefreshes    = 4
	MsgCallBoardLimitReached = "Nhiệm vụ nhận đã đạt đến giới hạn!"
)

func (s *Service) rollCallBoardColor() int {
	var r int
	if s != nil && s.rngFn != nil {
		r = s.roll(100)
	} else {
		return rollRandomCallBoardColor()
	}
	if r < 50 {
		return 0
	}
	if r < 85 {
		return 1
	}
	return 2
}

func (s *Service) selectCallBoardCandidates(ctx context.Context, char *character.Character) ([]*models.QuestTemplate, error) {
	if s.gameDataManager == nil {
		return nil, errors.New("game data manager not set")
	}
	if char == nil {
		return nil, errors.New("character not found")
	}
	activeQuests, err := s.questRepo.FindActiveByCharacter(ctx, char.ID)
	if err != nil {
		return nil, err
	}
	activeIDs := make(map[int]bool, len(activeQuests))
	for _, q := range activeQuests {
		activeIDs[q.QuestID] = true
	}
	completedIDs, err := s.GetCompletedQuestIDs(ctx, char.ID)
	if err != nil {
		return nil, err
	}
	completedMap := make(map[int]bool, len(completedIDs))
	for _, id := range completedIDs {
		completedMap[id] = true
	}
	allQuests := s.gameDataManager.GetAllQuests()
	candidates := make([]*models.QuestTemplate, 0)
	for _, q := range allQuests {
		if q == nil || int(q.Type) != predef.QuestTypeCallboard {
			continue
		}
		if ok, _ := s.CanAcceptQuestWithSnapshot(ctx, char, q, activeIDs, completedMap); !ok {
			continue
		}
		candidates = append(candidates, q)
	}
	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})
	if len(candidates) > 10 {
		candidates = candidates[:10]
	}
	return candidates, nil
}

func (s *Service) GetAvailableQuestsForCallBoard(ctx context.Context, charID int64, level int) ([]*models.QuestTemplate, error) {
	var char *character.Character
	if s.charRepo != nil {
		c, err := s.charRepo.FindByID(ctx, charID)
		if err != nil {
			return nil, err
		}
		char = c
	}
	if char == nil {
		char = &character.Character{ID: charID, Level: level, Gender: questGenderNone}
	}
	return s.selectCallBoardCandidates(ctx, char)
}

func (s *Service) SaveCallBoardSession(charID int64, questIDs []int) {
	ctx := context.Background()
	st, err := s.loadCallBoardState(ctx, charID)
	if err != nil {
		return
	}
	slots := make([]callBoardSlot, 0, len(questIDs))
	for _, id := range questIDs {
		slots = append(slots, callBoardSlot{ID: id, Color: 0, Taken: false})
	}
	st.Quests = slots
	st.Issued = len(slots) > 0
	_ = s.saveCallBoardState(ctx, charID, st)
}

func (s *Service) SaveCallBoardColors(charID int64, colors map[int]int) {
	ctx := context.Background()
	st, err := s.loadCallBoardState(ctx, charID)
	if err != nil {
		return
	}
	for i := range st.Quests {
		if c, ok := colors[st.Quests[i].ID]; ok {
			st.Quests[i].Color = c
		}
	}
	_ = s.saveCallBoardState(ctx, charID, st)
}

func (s *Service) GetCallBoardColorOrDefault(charID int64, questID int, fallback int) int {
	st, err := s.loadCallBoardState(context.Background(), charID)
	if err != nil {
		return fallback
	}
	if c, ok := st.Active[strconv.Itoa(questID)]; ok {
		return c
	}
	for _, q := range st.Quests {
		if q.ID == questID {
			return q.Color
		}
	}
	return fallback
}

func (s *Service) GetCallBoardQuestID(charID int64, sIndex int) (int, error) {
	st, err := s.loadCallBoardState(context.Background(), charID)
	if err != nil {
		return 0, err
	}
	if sIndex < 1 || sIndex > len(st.Quests) {
		return 0, pkgerrors.ErrInvalidArgs
	}
	slot := st.Quests[sIndex-1]
	if slot.Taken {
		return 0, pkgerrors.ErrNotFound
	}
	return slot.ID, nil
}

func (s *Service) LoadCallBoard(ctx context.Context, charID int64) ([]*models.QuestTemplate, error) {
	unlock := s.lockChar(charID)
	defer unlock()

	st, err := s.loadCallBoardState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if st.Issued {
		if s.gameDataManager == nil {
			return []*models.QuestTemplate{}, nil
		}
		activeQuests, _ := s.questRepo.FindActiveByCharacter(ctx, charID)
		activeMap := make(map[int]bool, len(activeQuests))
		for _, q := range activeQuests {
			activeMap[q.QuestID] = true
		}
		kept := make([]callBoardSlot, 0, len(st.Quests))
		list := make([]*models.QuestTemplate, 0, len(st.Quests))
		for _, slot := range st.Quests {
			if slot.Taken || activeMap[slot.ID] {
				continue
			}
			tpl := s.gameDataManager.GetQuest(slot.ID)
			if tpl == nil {
				continue
			}
			kept = append(kept, slot)
			list = append(list, tpl)
		}
		st.Quests = kept
		st.Issued = true
		_ = s.saveCallBoardState(ctx, charID, st)
		return list, nil
	}

	var char *character.Character
	if s.charRepo != nil {
		char, err = s.charRepo.FindByID(ctx, charID)
		if err != nil {
			return nil, err
		}
	}
	if char == nil {
		return []*models.QuestTemplate{}, nil
	}
	list, err := s.selectCallBoardCandidates(ctx, char)
	if err != nil {
		return nil, err
	}
	slots := make([]callBoardSlot, 0, len(list))
	for _, q := range list {
		slots = append(slots, callBoardSlot{ID: int(q.ID), Color: s.rollCallBoardColor()})
	}
	st.Quests = slots
	st.Issued = len(slots) > 0
	if err := s.saveCallBoardState(ctx, charID, st); err != nil {
		return nil, err
	}
	return list, nil
}

func (s *Service) RefreshCallBoard(ctx context.Context, charID int64, refreshType int) (*pkgitem.Item, map[string]interface{}, error) {
	itemID, fixedColor, isRandom, ok := resolveCallBoardRefreshSpec(refreshType)
	if !ok {
		return nil, nil, pkgerrors.ErrInvalidArgs
	}
	unlock := s.lockChar(charID)
	defer unlock()

	st, err := s.loadCallBoardState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	if st.Refreshes >= MaxCallBoardRefreshes {
		return nil, map[string]interface{}{"f": false, "t": 1}, nil
	}
	if s.charRepo == nil {
		return nil, nil, errors.New("character repo not set")
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	candidates, err := s.selectCallBoardCandidates(ctx, char)
	if err != nil {
		return nil, nil, err
	}
	if len(candidates) == 0 {
		return nil, map[string]interface{}{"f": false, "t": 3}, nil
	}
	itemConsumed, err := s.itemService.ConsumeItemByTemplateID(ctx, charID, itemID)
	if err != nil {
		return nil, nil, err
	}
	if itemConsumed == nil {
		return nil, map[string]interface{}{"f": false, "t": 2}, nil
	}

	slots := make([]callBoardSlot, 0, len(candidates))
	questList := make([]map[string]interface{}, 0, len(candidates))
	for i, q := range candidates {
		qColor := fixedColor
		if isRandom {
			qColor = s.rollCallBoardColor()
		}
		slots = append(slots, callBoardSlot{ID: int(q.ID), Color: qColor})
		questList = append(questList, map[string]interface{}{
			"id":     int(q.ID),
			"qid":    strconv.Itoa(int(q.ID)),
			"state":  102,
			"sIndex": i + 1,
			"c":      qColor,
			"data":   q.ToDTO(),
		})
	}
	st.Quests = slots
	st.Issued = true
	st.Refreshes++
	if err := s.saveCallBoardState(ctx, charID, st); err != nil {
		_, _ = s.itemService.AddItemWithBind(ctx, charID, itemID, pkgitem.ItemTypeConsumable, 1, itemConsumed.IsBound)
		return nil, nil, err
	}

	s.logger.Info("RefreshCallBoard success",
		zap.Int("returned", len(candidates)),
		zap.Int("refresh_type", refreshType))
	return itemConsumed, map[string]interface{}{"f": true, "n": 10, "data": questList}, nil
}

func (s *Service) countActiveCallBoardQuests(ctx context.Context, charID int64) (int, error) {
	if s.gameDataManager == nil {
		return 0, nil
	}
	active, err := s.questRepo.FindActiveByCharacter(ctx, charID)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, qp := range active {
		if qp == nil || qp.Status != domainquest.QuestStatusActive {
			continue
		}
		if tpl := s.gameDataManager.GetQuest(qp.QuestID); tpl != nil && int(tpl.Type) == predef.QuestTypeCallboard {
			count++
		}
	}
	return count, nil
}

func (s *Service) recordCallBoardAccepted(ctx context.Context, charID int64, questID int) error {
	st, err := s.loadCallBoardState(ctx, charID)
	if err != nil {
		return err
	}
	color := 0
	for i := range st.Quests {
		if st.Quests[i].ID == questID {
			color = st.Quests[i].Color
			st.Quests[i].Taken = true
			break
		}
	}
	st.Active[strconv.Itoa(questID)] = color
	return s.saveCallBoardState(ctx, charID, st)
}

func (s *Service) clearCallBoardActive(ctx context.Context, charID int64, questID int) error {
	st, err := s.loadCallBoardState(ctx, charID)
	if err != nil {
		return err
	}
	key := strconv.Itoa(questID)
	if _, exists := st.Active[key]; !exists {
		return nil
	}
	delete(st.Active, key)
	return s.saveCallBoardState(ctx, charID, st)
}

func (s *Service) revertCallBoardAccepted(ctx context.Context, charID int64, questID int) error {
	st, err := s.loadCallBoardState(ctx, charID)
	if err != nil {
		return err
	}
	changed := false
	key := strconv.Itoa(questID)
	if _, exists := st.Active[key]; exists {
		delete(st.Active, key)
		changed = true
	}
	for i := range st.Quests {
		if st.Quests[i].ID == questID && st.Quests[i].Taken {
			st.Quests[i].Taken = false
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return s.saveCallBoardState(ctx, charID, st)
}
