// GM send support for wings: rolls the same fixed stats a gift box would, scaled by wing advance level.
package adminhttp

import (
	"fmt"
	"math/rand"

	appwing "mcgame-server/internal/application/wing"
	"mcgame-server/internal/domain/item"
)

func applyAdminWingRolls(properties map[string]interface{}, templateData *adminSendItemTemplate, colorCode int, wingLevel int) {
	rolled := item.RollWingStats(item.WingBaseStats{
		MainProp1: templateData.MainProp1, MainPropNum1: templateData.MainPropNum1,
		MainProp2: templateData.MainProp2, MainPropNum2: templateData.MainPropNum2,
		Prop1: templateData.Prop1, PropNum1: templateData.PropNum1,
		Prop2: templateData.Prop2, PropNum2: templateData.PropNum2,
		BindPropNum: templateData.BindPropNum,
	}, colorCode, appwing.AdvanceMultiplier(wingLevel), rand.Intn)
	for key, value := range rolled {
		properties[key] = value
	}
	if wingLevel > 0 {
		properties["flag"] = fmt.Sprintf(`{"curExp":0,"level":%d}`, wingLevel)
	}
}
