// Computes the end-marker type flag for battle playback so only StarInstance victories open the summary panel.
package combat

func (b *Battle) EndMarkerType(result int) int {
	if b != nil && b.BattleType == BattleTypeStarInstance && result == 1 {
		return 1
	}
	return 0
}
