// Application service for 3v3 PVP Room lobby, matchmaking queue, F02 currency awards, and seasonal rankings.
package pk

import (
	"context"
	"strconv"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	PVPArenaMapID         = 73
	PVPReturnMapID        = 9
	PVPReturnX            = 1200
	PVPReturnY            = 900
	PVPMinLevel           = 50
	PVPMaxLevel           = 150
	ThreePVPWinPoints     = 15
	ThreePVPLossPoints    = 5
	ThreePVPAwardTokens   = 10
	ThreePVPLossTokens    = 3
	CrossBattleMedalGrant = 5
)

type RoomRankingRepo interface {
	UpsertPVPRanking(ctx context.Context, entry domainpk.PVPRankingEntry) (int, error)
	ListPVPRankingsSafe(ctx context.Context, seasonKey, mode, nameFilter string, limit int) ([]domainpk.PVPRankingEntry, error)
}

type RoomCharStore interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
	UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error
}

type PVPRoomSeat struct {
	CID   int64
	Name  string
	Level int
	Ready bool
}

type PVPRoom struct {
	ID       int
	LeaderID int64
	Pass     string
	MinLevel int
	MaxLevel int
	Queued   bool
	InMatch  bool
	Seats    [3]PVPRoomSeat
}

type TeamPVPSettlement struct {
	CharID   int64
	NewScore int
	OldScore int
	Tokens   int
	IsWinner bool
}

type RoomService struct {
	repo               RoomRankingRepo
	charRepo           RoomCharStore
	logger             *zap.Logger
	mu                 sync.RWMutex
	nextID             int
	rooms              map[int]*PVPRoom
	charRoom           map[int64]int
	teamScores         map[int64]int
	activeTeamBattles  map[string]bool
	settlementNotifier func([]TeamPVPSettlement)
	nowFn              func() time.Time
}

func NewRoomService(repo RoomRankingRepo, charRepo RoomCharStore, logger *zap.Logger) *RoomService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &RoomService{
		repo:              repo,
		charRepo:          charRepo,
		logger:            logger,
		nextID:            1,
		rooms:             make(map[int]*PVPRoom),
		charRoom:          make(map[int64]int),
		teamScores:        make(map[int64]int),
		activeTeamBattles: make(map[string]bool),
		nowFn:             gametime.Now,
	}
}

func (s *RoomService) SeasonKey() string {
	return gametime.ISOWeekKey(s.nowFn())
}

func (s *RoomService) ListRoomsDTO() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]interface{}, len(s.rooms))
	for id, r := range s.rooms {
		out[strconv.Itoa(id)] = r.ToDTO()
	}
	return out
}

func (r *PVPRoom) ToDTO() map[string]interface{} {
	seats := make(map[string]interface{}, 3)
	for i := 0; i < 3; i++ {
		key := strconv.Itoa(i + 1)
		st := r.Seats[i]
		if st.CID <= 0 {
			seats[key] = map[string]interface{}{"cid": 0}
			continue
		}
		seats[key] = map[string]interface{}{
			"cid":   st.CID,
			"name":  st.Name,
			"level": st.Level,
			"state": st.Ready,
		}
	}
	return map[string]interface{}{
		"id":         r.ID,
		"leaderId":   r.LeaderID,
		"pass":       r.Pass,
		"limit":      map[string]interface{}{"lev": map[string]interface{}{"min": r.MinLevel, "max": r.MaxLevel}},
		"memberList": seats,
	}
}

func (r *PVPRoom) MemberIDs() []int64 {
	var ids []int64
	for i := 0; i < 3; i++ {
		if r.Seats[i].CID > 0 {
			ids = append(ids, r.Seats[i].CID)
		}
	}
	return ids
}

