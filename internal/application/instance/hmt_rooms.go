// Open-sourced by BaoLT

// Phòng Tu Luyện Ảo Ma (HMT XLS) room logic (FIX_26). Wire contract mirrors Flash
// XiulianshiPanel.onHMTXLSData and its H5 port:
//   - pubdata.plist: other players cultivating in the public room ({name, iconCode}).
//   - pubdata.plistadv: advanced seats "1".."5" ({cid,name,iconCode,st ms,ab}).
//   - pubdata.flagat: advanced-room entries left today (1 per day).
//   - lev: room tier (level / 100, capped 4); now: server ms.
//   - nmldata only while the caller cultivates in the public room, advdata only while
//     the caller holds an advanced seat, awd only while a reward is pending.
//
// The client timer counts up from st (ms). Rewards accrue per full 10-minute block
// (public cap 9h = 54 blocks, advanced cap 6h = 36 blocks); a partial block is lost
// on cancel. A pending reward must be claimed before cultivating again and cannot be
// claimed while still seated. Portrait iconCode comes from the class table through
// PortraitResolver (wired in cmd/gameserver/main.go).
package instance

import (
	"context"
	"fmt"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

type PortraitResolver func(classID, gender int) int64

const (
	hmtBlockMs      = int64(10 * 60 * 1000)
	hmtPubMaxBlocks = 54
	hmtAdvMaxBlocks = 36
	hmtRoomNone     = 0
	hmtRoomPub      = 1
	hmtRoomAdv      = 2
	hmtAdvSeatCount = 5
)

func (s *Service) SetPortraitResolver(fn PortraitResolver) {
	s.portraitFn = fn
}

func (s *Service) portraitFor(char *domainchar.Character) int64 {
	if char == nil || s.portraitFn == nil {
		return 0
	}
	return s.portraitFn(char.ClassID, char.Gender)
}

func hmtStartMs(st map[string]interface{}) int64 {
	if ms := readInt64FromMap(st, "startMs"); ms > 0 {
		return ms
	}
	return int64(readIntFromMap(st, "startSec", 0)) * 1000
}

func readInt64FromMap(m map[string]interface{}, key string) int64 {
	switch v := m[key].(type) {
	case int64:
		return v
	case float64:
		return int64(v)
	case int:
		return int64(v)
	}
	return 0
}

func hmtBlocks(startMs, nowMs int64, maxBlocks int) int {
	if startMs <= 0 || nowMs <= startMs {
		return 0
	}
	blocks := int((nowMs - startMs) / hmtBlockMs)
	if blocks > maxBlocks {
		blocks = maxBlocks
	}
	return blocks
}

func hmtBlockReward(level, roomType int) (int, int) {
	if roomType == hmtRoomAdv {
		return 400 + level*40, 200 + level*10
	}
	return 200 + level*20, 100 + level*5
}

func (s *Service) BuildHMTData(ctx context.Context, char *domainchar.Character) map[string]interface{} {
	charID, levTier := int64(0), 0
	if char != nil {
		charID = char.ID
		levTier = char.Level / 100
		if levTier > 4 {
			levTier = 4
		}
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS)
	nowMs := s.nowFn().UnixMilli()

	s.mu.RLock()
	advWire := make(map[string]interface{}, len(s.hmtSeats))
	for seatNum, seat := range s.hmtSeats {
		ab := 1
		if seat.CID == charID {
			ab = 0
		}
		advWire[strconv.Itoa(seatNum)] = map[string]interface{}{
			"cid": seat.CID, "name": seat.Name, "iconCode": seat.IconCode,
			"st": float64(seat.StartMs), "ab": ab,
		}
	}
	pubWire := make(map[string]interface{}, len(s.hmtPub))
	for cid, seat := range s.hmtPub {
		if cid == charID {
			continue
		}
		pubWire[strconv.FormatInt(cid, 10)] = map[string]interface{}{"name": seat.Name, "iconCode": seat.IconCode}
	}
	s.mu.RUnlock()

	advLeft := 1
	if day, _ := st["advDay"].(string); day == gametime.DayKey(s.nowFn()) {
		advLeft = 0
	}
	payload := map[string]interface{}{
		"now": float64(nowMs),
		"lev": levTier,
		"pubdata": map[string]interface{}{
			"plist": pubWire, "plistadv": advWire, "flagat": advLeft,
		},
	}
	if readBoolFromMap(st, "hasAward") {
		payload["awd"] = map[string]interface{}{
			"exp":    readIntFromMap(st, "pendingExp", 0),
			"silver": readIntFromMap(st, "pendingSilver", 0),
		}
	}
	switch readIntFromMap(st, "roomType", hmtRoomNone) {
	case hmtRoomAdv:
		payload["advdata"] = map[string]interface{}{"cid": charID}
	case hmtRoomPub:
		if char != nil {
			stMs := hmtStartMs(st)
			if stMs <= 0 {
				stMs = nowMs
			}
			payload["nmldata"] = map[string]interface{}{
				"name": char.Name, "iconCode": s.portraitFor(char), "st": float64(stMs),
			}
		}
	}
	return payload
}

func (s *Service) loadHMTChar(ctx context.Context, charID int64) *domainchar.Character {
	if s.charRepo == nil || charID <= 0 {
		return nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil
	}
	return char
}

func (s *Service) EnterHMTPubRoom(ctx context.Context, charID int64) (map[string]interface{}, string) {
	char := s.loadHMTChar(ctx, charID)
	if char == nil {
		return s.BuildHMTData(ctx, nil), "Không tìm thấy nhân vật."
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS)
	if readBoolFromMap(st, "hasAward") {
		return s.BuildHMTData(ctx, char), "Hãy nhận phần thưởng tu luyện trước khi tu luyện lại."
	}
	if readIntFromMap(st, "roomType", hmtRoomNone) != hmtRoomNone {
		return s.BuildHMTData(ctx, char), "Bạn đang tu luyện rồi."
	}
	nowMs := s.nowFn().UnixMilli()
	st["roomType"] = hmtRoomPub
	st["startMs"] = nowMs
	delete(st, "startSec")
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS, st)
	s.mu.Lock()
	s.hmtPub[charID] = hmtAdvSeat{CID: charID, Name: char.Name, IconCode: s.portraitFor(char), StartMs: nowMs}
	s.mu.Unlock()
	return s.BuildHMTData(ctx, char), "Đã vào Phòng Tu Luyện Công Cộng."
}

