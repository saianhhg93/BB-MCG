// Application service for Sào Huyệt Cương Thi: schedule, ticket claims, entry, coin exchange and floor progression.
package zombielair

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"time"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var (
	ErrEventClosed   = errors.New("Sự kiện Sào Huyệt Cương Thi hiện chưa mở hoặc đã kết thúc.")
	ErrLevelTooLow   = errors.New("Cần đạt cấp 50 trở lên để tham gia Sào Huyệt Cương Thi.")
	ErrTicketLimit   = errors.New("Hôm nay bạn đã nhận Giấy Chiêu Mộ miễn phí rồi.")
	ErrBagFull       = errors.New("Túi đồ không đủ chỗ trống, hãy dọn túi trước.")
	ErrTicketMissing = errors.New("Bạn không có [Giấy Chiêu Mộ Binh Đoàn Cương Thi].")
	ErrTicketExpired = errors.New("[Giấy Chiêu Mộ Binh Đoàn Cương Thi] đã hết hạn.")
	ErrAlreadyInRun  = errors.New("Bạn đang ở trong một phiên phó bản khác.")
	ErrNotInLair     = errors.New("Bạn không ở trong Sào Huyệt Cương Thi.")
	ErrNoActivePet   = errors.New("Bạn hiện không có pet đang theo.")
	ErrNoCoins       = errors.New("Bạn không đủ Cổ Đồng.")
	ErrGone          = errors.New("Mục tiêu này không còn ở đây.")
	ErrBadPhase      = errors.New("Trạng thái hiện tại không thể thực hiện thao tác này.")
)

type GameData interface {
	dungeonrun.CreatureSource
	GetItem(id int) *models.ItemTemplateTemplate
	GetNPC(id int) *models.NpcTemplate
}

type PetExpService interface {
	GetActivePet(ctx context.Context, charID int64) (*domainpet.Pet, error)
	GainExperience(ctx context.Context, charID int64, petID int64, amount int64) (*domainpet.Pet, bool, error)
}

type Deps struct {
	Runs   *dungeonrun.Service
	Chars  *appchar.Service
	Items  *appitem.Service
	Pets   PetExpService
	Daily  appitem.DailyUseLimiter
	Data   GameData
	Cfg    Config
	NowFn  func() time.Time
	Roll   func(int) int
	Logger *zap.Logger
}

type Service struct {
	runs   *dungeonrun.Service
	chars  *appchar.Service
	items  *appitem.Service
	pets   PetExpService
	daily  appitem.DailyUseLimiter
	data   GameData
	cfg    Config
	nowFn  func() time.Time
	roll   func(int) int
	logger *zap.Logger
}

func NewService(deps Deps) *Service {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.NowFn == nil {
		deps.NowFn = gametime.Now
	}
	if deps.Roll == nil {
		deps.Roll = rand.Intn
	}
	if deps.Cfg.StartAt.IsZero() && deps.Cfg.EndAt.IsZero() {
		deps.Cfg = DefaultConfig()
	}
	s := &Service{
		runs:   deps.Runs,
		chars:  deps.Chars,
		items:  deps.Items,
		pets:   deps.Pets,
		daily:  deps.Daily,
		data:   deps.Data,
		cfg:    deps.Cfg,
		nowFn:  deps.NowFn,
		roll:   deps.Roll,
		logger: deps.Logger,
	}
	if s.runs != nil {
		s.runs.SetSpawnSource(DungeonKey, s.Spawns)
		s.runs.SetHomeSource(DungeonKey, s.HomeMap)
	}
	return s
}

func (s *Service) Now() time.Time {
	if s.nowFn != nil {
		return gametime.InICT(s.nowFn())
	}
	return gametime.Now()
}

func (s *Service) Config() Config {
	return s.cfg
}

func (s *Service) IsOpen() bool {
	return s.cfg.IsOpen(s.Now())
}

