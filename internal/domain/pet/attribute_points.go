// Attribute points versus aptitudes. Points spent through changePetProperty raise the raw attributes and can be
// refunded (petXd); aptXxxEx holds the virtualization aptitude (petEat) that the clients add to the base aptitude.
package pet

import "time"

type AptitudeKind struct {
	Type       AptitudeType
	Key        string
	pointsKey  string
	base       func(*Pet) *int
	virtual    func(*Pet) *int
	templateFn func(map[string]interface{}) float64
}

var aptitudeKinds = map[AptitudeType]AptitudeKind{
	AptTypeStrength:     newAptitudeKind(AptTypeStrength, "Strength", func(p *Pet) *int { return &p.AptStrength }, func(p *Pet) *int { return &p.AptStrengthEx }),
	AptTypeAgility:      newAptitudeKind(AptTypeAgility, "Agility", func(p *Pet) *int { return &p.AptAgility }, func(p *Pet) *int { return &p.AptAgilityEx }),
	AptTypeStamina:      newAptitudeKind(AptTypeStamina, "Stamina", func(p *Pet) *int { return &p.AptStamina }, func(p *Pet) *int { return &p.AptStaminaEx }),
	AptTypeIntelligence: newAptitudeKind(AptTypeIntelligence, "Intelligence", func(p *Pet) *int { return &p.AptIntelligence }, func(p *Pet) *int { return &p.AptIntelligenceEx }),
	AptTypeEnergy:       newAptitudeKind(AptTypeEnergy, "Energy", func(p *Pet) *int { return &p.AptEnergy }, func(p *Pet) *int { return &p.AptEnergyEx }),
}

func newAptitudeKind(t AptitudeType, name string, base, virtual func(*Pet) *int) AptitudeKind {
	key := "apt" + name
	return AptitudeKind{
		Type: t, Key: key, pointsKey: "attPoint" + name, base: base, virtual: virtual,
		templateFn: func(data map[string]interface{}) float64 { return creatureDataFloat(data, key) },
	}
}

func AptitudeKindOf(t AptitudeType) (AptitudeKind, bool) {
	kind, ok := aptitudeKinds[t]
	return kind, ok
}

func (p *Pet) TemplateAptitude(kind AptitudeKind) int {
	return roundedIntValue(kind.templateFn(p.CreatureData))
}

func (p *Pet) BaseAptitude(kind AptitudeKind) int {
	if value := *kind.base(p); value > 0 {
		return value
	}
	return p.TemplateAptitude(kind)
}

func (p *Pet) SetBaseAptitude(kind AptitudeKind, value int) {
	*kind.base(p) = value
	p.UpdatedAt = time.Now()
}

func (p *Pet) EvolutionAptitude(kind AptitudeKind) int {
	return roundedIntValue(petStatNumberValue(p.Property[kind.Key+"Evolution"]))
}

func (p *Pet) VirtualAptitude(kind AptitudeKind) int {
	return *kind.virtual(p)
}

func (p *Pet) SetVirtualAptitude(kind AptitudeKind, value int) {
	*kind.virtual(p) = value
	p.UpdatedAt = time.Now()
}

func (p *Pet) allocatedPoints(t AptitudeType) float64 {
	return petStatNumberValue(p.Property[aptitudeKinds[t].pointsKey])
}

func (p *Pet) AllocateAttributePoints(addStr, addAgi, addSta, addInt, addEng int) int {
	adds := map[AptitudeType]int{
		AptTypeStrength: addStr, AptTypeAgility: addAgi, AptTypeStamina: addSta,
		AptTypeIntelligence: addInt, AptTypeEnergy: addEng,
	}
	total := 0
	for _, add := range adds {
		if add < 0 || add > p.AttrPoints {
			return 0
		}
		total += add
	}
	if total <= 0 || total > p.AttrPoints {
		return 0
	}
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	for t, add := range adds {
		if add > 0 {
			p.Property[aptitudeKinds[t].pointsKey] = int(p.allocatedPoints(t)) + add
		}
	}
	p.AttrPoints -= total
	p.DistributedAttrPoints += total
	p.RecalculateStats()
	p.UpdatedAt = time.Now()
	return total
}

func (p *Pet) ResetAttributePoints() int {
	refunded := p.DistributedAttrPoints
	if refunded <= 0 {
		return 0
	}
	for _, kind := range aptitudeKinds {
		delete(p.Property, kind.pointsKey)
	}
	p.AttrPoints += refunded
	p.DistributedAttrPoints = 0
	p.RecalculateStats()
	p.UpdatedAt = time.Now()
	return refunded
}
