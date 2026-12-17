// Application service for Magic King (Activity 84): snapshot, formation save (pos 10/15 swap), enroll, awards, worship, transport.
package magicking

import (
	"context"
	"fmt"
	"strconv"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainpk "mcgame-server/internal/domain/pk"

	"go.uber.org/zap"
)

const (
	MKCharPos         = 10
	MKFightPos        = 15
	MKArenaMapID      = 75
	MKWorshipSilver   = int64(200000)
	MKWorshipGold1    = int64(10)
	MKWorshipGold2    = int64(100)
	MKPetLevelGap     = 10
	MKPracticeFreeMsg = 38
)

var (
	MKFreeSlots        = map[int]bool{11: true, 12: true, 13: true, 14: true, 16: true, 17: true, 18: true, 19: true}
	MKWorshipAwardTIDs = [3]int{3980, 3981, 3982}
)

type Repository interface {
	UpsertMagicKingEntry(ctx context.Context, entry domainpk.MagicKingEntry, worshipDelta int) error
	ListMagicKingEntries(ctx context.Context, seasonKey, groupCode string) ([]domainpk.MagicKingEntry, error)
	GetMagicKingEntry(ctx context.Context, seasonKey string, charID int64) (*domainpk.MagicKingEntry, error)
}

type CharacterStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type PetStore interface {
	FindByCharacterID(ctx context.Context, charID int64) ([]*domainpet.Pet, error)
}

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type Service struct {
	repo     Repository
	charRepo CharacterStore
	petRepo  PetStore
	items    ItemGranter
	logger   *zap.Logger
	nowFn    func() time.Time
}

func NewService(repo Repository, charRepo CharacterStore, petRepo PetStore, items ItemGranter, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:     repo,
		charRepo: charRepo,
		petRepo:  petRepo,
		items:    items,
		logger:   logger,
		nowFn:    time.Now,
	}
}

