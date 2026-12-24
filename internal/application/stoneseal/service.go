// Stone Seal (Ấn Thạch DURRAS) application service. Persists the per-equip seal state (feature_key='stone_seal') and
// serves the panel RPCs: get, set, remove, remove all and swap here, bore and succinct in upgrade.go.
//
// Seal stones are bag jewels (item type 503). Every operation runs under a lock of the character and moves items
// through an item ledger, so a full bag refuses the operation and a storage error gives everything back.
package stoneseal

import (
	"context"
	"errors"
	"fmt"
	"sync"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

const (
	featureKey    = domainfeature.FeatureStoneSeal
	sealStoneType = 503
)

var (
	ErrInvalidEquip     = errors.New("ấn thạch: vị trí trang bị không hợp lệ")
	ErrInvalidSeal      = errors.New("ấn thạch: vị trí ô không hợp lệ")
	ErrHoleNotBored     = errors.New("ấn thạch: ô chưa khai mở")
	ErrHoleOccupied     = errors.New("ấn thạch: ô đã có ấn thạch")
	ErrHoleEmpty        = errors.New("ấn thạch: ô trống")
	ErrHoleAlreadyBored = errors.New("ấn thạch: ô đã khai mở")
	ErrMaxSealLevel     = errors.New("ấn thạch: cấp kết ấn đã tối đa")
	ErrItemNotFound     = errors.New("ấn thạch: không tìm thấy vật phẩm")
	ErrNotSealStone     = errors.New("ấn thạch: vật phẩm không phải bảo thạch")
	ErrNotDiamond       = errors.New("ấn thạch: cần đúng cấp Kim cương")
	ErrInsufficientDust = errors.New("ấn thạch: không đủ bụi ấn thạch")
	ErrInsufficientGold = errors.New("ấn thạch: không đủ vàng")
	ErrCharacterMissing = errors.New("ấn thạch: không tìm thấy nhân vật")
)

type ItemPort interface {
	GetItemByID(ctx context.Context, charID int64, itemID int64) (*domainitem.Item, error)
	GetAllItems(ctx context.Context, charID int64) ([]*domainitem.Item, error)
	GetItemTemplate(templateID int) *models.ItemTemplateTemplate
	OpenLedger(charID int64) *appitem.Ledger
}

type Service struct {
	featureRepo domainfeature.Repository
	charRepo    domainchar.Repository
	items       ItemPort
	logger      *zap.Logger
	locks       sync.Map
}

type Result struct {
	Data   map[string]interface{}
	Ledger *appitem.Ledger
}

func NewService(featureRepo domainfeature.Repository, charRepo domainchar.Repository, items ItemPort, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{featureRepo: featureRepo, charRepo: charRepo, items: items, logger: logger}
}

func (s *Service) lockCharacter(charID int64) func() {
	value, _ := s.locks.LoadOrStore(charID, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) loadState(ctx context.Context, charID int64) (*State, error) {
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("stoneseal: load feature states: %w", err)
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == featureKey {
			return stateFromMap(st.State), nil
		}
	}
	return defaultState(), nil
}

func (s *Service) saveState(ctx context.Context, charID int64, state *State) error {
	return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKey,
		State:       state.toPersist(),
	})
}

