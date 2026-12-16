// Unit tests for FIX_16 pet innate skill seeding from creature handbook and creature skills.
package pet

import (
	"context"
	"encoding/json"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type fix16PetRepo struct {
	nextID int64
	pets   map[int64]*domainpet.Pet
}

func newFix16PetRepo() *fix16PetRepo {
	return &fix16PetRepo{
		nextID: 1,
		pets:   make(map[int64]*domainpet.Pet),
	}
}

func (r *fix16PetRepo) Save(ctx context.Context, p *domainpet.Pet) error {
	if p.ID == 0 {
		p.ID = r.nextID
		r.nextID++
	}
	r.pets[p.ID] = p
	return nil
}

func (r *fix16PetRepo) FindByID(ctx context.Context, id int64) (*domainpet.Pet, error) {
	return r.pets[id], nil
}

func (r *fix16PetRepo) FindByCharacterID(ctx context.Context, characterID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == characterID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *fix16PetRepo) FindFollowingPet(ctx context.Context, characterID int64) (*domainpet.Pet, error) {
	for _, p := range r.pets {
		if p.CharacterID == characterID && p.IsFollowing {
			return p, nil
		}
	}
	return nil, nil
}

func (r *fix16PetRepo) Delete(ctx context.Context, id int64) error {
	delete(r.pets, id)
	return nil
}

func (r *fix16PetRepo) Count(ctx context.Context, characterID int64) (int, error) {
	n := 0
	for _, p := range r.pets {
		if p.CharacterID == characterID {
			n++
		}
	}
	return n, nil
}

func (r *fix16PetRepo) UpdateFollowState(ctx context.Context, petID int64, isFollowing bool) error {
	if p, ok := r.pets[petID]; ok {
		p.IsFollowing = isFollowing
	}
	return nil
}

func (r *fix16PetRepo) ClearFollowing(ctx context.Context, characterID int64) error {
	for _, p := range r.pets {
		if p.CharacterID == characterID {
			p.IsFollowing = false
		}
	}
	return nil
}

func newFix16PetGameData(t *testing.T) *gamedata.Manager {
	t.Helper()

	manager := gamedata.NewManager(nil, zap.NewNop())
	cache := manager.GetCache()

	load := func(table string, rows ...string) {
		t.Helper()
		records := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			records = append(records, json.RawMessage(row))
		}
		if err := cache.LoadTable(table, records); err != nil {
			t.Fatalf("LoadTable(%s) error = %v", table, err)
		}
	}

	load(models.TableCreature,
		`{"id":2290,"name":"Bạch Hổ Cuồng Nộ","apt_strength":2000,"apt_agility":1500,"apt_stamina":1800,"apt_intelligence":1200,"apt_energy":1200,"grow_base":2,"element":1,"q_level":4}`,
		`{"id":2292,"name":"Lôi Lân Ảnh","apt_strength":2000,"apt_agility":1600,"apt_stamina":1900,"apt_intelligence":1200,"apt_energy":1200,"grow_base":2,"element":2,"q_level":4}`,
		`{"id":2331,"name":"Kim Lan Tinh Trạch","apt_strength":2100,"apt_agility":1600,"apt_stamina":2000,"apt_intelligence":1400,"apt_energy":1400,"grow_base":2,"element":3,"q_level":4}`,
	)
	load(models.TableCreatureHandbook,
		`{"id":91,"relate_id":2290,"name":"Bạch Hổ Cuồng Nộ","skill_id1":7017,"skill_id2":7026,"skill_id3":7029,"skill_id4":7032}`,
		`{"id":92,"relate_id":2292,"name":"Lôi Lân Ảnh","skill_id1":7038,"skill_id2":7047,"skill_id3":7050,"skill_id4":0}`,
		`{"id":93,"relate_id":2331,"name":"Kim Lan Tinh Trạch","skill_id1":7059,"skill_id2":7074,"skill_id3":7065,"skill_id4":0}`,
	)
	load(models.TableCreatureSkill,
		`{"id":1,"cid":2290,"sid":7026}`,
		`{"id":2,"cid":2290,"sid":7029}`,
		`{"id":3,"cid":2292,"sid":7047}`,
		`{"id":4,"cid":2292,"sid":7050}`,
		`{"id":5,"cid":2331,"sid":7074}`,
		`{"id":6,"cid":2331,"sid":7065}`,
	)
	load(models.TableSkill,
		`{"id":7017,"name":"Thú Vương Đột Kích","kind":1,"type":1,"buff_id":0}`,
		`{"id":7026,"name":"Hổ Khiếu Sơn Lâm","kind":1,"type":1,"buff_id":0}`,
		`{"id":7029,"name":"Chiến Đấu Máu Lửa","kind":2,"type":6,"buff_id":0}`,
		`{"id":7032,"name":"Đột Kích Bí Mật","kind":2,"type":6,"buff_id":0}`,
		`{"id":7038,"name":"Lôi Đình Thần Phạt","kind":1,"type":1,"buff_id":0}`,
		`{"id":7047,"name":"Sức Mạnh Phán Quyết","kind":2,"type":6,"buff_id":80130}`,
		`{"id":7050,"name":"Huyết Mạch Kỳ Lân","kind":2,"type":6,"buff_id":0}`,
		`{"id":7059,"name":"Thông Hiểu Vạn Vật","kind":1,"type":6,"buff_id":0}`,
		`{"id":7065,"name":"Tường Thụy Tịch Tà","kind":2,"type":6,"buff_id":0}`,
		`{"id":7074,"name":"Phá Vọng","kind":1,"type":6,"buff_id":0}`,
	)
	load(models.TableBuff,
		`{"id":80130,"percent_flag":0,"prop1":1,"prop_num1":250}`,
	)

	return manager
}

func TestFix16_ContractPet_SeedsInnateHandbookAndCreatureSkills(t *testing.T) {
	ctx := context.Background()
	repo := newFix16PetRepo()
	gm := newFix16PetGameData(t)
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gm)

	if hb := gm.GetCreatureHandbookByCreatureID(2292); hb == nil || int(hb.SkillId1) != 7038 {
		t.Fatalf("expected handbook for 2292 with skill_id1=7038, got %+v", hb)
	}

	cases := []struct {
		tid  int
		want [4]int
	}{
		{tid: 2292, want: [4]int{7038, 7047, 7050, 0}},
		{tid: 2290, want: [4]int{7017, 7026, 7029, 7032}},
		{tid: 2331, want: [4]int{7059, 7074, 7065, 0}},
	}

	for _, tc := range cases {
		p, err := svc.ContractPet(ctx, 1, tc.tid)
		if err != nil {
			t.Fatalf("ContractPet(%d) error = %v", tc.tid, err)
		}
		got := [4]int{
			intProp(p.Property["skill1"]),
			intProp(p.Property["skill2"]),
			intProp(p.Property["skill3"]),
			intProp(p.Property["skill4"]),
		}
		if got != tc.want {
			t.Fatalf("tid=%d skills=%v, want %v", tc.tid, got, tc.want)
		}
		if p.MaxHP <= 0 || p.CurrentHP != p.MaxHP {
			t.Fatalf("tid=%d expected CurrentHP==MaxHP (%d), got %d", tc.tid, p.MaxHP, p.CurrentHP)
		}
		if p.MaxMP <= 0 || p.CurrentMP != p.MaxMP {
			t.Fatalf("tid=%d expected CurrentMP==MaxMP (%d), got %d", tc.tid, p.MaxMP, p.CurrentMP)
		}
	}
}

func intProp(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}
