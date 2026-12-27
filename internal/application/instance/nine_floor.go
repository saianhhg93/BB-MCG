// Kiếp Nạn Vô Ưu (Nine Floor Boss, floors 1..9) real combat validation, victory hook, D9 migration, and K3 rewards.
package instance

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"
)

const (
	nineFloorStateVersion = 2
)

type NineFloorClaimResult struct {
	Char        *domainchar.Character
	Payload     map[string]interface{}
	Changes     appitem.LedgerChanges
	GoldChanged bool
	Flush       *stagerun.FlushResult
	Notice      string
	OK          bool
}

func isRestrictedNineFloorMap(mapID int, copyFlag int) bool {
	if copyFlag > 0 {
		return true
	}
	switch {
	case mapID == 78 || mapID == 110:
		return true
	case mapID >= 79 && mapID <= 86:
		return true
	case mapID >= 500 && mapID <= 588:
		return true
	case mapID >= 621 && mapID <= 645:
		return true
	case mapID >= 2003 && mapID <= 2007:
		return true
	default:
		return false
	}
}

func (s *Service) normalizeNineFloorState(st map[string]interface{}, today string) bool {
	dirty := false
	if stagerun.ReadInt(st, "v", 0) != nineFloorStateVersion {
		_, hadLegacy := st["f"]
		if !hadLegacy {
			_, hadLegacy = st["digits"]
		}
		if !hadLegacy {
			_, hadLegacy = st["claimed"]
		}
		if hadLegacy {
			st["f"] = 0
			st["digits"] = ""
			st["claimed"] = 0
		}
		st["v"] = nineFloorStateVersion
		dirty = true
	}
	if stagerun.ReadString(st, "day") != today {
		st["day"] = today
		st["claimed"] = 0
		st["digits"] = ""
		dirty = true
	}
	return dirty
}

func (s *Service) InitNineFloorPanel(ctx context.Context, charID int64) map[string]interface{} {
	if charID <= 0 {
		return s.buildNineFloorPayload(0, 0, "")
	}
	today := gametime.DayKey(s.nowFn())
	st, err := s.stateStore.Update(ctx, charID, domainfeature.FeatureNineFloor, func(m map[string]interface{}) (bool, error) {
		return s.normalizeNineFloorState(m, today), nil
	})
	if err != nil {
		return s.buildNineFloorPayload(0, 0, "")
	}
	return s.buildNineFloorPayload(
		stagerun.ReadInt(st, "f", 0),
		stagerun.ReadInt(st, "claimed", 0),
		stagerun.ReadString(st, "digits"),
	)
}

func (s *Service) ValidateNineFloorChallenge(
	ctx context.Context,
	roster []*domainchar.Character,
	currentMapID int,
	mapCopyFlag int,
	floor int,
	inBattleFn func(int64) bool,
) (int, string, error) {
	if !NineFloorOpen() {
		return 0, FeatureNotOpenMessage, nil
	}
	if floor < 1 || floor > NineFloorMax {
		return 0, "Tầng Kiếp Nạn không hợp lệ.", nil
	}
	if isRestrictedNineFloorMap(currentMapID, mapCopyFlag) {
		return 0, "Không thể khiêu chiến Kiếp Nạn Vô Ưu trong phó bản hoặc bản đồ PvP.", nil
	}
	today := gametime.DayKey(s.nowFn())
	valid, msg := stagerun.ValidatePartyMembers(roster, func(m *domainchar.Character) (bool, string) {
		if m.Level < NineFloorMinLevel {
			return false, fmt.Sprintf("%s chưa đạt cấp %d.", m.Name, NineFloorMinLevel)
		}
		if inBattleFn != nil && inBattleFn(m.ID) {
			return false, fmt.Sprintf("%s đang trong trận đấu khác.", m.Name)
		}
		st, err := s.stateStore.Update(ctx, m.ID, domainfeature.FeatureNineFloor, func(cur map[string]interface{}) (bool, error) {
			return s.normalizeNineFloorState(cur, today), nil
		})
		if err != nil {
			return false, fmt.Sprintf("Không thể đọc tiến độ của %s.", m.Name)
		}
		topFloor := stagerun.ReadInt(st, "f", 0)
		if floor > topFloor+1 {
			return false, fmt.Sprintf("%s chưa mở khóa Tầng %d.", m.Name, floor)
		}
		return true, ""
	})
	if !valid {
		return 0, msg, nil
	}
	maxLv := stagerun.MaxMemberLevel(roster)
	if maxLv < NineFloorMinLevel {
		maxLv = NineFloorMinLevel
	}
	return maxLv, "", nil
}

