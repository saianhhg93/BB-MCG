// Dota (map 78) and DXD registration (300,000 silver) instance logic; HMT rooms live in hmt_rooms.go.
package instance

import (
	"context"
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
	DXDMapID          = 59
	DXDEnterX         = 600
	DXDEnterY         = 600
)

func buildDotaTowerState() map[string]interface{} {
	tower := func() map[string]interface{} {
		return map[string]interface{}{"now": 1000000, "max": 1000000}
	}
	return map[string]interface{}{
		"A10": tower(), "A11": tower(), "A20": tower(), "A21": tower(), "A30": tower(), "A31": tower(),
		"B10": tower(), "B11": tower(), "B20": tower(), "B21": tower(), "B30": tower(), "B31": tower(),
	}
}

func buildDotaEntities(prefix string, count int, npcID int, hp int64) map[string]interface{} {
	out := make(map[string]interface{}, count)
	for i := 1; i <= count; i++ {
		idx := i
		if prefix == "B" {
			idx = 100 + i
		}
		out[strconv.Itoa(idx)] = map[string]interface{}{
			"index":    idx,
			"npcId":    npcID,
			"isDead":   false,
			"inBattle": false,
			"hp":       float64(hp),
			"maxHp":    float64(hp),
		}
	}
	return out
}

func (s *Service) DotaBuildPanelData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureDota)
	score := readIntFromMap(st, "score", 0)
	return map[string]interface{}{
		"battle": map[string]interface{}{
			"scoreA": score,
			"scoreB": 0,
			"HPA":    float64(DotaCenterHP),
			"HPB":    float64(DotaCenterHP),
		},
		"rank":  map[string]interface{}{},
		"state": 1,
		"score": score,
		"tower": buildDotaTowerState(),
		"npc":   map[string]interface{}{"lvlA": 1, "lvlB": 1},
	}
}

func (s *Service) DotaGotoMap(ctx context.Context, charID int64) (bool, map[string]interface{}, map[string]interface{}) {
	if !DotaOpen() {
		return false, nil, nil
	}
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
			"npcsA":       buildDotaEntities("A", 3, 1859, 50000),
			"npcsB":       buildDotaEntities("B", 3, 1860, 50000),
			"towersA":     buildDotaEntities("A", 2, 1861, 1000000),
			"towersB":     buildDotaEntities("B", 2, 1862, 1000000),
			"centersA":    buildDotaEntities("A", 1, 1863, DotaCenterHP),
			"centersB":    buildDotaEntities("B", 1, 1864, DotaCenterHP),
		},
		"nt": float64(nowMs),
	}
	return true, dotaData, s.DotaBuildPanelData(ctx, charID)
}

func (s *Service) ClaimDotaAward(ctx context.Context, charID int64, kind string) (*domainchar.Character, bool) {
	if !DotaOpen() {
		return nil, false
	}
	if s.charRepo == nil || charID <= 0 {
		return nil, false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureDota)
	today := gametime.DayKey(s.nowFn())
	claimKey := "claimed_" + kind + "_" + today
	if readBoolFromMap(st, claimKey) {
		return nil, false
	}
	if kind == "rank" && readIntFromMap(st, "score", 0) <= 0 {
		return nil, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, false
	}
	st[claimKey] = true
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureDota, st)

	silver := int64(30000)
	exp := int64(25000)
	itemID := 4724
	if kind == "win" {
		silver = 50000
		exp = 40000
		itemID = 4753
	}
	_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, silver)
	char.GainExperience(exp)
	_ = s.charRepo.Update(ctx, char)
	if s.itemGranter != nil {
		_ = s.itemGranter.GrantItem(ctx, charID, itemID, 1)
	}
	return char, true
}

func (s *Service) DotaAttackNPC(ctx context.Context, charID int64, npcIndex int) (map[string]interface{}, map[string]interface{}, bool) {
	if !DotaOpen() {
		return nil, nil, false
	}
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
