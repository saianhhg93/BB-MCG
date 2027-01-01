// Duel formations: parses the client's pet conf ({seat:{pid,pos,cmdList}}), checks its rules and loads the fighters.
// Rules from the panels: bound pets only, at most 5 levels above the owner, one pet per creature kind; the event
// arena also requires its lead pet (level 50+, 40% of the highest level in the team, base growth 1.9+) and the regular
// arena at least one purple (1.9+) pet. Formations use the five pet seats; the king arena uses all ten of a side.
// Fighters carry their full sheet plus the carving bonuses, which only count in duels.
package pet

import (
	"context"
	"errors"
	"sort"
	"strconv"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/petarena"
)

const (
	duelMaxCommands      = 24
	duelLevelMargin      = 5
	duelLeadMinLevel     = 50
	duelLeadLevelPercent = 40
	duelLeadMinGrowth    = 1.9
)

var (
	ErrDuelEmpty        = errors.New("Hãy đặt vào pet cần xuất trận!")
	ErrDuelSeat         = errors.New("Vị trí xuất trận chưa mở ở cấp hiện tại!")
	ErrDuelTooMany      = errors.New("Đội hình có quá nhiều pet!")
	ErrDuelPetMissing   = errors.New("Không tìm thấy pet trong đội hình!")
	ErrDuelPetUnbound   = errors.New("Pet xuất trận phải là pet khóa!")
	ErrDuelPetLevel     = errors.New("Cấp pet không được vượt quá cấp nhân vật 5 cấp!")
	ErrDuelPetDuplicate = errors.New("Pet cùng loại chỉ được xuất trận 1 con!")
	ErrDuelLeadPet      = errors.New("Cần pet chính từ cấp 50, phẩm chất 1.9 trở lên và không thấp hơn 40% cấp pet cao nhất!")
	ErrDuelPurplePet    = errors.New("Đội hình cần ít nhất 1 pet phẩm chất tím (1.9) trở lên!")
)

type DuelRules struct {
	OwnerLevel   int
	Seats        int
	LeadPetTIDs  []int
	FullField    bool
	MinTopGrowth float64
}

type duelSeat struct {
	seat     int
	petID    int64
	commands []petarena.DuelCommand
}

func (s *Service) CheckDuelFormation(ctx context.Context, charID int64, conf map[string]interface{}, rules DuelRules) error {
	first, last := petarena.DuelFirstSeat, petarena.DuelFirstSeat+rules.Seats-1
	if rules.FullField {
		first, last = petarena.FieldFirstSeat, petarena.DuelLastSeat
	}
	seats := parseDuelConf(conf, first)
	if len(seats) == 0 {
		return ErrDuelEmpty
	}
	if rules.FullField && len(seats) > rules.Seats {
		return ErrDuelTooMany
	}
	pets, err := s.duelPets(ctx, charID)
	if err != nil {
		return err
	}
	kinds := make(map[int]bool, len(seats))
	topLevel, topGrowth := 0, 0.0
	leads := make([]*domainpet.Pet, 0, 1)
	for _, seat := range seats {
		if seat.seat > last {
			return ErrDuelSeat
		}
		p := pets[seat.petID]
		switch {
		case p == nil:
			return ErrDuelPetMissing
		case !p.IsBound():
			return ErrDuelPetUnbound
		case rules.OwnerLevel > 0 && p.Level > rules.OwnerLevel+duelLevelMargin:
			return ErrDuelPetLevel
		case kinds[p.TemplateID]:
			return ErrDuelPetDuplicate
		}
		kinds[p.TemplateID] = true
		topLevel, topGrowth = max(topLevel, p.Level), max(topGrowth, p.GrowRate)
		for _, tid := range rules.LeadPetTIDs {
			if p.TemplateID == tid {
				leads = append(leads, p)
			}
		}
	}
	if topGrowth < rules.MinTopGrowth {
		return ErrDuelPurplePet
	}
	if len(rules.LeadPetTIDs) == 0 {
		return nil
	}
	for _, lead := range leads {
		if lead.Level >= duelLeadMinLevel && lead.Level*100 >= topLevel*duelLeadLevelPercent && lead.GrowRate >= duelLeadMinGrowth {
			return nil
		}
	}
	return ErrDuelLeadPet
}

