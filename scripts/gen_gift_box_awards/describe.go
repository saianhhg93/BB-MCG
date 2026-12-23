// Turns a description into reward clauses. Marker phrases outside the matched names decide the mode of the names
// that follow: choose one, random one, everything, guaranteed or an extra chance on top of the main reward.
package main

import (
	"strings"
)

type mode int

const (
	modeNone mode = iota
	modeAll
	modeRandom
	modeChoose
	modeSure
	modeBonus
	modeMaybe
	modeIgnore
)

type clause struct {
	mode mode
	hit  hit
}

type description struct {
	clauses   []clause
	unmatched []string
	near      []string
}

var markers = []struct {
	phrase string
	mode   mode
}{
	{"ngoai ra con co co hoi", modeBonus}, {"ngoai ra co co hoi", modeBonus}, {"dong thoi co co hoi", modeBonus},
	{"co co hoi nhan them", modeBonus}, {"co the nhan them", modeBonus}, {"co co hoi", modeBonus}, {"co hoi nhan", modeBonus},
	{"co xac suat", modeBonus}, {"xac suat nhan", modeBonus}, {"co ti le", modeBonus}, {"co ty le", modeBonus}, {"neu may man", modeBonus},
	{"chac chan nhan", modeSure}, {"chac chan co", modeSure}, {"100 nhan", modeSure},
	{"co the tu do chon", modeChoose}, {"co the chon", modeChoose}, {"tu do chon", modeChoose}, {"tu chon", modeChoose},
	{"chon nhan", modeChoose}, {"mo chon", modeChoose}, {"chon 1", modeChoose}, {"chon mot", modeChoose}, {"chon bat ky", modeChoose},
	{"chon lay", modeChoose}, {"de chon", modeChoose}, {"mo se chon", modeChoose},
	{"nhan ngau nhien", modeRandom}, {"ngau nhien", modeRandom}, {"1 trong", modeRandom}, {"mot trong", modeRandom},
	{"co the nhan", modeMaybe}, {"co the mo", modeMaybe}, {"co the co", modeMaybe}, {"mo co the", modeMaybe},
	{"can dung", modeIgnore}, {"can co", modeIgnore}, {"can tieu phi", modeIgnore}, {"gia goc", modeIgnore}, {"doi lay", modeIgnore},
	{"kich hoat", modeIgnore}, {"dung hien triet thach", modeIgnore}, {"dung de", modeIgnore}, {"su dung trong", modeIgnore}, {"mua o", modeIgnore}, {"dung trong", modeIgnore}, {"danh bai", modeIgnore},
	{"mo nhan", modeAll}, {"mo tui nhan", modeAll}, {"mo ra nhan", modeAll}, {"nhan duoc", modeAll}, {"se nhan", modeAll}, {"su dung nhan", modeAll},
	{"ben trong", modeAll}, {"bao gom", modeAll}, {"gom", modeAll}, {"chua", modeAll}, {"tang", modeAll}, {"nhan", modeAll}, {"co 1", modeAll},
}

func markerAt(tokens []token, i int, occupied []bool) (mode, int) {
	bestMode, bestLen := modeNone, 0
	for _, mk := range markers {
		words := strings.Fields(mk.phrase)
		if len(words) <= bestLen || i+len(words) > len(tokens) {
			continue
		}
		ok := true
		for k, word := range words {
			if tokens[i+k].plain != word || occupied[i+k] {
				ok = false
				break
			}
		}
		if ok {
			bestMode, bestLen = mk.mode, len(words)
		}
	}
	return bestMode, bestLen
}

func nextMode(current, found mode, haveMain bool) mode {
	switch {
	case found == modeAll && (current == modeChoose || current == modeRandom || current == modeBonus || current == modeMaybe):
		return current
	case found == modeRandom && current == modeChoose:
		return modeChoose
	case found == modeRandom && current == modeBonus && haveMain:
		return modeBonus
	case found == modeMaybe && current == modeSure:
		return modeRandom
	}
	return found
}

func (m *matcher) describe(text string) description {
	tokens := tokenize(text)
	hits := m.find(tokens)
	occupied := make([]bool, len(tokens))
	for _, h := range hits {
		for i := h.start; i < h.end && i < len(tokens); i++ {
			occupied[i] = true
		}
	}
	hits, unmatched, near := m.recoverSegments(tokens, hits, occupied)

	d := description{unmatched: unmatched, near: near}
	current, next, tail := modeNone, 0, modeNone
	for i := 0; i < len(tokens); {
		if next < len(hits) && hits[next].start == i {
			d.clauses = append(d.clauses, clause{mode: current, hit: hits[next]})
			i = max(hits[next].end, i+1)
			next++
			tail = modeNone
			continue
		}
		found, n := markerAt(tokens, i, occupied)
		if n == 0 {
			i++
			continue
		}
		if found == modeChoose || found == modeRandom {
			tail = max(tail, found)
		}
		if current != modeIgnore || tokens[i].brk {
			current = nextMode(current, found, len(d.clauses) > 0)
		}
		i += n
	}
	if len(d.clauses) > 1 && tail != modeNone {
		for i := range d.clauses {
			if d.clauses[i].mode == modeAll || d.clauses[i].mode == modeNone {
				d.clauses[i].mode = tail
			}
		}
	}
	d.settleModes(tokens)
	return d
}

