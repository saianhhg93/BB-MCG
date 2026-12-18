// Dota (map 78), HMT/Adv training rooms, and DXD registration (300,000 silver) instance logic.
package instance

import (
	"context"
	"fmt"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	DotaMapID         = 78
	DotaMinLevel      = 80
	DotaCenterHP      = int64(5000000000)
	DXDRegisterSilver = 300000
)

func (s *Service) DotaGotoMap(ctx context.Context, charID int64) (bool, map[string]interface{}, map[string]interface{}) {
	if s.charRepo == nil || charID <= 0 {
		return false, nil, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil || char.Level < DotaMinLevel {
		return false, nil, nil
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureDota)
	score := readIntFromMap(st, "score", 0)
	s.MoveCharacterMap(ctx, charID, DotaMapID, 1200, 900)

	nowMs := s.nowFn().UnixMilli()
	dotaData := map[string]interface{}{
		"tData": map[string]interface{}{
			"state":       1,
			"HPA":         float64(DotaCenterHP),
			"HPB":         float64(DotaCenterHP),
			"totalScoreA": score,
			"totalScoreB": 0,
			"npcsA":       map[string]interface{}{},
			"npcsB":       map[string]interface{}{},
			"towersA":     map[string]interface{}{},
			"towersB":     map[string]interface{}{},
			"centersA":    map[string]interface{}{},
			"centersB":    map[string]interface{}{},
		},
		"nt": float64(nowMs),
	}
	panelData := map[string]interface{}{
		"battle": map[string]interface{}{
			"scoreA": score,
			"scoreB": 0,
			"HPA":    float64(DotaCenterHP),
			"HPB":    float64(DotaCenterHP),
		},
		"rank":  nil,
		"state": 1,
		"score": score,
		"npc":   map[string]interface{}{"lvlA": 0, "lvlB": 0},
	}
	return true, dotaData, panelData
}

func (s *Service) DotaAttackNPC(ctx context.Context, charID int64, npcIndex int) (map[string]interface{}, map[string]interface{}, bool) {
	if npcIndex <= 0 || charID <= 0 {
		return nil, nil, false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureDota)
	score := readIntFromMap(st, "score", 0) + 10
	st["score"] = score
	st["lastIndex"] = npcIndex
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureDota, st)

	npcEnd := map[string]interface{}{
		"npcData": map[string]interface{}{
			"index":    npcIndex,
			"isDead":   true,
			"inBattle": false,
			"hp":       0,
		},
	}
	syncData := map[string]interface{}{
		"score":       score,
		"totalScoreA": score,
		"totalScoreB": 0,
	}
	return npcEnd, syncData, true
}

func (s *Service) BuildHMTData(ctx context.Context, char *domainchar.Character) map[string]interface{} {
	charID := int64(0)
	levTier := 0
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
			"cid":      seat.CID,
			"name":     seat.Name,
			"iconCode": seat.IconCode,
			"st":       float64(seat.StartMs),
			"ab":       ab,
		}
	}
	s.mu.RUnlock()

	payload := map[string]interface{}{
		"now": float64(nowMs),
		"lev": levTier,
		"pubdata": map[string]interface{}{
			"plist":    []interface{}{},
			"plistadv": advWire,
			"flagat":   readIntFromMap(st, "flagat", 0),
		},
	}
	if readBoolFromMap(st, "hasAward") {
		payload["awd"] = map[string]interface{}{
			"exp":    readIntFromMap(st, "pendingExp", 10000),
			"silver": readIntFromMap(st, "pendingSilver", 5000),
		}
	}
	if roomType := readIntFromMap(st, "roomType", 0); roomType == 2 {
		payload["advdata"] = map[string]interface{}{"cid": charID}
	} else if roomType == 1 && char != nil {
		payload["nmldata"] = map[string]interface{}{
			"name":     char.Name,
			"iconCode": 0,
			"st":       float64(readIntFromMap(st, "startSec", int(nowMs/1000))) * 1000.0,
		}
	}
	return payload
}