func (s *Service) DuelTeam(ctx context.Context, charID int64, conf map[string]interface{}) ([]petarena.DuelUnit, error) {
	return s.duelTeam(ctx, charID, parseDuelConf(conf, petarena.DuelFirstSeat))
}

func (s *Service) FieldTeam(ctx context.Context, charID int64, conf map[string]interface{}) ([]petarena.DuelUnit, error) {
	return s.duelTeam(ctx, charID, parseDuelConf(conf, petarena.FieldFirstSeat))
}

func (s *Service) FieldRoster(ctx context.Context, charID int64, ownerLevel int) ([]*domainpet.Pet, error) {
	pets, err := s.duelPets(ctx, charID)
	if err != nil {
		return nil, err
	}
	roster := make([]*domainpet.Pet, 0, len(pets))
	for _, p := range pets {
		if p.IsBound() && p.Level <= ownerLevel+duelLevelMargin {
			roster = append(roster, p)
		}
	}
	sort.Slice(roster, func(i, j int) bool {
		if roster[i].Level != roster[j].Level {
			return roster[i].Level > roster[j].Level
		}
		return roster[i].ID < roster[j].ID
	})
	return roster, nil
}

func (s *Service) duelTeam(ctx context.Context, charID int64, seats []duelSeat) ([]petarena.DuelUnit, error) {
	pets, err := s.duelPets(ctx, charID)
	if err != nil {
		return nil, err
	}
	carve := s.carveBonuses(ctx, charID)
	team := make([]petarena.DuelUnit, 0, len(seats))
	for _, seat := range seats {
		p := pets[seat.petID]
		if p == nil {
			continue
		}
		fighter := p.Clone()
		fighter.SetClientState(int(domainpet.PetStateBattle))
		s.enrichPet(ctx, fighter)
		if !carve.IsZero() {
			fighter.SetEquipmentBonuses(mergePetEquipmentBonuses(pEquipmentBonuses(fighter), carve))
			fighter.RecalculateStats()
		}
		team = append(team, petarena.DuelUnit{Pet: fighter, OwnerID: charID, Seat: seat.seat, Commands: seat.commands})
	}
	return team, nil
}

func (s *Service) duelPets(ctx context.Context, charID int64) (map[int64]*domainpet.Pet, error) {
	owned, err := s.petRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*domainpet.Pet, len(owned))
	for _, p := range owned {
		if p != nil {
			byID[p.ID] = p
		}
	}
	return byID, nil
}

func parseDuelConf(conf map[string]interface{}, first int) []duelSeat {
	seats := make([]duelSeat, 0, petarena.DuelLastSeat-first+1)
	used := make(map[int64]bool)
	for seat := first; seat <= petarena.DuelLastSeat; seat++ {
		entry, ok := conf[strconv.Itoa(seat)].(map[string]interface{})
		if !ok {
			continue
		}
		petID := duelConfInt(entry["pid"])
		if petID <= 0 || used[petID] {
			continue
		}
		used[petID] = true
		seats = append(seats, duelSeat{seat: seat, petID: petID, commands: parseDuelCommands(entry["cmdList"])})
	}
	return seats
}

func parseDuelCommands(raw interface{}) []petarena.DuelCommand {
	var rows []interface{}
	switch list := raw.(type) {
	case []interface{}:
		rows = list
	case map[string]interface{}:
		for i := 0; i < duelMaxCommands; i++ {
			rows = append(rows, list[strconv.Itoa(i)])
		}
	}
	commands := make([]petarena.DuelCommand, 0, len(rows))
	for _, row := range rows {
		cmd, ok := row.(map[string]interface{})
		if !ok || len(commands) >= duelMaxCommands {
			continue
		}
		commands = append(commands, petarena.DuelCommand{
			Action:  int(duelConfInt(cmd["action"])),
			SkillID: int(duelConfInt(cmd["id"])),
			Target:  int(duelConfInt(cmd["t"])),
		})
	}
	return commands
}

func duelConfInt(value interface{}) int64 {
	switch v := value.(type) {
	case float64:
		return int64(v)
	case int:
		return int64(v)
	case int64:
		return v
	case string:
		n, _ := strconv.ParseInt(v, 10, 64)
		return n
	}
	return 0
}