func (s *Service) SeasonKey() string {
	y, w := s.nowFn().ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

func (s *Service) GetData(ctx context.Context, charID int64) map[string]interface{} {
	season := s.SeasonKey()
	var me domainpk.MagicKingEntry
	if s.repo != nil && charID > 0 {
		if found, err := s.repo.GetMagicKingEntry(ctx, season, charID); err == nil && found != nil {
			me = *found
		}
	}
	charLevel := me.CharLevel
	charName := me.CharName
	if s.charRepo != nil && charID > 0 {
		if c, err := s.charRepo.FindByID(ctx, charID); err == nil && c != nil {
			charLevel = c.Level
			charName = c.Name
		}
	}
	if me.GroupCode == "" {
		me.GroupCode = resolveGroupCode(charLevel)
	}
	entries := []domainpk.MagicKingEntry{}
	if s.repo != nil {
		if rows, err := s.repo.ListMagicKingEntries(ctx, season, me.GroupCode); err == nil {
			entries = rows
		}
	}

	playersMap := make(map[string]interface{}, len(entries))
	for _, e := range entries {
		playersMap[strconv.FormatInt(e.CharacterID, 10)] = map[string]interface{}{
			"name":     e.CharName,
			"level":    e.CharLevel,
			"iconCode": e.IconCode,
		}
	}
	awards := map[string]interface{}{
		"1": map[string]interface{}{"3982": 3},
		"2": map[string]interface{}{"3982": 2},
		"3": map[string]interface{}{"3981": 2},
		"4": map[string]interface{}{"3981": 1},
		"5": map[string]interface{}{"3980": 1},
	}
	now := s.nowFn()
	times := map[string]interface{}{
		"enrollEnd":  float64(now.Add(2 * time.Hour).UnixMilli()),
		"draw":       float64(now.Add(3 * time.Hour).UnixMilli()),
		"enter":      float64(now.Add(4 * time.Hour).UnixMilli()),
		"fight":      float64(now.Add(5 * time.Hour).UnixMilli()),
		"finalEnter": float64(now.Add(6 * time.Hour).UnixMilli()),
		"final":      float64(now.Add(7 * time.Hour).UnixMilli()),
	}
	seatsOut := buildWireSeats(me.Seats, me.FightPID, me.Swapped)
	return map[string]interface{}{
		"group":      me.GroupCode,
		"state":      1,
		"minPlayers": 8,
		"me": map[string]interface{}{
			"enrolled":      me.Enrolled,
			"name":          charName,
			"level":         charLevel,
			"group":         me.GroupCode,
			"award":         me.AwardTier,
			"enrolledGroup": me.GroupCode,
			"awardGroup":    me.GroupCode,
		},
		"formation": map[string]interface{}{
			"seats":    seatsOut,
			"fightPid": me.FightPID,
			"locked":   me.Locked,
		},
		"times": times,
		"groups": []map[string]interface{}{
			{
				"group":     me.GroupCode,
				"min":       50,
				"max":       150,
				"map":       MKArenaMapID,
				"state":     1,
				"cancelled": false,
				"num":       len(entries),
				"pk": map[string]interface{}{
					"list":    map[string]interface{}{},
					"players": playersMap,
					"num":     len(entries),
				},
				"awards": awards,
				"nextb":  1,
			},
		},
	}
}

func (s *Service) SaveFormation(ctx context.Context, charID int64, freeSeats []domainpk.MagicKingSeat, swapped bool) map[string]interface{} {
	if s.charRepo == nil || s.petRepo == nil || charID <= 0 {
		return map[string]interface{}{"flag": false, "data": 5}
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return map[string]interface{}{"flag": false, "data": 5}
	}
	season := s.SeasonKey()
	if s.repo != nil {
		if existing, err := s.repo.GetMagicKingEntry(ctx, season, charID); err == nil && existing != nil && existing.Locked {
			return map[string]interface{}{"flag": false, "data": -1}
		}
	}
	pets, err := s.petRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return map[string]interface{}{"flag": false, "data": 5}
	}
	byID := make(map[int64]*domainpet.Pet, len(pets))
	var fightPID int64
	for _, p := range pets {
		if p == nil {
			continue
		}
		byID[p.ID] = p
		if p.IsFollowing {
			fightPID = p.ID
		}
	}
	if fightPID <= 0 {
		return map[string]interface{}{"flag": false, "data": 2}
	}
	if len(freeSeats) != 4 {
		return map[string]interface{}{"flag": false, "data": 3}
	}
	usedPos := map[int]bool{}
	usedPet := map[int64]bool{fightPID: true}
	for _, seat := range freeSeats {
		if !MKFreeSlots[seat.Pos] || usedPos[seat.Pos] {
			return map[string]interface{}{"flag": false, "data": 3}
		}
		p, ok := byID[seat.PID]
		if !ok || usedPet[seat.PID] {
			return map[string]interface{}{"flag": false, "data": 5}
		}
		if p.Level-MKPetLevelGap > char.Level {
			return map[string]interface{}{"flag": false, "data": 7}
		}
		usedPos[seat.Pos] = true
		usedPet[seat.PID] = true
	}

	entry := domainpk.MagicKingEntry{
		SeasonKey:   season,
		CharacterID: charID,
		GroupCode:   resolveGroupCode(char.Level),
		CharName:    char.Name,
		CharLevel:   char.Level,
		Enrolled:    false,
		FightPID:    fightPID,
		Seats:       freeSeats,
		Swapped:     swapped,
	}
	if s.repo != nil {
		_ = s.repo.UpsertMagicKingEntry(ctx, entry, 0)
	}
	return map[string]interface{}{
		"flag": true,
		"data": map[string]interface{}{
			"seats":    buildWireSeats(freeSeats, fightPID, swapped),
			"fightPid": fightPID,
			"locked":   false,
		},
	}
}