func (s *Service) EndHMTRoom(ctx context.Context, char *domainchar.Character, _ int) map[string]interface{} {
	if char == nil {
		return s.BuildHMTData(ctx, nil)
	}
	st := s.loadFeatureMap(ctx, char.ID, domainfeature.FeatureHMTXLS)
	roomType := readIntFromMap(st, "roomType", hmtRoomNone)
	if roomType == hmtRoomNone {
		return s.BuildHMTData(ctx, char)
	}
	maxBlocks := hmtPubMaxBlocks
	if roomType == hmtRoomAdv {
		maxBlocks = hmtAdvMaxBlocks
	}
	blocks := hmtBlocks(hmtStartMs(st), s.nowFn().UnixMilli(), maxBlocks)
	s.mu.Lock()
	if seatNum := readIntFromMap(st, "advSeat", 0); seatNum > 0 && s.hmtSeats[seatNum].CID == char.ID {
		delete(s.hmtSeats, seatNum)
	}
	delete(s.hmtPub, char.ID)
	s.mu.Unlock()
	st["roomType"] = hmtRoomNone
	st["advSeat"] = 0
	delete(st, "startMs")
	delete(st, "startSec")
	if blocks > 0 {
		expPer, silverPer := hmtBlockReward(char.Level, roomType)
		st["hasAward"] = true
		st["pendingExp"] = expPer * blocks
		st["pendingSilver"] = silverPer * blocks
	}
	s.saveFeatureMap(ctx, char.ID, domainfeature.FeatureHMTXLS, st)
	return s.BuildHMTData(ctx, char)
}

