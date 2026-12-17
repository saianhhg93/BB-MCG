// Miscellaneous Phase 4 social features: card game, inviters, online friends, groupon gifts, showtime votes, and defender morale/mobai.
package social

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	showTimeItem1 = 6195
	showTimeItem2 = 6765
	maxInvitesCap = 10
)

func (s *Service) GetOnlineFriendList(ctx context.Context, charID int64) ([]map[string]interface{}, error) {
	friends, err := s.repo.FindFriends(ctx, charID)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, len(friends))
	for _, rel := range friends {
		if rel == nil || rel.OtherID <= 0 {
			continue
		}
		if s.IsCharacterOnline(rel.OtherID) {
			out = append(out, map[string]interface{}{
				"cid":  rel.OtherID,
				"name": rel.OtherName,
			})
		}
	}
	return out, nil
}

func (s *Service) ChangeCard(ctx context.Context, charID int64, flags [5]bool) (map[string]interface{}, *domainchar.Character, error) {
	if s.charRepo == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, pkgerrors.ErrCharacterNotFound
	}
	state, err := s.loadSocialFeatureMap(ctx, charID, domainfeature.FeatureCardGame)
	if err != nil {
		return nil, nil, err
	}
	changeTime := int(anyInt64(state["changeTime"]))
	cost := int64(changeTime) * 5
	if cost > 0 {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
			return nil, nil, err
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, nil, err
		}
	}
	nextTime := changeTime + 1
	state["changeTime"] = nextTime
	resp := map[string]interface{}{
		"changeTime": nextTime,
	}
	for i := 0; i < 5; i++ {
		if flags[i] {
			val := 1 + rand.Intn(6)
			key := fmt.Sprintf("s%d", i+1)
			state[key] = val
			resp[key] = val
		}
	}
	if err := s.saveSocialFeatureMap(ctx, charID, domainfeature.FeatureCardGame, state); err != nil {
		return nil, nil, err
	}
	return resp, char, nil
}

func (s *Service) SubmitInviter(ctx context.Context, charID int64, serverID int, inviterName string) (int, error) {
	trimmed := strings.TrimSpace(inviterName)
	if trimmed == "" {
		return 5, nil
	}
	if !validateSocialText(trimmed, 30) || serverID <= 0 {
		return 1, nil
	}
	if s.charRepo == nil || s.phase4Repo == nil {
		return 1, pkgerrors.ErrSystemError
	}
	selfChar, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || selfChar == nil {
		return 1, nil
	}
	inviter, err := s.charRepo.FindByName(ctx, trimmed)
	if err != nil || inviter == nil {
		return 1, nil
	}
	if inviter.Level < 50 {
		return 2, nil
	}
	if inviter.AccountID == selfChar.AccountID || inviter.ID == selfChar.ID {
		return 3, nil
	}
	cnt, err := s.phase4Repo.CountSocialInvites(ctx, inviter.ID)
	if err == nil && cnt >= maxInvitesCap {
		return 4, nil
	}
	if err := s.phase4Repo.SubmitSocialInviter(ctx, charID, serverID, inviter.ID, inviter.Name); err != nil {
		return 1, err
	}
	return 0, nil
}

func (s *Service) SendGiftTo(ctx context.Context, charID int64, targetName, itemIDStr string) (int64, string, error) {
	if !validateSocialText(targetName, 30) || strings.TrimSpace(itemIDStr) == "" {
		return 0, "Tên nhân vật hoặc vật phẩm không hợp lệ", nil
	}
	if s.charRepo == nil {
		return 0, "Hệ thống chưa sẵn sàng", pkgerrors.ErrSystemError
	}
	target, err := s.charRepo.FindByName(ctx, strings.TrimSpace(targetName))
	if err != nil || target == nil {
		return 0, "Không tìm thấy người chơi nhận quà", nil
	}
	if target.ID == charID {
		return 0, "Không thể tự tặng quà cho bản thân", nil
	}
	if s.phase4Repo != nil {
		raw, _ := json.Marshal(map[string]interface{}{"targetCid": target.ID, "itemId": itemIDStr})
		_, _ = s.phase4Repo.InsertGMReport(ctx, charID, "groupon_gift", raw)
	}
	return target.ID, fmt.Sprintf("Đã gửi quà cho %s thành công", target.Name), nil
}

