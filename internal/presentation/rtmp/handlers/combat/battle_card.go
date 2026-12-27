// Extra fields of onBattleStart for battles with their own round limit: the H5 client paints a round card from them.
package combat

import combatdomain "mcgame-server/internal/domain/combat"

func withBattleCard(battle *combatdomain.Battle, data map[string]interface{}) map[string]interface{} {
	rules := battle.Rules()
	if rules == nil || rules.Card == nil {
		return data
	}
	data["type"] = rules.Card.Type
	data["stage"] = rules.Card.Stage
	data["floor"] = rules.Card.Floor
	data["maxRound"] = rules.RoundLimit()
	if rules.WinTo > 0 {
		data["from"] = rules.WinFrom
		data["to"] = rules.WinTo
	}
	return data
}
