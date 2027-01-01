// Unit tests for Phase 5 combat RPCs: bloodBagInfo, buyBloodBag (H5 + AS3), inInstanceMap, gg, gtg, uc.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appgiftcode "mcgame-server/internal/application/giftcode"
	domainauth "mcgame-server/internal/domain/auth"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type p5CombatCharRepo struct {
	c *domainchar.Character
}

func (r *p5CombatCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *p5CombatCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *p5CombatCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *p5CombatCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *p5CombatCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *p5CombatCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *p5CombatCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *p5CombatCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *p5CombatCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *p5CombatCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *p5CombatCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type p5FeatureRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *p5FeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *p5FeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *p5FeatureRepo) ListCharacterFeatureStates(_ context.Context, _ int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *p5FeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[st.FeatureKey] = st
	return nil
}
func (r *p5FeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *p5FeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *p5FeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type p5AccRepo struct {
	acc *domainauth.Account
}

func (r *p5AccRepo) FindByID(context.Context, uuid.UUID) (*domainauth.Account, error) {
	return r.acc, nil
}
func (r *p5AccRepo) FindByUsername(context.Context, string) (*domainauth.Account, error) {
	return r.acc, nil
}
func (r *p5AccRepo) Create(context.Context, *domainauth.Account) error { return nil }
func (r *p5AccRepo) Update(_ context.Context, a *domainauth.Account) error {
	r.acc = a
	return nil
}
func (r *p5AccRepo) ExistsByUsername(context.Context, string) (bool, error) { return false, nil }
func (r *p5AccRepo) UpdateLastLogin(context.Context, uuid.UUID) error       { return nil }

type p5GiftCodeRepo struct {
	used map[string]bool
}

func (r *p5GiftCodeRepo) PreviewCampaignCode(_ context.Context, _ string, _ int64) (*appgiftcode.CampaignPreview, error) {
	return &appgiftcode.CampaignPreview{OK: false, Reason: appgiftcode.ReasonNotFound}, nil
}

func (r *p5GiftCodeRepo) RedeemCampaignCode(_ context.Context, _ string, _ int64) (*appgiftcode.CampaignRedeem, error) {
	return &appgiftcode.CampaignRedeem{OK: false, Reason: appgiftcode.ReasonNotFound}, nil
}

func (r *p5GiftCodeRepo) RefundCampaignRedemption(_ context.Context, _ int64) (bool, error) {
	return false, nil
}

func (r *p5GiftCodeRepo) PreviewLegacyCode(_ context.Context, code string, _ int64) (*appgiftcode.LegacyReward, error) {
	if r.used[code] {
		return &appgiftcode.LegacyReward{OK: false, Reason: appgiftcode.ReasonAlreadyRedeemed}, nil
	}
	return &appgiftcode.LegacyReward{OK: true, Reason: appgiftcode.ReasonOK, GoldBind: 50}, nil
}

func (r *p5GiftCodeRepo) RedeemLegacyCode(_ context.Context, code string, _ int64) (*appgiftcode.LegacyReward, error) {
	if r.used[code] {
		return &appgiftcode.LegacyReward{OK: false, Reason: appgiftcode.ReasonAlreadyRedeemed}, nil
	}
	r.used[code] = true
	return &appgiftcode.LegacyReward{OK: true, Reason: appgiftcode.ReasonOK, GoldBind: 50}, nil
}

func (r *p5GiftCodeRepo) RefundLegacyCode(_ context.Context, code string, _ int64) (bool, error) {
	if !r.used[code] {
		return false, nil
	}
	delete(r.used, code)
	return true, nil
}

func TestPhase5CombatBloodBagAndStubs(t *testing.T) {
	accID := uuid.New()
	char := domainchar.NewCharacter(accID, "HeroP5", 1, 0)
	char.ID = 10
	char.Gold = 500
	char.MaxHP, char.CurrentHP = 2000, 1000
	acc := &domainauth.Account{ID: accID, Username: "hero", Gold: 20}

	charRepo := &p5CombatCharRepo{c: char}
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	featRepo := &p5FeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{
		domainfeature.FeatureDefenderSocial: {CharacterID: 10, FeatureKey: domainfeature.FeatureDefenderSocial, State: map[string]interface{}{"pendingGift": true}},
	}}
	giftRepo := &p5GiftCodeRepo{used: map[string]bool{}}
	accRepo := &p5AccRepo{acc: acc}

	h := NewHandler(nil, nil, charSvc, nil, nil, nil, accRepo, zap.NewNop())
	h.SetStatFeatureRepo(featRepo)
	h.SetGiftCodeService(appgiftcode.NewService(giftRepo, charSvc, nil, nil, zap.NewNop()))

	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("10")
	conn.SetSceneInfo(9, 10)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "10", Connection: conn}

	infoRes, _ := h.BloodBagInfo(ctx, nil)
	infoMap := infoRes.(map[string]interface{})
	prices := infoMap["prices"].(map[string]interface{})
	if prices["3"] != 30 || prices["7"] != 60 || prices["30"] != 200 || infoMap["maxDays"] != 365 {
		t.Fatalf("unexpected bloodBagInfo shape: %#v", infoRes)
	}

	_, _ = h.BuyBloodBag(ctx, []interface{}{map[string]interface{}{"bt": float64(1), "days": float64(3)}})
	if char.Gold != 470 {
		t.Fatalf("expected gold 470 after H5 blood bag, got %d", char.Gold)
	}
	_, _ = h.BuyBloodBag(ctx, []interface{}{map[string]interface{}{"bt": float64(2), "bn": float64(10000)}})
	if char.Gold != 468 {
		t.Fatalf("expected gold 468 after AS3 blood bag, got %d", char.Gold)
	}

	_, _ = h.ExchangeAccountPointsToGold(ctx, []interface{}{float64(5)})
	if acc.Gold != 15 || char.Gold != 518 {
		t.Fatalf("gg failed: accGold=%d charGold=%d", acc.Gold, char.Gold)
	}

	_, _ = h.ClaimSystemGift(ctx, nil)
	if char.MoneyBind != gtgRewardMoneyBind {
		t.Fatalf("gtg expected %d MoneyBind, got %d", gtgRewardMoneyBind, char.MoneyBind)
	}

	_, _ = h.RedeemGiftCodeRPC(ctx, []interface{}{"VIPCODE1"})
	_, _ = h.RedeemGiftCodeRPC(ctx, []interface{}{"VIPCODE1"})
	if charRepo.c.GoldBind != 50 {
		t.Fatalf("uc expected one-time %d GoldBind, got %d", 50, charRepo.c.GoldBind)
	}

	inGuildMap, _ := h.InInstanceMap(ctx, []interface{}{float64(49)})
	if inGuildMap != true {
		t.Fatalf("expected map 49 inInstanceMap=true")
	}
	_ = json.RawMessage{}
}
