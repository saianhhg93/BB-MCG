// Park runs: opening one at the right stage, easing a stage, the boxes, battle results, chests and moving on.
//
// Every change goes through the saved progress of the run. Nothing is lost by losing a fight: the same stage is simply played again.
package skypark

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

var (
	ErrGone   = errors.New("park step is not possible now")
	ErrNoPark = errors.New("park run has no state")
)

type GameData interface {
	dungeonrun.CreatureSource
	ListAnswers() []*models.AnswerTemplate
	GetAnswer(id int) *models.AnswerTemplate
	GetNPC(id int) *models.NpcTemplate
}

type CharacterSource interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
}

type Service struct {
	runs   *dungeonrun.Service
	weeks  WeekStore
	chars  CharacterSource
	data   GameData
	logger *zap.Logger
	roll   func(n int) int
}

type Result struct {
	Run         *dungeonrun.Run
	Park        *Park
	Say         string
	JustCleared bool
	Found       bool
	Tries       int
	Fight       *Fight
	Right       bool
}

func NewService(runs *dungeonrun.Service, weeks WeekStore, chars CharacterSource, data GameData, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	s := &Service{runs: runs, weeks: weeks, chars: chars, data: data, logger: logger, roll: rand.Intn}
	runs.SetSpawnSource(DungeonKey, func(run *dungeonrun.Run, p *dungeonrun.Progress, mapID int) []dungeonrun.Spawn {
		return ParkOf(p).spawns(run.ID, mapID)
	})
	runs.SetHomeSource(DungeonKey, func(run *dungeonrun.Run) int {
		if k := ParkOf(&run.Progress); k != nil {
			return k.MapID()
		}
		return TownMapID
	})
	return s
}

func (s *Service) SetRoll(fn func(n int) int) {
	s.roll = fn
}

func (s *Service) NPCName(npcID int) string {
	if npc := s.data.GetNPC(npcID); npc != nil {
		return npc.Name
	}
	return "Công Viên Trên Không"
}

func (s *Service) RunOf(charID int64) (*dungeonrun.Run, *Park, bool) {
	run, ok := s.runs.ActiveRunForChar(charID)
	if !ok || run.Dungeon != DungeonKey {
		return nil, nil, false
	}
	k := ParkOf(&run.Progress)
	return run, k, k != nil
}

func (s *Service) Start(ctx context.Context, leaderID int64, channelID int, ids []int64, level, stage int) (*dungeonrun.Run, error) {
	if stage < 1 || stage > StageCount {
		return nil, ErrGone
	}
	k := &Park{Week: WeekKey(s.runs.Now()), Level: level}
	k.open(stage)
	run, err := s.runs.CreateRun(ctx, Spec(), leaderID, channelID, 1, ids)
	if err != nil {
		return nil, err
	}
	ready, err := s.runs.MutateProgress(ctx, run.ID, func(p *dungeonrun.Progress) bool { return k.save(p) == nil })
	if err != nil {
		_, endErr := s.runs.EndRun(ctx, run.ID)
		return nil, errors.Join(err, endErr)
	}
	return ready, nil
}

func (s *Service) owners(ctx context.Context, runID int64) []Owner {
	run, ok := s.runs.GetRun(runID)
	if !ok {
		return nil
	}
	ids := run.ActiveMemberIDs()
	slices.SortFunc(ids, func(a, b int64) int { return run.Members[a].JoinOrder - run.Members[b].JoinOrder })
	out := make([]Owner, 0, len(ids))
	for _, id := range ids {
		owner := Owner{ID: id, Name: fmt.Sprintf("#%d", id)}
		if ch, err := s.chars.GetByID(ctx, id); err == nil && ch != nil {
			owner.Name = ch.Name
		}
		out = append(out, owner)
	}
	return out
}

func (k *Park) clear(res *Result, owners []Owner) {
	k.Cleared, k.Owners, k.Quiz = true, owners, nil
	res.JustCleared = true
	res.Say = fmt.Sprintf("Đã vượt qua màn %s, hãy mở rương của mình.", StageName(k.Stage))
}

func (s *Service) play(ctx context.Context, runID int64, step func(k *Park, res *Result) error) (Result, error) {
	var res Result
	var fail error
	run, err := s.runs.MutateProgress(ctx, runID, func(p *dungeonrun.Progress) bool {
		res = Result{}
		k := ParkOf(p)
		if k == nil {
			fail = ErrNoPark
			return false
		}
		if fail = step(k, &res); fail != nil {
			return false
		}
		fail = k.save(p)
		return fail == nil
	})
	if err = errors.Join(fail, err); err != nil {
		return Result{}, err
	}
	res.Run, res.Park = run, ParkOf(&run.Progress)
	if res.JustCleared {
		s.markPassed(ctx, res.Park)
	}
	return res, nil
}

func (s *Service) markPassed(ctx context.Context, k *Park) {
	ids := make([]int64, 0, len(k.Owners))
	for _, owner := range k.Owners {
		ids = append(ids, owner.ID)
	}
	if err := s.weeks.MarkPassed(ctx, k.Week, ids, k.Stage); err != nil {
		s.logger.Error("sky park stage not recorded", zap.Int64s("char_ids", ids), zap.Int("stage", k.Stage), zap.Error(err))
	}
}

