// Effects of artifact passives that are no character stat. TBL_BUFF has no property for Thần Hựu, Nộ Mục, Tụ Tài, Tu Hành
// and Thần Phúc: the numbers below are those of their TBL_SKILL descriptions. Ảo Linh (property 42) and Chiến Phách
// (property 41) do have one: the chance in percent to block a magic or a physical hit ("có xác suất ngăn chặn").
package magicweapon

const (
	PropBlockPhysical = 41
	PropBlockMagic    = 42
)

type BattleEffects struct {
	ExpPct           float64
	SilverPct        float64
	TurnSP           int
	BlockPhysicalPct float64
	BlockMagicPct    float64
}

var debuffResistPassives = map[int]float64{4786: 5, 4787: 7, 4788: 10}

var describedEffects = map[int]BattleEffects{
	4914: {ExpPct: 3},
	4847: {ExpPct: 5},
	4903: {ExpPct: 8},
	4913: {SilverPct: 3},
	4848: {SilverPct: 5},
	4902: {SilverPct: 8},
	5148: {ExpPct: 6, SilverPct: 6},
	4911: {TurnSP: 3},
	4923: {TurnSP: 5},
	4924: {TurnSP: 7},
}

func DebuffResistOf(skillID int) float64 { return debuffResistPassives[skillID] }

func (e *BattleEffects) AddSkill(skillID int) {
	add := describedEffects[skillID]
	e.ExpPct += add.ExpPct
	e.SilverPct += add.SilverPct
	e.TurnSP += add.TurnSP
}

func (e *BattleEffects) AddProp(prop int, value float64) {
	switch prop {
	case PropBlockPhysical:
		e.BlockPhysicalPct += value
	case PropBlockMagic:
		e.BlockMagicPct += value
	}
}