func (s *Service) OnNineFloorBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	if !ev.Won || ev.StageKey != stagerun.StageNineFloor {
		return
	}
	floor := ev.StageFloor
	if floor < 1 || floor > NineFloorMax {
		return
	}
	today := gametime.DayKey(s.nowFn())
	for _, charID := range ev.PlayerIDs {
		if charID <= 0 {
			continue
		}
		_, err := s.stateStore.Update(ctx, charID, domainfeature.FeatureNineFloor, func(st map[string]interface{}) (bool, error) {
			s.normalizeNineFloorState(st, today)
			topFloor := stagerun.ReadInt(st, "f", 0)
			if floor > topFloor {
				topFloor = floor
				st["f"] = topFloor
				grants := []stagerun.RewardGrant{{TemplateID: stagerun.NineFloorItemLinhVu, Qty: stagerun.NineFloorFirstLinhVu}}
				if floor == 3 || floor == 6 || floor == 9 {
					grants = append(grants, stagerun.RewardGrant{TemplateID: stagerun.NineFloorItemLongVu, Qty: stagerun.NineFloorFirstLongVu})
				}
				stagerun.QueuePending(st, fmt.Sprintf("nine_first_%d", floor), grants)
			}
			digits := stagerun.ReadString(st, "digits")
			token := strconv.Itoa(floor)
			if !strings.Contains(digits, token) {
				st["digits"] = digits + token
			}
			return true, nil
		})
		if err == nil && s.dailyActRecorder != nil {
			_ = s.dailyActRecorder(ctx, charID, "38", 1)
		}
	}
}

func (s *Service) FlushNineFloorPending(ctx context.Context, charID int64) (*stagerun.FlushResult, error) {
	return stagerun.FlushPending(ctx, s.stateStore, s.itemSvc, charID, domainfeature.FeatureNineFloor)
}

func highestDigitFloor(digits string) int {
	best := 0
	for i := 0; i < len(digits); i++ {
		ch := digits[i]
		if ch >= '1' && ch <= '9' {
			f := int(ch - '0')
			if f > best {
				best = f
			}
		}
	}
	return best
}

func (s *Service) ClaimNineFloorAward(ctx context.Context, charID int64, floorID, awardType int) (*domainchar.Character, map[string]interface{}, string, bool) {
	res := s.ClaimNineFloorAwardDetailed(ctx, charID, floorID, awardType)
	return res.Char, res.Payload, res.Notice, res.OK
}

