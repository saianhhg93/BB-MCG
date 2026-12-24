// Open-sourced by BaoLT
// Divine artifact service: every operation runs on an item workbench (locked character, ledger, refund on failure) and
// returns an Outcome that tells the handler what to push. Previews are kept in memory until confirmed or replaced.
package magicweapon

import (
	"context"
	"math/rand"
	"sync"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

const (
	refuseWrongItem = appitem.Refusal("Vui lòng đặt vật phẩm chính xác")
	refuseUnbound   = appitem.Refusal("Thần khí phải khóa!")
	refuseSpirit    = appitem.Refusal("Điểm thần tu không đủ！")
	refuseNoRoom    = appitem.Refusal("Túi đồ không đủ chỗ trống!")
)

type Outcome struct {
	Gear          *domainitem.Item
	Ledger        *appitem.Ledger
	Wallet        map[string]interface{}
	Worn          bool
	SkillsChanged bool
	StoneLeft     int
}

type Service struct {
	itemService  *appitem.Service
	gameData     *gamedata.Manager
	logger       *zap.Logger
	skillGranter *SkillGranter

	roll    func() float64
	mu      sync.Mutex
	resets  map[int64]*PropReset
	refines map[int64]*refinePreview
}

func NewService(itemService *appitem.Service, gameData *gamedata.Manager, logger *zap.Logger) *Service {
	return &Service{
		itemService: itemService,
		gameData:    gameData,
		logger:      logger,
		roll:        rand.Float64,
		resets:      make(map[int64]*PropReset),
		refines:     make(map[int64]*refinePreview),
	}
}

func (s *Service) SetSkillGranter(g *SkillGranter) { s.skillGranter = g }

func (s *Service) SetRoll(roll func() float64) { s.roll = roll }

func (s *Service) ClearPending(charID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.resets, charID)
	delete(s.refines, charID)
}

func (s *Service) pick(n int) int { return min(int(s.roll()*float64(n)), n-1) }

func (s *Service) artifact(ctx context.Context, bench *appitem.Bench, itemID int64) (*domainitem.Item, *models.EquiptTemplateTemplate, error) {
	gear, err := bench.Gear(ctx, itemID)
	if err != nil {
		return nil, nil, refuseWrongItem
	}
	tpl := s.gameData.GetEquipment(gear.TemplateID)
	if !domainmw.IsMWTemplate(tpl) {
		return nil, nil, refuseWrongItem
	}
	return gear, tpl, nil
}

func (s *Service) mainArtifact(ctx context.Context, bench *appitem.Bench, itemID int64) (*domainitem.Item, *models.EquiptTemplateTemplate, error) {
	gear, tpl, err := s.artifact(ctx, bench, itemID)
	if err == nil && !domainmw.IsMainTemplate(tpl) {
		err = refuseWrongItem
	}
	return gear, tpl, err
}

func (s *Service) work(ctx context.Context, charID int64, step func(*appitem.Bench) (*domainitem.Item, error)) (*Outcome, error) {
	bench, err := s.itemService.OpenBench(ctx, charID)
	if err != nil {
		return nil, err
	}
	defer bench.Close()
	gear, err := step(bench)
	if err != nil {
		return &Outcome{Ledger: bench.Ledger}, bench.Cancel(ctx, err)
	}
	return &Outcome{Gear: gear, Ledger: bench.Ledger, Wallet: bench.Wallet(), Worn: domainmw.IsEquipped(gear)}, nil
}

func (s *Service) view(ctx context.Context, charID, itemID int64) (*domainitem.Item, *models.EquiptTemplateTemplate, error) {
	gear, err := s.itemService.GetItemByID(ctx, charID, itemID)
	if err != nil {
		return nil, nil, err
	}
	tpl := s.gameData.GetEquipment(gear.TemplateID)
	if !gear.IsEquipment() || !domainmw.IsMWTemplate(tpl) {
		return nil, nil, refuseWrongItem
	}
	return gear, tpl, nil
}