func (s *Service) SetPets(p *apppet.Service) {
	s.pets = p
}

func (s *Service) HomeMap(run *dungeonrun.Run) int {
	l := LairOf(&run.Progress)
	if l == nil {
		return MapFloor1
	}
	return FloorMaps[l.Floor]
}

func (s *Service) Spawns(run *dungeonrun.Run, p *dungeonrun.Progress, mapID int) []dungeonrun.Spawn {
	l := LairOf(p)
	if l == nil {
		return nil
	}
	return l.Spawns(run.ID, mapID)
}

func (s *Service) itemTpl(id int) *models.ItemTemplateTemplate {
	if s.data == nil {
		return nil
	}
	return s.data.GetItem(id)
}

func (s *Service) ClaimDailyTicket(ctx context.Context, charID int64) (*appitem.Ledger, error) {
	if !s.IsOpen() {
		return nil, ErrEventClosed
	}
	if s.items == nil || s.chars == nil || s.daily == nil {
		return nil, errors.New("zombie lair ticket dependencies missing")
	}
	defer s.items.LockCharacter(charID)()
	char, err := s.chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.Join(errors.New("character not found"), err)
	}
	if char.Level < MinLevel {
		return nil, ErrLevelTooLow
	}
	grant := appitem.BagGrant{
		TemplateID: TicketItemID,
		ItemType:   domainitem.ItemTypeConsumable,
		Count:      1,
		IsBound:    true,
	}
	ledger := s.items.OpenLedger(charID)
	if err := ledger.Room(ctx, grant); err != nil {
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			return nil, ErrBagFull
		}
		return nil, err
	}
	day := gametime.StartOfDay(s.Now())
	ok, err := s.daily.ConsumeDailyUse(ctx, charID, DailyTicketCounterKey, day, 1)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrTicketLimit
	}
	if _, err := ledger.Give(ctx, grant); err != nil {
		_ = ledger.Undo(ctx)
		if refErr := s.daily.RefundDailyUse(ctx, charID, DailyTicketCounterKey, day, 1); refErr != nil {
			s.logger.Error("zombie lair ticket daily refund failed", zap.Int64("char_id", charID), zap.Error(refErr))
		}
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			return nil, ErrBagFull
		}
		return nil, err
	}
	return ledger, nil
}

func (s *Service) selectSoonestTicket(ctx context.Context, charID int64) (*domainitem.Item, error) {
	items, err := s.items.GetAllItems(ctx, charID)
	if err != nil {
		return nil, err
	}
	tpl := s.itemTpl(TicketItemID)
	nowMs := s.Now().UnixMilli()
	var valid []*domainitem.Item
	sawExpired := false
	for _, it := range items {
		if it == nil || it.TemplateID != TicketItemID || it.StackCount <= 0 {
			continue
		}
		if it.SlotType != domainitem.SlotTypeBag && it.SlotType != domainitem.SlotTypeQuestBag {
			continue
		}
		expMs := appitem.ResolveItemExpiryMs(it, tpl)
		if expMs > 0 && expMs <= nowMs {
			sawExpired = true
			continue
		}
		valid = append(valid, it)
	}
	if len(valid) == 0 {
		if sawExpired {
			return nil, ErrTicketExpired
		}
		return nil, ErrTicketMissing
	}
	sort.Slice(valid, func(i, j int) bool {
		ei := appitem.ResolveItemExpiryMs(valid[i], tpl)
		ej := appitem.ResolveItemExpiryMs(valid[j], tpl)
		if ei <= 0 && ej > 0 {
			return false
		}
		if ei > 0 && ej <= 0 {
			return true
		}
		if ei != ej {
			return ei < ej
		}
		if valid[i].SlotType != valid[j].SlotType {
			return valid[i].SlotType == domainitem.SlotTypeBag
		}
		return valid[i].ID < valid[j].ID
	})
	return valid[0], nil
}