func (s *Service) ClaimHMTAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}, bool) {
	char := s.loadHMTChar(ctx, charID)
	if char == nil {
		return nil, s.BuildHMTData(ctx, nil), false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS)
	if !readBoolFromMap(st, "hasAward") || readIntFromMap(st, "roomType", hmtRoomNone) != hmtRoomNone {
		return char, s.BuildHMTData(ctx, char), false
	}
	char.GainExperience(int64(readIntFromMap(st, "pendingExp", 0)))
	_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, int64(readIntFromMap(st, "pendingSilver", 0)))
	_ = s.charRepo.Update(ctx, char)
	delete(st, "hasAward")
	delete(st, "pendingExp")
	delete(st, "pendingSilver")
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS, st)
	return char, s.BuildHMTData(ctx, char), true
}

func (s *Service) EnterHMTAdvRoom(ctx context.Context, charID int64, seatNum int) (*domainchar.Character, map[string]interface{}, string) {
	if seatNum < 1 || seatNum > hmtAdvSeatCount {
		return nil, s.BuildHMTData(ctx, nil), "Vị trí phòng tu luyện không hợp lệ."
	}
	char := s.loadHMTChar(ctx, charID)
	if char == nil {
		return nil, s.BuildHMTData(ctx, nil), "Không tìm thấy nhân vật."
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS)
	today := gametime.DayKey(s.nowFn())
	switch {
	case readBoolFromMap(st, "hasAward"):
		return char, s.BuildHMTData(ctx, char), "Hãy nhận phần thưởng tu luyện trước khi tu luyện lại."
	case readIntFromMap(st, "roomType", hmtRoomNone) != hmtRoomNone:
		return char, s.BuildHMTData(ctx, char), "Bạn đang tu luyện rồi."
	case st["advDay"] == today:
		return char, s.BuildHMTData(ctx, char), "Hôm nay bạn đã tu luyện cao cấp rồi."
	}
	meritCost := char.Level * 2
	if meritCost < 2 {
		meritCost = 2
	}
	if char.ExpBattle < int64(meritCost) {
		return char, s.BuildHMTData(ctx, char), fmt.Sprintf("Cần %d Chiến tích để vào phòng cao cấp.", meritCost)
	}
	nowMs := s.nowFn().UnixMilli()
	s.mu.Lock()
	if seat, taken := s.hmtSeats[seatNum]; taken && seat.CID != charID {
		s.mu.Unlock()
		return char, s.BuildHMTData(ctx, char), "Vị trí này đã có người tu luyện."
	}
	s.hmtSeats[seatNum] = hmtAdvSeat{CID: charID, Name: char.Name, IconCode: s.portraitFor(char), StartMs: nowMs}
	s.mu.Unlock()
	if err := char.DeductCurrency(domainchar.CurrencyExpBattle, meritCost); err != nil {
		return char, s.BuildHMTData(ctx, char), fmt.Sprintf("Cần %d Chiến tích để vào phòng cao cấp.", meritCost)
	}
	_ = s.charRepo.Update(ctx, char)
	st["roomType"] = hmtRoomAdv
	st["advSeat"] = seatNum
	st["startMs"] = nowMs
	st["advDay"] = today
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS, st)
	return char, s.BuildHMTData(ctx, char), fmt.Sprintf("Đã vào vị trí tu luyện cao cấp số %d (tiêu %d Chiến tích).", seatNum, meritCost)
}

const hmtResetGoldCost = int64(999)

func (s *Service) ResetHMTProgress(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	if !HMTResetOpen() {
		return nil, false
	}
	char := s.loadHMTChar(ctx, charID)
	if char == nil {
		return nil, false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS)
	if readIntFromMap(st, "roomType", 0) > 0 || readBoolFromMap(st, "hasAward") {
		return char, false
	}
	weekKey := s.TrialsWeekKey()
	if prevWeek, _ := st["resetWeek"].(string); prevWeek == weekKey {
		return char, false
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, hmtResetGoldCost); err != nil {
		return char, false
	}
	if s.charRepo != nil {
		if err := s.charRepo.Update(ctx, char); err != nil {
			_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyGold, hmtResetGoldCost)
			return char, false
		}
	}
	st["resetWeek"] = weekKey
	st["resetCount"] = readIntFromMap(st, "resetCount", 0) + 1
	st["flagat"] = 0
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS, st)
	return char, true
}
