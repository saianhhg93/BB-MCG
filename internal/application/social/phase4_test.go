// Unit tests for Phase 4 social features: Brotherhood, Teacher/Student, CardGame, Inviters, Showtime, Defender, and SQLi boundaries.
package social

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	domainsocial "mcgame-server/internal/domain/social"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type p4RelRepo struct {
	rels []*domainsocial.Relationship
}

func (r *p4RelRepo) FindByCharacterID(_ context.Context, cid int64) ([]*domainsocial.Relationship, error) {
	return r.rels, nil
}
func (r *p4RelRepo) FindByCharacterAndType(_ context.Context, cid int64, t int) ([]*domainsocial.Relationship, error) {
	var out []*domainsocial.Relationship
	for _, rel := range r.rels {
		if rel.CharacterID == cid && rel.Type == t {
			out = append(out, rel)
		}
	}
	return out, nil
}
func (r *p4RelRepo) FindFriends(_ context.Context, cid int64) ([]*domainsocial.Relationship, error) {
	return r.FindByCharacterAndType(context.Background(), cid, domainsocial.RelationshipTypeFriend)
}
func (r *p4RelRepo) FindBlacklist(_ context.Context, cid int64) ([]*domainsocial.Relationship, error) {
	return r.FindByCharacterAndType(context.Background(), cid, domainsocial.RelationshipTypeBlack)
}
func (r *p4RelRepo) FindByID(context.Context, int64) (*domainsocial.Relationship, error) { return nil, nil }
func (r *p4RelRepo) Create(_ context.Context, rel *domainsocial.Relationship) error {
	rel.ID = int64(len(r.rels) + 1)
	r.rels = append(r.rels, rel)
	return nil
}
func (r *p4RelRepo) Delete(_ context.Context, cid, oid int64, t int) error {
	var kept []*domainsocial.Relationship
	for _, rel := range r.rels {
		if !(rel.CharacterID == cid && rel.OtherID == oid && rel.Type == t) {
			kept = append(kept, rel)
		}
	}
	r.rels = kept
	return nil
}
func (r *p4RelRepo) DeleteByID(context.Context, int64, int64, int) error { return nil }
func (r *p4RelRepo) Exists(_ context.Context, cid, oid int64, t int) (bool, error) {
	for _, rel := range r.rels {
		if rel.CharacterID == cid && rel.OtherID == oid && rel.Type == t {
			return true, nil
		}
	}
	return false, nil
}

type p4CharStore struct {
	chars map[int64]*domainchar.Character
}

func (r *p4CharStore) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *p4CharStore) FindByName(_ context.Context, name string) (*domainchar.Character, error) {
	for _, c := range r.chars {
		if c.Name == name {
			return c, nil
		}
	}
	return nil, nil
}
func (r *p4CharStore) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}

type p4FeatureStore struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *p4FeatureStore) ListCharacterFeatureStates(_ context.Context, cid int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		if st.CharacterID == cid {
			out = append(out, st)
		}
	}
	return out, nil
}
func (r *p4FeatureStore) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	key := st.FeatureKey + ":" + string(rune(st.CharacterID))
	r.states[key] = st
	return nil
}

type p4Store struct {
	bros     map[int64]*domainsocial.Brotherhood
	votes    map[int64]*domainsocial.ShowtimeEntry
	inviters map[int64]int64
	reports  []string
}

