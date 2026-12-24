// Equipment Sublimation (sublimeEquip/onValidateSublime) and Restrain (restrainEquip/onValidateRestrain). The player gear
// and pet gear tabs share SublimeStep and RestrainStep: dust first, missing dust is bought with unbound gold after the
// player agreed, a failed roll adds 5% to the next one, and any error gives dust and gold back.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	SublimeDustTID        = 4841
	RestrainDustTID       = 4842
	SublimeDustGoldPrice  = 5
	RestrainDustGoldPrice = 5
	MaxSublimeLevel       = 50
	sublimeFailBonus      = 5

	refuseSublimeGear = Refusal("Đặt trang bị đủ điều kiện")
	refuseSublimeMax  = Refusal("Trang bị đã đạt cấp thăng hoa cao nhất")
	refuseRestrain    = Refusal("Trang bị chưa thăng hoa hoặc đã khắc chế nguyên tố này!")
)

type MaterialDelta struct {
	Item      *domainitem.Item
	Deleted   bool
	Remaining int
}

type GoldConfirm int64

func (g GoldConfirm) Error() string { return "gold confirmation needed" }

type SublimeResult struct {
	Equip         *domainitem.Item
	Ledger        *Ledger
	Wallet        map[string]interface{}
	FlagStr       string
	DustRemaining *int
	NeedConfirm   int64
	Char          *character.Character
	GoldSpent     int64
}

func (r *SublimeResult) finish(ctx context.Context, bench *Bench, err error) (*SublimeResult, error) {
	r.Ledger = bench.Ledger
	if err != nil {
		r.Equip = nil
		err = bench.Cancel(ctx, err)
		var confirm GoldConfirm
		if errors.As(err, &confirm) {
			r.NeedConfirm = int64(confirm)
			return r, nil
		}
		return r, err
	}
	r.Wallet, r.Char = bench.Wallet(), bench.Char
	return r, nil
}

func (b *Bench) takeDust(ctx context.Context, templateID int, preferID int64, need int, price int64, autoBuy bool, res *SublimeResult) error {
	have, stacks, err := b.Stock(ctx, templateID, preferID)
	if err != nil {
		return err
	}
	missing := int64(max(need-have, 0))
	if missing > 0 && !autoBuy {
		return GoldConfirm(missing * price)
	}
	if err := b.PayUnboundGold(ctx, missing*price); err != nil {
		return err
	}
	res.GoldSpent = missing * price
	if err := b.TakeStacks(ctx, stacks, min(need, have)); err != nil {
		return err
	}
	if len(stacks) > 0 {
		left := b.Ledger.Left(stacks[0].ID)
		res.DustRemaining = &left
	}
	return nil
}

func (b *Bench) SublimeStep(ctx context.Context, gear *domainitem.Item, dustID int64, tier func(int) (int, float64), autoBuy bool) (*SublimeResult, error) {
	res := &SublimeResult{Equip: gear}
	flag := parseFlagStringMap(gear.Properties["flag"])
	level, bonus := equipPropertyInt(flag, "sublimeId"), equipPropertyInt(flag, "sublimeAdd")
	if level >= MaxSublimeLevel {
		return res.finish(ctx, b, refuseSublimeMax)
	}
	need, rate := tier(level + 1)
	if need <= 0 {
		return res.finish(ctx, b, refuseSublimeGear)
	}
	if err := b.takeDust(ctx, SublimeDustTID, dustID, need, SublimeDustGoldPrice, autoBuy, res); err != nil {
		return res.finish(ctx, b, err)
	}
	if rand.Float64()*100 < rate+float64(bonus*sublimeFailBonus) {
		flag["sublimeId"], flag["sublimeAdd"] = level+1, 0
		if equipPropertyInt(flag, "sublimeElement") <= 0 {
			flag["sublimeElement"] = 1
		}
	} else {
		flag["sublimeAdd"] = bonus + 1
	}
	return b.saveFlag(ctx, res, flag)
}

func (b *Bench) RestrainStep(ctx context.Context, gear *domainitem.Item, dustID int64, element int, autoBuy bool) (*SublimeResult, error) {
	res := &SublimeResult{Equip: gear}
	flag := parseFlagStringMap(gear.Properties["flag"])
	if element < 1 || element > 6 || equipPropertyInt(flag, "sublimeId") <= 0 || equipPropertyInt(flag, "sublimeElement") == element {
		return res.finish(ctx, b, refuseRestrain)
	}
	if err := b.takeDust(ctx, RestrainDustTID, dustID, 1, RestrainDustGoldPrice, autoBuy, res); err != nil {
		return res.finish(ctx, b, err)
	}
	flag["sublimeElement"] = element
	return b.saveFlag(ctx, res, flag)
}

func (b *Bench) saveFlag(ctx context.Context, res *SublimeResult, flag map[string]interface{}) (*SublimeResult, error) {
	raw, err := json.Marshal(flag)
	if err == nil {
		res.FlagStr = string(raw)
		res.Equip.Properties["flag"] = res.FlagStr
		err = b.Save(ctx, res.Equip)
	}
	return res.finish(ctx, b, err)
}

func isExcellentOrange(gear *domainitem.Item) bool {
	return domainitem.EquipmentDisplayColorFromColorCode(gear.ColorCode) == 4 &&
		domainitem.ResolveEquipmentPrefixType(gear.Properties["preNameType"], gear.ColorCode) == 5
}

func canSublime(gear *domainitem.Item, tpl *models.EquiptTemplateTemplate) bool {
	return IsRemodelGear(tpl) && int(tpl.ReqLevel) >= 50 && gear.IsBound && isExcellentOrange(gear)
}

func (s *Service) SublimeEquip(ctx context.Context, charID, equipID, dustID int64, autoBuy bool) (*SublimeResult, error) {
	bench, err := s.OpenBench(ctx, charID)
	if err != nil {
		return nil, err
	}
	defer bench.Close()
	gear, err := bench.Gear(ctx, equipID)
	if err != nil {
		return nil, refuseSublimeGear
	}
	tpl := s.GetEquipmentTemplate(gear.TemplateID)
	if s.gameDataRec == nil || !canSublime(gear, tpl) {
		return nil, refuseSublimeGear
	}
	return bench.SublimeStep(ctx, gear, dustID, func(level int) (int, float64) {
		row := s.gameDataRec.GetSublimation(level)
		if row == nil {
			return 0, 0
		}
		if isAttackEquipPosition(int(tpl.Position)) {
			return max(int(row.ItemNum1), 1), float64(row.Rate)
		}
		return max(int(row.ItemNum2), 1), float64(row.Rate)
	}, autoBuy)
}

func (s *Service) RestrainEquip(ctx context.Context, charID, equipID, dustID int64, element int, autoBuy bool) (*SublimeResult, error) {
	bench, err := s.OpenBench(ctx, charID)
	if err != nil {
		return nil, err
	}
	defer bench.Close()
	gear, err := bench.Gear(ctx, equipID)
	if err != nil || !IsRemodelGear(s.GetEquipmentTemplate(gear.TemplateID)) {
		return nil, refuseSublimeGear
	}
	return bench.RestrainStep(ctx, gear, dustID, element, autoBuy)
}

func parseFlagStringMap(raw interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	str, ok := raw.(string)
	if !ok || str == "" {
		return out
	}
	_ = json.Unmarshal([]byte(str), &out)
	return out
}
