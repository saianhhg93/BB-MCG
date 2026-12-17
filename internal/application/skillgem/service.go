// Skill Gems application service handling catalog loading, unlocking checks, socketing, and removal.
package skillgem

import (
	"context"
	"sort"
	"strconv"
	"strings"

	appitem "mcgame-server/internal/application/item"
	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const skillBookItemType = 505

type BookEntry struct {
	Tid   int `json:"tid"`
	Sid   int `json:"sid"`
	Level int `json:"level"`
	Cls   int `json:"cls"`
	Shop  int `json:"shop"`
}

type Service struct {
	featureRepo      domainfeature.Repository
	charRepo         domainchar.Repository
	itemService      *appitem.Service
	stoneSealService *appstoneseal.Service
	gameData         *gamedata.Manager
	log              *zap.Logger
}

func NewService(
	featureRepo domainfeature.Repository,
	charRepo domainchar.Repository,
	itemService *appitem.Service,
	stoneSealService *appstoneseal.Service,
	gameData *gamedata.Manager,
	log *zap.Logger,
) *Service {
	if log == nil {
		log = zap.NewNop()
	}
	return &Service{
		featureRepo:      featureRepo,
		charRepo:         charRepo,
		itemService:      itemService,
		stoneSealService: stoneSealService,
		gameData:         gameData,
		log:              log,
	}
}

func parseReqClass(raw string) int {
	trimmed := strings.Trim(strings.TrimSpace(raw), "|")
	if trimmed == "" {
		return 0
	}
	parts := strings.Split(trimmed, "|")
	for _, p := range parts {
		if v, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && v >= 1 && v <= 6 {
			return v
		}
	}
	return 0
}

func stripBookPrefix(name string) string {
	trimmed := strings.TrimSpace(name)
	for _, prefix := range []string{
		"Sách Kỹ Năng - ",
		"Sách Kỹ Năng- ",
		"Sách kỹ năng - ",
		"Sách kỹ năng- ",
		"Sách Kỹ Năng -",
		"Sách Kỹ Năng-",
	} {
		if strings.HasPrefix(trimmed, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix))
		}
	}
	return trimmed
}

func (s *Service) buildBooks() ([]BookEntry, map[int]BookEntry) {
	books := make([]BookEntry, 0)
	byTid := make(map[int]BookEntry)
	if s.gameData == nil {
		return books, byTid
	}
	allSkills := s.gameData.GetAllSkills()
	skillByID := make(map[int]*models.SkillTemplate, len(allSkills))
	skillByName := make(map[string]*models.SkillTemplate, len(allSkills))
	for _, sk := range allSkills {
		if sk == nil {
			continue
		}
		skillByID[int(sk.ID)] = sk
		key := strings.ToLower(strings.TrimSpace(sk.Name))
		if existing, exists := skillByName[key]; !exists || int(sk.Level) < int(existing.Level) {
			skillByName[key] = sk
		}
	}
	for _, tpl := range s.gameData.GetAllItemTemplates() {
		if tpl == nil || int(tpl.Type) != skillBookItemType {
			continue
		}
		var matched *models.SkillTemplate
		if tpl.SkillID > 0 {
			matched = skillByID[int(tpl.SkillID)]
		}
		if matched == nil {
			cleanName := strings.ToLower(stripBookPrefix(tpl.Name))
			matched = skillByName[cleanName]
		}
		sid := int(tpl.SkillID)
		lvl := int(tpl.Level)
		if lvl <= 0 {
			lvl = 1
		}
		cls := parseReqClass(tpl.ReqClass)
		if matched != nil {
			sid = int(matched.ID)
			if matched.Level > 0 {
				lvl = int(matched.Level)
			}
			if parsedCls := parseReqClass(matched.ReqClass); parsedCls > 0 {
				cls = parsedCls
			}
		}
		entry := BookEntry{
			Tid:   int(tpl.ID),
			Sid:   sid,
			Level: lvl,
			Cls:   cls,
			Shop:  0,
		}
		books = append(books, entry)
		byTid[entry.Tid] = entry
	}
	sort.Slice(books, func(i, j int) bool {
		return books[i].Tid < books[j].Tid
	})
	return books, byTid
}

func (s *Service) loadGemsState(ctx context.Context, charID int64) (map[string]interface{}, error) {
	if s.featureRepo == nil {
		return map[string]interface{}{}, nil
	}
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]interface{})
	for _, st := range states {
		if st != nil && st.FeatureKey == domainfeature.FeatureSkillGems && st.State != nil {
			for _, k := range []string{"3", "7"} {
				if v, ok := st.State[k].(map[string]interface{}); ok && v != nil {
					out[k] = v
				}
			}
			break
		}
	}
	return out, nil
}