func (d *description) settleModes(tokens []token) {
	starred, maybes := 0, 0
	kept := d.clauses[:0]
	for i, c := range d.clauses {
		if c.mode == modeIgnore || (c.mode == modeNone && i == 0 && c.hit.start > 3 && !c.hit.starred) {
			continue
		}
		if c.mode == modeMaybe {
			maybes++
		}
		if c.hit.starred {
			starred++
		}
		kept = append(kept, c)
	}
	d.clauses = kept
	bundle := starred*2 >= len(d.clauses)
	for i := range d.clauses {
		c := &d.clauses[i]
		switch c.mode {
		case modeNone:
			c.mode = modeAll
		case modeMaybe:
			c.mode = modeRandom
			if bundle || maybes == 1 {
				c.mode = modeAll
			}
		}
	}
	d.splitAlternatives(tokens)
	d.settleBonus()
	d.spreadEachCount(tokens)
}

func (d *description) splitAlternatives(tokens []token) {
	for i := 1; i < len(d.clauses); i++ {
		a, b := &d.clauses[i-1], &d.clauses[i]
		if a.mode != modeAll || b.mode != modeAll {
			continue
		}
		for k := a.hit.end; k < b.hit.start; k++ {
			if tokens[k].plain == "hoac" {
				for j := range d.clauses {
					if d.clauses[j].mode == modeAll {
						d.clauses[j].mode = modeRandom
					}
				}
				return
			}
		}
	}
}

func (d *description) settleBonus() {
	hasMain := false
	for _, c := range d.clauses {
		hasMain = hasMain || c.mode != modeBonus
	}
	if hasMain {
		return
	}
	for i := range d.clauses {
		d.clauses[i].mode = modeRandom
	}
}

func (d *description) spreadEachCount(tokens []token) {
	if len(d.clauses) < 2 || !strings.Contains(joinPlain(tokens), "moi loai") || !d.clauses[0].hit.counted {
		return
	}
	for i := 1; i < len(d.clauses); i++ {
		if d.clauses[i].hit.counted {
			return
		}
	}
	count := d.clauses[0].hit.rewards[0].Count
	for i := range d.clauses {
		d.clauses[i].mode = modeAll
		for j := range d.clauses[i].hit.rewards {
			d.clauses[i].hit.rewards[j].Count = count
		}
	}
}

func (m *matcher) recoverSegments(tokens []token, hits []hit, occupied []bool) ([]hit, []string, []string) {
	if len(hits) == 0 {
		return hits, nil, nil
	}
	var unmatched, near []string
	merged := hits
	for start := 0; start < len(tokens); {
		end := start + 1
		for end < len(tokens) && !tokens[end].brk {
			end++
		}
		from, to := start, end
		for from < to && isFiller(tokens[from]) {
			from++
		}
		for to > from && (tokens[to-1].star || isFiller(tokens[to-1])) {
			to--
		}
		free := true
		for i := from; i < to; i++ {
			free = free && !occupied[i]
		}
		if free && to-from >= 2 && to-from <= 9 && start >= hits[0].start {
			if e := m.recover(tokens[from:to]); e != nil {
				h := m.newHit(tokens, e, from, to)
				h.near = true
				readCount(tokens, &h, nil)
				merged = insertHit(merged, h)
				near = append(near, joinRaw(tokens[from:to])+" → "+e.name)
			} else if start < hits[len(hits)-1].start || (to < len(tokens) && tokens[to].star) {
				unmatched = append(unmatched, joinRaw(tokens[from:to]))
			}
		}
		start = end
	}
	return merged, unmatched, near
}

func (m *matcher) recover(span []token) *entry {
	plain := joinPlain(span)
	e := m.idx.bag[bagKey(strings.Fields(plain))]
	if e == nil {
		e = m.idx.nearest(plain)
	}
	if e == nil && isContainerName(joinRaw(span)) {
		core, _ := coreName(joinRaw(span))
		if len(core) >= 2 {
			e = m.idx.core[joinPlain(core)]
		}
	}
	if e != nil && m.isSelf(e) {
		return nil
	}
	return e
}

func isFiller(t token) bool {
	if integerPattern.MatchString(t.word) {
		return true
	}
	return fillerWords[t.word]
}

var fillerWords = func() map[string]bool {
	set := make(map[string]bool)
	for _, t := range tokenize("nhận mở chứa gồm và hoặc chắc chắn có thể được trong ngẫu nhiên các loại số lượng đặc biệt") {
		set[t.word] = true
	}
	return set
}()

func insertHit(hits []hit, h hit) []hit {
	out := make([]hit, 0, len(hits)+1)
	placed := false
	for _, old := range hits {
		if !placed && h.start < old.start {
			out = append(out, h)
			placed = true
		}
		out = append(out, old)
	}
	if !placed {
		out = append(out, h)
	}
	return out
}
