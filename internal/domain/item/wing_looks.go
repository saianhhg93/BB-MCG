// Wing models that exist for both clients (EQUIP_WING_* and EQUIP_FLY_* in frontend/s/res and frontend/h5/assets).
//
// A wing family has up to three colours next to each other. The families 005, 033, 061 and 062 were only published in
// one colour, so counting up from their code names a model that does not exist and the wing disappears.
package item

const wingLookBase = int64(2070390000000)

var wingLooks = map[int64]bool{
	2070380200001: true, 2070380200002: true, 2070380200003: true,
	wingLookBase + 1001: true, wingLookBase + 1002: true, wingLookBase + 1003: true,
	wingLookBase + 2001: true, wingLookBase + 2002: true, wingLookBase + 2003: true,
	wingLookBase + 3001: true, wingLookBase + 3002: true, wingLookBase + 3003: true,
	wingLookBase + 4001: true, wingLookBase + 4002: true, wingLookBase + 4003: true,
	wingLookBase + 5003: true, wingLookBase + 33003: true,
	wingLookBase + 61003: true, wingLookBase + 62003: true,
	wingLookBase + 63003: true, wingLookBase + 63004: true, wingLookBase + 63005: true, wingLookBase + 63006: true,
}

func WingLookExists(resCode int64) bool {
	return wingLooks[resCode]
}