func (s *Service) saveGemsState(ctx context.Context, charID int64, gems map[string]interface{}) error {
	if s.featureRepo == nil {
		return pkgerrors.ErrSystemError
	}
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureSkillGems,
		State:       gems,
	})
}

func toIntVal(raw interface{}) int {
	switch v := raw.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

func isStoneSealUnlocked(stoneSealData map[string]interface{}, equipSid int) bool {
	if stoneSealData == nil {
		return false
	}
	entry, ok := stoneSealData[strconv.Itoa(equipSid)].(map[string]interface{})
	if !ok || entry == nil {
		return false
	}
	if toIntVal(entry["lvl"]) < 5 {
		return false
	}
	holes, ok := entry["data"].(map[string]interface{})
	if !ok || holes == nil {
		return false
	}
	filled := 0
	for i := 1; i <= 10; i++ {
		if toIntVal(holes["s"+strconv.Itoa(i)]) > 0 {
			filled++
		}
	}
	return filled >= 10
}

func (s *Service) hasValidEquippedTarget(ctx context.Context, charID int64, equipSid int) bool {
	if s.itemService == nil {
		return false
	}
	allItems, err := s.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return false
	}
	for _, it := range allItems {
		if it == nil || it.SlotType != domainitem.SlotTypeEquipped {
			continue
		}
		tpl := s.itemService.GetEquipmentTemplate(it.TemplateID)
		if it.CalculateSID() == equipSid || (tpl != nil && int(tpl.Position) == equipSid) {
			return it.Durability == nil || *it.Durability > 0
		}
	}
	return false
}

