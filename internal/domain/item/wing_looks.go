// Wing models that exist for both clients: file EQUIP_WING_<code> in frontend/s/res, and model.json answering 200 on H5.
//
// Families 001 to 063 were published in colour 003, except 034, which H5 does not have. Only the four base wings
// (001 light, 002 blue, 003 evil, 004 angel) also have the plain colour 001 and the dyes 002 and 003. The codes 063004 to
// 063007 are other models, not dyes of 063003.
//
// A base wing changes its form at wing level 5 and 10. The level 5 codes stand in both clients (newWingRescode in
// WingFuncPanel.as). For level 10 the H5 client names 047003 for the blue wing. The models then come as four sets of one
// shape, each led by the natural colour of its wing: 035 purple, 041 pink, 047 cyan and 060 white. The codes for the light,
// evil and angel wings follow from that order.
package item

const (
	WingFormLevel1 = 5
	WingFormLevel2 = 10

	wingLookBase         = int64(2070390000000)
	wingLookFamilySize   = int64(1000)
	wingLookLastFamily   = int64(63)
	wingLookFlashOnly    = int64(34)
	wingLookBaseFamilies = int64(4)
	flyLookFirst         = int64(2070380200001)
	flyLookLast          = int64(2070380200003)
)

var wingLevelForms = map[int64][2]int64{
	wingLookBase + 1001: {wingLookBase + 7003, wingLookBase + 60003},
	wingLookBase + 2001: {wingLookBase + 9003, wingLookBase + 47003},
	wingLookBase + 3001: {wingLookBase + 6003, wingLookBase + 35003},
	wingLookBase + 4001: {wingLookBase + 8003, wingLookBase + 41003},
}

func WingLookExists(resCode int64) bool {
	if resCode >= flyLookFirst && resCode <= flyLookLast {
		return true
	}
	family, colour := (resCode-wingLookBase)/wingLookFamilySize, (resCode-wingLookBase)%wingLookFamilySize
	if family < 1 || family > wingLookLastFamily || family == wingLookFlashOnly {
		return false
	}
	if family <= wingLookBaseFamilies {
		return colour >= 1 && colour <= 3
	}
	return colour == 3 || (family == wingLookLastFamily && colour >= 4 && colour <= 7)
}

func WingLevelForms(baseLook int64) (int64, int64) {
	if forms, ok := wingLevelForms[baseLook]; ok {
		return forms[0], forms[1]
	}
	return baseLook, baseLook
}

func WingDyeLooks(baseLook int64) (int64, int64, bool) {
	_, dyeable := wingLevelForms[baseLook]
	return baseLook + 1, baseLook + 2, dyeable || baseLook == flyLookFirst
}
