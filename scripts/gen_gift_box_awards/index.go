// Name index: every equipment, item and derived category (diamond, material, gem, feather of level N...) keyed by
// its normalised words. On the same name equipment wins over a plain item, and a plain item over a container.
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"mcgame-server/internal/gamedata/models"
)

const (
	typePet   = 12
	typeEquip = 19
	typeItem  = 29
	typeMoney = 30

	maxNameWords = 16

	kindFlight  = 10
	kindFashion = 11
	kindWing    = 13

	itemDiamond = 16
	clothType   = 604
)

var (
	durationPattern = regexp.MustCompile(`^(.*?) ?(\d+) (ngay|gio)$`)
	materialIDs     = []int{7, 18, 21, 22, 23, 24, 25, 26, 27, 28}
	clothNames      = map[int]string{25: "Vải"}
	purplePillIDs   = []int{275, 276, 277, 278, 279}
	containerHeads  = []string{
		"tui", "hop", "ruong", "goi", "bao ruong", "le bao", "le hop", "dai le bao", "tang pham", "bo qua", "qua",
		"phong bao", "bao li xi", "li xi", "phuc tui", "gio", "bao dac biet",
	}
)

type reward struct {
	Type    int
	ID      int
	Count   int
	Min     int
	Max     int
	Quality int
	Minutes int
}

type entry struct {
	rewards   []reward
	name      string
	container bool
	set       bool
	kind      int
	others    []int
}

type nameIndex struct {
	exact    map[string]*entry
	plain    map[string]*entry
	bag      map[string]*entry
	core     map[string]*entry
	base     map[string][]*models.EquiptTemplateTemplate
	plainAll []string
}

func hasHead(plain string, heads []string) bool {
	for _, head := range heads {
		if plain == head || strings.HasPrefix(plain, head+" ") {
			return true
		}
	}
	return false
}

func isContainerName(name string) bool {
	return hasHead(plainOf(name), containerHeads)
}

func isPackageType(it *models.ItemTemplateTemplate) bool {
	t := int(it.Type)
	return t == 508 || t == 509 || t == 550
}

func isJunkName(plain string) bool {
	return plain == "" || strings.HasSuffix(plain, " rac") || strings.Contains(plain, "test")
}

func buildIndex(w *world) *nameIndex {
	idx := &nameIndex{exact: map[string]*entry{}, plain: map[string]*entry{}, bag: map[string]*entry{}, core: map[string]*entry{}, base: map[string][]*models.EquiptTemplateTemplate{}}
	for _, eq := range w.equips {
		tokens := tokenize(cleanName(eq.Name))
		if isJunkName(joinPlain(tokens)) {
			continue
		}
		idx.add(joinWords(tokens), &entry{
			rewards: []reward{{Type: typeEquip, ID: int(eq.ID), Count: 1}}, name: strings.TrimSpace(eq.Name), kind: int(eq.Kind),
		})
		if base, _ := splitDuration(tokens); len(base) > 0 && (int(eq.Kind) == kindFlight || int(eq.Kind) == kindFashion) {
			key := joinPlain(base)
			idx.base[key] = append(idx.base[key], eq)
		}
	}
	for _, wantContainer := range []bool{false, true} {
		for _, it := range w.items {
			container := isPackageType(it) && isContainerName(it.Name)
			if container != wantContainer {
				continue
			}
			tokens := tokenize(cleanName(it.Name))
			if isJunkName(joinPlain(tokens)) {
				continue
			}
			idx.add(joinWords(tokens), &entry{
				rewards: []reward{{Type: typeItem, ID: int(it.ID), Count: 1}}, name: strings.TrimSpace(it.Name), container: container,
			})
		}
	}
	w.addPetAliases()
	addCategories(idx, w)
	addPools(idx, w)
	addAliases(idx)
	idx.buildPlain()
	return idx
}

func (idx *nameIndex) add(key string, e *entry) {
	if key == "" {
		return
	}
	if old, ok := idx.exact[key]; ok {
		if old.rewards[0].Type == e.rewards[0].Type {
			old.others = append(old.others, e.rewards[0].ID)
		}
		return
	}
	idx.exact[key] = e
}

func (idx *nameIndex) buildPlain() {
	keys := make([]string, 0, len(idx.exact))
	for key := range idx.exact {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		p := plainOf(key)
		if _, clash := idx.plain[p]; clash {
			idx.plain[p] = nil
			continue
		}
		idx.plain[p] = idx.exact[key]
		if words := strings.Fields(p); len(words) >= 3 {
			idx.putUnique(idx.bag, bagKey(words), idx.exact[key])
		}
		if e := idx.exact[key]; e.container {
			core, _ := coreName(e.name)
			idx.putUnique(idx.core, joinPlain(core), e)
		}
		idx.plainAll = append(idx.plainAll, p)
	}
	sort.Strings(idx.plainAll)
}