func (s *Service) Enroll(ctx context.Context, charID int64) map[string]interface{} {
	if s.charRepo == nil || charID <= 0 {
		return map[string]interface{}{"flag": false, "data": -1}
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return map[string]interface{}{"flag": false, "data": -1}
	}
	season := s.SeasonKey()
	var existing *domainpk.MagicKingEntry
	if s.repo != nil {
		existing, _ = s.repo.GetMagicKingEntry(ctx, season, charID)
	}
	if existing == nil || len(existing.Seats) < 4 || existing.FightPID <= 0 {
		return map[string]interface{}{"flag": false, "data": 11}
	}
	existing.Enrolled = true
	existing.GroupCode = resolveGroupCode(char.Level)
	existing.CharName = char.Name
	existing.CharLevel = char.Level
	if s.repo != nil {
		_ = s.repo.UpsertMagicKingEntry(ctx, *existing, 0)
	}
	return map[string]interface{}{"flag": true}
}

func (s *Service) ClaimAward(ctx context.Context, charID int64, awardType int) bool {
	if awardType < 1 || awardType > 5 || s.repo == nil || charID <= 0 {
		return false
	}
	season := s.SeasonKey()
	entry, err := s.repo.GetMagicKingEntry(ctx, season, charID)
	if err != nil || entry == nil || entry.AwardTier != awardType || entry.AwardClaimed {
		return false
	}
	entry.AwardClaimed = true
	if err := s.repo.UpsertMagicKingEntry(ctx, *entry, 0); err != nil {
		return false
	}
	if s.items != nil {
		_ = s.items.GrantItem(ctx, charID, MKWorshipAwardTIDs[2], 1)
	}
	return true
}

func (s *Service) Mobai(ctx context.Context, charID int64, index int) (int, *domainchar.Character) {
	if index < 0 || index > 2 || s.charRepo == nil || charID <= 0 {
		return 39, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return 39, nil
	}
	if index == 0 {
		if !deductSilverAuto(char, MKWorshipSilver) {
			return 40, char
		}
	} else {
		cost := MKWorshipGold1
		if index == 2 {
			cost = MKWorshipGold2
		}
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
			return 41, char
		}
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return 39, char
	}
	if s.items != nil {
		_ = s.items.GrantItem(ctx, charID, MKWorshipAwardTIDs[index], 1)
	}
	if s.repo != nil {
		season := s.SeasonKey()
		cur, _ := s.repo.GetMagicKingEntry(ctx, season, charID)
		if cur == nil {
			cur = &domainpk.MagicKingEntry{
				SeasonKey:   season,
				CharacterID: charID,
				GroupCode:   resolveGroupCode(char.Level),
				CharName:    char.Name,
				CharLevel:   char.Level,
			}
		}
		_ = s.repo.UpsertMagicKingEntry(ctx, *cur, 1)
	}
	return MKPracticeFreeMsg, char
}

func (s *Service) Transport(ctx context.Context, charID int64) bool {
	if s.repo == nil || s.charRepo == nil || charID <= 0 {
		return false
	}
	entry, err := s.repo.GetMagicKingEntry(ctx, s.SeasonKey(), charID)
	if err != nil || entry == nil || !entry.Enrolled {
		return false
	}
	_ = s.charRepo.UpdatePosition(ctx, charID, domainchar.Position{MapID: MKArenaMapID, X: 900, Y: 700})
	return true
}

func buildWireSeats(freeSeats []domainpk.MagicKingSeat, fightPID int64, swapped bool) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(freeSeats)+1)
	for _, s := range freeSeats {
		out = append(out, map[string]interface{}{"pos": s.Pos, "pid": s.PID})
	}
	if fightPID > 0 {
		fightPos := MKFightPos
		if swapped {
			fightPos = MKCharPos
		}
		out = append(out, map[string]interface{}{"pos": fightPos, "pid": fightPID})
	}
	return out
}

func resolveGroupCode(level int) string {
	switch {
	case level >= 120:
		return "A"
	case level >= 90:
		return "B"
	default:
		return "C"
	}
}

func deductSilverAuto(c *domainchar.Character, cost int64) bool {
	if c == nil || c.MoneyBind+c.Money < cost {
		return false
	}
	bindUse := cost
	if bindUse > c.MoneyBind {
		bindUse = c.MoneyBind
	}
	if bindUse > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
			return false
		}
	}
	rem := cost - bindUse
	if rem > 0 {
		if _, err := c.DeductBasicCurrency(domainchar.BasicCurrencyMoney, rem); err != nil {
			return false
		}
	}
	return true
}
