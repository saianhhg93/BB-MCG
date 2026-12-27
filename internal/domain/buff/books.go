// Buffs switched on by the one-hour levelling books. Their TBL_BUFF props (24, 25, 28) describe battle experience
// and encounter rate, not character stats, so they must never reach the stat aggregation.
package buff

const (
	TripleExpBuffID          = 762
	ConstantEncounterID      = 314
	FullEnemyFieldBuffID     = 1365
	DoubleSpiritualityBuffID = 278
	propCharacterExpShare    = 24
	propPetExpShare          = 25
)

func IsLevellingBookBuff(buffID int) bool {
	return buffID == TripleExpBuffID || buffID == ConstantEncounterID || buffID == FullEnemyFieldBuffID || buffID == DoubleSpiritualityBuffID
}

func IsCharacterExpProp(propID int) bool {
	return propID == propCharacterExpShare
}

func IsPetExpProp(propID int) bool {
	return propID == propPetExpShare
}
