// FIX_86 Part C: atomic Tet 2027 festival claim service (lucky money, word exchange, candy submit).
package festival

import (
	"context"
	"fmt"
	"time"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type PlayerSaver interface {
	SavePlayer(ctx context.Context, charID int64) error
}

type tetRequirement struct {
	templateID int
	qty        int
	label      string
}

type claimPlan struct {
	action     string
	counterKey int
	counterDay time.Time
	limit      int
	limitMsg   string
	reqs       []tetRequirement
	grants     []appitem.BagGrant
	moneyType  int
	moneyNum   int64
	expGain    int64
	successMsg string
}

type Service struct {
	charRepo     character.Repository
	itemService  *appitem.Service
	petService   *apppet.Service
	gameData     *gamedata.Manager
	dailyLimiter appitem.DailyUseLimiter
	playerSaver  PlayerSaver
	cfg          TetConfig
	nowFn        func() time.Time
	logger       *zap.Logger
}

func NewService(
	charRepo character.Repository,
	itemService *appitem.Service,
	petService *apppet.Service,
	gameData *gamedata.Manager,
	dailyLimiter appitem.DailyUseLimiter,
	playerSaver PlayerSaver,
	cfg TetConfig,
	logger *zap.Logger,
) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		charRepo:     charRepo,
		itemService:  itemService,
		petService:   petService,
		gameData:     gameData,
		dailyLimiter: dailyLimiter,
		playerSaver:  playerSaver,
		cfg:          cfg,
		nowFn:        gametime.Now,
		logger:       logger,
	}
}

func (s *Service) SetNowFunc(fn func() time.Time) {
	if fn != nil {
		s.nowFn = fn
	}
}

func (s *Service) SetConfig(cfg TetConfig) {
	s.cfg = cfg
}

func (s *Service) Config() TetConfig {
	return s.cfg
}

func (s *Service) now() time.Time {
	if s != nil && s.nowFn != nil {
		return gametime.InICT(s.nowFn())
	}
	return gametime.Now()
}

func (s *Service) IsEventOpen() bool {
	return s.cfg.IsExchangeOpen(s.now())
}

func (s *Service) IsLuckyMoneyOpen() bool {
	return s.cfg.IsDropAndLuckyMoneyOpen(s.now())
}

func (s *Service) ClaimLuckyMoney(ctx context.Context, charID int64, currentMapID int) (*ClaimResult, error) {
	return s.executeClaim(ctx, charID, currentMapID, "lucky_money", func(now time.Time, char *character.Character) (*claimPlan, error) {
		if !s.cfg.IsDropAndLuckyMoneyOpen(now) {
			return nil, &RuleError{Message: "Thời gian nhận lì xì năm mới đã kết thúc hoặc chưa mở."}
		}
		tpl, err := s.resolveLuckyMoneyTemplate(char.Level)
		if err != nil {
			return nil, err
		}
		currName := "ngân phiếu"
		if int(tpl.MoneyType) == 3 {
			currName = "kim phiếu"
		}
		return &claimPlan{
			action:     "lucky_money",
			counterKey: TetCounterLuckyMoney,
			counterDay: gametime.StartOfDay(s.cfg.LuckyMoneyBatchDay),
			limit:      s.cfg.LuckyMoneyLimit,
			limitMsg:   "Bạn đã nhận lì xì năm mới rồi.",
			moneyType:  int(tpl.MoneyType),
			moneyNum:   int64(tpl.MoneyNum),
			successMsg: fmt.Sprintf("Chúc mừng năm mới! Bạn nhận được %d %s.", int64(tpl.MoneyNum), currName),
		}, nil
	})
}