func (s *Service) ClaimNineFloorAwardDetailed(ctx context.Context, charID int64, floorID, awardType int) *NineFloorClaimResult {
	out := &NineFloorClaimResult{Payload: s.buildNineFloorPayload(0, 0, "")}
	if !NineFloorOpen() {
		out.Notice = FeatureNotOpenMessage
		return out
	}
	if charID <= 0 || s.charRepo == nil {
		out.Notice = "Không tìm thấy nhân vật."
		return out
	}
	flush, _ := s.FlushNineFloorPending(ctx, charID)
	out.Flush = flush

	today := gametime.DayKey(s.nowFn())
	_ = s.stateStore.WithLock(charID, func() error {
		st, err := s.stateStore.Load(ctx, charID, domainfeature.FeatureNineFloor)
		if err != nil {
			out.Notice = "Không thể đọc dữ liệu Kiếp Nạn Vô Ưu."
			return err
		}
		if s.normalizeNineFloorState(st, today) {
			if saveErr := s.stateStore.Save(ctx, charID, domainfeature.FeatureNineFloor, st); saveErr != nil {
				out.Notice = "Không thể lưu dữ liệu Kiếp Nạn Vô Ưu."
				return saveErr
			}
		}
		topFloor := stagerun.ReadInt(st, "f", 0)
		claimed := stagerun.ReadInt(st, "claimed", 0)
		digits := stagerun.ReadString(st, "digits")
		out.Payload = s.buildNineFloorPayload(topFloor, claimed, digits)

		if claimed >= NineFloorDailyMax {
			out.Notice = "Hôm nay bạn đã nhận thưởng Kiếp Nạn Vô Ưu rồi."
			return nil
		}

		isDirect := awardType == 1 && floorID == 10
		rewardFloor := 0
		if isDirect {
			if topFloor < 1 {
				out.Notice = "Bạn chưa vượt tầng nào để trực tiếp nhận thưởng."
				return nil
			}
			rewardFloor = topFloor
		} else {
			rewardFloor = highestDigitFloor(digits)
			if rewardFloor < 1 {
				out.Notice = "Hôm nay bạn chưa vượt tầng nào"
				return nil
			}
		}

		char, cErr := s.charRepo.FindByID(ctx, charID)
		if cErr != nil || char == nil {
			out.Notice = "Không tìm thấy nhân vật."
			return cErr
		}
		out.Char = char
		if isDirect && char.Gold < NineFloorClaimGold {
			out.Notice = fmt.Sprintf("Không đủ %d vàng để trực tiếp nhận thưởng.", NineFloorClaimGold)
			return nil
		}

		grants := []stagerun.RewardGrant{{TemplateID: stagerun.NineFloorItemLinhVu, Qty: rewardFloor}}
		if longVu := rewardFloor / 3; longVu > 0 {
			grants = append(grants, stagerun.RewardGrant{TemplateID: stagerun.NineFloorItemLongVu, Qty: longVu})
		}

		if s.itemSvc == nil {
			out.Notice = "Hệ thống vật phẩm chưa sẵn sàng."
			return errors.New("item service is nil")
		}
		ledger := s.itemSvc.OpenLedger(charID)
		bagGrants := make([]appitem.BagGrant, 0, len(grants))
		for _, g := range grants {
			bagGrants = append(bagGrants, appitem.BagGrant{TemplateID: g.TemplateID, Count: g.Qty})
		}
		if roomErr := ledger.Room(ctx, bagGrants...); roomErr != nil {
			if errors.Is(roomErr, pkgerrors.ErrInventoryFull) {
				out.Notice = "Túi đồ đã đầy, không thể nhận thưởng."
				return nil
			}
			out.Notice = "Không thể kiểm tra túi đồ."
			return roomErr
		}

		goldDeducted := false
		if isDirect {
			if _, dErr := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, NineFloorClaimGold); dErr != nil {
				out.Notice = fmt.Sprintf("Không đủ %d vàng để trực tiếp nhận thưởng.", NineFloorClaimGold)
				return nil
			}
			if uErr := s.charRepo.Update(ctx, char); uErr != nil {
				_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyGold, NineFloorClaimGold)
				out.Notice = "Không thể trừ vàng, vui lòng thử lại."
				return uErr
			}
			goldDeducted = true
		}

		rollbackGold := func() {
			if goldDeducted {
				_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyGold, NineFloorClaimGold)
				_ = s.charRepo.Update(ctx, char)
			}
		}

		for _, g := range bagGrants {
			if _, gErr := ledger.Give(ctx, g); gErr != nil {
				_ = ledger.Undo(ctx)
				rollbackGold()
				out.Notice = "Không thể trao thưởng, đã hoàn lại."
				return gErr
			}
		}

		st["claimed"] = 1
		if sErr := s.stateStore.Save(ctx, charID, domainfeature.FeatureNineFloor, st); sErr != nil {
			_ = ledger.Undo(ctx)
			rollbackGold()
			out.Notice = "Không thể lưu trạng thái nhận thưởng, đã hoàn lại."
			return sErr
		}

		out.Changes = ledger.Drain()
		out.GoldChanged = goldDeducted
		out.Payload = s.buildNineFloorPayload(topFloor, 1, digits)
		out.Notice = fmt.Sprintf("Đã nhận thưởng Kiếp Nạn Vô Ưu (Tầng %d).", rewardFloor)
		out.OK = true
		return nil
	})
	return out
}

func (s *Service) AttachNineFloorBoss(ctx context.Context, charID int64, floor int) (int, bool) {
	if !NineFloorOpen() || s.charRepo == nil {
		return 0, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return 0, false
	}
	_, msg, vErr := s.ValidateNineFloorChallenge(ctx, []*domainchar.Character{char}, char.MapID, 0, floor, nil)
	if vErr != nil || msg != "" {
		return 0, false
	}
	return floor, true
}

func (s *Service) GetNineBossAward(ctx context.Context, charID int64, floorID, awardType int) (*domainchar.Character, map[string]interface{}, bool) {
	res := s.ClaimNineFloorAwardDetailed(ctx, charID, floorID, awardType)
	return res.Char, res.Payload, res.OK
}
