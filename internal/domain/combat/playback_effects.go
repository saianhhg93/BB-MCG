// Helpers for FIX_74 playback step splitting: standalone global effect steps,
// single-target bullet/global splitting, and the shared default impact effect constant.
package combat

import "mcgame-server/internal/domain/skill"

const (
	DefaultImpactEffectID      = 2080130010008
	defaultGlobalEffectDelayMS = 500
)

type globalEffectKey struct {
	round    int
	actorID  string
	actorPos int
	skillID  int
	effID    int
	back     bool
}

func skillGlobalEffect(sk *skill.SkillTemplate) (int, int) {
	if sk == nil || sk.GlobalEffID <= 0 {
		return 0, 0
	}
	return sk.GlobalEffID, sk.GlobalEffMS
}

func skillGlobalEffectFromInfo(sk *SkillInfo) (int, int) {
	if sk == nil || sk.Template == nil {
		return 0, 0
	}
	return skillGlobalEffect(sk.Template)
}

func hasSplitPlaybackEffect(action *BattleAction) bool {
	if action == nil {
		return false
	}
	return action.BulletID > 0 || action.GlobalFrontEffID > 0 || action.GlobalBackEffID > 0
}

func collectSingleSkillEffectSegment(actions []*BattleAction, start int) (multiTargetSkillSegment, int, bool) {
	if start >= len(actions) || !hasSplitPlaybackEffect(actions[start]) {
		return multiTargetSkillSegment{}, start, false
	}

	opener := actions[start]
	segment := multiTargetSkillSegment{opener: opener}
	index := start + 1

	if index < len(actions) && isClusterHurtAction(opener, actions[index]) {
		segment.hurt = actions[index]
		index++
		if index < len(actions) && isClusterFollowAction(opener, actions[index]) {
			segment.follow = actions[index]
			index++
		}
	}

	return segment, index, true
}

func buildGlobalFrontPlaybackDTO(opener *BattleAction, seen map[globalEffectKey]bool) (map[string]interface{}, bool) {
	if opener == nil || opener.GlobalFrontEffID <= 0 {
		return nil, false
	}
	key := globalEffectKey{
		round:    opener.Round,
		actorID:  opener.ActorID,
		actorPos: opener.ActorPosition,
		skillID:  opener.SkillID,
		effID:    opener.GlobalFrontEffID,
		back:     false,
	}
	if seen != nil {
		if seen[key] {
			return nil, false
		}
		seen[key] = true
	}
	delayMS := opener.GlobalEffMS
	if delayMS <= 0 {
		delayMS = defaultGlobalEffectDelayMS
	}
	return map[string]interface{}{
		"sid":   opener.ActorPosition,
		"tid":   opener.ActorPosition,
		"bid":   11500,
		"sSObj": map[string]interface{}{"gfe": opener.GlobalFrontEffID},
		"tSObj": map[string]interface{}{},
		"delay": delayMS,
	}, true
}

func buildGlobalBackPlaybackDTO(opener *BattleAction, seen map[globalEffectKey]bool) (map[string]interface{}, bool) {
	if opener == nil || opener.GlobalBackEffID <= 0 {
		return nil, false
	}
	key := globalEffectKey{
		round:    opener.Round,
		actorID:  opener.ActorID,
		actorPos: opener.ActorPosition,
		skillID:  opener.SkillID,
		effID:    opener.GlobalBackEffID,
		back:     true,
	}
	if seen != nil {
		if seen[key] {
			return nil, false
		}
		seen[key] = true
	}
	delayMS := opener.GlobalEffMS
	if delayMS <= 0 {
		delayMS = defaultGlobalEffectDelayMS
	}
	return map[string]interface{}{
		"sid":   opener.ActorPosition,
		"tid":   opener.ActorPosition,
		"bid":   11500,
		"sSObj": map[string]interface{}{"gbe": opener.GlobalBackEffID},
		"tSObj": map[string]interface{}{},
		"delay": delayMS,
	}, true
}

func stripStandaloneEffectFields(dto map[string]interface{}) {
	for _, side := range []string{"sSObj", "tSObj"} {
		state := cloneStateMap(dto[side])
		delete(state, "bullet")
		delete(state, "gfe")
		delete(state, "gbe")
		dto[side] = state
	}
}
