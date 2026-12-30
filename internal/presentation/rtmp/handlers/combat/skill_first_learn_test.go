// FIX_107: addTrainingSkill and addMagicWeaponSkill reach the skill service and tell the client the result.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type firstLearnRepo struct {
	domainskill.Repository
	rows []*domainskill.CharacterSkill
}

func (r *firstLearnRepo) FindByCharacterID(context.Context, int64) ([]*domainskill.CharacterSkill, error) {
	return r.rows, nil
}

func (r *firstLearnRepo) FindByCharacterAndSkill(_ context.Context, _ int64, skillID int) (*domainskill.CharacterSkill, error) {
	for _, sk := range r.rows {
		if sk.SkillID == skillID {
			return sk, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *firstLearnRepo) FindBySlot(context.Context, int64, int) (*domainskill.CharacterSkill, error) {
	return nil, pkgerrors.ErrNotFound
}

func (r *firstLearnRepo) Create(_ context.Context, sk *domainskill.CharacterSkill) error {
	r.rows = append(r.rows, sk)
	return nil
}

func (r *firstLearnRepo) Update(context.Context, *domainskill.CharacterSkill) error { return nil }

type wornArtifact struct {
	repo  *firstLearnRepo
	skill int
}

func (w wornArtifact) Sync(_ context.Context, charID int64) error {
	return w.repo.Create(context.Background(), domainskill.NewCharacterSkill(charID, w.skill))
}

func newFirstLearnHandler(t *testing.T) (*Handler, *firstLearnRepo, *domainchar.Character) {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	rows := []json.RawMessage{
		json.RawMessage(`{"id":3857,"name":"Luyện","use_env":3,"level":1,"req_class":"|1|","price":100,"exp_skill":200,"code_name":"a"}`),
		json.RawMessage(`{"id":700,"name":"Thần khí","use_env":5,"level":1,"req_class":"|1|","code_name":"b"}`),
		json.RawMessage(`{"id":701,"name":"Thần khí khác","use_env":5,"level":1,"req_class":"|1|","code_name":"c"}`),
	}
	if err := gd.GetCache().LoadTable(models.TableSkill, rows); err != nil {
		t.Fatal(err)
	}
	char := &domainchar.Character{ID: 1, ClassID: 1, Level: 60, MoneyBind: 1000, Experience: 1000}
	chars := &fix40CharRepo{chars: map[int64]*domainchar.Character{1: char}}
	repo := &firstLearnRepo{}
	skills := appskill.NewService(repo, zap.NewNop())
	skills.SetCharacterRepository(chars)
	skills.SetGameDataManager(gd)
	h := fix40NewHandler(chars, &fix40ItemRepo{})
	h.logger, h.gameData, h.skillService = zap.NewNop(), gd, skills
	h.artifactSkills = wornArtifact{repo, 700}
	return h, repo, char
}

func TestAddTrainingSkill(t *testing.T) {
	h, repo, char := newFirstLearnHandler(t)
	rec := &fix40CallbackRecorder{}
	ctx := fix40NewContext(rec)
	ctx.CharacterID = "1"
	if _, err := h.AddTrainingSkill(ctx, []interface{}{float64(3857)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := fix40FindCall(rec.calls, "onSkillUpdate"); !ok || len(repo.rows) != 1 || char.MoneyBind != 900 {
		t.Fatalf("not learned: %+v, silver %d", rec.calls, char.MoneyBind)
	}
	if _, err := h.AddTrainingSkill(ctx, []interface{}{float64(700)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := fix40FindCall(rec.calls, "onRedMsg"); !ok || len(repo.rows) != 1 {
		t.Fatal("an artifact skill was learned as a training skill")
	}
}

func TestAddMagicWeaponSkill(t *testing.T) {
	h, repo, _ := newFirstLearnHandler(t)
	rec := &fix40CallbackRecorder{}
	ctx := fix40NewContext(rec)
	ctx.CharacterID = "1"
	if _, err := h.AddMagicWeaponSkill(ctx, []interface{}{float64(701), float64(2)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := fix40FindCall(rec.calls, "onRedMsg"); !ok {
		t.Fatal("a skill the worn artifact does not have was accepted")
	}
	rec.calls, repo.rows = nil, nil
	if _, err := h.AddMagicWeaponSkill(ctx, []interface{}{float64(700), float64(2)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := fix40FindCall(rec.calls, "onMWeaponSkillUpdate"); !ok || repo.rows[0].SlotPosition == nil || *repo.rows[0].SlotPosition != 2 {
		t.Fatalf("skill not placed: %+v", rec.calls)
	}
}