func (r *p4Store) CreateBrotherhood(_ context.Context, leaderID int64, memberIDs []int64) (int64, error) {
	b := &domainsocial.Brotherhood{ID: 1, LeaderID: leaderID, MemberIDs: memberIDs}
	for _, mid := range memberIDs {
		r.bros[mid] = b
	}
	return 1, nil
}
func (r *p4Store) UpdateBrotherhoodTitle(_ context.Context, charID int64, title string) (int64, []int64, error) {
	b := r.bros[charID]
	b.Title = title
	return b.ID, b.MemberIDs, nil
}
func (r *p4Store) GetCharacterBrotherhood(_ context.Context, charID int64) (*domainsocial.Brotherhood, error) {
	return r.bros[charID], nil
}
func (r *p4Store) UpsertShowtimeVote(_ context.Context, cid, cnt int64) error {
	e := r.votes[cid]
	if e == nil {
		e = &domainsocial.ShowtimeEntry{CandidateID: cid, Name: "Star", Area: "S1"}
		r.votes[cid] = e
	}
	e.Votes += cnt
	return nil
}
func (r *p4Store) ListShowtimeVotes(context.Context) ([]*domainsocial.ShowtimeEntry, error) {
	var out []*domainsocial.ShowtimeEntry
	for _, e := range r.votes {
		out = append(out, e)
	}
	return out, nil
}
func (r *p4Store) SubmitSocialInviter(_ context.Context, cid int64, _ int, invCID int64, _ string) error {
	r.inviters[cid] = invCID
	return nil
}
func (r *p4Store) CountSocialInvites(_ context.Context, invCID int64) (int, error) {
	n := 0
	for _, v := range r.inviters {
		if v == invCID {
			n++
		}
	}
	return n, nil
}
func (r *p4Store) InsertGMReport(_ context.Context, _ int64, kind string, _ json.RawMessage) (int64, error) {
	r.reports = append(r.reports, kind)
	return int64(len(r.reports)), nil
}

type p4Group struct{ grp *domaingroup.Group }

func (g *p4Group) GetGroupByMember(context.Context, int64) (*domaingroup.Group, error) {
	return g.grp, nil
}
func (g *p4Group) Join(context.Context, int64, int64) (*domaingroup.Group, error) { return g.grp, nil }

type p4Title struct{ granted []int64 }

func (t *p4Title) GrantTitle(_ context.Context, cid int64, _ int) error {
	t.granted = append(t.granted, cid)
	return nil
}

type p4ItemConsumer struct{ items []*domainitem.Item }

func (i *p4ItemConsumer) GetAllItems(context.Context, int64) ([]*domainitem.Item, error) {
	return i.items, nil
}
func (i *p4ItemConsumer) ConsumeItemStackByID(_ context.Context, _ int64, itemID int64, count int) (*domainitem.Item, bool, error) {
	for _, it := range i.items {
		if it.ID == itemID {
			it.StackCount -= count
			return it, it.StackCount <= 0, nil
		}
	}
	return nil, true, nil
}

