// Pet duels: an automatic team fight between configured pets, shared by the pet arena and the carving tower.
// Client conf slots 5..9 are the formation seats; the challenger is drawn at 15..19 and the defender at 5..9. The king arena
// fills the whole side, 0..9 against 10..19.
package petarena

import "mcgame-server/internal/domain/pet"

const (
	DuelMaxRounds     = 24
	FieldFirstSeat    = 0
	DuelFirstSeat     = 5
	DuelLastSeat      = 9
	DuelChallengerGap = 10
)

type DuelCommand struct {
	Action  int
	SkillID int
	Target  int
}

type DuelUnit struct {
	Pet      *pet.Pet
	OwnerID  int64
	Seat     int
	Commands []DuelCommand
}

type DuelReplay struct {
	Start  map[string]interface{} `json:"start"`
	Rounds []interface{}          `json:"rounds"`
}

type DuelResult struct {
	ChallengerWon bool
	Unfinished    bool
	Replay        DuelReplay
}

type DuelSimulator interface {
	SimulatePetDuel(challenger, defender []DuelUnit, duelID string) *DuelResult
}