func (s *Service) undo(ctx context.Context, charID int64, ledger *appitem.Ledger) {
	if err := ledger.Undo(ctx); err != nil {
		s.logger.Error("stoneseal: undo failed", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (s *Service) GetData(ctx context.Context, charID int64) (map[string]interface{}, error) {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	return state.toStone(), nil
}

func (s *Service) findStone(ctx context.Context, charID, rowID int64, tempBag bool) (*domainitem.Item, error) {
	if !tempBag {
		it, err := s.items.GetItemByID(ctx, charID, rowID)
		if err != nil || it == nil || it.SlotType != domainitem.SlotTypeBag {
			return nil, ErrItemNotFound
		}
		return it, nil
	}
	items, err := s.items.GetAllItems(ctx, charID)
	if err != nil {
		return nil, fmt.Errorf("stoneseal: list items: %w", err)
	}
	for _, it := range items {
		if it != nil && it.SlotType == domainitem.SlotTypeTempBag && int64(it.SlotIndex) == rowID {
			return it, nil
		}
	}
	return nil, ErrItemNotFound
}

func (s *Service) SetStone(ctx context.Context, charID int64, equipSid, sealIndex int, rowID int64, tempBag bool) (*Result, error) {
	if err := validate(equipSid, sealIndex); err != nil {
		return nil, err
	}
	defer s.lockCharacter(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry := state.entry(equipSid)
	switch held, bored := entry.Data[sealIndex]; {
	case !bored:
		return nil, ErrHoleNotBored
	case held > EmptyHole:
		return nil, ErrHoleOccupied
	}
	stone, err := s.findStone(ctx, charID, rowID, tempBag)
	if err != nil {
		return nil, err
	}
	if tpl := s.items.GetItemTemplate(stone.TemplateID); tpl == nil || int(tpl.Type) != sealStoneType {
		return nil, ErrNotSealStone
	}
	templateID, bound := stone.TemplateID, stone.IsBound
	ledger := s.items.OpenLedger(charID)
	if err := ledger.Take(ctx, stone.ID, 1); err != nil {
		return nil, fmt.Errorf("stoneseal: consume stone: %w", err)
	}
	entry.put(sealIndex, templateID, bound)
	return s.commit(ctx, charID, state, ledger)
}

func (s *Service) RemoveStone(ctx context.Context, charID int64, equipSid, sealIndex int) (*Result, error) {
	if err := validate(equipSid, sealIndex); err != nil {
		return nil, err
	}
	return s.takeOut(ctx, charID, equipSid, sealIndex, sealIndex)
}

func (s *Service) RemoveAllStone(ctx context.Context, charID int64, equipSid int) (*Result, error) {
	if err := validate(equipSid, MinSealIndex); err != nil {
		return nil, err
	}
	return s.takeOut(ctx, charID, equipSid, MinSealIndex, MaxSealIndex)
}

func (s *Service) takeOut(ctx context.Context, charID int64, equipSid, from, to int) (*Result, error) {
	defer s.lockCharacter(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry := state.entry(equipSid)
	ledger := s.items.OpenLedger(charID)
	var stones []appitem.BagGrant
	for idx := from; idx <= to; idx++ {
		if held := entry.Data[idx]; held > EmptyHole {
			stones = append(stones, appitem.BagGrant{TemplateID: held, ItemType: domainitem.ItemTypeMaterial, Count: 1, IsBound: entry.Bound[idx]})
			entry.put(idx, EmptyHole, false)
		}
	}
	if len(stones) == 0 {
		if from == to {
			return nil, ErrHoleEmpty
		}
		return &Result{Data: state.toStone(), Ledger: ledger}, nil
	}
	if err := ledger.Room(ctx, stones...); err != nil {
		return nil, err
	}
	for _, stone := range stones {
		if _, err := ledger.Give(ctx, stone); err != nil {
			s.undo(ctx, charID, ledger)
			return &Result{Ledger: ledger}, fmt.Errorf("stoneseal: return stone: %w", err)
		}
	}
	return s.commit(ctx, charID, state, ledger)
}

func (s *Service) SwapStone(ctx context.Context, charID int64, equipSid, idx1, idx2 int) (*Result, error) {
	if err := validate(equipSid, idx1); err != nil {
		return nil, err
	}
	if err := validate(equipSid, idx2); err != nil {
		return nil, err
	}
	defer s.lockCharacter(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry := state.entry(equipSid)
	v1, ok1 := entry.Data[idx1]
	v2, ok2 := entry.Data[idx2]
	if !ok1 || !ok2 {
		return nil, ErrHoleNotBored
	}
	b1, b2 := entry.Bound[idx1], entry.Bound[idx2]
	entry.put(idx1, v2, b2)
	entry.put(idx2, v1, b1)
	return s.commit(ctx, charID, state, s.items.OpenLedger(charID))
}

func (s *Service) commit(ctx context.Context, charID int64, state *State, ledger *appitem.Ledger) (*Result, error) {
	if err := s.saveState(ctx, charID, state); err != nil {
		s.undo(ctx, charID, ledger)
		return &Result{Ledger: ledger}, fmt.Errorf("stoneseal: save state: %w", err)
	}
	return &Result{Data: state.toStone(), Ledger: ledger}, nil
}

func validate(equipSid, sealIndex int) error {
	if equipSid < MinEquipSid || equipSid > MaxEquipSid {
		return ErrInvalidEquip
	}
	if sealIndex < MinSealIndex || sealIndex > MaxSealIndex {
		return ErrInvalidSeal
	}
	return nil
}
