// FIX_86 Part C: rule error helpers, claim result types, and catalog-backed quest resolvers for Tet 2027.
package festival

import (
	"errors"
	"fmt"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type RuleError struct {
	Message string
	Err     error
}

func (e *RuleError) Error() string { return e.Message }
func (e *RuleError) Unwrap() error { return e.Err }

func UserMessage(err error) string {
	var re *RuleError
	if errors.As(err, &re) && re.Message != "" {
		return re.Message
	}
	return "Không thể thực hiện yêu cầu sự kiện Tết lúc này."
}

type ClaimResult struct {
	Action        string
	Message       string
	Char          *character.Character
	OldLevel      int
	LeveledUp     bool
	ExpGained     int64
	CurrencyKey   string
	CurrencyDelta int64
	CurrencyTotal int64
	Pet           *domainpet.Pet
	PetLeveledUp  bool
	Ledger        *appitem.Ledger
}

type RollbackError struct {
	Err    error
	Ledger *appitem.Ledger
}

func (e *RollbackError) Error() string { return e.Err.Error() }
func (e *RollbackError) Unwrap() error { return e.Err }

func wrapRollbackErr(err error, ledger *appitem.Ledger) error {
	if err == nil || ledger == nil {
		return err
	}
	return &RollbackError{Err: err, Ledger: ledger}
}

func ExtractRollbackLedger(err error) *appitem.Ledger {
	var rb *RollbackError
	if errors.As(err, &rb) {
		return rb.Ledger
	}
	return nil
}

func formatRequirementItems(reqs []tetRequirement) []string {
	out := make([]string, 0, len(reqs))
	for _, req := range reqs {
		out = append(out, fmt.Sprintf("%d:%d", req.templateID, req.qty))
	}
	return out
}

func formatGrantItems(grants []appitem.BagGrant) []string {
	out := make([]string, 0, len(grants))
	for _, g := range grants {
		out = append(out, fmt.Sprintf("%d:%d", g.TemplateID, g.Count))
	}
	return out
}

func (s *Service) logRefusal(charID int64, action, reason string) {
	s.logger.Info("Tet claim refused",
		zap.Int64("character_id", charID),
		zap.String("action", action),
		zap.String("reason", reason))
}

func (s *Service) resolveLuckyMoneyTemplate(level int) (*models.QuestTemplate, error) {
	templates := make([]*models.QuestTemplate, 0, len(TetLuckyMoneyQuestIDs))
	minLv, maxLv := 9999, 0
	for _, qid := range TetLuckyMoneyQuestIDs {
		tpl := s.gameData.GetQuest(qid)
		if tpl == nil || tpl.MoneyNum <= 0 || (int(tpl.MoneyType) != 1 && int(tpl.MoneyType) != 3) {
			s.logger.Error("Tet lucky money quest data invalid", zap.Int("quest_id", qid))
			return nil, &RuleError{Message: "Dữ liệu sự kiện Tết không đầy đủ, vui lòng thử lại sau."}
		}
		if int(tpl.MinLevel) < minLv {
			minLv = int(tpl.MinLevel)
		}
		if int(tpl.MaxLevel) > maxLv {
			maxLv = int(tpl.MaxLevel)
		}
		templates = append(templates, tpl)
	}
	for _, tpl := range templates {
		if int(tpl.MinLevel) <= level && level <= int(tpl.MaxLevel) {
			return tpl, nil
		}
	}
	return nil, &RuleError{Message: fmt.Sprintf("Yêu cầu cấp độ từ %d đến %d để nhận lì xì.", minLv, maxLv)}
}

func (s *Service) resolveWordExchangeSpec(wordCount int, level int) ([]tetRequirement, int, int, error) {
	var qid, bagTID int
	var reqs []tetRequirement
	switch wordCount {
	case 2:
		qid, bagTID = TetWord2QuestID, TetBag2Words
		reqs = []tetRequirement{
			{templateID: TetItemMoi, qty: 1, label: "chữ Mới"},
			{templateID: TetItemNam, qty: 1, label: "chữ Năm"},
		}
	case 3:
		qid, bagTID = TetWord3QuestID, TetBag3Words
		reqs = []tetRequirement{
			{templateID: TetItemMoi, qty: 1, label: "chữ Mới"},
			{templateID: TetItemNam, qty: 1, label: "chữ Năm"},
			{templateID: TetItemVui, qty: 1, label: "chữ Vui"},
		}
	case 4:
		qid, bagTID = TetWord4QuestID, TetBag4Words
		reqs = []tetRequirement{
			{templateID: TetItemMoi, qty: 1, label: "chữ Mới"},
			{templateID: TetItemNam, qty: 1, label: "chữ Năm"},
			{templateID: TetItemVui, qty: 1, label: "chữ Vui"},
			{templateID: TetItemVe, qty: 1, label: "chữ Vẻ"},
		}
	default:
		return nil, 0, 0, &RuleError{Message: "Lựa chọn đổi chữ không hợp lệ."}
	}
	tpl := s.gameData.GetQuest(qid)
	bagQty := s.cfg.WordBagCount(wordCount)
	if tpl == nil || s.gameData.GetItem(bagTID) == nil || bagQty <= 0 {
		s.logger.Error("Tet word exchange data invalid", zap.Int("quest_id", qid), zap.Int("bag_id", bagTID))
		return nil, 0, 0, &RuleError{Message: "Dữ liệu sự kiện Tết không đầy đủ, vui lòng thử lại sau."}
	}
	if level < int(tpl.MinLevel) || level > int(tpl.MaxLevel) {
		return nil, 0, 0, &RuleError{Message: fmt.Sprintf("Yêu cầu cấp độ từ %d đến %d để đổi chữ.", int(tpl.MinLevel), int(tpl.MaxLevel))}
	}
	return reqs, bagTID, bagQty, nil
}

func (s *Service) resolveCandyTemplate(level int) (*models.QuestTemplate, error) {
	if s.gameData.GetItem(TetItemBanner) == nil {
		s.logger.Error("Tet candy reward item missing", zap.Int("item_id", TetItemBanner))
		return nil, &RuleError{Message: "Dữ liệu sự kiện Tết không đầy đủ, vui lòng thử lại sau."}
	}
	templates := make([]*models.QuestTemplate, 0, len(TetCandyQuestIDs))
	minLv, maxLv := 9999, 0
	for _, qid := range TetCandyQuestIDs {
		tpl := s.gameData.GetQuest(qid)
		if tpl == nil || tpl.AwardExpRe <= 0 {
			s.logger.Error("Tet candy quest data invalid", zap.Int("quest_id", qid))
			return nil, &RuleError{Message: "Dữ liệu sự kiện Tết không đầy đủ, vui lòng thử lại sau."}
		}
		if int(tpl.MinLevel) < minLv {
			minLv = int(tpl.MinLevel)
		}
		if int(tpl.MaxLevel) > maxLv {
			maxLv = int(tpl.MaxLevel)
		}
		templates = append(templates, tpl)
	}
	for _, tpl := range templates {
		if int(tpl.MinLevel) <= level && level <= int(tpl.MaxLevel) {
			return tpl, nil
		}
	}
	return nil, &RuleError{Message: fmt.Sprintf("Yêu cầu cấp độ từ %d đến %d để nộp kẹo.", minLv, maxLv)}
}
