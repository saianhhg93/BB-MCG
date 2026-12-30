// Wedding hall booking/cancellation/entry and confession proposal (VDAY) logic.
package marriage

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmarriage "mcgame-server/internal/domain/marriage"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const proposalCardTID = 4189

type WeddingItemPort interface {
	GetAllItems(ctx context.Context, charID int64) ([]*domainitem.Item, error)
	ConsumeItemStackByID(ctx context.Context, charID, itemID int64, count int) (*domainitem.Item, bool, error)
	AddItemWithBind(ctx context.Context, charID int64, templateID int, itemType domainitem.ItemType, stackCount int, isBound bool) (*domainitem.Item, error)
}

type weddingTierSpec struct {
	MapID         int
	SilverCost    int64
	InvitationTID int
}

var weddingTiers = map[int]weddingTierSpec{
	1: {MapID: 64, SilverCost: 2990000, InvitationTID: 1691},
	2: {MapID: 63, SilverCost: 3990000, InvitationTID: 1692},
	3: {MapID: 65, SilverCost: 5000000, InvitationTID: 1693},
}

func (s *Service) SetWeddingRepository(r domainmarriage.WeddingRepository) { s.weddingRepo = r }
func (s *Service) SetWeddingItemPort(p WeddingItemPort)                 { s.itemSvc = p }
func (s *Service) SetInvitationDelivery(g rewards.Granter)              { s.invitations = g }

func validateCleanText(v string, maxRunes int) bool {
	trimmed := strings.TrimSpace(v)
	if trimmed == "" || len([]rune(trimmed)) > maxRunes {
		return false
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func deductMarriageSilver(char *domainchar.Character, cost int64) error {
	if cost <= 0 {
		return nil
	}
	if char == nil || char.MoneyBind+char.Money < cost {
		return pkgerrors.ErrInsufficientFunds
	}
	bindUse := cost
	if bindUse > char.MoneyBind {
		bindUse = char.MoneyBind
	}
	if bindUse > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return err
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return err
		}
	}
	return nil
}

func formatBookingDTOs(rows []*domainmarriage.WeddingBooking) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(rows))
	for _, b := range rows {
		if b == nil {
			continue
		}
		out = append(out, map[string]interface{}{
			"id":    b.ID,
			"cid":   b.HostCID,
			"pid":   b.PartnerCID,
			"cname": b.HostName,
			"pname": b.PartnerName,
			"line":  b.LineID,
			"mid":   b.MapID,
			"date":  b.ScheduledAt.UnixMilli(),
			"flag":  b.EntryFlag,
		})
	}
	return out
}

