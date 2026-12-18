// Unit tests for Phase 6B mini-game application service logic.
package minigame

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
)

type fakeCharStore struct {
	char *domainchar.Character
}

func (f *fakeCharStore) FindByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	return f.char, nil
}

func (f *fakeCharStore) Update(_ context.Context, c *domainchar.Character) error {
	f.char = c
	return nil
}

func (f *fakeCharStore) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}

type fakeGameData struct {
	answers []*models.AnswerTemplate
}

func (f *fakeGameData) GetAnswer(id int) *models.AnswerTemplate {
	for _, a := range f.answers {
		if int(a.ID) == id {
			return a
		}
	}
	return nil
}

func (f *fakeGameData) ListAnswers() []*models.AnswerTemplate {
	return f.answers
}

func newTestMinigameService() (*Service, *fakeCharStore) {
	c := domainchar.NewCharacter(uuid.New(), "Tester", 1, 1)
	c.ID = 1
	c.Gold = 500
	c.MoneyBind = 1000
	store := &fakeCharStore{char: c}
	gd := &fakeGameData{
		answers: []*models.AnswerTemplate{
			{ID: 1, T: "Q1", A: "1", B: "2", C: "3", D: "4", R: "A"},
			{ID: 2, T: "Q2", A: "1", B: "2", C: "3", D: "4", R: "B"},
		},
	}
	svc := NewService(nil, store, nil, gd, nil, nil)
	return svc, store
}

func TestDuiduipengAndSudokuFlows(t *testing.T) {
	ctx := context.Background()
	svc, store := newTestMinigameService()

	info := svc.GetDuiduipengGameInfo(ctx, 1)
	if info["flag"] != true {
		t.Fatalf("expected active duiduipeng info, got %v", info)
	}
	minus := svc.MinusDuiduipengGame(ctx, 1, 0)
	if minus["flag"] != false || minus["times"] != 9 {
		t.Fatalf("unexpected minus response: %v", minus)
	}
	_, buy := svc.BuyTimesDuiduipengGame(ctx, 1)
	if buy["flag"] != true || buy["times"] != 10 || store.char.Gold != 480 {
		t.Fatalf("unexpected buyTimes: %v gold=%d", buy, store.char.Gold)
	}
	match := svc.CheckMatchDuiduipengGame(ctx, 1, 0, 1)
	if match["flag"] != true {
		t.Fatalf("expected valid checkMatch flag, got %v", match)
	}

	sInfo := svc.GetSudokuGameInfo(ctx, 1)
	if sInfo["flag"] != true {
		t.Fatalf("expected active sudoku, got %v", sInfo)
	}
	grid := intSliceFromMap(map[string]interface{}{"d": sInfo["data"]}, "d")
	emptyIdx := -1
	for i, v := range grid {
		if v == 8 {
			emptyIdx = i
			break
		}
	}
	adj := adjacentSudokuNeighbors(emptyIdx)[0]
	mv := svc.MoveTileSudokuGame(ctx, 1, adj)
	if mv["flag"] != true || mv["times"] != 29 {
		t.Fatalf("expected valid sudoku move, got %v", mv)
	}
}

func TestSummerGamesXCDSQuizAndCardGame(t *testing.T) {
	ctx := context.Background()
	svc, store := newTestMinigameService()

	dm := svc.DiabetesMoveBox(ctx, 1, 36, 37)
	if dm["flag"] != true {
		t.Fatalf("expected diabetes move ok, got %v", dm)
	}
	_, db := svc.DiabetesBuy(ctx, 1)
	if db["flag"] != true || db["num"] != 14 {
		t.Fatalf("expected diabetes buy num=14, got %v", db)
	}

	_, wp := svc.WastelandPlaceOrReplace(ctx, 1, 4, false)
	if wp["flag"] != true {
		t.Fatalf("expected wasteland place ok, got %v", wp)
	}

	_, xcEnd := svc.XCDSEndThisRound(ctx, 1)
	if xcEnd["flag"] == nil {
		t.Fatalf("expected xcds end flag")
	}
	_, xcWin := svc.XCDSGetAward(ctx, 1)
	if !xcWin {
		t.Fatalf("expected xcds award true")
	}

	hr := svc.HorseRaceGo(ctx, 1, []int{3, 5})
	if hr["flag"] != true {
		t.Fatalf("expected horserace go ok")
	}
	mp := svc.MonopolyGo(ctx, 1)
	if mp["flag"] != true || mp["itemNum"] != 9 {
		t.Fatalf("expected monopoly roll ok, got %v", mp)
	}

	app, show, _ := svc.SubQuestionApply(ctx, 1)
	if app["f"] != true || show == nil {
		t.Fatalf("expected question contest apply ok")
	}
	_, code, _, _, _ := svc.SubAnswer(ctx, 1, "A")
	if code != 1 && code != -1 {
		t.Fatalf("expected valid answer code, got %d", code)
	}

	card := svc.StartGame(ctx, 1)
	if card == nil || card["useTime"] != 1 {
		t.Fatalf("expected card game deal, got %v", card)
	}
	_, awarded, okAward := svc.GetCardAward(ctx, 1)
	if !okAward || awarded <= 0 {
		t.Fatalf("expected card game award ok, got ok=%v award=%d", okAward, awarded)
	}
	if store.char.MoneyBind <= 1000 {
		t.Fatalf("expected rewards credited to MoneyBind, got %d", store.char.MoneyBind)
	}
}