func TestPhase4SocialSystems(t *testing.T) {
	ctx := context.Background()
	acc1, acc2 := uuid.New(), uuid.New()
	c1 := domainchar.NewCharacter(acc1, "Leader", 1, 0)
	c1.ID, c1.Level, c1.MoneyBind, c1.Gold = 1, 55, 5000000, 1000
	c2 := domainchar.NewCharacter(acc2, "Partner", 2, 1)
	c2.ID, c2.Level, c2.Gold = 2, 18, 200
	cLow := domainchar.NewCharacter(uuid.New(), "LowLv", 1, 0)
	cLow.ID, cLow.Level = 3, 20

	charStore := &p4CharStore{chars: map[int64]*domainchar.Character{1: c1, 2: c2, 3: cLow}}
	featStore := &p4FeatureStore{states: map[string]*domainfeature.CharacterFeatureState{
		"teacher_student:" + string(rune(1)): {
			CharacterID: 1,
			FeatureKey:  domainfeature.FeatureTeacherStudent,
			State:       map[string]interface{}{"tl": 1, "tp": int64(200000)},
		},
	}}
	store := &p4Store{
		bros:     make(map[int64]*domainsocial.Brotherhood),
		votes:    make(map[int64]*domainsocial.ShowtimeEntry),
		inviters: make(map[int64]int64),
	}
	titles := &p4Title{}
	items := &p4ItemConsumer{items: []*domainitem.Item{
		{ID: 10, CharacterID: 1, TemplateID: showTimeItem1, SlotType: domainitem.SlotTypeBag, StackCount: 5},
	}}
	grp := &domaingroup.Group{
		ID:       100,
		LeaderID: 1,
		Members:  []domaingroup.Member{{CharID: 1, Name: "Leader", IsLeader: true}, {CharID: 2, Name: "Partner"}},
	}

	svc := NewService(&p4RelRepo{}, nil, zap.NewNop())
	svc.SetCharacterRepository(charStore)
	svc.SetFeatureRepository(featStore)
	svc.SetPhase4Repository(store)
	svc.SetGroupService(&p4Group{grp: grp})
	svc.SetTitleGranter(titles)
	svc.SetItemConsumer(items)

	mems, _, err := svc.BeginBrother(ctx, 1)
	if err != nil || len(mems) != 2 || c1.MoneyBind != 1000000 {
		t.Fatalf("BeginBrother got %v charMB=%d err=%v", mems, c1.MoneyBind, err)
	}
	mems, titleStr, _, err := svc.UpdateBrotherTitle(ctx, 1, "KimLan")
	if err != nil || titleStr != "KimLan" || len(titles.granted) != 2 || c1.Gold != 700 {
		t.Fatalf("UpdateBrotherTitle got %s titles=%v gold=%d err=%v", titleStr, titles.granted, c1.Gold, err)
	}

	if _, err := svc.AcceptStudent(ctx, 1, 2); err != nil {
		t.Fatalf("AcceptStudent err=%v", err)
	}
	if _, err := svc.DelTeacher(ctx, 2); err != nil {
		t.Fatalf("DelTeacher err=%v", err)
	}
	if _, err := svc.AcceptTeacher(ctx, 2, 1); err != nil {
		t.Fatalf("AcceptTeacher err=%v", err)
	}
	if tl, tp, err := svc.UpTeacher(ctx, 1); err != nil || tl != 2 || tp != 0 {
		t.Fatalf("UpTeacher got tl=%d tp=%d err=%v", tl, tp, err)
	}
	if _, _, err := svc.ConfirmTutor(ctx, 2); err != nil {
		t.Fatalf("ConfirmTutor err=%v", err)
	}

	card1, _, err := svc.ChangeCard(ctx, 1, [5]bool{true, false, true})
	if err != nil || card1["changeTime"] != 1 || c1.Gold != 700 {
		t.Fatalf("ChangeCard first free got %+v gold=%d err=%v", card1, c1.Gold, err)
	}
	card2, _, err := svc.ChangeCard(ctx, 1, [5]bool{false, true})
	if err != nil || card2["changeTime"] != 2 || c1.Gold != 695 {
		t.Fatalf("ChangeCard second paid got %+v gold=%d err=%v", card2, c1.Gold, err)
	}

	if code, _ := svc.SubmitInviter(ctx, 2, 1, ""); code != 5 {
		t.Fatalf("empty inviter expected code 5, got %d", code)
	}
	if code, _ := svc.SubmitInviter(ctx, 2, 1, "LowLv"); code != 2 {
		t.Fatalf("low lv inviter expected code 2, got %d", code)
	}
	if code, _ := svc.SubmitInviter(ctx, 1, 1, "Leader"); code != 3 {
		t.Fatalf("self inviter expected code 3, got %d", code)
	}
	if code, _ := svc.SubmitInviter(ctx, 2, 1, "Leader"); code != 0 {
		t.Fatalf("valid inviter expected code 0, got %d", code)
	}

	_, giftMsg, _ := svc.SendGiftTo(ctx, 1, strings.Repeat("a", 40), "10")
	if !strings.Contains(giftMsg, "không hợp lệ") {
		t.Fatalf("expected oversized name rejected, got %q", giftMsg)
	}
	if found, err := svc.SearchForGift(ctx, 1); err != nil || found {
		t.Fatalf("SearchForGift got %v err=%v", found, err)
	}
	if entries, ok, err := svc.VoteForShowTime(ctx, 1, 2, 3, showTimeItem1); err != nil || !ok || len(entries) != 1 {
		t.Fatalf("VoteForShowTime got %+v ok=%v err=%v", entries, ok, err)
	}
	if _, err := svc.GuwushiqiByDefencer(ctx, 1, 1); err != nil || c1.Gold != 685 {
		t.Fatalf("GuwushiqiByDefencer gold=%d err=%v", c1.Gold, err)
	}
	if err := svc.UpdateDefencerMobai(ctx, 1, 2, 99); err != nil {
		t.Fatalf("UpdateDefencerMobai err=%v", err)
	}
}
