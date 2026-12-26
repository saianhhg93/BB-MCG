// Open-sourced by BaoLT

// FIX_26 unit tests for HMT XLS rooms (empty panel, public cultivation, 10-min block
// accumulation, cancel loss, legacy timestamp fallback, portrait resolver, claim) and
// Trials panel init (1-based floor clamp, non-nil maps, weekly attempt reset).
package instance

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestHMTPublicRoomThreeStepLifecycle(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "HaoKiet", 2, 1)
	c.ID, c.Level, c.MoneyBind = 42, 150, 1000
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(feat, &instCharRepo{c: c}, nil, zap.NewNop())
	svc.SetPortraitResolver(func(classID, gender int) int64 {
		if classID == 2 && gender == 1 {
			return 4130220003340
		}
		return 1001
	})

	ict := time.FixedZone("ICT", 7*3600)
	curNow := time.Date(2026, 12, 18, 12, 0, 0, 0, ict)
	svc.nowFn = func() time.Time { return curNow }
	ctx := context.Background()

	openPayload := svc.BuildHMTData(ctx, c)
	if _, hasNml := openPayload["nmldata"]; hasNml {
		t.Fatalf("open empty panel must omit nmldata, got %#v", openPayload["nmldata"])
	}
	if _, hasAwd := openPayload["awd"]; hasAwd {
		t.Fatalf("open empty panel must omit awd")
	}
	if openPayload["lev"] != 1 {
		t.Fatalf("lev = %v, want 1", openPayload["lev"])
	}
	pubOpen := openPayload["pubdata"].(map[string]interface{})
	if pubOpen["flagat"] != 1 {
		t.Fatalf("flagat = %v, want 1", pubOpen["flagat"])
	}

	enterPayload, _ := svc.EnterHMTPubRoom(ctx, c.ID)
	nml, ok := enterPayload["nmldata"].(map[string]interface{})
	if !ok {
		t.Fatalf("EnterHMTPubRoom must populate nmldata")
	}
	if nml["name"] != "HaoKiet" {
		t.Fatalf("nmldata.name = %v, want HaoKiet", nml["name"])
	}
	if nml["iconCode"] != int64(4130220003340) {
		t.Fatalf("nmldata.iconCode = %v, want 4130220003340", nml["iconCode"])
	}
	if nml["st"] != float64(curNow.UnixMilli()) {
		t.Fatalf("nmldata.st = %v, want %v", nml["st"], float64(curNow.UnixMilli()))
	}

	curNow = curNow.Add(25 * time.Minute)
	endPayload := svc.EndHMTRoom(ctx, c, 1)
	if _, stillNml := endPayload["nmldata"]; stillNml {
		t.Fatalf("EndHMTRoom must omit nmldata")
	}
	awd, ok := endPayload["awd"].(map[string]interface{})
	if !ok {
		t.Fatalf("EndHMTRoom after 25m must populate awd")
	}
	wantExpPer, wantSilverPer := hmtBlockReward(c.Level, hmtRoomPub)
	if awd["exp"] != wantExpPer*2 || awd["silver"] != wantSilverPer*2 {
		t.Fatalf("awd = %#v, want exp=%d silver=%d", awd, wantExpPer*2, wantSilverPer*2)
	}

	_, msg := svc.EnterHMTPubRoom(ctx, c.ID)
	if msg == "" {
		t.Fatalf("expected warning when re-entering with pending award")
	}
	if _, ok := svc.BuildHMTData(ctx, c)["nmldata"]; ok {
		t.Fatalf("must not start cultivating while award is pending")
	}

	beforeExp := c.CumulativeExpCapped()
	beforeSilver := c.MoneyBind
	claimedChar, afterClaim, ok := svc.ClaimHMTAward(ctx, c.ID)
	if !ok || claimedChar == nil {
		t.Fatalf("ClaimHMTAward failed")
	}
	if _, stillAwd := afterClaim["awd"]; stillAwd {
		t.Fatalf("ClaimHMTAward must remove awd")
	}
	if c.CumulativeExpCapped() <= beforeExp || c.MoneyBind != beforeSilver+int64(wantSilverPer*2) {
		t.Fatalf("claim did not grant expected rewards: exp %d->%d, silver %d->%d",
			beforeExp, c.CumulativeExpCapped(), beforeSilver, c.MoneyBind)
	}
}

