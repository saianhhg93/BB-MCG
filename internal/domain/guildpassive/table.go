// FIX_64(D/E) exact allow-list of guild passive skills (levels 1..6 only, 9 active families = 54 IDs).
// Kept separate from classpassive so FIX_63's 112-ID suite remains untouched.
package guildpassive

const BaseMaxVigor = 100

type Kind int

const (
	KindCharStatBuffDB Kind = iota + 1
	KindPetSpeed
	KindPetCatchRate
	KindMaxVigor
)

type Family int

const (
	FamilyPhysAtk Family = iota + 1
	FamilyMagicAtk
	FamilyPhysDef
	FamilyMagicDef
	FamilyMaxHP
	FamilyMaxMP
	FamilyMaxVigor
	FamilyPetCatchRate
	FamilyPetSpeed
)

type Spec struct {
	SkillID         int
	Family          Family
	Level           int
	Kind            Kind
	PetSpeedFlat    int
	PetCatchRatePct int
	MaxVigorBonus   int
}

var specs = map[int]Spec{
	3935: {SkillID: 3935, Family: FamilyPhysAtk, Level: 1, Kind: KindCharStatBuffDB},
	3940: {SkillID: 3940, Family: FamilyPhysAtk, Level: 2, Kind: KindCharStatBuffDB},
	3941: {SkillID: 3941, Family: FamilyPhysAtk, Level: 3, Kind: KindCharStatBuffDB},
	3942: {SkillID: 3942, Family: FamilyPhysAtk, Level: 4, Kind: KindCharStatBuffDB},
	3943: {SkillID: 3943, Family: FamilyPhysAtk, Level: 5, Kind: KindCharStatBuffDB},
	3944: {SkillID: 3944, Family: FamilyPhysAtk, Level: 6, Kind: KindCharStatBuffDB},

	3936: {SkillID: 3936, Family: FamilyMagicAtk, Level: 1, Kind: KindCharStatBuffDB},
	3950: {SkillID: 3950, Family: FamilyMagicAtk, Level: 2, Kind: KindCharStatBuffDB},
	3951: {SkillID: 3951, Family: FamilyMagicAtk, Level: 3, Kind: KindCharStatBuffDB},
	3952: {SkillID: 3952, Family: FamilyMagicAtk, Level: 4, Kind: KindCharStatBuffDB},
	3953: {SkillID: 3953, Family: FamilyMagicAtk, Level: 5, Kind: KindCharStatBuffDB},
	3954: {SkillID: 3954, Family: FamilyMagicAtk, Level: 6, Kind: KindCharStatBuffDB},

	3937: {SkillID: 3937, Family: FamilyPhysDef, Level: 1, Kind: KindCharStatBuffDB},
	3959: {SkillID: 3959, Family: FamilyPhysDef, Level: 2, Kind: KindCharStatBuffDB},
	3960: {SkillID: 3960, Family: FamilyPhysDef, Level: 3, Kind: KindCharStatBuffDB},
	3961: {SkillID: 3961, Family: FamilyPhysDef, Level: 4, Kind: KindCharStatBuffDB},
	3962: {SkillID: 3962, Family: FamilyPhysDef, Level: 5, Kind: KindCharStatBuffDB},
	3963: {SkillID: 3963, Family: FamilyPhysDef, Level: 6, Kind: KindCharStatBuffDB},

	3939: {SkillID: 3939, Family: FamilyMagicDef, Level: 1, Kind: KindCharStatBuffDB},
	3968: {SkillID: 3968, Family: FamilyMagicDef, Level: 2, Kind: KindCharStatBuffDB},
	3969: {SkillID: 3969, Family: FamilyMagicDef, Level: 3, Kind: KindCharStatBuffDB},
	3970: {SkillID: 3970, Family: FamilyMagicDef, Level: 4, Kind: KindCharStatBuffDB},
	3971: {SkillID: 3971, Family: FamilyMagicDef, Level: 5, Kind: KindCharStatBuffDB},
	3972: {SkillID: 3972, Family: FamilyMagicDef, Level: 6, Kind: KindCharStatBuffDB},

	5318: {SkillID: 5318, Family: FamilyMaxHP, Level: 1, Kind: KindCharStatBuffDB},
	5317: {SkillID: 5317, Family: FamilyMaxHP, Level: 2, Kind: KindCharStatBuffDB},
	5316: {SkillID: 5316, Family: FamilyMaxHP, Level: 3, Kind: KindCharStatBuffDB},
	5315: {SkillID: 5315, Family: FamilyMaxHP, Level: 4, Kind: KindCharStatBuffDB},
	5314: {SkillID: 5314, Family: FamilyMaxHP, Level: 5, Kind: KindCharStatBuffDB},
	5313: {SkillID: 5313, Family: FamilyMaxHP, Level: 6, Kind: KindCharStatBuffDB},

	5328: {SkillID: 5328, Family: FamilyMaxMP, Level: 1, Kind: KindCharStatBuffDB},
	5327: {SkillID: 5327, Family: FamilyMaxMP, Level: 2, Kind: KindCharStatBuffDB},
	5326: {SkillID: 5326, Family: FamilyMaxMP, Level: 3, Kind: KindCharStatBuffDB},
	5325: {SkillID: 5325, Family: FamilyMaxMP, Level: 4, Kind: KindCharStatBuffDB},
	5324: {SkillID: 5324, Family: FamilyMaxMP, Level: 5, Kind: KindCharStatBuffDB},
	5323: {SkillID: 5323, Family: FamilyMaxMP, Level: 6, Kind: KindCharStatBuffDB},

	5338: {SkillID: 5338, Family: FamilyMaxVigor, Level: 1, Kind: KindMaxVigor, MaxVigorBonus: 40},
	5337: {SkillID: 5337, Family: FamilyMaxVigor, Level: 2, Kind: KindMaxVigor, MaxVigorBonus: 80},
	5336: {SkillID: 5336, Family: FamilyMaxVigor, Level: 3, Kind: KindMaxVigor, MaxVigorBonus: 120},
	5335: {SkillID: 5335, Family: FamilyMaxVigor, Level: 4, Kind: KindMaxVigor, MaxVigorBonus: 160},
	5334: {SkillID: 5334, Family: FamilyMaxVigor, Level: 5, Kind: KindMaxVigor, MaxVigorBonus: 200},
	5333: {SkillID: 5333, Family: FamilyMaxVigor, Level: 6, Kind: KindMaxVigor, MaxVigorBonus: 240},

	5298: {SkillID: 5298, Family: FamilyPetCatchRate, Level: 1, Kind: KindPetCatchRate, PetCatchRatePct: 3},
	5297: {SkillID: 5297, Family: FamilyPetCatchRate, Level: 2, Kind: KindPetCatchRate, PetCatchRatePct: 6},
	5296: {SkillID: 5296, Family: FamilyPetCatchRate, Level: 3, Kind: KindPetCatchRate, PetCatchRatePct: 9},
	5295: {SkillID: 5295, Family: FamilyPetCatchRate, Level: 4, Kind: KindPetCatchRate, PetCatchRatePct: 12},
	5294: {SkillID: 5294, Family: FamilyPetCatchRate, Level: 5, Kind: KindPetCatchRate, PetCatchRatePct: 15},
	5293: {SkillID: 5293, Family: FamilyPetCatchRate, Level: 6, Kind: KindPetCatchRate, PetCatchRatePct: 18},

	5187: {SkillID: 5187, Family: FamilyPetSpeed, Level: 1, Kind: KindPetSpeed, PetSpeedFlat: 40},
	5188: {SkillID: 5188, Family: FamilyPetSpeed, Level: 2, Kind: KindPetSpeed, PetSpeedFlat: 80},
	5189: {SkillID: 5189, Family: FamilyPetSpeed, Level: 3, Kind: KindPetSpeed, PetSpeedFlat: 140},
	5190: {SkillID: 5190, Family: FamilyPetSpeed, Level: 4, Kind: KindPetSpeed, PetSpeedFlat: 240},
	5191: {SkillID: 5191, Family: FamilyPetSpeed, Level: 5, Kind: KindPetSpeed, PetSpeedFlat: 340},
	5192: {SkillID: 5192, Family: FamilyPetSpeed, Level: 6, Kind: KindPetSpeed, PetSpeedFlat: 450},
}

func Lookup(skillID int) (Spec, bool) {
	spec, ok := specs[skillID]
	return spec, ok
}
