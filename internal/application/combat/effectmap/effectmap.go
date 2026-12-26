// FIX_74 skill visual effect resolver backed by the embedded BB-MCG effect table (skill_effects.json).
// Selection order: skills[code_name] -> elements[element] (damage types only) -> types[type] -> fallback.
// The "name" field in JSON is strictly informational and never read at runtime.
package effectmap

import (
	_ "embed"
	"encoding/json"
	"log"
	"strconv"

	domaincombat "mcgame-server/internal/domain/combat"
)

//go:embed skill_effects.json
var embeddedTable []byte

type Source string

const (
	SourceCodeName Source = "code_name"
	SourceElement  Source = "element"
	SourceType     Source = "type"
	SourceFallback Source = "fallback"
)

type Input struct {
	CodeName   string
	Type       int
	Element    int
	TargetType int
	TargetNum  int
}

type Effects struct {
	Front    int `json:"front"`
	Hit      int `json:"hit"`
	Bullet   int `json:"bullet"`
	Global   int `json:"global"`
	GlobalMS int `json:"global_ms"`
}

type skillEntry struct {
	Front    int                `json:"front"`
	Hit      int                `json:"hit"`
	Bullet   int                `json:"bullet"`
	Global   int                `json:"global"`
	GlobalMS int                `json:"global_ms"`
	Elements map[string]Effects `json:"elements"`
}

type elementEntry struct {
	Single Effects `json:"single"`
	Area   Effects `json:"area"`
}

type tickTable struct {
	Buffs   map[string]int `json:"buffs"`
	Status  map[string]int `json:"status"`
	Default int            `json:"default"`
}

type catchTable struct {
	Success int `json:"success"`
	Fail    int `json:"fail"`
}

type tableFile struct {
	Skills   map[string]skillEntry         `json:"skills"`
	Elements map[string]elementEntry       `json:"elements"`
	Types    map[string]map[string]Effects `json:"types"`
	Ticks    tickTable                     `json:"ticks"`
	Catch    catchTable                    `json:"catch"`
}

type Resolver struct {
	table tableFile
}

var defaultResolver *Resolver

func init() {
	r, err := New(embeddedTable)
	if err != nil {
		log.Printf("effectmap: failed to load skill_effects.json: %v", err)
		defaultResolver = &Resolver{}
		return
	}
	defaultResolver = r
}

func New(raw []byte) (*Resolver, error) {
	var parsed tableFile
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	return &Resolver{table: parsed}, nil
}

func Resolve(in Input) Effects {
	eff, _ := defaultResolver.ResolveWithSource(in)
	return eff
}

func ResolveWithSource(in Input) (Effects, Source) {
	return defaultResolver.ResolveWithSource(in)
}

func TickEffect(buffID, status int) int {
	return defaultResolver.TickEffect(buffID, status)
}

func (r *Resolver) TickEffect(buffID, status int) int {
	if r == nil {
		return 0
	}
	if buffID > 0 {
		if id, ok := r.table.Ticks.Buffs[strconv.Itoa(buffID)]; ok && id > 0 {
			return id
		}
	}
	if status > 0 {
		if id, ok := r.table.Ticks.Status[strconv.Itoa(status)]; ok && id > 0 {
			return id
		}
	}
	return r.table.Ticks.Default
}

func CatchEffect(success bool) int {
	return defaultResolver.CatchEffect(success)
}

func (r *Resolver) CatchEffect(success bool) int {
	if r == nil {
		return 0
	}
	if success {
		return r.table.Catch.Success
	}
	return r.table.Catch.Fail
}

func (r *Resolver) ResolveWithSource(in Input) (Effects, Source) {
	if r == nil {
		return finalizeEffects(fallbackEffects(in.Type), in.TargetNum), SourceFallback
	}

	if in.CodeName != "" {
		if entry, ok := r.table.Skills[in.CodeName]; ok {
			if len(entry.Elements) > 0 {
				if elEff, found := entry.Elements[strconv.Itoa(in.Element)]; found {
					return finalizeEffects(elEff, in.TargetNum), SourceCodeName
				}
			} else {
				eff := Effects{
					Front:    entry.Front,
					Hit:      entry.Hit,
					Bullet:   entry.Bullet,
					Global:   entry.Global,
					GlobalMS: entry.GlobalMS,
				}
				return finalizeEffects(eff, in.TargetNum), SourceCodeName
			}
		}
	}

	if isDamageType(in.Type) && in.Element >= 1 && in.Element <= 6 {
		if entry, ok := r.table.Elements[strconv.Itoa(in.Element)]; ok {
			eff := entry.Single
			if in.TargetNum >= 2 {
				eff = entry.Area
			}
			if in.Type != 2 && in.Type != 4 {
				eff.Bullet = 0
			}
			return finalizeEffects(eff, in.TargetNum), SourceElement
		}
	}

	if byKey, ok := r.table.Types[strconv.Itoa(in.Type)]; ok {
		side := "ally"
		if isEnemyTargetType(in.TargetType) {
			side = "enemy"
		}
		scope := "single"
		if in.TargetNum >= 2 {
			scope = "area"
		}
		if eff, found := byKey[side+"_"+scope]; found {
			return finalizeEffects(eff, in.TargetNum), SourceType
		}
	}

	return finalizeEffects(fallbackEffects(in.Type), in.TargetNum), SourceFallback
}

func finalizeEffects(eff Effects, targetNum int) Effects {
	if targetNum < 2 {
		eff.Global = 0
		eff.GlobalMS = 0
	}
	return eff
}

func fallbackEffects(skillType int) Effects {
	if isDamageType(skillType) {
		return Effects{Hit: domaincombat.DefaultImpactEffectID}
	}
	return Effects{}
}

func isDamageType(skillType int) bool {
	switch skillType {
	case 1, 2, 3, 4, 8, 23:
		return true
	default:
		return false
	}
}

func isEnemyTargetType(targetType int) bool {
	switch targetType {
	case 4, 5, 6, 7, 11:
		return true
	default:
		return false
	}
}