func (s *Service) EndHMTRoom(ctx context.Context, char *domainchar.Character, roomType int) map[string]interface{} {
	if char == nil {
		return s.BuildHMTData(ctx, nil)
	}
	st := s.loadFeatureMap(ctx, char.ID, domainfeature.FeatureHMTXLS)
	if roomType == 2 {
		seatNum := readIntFromMap(st, "advSeat", 0)
		s.mu.Lock()
		if seatNum > 0 && s.hmtSeats[seatNum].CID == char.ID {
			delete(s.hmtSeats, seatNum)
		}
		s.mu.Unlock()
	}
	st["roomType"] = 0
	st["advSeat"] = 0
	st["hasAward"] = true
	st["pendingExp"] = 10000 + char.Level*200
	st["pendingSilver"] = 5000 + char.Level*100
	s.saveFeatureMap(ctx, char.ID, domainfeature.FeatureHMTXLS, st)
	return s.BuildHMTData(ctx, char)
}

func (s *Service) ClaimHMTAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}, bool) {
	if s.charRepo == nil || charID <= 0 {
		return nil, s.BuildHMTData(ctx, nil), false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.BuildHMTData(ctx, nil), false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS)
	if !readBoolFromMap(st, "hasAward") {
		return char, s.BuildHMTData(ctx, char), false
	}
	expGain := int64(readIntFromMap(st, "pendingExp", 10000))
	silverGain := readIntFromMap(st, "pendingSilver", 5000)
	char.GainExperience(expGain)
	_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, int64(silverGain))
	_ = s.charRepo.Update(ctx, char)

	delete(st, "hasAward")
	delete(st, "pendingExp")
	delete(st, "pendingSilver")
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS, st)
	return char, s.BuildHMTData(ctx, char), true
}

func (s *Service) EnterHMTAdvRoom(ctx context.Context, charID int64, seatNum int) (*domainchar.Character, map[string]interface{}, string) {
	if seatNum < 1 || seatNum > 5 || s.charRepo == nil || charID <= 0 {
		return nil, s.BuildHMTData(ctx, nil), "Vị trí phòng tu luyện không hợp lệ."
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.BuildHMTData(ctx, nil), "Không tìm thấy nhân vật."
	}
	meritCost := char.Level * 2
	if meritCost < 1 {
		meritCost = 2
	}
	if char.Chivalry < int64(meritCost) {
		return char, s.BuildHMTData(ctx, char), fmt.Sprintf("Cần %d Chiến tích để vào phòng cao cấp.", meritCost)
	}
	char.Chivalry -= int64(meritCost)
	_ = s.charRepo.Update(ctx, char)

	nowMs := s.nowFn().UnixMilli()
	s.mu.Lock()
	s.hmtSeats[seatNum] = hmtAdvSeat{CID: charID, Name: char.Name, StartMs: nowMs}
	s.mu.Unlock()

	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS)
	st["roomType"] = 2
	st["advSeat"] = seatNum
	st["hasAward"] = true
	st["pendingExp"] = 12000 + char.Level*250
	st["pendingSilver"] = 6000 + char.Level*100
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS, st)
	return char, s.BuildHMTData(ctx, char), fmt.Sprintf("Đã vào vị trí tu luyện cao cấp số %d (tiêu %d Chiến tích).", seatNum, meritCost)
}

func (s *Service) ResetHMTProgress(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	if s.charRepo == nil || charID <= 0 {
		return nil, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS)
	st["resetCount"] = readIntFromMap(st, "resetCount", 0) + 1
	st["flagat"] = 0
	delete(st, "hasAward")
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureHMTXLS, st)
	return char, true
}

func (s *Service) RegisterDXD(ctx context.Context, charID int64, accept bool) (*domainchar.Character, bool, string) {
	if !accept {
		return nil, true, ""
	}
	if s.charRepo == nil || charID <= 0 {
		return nil, false, "Không tìm thấy nhân vật."
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, false, "Không tìm thấy nhân vật."
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureDXD)
	today := gametime.DayKey(s.nowFn())
	if day, _ := st["registeredDay"].(string); day == today {
		return char, false, "Bạn đã đăng ký Đông Huyền Đạo hôm nay rồi."
	}
	if !deductSilverAuto(char, DXDRegisterSilver) {
		return char, false, "Cần 300.000 Bạc để đăng ký Đông Huyền Đạo."
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return char, false, "Không thể lưu dữ liệu đăng ký."
	}
	st["registeredDay"] = today
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureDXD, st)
	return char, true, "Đăng ký Đông Huyền Đạo thành công."
}
