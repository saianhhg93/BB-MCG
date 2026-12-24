// Workbench of one upgrade step, shared by divine artifacts and sublimation: the character is locked, every material goes
// through the item ledger and every payment is remembered, so Cancel gives everything back. Gear is changed as a clone and
// written once with Save, as the last action of the step.
package item

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"sync"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

type Refusal string

func (r Refusal) Error() string { return string(r) }

func RefusalText(err error, fallback string) string {
	var refusal Refusal
	if errors.As(err, &refusal) {
		return string(refusal)
	}
	return fallback
}

type wallet struct {
	money, moneyBind, gold, goldBind, spirit int64
}

func walletOf(char *character.Character) wallet {
	spirit, _ := strconv.ParseInt(char.Spirituality, 10, 64)
	return wallet{char.Money, char.MoneyBind, char.Gold, char.GoldBind, spirit}
}

func (w wallet) minus(o wallet) wallet {
	return wallet{w.money - o.money, w.moneyBind - o.moneyBind, w.gold - o.gold, w.goldBind - o.goldBind, w.spirit - o.spirit}
}

func (w wallet) addTo(char *character.Character) {
	char.Money += w.money
	char.MoneyBind += w.moneyBind
	char.Gold += w.gold
	char.GoldBind += w.goldBind
	if w.spirit != 0 {
		char.Spirituality = strconv.FormatInt(walletOf(char).spirit+w.spirit, 10)
	}
}

type Bench struct {
	svc     *Service
	Char    *character.Character
	Ledger  *Ledger
	charID  int64
	spent   wallet
	release func()
}

func (s *Service) LockCharacter(charID int64) func() {
	value, _ := s.characterLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) OpenBench(ctx context.Context, charID int64) (*Bench, error) {
	if s.itemRepo == nil || s.charRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	release := s.LockCharacter(charID)
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		release()
		return nil, errors.Join(pkgerrors.ErrCharacterNotFound, err)
	}
	return &Bench{svc: s, Char: char, Ledger: s.OpenLedger(charID), charID: charID, release: release}, nil
}

func (b *Bench) Close() { b.release() }

func (b *Bench) Gear(ctx context.Context, itemID int64) (*domainitem.Item, error) {
	it, err := b.svc.GetItemByID(ctx, b.charID, itemID)
	if err != nil {
		return nil, err
	}
	if !it.IsEquipment() {
		return nil, pkgerrors.ErrInvalidInput
	}
	gear := it.Clone()
	if gear.Properties == nil {
		gear.Properties = make(map[string]interface{})
	}
	return gear, nil
}

func (b *Bench) TakeStone(ctx context.Context, itemID int64, templateID, count int, notice string) error {
	it, err := b.svc.GetItemByID(ctx, b.charID, itemID)
	if err != nil || it.IsEquipment() || it.TemplateID != templateID || it.StackCount < count {
		return errors.Join(Refusal(notice), err)
	}
	return b.Ledger.Take(ctx, itemID, count)
}

func (b *Bench) Stock(ctx context.Context, templateID int, preferID int64) (int, []*domainitem.Item, error) {
	bag, err := b.Ledger.bag(ctx)
	if err != nil {
		return 0, nil, err
	}
	total := 0
	stacks := make([]*domainitem.Item, 0, 2)
	for _, it := range bag {
		if it.TemplateID == templateID && !it.IsEquipment() && it.StackCount > 0 {
			total += it.StackCount
			stacks = append(stacks, it.Clone())
		}
	}
	sort.SliceStable(stacks, func(i, j int) bool {
		if (stacks[i].ID == preferID) != (stacks[j].ID == preferID) {
			return stacks[i].ID == preferID
		}
		return stacks[i].SlotIndex < stacks[j].SlotIndex
	})
	return total, stacks, nil
}

func (b *Bench) TakeStacks(ctx context.Context, stacks []*domainitem.Item, count int) error {
	for _, it := range stacks {
		if count <= 0 {
			return nil
		}
		take := min(count, it.StackCount)
		if err := b.Ledger.Take(ctx, it.ID, take); err != nil {
			return err
		}
		count -= take
	}
	if count > 0 {
		return pkgerrors.ErrInsufficientItems
	}
	return nil
}

func (b *Bench) Charge(ctx context.Context, change func(*character.Character) error) error {
	next := b.Char.Clone()
	if err := change(next); err != nil {
		return err
	}
	if err := b.svc.charRepo.Update(ctx, next); err != nil {
		return err
	}
	b.spent = b.spent.minus(walletOf(next).minus(walletOf(b.Char)))
	b.Char = next
	return nil
}

func (b *Bench) PayGold(ctx context.Context, cost int64) error {
	if cost <= 0 {
		return nil
	}
	return b.Charge(ctx, func(char *character.Character) error {
		purse := &char.GoldBind
		if char.SelectedGoldType == 4 {
			purse = &char.Gold
		}
		if *purse < cost {
			return Refusal("Không đủ tiền vàng!")
		}
		*purse -= cost
		return nil
	})
}

func (b *Bench) PayUnboundGold(ctx context.Context, cost int64) error {
	if cost <= 0 {
		return nil
	}
	return b.Charge(ctx, func(char *character.Character) error {
		if char.Gold < cost {
			return Refusal("Không đủ tiền vàng!")
		}
		char.Gold -= cost
		return nil
	})
}

func (b *Bench) AddSpirit(ctx context.Context, amount int64) error {
	if amount == 0 {
		return nil
	}
	return b.Charge(ctx, func(char *character.Character) error {
		have := walletOf(char).spirit
		if have+amount < 0 {
			return Refusal("Điểm thần tu không đủ！")
		}
		char.Spirituality = strconv.FormatInt(have+amount, 10)
		return nil
	})
}

func (b *Bench) Save(ctx context.Context, gear *domainitem.Item) error {
	return b.svc.SaveEquipment(ctx, b.charID, gear)
}

func (b *Bench) Cancel(ctx context.Context, cause error) error {
	failed := b.Ledger.Undo(ctx)
	if b.spent != (wallet{}) {
		char, err := b.svc.charRepo.FindByID(ctx, b.charID)
		if err != nil || char == nil {
			char = b.Char.Clone()
		}
		b.spent.addTo(char)
		if err := b.svc.charRepo.Update(ctx, char); err != nil {
			failed = errors.Join(failed, err)
		} else {
			b.Char, b.spent = char, wallet{}
		}
	}
	return errors.Join(cause, failed)
}

func (b *Bench) Wallet() map[string]interface{} {
	out := make(map[string]interface{})
	if b.spent.money != 0 {
		out["money"] = b.Char.Money
	}
	if b.spent.moneyBind != 0 {
		out["moneyBind"] = b.Char.MoneyBind
	}
	if b.spent.gold != 0 {
		out["gold"] = b.Char.Gold
	}
	if b.spent.goldBind != 0 {
		out["goldBind"] = b.Char.GoldBind
	}
	if b.spent.spirit != 0 {
		out["spirituality"] = walletOf(b.Char).spirit
	}
	return out
}