func (s *Service) BookWeddingHall(ctx context.Context, charID int64, lineID, hour, minute, flag int) ([]map[string]interface{}, map[string]interface{}, *domainchar.Character, error) {
	if s.weddingRepo == nil || s.repo == nil || s.characterRepo == nil {
		return nil, nil, nil, pkgerrors.ErrSystemError
	}
	if hour < 0 || hour > 22 || minute < 0 || minute > 59 || (flag != 0 && flag != 1) {
		return nil, nil, nil, pkgerrors.ErrInvalidInput
	}
	if lineID <= 0 {
		lineID = 1
	}
	marriageRec, err := s.repo.FindByPartner(ctx, charID)
	if err != nil || marriageRec == nil {
		return nil, nil, nil, pkgerrors.ErrNotFound
	}
	partnerID := marriageRec.Partner1ID
	if partnerID == charID {
		partnerID = marriageRec.Partner2ID
	}
	hostChar, err := s.characterRepo.FindByID(ctx, charID)
	if err != nil || hostChar == nil {
		return nil, nil, nil, pkgerrors.ErrCharacterNotFound
	}
	partnerChar, err := s.characterRepo.FindByID(ctx, partnerID)
	if err != nil || partnerChar == nil {
		return nil, nil, nil, pkgerrors.ErrCharacterNotFound
	}
	tier, ok := weddingTiers[marriageRec.RingType]
	if !ok {
		tier = weddingTiers[1]
	}

	now := gametime.Now()
	scheduled := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, gametime.ICT)
	if scheduled.Before(now) {
		scheduled = scheduled.Add(24 * time.Hour)
	}
	booking := &domainmarriage.WeddingBooking{
		HostCID:     hostChar.ID,
		PartnerCID:  partnerChar.ID,
		HostName:    hostChar.Name,
		PartnerName: partnerChar.Name,
		LineID:      lineID,
		MapID:       tier.MapID,
		WeddingType: marriageRec.RingType,
		ScheduledAt: scheduled,
		EntryFlag:   flag,
	}
	err = rewards.Settle(ctx, s.characterRepo, hostChar, func(c *domainchar.Character) error {
		return deductMarriageSilver(c, tier.SilverCost)
	}, func() error {
		if _, saveErr := s.weddingRepo.UpsertBooking(ctx, booking); saveErr != nil || flag != 1 {
			return saveErr
		}
		giveErr := rewards.Give(ctx, s.invitations, hostChar.ID, rewards.Gift{TemplateID: tier.InvitationTID, Qty: 5, Bound: true})
		if giveErr == nil {
			return nil
		}
		_, undoErr := s.weddingRepo.CancelBooking(ctx, hostChar.ID)
		return errors.Join(giveErr, undoErr)
	})
	if err != nil {
		return nil, nil, nil, err
	}

	rows, err := s.weddingRepo.ListBookings(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	diff := scheduled.Sub(now)
	remH := int(diff.Hours())
	remM := int(diff.Minutes()) % 60
	sysEvent := map[string]interface{}{
		"t": 118,
		"c": hostChar.ID,
		"n": hostChar.Name,
		"h": remH,
		"m": remM,
		"l": lineID,
	}
	return formatBookingDTOs(rows), sysEvent, hostChar, nil
}

func (s *Service) CancelWeddingHall(ctx context.Context, charID int64) ([]map[string]interface{}, bool, error) {
	if s.weddingRepo == nil {
		return nil, false, pkgerrors.ErrSystemError
	}
	cancelled, err := s.weddingRepo.CancelBooking(ctx, charID)
	if err != nil {
		return nil, false, err
	}
	rows, err := s.weddingRepo.ListBookings(ctx)
	if err != nil {
		return nil, cancelled, err
	}
	return formatBookingDTOs(rows), cancelled, nil
}

func (s *Service) EnterWeddingHall(ctx context.Context, charID, hostCID int64) (int, error) {
	if s.weddingRepo == nil {
		return 0, pkgerrors.ErrSystemError
	}
	rows, err := s.weddingRepo.ListBookings(ctx)
	if err != nil {
		return 0, err
	}
	var target *domainmarriage.WeddingBooking
	for _, b := range rows {
		if b != nil && (b.HostCID == hostCID || b.PartnerCID == hostCID) {
			target = b
			break
		}
	}
	if target == nil {
		return 0, pkgerrors.ErrNotFound
	}
	if target.EntryFlag == 1 && charID != target.HostCID && charID != target.PartnerCID {
		hasInvite := false
		if s.itemSvc != nil {
			tier := weddingTiers[target.WeddingType]
			items, _ := s.itemSvc.GetAllItems(ctx, charID)
			for _, it := range items {
				if it != nil && it.SlotType == domainitem.SlotTypeBag && it.StackCount > 0 {
					if it.TemplateID == tier.InvitationTID || (it.TemplateID >= 1691 && it.TemplateID <= 1693) {
						hasInvite = true
						break
					}
				}
			}
		}
		if !hasInvite {
			return 0, pkgerrors.ErrUnauthorized
		}
	}
	return target.MapID, nil
}

