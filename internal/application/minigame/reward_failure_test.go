// Every mini-game payout and purchase when the database fails or the bag is full.
package minigame

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/testsupport/rewardfake"
)

type claimRanks struct{ claimed map[string]bool }

func (r *claimRanks) UpsertRanking(context.Context, string, string, int64, string, int, int) error {
	return nil
}
func (r *claimRanks) ListRanks(context.Context, string, string, int) ([]postgres.MinigameRankRow, error) {
	return nil, nil
}
func (r *claimRanks) ClaimRankAward(_ context.Context, game, _ string, _ int64) (bool, int, int, error) {
	if r.claimed[game] {
		return false, 0, 0, nil
	}
	r.claimed[game] = true
	return true, 1, 100, nil
}
func (r *claimRanks) ReleaseRankAward(_ context.Context, game, _ string, _ int64) error {
	r.claimed[game] = false
	return nil
}
func (r *claimRanks) UpsertQuizTicket(context.Context, int64, int64, string, string, string, string) (int64, error) {
	return 0, nil
}
func (r *claimRanks) ListQuizTickets(context.Context, int64, int) ([]postgres.QuizTicketRow, error) {
	return nil, nil
}

type rig struct {
	*Service
	chars *rewardfake.Chars
	feats *rewardfake.Features
	bag   *rewardfake.Bag
	mails *rewardfake.Mailbox
}

func newRig() *rig {
	chars := rewardfake.NewChars(1, func(c *domainchar.Character) { c.Gold = 5000 })
	feats := rewardfake.NewFeatures()
	items, bag, mails := rewardfake.Delivery()
	data := &fakeGameData{answers: []*models.AnswerTemplate{{ID: 1, R: "A"}, {ID: 2, R: "A"}}}
	return &rig{NewService(feats, chars, &claimRanks{claimed: map[string]bool{}}, data, items, nil), chars, feats, bag, mails}
}

func (r *rig) edit(game string, values map[string]interface{}) {
	ctx := context.Background()
	st := r.loadDayState(ctx, 1)
	for k, v := range values {
		mapFromState(st, game)[k] = v
	}
	r.saveState(ctx, 1, st)
}