func TestHMTShortCancelAndLegacyStartFallback(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "CancelHero", 1, 0)
	c.ID, c.Level = 43, 90
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(feat, &instCharRepo{c: c}, nil, zap.NewNop())
	ict := time.FixedZone("ICT", 7*3600)
	curNow := time.Date(2026, 12, 18, 12, 0, 0, 0, ict)
	svc.nowFn = func() time.Time { return curNow }
	ctx := context.Background()

	svc.EnterHMTPubRoom(ctx, c.ID)
	curNow = curNow.Add(5 * time.Minute)
	endShort := svc.EndHMTRoom(ctx, c, 1)
	if _, hasAwd := endShort["awd"]; hasAwd {
		t.Fatalf("cancelling before 10 min must not yield awd")
	}

	feat.states[domainfeature.FeatureHMTXLS] = &domainfeature.CharacterFeatureState{
		CharacterID: c.ID,
		FeatureKey:  domainfeature.FeatureHMTXLS,
		State:       map[string]interface{}{"roomType": 1},
	}
	fallback := svc.BuildHMTData(ctx, c)
	nml := fallback["nmldata"].(map[string]interface{})
	if nml["st"] != float64(curNow.UnixMilli()) {
		t.Fatalf("legacy roomType=1 without startMs must default st to nowMs, got %v", nml["st"])
	}
}

func TestTrialsPanelInitAndWeeklyReset(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "TrialsHero", 1, 0)
	c.ID, c.Level = 44, 140
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(feat, &instCharRepo{c: c}, nil, zap.NewNop())
	ict := time.FixedZone("ICT", 7*3600)
	curNow := time.Date(2026, 12, 18, 10, 0, 0, 0, ict)
	svc.nowFn = func() time.Time { return curNow }
	ctx := context.Background()

	fresh := svc.TrialsPanelInit(ctx, c.ID)
	if fresh["nf"] != 1 || fresh["m"] != TrialsMaxAttempts || fresh["n"] != 0 || fresh["at"] != "0|0|0" {
		t.Fatalf("fresh TrialsPanelInit = %#v", fresh)
	}
	if fresh["kt"] == nil || fresh["a"] == nil || fresh["sc"] == nil {
		t.Fatalf("kt/a/sc maps must not be nil: %#v", fresh)
	}

	_, _, _, ok := svc.TrialsStart(ctx, c.ID, 1)
	if ok {
		t.Fatalf("TrialsStart must be blocked when TrialsOpen() is false")
	}
	if got := svc.TrialsPanelInit(ctx, c.ID)["n"]; got != 0 {
		t.Fatalf("n = %v, want 0 after blocked TrialsStart", got)
	}

	if feat.states[domainfeature.FeatureTrials] == nil {
		feat.states[domainfeature.FeatureTrials] = &domainfeature.CharacterFeatureState{
			CharacterID: c.ID,
			FeatureKey:  domainfeature.FeatureTrials,
			State:       map[string]interface{}{"n": 2},
		}
	}
	feat.states[domainfeature.FeatureTrials].State["nf"] = 0
	if got := svc.TrialsPanelInit(ctx, c.ID)["nf"]; got != 1 {
		t.Fatalf("nf=0 must clamp to 1, got %v", got)
	}
	feat.states[domainfeature.FeatureTrials].State["nf"] = 99
	if got := svc.TrialsPanelInit(ctx, c.ID)["nf"]; got != 5 {
		t.Fatalf("nf=99 must clamp to 5, got %v", got)
	}
	feat.states[domainfeature.FeatureTrials].State["n"] = 2

	curNow = curNow.AddDate(0, 0, 7)
	reset := svc.TrialsPanelInit(ctx, c.ID)
	if reset["n"] != 0 {
		t.Fatalf("weekly reset failed on TrialsPanelInit: n=%v", reset["n"])
	}
}
