// Open-sourced by BaoLT

// Decoration suit property query logic for the getDecoSuitProp RPC.
// Reads TBL_DECO_SHOW game-data to build the suit metadata reply.
// The handler fills actArr from the stored state; actFlag stays false because no table defines a suit bonus.
package dress

import (
	"sort"
	"strconv"

	"mcgame-server/internal/gamedata/models"
)

type SuitPropEntry struct {
	T       int
	PropVal int
}

type DecoSuitPropResult struct {
	ActName         string
	SuitIdObj       map[string]interface{}
	SuitProp        []interface{}
	ActArr          []interface{}
	ActFlag         bool
	LinkProp        interface{}
	LinkFlag        bool
	ActLinkSuitFlag bool
	ActLinkSuitName string
}

func (s *Service) GetDecoSuitProp(suitID, linkSuitID, linkID int) *DecoSuitPropResult {
	shows := s.gameData.GetDecoShowsBySuitID(suitID)
	suitIdObj := buildSuitIdObj(shows)
	suitProp := buildSuitProps(shows)
	actName := extractSuitName(shows)

	result := &DecoSuitPropResult{
		ActName:         actName,
		SuitIdObj:       suitIdObj,
		SuitProp:        suitProp,
		ActArr:          []interface{}{},
		ActFlag:         false,
		LinkProp:        "null",
		LinkFlag:        false,
		ActLinkSuitFlag: false,
		ActLinkSuitName: "",
	}

	if linkSuitID > 0 && linkSuitID != suitID {
		linkShows := s.gameData.GetDecoShowsBySuitID(linkSuitID)
		if len(linkShows) > 0 {
			result.ActLinkSuitName = extractSuitName(linkShows)
			linkProps := buildLinkProps(linkShows, linkID)
			if len(linkProps) > 0 {
				result.LinkProp = buildPropSlice(linkProps)
			}
		}
	} else {
		if len(shows) > 0 {
			result.ActLinkSuitName = actName
		}
	}

	return result
}

func (st *DecoHoleState) ActivatedShows(suitShows map[string]interface{}) []interface{} {
	activated := []interface{}{}
	if st == nil {
		return activated
	}
	for position := decoHolePositionMin; position <= decoHolePositionMax; position++ {
		hole := st.Positions[position]
		if hole == nil {
			continue
		}
		for id, active := range parseActiveFlagDoc(hole.ActiveFlag).S {
			if showID, inSuit := suitShows[id]; inSuit && active > 0 {
				activated = append(activated, showID)
			}
		}
	}
	return activated
}

func buildSuitIdObj(shows []*models.DecoShowTemplate) map[string]interface{} {
	m := make(map[string]interface{}, len(shows))
	for _, t := range shows {
		id := int(t.ID)
		m[strconv.Itoa(id)] = id
	}
	return m
}

func accumulateSuitProps(shows []*models.DecoShowTemplate) []SuitPropEntry {
	totals := make(map[int]float64)
	for _, t := range shows {
		pairs := [4]struct {
			typ int
			num float64
		}{
			{int(t.PropType1), t.PropNum1},
			{int(t.PropType2), t.PropNum2},
			{int(t.PropType3), t.PropNum3},
			{int(t.PropType4), t.PropNum4},
		}
		for _, p := range pairs {
			if p.typ > 0 {
				totals[p.typ] += p.num
			}
		}
	}
	keys := make([]int, 0, len(totals))
	for k := range totals {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	out := make([]SuitPropEntry, 0, len(keys))
	for _, k := range keys {
		out = append(out, SuitPropEntry{T: k, PropVal: int(totals[k])})
	}
	return out
}

func buildSuitProps(shows []*models.DecoShowTemplate) []interface{} {
	all := accumulateSuitProps(shows)
	filtered := make([]SuitPropEntry, 0, 2)
	for _, p := range all {
		if p.T == 5 {
			continue
		}
		filtered = append(filtered, p)
		if len(filtered) >= 2 {
			break
		}
	}
	return buildPropSlice(filtered)
}

func buildLinkProps(shows []*models.DecoShowTemplate, linkID int) []SuitPropEntry {
	return accumulateSuitProps(shows)
}

func buildPropSlice(props []SuitPropEntry) []interface{} {
	arr := make([]interface{}, 0, len(props))
	for _, p := range props {
		arr = append(arr, map[string]interface{}{
			"t":       p.T,
			"propVal": p.PropVal,
		})
	}
	return arr
}

func extractSuitName(shows []*models.DecoShowTemplate) string {
	if len(shows) == 0 {
		return ""
	}
	minID := shows[0]
	for _, t := range shows[1:] {
		if t.ID < minID.ID {
			minID = t
		}
	}
	return minID.Name
}
