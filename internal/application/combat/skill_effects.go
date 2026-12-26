// Applies FIX_74 effectmap visuals and per-field DB overrides onto combat skill templates.
// Passive skills (kind == 2) receive no visual effects.
package combat

import (
	"mcgame-server/internal/application/combat/effectmap"
	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/domain/skill"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func applySkillEffects(st *skill.SkillTemplate, tpl *gamedatamodels.SkillTemplate) {
	if st == nil || tpl == nil {
		return
	}
	if int(tpl.Kind) == 2 {
		st.FrontEffID = 0
		st.AttackEffID = 0
		st.SkillEffID = 0
		st.BulletID = 0
		st.GlobalEffID = 0
		st.GlobalEffMS = 0
		return
	}
	mapped := effectmap.Resolve(effectmap.Input{
		CodeName:   tpl.CodeName,
		Type:       int(tpl.Type),
		Element:    int(tpl.Element),
		TargetType: int(tpl.TargetType),
		TargetNum:  int(tpl.TargetNum),
	})
	st.FrontEffID = resolveEffectField(int(tpl.FrontEffID), mapped.Front)
	st.AttackEffID = int(tpl.AttackEffID)
	st.SkillEffID = resolveEffectField(int(tpl.SkillEffID), mapped.Hit)
	st.BulletID = resolveEffectField(int(tpl.BulletID), mapped.Bullet)
	st.GlobalEffID = mapped.Global
	st.GlobalEffMS = mapped.GlobalMS
}

func resolveEffectField(dbVal, mapped int) int {
	if dbVal > 0 {
		return dbVal
	}
	if dbVal < 0 {
		return 0
	}
	return mapped
}

func assignBuffTickEffect(spec *domaincombat.BuffSpec) {
	if spec == nil || spec.TickEffID > 0 {
		return
	}
	spec.TickEffID = effectmap.TickEffect(spec.ID, int(spec.Status))
}

func populateSkillTickEffects(info *domaincombat.SkillInfo) {
	if info == nil {
		return
	}
	if info.BuffID > 0 || info.BuffEffect != domaincombat.StatusNormal {
		info.TickEffID = effectmap.TickEffect(info.BuffID, int(info.BuffEffect))
	}
	if info.Class != nil {
		assignBuffTickEffect(info.Class.Buff)
		assignBuffTickEffect(info.Class.SelfDebuffAfter)
	}
	if info.Pet != nil {
		for _, spec := range info.Pet.Buffs {
			assignBuffTickEffect(spec)
		}
	}
	if info.Artifact != nil {
		assignBuffTickEffect(info.Artifact.Buff)
	}
	if info.TurnProc != nil {
		assignBuffTickEffect(info.TurnProc.Buff)
	}
	assignBuffTickEffect(info.CreatureDebuff)
}
