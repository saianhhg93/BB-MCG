// Dota (map 78) and DXD registration (300,000 silver) instance logic; HMT rooms live in hmt_rooms.go.
package instance

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	DotaMapID         = 78
	DotaMinLevel      = 80
	DotaCenterHP      = int64(5000000000)
	DXDRegisterSilver = 300000
	DXDMapID          = 59
	DXDEnterX         = 600
	DXDEnterY         = 600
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

func (s *Service) EnterDXD(ctx context.Context, charID int64) (bool, string) {
	if charID <= 0 {
		return false, "Không tìm thấy nhân vật."
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureDXD)
	today := gametime.DayKey(s.nowFn())
	if day, _ := st["registeredDay"].(string); day != today {
		return false, "Bạn chưa đăng ký Võ Đài Đông Huyền hôm nay."
	}
	s.MoveCharacterMap(ctx, charID, DXDMapID, DXDEnterX, DXDEnterY)
	return true, ""
}