func bagKey(words []string) string {
	sorted := append([]string(nil), words...)
	sort.Strings(sorted)
	return strings.Join(sorted, " ")
}

func (idx *nameIndex) putUnique(target map[string]*entry, key string, e *entry) {
	old, exists := target[key]
	if !exists {
		target[key] = e
		return
	}
	if old != nil && e.rewards[0].ID < old.rewards[0].ID {
		target[key] = e
	}
}

func (idx *nameIndex) nearest(plain string) *entry {
	limit := 1
	if len(plain) >= 28 {
		limit = 2
	}
	if len(plain) < 16 {
		return nil
	}
	var found *entry
	digits, letters := digitsOf(plain), initials(plain)
	for _, candidate := range idx.plainAll {
		if digitsOf(candidate) != digits || initials(candidate) != letters || editDistance([]rune(plain), []rune(candidate), limit) > limit {
			continue
		}
		e := idx.plain[candidate]
		if e == nil || found != nil {
			return nil
		}
		found = e
	}
	return found
}

func initials(plain string) string {
	var b strings.Builder
	for _, word := range strings.Fields(plain) {
		b.WriteByte(word[0])
	}
	return b.String()
}

func digitsOf(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

func splitDuration(tokens []token) ([]token, int) {
	m := durationPattern.FindStringSubmatch(joinPlain(tokens))
	if m == nil || len(tokens) < 3 {
		return tokens, 0
	}
	n, err := strconv.Atoi(m[2])
	if err != nil {
		return tokens, 0
	}
	if m[3] == "ngay" {
		n *= 24
	}
	return tokens[:len(tokens)-2], n * 60
}

func levelQuality(level int) int {
	if level <= 1 {
		return 0
	}
	return (level-2)*5 + 1
}

func addCategories(idx *nameIndex, w *world) {
	put := func(name string, rewards []reward) {
		if len(rewards) > 0 {
			key := joinWords(tokenize(name))
			idx.exact[key] = &entry{rewards: rewards, name: name, set: len(rewards) > 1}
		}
	}
	for level := 1; level <= 6; level++ {
		q := levelQuality(level)
		put(fmt.Sprintf("Kim Cương Cấp %d", level), []reward{{Type: typeItem, ID: itemDiamond, Count: 1, Quality: q}})
		var all []reward
		for _, id := range materialIDs {
			if it := w.itemByID[id]; it != nil {
				r := reward{Type: typeItem, ID: id, Count: 1, Quality: q}
				all = append(all, r)
				put(fmt.Sprintf("%s Cấp %d", strings.TrimSpace(it.Name), level), []reward{r})
				if int(it.Type) == clothType && len(clothNames[id]) > 0 {
					put(fmt.Sprintf("%s Cấp %d", clothNames[id], level), []reward{r})
				}
			}
		}
		put(fmt.Sprintf("Nguyên Liệu Cấp %d", level), all)
		put(fmt.Sprintf("Bảo Thạch Cấp %d", level), w.itemSet(func(it *models.ItemTemplateTemplate) bool {
			return int(it.Type) == 503 && int(it.ItemLevel) == level
		}))
		put(fmt.Sprintf("Lông Vũ Cấp %d", level), w.featherSet(level, false))
		rare := w.featherSet(level, true)
		for _, name := range []string{"Lông Vũ Cấp %d Hiếm", "Lông Vũ Hiếm Cấp %d", "Lông Vũ Hiếm Tự Chọn Cấp %d", "Lông Vũ Cấp %d Hiếm Tự Chọn"} {
			put(fmt.Sprintf(name, level), rare)
		}
	}
	for _, id := range purplePillIDs {
		if it := w.itemByID[id]; it != nil {
			put(it.Name+" Tím", []reward{{Type: typeItem, ID: id, Count: 1}})
		}
	}
}

func (w *world) itemSet(keep func(*models.ItemTemplateTemplate) bool) []reward {
	var rewards []reward
	for _, it := range w.items {
		if keep(it) {
			rewards = append(rewards, reward{Type: typeItem, ID: int(it.ID), Count: 1})
		}
	}
	return rewards
}

func (w *world) featherSet(level int, rare bool) []reward {
	suffix := fmt.Sprintf(" cap %d", level)
	return w.itemSet(func(it *models.ItemTemplateTemplate) bool {
		t := int(it.Type)
		if t < 1401 || t > 1404 || int(it.Color) != level-1 {
			return false
		}
		return strings.HasSuffix(plainOf(it.Name), suffix) != rare && (it.I2 > 0) == rare
	})
}
