// FIX_118 Part C tests: addTrainingSkill and skillLearnByClient are registered on the real dispatcher and persist on Flash and H5.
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
	infracache "mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix118TrainingCharRepo struct {
	char *domainchar.Character
}

func (r *fix118TrainingCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char.Clone(), nil
}

func (r *fix118TrainingCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c.Clone()
	return nil
}

type fix118TrainingTransport struct {
	kind  string
	calls []string
}

func (t *fix118TrainingTransport) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	t.calls = append(t.calls, method)
	return nil
}

func (t *fix118TrainingTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *fix118TrainingTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix118TrainingTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix118TrainingTransport) Kind() string                                          { return t.kind }
func (t *fix118TrainingTransport) Close() error                                          { return nil }

func TestFIX118_TrainingSkillDispatcherFlashAndH5(t *testing.T) {
	for _, proto := range []string{"rtmp", "ws"} {
		t.Run(proto, func(t *testing.T) {
			ctx := context.Background()
			mgr := gamedata.NewManager(nil, zap.NewNop())
			rows := []json.RawMessage{
				json.RawMessage(`{"id":3857,"name":"Luyện Sinh Mệnh Sơ Cấp","code_name":"SKILL493201","level":1,"req_level":45,"req_class":"|1|2|3|4|5|6|","use_env":3,"kind":2,"type":11,"price":14000,"exp_skill":400000}`),
				json.RawMessage(`{"id":3873,"name":"Luyện Sinh Mệnh Sơ Cấp","code_name":"SKILL493201","level":2,"req_level":60,"req_class":"|1|2|3|4|5|6|","use_env":3,"kind":2,"type":11,"price":18000,"exp_skill":500000}`),
			}
			if err := mgr.GetCache().LoadTable(models.TableSkill, rows); err != nil {
				t.Fatalf("LoadTable: %v", err)
			}

			char := &domainchar.Character{
				ID: 1, Name: "Trainee", ClassID: 1, Level: 70,
				MoneyBind: 100000, Experience: 2000000,
			}
			charRepo := &fix118TrainingCharRepo{char: char}
			baseSkillRepo := memrepo.NewSkills(1)
			cache := infracache.NewPlayerCache(nil, nil, baseSkillRepo, nil, nil, nil, zap.NewNop())
			skillRepo := infracache.NewCachedSkillRepository(cache, baseSkillRepo)
			skillSvc := appskill.NewService(skillRepo, zap.NewNop())
			skillSvc.SetGameDataManager(mgr)
			skillSvc.SetCharacterRepository(charRepo)

			h := &Handler{
				logger:       zap.NewNop(),
				skillService: skillSvc,
				gameData:     mgr,
			}
			dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
			h.RegisterHandlers(dispatcher)

			conn := rtmp.NewConnection(1, nil, dispatcher, zap.NewNop())
			conn.SetCharacter("1")
			tr := &fix118TrainingTransport{kind: proto}
			conn.SetTransport(tr)

			if _, err := dispatcher.Dispatch(conn, "addTrainingSkill", []interface{}{float64(3857)}); err != nil {
				t.Fatalf("addTrainingSkill dispatch err = %v", err)
			}
			if charRepo.char.MoneyBind != 86000 || charRepo.char.Experience != 1600000 {
				t.Fatalf("after Lv1: money=%d exp=%d, want 86000 / 1600000", charRepo.char.MoneyBind, charRepo.char.Experience)
			}

			if _, err := dispatcher.Dispatch(conn, "skillLearnByClient", []interface{}{float64(3873)}); err != nil {
				t.Fatalf("skillLearnByClient dispatch err = %v", err)
			}
			if charRepo.char.MoneyBind != 68000 || charRepo.char.Experience != 1100000 {
				t.Fatalf("after Lv2: money=%d exp=%d, want 68000 / 1100000", charRepo.char.MoneyBind, charRepo.char.Experience)
			}

			if err := cache.SaveAndEvict(ctx, 1); err != nil {
				t.Fatalf("SaveAndEvict err = %v", err)
			}
			reloaded, err := skillRepo.FindByCharacterID(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			if len(reloaded) != 1 || reloaded[0].SkillID != 3873 || reloaded[0].Level != 2 {
				t.Fatalf("after reload got %+v, want single Lv2 skill 3873", reloaded)
			}
			_ = domainskill.CharacterSkill{}
		})
	}
}