func (s *Service) resolveBookItem(ctx context.Context, charID, rowID int64, isTempBag bool) (*domainitem.Item, error) {
	if s.itemService == nil {
		return nil, pkgerrors.ErrSystemError
	}
	if !isTempBag {
		return s.itemService.GetItemByID(ctx, charID, rowID)
	}
	allItems, err := s.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return nil, err
	}
	for _, it := range allItems {
		if it == nil || it.SlotType != domainitem.SlotTypeTempBag {
			continue
		}
		if it.SlotIndex == int(rowID) || it.CalculateSID() == int(rowID) || it.ID == rowID {
			return it, nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (s *Service) Init(ctx context.Context, charID int64) (map[string]interface{}, error) {
	books, _ := s.buildBooks()
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil {
		return nil, err
	}
	var stoneSealData map[string]interface{}
	if s.stoneSealService != nil {
		stoneSealData, _ = s.stoneSealService.GetData(ctx, charID)
	}
	s.annotateGemEntries(ctx, charID, gems, stoneSealData)
	return map[string]interface{}{
		"books": books,
		"gems":  gems,
	}, nil
}

type SetSlotUpdate struct {
	ItemID         int64
	SlotSID        int
	RemainingStack int
	Deleted        bool
	IsTempBag      bool
}

func (s *Service) annotateGemEntries(ctx context.Context, charID int64, gems map[string]interface{}, stoneSealData map[string]interface{}) {
	for _, k := range []string{"3", "7"} {
		entry, ok := gems[k].(map[string]interface{})
		if !ok || entry == nil {
			continue
		}
		equipSid, _ := strconv.Atoi(k)
		entry["on"] = isStoneSealUnlocked(stoneSealData, equipSid) && s.hasValidEquippedTarget(ctx, charID, equipSid)
	}
}

func (s *Service) HasActiveGemSkill(ctx context.Context, charID int64, skillID int) (bool, error) {
	if skillID <= 0 {
		return false, nil
	}
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil || len(gems) == 0 {
		return false, err
	}
	var stoneSealData map[string]interface{}
	if s.stoneSealService != nil {
		stoneSealData, _ = s.stoneSealService.GetData(ctx, charID)
	}
	s.annotateGemEntries(ctx, charID, gems, stoneSealData)
	for _, k := range []string{"3", "7"} {
		entry, ok := gems[k].(map[string]interface{})
		if !ok || entry == nil {
			continue
		}
		active, _ := entry["on"].(bool)
		if active && toIntVal(entry["sid"]) == skillID {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) Set(ctx context.Context, charID int64, equipSid int, rowID int64, isTempBag bool) (map[string]interface{}, error) {
	res, _, err := s.SetWithSlotUpdate(ctx, charID, equipSid, rowID, isTempBag)
	return res, err
}

func (s *Service) SetWithSlotUpdate(ctx context.Context, charID int64, equipSid int, rowID int64, isTempBag bool) (map[string]interface{}, *SetSlotUpdate, error) {
	if equipSid != 3 && equipSid != 7 {
		return map[string]interface{}{"flag": false, "type": 1}, nil, nil
	}
	if s.stoneSealService == nil || s.charRepo == nil || s.itemService == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	stoneSealData, err := s.stoneSealService.GetData(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	if !isStoneSealUnlocked(stoneSealData, equipSid) {
		return map[string]interface{}{"flag": false, "type": 2}, nil, nil
	}
	if !s.hasValidEquippedTarget(ctx, charID, equipSid) {
		return map[string]interface{}{"flag": false, "type": 3}, nil, nil
	}
	bookItem, err := s.resolveBookItem(ctx, charID, rowID, isTempBag)
	if err != nil || bookItem == nil || bookItem.StackCount < 1 {
		return map[string]interface{}{"flag": false, "type": 4}, nil, nil
	}
	_, byTid := s.buildBooks()
	book, exists := byTid[bookItem.TemplateID]
	if !exists {
		return map[string]interface{}{"flag": false, "type": 4}, nil, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, pkgerrors.ErrNotFound
	}
	if book.Cls > 0 && book.Cls == char.ClassID {
		return map[string]interface{}{"flag": false, "type": 5}, nil, nil
	}
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	otherKey := "7"
	if equipSid == 7 {
		otherKey = "3"
	}
	if otherMap, ok := gems[otherKey].(map[string]interface{}); ok && otherMap != nil {
		if toIntVal(otherMap["tid"]) == book.Tid {
			return map[string]interface{}{"flag": false, "type": 6}, nil, nil
		}
	}
	bookID := bookItem.ID
	bookSlotSID := bookItem.CalculateSID()
	bookTplID := bookItem.TemplateID
	bookType := bookItem.ItemType
	bookBound := bookItem.IsBound
	bookColor := bookItem.ColorCode
	bookSlotType := bookItem.SlotType
	bookSlotIdx := bookItem.SlotIndex
	updatedItem, deleted, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, bookItem.ID, 1)
	if consErr != nil {
		return map[string]interface{}{"flag": false, "type": 4}, nil, nil
	}
	gems[strconv.Itoa(equipSid)] = map[string]interface{}{
		"tid":   book.Tid,
		"sid":   book.Sid,
		"level": book.Level,
		"on":    true,
	}
	s.annotateGemEntries(ctx, charID, gems, stoneSealData)
	if err := s.saveGemsState(ctx, charID, gems); err != nil {
		if deleted {
			_, _ = s.itemService.AddItemWithBindAndColorAtSlot(ctx, charID, bookTplID, bookType, 1, bookBound, bookColor, bookSlotType, bookSlotIdx)
		} else {
			_, _ = s.itemService.AddItemWithBindAndColor(ctx, charID, bookTplID, bookType, 1, bookBound, bookColor)
		}
		return nil, nil, err
	}
	remStack := 0
	if !deleted && updatedItem != nil {
		remStack = updatedItem.StackCount
	}
	slotUpdate := &SetSlotUpdate{
		ItemID:         bookID,
		SlotSID:        bookSlotSID,
		RemainingStack: remStack,
		Deleted:        deleted,
		IsTempBag:      isTempBag,
	}
	return map[string]interface{}{
		"flag": true,
		"gems": gems,
		"data": stoneSealData,
	}, slotUpdate, nil
}

func (s *Service) Remove(ctx context.Context, charID int64, equipSid int) (map[string]interface{}, error) {
	if equipSid != 3 && equipSid != 7 {
		return map[string]interface{}{"flag": false, "type": 1}, nil
	}
	if s.stoneSealService == nil {
		return nil, pkgerrors.ErrSystemError
	}
	stoneSealData, err := s.stoneSealService.GetData(ctx, charID)
	if err != nil {
		return nil, err
	}
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil {
		return nil, err
	}
	slotKey := strconv.Itoa(equipSid)
	if _, exists := gems[slotKey]; !exists {
		return map[string]interface{}{"flag": false, "type": 2}, nil
	}
	delete(gems, slotKey)
	s.annotateGemEntries(ctx, charID, gems, stoneSealData)
	if err := s.saveGemsState(ctx, charID, gems); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"flag": true,
		"gems": gems,
		"data": stoneSealData,
	}, nil
}