func (s *Service) SearchForGift(ctx context.Context, charID int64) (bool, error) {
	state, err := s.loadSocialFeatureMap(ctx, charID, domainfeature.FeatureDefenderSocial)
	if err != nil {
		return false, err
	}
	pending, _ := state["pendingGift"].(bool)
	return pending, nil
}

func (s *Service) VoteForShowTime(ctx context.Context, charID, candidateID int64, count, itemTID int) (map[string]interface{}, bool, error) {
	if candidateID <= 0 || count <= 0 || (itemTID != showTimeItem1 && itemTID != showTimeItem2) {
		return nil, false, pkgerrors.ErrInvalidInput
	}
	if s.itemSvc == nil || s.phase4Repo == nil {
		return nil, false, pkgerrors.ErrSystemError
	}
	items, err := s.itemSvc.GetAllItems(ctx, charID)
	if err != nil {
		return nil, false, err
	}
	total := 0
	for _, it := range items {
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == itemTID && it.StackCount > 0 {
			total += it.StackCount
		}
	}
	if total < count {
		return nil, false, pkgerrors.ErrInsufficientFunds
	}
	left := count
	for _, it := range items {
		if left <= 0 {
			break
		}
		if it != nil && it.SlotType == domainitem.SlotTypeBag && it.TemplateID == itemTID && it.StackCount > 0 {
			take := left
			if it.StackCount < take {
				take = it.StackCount
			}
			if _, _, cErr := s.itemSvc.ConsumeItemStackByID(ctx, charID, it.ID, take); cErr != nil {
				return nil, false, cErr
			}
			left -= take
		}
	}
	if err := s.phase4Repo.UpsertShowtimeVote(ctx, candidateID, int64(count)); err != nil {
		return nil, false, err
	}
	rows, err := s.phase4Repo.ListShowtimeVotes(ctx)
	if err != nil {
		return nil, false, err
	}
	entries := make(map[string]interface{}, len(rows))
	for i, row := range rows {
		entries[strconv.FormatInt(row.CandidateID, 10)] = map[string]interface{}{
			"a": row.Area,
			"n": row.Name,
			"i": row.Picture,
			"v": row.Votes,
			"r": i + 1,
		}
	}
	return entries, true, nil
}

func (s *Service) GuwushiqiByDefencer(ctx context.Context, charID int64, param int) (*domainchar.Character, error) {
	if s.charRepo == nil {
		return nil, pkgerrors.ErrSystemError
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, pkgerrors.ErrCharacterNotFound
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, 10); err != nil {
		return nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	state, _ := s.loadSocialFeatureMap(ctx, charID, domainfeature.FeatureDefenderSocial)
	state["moraleCount"] = anyInt64(state["moraleCount"]) + 1
	state["moraleParam"] = param
	_ = s.saveSocialFeatureMap(ctx, charID, domainfeature.FeatureDefenderSocial, state)
	return char, nil
}

func (s *Service) UpdateDefencerMobai(ctx context.Context, charID int64, count int, defencerID int64) error {
	if count <= 0 || defencerID <= 0 {
		return pkgerrors.ErrInvalidInput
	}
	state, err := s.loadSocialFeatureMap(ctx, charID, domainfeature.FeatureDefenderSocial)
	if err != nil {
		return err
	}
	state["mobaiCount"] = anyInt64(state["mobaiCount"]) + int64(count)
	state["lastDefencerId"] = defencerID
	return s.saveSocialFeatureMap(ctx, charID, domainfeature.FeatureDefenderSocial, state)
}
