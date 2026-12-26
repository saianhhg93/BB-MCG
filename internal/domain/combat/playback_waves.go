// FIX_75 Part A wave grouping for multi-target, multi-hit skills.
// Orders segments by wave = max(HitIndex, lastWave[target]+1) so every hurt step hits
// each unit at most once and keeps every target's display HP sequence intact.
package combat

import "sort"

func matchesWaveSkillOpener(first, candidate *BattleAction) bool {
	if first == nil || candidate == nil {
		return false
	}
	if candidate.ActionType != ActionTypeSkill ||
		candidate.Round != first.Round ||
		candidate.ActorID != first.ActorID ||
		candidate.ActorPosition != first.ActorPosition ||
		candidate.SkillID != first.SkillID {
		return false
	}
	if candidate.SkillName != "" && first.SkillName != "" && candidate.SkillName != first.SkillName {
		return false
	}
	return true
}

func splitClusterIntoWaves(segments []multiTargetSkillSegment) [][]multiTargetSkillSegment {
	lastWave := make(map[string]int, len(segments))
	byWave := make(map[int][]multiTargetSkillSegment)
	for _, seg := range segments {
		if seg.opener == nil {
			continue
		}
		targetID := seg.opener.TargetID
		w := seg.opener.HitIndex
		if prev, seen := lastWave[targetID]; seen && prev+1 > w {
			w = prev + 1
		}
		lastWave[targetID] = w
		byWave[w] = append(byWave[w], seg)
	}
	keys := make([]int, 0, len(byWave))
	for k := range byWave {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	waves := make([][]multiTargetSkillSegment, 0, len(keys))
	for _, k := range keys {
		waves = append(waves, byWave[k])
	}
	return waves
}

func hasMultiTargetWave(waves [][]multiTargetSkillSegment) bool {
	for _, wave := range waves {
		if len(wave) >= 2 {
			return true
		}
	}
	return false
}

func buildWaveSkillRounds(waves [][]multiTargetSkillSegment, seenGlobal map[globalEffectKey]bool) [][]map[string]interface{} {
	merged := map[string]interface{}{}
	for _, wave := range waves {
		for _, seg := range wave {
			dto, ok := playbackDTO(seg.opener)
			if !ok {
				continue
			}
			src := cloneStateMap(dto["sSObj"])
			for _, k := range []string{"skill", "frontEff"} {
				if _, exists := merged[k]; !exists {
					if v, ok := src[k]; ok {
						merged[k] = v
					}
				}
			}
			for _, k := range []string{"uMp", "uHp", "uSp"} {
				if v, ok := src[k]; ok {
					merged[k] = v
				}
			}
		}
	}

	rounds := make([][]map[string]interface{}, 0, len(waves)*4)
	for wi, wave := range waves {
		waveRounds := buildMultiTargetSkillRounds(wave, seenGlobal)
		if len(waveRounds) > 0 && len(waveRounds[0]) > 0 {
			src := cloneStateMap(waveRounds[0][0]["sSObj"])
			if wi == 0 {
				for k, v := range merged {
					src[k] = v
				}
			} else {
				for _, k := range []string{"skill", "frontEff", "uMp", "uHp", "uSp"} {
					delete(src, k)
				}
			}
			waveRounds[0][0]["sSObj"] = src
		}
		rounds = append(rounds, waveRounds...)
	}
	return rounds
}
