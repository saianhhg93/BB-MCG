// lottoBlueMsg payloads. Both clients read table, template, quality and count fields from an object
// (one callback per reward) and look the reward name up themselves; a plain string raises
// ReferenceError #1069 in Flash.
package lotto

import "strconv"

const (
	tableCreature = 12
	tableEquip    = 19
	tableItem     = 29
)

func BlueMsgPayloads(drawn []LottoEntry) []map[string]any {
	payloads := make([]map[string]any, 0, len(drawn))
	for _, entry := range drawn {
		table, _ := strconv.Atoi(entry.Ti)
		template, _ := strconv.Atoi(entry.Ii)
		if template <= 0 || (table != tableCreature && table != tableEquip && table != tableItem) {
			continue
		}
		quality, _ := strconv.ParseFloat(entry.Q, 64)
		quality = max(quality, 0)
		payload := map[string]any{
			"ti": table,
			"ii": template,
			"q":  quality,
			"n":  max(entry.N, 1),
			"cl": 0,
		}
		if table == tableEquip {
			payload["cl"] = min((int(quality)+4)/5, 5)
		}
		payloads = append(payloads, payload)
	}
	return payloads
}
