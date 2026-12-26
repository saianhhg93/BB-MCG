// Panel view of the two general debuff rates.
//
// Neither the Flash client nor the H5 bundle has a field for finalDebuffResiRate (prop 58, Kháng Debuff) or
// finalDebuffSuccRate (prop 32, Debuff Chính Xác). Both only draw one resistance row and one accuracy row per control
// type, so a general rate is added to its six rows here. This runs on outgoing payloads only: the stored rows keep
// their own values and combat reads the general rates by themselves, so nothing counts twice.
package stats

const (
	KeyDebuffResist   = "finalDebuffResiRate"
	KeyDebuffAccuracy = "finalDebuffSuccRate"
)

var (
	DebuffResistRows = []string{
		"finalResiDizzy", "finalResiConfusion", "finalResiSleep", "finalResiPoison", "finalResiLight", "finalResiRage",
	}
	DebuffAccuracyRows = []string{
		"finalDizzy", "finalConfusion", "finalSleep", "finalPoison", "finalRage", "finalLight",
	}
)

func ShowDebuffRates(payload map[string]interface{}, number func(interface{}) float64) {
	addToRows(payload, DebuffResistRows, number(payload[KeyDebuffResist]), number)
	addToRows(payload, DebuffAccuracyRows, number(payload[KeyDebuffAccuracy]), number)
}

func addToRows(payload map[string]interface{}, rows []string, rate float64, number func(interface{}) float64) {
	if rate == 0 {
		return
	}
	for _, row := range rows {
		payload[row] = number(payload[row]) + rate
	}
}

func WholeOrFloat(value float64) interface{} {
	if whole := int(value); float64(whole) == value {
		return whole
	}
	return value
}