func (s *Service) ProposalToSomeOne(ctx context.Context, charID int64, words, targetName string, times int) error {
	if s.weddingRepo == nil || s.characterRepo == nil || s.itemSvc == nil {
		return pkgerrors.ErrSystemError
	}
	if !validateCleanText(targetName, 30) || !validateCleanText(words, 40) || times < 1 || times > 120 {
		return pkgerrors.ErrInvalidInput
	}
	sender, err := s.characterRepo.FindByID(ctx, charID)
	if err != nil || sender == nil {
		return pkgerrors.ErrCharacterNotFound
	}
	items, err := s.itemSvc.GetAllItems(ctx, charID)
	if err != nil {
		return err
	}
	total := 0
	for _, it := range items {
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == proposalCardTID && it.StackCount > 0 {
			total += it.StackCount
		}
	}
	if total < times {
		return pkgerrors.ErrInsufficientFunds
	}
	left := times
	for _, it := range items {
		if left <= 0 {
			break
		}
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == proposalCardTID && it.StackCount > 0 {
			take := left
			if it.StackCount < take {
				take = it.StackCount
			}
			if _, _, cErr := s.itemSvc.ConsumeItemStackByID(ctx, charID, it.ID, take); cErr != nil {
				s.returnProposalCards(ctx, charID, times-left)
				return cErr
			}
			left -= take
		}
	}
	var targetCID int64
	var targetGender int
	if targetChar, err := s.characterRepo.FindByName(ctx, strings.TrimSpace(targetName)); err == nil && targetChar != nil {
		targetCID = targetChar.ID
		targetGender = targetChar.Gender
		targetName = targetChar.Name
	}
	_, err = s.weddingRepo.InsertProposal(ctx, &domainmarriage.ProposalRecord{
		SenderCID:    sender.ID,
		SenderName:   sender.Name,
		SenderGender: sender.Gender,
		TargetCID:    targetCID,
		TargetName:   strings.TrimSpace(targetName),
		TargetGender: targetGender,
		Words:        strings.TrimSpace(words),
		Times:        times,
	})
	if err != nil {
		s.returnProposalCards(ctx, charID, times)
	}
	return err
}

func (s *Service) returnProposalCards(ctx context.Context, charID int64, qty int) {
	if err := rewards.Give(ctx, s.invitations, charID, rewards.Gift{TemplateID: proposalCardTID, Qty: qty}); err != nil {
		s.logger.Error("proposal cards not returned", zap.Int64("char_id", charID), zap.Int("qty", qty), zap.Error(err))
	}
}

func (s *Service) GetMyProposals(ctx context.Context, targetCID int64) (map[string]interface{}, error) {
	if s.weddingRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	rows, err := s.weddingRepo.ListProposalsForChar(ctx, targetCID)
	if err != nil {
		return nil, err
	}
	otherList := make([]map[string]interface{}, 0)
	myList := make([]map[string]interface{}, 0)
	sentTo := make(map[int64]bool)
	recvFrom := make(map[int64]int)
	r1 := 0
	for _, p := range rows {
		if p == nil {
			continue
		}
		if p.SenderCID == targetCID {
			r1 += p.Times
			if p.TargetCID > 0 {
				sentTo[p.TargetCID] = true
			}
			myList = append(myList, map[string]interface{}{
				"name":   p.TargetName,
				"wish":   p.Words,
				"gender": p.TargetGender,
			})
		} else if p.TargetCID == targetCID {
			recvFrom[p.SenderCID] = p.SenderGender
			otherList = append(otherList, map[string]interface{}{
				"name":   p.SenderName,
				"wish":   p.Words,
				"gender": p.SenderGender,
			})
		}
	}
	selfGender := 0
	if s.characterRepo != nil {
		if ch, err := s.characterRepo.FindByID(ctx, targetCID); err == nil && ch != nil {
			selfGender = ch.Gender
		}
	}
	r2, r3, r4 := 0, 0, 0
	for otherCID, otherGender := range recvFrom {
		if !sentTo[otherCID] {
			continue
		}
		switch {
		case selfGender == 0 && otherGender == 0:
			r2++
		case selfGender == 1 && otherGender == 1:
			r4++
		default:
			r3++
		}
	}
	return map[string]interface{}{
		"data": map[string]interface{}{
			"other": otherList,
			"my":    myList,
		},
		"r1": r1,
		"r2": r2,
		"r3": r3,
		"r4": r4,
	}, nil
}

func (s *Service) GetProposalsRank(ctx context.Context) ([]map[string]interface{}, error) {
	if s.weddingRepo == nil {
		return []map[string]interface{}{}, nil
	}
	rows, err := s.weddingRepo.GetProposalsRank(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, 3)
	for _, r := range rows {
		if r == nil {
			continue
		}
		out = append(out, map[string]interface{}{
			"name":   r.Name,
			"gender": r.Gender,
			"data":   r.TotalScore,
		})
	}
	return out, nil
}