func (s *Service) Enter(ctx context.Context, charID int64, channelID int) (*dungeonrun.Run, *appitem.Ledger, error) {
	if !s.IsOpen() {
		return nil, nil, ErrEventClosed
	}
	if s.runs == nil || s.chars == nil || s.items == nil {
		return nil, nil, errors.New("zombie lair enter dependencies missing")
	}
	char, err := s.chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, errors.Join(errors.New("character not found"), err)
	}
	if char.Level < MinLevel {
		return nil, nil, ErrLevelTooLow
	}
	if _, busy := s.runs.ActiveRunForChar(charID); busy {
		return nil, nil, ErrAlreadyInRun
	}
	if !s.runs.TryBeginEntry([]int64{charID}) {
		return nil, nil, ErrAlreadyInRun
	}
	defer s.runs.EndEntry([]int64{charID})

	unlock := s.items.LockCharacter(charID)
	ticket, err := s.selectSoonestTicket(ctx, charID)
	if err != nil {
		unlock()
		return nil, nil, err
	}
	ledger := s.items.OpenLedger(charID)
	if err := ledger.Take(ctx, ticket.ID, 1); err != nil {
		unlock()
		return nil, nil, err
	}
	unlock()

	rollbackTicket := func() {
		u := s.items.LockCharacter(charID)
		defer u()
		if uErr := ledger.Undo(ctx); uErr != nil {
			s.logger.Error("zombie lair ticket rollback failed", zap.Int64("char_id", charID), zap.Error(uErr))
		}
	}

	run, err := s.runs.CreateRun(ctx, Spec(), charID, channelID, 1, []int64{charID})
	if err != nil {
		rollbackTicket()
		return nil, nil, err
	}
	l := NewLair(char.Level)
	ready, err := s.runs.MutateProgress(ctx, run.ID, func(p *dungeonrun.Progress) bool {
		return l.Save(p) == nil
	})
	if err != nil {
		if _, endErr := s.runs.EndRun(ctx, run.ID); endErr != nil {
			err = errors.Join(err, endErr)
		}
		rollbackTicket()
		return nil, nil, err
	}
	return ready, ledger, nil
}

func (s *Service) RollbackEnter(ctx context.Context, runID, charID int64, ledger *appitem.Ledger) {
	if s.runs != nil && runID > 0 {
		if _, err := s.runs.EndRun(ctx, runID); err != nil {
			s.logger.Error("zombie lair rollback EndRun failed", zap.Int64("run_id", runID), zap.Error(err))
		}
	}
	if s.items != nil && ledger != nil {
		u := s.items.LockCharacter(charID)
		defer u()
		if err := ledger.Undo(ctx); err != nil {
			s.logger.Error("zombie lair rollback ticket failed", zap.Int64("char_id", charID), zap.Error(err))
		}
	}
}

func (s *Service) RulesText() string {
	return fmt.Sprintf(
		"%s (Lễ Vu Lan)\n- Thời gian mở: %s đến hết %s (giờ Việt Nam).\n- Cấp 50 trở lên, đi một mình. Nhận 1 Giấy Chiêu Mộ miễn phí mỗi ngày (hạn 24 giờ).\n- Gồm 3 tầng, mỗi tầng 10 cương thi (5 con đúng, 5 con sai) trong %d phút.\n- Tìm đúng được EXP, bạc khoá và 1 Cổ Đồng. Tìm sai bị trừ 1 Cổ Đồng khi thắng trận.\n- Xong tầng 3, nộp %d Cổ Đồng để triệu tập Vua Cương Thi.\n- Cổ Đồng dư có thể đổi EXP nhân vật hoặc pet đang theo.",
		Name,
		gametime.InICT(s.cfg.StartAt).Format("02/01/2006"),
		gametime.InICT(s.cfg.EndAt).Add(-time.Minute).Format("02/01/2006"),
		FloorMinutes,
		BossSummonCost,
	)
}
