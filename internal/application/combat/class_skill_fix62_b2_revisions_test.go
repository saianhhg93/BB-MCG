// FIX_62 Batch 2 revision tests: verifies R1 exact per-level DB values (all 10 levels + BuffRate/BuffRound)
// and R3 LearnedSkillIDs loading through real PvE/group/PvP battle creation paths.
package combat

import (
	"context"
	"fmt"
	"math"
	"testing"

	"go.uber.org/zap/zaptest"

	domaincharacter "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/testsupport/memrepo"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestFIX62B2_R1_AllLevelsExactFromDB(t *testing.T) {
	var rows []string
	addRow := func(id int, rate float64, round int) {
		rows = append(rows, fmt.Sprintf(`{"id":%d,"name":"S%d","type":1,"targetType":4,"useMp":10,"buff_rate":%.0f,"buff_round":%d}`, id, id, rate, round))
	}

	lacIDs := [10]int{2002, 2003, 2004, 2005, 2006, 2007, 2008, 2009, 2011, 2010}
	lacMult := [10]float64{0.55, 0.65, 0.75, 0.90, 1.05, 1.20, 1.35, 1.55, 1.75, 1.95}
	lacSpirit := [10]float64{0.60, 0.70, 0.90, 1.10, 1.40, 1.80, 2.30, 2.90, 3.60, 4.20}
	for i, id := range lacIDs {
		addRow(id, 36+float64(i)*3, 2+i/5)
	}

	tuIDs := [10]int{2652, 2023, 2024, 2025, 2026, 2027, 2028, 2029, 2030, 2031}
	tuMult := [10]float64{0.35, 0.40, 0.45, 0.55, 0.32, 0.38, 0.45, 0.55, 0.40, 0.48}
	for i, id := range tuIDs {
		addRow(id, 36+float64(i)*3, 2+i/5)
		addRow(20101+i, 72+float64(i)*2, 1+i/5)
	}

	phanLucAgi := [10]float64{1.0, 1.1, 1.2, 1.3, 1.4, 1.52, 1.64, 1.76, 1.88, 2.0}
	for i := 0; i < 10; i++ {
		addRow(2114+i, 0, 0)
	}

	poisonMult := [10]float64{1.10, 1.20, 1.30, 1.45, 1.60, 1.75, 1.90, 2.10, 2.30, 2.50}
	for i := 0; i < 10; i++ {
		addRow(2144+i, 57+float64(i)*4, 4)
		addRow(50301+i, 57+float64(i)*4, 4)
	}

	breakMult := [10]float64{1.20, 1.30, 1.40, 1.60, 1.80, 2.00, 2.30, 2.60, 2.90, 3.20}
	breakDef := [10]float64{-10, -13, -16, -19, -22, -28, -34, -43, -52, -61}
	for i := 0; i < 10; i++ {
		addRow(2195+i, 100, 4)
		addRow(50501+i, 100, 4)
	}

	huyetIDs := [10]int{2258, 2256, 2257, 2259, 2260, 2261, 2262, 2263, 2264, 2265}
	huyetSteal := [10]float64{10, 12, 14, 18, 22, 28, 34, 42, 50, 58}
	for i, id := range huyetIDs {
		addRow(id, 0, 0)
		addRow(60401+i, 0, 0)
	}

	ngungHit := [10]int{-10, -12, -14, -17, -20, -24, -28, -33, -38, -43}
	ngungPen := [10]float64{5, 6, 7, 9, 11, 14, 17, 21, 25, 29}
	for i := 0; i < 10; i++ {
		addRow(2267+i, 0, 0)
	}

	hotMult := [10]float64{0.60, 0.70, 0.80, 0.90, 1.05, 1.20, 1.35, 1.50, 1.65, 1.80}
	for i := 0; i < 10; i++ {
		addRow(1923+i, 100, 4)
		addRow(30401+i, 100, 4)
	}

	khaiSonUpMult := [10]float64{1.35, 1.45, 1.55, 1.75, 1.95, 2.10, 2.30, 2.50, 2.75, 3.00}
	for i := 0; i < 10; i++ {
		addRow(10101+i, 0, 0)
	}

	tauntRed := [10]float64{4, 6, 8, 10, 10, 12, 14, 16, 16, 18}
	hpBoost := [10]float64{4, 6, 8, 10, 13, 16, 19, 22, 26, 30}
	saintRes := [10]float64{3, 5, 7, 7, 9, 11, 11, 13, 15, 15}
	saintRounds := [10]int{4, 4, 4, 4, 5, 5, 5, 6, 6, 6}
	revengePct := [10]float64{5, 10, 15, 20, 25, 15, 18, 21, 24, 27}
	revengeRounds := [10]int{2, 2, 2, 2, 2, 3, 3, 3, 3, 3}
	defRounds := [10]int{3, 3, 3, 4, 4, 4, 5, 5, 5, 5}
	bombRounds := [10]int{3, 3, 3, 3, 4, 4, 4, 5, 5, 5}
	lacPhuRounds := [10]int{2, 2, 2, 2, 3, 3, 3, 3, 4, 4}
	for i := 0; i < 10; i++ {
		addRow(6047+i, 80, 1)
		addRow(6077+i, 100, 5)
		addRow(6097+i, 100, saintRounds[i])
		addRow(6127+i, 100, revengeRounds[i])
		addRow(1778+i, 100, defRounds[i])
		addRow(6057+i, 100, bombRounds[i])
		addRow(6117+i, 80, lacPhuRounds[i])
	}
	addRow(1749, 0, 0)
	addRow(6137, 36, 1)
	addRow(6146, 90, 1)
	addRow(20201, 44, 1)

	mgr := memrepo.GameData(t, map[string][]string{"TBL_SKILL": rows})
	adapter := NewGamedataSkillAdapter(mgr)

	for i := 0; i < 10; i++ {
		p := adapter.GetSkillInfo(lacIDs[i]).Class
		if !almostEqual(p.DamageMult, lacMult[i]) || !almostEqual(p.Buff.TickSpiritMult, -lacSpirit[i]) {
			t.Fatalf("Lạc Kích lv%d (%d): mult=%.2f spirit=%.2f, want %.2f/%.2f", i+1, lacIDs[i], p.DamageMult, p.Buff.TickSpiritMult, lacMult[i], -lacSpirit[i])
		}
		if p.BuffRate != 36+float64(i)*3 || p.BuffRounds != 2+i/5 {
			t.Fatalf("Lạc Kích lv%d BuffRate/Rounds = %.0f/%d", i+1, p.BuffRate, p.BuffRounds)
		}

		for _, id := range []int{tuIDs[i], 20101 + i} {
			tp := adapter.GetSkillInfo(id).Class
			if !almostEqual(tp.DamageMult, tuMult[i]) {
				t.Fatalf("Tứ Diện Sở Ca lv%d (%d): mult=%.2f, want %.2f", i+1, id, tp.DamageMult, tuMult[i])
			}
		}

		if got := adapter.GetSkillInfo(2114 + i).Class.AgilityDamageMult; !almostEqual(got, phanLucAgi[i]) {
			t.Fatalf("Phấn Lực lv%d AgilityDamageMult=%.2f, want %.2f", i+1, got, phanLucAgi[i])
		}

		for _, id := range []int{2144 + i, 50301 + i} {
			pp := adapter.GetSkillInfo(id).Class
			if !almostEqual(pp.DamageMult, poisonMult[i]) || !almostEqual(pp.BuffRate, 57+float64(i)*4) {
				t.Fatalf("Thối Độc lv%d (%d): mult=%.2f rate=%.0f", i+1, id, pp.DamageMult, pp.BuffRate)
			}
		}

		for _, id := range []int{2195 + i, 50501 + i} {
			bp := adapter.GetSkillInfo(id).Class
			if !almostEqual(bp.DamageMult, breakMult[i]) || !almostEqual(bp.Buff.Props[0].Value, breakDef[i]) || !almostEqual(bp.Buff.Props[1].Value, breakDef[i]) {
				t.Fatalf("Phá Giáp lv%d (%d): mult=%.2f def=%.0f", i+1, id, bp.DamageMult, bp.Buff.Props[0].Value)
			}
		}

		for _, id := range []int{huyetIDs[i], 60401 + i} {
			if got := adapter.GetSkillInfo(id).Class.LifestealPct; !almostEqual(got, huyetSteal[i]) {
				t.Fatalf("Huyết Mê lv%d (%d): lifesteal=%.0f, want %.0f", i+1, id, got, huyetSteal[i])
			}
		}

		np := adapter.GetSkillInfo(2267 + i).Class
		if np.HitDelta != ngungHit[i] || !almostEqual(np.PenetrationDelta, ngungPen[i]) {
			t.Fatalf("Ngưng Khí lv%d: hit=%d pen=%.0f, want %d/%.0f", i+1, np.HitDelta, np.PenetrationDelta, ngungHit[i], ngungPen[i])
		}

		for _, id := range []int{1923 + i, 30401 + i} {
			if got := adapter.GetSkillInfo(id).Class.Buff.TickMagicMult; !almostEqual(got, hotMult[i]) {
				t.Fatalf("Quang Minh HoT lv%d (%d): %.2f, want %.2f", i+1, id, got, hotMult[i])
			}
		}

		if got := adapter.GetSkillInfo(10101 + i).Class.DamageMult; !almostEqual(got, khaiSonUpMult[i]) {
			t.Fatalf("Khai Sơn! lv%d: %.2f, want %.2f", i+1, got, khaiSonUpMult[i])
		}

		tp := adapter.GetSkillInfo(6047 + i).Class
		if !almostEqual(tp.Buff.DamageDealtPct, -tauntRed[i]) || len(tp.Buff.Props) != 0 {
			t.Fatalf("Khiêu Khích lv%d: DamageDealtPct=%.0f props=%v, want -%.0f and empty props", i+1, tp.Buff.DamageDealtPct, tp.Buff.Props, tauntRed[i])
		}

		if got := adapter.GetSkillInfo(6077 + i).Class.Buff.Props[0].Value; !almostEqual(got, hpBoost[i]) {
			t.Fatalf("Sinh Mệnh Chúc Phúc lv%d: %.0f, want %.0f", i+1, got, hpBoost[i])
		}

		sp := adapter.GetSkillInfo(6097 + i).Class
		if !almostEqual(sp.Buff.Props[0].Value, saintRes[i]) || sp.BuffRounds != saintRounds[i] {
			t.Fatalf("Linh Hồn Võ Thánh lv%d: res=%.0f rounds=%d, want %.0f/%d", i+1, sp.Buff.Props[0].Value, sp.BuffRounds, saintRes[i], saintRounds[i])
		}

		rp := adapter.GetSkillInfo(6127 + i).Class
		if !almostEqual(rp.Buff.StackingDamageDealtPct, revengePct[i]) || rp.BuffRounds != revengeRounds[i] {
			t.Fatalf("Phục Thù lv%d: pct=%.0f rounds=%d, want %.0f/%d", i+1, rp.Buff.StackingDamageDealtPct, rp.BuffRounds, revengePct[i], revengeRounds[i])
		}

		if got := adapter.GetSkillInfo(1778 + i).Class.BuffRounds; got != defRounds[i] {
			t.Fatalf("Phòng Ngự lv%d rounds=%d, want %d", i+1, got, defRounds[i])
		}
		if got := adapter.GetSkillInfo(6057 + i).Class.BuffRounds; got != bombRounds[i] {
			t.Fatalf("Ôm Bom lv%d rounds=%d, want %d", i+1, got, bombRounds[i])
		}
		if got := adapter.GetSkillInfo(6117 + i).Class.BuffRounds; got != lacPhuRounds[i] {
			t.Fatalf("Lạc Phù lv%d rounds=%d, want %d", i+1, got, lacPhuRounds[i])
		}
	}

	if got := adapter.GetSkillInfo(1749).Class.MaxAttackCapMult; !almostEqual(got, 1.62) {
		t.Fatalf("Xung Kích 1749 MaxAttackCapMult=%.2f, want 1.62", got)
	}
	if got := adapter.GetSkillInfo(6137).Class.RandomStrikeChance; !almostEqual(got, 36) {
		t.Fatalf("Nhất Kích 6137 RandomStrikeChance=%.0f, want 36", got)
	}
	if got := adapter.GetSkillInfo(6146).Class.RandomStrikeChance; !almostEqual(got, 90) {
		t.Fatalf("Nhất Kích 6146 RandomStrikeChance=%.0f, want 90", got)
	}
	if got := adapter.GetSkillInfo(20201).Class; !almostEqual(got.BuffRate, 44) || got.BuffRounds != 1 {
		t.Fatalf("Thôi Miên Khúc! 20201 must honor DB BuffRate/BuffRound (44/1), got %.0f/%d", got.BuffRate, got.BuffRounds)
	}
}

type stubSkillRepo struct {
	skillsByChar map[int64][]*domainskill.CharacterSkill
}

func (r *stubSkillRepo) FindByID(context.Context, int64) (*domainskill.CharacterSkill, error) {
	return nil, nil
}
func (r *stubSkillRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainskill.CharacterSkill, error) {
	return r.skillsByChar[charID], nil
}
func (r *stubSkillRepo) FindByCharacterAndSkill(context.Context, int64, int) (*domainskill.CharacterSkill, error) {
	return nil, nil
}
func (r *stubSkillRepo) FindBySlot(context.Context, int64, int) (*domainskill.CharacterSkill, error) {
	return nil, nil
}
func (r *stubSkillRepo) Create(context.Context, *domainskill.CharacterSkill) error { return nil }
func (r *stubSkillRepo) Update(context.Context, *domainskill.CharacterSkill) error { return nil }
func (r *stubSkillRepo) Delete(context.Context, int64) error                       { return nil }
func (r *stubSkillRepo) UpdateSlot(context.Context, int64, *int) error             { return nil }
func (r *stubSkillRepo) UpdateCooldown(context.Context, int64, *string) error      { return nil }
func (r *stubSkillRepo) HasSkill(context.Context, int64, int) (bool, error)        { return false, nil }

type multiCharRepo struct {
	testCharacterRepo
	chars map[int64]*domaincharacter.Character
}

func (r *multiCharRepo) FindByID(_ context.Context, id int64) (*domaincharacter.Character, error) {
	if c, ok := r.chars[id]; ok {
		return c, nil
	}
	return nil, fmt.Errorf("char %d not found", id)
}

func TestFIX62B2_R3_LearnedSkillIDsPopulatedViaRealBattleCreation(t *testing.T) {
	chars := &multiCharRepo{
		chars: map[int64]*domaincharacter.Character{
			1: {ID: 1, Name: "Hunter1", ClassID: 5, Level: 50, Strength: 100, Agility: 500, Stamina: 500, Spirit: 200, MaxHP: 20000, CurrentHP: 20000, MaxMP: 5000, CurrentMP: 5000, Attack: 300},
			2: {ID: 2, Name: "Hunter2", ClassID: 5, Level: 50, Strength: 100, Agility: 500, Stamina: 500, Spirit: 200, MaxHP: 20000, CurrentHP: 20000, MaxMP: 5000, CurrentMP: 5000, Attack: 300},
		},
	}
	skillsRepo := &stubSkillRepo{
		skillsByChar: map[int64][]*domainskill.CharacterSkill{
			1: {{CharacterID: 1, SkillID: 2195, Level: 1}, {CharacterID: 1, SkillID: 6146, Level: 10}},
			2: {{CharacterID: 2, SkillID: 2144, Level: 1}, {CharacterID: 2, SkillID: 6146, Level: 10}},
		},
	}
	gm := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":2195,"name":"Phá Giáp Kích","type":1,"targetType":4,"useMp":10,"buffId":141,"buff_rate":100,"buff_round":4}`,
			`{"id":2144,"name":"Thối Độc Chi Đinh","type":2,"targetType":4,"useMp":10,"buffId":682,"buff_rate":57,"buff_round":4}`,
			`{"id":6146,"name":"Nhất Kích Phản Chiến","type":6,"targetType":15,"useMp":10,"buffId":2630,"buff_rate":100,"buff_round":1}`,
		},
	})
	svc := NewService(newTestBattleRepo(), nil, skillsRepo, chars, nil, &testPetRepo{}, zaptest.NewLogger(t))
	svc.SetGameDataManager(gm)

	pve, err := svc.StartPVEBattleWithRoster(context.Background(), []int64{1, 2}, 10, 0, []NPCTemplateData{{ID: 99, Name: "Boar", Level: 50, Life: 5000}}, true)
	if err != nil {
		t.Fatalf("StartPVEBattleWithRoster error = %v", err)
	}
	p1 := pve.GetParticipant("1")
	p2 := pve.GetParticipant("2")
	if len(p1.LearnedSkillIDs) != 2 || len(p2.LearnedSkillIDs) != 2 {
		t.Fatalf("expected LearnedSkillIDs populated on group PvE chars, got p1=%v p2=%v", p1.LearnedSkillIDs, p2.LearnedSkillIDs)
	}

	pvpSvc := NewService(newTestBattleRepo(), nil, skillsRepo, chars, nil, &testPetRepo{}, zaptest.NewLogger(t))
	pvpSvc.SetGameDataManager(gm)
	pvp, err := pvpSvc.StartPVPBattle(context.Background(), 1, 2, 10, 0)
	if err != nil {
		t.Fatalf("StartPVPBattle error = %v", err)
	}
	if len(pvp.GetParticipant("1").LearnedSkillIDs) != 2 || len(pvp.GetParticipant("2").LearnedSkillIDs) != 2 {
		t.Fatalf("expected LearnedSkillIDs populated on PvP chars")
	}

	enemy := pve.GetAliveParticipants(domaincombat.SideEnemy)[0]
	adapter := NewGamedataSkillAdapter(gm)
	tp := domaincombat.NewTurnProcessor(pve, adapter)
	tp.SetCommand(&domaincombat.BattleCommand{ActorID: p1.ID, TargetID: enemy.ID, ActionType: domaincombat.ClientActionSkill, SkillID: 6146})
	res := tp.ProcessRound()
	usedLearned := false
	for _, a := range res.Actions {
		if a.SkillID == 2195 {
			usedLearned = true
			break
		}
	}
	if !usedLearned {
		t.Fatalf("expected Nhất Kích Phản Chiến (6146) to cast learned skill 2195 via real battle setup")
	}
}
