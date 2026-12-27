package quest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	MsgFeatureNotOpen  = "Tính năng này chưa mở."
	MsgAreaNotOpen     = "Khu vực này hiện chưa mở."
	MsgNotEnoughSilver = "Không đủ bạc."
	MsgQuestNotReady   = "Chưa hoàn thành mục tiêu nhiệm vụ."
	MsgChooseOneReward = "Hãy chọn 1 phần thưởng."
	MsgBagFull         = "Túi đồ đã đầy, hãy dọn chỗ trống trước khi trả nhiệm vụ."
	MsgPetSlotsFull    = "Số lượng thú cưng đã đạt tối đa."
)

var closedAreaTicketQuests = map[int]bool{
	3979:  true,
	4702:  true,
	50332: true,
}

const testClosedQuestID = 1102

type DailyActSpender interface {
	SpendVitality(ctx context.Context, charID int64, amount int) (bool, int, time.Time, error)
	RefundVitality(ctx context.Context, charID int64, day time.Time, amount int) error
}

type AcceptFeeInfo struct {
	Type              int
	Amount            int64
	VitalityRemaining int
}

func (s *Service) SetDailyActSpender(sp DailyActSpender) {
	s.dailyActSpender = sp
}

type QuestRuleError struct {
	Message string
	Err     error
}

func (e *QuestRuleError) Error() string {
	return e.Message
}

func (e *QuestRuleError) Unwrap() error {
	return e.Err
}

type QuestRollbackError struct {
	Err    error
	Ledger *item.Ledger
}

func (e *QuestRollbackError) Error() string {
	return e.Err.Error()
}

func (e *QuestRollbackError) Unwrap() error {
	return e.Err
}

func ExtractRollbackLedger(err error) *item.Ledger {
	var rb *QuestRollbackError
	if errors.As(err, &rb) {
		return rb.Ledger
	}
	return nil
}

func wrapRollbackErr(err error, ledger *item.Ledger) error {
	if err == nil || ledger == nil {
		return err
	}
	return &QuestRollbackError{Err: err, Ledger: ledger}
}

func RuleErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var ruleErr *QuestRuleError
	if errors.As(err, &ruleErr) && ruleErr.Message != "" {
		return ruleErr.Message
	}
	switch {
	case errors.Is(err, pkgerrors.ErrInventoryFull):
		return MsgBagFull
	case errors.Is(err, pkgerrors.ErrInsufficientFunds):
		return MsgNotEnoughSilver
	default:
		return "Không thể thực hiện yêu cầu nhiệm vụ này."
	}
}