func (s *Service) SetEasy(ctx context.Context, runID int64, easy bool) error {
	_, err := s.play(ctx, runID, func(k *Park, _ *Result) error {
		if k.Easy == easy || (easy && !k.CanEase()) {
			return ErrGone
		}
		k.Easy = easy
		return nil
	})
	return err
}

func (s *Service) StartHunt(ctx context.Context, runID int64) (Result, error) {
	return s.play(ctx, runID, func(k *Park, res *Result) error {
		if k.Stage != StageBoxes || k.Cleared || k.Hunt != nil {
			return ErrGone
		}
		k.Hunt = &Hunt{Real: s.roll(BoxCount)}
		res.Say = "Các hộp quà đã xuất hiện, hãy tìm hộp thật!"
		return nil
	})
}

func (s *Service) OpenBox(ctx context.Context, runID int64, slot int, charID int64) (Result, error) {
	return s.play(ctx, runID, func(k *Park, res *Result) error {
		if k.Hunt == nil || k.Cleared || k.Hunt.Finder != 0 || slot < 0 || slot >= BoxCount {
			return ErrGone
		}
		res.Tries = k.Hunt.Tries()
		if slot != k.Hunt.Real {
			k.Hunt.Opened |= 1 << slot
			res.Fight = &Fight{Host: k.rule().Hosts[0], Slot: slot}
			return nil
		}
		k.Hunt.Finder = charID
		res.Found = true
		res.Say = "Đã tìm thấy hộp thật! Hãy vào lại nhóm rồi đội trưởng nói chuyện với MC Hộp Quà Bí Ẩn để qua màn."
		return nil
	})
}

func (s *Service) PassHunt(ctx context.Context, runID int64) (Result, error) {
	owners := s.owners(ctx, runID)
	return s.play(ctx, runID, func(k *Park, res *Result) error {
		if k.Hunt == nil || k.Cleared || k.Hunt.Finder == 0 {
			return ErrGone
		}
		k.clear(res, owners)
		return nil
	})
}

func (s *Service) Next(ctx context.Context, runID int64, from int) (Result, error) {
	return s.play(ctx, runID, func(k *Park, _ *Result) error {
		if !k.Cleared || k.Stage != from || from >= StageCount {
			return ErrGone
		}
		k.open(from + 1)
		return nil
	})
}

func (s *Service) BattleEnded(ctx context.Context, ev appcombat.StageBattleResult) (Result, error) {
	owners := s.owners(ctx, ev.InstanceRunID)
	return s.play(ctx, ev.InstanceRunID, func(k *Park, res *Result) error {
		if k.Cleared || k.Stage != ev.StageFloor || !k.HostOf(ev.BossNID) {
			return ErrGone
		}
		if k.Stage == StageBoxes {
			return ErrGone
		}
		if !ev.Won {
			res.Say = lostText(k)
			if k.Stage == StageQuiz {
				k.Quiz = nil
			}
			return nil
		}
		if k.Stage != StageBalance {
			k.clear(res, owners)
			return nil
		}
		k.weigh(res, ev.BossNID, ev.Rounds, owners)
		return nil
	})
}

func lostText(k *Park) string {
	switch k.Stage {
	case StageSpeed:
		return fmt.Sprintf("Chưa hạ hết quái trong %d lượt, hãy thử lại.", SpeedRounds)
	case StageQuiz:
		return "Thua trận phạt, cả đội trả lời lại bộ câu hỏi mới."
	case StageSniper:
		return "Khiêu chiến thất bại, hãy nhớ chỉ hạ người có tên màu đỏ."
	}
	return "Khiêu chiến thất bại, hãy thử lại."
}

func (k *Park) weigh(res *Result, host, rounds int, owners []Owner) {
	if k.Rounds == nil {
		k.Rounds = map[int]int{}
	}
	k.Rounds[host] = rounds
	hosts := k.rule().Hosts
	first, second := k.Rounds[hosts[0]], k.Rounds[hosts[1]]
	switch gap := max(first, second) - min(first, second); {
	case first == 0 || second == 0:
		res.Say = fmt.Sprintf("Thắng sau %d lượt. Hãy hạ bên còn lại, số lượt chênh nhau không quá %d.", rounds, RoundGap)
	case gap <= RoundGap:
		k.clear(res, owners)
	default:
		k.Rounds = nil
		res.Say = fmt.Sprintf("Hai trận chênh nhau %d lượt, quá %d lượt. Hãy đánh lại cả hai.", gap, RoundGap)
	}
}

func (s *Service) SetTaken(ctx context.Context, runID int64, charID int64, taken bool) (week string, stage int, err error) {
	_, err = s.play(ctx, runID, func(k *Park, _ *Result) error {
		i := slices.IndexFunc(k.Owners, func(o Owner) bool { return o.ID == charID })
		if !k.Cleared || i < 0 || k.Owners[i].Taken == taken {
			return ErrGone
		}
		k.Owners[i].Taken = taken
		week, stage = k.Week, k.Stage
		return nil
	})
	return week, stage, err
}

func (s *Service) SetChest(ctx context.Context, week string, charID int64, stage int, taken bool) (bool, error) {
	return s.weeks.SetChest(ctx, week, charID, stage, taken)
}