func (s *Service) ExchangeWords(ctx context.Context, charID int64, currentMapID int, wordCount int) (*ClaimResult, error) {
	action := fmt.Sprintf("exchange_words_%d", wordCount)
	return s.executeClaim(ctx, charID, currentMapID, action, func(now time.Time, char *character.Character) (*claimPlan, error) {
		if !s.cfg.IsExchangeOpen(now) {
			return nil, &RuleError{Message: "Sự kiện Tết hiện chưa mở hoặc đã kết thúc."}
		}
		reqs, bagTID, bagQty, err := s.resolveWordExchangeSpec(wordCount, char.Level)
		if err != nil {
			return nil, err
		}
		bagName := fmt.Sprintf("túi quà %d", bagTID)
		if it := s.gameData.GetItem(bagTID); it != nil && it.Name != "" {
			bagName = it.Name
		}
		return &claimPlan{
			action:     action,
			counterKey: TetCounterWordExchange,
			counterDay: gametime.StartOfDay(now),
			limit:      s.cfg.WordExchangeDailyLimit,
			limitMsg:   fmt.Sprintf("Hôm nay bạn đã đổi chữ đủ %d lần, hãy quay lại vào ngày mai.", s.cfg.WordExchangeDailyLimit),
			reqs:       reqs,
			grants: []appitem.BagGrant{{
				TemplateID: bagTID,
				ItemType:   domainitem.ItemTypeConsumable,
				Count:      bagQty,
				IsBound:    true,
			}},
			successMsg: fmt.Sprintf("Đổi thành công %d %s!", bagQty, bagName),
		}, nil
	})
}

func (s *Service) SubmitCandy(ctx context.Context, charID int64, currentMapID int) (*ClaimResult, error) {
	return s.executeClaim(ctx, charID, currentMapID, "submit_candy", func(now time.Time, char *character.Character) (*claimPlan, error) {
		if !s.cfg.IsExchangeOpen(now) {
			return nil, &RuleError{Message: "Sự kiện Tết hiện chưa mở hoặc đã kết thúc."}
		}
		tpl, err := s.resolveCandyTemplate(char.Level)
		if err != nil {
			return nil, err
		}
		bannerName := "Đông Huyền Lệnh Kỳ"
		if it := s.gameData.GetItem(TetItemBanner); it != nil && it.Name != "" {
			bannerName = it.Name
		}
		return &claimPlan{
			action:     "submit_candy",
			counterKey: TetCounterCandySubmit,
			counterDay: gametime.StartOfDay(now),
			limit:      s.cfg.CandySubmitDailyLimit,
			limitMsg:   fmt.Sprintf("Hôm nay bạn đã nộp kẹo đủ %d lần, hãy quay lại vào ngày mai.", s.cfg.CandySubmitDailyLimit),
			reqs: []tetRequirement{{
				templateID: TetItemCandy,
				qty:        s.cfg.CandySubmitCost,
				label:      "Kẹo Ngưu Ngưu",
			}},
			grants: []appitem.BagGrant{{
				TemplateID: TetItemBanner,
				ItemType:   domainitem.ItemTypeConsumable,
				Count:      1,
				IsBound:    true,
			}},
			expGain:    int64(tpl.AwardExpRe),
			successMsg: fmt.Sprintf("Nộp thành công %d Kẹo Ngưu Ngưu! Nhận 1 %s và %d EXP.", s.cfg.CandySubmitCost, bannerName, int64(tpl.AwardExpRe)),
		}, nil
	})
}