func TestPayoutsAndPurchasesSurviveFailures(t *testing.T) {
	ctx := context.Background()
	cases := map[string]struct {
		setup func(r *rig)
		run   func(r *rig)
		item  bool
	}{
		"diabetes":       {nil, func(r *rig) { r.DiaBetesGetAward(ctx, 1) }, false},
		"diabetes rank":  {nil, func(r *rig) { r.DiabetesGetRankAward(ctx, 1) }, false},
		"diabetes buy":   {nil, func(r *rig) { r.DiabetesBuy(ctx, 1) }, false},
		"duidui":         {func(r *rig) { r.GetDuiduipengGameInfo(ctx, 1); r.edit("duiduipeng", map[string]interface{}{"score": 60}) }, func(r *rig) { r.GetDuiduipengGameAward(ctx, 1) }, false},
		"duidui buy":     {nil, func(r *rig) { r.BuyTimesDuiduipengGame(ctx, 1) }, false},
		"sudoku":         {func(r *rig) { r.GetSudokuGameInfo(ctx, 1); r.edit("sudoku", map[string]interface{}{"score": 60}) }, func(r *rig) { r.GetSudokuGameAward(ctx, 1) }, false},
		"sudoku buy":     {nil, func(r *rig) { r.BuyTimesSudokuGame(ctx, 1) }, false},
		"quiz":           {nil, func(r *rig) { r.SelAnswer(ctx, 1, "A") }, false},
		"contest":        {func(r *rig) { r.SubQuestionApply(ctx, 1) }, func(r *rig) { r.SubAnswer(ctx, 1, "A") }, false},
		"step silver":    {nil, func(r *rig) { r.GetSmallGameStepAward(ctx, 1, "money", 2, 0) }, false},
		"step goods":     {nil, func(r *rig) { r.GetSmallGameStepAward(ctx, 1, "goods", 2, 0) }, true},
		"horse":          {nil, func(r *rig) { r.HorseRaceGetAward(ctx, 1) }, false},
		"horse rank":     {nil, func(r *rig) { r.HorseRaceGetRankAward(ctx, 1) }, false},
		"monopoly box":   {func(r *rig) { r.edit("monopoly", map[string]interface{}{"state": 1, "initialized": true, "pendingRoll": true, "index": 6}) }, func(r *rig) { r.MonopolyBoxAward(ctx, 1) }, true},
		"monopoly start": {func(r *rig) { r.edit("monopoly", map[string]interface{}{"state": 1, "initialized": true, "pendingStartAward": true}) }, func(r *rig) { r.MonopolyStartAward(ctx, 1) }, false},
		"triple town":    {nil, func(r *rig) { r.TripleTownTakeAward(ctx, 1) }, false},
		"hula":           {nil, func(r *rig) { r.HulaNpcAward(ctx, 1, 1) }, false},
		"wasteland":      {nil, func(r *rig) { r.WastelandGetAward(ctx, 1) }, false},
		"wasteland rank": {nil, func(r *rig) { r.WastelandGetRankAward(ctx, 1) }, false},
		"xcds":           {nil, func(r *rig) { r.XCDSGetAward(ctx, 1) }, true},
		"xcds buy":       {nil, func(r *rig) { r.XCDSDiabetesBuy(ctx, 1) }, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig()
			if tc.setup != nil {
				tc.setup(r)
			}
			start, state := *r.chars.Now(), r.feats.Raw(domainfeature.FeatureMinigame)
			same := func(step string) {
				t.Helper()
				c := r.chars.Now()
				if c.Gold != start.Gold || c.MoneyBind != start.MoneyBind || c.Experience != start.Experience || c.Level != start.Level {
					t.Fatalf("%s: character changed: gold %d->%d silver %d->%d", step, start.Gold, c.Gold, start.MoneyBind, c.MoneyBind)
				}
				if now := r.feats.Raw(domainfeature.FeatureMinigame); step != "bag" && now != state {
					t.Fatalf("%s: state changed: %s -> %s", step, state, now)
				}
			}
			rankOnly := name == "diabetes rank" || name == "horse rank" || name == "wasteland rank"
			for step, set := range map[string]*bool{"save": &r.feats.FailSave, "load": &r.feats.FailLoad, "char": &r.chars.FailSave} {
				if rankOnly && step != "char" {
					continue
				}
				*set = true
				tc.run(r)
				*set = false
				same(step)
			}
			if tc.item {
				r.bag.Broken = true
				tc.run(r)
				r.bag.Broken = false
				same("bag")
				r.bag.Full = true
			}
			tc.run(r)
			paid := *r.chars.Now()
			if tc.item && (len(r.mails.Sent) != 1 || len(r.bag.Items) != 0) {
				t.Fatalf("full bag: mail=%v bag=%v", r.mails.Sent, r.bag.Items)
			}
			if !tc.item && paid.Gold == start.Gold && paid.MoneyBind == start.MoneyBind {
				t.Fatal("nothing happened after the failures ended")
			}
		})
	}
}

func TestTeamQuizFailures(t *testing.T) {
	ctx := context.Background()
	r := newRig()
	t.Cleanup(func() { mqdtMu.Lock(); delete(mqdtSessions, 1); mqdtMu.Unlock() })
	if _, ok := r.CompleteMQDT(ctx, 1, 1); ok || r.chars.Now().MoneyBind != 0 {
		t.Fatal("team quiz paid without a quiz")
	}
	r.chars.FailSave = true
	if res := r.AnswerMQDT(ctx, 1, 1, "A"); res["isCorrect"] != false || res["process"].(map[string]int)["1"] != 0 {
		t.Fatalf("unpaid answer counted: %v", res)
	}
	r.chars.FailSave = false
	for i := 0; i < 2; i++ {
		if res := r.AnswerMQDT(ctx, 1, 1, "A"); res["isCorrect"] != true {
			t.Fatalf("answer %d: %v", i, res)
		}
	}
	silver := r.chars.Now().MoneyBind
	r.chars.FailSave = true
	if _, ok := r.CompleteMQDT(ctx, 1, 1); ok {
		t.Fatal("completed without payment")
	}
	r.chars.FailSave = false
	if _, ok := r.CompleteMQDT(ctx, 1, 1); !ok || r.chars.Now().MoneyBind != silver+50000 {
		t.Fatalf("reward lost: silver=%d", r.chars.Now().MoneyBind)
	}
	if _, ok := r.CompleteMQDT(ctx, 1, 1); ok {
		t.Fatal("completed twice")
	}
}