func (s *Service) lockChar(charID int64) func() {
	v, _ := s.charLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func translateCanAcceptReason(reason string) string {
	switch {
	case strings.Contains(reason, "not found"):
		return "Không tìm thấy thông tin nhiệm vụ."
	case strings.Contains(reason, "already in progress"):
		return "Bạn đã nhận nhiệm vụ này rồi."
	case strings.Contains(reason, "already completed"):
		return "Bạn đã hoàn thành nhiệm vụ này rồi."
	case strings.Contains(reason, "Level too low"):
		return "Cấp độ chưa đủ để nhận nhiệm vụ này."
	case strings.Contains(reason, "Level too high"):
		return "Cấp độ đã vượt quá giới hạn nhiệm vụ."
	case strings.Contains(reason, "Gender"):
		return "Giới tính không phù hợp với nhiệm vụ."
	case strings.Contains(reason, "Class"):
		return "Nghề nghiệp không phù hợp với nhiệm vụ."
	case strings.Contains(reason, "Prerequisite"):
		return "Chưa hoàn thành nhiệm vụ tiền đề."
	default:
		return "Chưa đủ điều kiện nhận nhiệm vụ."
	}
}

func (s *Service) checkAcceptFeeEligibility(char *character.Character, questTpl *models.QuestTemplate) (feeType int, feeAmount int64, err error) {
	if questTpl == nil {
		return 0, 0, nil
	}
	questID := int(questTpl.ID)
	if closedAreaTicketQuests[questID] {
		return 0, 0, &QuestRuleError{Message: MsgAreaNotOpen}
	}
	rt := int(questTpl.Rt)
	rn := int64(questTpl.Rn)
	if rt <= 0 || rn <= 0 {
		return 0, 0, nil
	}
	switch rt {
	case 1:
		if char != nil && char.MoneyBind < rn {
			return rt, rn, &QuestRuleError{Message: fmt.Sprintf("Không đủ ngân phiếu, cần %d.", rn)}
		}
		return rt, rn, nil
	case 2:
		if char != nil && char.Money < rn {
			return rt, rn, &QuestRuleError{Message: fmt.Sprintf("Không đủ bạc, cần %d.", rn)}
		}
		return rt, rn, nil
	case 3:
		if char != nil && char.GoldBind < rn {
			return rt, rn, &QuestRuleError{Message: fmt.Sprintf("Không đủ kim phiếu, cần %d.", rn)}
		}
		return rt, rn, nil
	case 4:
		if char != nil && char.Gold < rn {
			return rt, rn, &QuestRuleError{Message: fmt.Sprintf("Không đủ vàng, cần %d.", rn)}
		}
		return rt, rn, nil
	case 10:
		if questID == testClosedQuestID || rn <= 0 {
			return 0, 0, &QuestRuleError{Message: MsgFeatureNotOpen}
		}
		if char != nil && char.ExpBattle < rn {
			return rt, rn, &QuestRuleError{Message: fmt.Sprintf("Không đủ Chiến tích, cần %d.", rn)}
		}
		return rt, rn, nil
	case 13:
		if s.dailyActSpender == nil {
			return 0, 0, &QuestRuleError{Message: MsgFeatureNotOpen}
		}
		return rt, rn, nil
	default:
		return 0, 0, &QuestRuleError{Message: MsgFeatureNotOpen}
	}
}

func applyAcceptFee(char *character.Character, rt int, amount int64) bool {
	if char == nil || amount <= 0 {
		return false
	}
	switch rt {
	case 1:
		_, err := char.DeductBasicCurrency(character.BasicCurrencyMoneyBind, amount)
		return err == nil
	case 2:
		_, err := char.DeductBasicCurrency(character.BasicCurrencyMoney, amount)
		return err == nil
	case 3:
		_, err := char.DeductBasicCurrency(character.BasicCurrencyGoldBind, amount)
		return err == nil
	case 4:
		_, err := char.DeductBasicCurrency(character.BasicCurrencyGold, amount)
		return err == nil
	case 10:
		return char.DeductCurrency(character.CurrencyExpBattle, int(amount)) == nil
	default:
		return false
	}
}

func refundAcceptFee(char *character.Character, rt int, amount int64) {
	if char == nil || amount <= 0 {
		return
	}
	switch rt {
	case 1:
		_, _ = char.AddBasicCurrency(character.BasicCurrencyMoneyBind, amount)
	case 2:
		_, _ = char.AddBasicCurrency(character.BasicCurrencyMoney, amount)
	case 3:
		_, _ = char.AddBasicCurrency(character.BasicCurrencyGoldBind, amount)
	case 4:
		_, _ = char.AddBasicCurrency(character.BasicCurrencyGold, amount)
	case 10:
		_ = char.AddCurrency(character.CurrencyExpBattle, int(amount))
	}
}

func (s *Service) AcceptQuestWithResult(ctx context.Context, charID int64, questID int, objectives []quest.Objective) (*quest.QuestProgress, *character.Character, int, int64, error) {
	qp, char, info, err := s.AcceptQuestWithFeeInfo(ctx, charID, questID, objectives)
	return qp, char, info.Type, info.Amount, err
}

func (s *Service) AcceptQuestWithFeeInfo(ctx context.Context, charID int64, questID int, objectives []quest.Objective) (*quest.QuestProgress, *character.Character, AcceptFeeInfo, error) {
	unlock := s.lockChar(charID)
	defer unlock()

	var emptyFee AcceptFeeInfo
	if closedAreaTicketQuests[questID] {
		return nil, nil, emptyFee, &QuestRuleError{Message: MsgAreaNotOpen}
	}
	if questID == testClosedQuestID {
		return nil, nil, emptyFee, &QuestRuleError{Message: MsgFeatureNotOpen}
	}

	canAccept, reason, err := s.CanAcceptQuest(ctx, charID, questID)
	if err != nil {
		return nil, nil, emptyFee, err
	}
	if !canAccept {
		if s.logger != nil {
			s.logger.Debug("Cannot accept quest",
				zap.Int64("character_id", charID),
				zap.Int("quest_id", questID),
				zap.String("reason", reason))
		}
		return nil, nil, emptyFee, &QuestRuleError{Message: translateCanAcceptReason(reason)}
	}

	var questTpl *models.QuestTemplate
	if s.gameDataManager != nil {
		questTpl = s.gameDataManager.GetQuest(questID)
	}
	isClassQuest := questTpl != nil && int(questTpl.Type) == predef.QuestTypeClass
	var cqState *classQuestState
	var prevCQState classQuestState
	if isClassQuest {
		activeCQ, cqErr := s.findActiveClassQuestUnlocked(ctx, charID)
		if cqErr != nil {
			return nil, nil, emptyFee, cqErr
		}
		if activeCQ != nil {
			return nil, nil, emptyFee, &QuestRuleError{Message: MsgClassQuestAlreadyActive}
		}
		cqState, cqErr = s.loadClassQuestState(ctx, charID)
		if cqErr != nil {
			return nil, nil, emptyFee, cqErr
		}
		if cqState.N >= ClassQuestDailyLimit {
			return nil, nil, emptyFee, &QuestRuleError{Message: MsgClassQuestDailyLimit}
		}
		if cqState.Offer != questID {
			return nil, nil, emptyFee, &QuestRuleError{Message: MsgClassQuestNotOffered}
		}
		prevCQState = *cqState
	}

	isCallBoard := questTpl != nil && int(questTpl.Type) == predef.QuestTypeCallboard
	if isCallBoard {
		activeCount, cErr := s.countActiveCallBoardQuests(ctx, charID)
		if cErr != nil {
			return nil, nil, emptyFee, cErr
		}
		if activeCount >= MaxCallBoardActiveQuests {
			return nil, nil, emptyFee, &QuestRuleError{Message: MsgCallBoardLimitReached}
		}
	}

	var char *character.Character
	feeType := 0
	feeAmount := int64(0)
	if questTpl != nil && int(questTpl.Rt) > 0 && questTpl.Rn > 0 {
		if s.charRepo != nil {
			char, err = s.charRepo.FindByID(ctx, charID)
			if err != nil {
				return nil, nil, emptyFee, err
			}
		}
		feeType, feeAmount, err = s.checkAcceptFeeEligibility(char, questTpl)
		if err != nil {
			return nil, nil, emptyFee, err
		}
	}

	charged := false
	spentVitality := false
	var spentDay time.Time
	vitalityRemaining := 0
	if feeType == 13 && feeAmount > 0 {
		ok, rem, day, spendErr := s.dailyActSpender.SpendVitality(ctx, charID, int(feeAmount))
		if spendErr != nil {
			return nil, nil, emptyFee, spendErr
		}
		if !ok {
			return nil, nil, emptyFee, &QuestRuleError{Message: fmt.Sprintf("Không đủ điểm năng nổ, cần %d, hôm nay còn %d.", feeAmount, rem)}
		}
		spentVitality = true
		spentDay = day
		vitalityRemaining = rem
	} else if feeType > 0 && feeAmount > 0 && char != nil && s.charRepo != nil {
		if !applyAcceptFee(char, feeType, feeAmount) {
			return nil, nil, emptyFee, &QuestRuleError{Message: MsgNotEnoughSilver}
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			refundAcceptFee(char, feeType, feeAmount)
			return nil, nil, emptyFee, err
		}
		charged = true
	}

	refund := func() {
		if spentVitality && s.dailyActSpender != nil {
			_ = s.dailyActSpender.RefundVitality(ctx, charID, spentDay, int(feeAmount))
		}
		if charged && char != nil && s.charRepo != nil {
			refundAcceptFee(char, feeType, feeAmount)
			_ = s.charRepo.Update(ctx, char)
		}
	}
	if isClassQuest && cqState != nil {
		cqState.N++
		cqState.Offer = 0
		if err := s.saveClassQuestState(ctx, charID, cqState); err != nil {
			refund()
			return nil, nil, emptyFee, err
		}
	}
	if isCallBoard {
		if err := s.recordCallBoardAccepted(ctx, charID, questID); err != nil {
			refund()
			return nil, nil, emptyFee, err
		}
	}

	qp := quest.NewQuestProgress(charID, questID, objectives)
	existing, findErr := s.questRepo.FindByCharacterAndQuest(ctx, charID, questID)
	var saveErr error
	if findErr == nil && existing != nil && existing.Status != quest.QuestStatusActive {
		qp.ID = existing.ID
		qp.CompletionCount = existing.CompletionCount
		saveErr = s.questRepo.Update(ctx, qp)
	} else {
		saveErr = s.questRepo.Save(ctx, qp)
	}
	if saveErr != nil {
		if isClassQuest {
			_ = s.saveClassQuestState(ctx, charID, &prevCQState)
		}
		if isCallBoard {
			_ = s.revertCallBoardAccepted(ctx, charID, questID)
		}
		refund()
		return nil, nil, emptyFee, saveErr
	}

	if s.logger != nil {
		s.logger.Info("Quest accepted",
			zap.Int64("character_id", charID),
			zap.Int("quest_id", questID))
	}

	return qp, char, AcceptFeeInfo{Type: feeType, Amount: feeAmount, VitalityRemaining: vitalityRemaining}, nil
}
