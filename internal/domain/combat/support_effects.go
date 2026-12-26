// Shared helper for FIX_74 A4 per-target support skillEff emission.
// Allies always receive skillEff even when no numeric/buff state changed;
// enemies receive skillEff only when a state change actually landed.
package combat

import "mcgame-server/internal/domain/skill"

func (tp *TurnProcessor) appendSupportStateAction(
	actions []*BattleAction,
	actor, target *Participant,
	sk *skill.SkillTemplate,
	state map[string]interface{},
) []*BattleAction {
	effID := skillImpactEffect(sk)
	ally := actor != nil && target != nil && target.Side == actor.Side
	if len(state) == 0 {
		if !ally || effID <= 0 {
			return actions
		}
		state = map[string]interface{}{"skillEff": effID}
	} else if effID > 0 {
		state["skillEff"] = effID
	}
	return append(actions, tp.stateAction(target, state))
}
