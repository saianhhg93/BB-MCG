// The three daily games of Đại Tiệc Pháp Thuật. A game is dealt when its panel opens for the first time that day and is stored after every
// action, so leaving the panel or the server never deals a new one. Gold is taken before the action is stored and given back when that fails.
// At the end the points are written once, and the same number of Điểm Chu Niên is credited.
package magicparty

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/magicparty"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."
	noteOver   = "Hôm nay bạn đã chơi xong trò này, hãy quay lại vào ngày mai."
)

type Row struct {
	State  []byte
	Points int
	Over   bool
}

type Entry struct {
	CharacterID int64
	Name        string
	Points      int
}

type Store interface {
	Load(ctx context.Context, day string, charID int64, game string) (*Row, error)
	Save(ctx context.Context, day string, charID int64, game string, state []byte) (bool, error)
	Finish(ctx context.Context, day string, charID int64, game string, points int, over bool) (bool, error)
	Board(ctx context.Context, from, to string, limit int) ([]Entry, error)
	Claim(ctx context.Context, board, from string, charID int64, taken bool) (bool, error)
}

type Deps struct {
	Store  Store
	Items  *appitem.Service
	Now    func() time.Time
	Roll   domain.Roll
	Logger *zap.Logger
}

type Service struct{ Deps }

func New(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = gametime.Now
	}
	if deps.Roll == nil {
		deps.Roll = rand.Intn
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Service{Deps: deps}
}

type Table[G any] struct {
	Game   *G
	Points int
	Over   bool
	Earned int
	Char   *domainchar.Character
	Paid   bool
}

type scored interface{ Points() int }

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("magic party: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return errors.New(noteFailed)
}

func load[G any](ctx context.Context, s *Service, day string, charID int64, game string, deal func(domain.Roll) *G) (*Table[G], error) {
	row, err := s.Store.Load(ctx, day, charID, game)
	if err != nil {
		return nil, s.fail("game not read", charID, err)
	}
	if row != nil {
		t := &Table[G]{Game: new(G), Points: row.Points, Over: row.Over}
		if err := json.Unmarshal(row.State, t.Game); err != nil {
			return nil, s.fail("game not understood", charID, err)
		}
		return t, nil
	}
	t := &Table[G]{Game: deal(s.Roll)}
	if err := save(ctx, s, day, charID, game, t.Game); err != nil {
		return nil, err
	}
	return t, nil
}

func save[G any](ctx context.Context, s *Service, day string, charID int64, game string, state *G) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return s.fail("game not packed", charID, err)
	}
	saved, err := s.Store.Save(ctx, day, charID, game, raw)
	if err == nil && !saved {
		err = errors.New("game already over")
	}
	if err != nil {
		return s.fail("game not saved", charID, err)
	}
	return nil
}

func open[G any](ctx context.Context, s *Service, charID int64, game string, deal func(domain.Roll) *G) (*Table[G], error) {
	defer s.Items.LockCharacter(charID)()
	return load(context.WithoutCancel(ctx), s, gametime.DayKey(s.Now()), charID, game, deal)
}

func play[G any](ctx context.Context, s *Service, charID int64, game string, deal func(domain.Roll) *G, price int64, act func(*G) error) (*Table[G], error) {
	ctx = context.WithoutCancel(ctx)
	bench, err := s.Items.OpenBench(ctx, charID)
	if err != nil {
		return nil, s.fail("character not read", charID, err)
	}
	defer bench.Close()
	day := gametime.DayKey(s.Now())
	t, err := load(ctx, s, day, charID, game, deal)
	if err != nil {
		return nil, err
	}
	if t.Over {
		return t, appitem.Refusal(noteOver)
	}
	before, err := json.Marshal(t.Game)
	if err != nil {
		return nil, s.fail("game not packed", charID, err)
	}
	restore := func() {
		t.Game = new(G)
		_ = json.Unmarshal(before, t.Game)
	}
	if err := act(t.Game); err != nil {
		restore()
		return t, err
	}
	if err := bench.PayUnboundGold(ctx, price); err != nil {
		restore()
		var refusal appitem.Refusal
		if errors.As(err, &refusal) {
			return t, refusal
		}
		return t, s.fail("gold not taken", charID, err)
	}
	if err := save(ctx, s, day, charID, game, t.Game); err != nil {
		restore()
		if back := bench.Cancel(ctx, nil); back != nil {
			s.Logger.Error("magic party: gold not given back", zap.Int64("char_id", charID), zap.Int64("gold", price), zap.Error(back))
		}
		return t, err
	}
	t.Char, t.Paid = bench.Char, price > 0
	return t, nil
}

func finish[G any](ctx context.Context, s *Service, charID int64, game string, deal func(domain.Roll) *G) (*Table[G], error) {
	ctx = context.WithoutCancel(ctx)
	bench, err := s.Items.OpenBench(ctx, charID)
	if err != nil {
		return nil, s.fail("character not read", charID, err)
	}
	defer bench.Close()
	day := gametime.DayKey(s.Now())
	t, err := load(ctx, s, day, charID, game, deal)
	if err != nil {
		return nil, err
	}
	if t.Over {
		return t, appitem.Refusal(noteOver)
	}
	points := any(t.Game).(scored).Points()
	done, err := s.Store.Finish(ctx, day, charID, game, points, true)
	if err == nil && !done {
		err = errors.New("game already over")
	}
	if err != nil {
		return t, s.fail("game not finished", charID, err)
	}
	if err := bench.Charge(ctx, func(c *domainchar.Character) error {
		c.AnniversaryPoint += points
		return nil
	}); err != nil {
		if _, back := s.Store.Finish(ctx, day, charID, game, 0, false); back != nil {
			s.Logger.Error("magic party: game not opened again", zap.Int64("char_id", charID), zap.String("game", game), zap.Error(back))
		}
		return t, s.fail("points not credited", charID, err)
	}
	t.Points, t.Over, t.Earned, t.Char = points, true, points, bench.Char
	return t, nil
}