func (s *Service) executeClaim(
	ctx context.Context,
	charID int64,
	currentMapID int,
	action string,
	buildPlan func(now time.Time, char *character.Character) (*claimPlan, error),
) (*ClaimResult, error) {
	if s.itemService == nil || s.charRepo == nil || s.gameData == nil {
		s.logger.Error("Tet claim refused: service dependencies missing",
			zap.Int64("character_id", charID), zap.String("action", action))
		return nil, &RuleError{Message: "Hệ thống sự kiện Tết tạm thời không khả dụng."}
	}
	unlock := s.itemService.LockCharacter(charID)
	defer unlock()

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		s.logRefusal(charID, action, "character_not_found")
		return nil, &RuleError{Message: "Không tìm thấy thông tin nhân vật.", Err: err}
	}
	if s.dailyLimiter == nil {
		s.logger.Error("Tet claim refused: dailyLimiter not configured",
			zap.Int64("character_id", charID), zap.String("action", action))
		return nil, &RuleError{Message: "Hệ thống sự kiện Tết tạm thời không khả dụng."}
	}

	effectiveMap := currentMapID
	if effectiveMap <= 0 {
		effectiveMap = char.MapID
	}
	if effectiveMap != TetEnvoyMapID {
		s.logRefusal(charID, action, "wrong_map")
		return nil, &RuleError{Message: "Hãy đến gặp Sứ Giả Năm Mới tại Đông Huyền Thành."}
	}

	now := s.now()
	plan, err := buildPlan(now, char)
	if err != nil {
		s.logRefusal(charID, action, UserMessage(err))
		return nil, err
	}

	type takeOp struct {
		itemID int64
		qty    int
	}
	takeOps := make([]takeOp, 0, len(plan.reqs))
	for _, req := range plan.reqs {
		carried, fErr := s.itemService.FindCarriedItemsByTemplate(ctx, charID, req.templateID, 29, -1)
		if fErr != nil {
			s.logger.Error("Tet claim failed reading quest bag",
				zap.Int64("character_id", charID), zap.String("action", action), zap.Error(fErr))
			return nil, &RuleError{Message: "Không thể kiểm tra vật phẩm trong túi nhiệm vụ.", Err: fErr}
		}
		remaining := req.qty
		for _, it := range carried {
			if remaining <= 0 || it == nil || it.SlotType != domainitem.SlotTypeQuestBag || it.StackCount <= 0 {
				continue
			}
			takeQty := it.StackCount
			if takeQty > remaining {
				takeQty = remaining
			}
			takeOps = append(takeOps, takeOp{itemID: it.ID, qty: takeQty})
			remaining -= takeQty
		}
		if remaining > 0 {
			s.logRefusal(charID, action, "missing_item")
			return nil, &RuleError{Message: fmt.Sprintf("Không đủ %s (cần %d).", req.label, req.qty)}
		}
	}

	ledger := s.itemService.OpenLedger(charID)
	if len(plan.grants) > 0 {
		if rErr := ledger.Room(ctx, plan.grants...); rErr != nil {
			s.logRefusal(charID, action, "bag_full")
			return nil, &RuleError{Message: "Túi đồ đã đầy, hãy dọn chỗ trống trước khi đổi quà.", Err: rErr}
		}
	}

	ok, limErr := s.dailyLimiter.ConsumeDailyUse(ctx, charID, plan.counterKey, plan.counterDay, plan.limit)
	if limErr != nil {
		s.logger.Error("Tet claim daily counter DB error; counter NOT refunded",
			zap.Int64("character_id", charID),
			zap.String("action", action),
			zap.Int("counter_key", plan.counterKey),
			zap.String("counter_day", plan.counterDay.Format("2006-01-02")),
			zap.Error(limErr))
		return nil, &RuleError{Message: "Hệ thống đang bận, không thể kiểm tra lượt nhận quà. Vui lòng thử lại sau.", Err: limErr}
	}
	if !ok {
		s.logRefusal(charID, action, "limit_reached")
		return nil, &RuleError{Message: plan.limitMsg}
	}

	charSnap := *char
	rollbackStep4 := func() {
		if uErr := ledger.Undo(ctx); uErr != nil {
			s.logger.Error("Tet claim Undo failed; manual compensation required",
				zap.Int64("character_id", charID),
				zap.String("action", action),
				zap.Strings("consumed_items", formatRequirementItems(plan.reqs)),
				zap.Strings("granted_items", formatGrantItems(plan.grants)),
				zap.Error(uErr))
		}
		*char = charSnap
		if refErr := s.dailyLimiter.RefundDailyUse(ctx, charID, plan.counterKey, plan.counterDay, 1); refErr != nil {
			s.logger.Error("Tet claim failed refunding daily counter after rollback",
				zap.Int64("character_id", charID),
				zap.String("action", action),
				zap.Int("counter_key", plan.counterKey),
				zap.String("counter_day", plan.counterDay.Format("2006-01-02")),
				zap.Error(refErr))
		}
	}

	for _, g := range plan.grants {
		if _, gErr := ledger.Give(ctx, g); gErr != nil {
			rollbackStep4()
			s.logger.Error("Tet claim failed granting item reward",
				zap.Int64("character_id", charID), zap.String("action", action), zap.Int("template_id", g.TemplateID), zap.Error(gErr))
			return nil, wrapRollbackErr(&RuleError{Message: "Không thể trao phần thưởng vật phẩm, vui lòng thử lại sau.", Err: gErr}, ledger)
		}
	}
	for _, op := range takeOps {
		if tErr := ledger.Take(ctx, op.itemID, op.qty); tErr != nil {
			rollbackStep4()
			s.logger.Error("Tet claim failed consuming quest bag item",
				zap.Int64("character_id", charID), zap.String("action", action), zap.Error(tErr))
			return nil, wrapRollbackErr(&RuleError{Message: "Không thể trừ vật phẩm sự kiện.", Err: tErr}, ledger)
		}
	}

	res := &ClaimResult{
		Action:   plan.action,
		Message:  plan.successMsg,
		Char:     char,
		OldLevel: char.Level,
		Ledger:   ledger,
	}
	if plan.moneyNum > 0 {
		switch plan.moneyType {
		case 1:
			char.MoneyBind += plan.moneyNum
			res.CurrencyKey = "moneyBind"
			res.CurrencyDelta = plan.moneyNum
			res.CurrencyTotal = char.MoneyBind
		case 3:
			char.GoldBind += plan.moneyNum
			res.CurrencyKey = "goldBind"
			res.CurrencyDelta = plan.moneyNum
			res.CurrencyTotal = char.GoldBind
		}
	}
	if plan.expGain > 0 {
		res.ExpGained = plan.expGain
		res.LeveledUp = char.GainExperience(plan.expGain)
	}
	if plan.moneyNum > 0 || plan.expGain > 0 {
		if uErr := s.charRepo.Update(ctx, char); uErr != nil {
			rollbackStep4()
			s.logger.Error("Tet claim failed updating character",
				zap.Int64("character_id", charID), zap.String("action", action), zap.Error(uErr))
			return nil, wrapRollbackErr(&RuleError{Message: "Không thể cập nhật phần thưởng nhân vật, vui lòng thử lại sau.", Err: uErr}, ledger)
		}
	}
	if plan.expGain > 0 && s.petService != nil {
		if activePet, pErr := s.petService.GetActivePet(ctx, charID); pErr == nil && activePet != nil {
			if updatedPet, petLeveled, gErr := s.petService.GainExperience(ctx, charID, activePet.ID, plan.expGain); gErr == nil && updatedPet != nil {
				res.Pet = updatedPet
				res.PetLeveledUp = petLeveled
			} else if gErr != nil {
				s.logger.Warn("Tet claim failed granting active pet exp",
					zap.Int64("character_id", charID), zap.Int64("pet_id", activePet.ID), zap.Error(gErr))
			}
		}
	}

	if s.playerSaver != nil {
		if sErr := s.playerSaver.SavePlayer(ctx, charID); sErr != nil {
			s.logger.Error("Tet claim SavePlayer failed; rewards kept in cache",
				zap.Int64("character_id", charID), zap.String("action", action), zap.Error(sErr))
		}
	}

	s.logger.Info("Tet claim granted",
		zap.Int64("character_id", charID),
		zap.String("action", action),
		zap.String("currency_key", res.CurrencyKey),
		zap.Int64("currency_delta", res.CurrencyDelta),
		zap.Int64("exp_gained", res.ExpGained),
		zap.Int("grants", len(plan.grants)))
	return res, nil
}
