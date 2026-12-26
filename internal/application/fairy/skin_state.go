// Fairy skin state, persisted under feature_key='fairy_skin' as {"actFairy":<tid int>, "actFairyList":"<tids joined by |>"}
// and served verbatim by getFairyResAndList.
package fairy

import (
	"sort"
	"strconv"
	"strings"
)

const (
	skinStateKey = "fairy_skin"
	skinActKey   = "actFairy"
	skinListKey  = "actFairyList"
	skinListSep  = "|"
)

type SkinState struct {
	ActFairy int
	List     []int
}

func defaultSkinState() *SkinState {
	return &SkinState{List: []int{}}
}

func skinStateFromMap(raw map[string]interface{}) *SkinState {
	st := defaultSkinState()
	if len(raw) == 0 {
		return st
	}
	inner, ok := raw[skinStateKey].(map[string]interface{})
	if !ok {
		inner = raw
	}
	if v, ok := intFrom(inner[skinActKey]); ok {
		st.ActFairy = v
	}
	if v, ok := inner[skinListKey].(string); ok {
		st.List = parseTidList(v)
	}
	return st
}

func (st *SkinState) toWire() map[string]interface{} {
	return map[string]interface{}{
		skinActKey:  st.ActFairy,
		skinListKey: joinTidList(st.List),
	}
}

func (st *SkinState) toPersist() map[string]interface{} {
	return map[string]interface{}{skinStateKey: st.toWire()}
}

func (st *SkinState) has(tid int) bool {
	for _, v := range st.List {
		if v == tid {
			return true
		}
	}
	return false
}

func (st *SkinState) add(tid int) {
	if st.has(tid) {
		return
	}
	st.List = append(st.List, tid)
	sort.Ints(st.List)
}

func parseTidList(s string) []int {
	out := []int{}
	for _, part := range strings.Split(s, skinListSep) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if v, err := strconv.Atoi(part); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func joinTidList(list []int) string {
	parts := make([]string, 0, len(list))
	for _, v := range list {
		parts = append(parts, strconv.Itoa(v))
	}
	return strings.Join(parts, skinListSep)
}