func (s *RoomService) CreateRoom(ctx context.Context, charID int64) (map[string]interface{}, bool) {
	if s.charRepo == nil || charID <= 0 {
		return nil, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil || char.Level < PVPMinLevel {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if curID, ok := s.charRoom[charID]; ok {
		if existing, exists := s.rooms[curID]; exists {
			return existing.ToDTO(), true
		}
	}
	id := s.nextID
	s.nextID++
	rm := &PVPRoom{
		ID:       id,
		LeaderID: charID,
		MinLevel: PVPMinLevel,
		MaxLevel: PVPMaxLevel,
	}
	rm.Seats[0] = PVPRoomSeat{CID: charID, Name: char.Name, Level: char.Level, Ready: true}
	s.rooms[id] = rm
	s.charRoom[charID] = id
	return rm.ToDTO(), true
}

func (s *RoomService) JoinRoom(ctx context.Context, charID int64, roomID int, pass string) (map[string]interface{}, []int64, bool) {
	if s.charRepo == nil || charID <= 0 {
		return nil, nil, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if curID, ok := s.charRoom[charID]; ok && curID != roomID {
		s.removeMemberLocked(curID, charID)
	}
	rm, exists := s.rooms[roomID]
	if !exists || rm.Queued {
		return nil, nil, false
	}
	if rm.Pass != "" && rm.Pass != pass {
		return nil, nil, false
	}
	for i := 0; i < 3; i++ {
		if rm.Seats[i].CID == charID {
			return rm.ToDTO(), rm.MemberIDs(), true
		}
	}
	placed := false
	for i := 1; i < 3; i++ {
		if rm.Seats[i].CID == 0 {
			rm.Seats[i] = PVPRoomSeat{CID: charID, Name: char.Name, Level: char.Level, Ready: false}
			s.charRoom[charID] = roomID
			placed = true
			break
		}
	}
	if !placed {
		return nil, nil, false
	}
	return rm.ToDTO(), rm.MemberIDs(), true
}

func (s *RoomService) LeaveGroup(charID int64) (int, map[string]interface{}, []int64, map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID, ok := s.charRoom[charID]
	if !ok {
		out := make(map[string]interface{}, len(s.rooms))
		for id, r := range s.rooms {
			out[strconv.Itoa(id)] = r.ToDTO()
		}
		return 0, nil, nil, out
	}
	updatedDTO, peers := s.removeMemberLocked(roomID, charID)
	out := make(map[string]interface{}, len(s.rooms))
	for id, r := range s.rooms {
		out[strconv.Itoa(id)] = r.ToDTO()
	}
	return roomID, updatedDTO, peers, out
}

func (s *RoomService) KickMember(leaderID, targetID int64) (int, map[string]interface{}, []int64, map[string]interface{}, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID, ok := s.charRoom[leaderID]
	if !ok || leaderID == targetID || targetID <= 0 {
		return 0, nil, nil, nil, false
	}
	rm, exists := s.rooms[roomID]
	if !exists || rm.LeaderID != leaderID {
		return 0, nil, nil, nil, false
	}
	updatedDTO, peers := s.removeMemberLocked(roomID, targetID)
	all := make(map[string]interface{}, len(s.rooms))
	for id, r := range s.rooms {
		all[strconv.Itoa(id)] = r.ToDTO()
	}
	return roomID, updatedDTO, peers, all, true
}

func (s *RoomService) ToggleReadyOrStart(ctx context.Context, charID int64) (isLeader bool, seatIdx int, readyState bool, queueState int, peers []int64, ok bool) {
	s.mu.Lock()
	roomID, has := s.charRoom[charID]
	if !has {
		s.mu.Unlock()
		return false, 0, false, 0, nil, false
	}
	rm := s.rooms[roomID]
	if rm == nil {
		s.mu.Unlock()
		return false, 0, false, 0, nil, false
	}
	peers = rm.MemberIDs()
	if rm.LeaderID == charID {
		for i := 1; i < 3; i++ {
			if rm.Seats[i].CID > 0 && !rm.Seats[i].Ready {
				s.mu.Unlock()
				return true, 1, false, 1, peers, false
			}
		}
		rm.Queued = !rm.Queued
		qState := 1
		if rm.Queued {
			qState = 2
		}
		s.mu.Unlock()
		return true, 1, true, qState, peers, true
	}
	if rm.Queued {
		s.mu.Unlock()
		return false, 0, false, 2, peers, false
	}
	for i := 1; i < 3; i++ {
		if rm.Seats[i].CID == charID {
			rm.Seats[i].Ready = !rm.Seats[i].Ready
			s.mu.Unlock()
			return false, i + 1, rm.Seats[i].Ready, 1, peers, true
		}
	}
	s.mu.Unlock()
	return false, 0, false, 0, nil, false
}

func (s *RoomService) UpdateLimit(leaderID int64, minLv, maxLv int) (int, []int64, bool) {
	if minLv < 1 || maxLv < minLv {
		return 0, nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID, ok := s.charRoom[leaderID]
	if !ok {
		return 0, nil, false
	}
	rm := s.rooms[roomID]
	if rm == nil || rm.LeaderID != leaderID {
		return 0, nil, false
	}
	rm.MinLevel = minLv
	rm.MaxLevel = maxLv
	return roomID, rm.MemberIDs(), true
}

func (s *RoomService) UpdatePass(leaderID int64, pass string) (int, []int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	roomID, ok := s.charRoom[leaderID]
	if !ok {
		return 0, nil, false
	}
	rm := s.rooms[roomID]
	if rm == nil || rm.LeaderID != leaderID {
		return 0, nil, false
	}
	rm.Pass = pass
	return roomID, rm.MemberIDs(), true
}

func (s *RoomService) removeMemberLocked(roomID int, charID int64) (map[string]interface{}, []int64) {
	delete(s.charRoom, charID)
	rm, exists := s.rooms[roomID]
	if !exists {
		return nil, nil
	}
	for i := 0; i < 3; i++ {
		if rm.Seats[i].CID == charID {
			rm.Seats[i] = PVPRoomSeat{}
		}
	}
	if rm.LeaderID == charID {
		promoted := int64(0)
		for i := 1; i < 3; i++ {
			if rm.Seats[i].CID > 0 {
				promoted = rm.Seats[i].CID
				rm.Seats[0] = rm.Seats[i]
				rm.Seats[0].Ready = true
				rm.Seats[i] = PVPRoomSeat{}
				rm.LeaderID = promoted
				break
			}
		}
		if promoted == 0 {
			delete(s.rooms, roomID)
			return nil, nil
		}
	}
	return rm.ToDTO(), rm.MemberIDs()
}
