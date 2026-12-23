// Vietnamese text normalisation and tokenising. Names are compared on NFC lowercase words whose tone mark is moved
// to the end of the word, so "hoá" equals "hóa"; đ, ă, â, ê, ô, ơ, ư stay distinct. The plain form drops all marks.
package main

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

type token struct {
	raw     string
	word    string
	plain   string
	brk     bool
	star    bool
	bracket bool
}

func normalizeWord(word string) (string, string) {
	var exact, plain, tone strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(word)) {
		switch r {
		case '\u0300', '\u0301', '\u0303', '\u0309', '\u0323':
			tone.WriteRune(r)
			continue
		case 'đ':
			exact.WriteRune(r)
			plain.WriteRune('d')
			continue
		}
		exact.WriteRune(r)
		if !unicode.Is(unicode.Mn, r) {
			plain.WriteRune(r)
		}
	}
	return norm.NFC.String(exact.String()) + tone.String(), plain.String()
}

func isListBreak(r rune) bool {
	return strings.ContainsRune(",;、；，:：.。!！+/", r)
}

func isBracket(r rune) bool {
	return strings.ContainsRune("()（）[]【】", r)
}

func tokenize(text string) []token {
	var tokens []token
	runes := []rune(norm.NFC.String(text))
	brk, star, bracket := true, false, false
	for i := 0; i < len(runes); {
		r := runes[i]
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			switch {
			case r == '*' || r == '×':
				star = true
			case r == '\n':
				brk = brk || endsEntry(tokens, star, bracket)
			case isListBreak(r):
				brk = true
			case isBracket(r):
				bracket = true
			}
			i++
			continue
		}
		j := i
		for j < len(runes) {
			if j-i >= 3 && unicode.IsDigit(runes[j]) && unicode.IsLetter(runes[j-1]) && unicode.IsLetter(runes[j-2]) {
				break
			}
			if unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || unicode.Is(unicode.Mn, runes[j]) {
				j++
				continue
			}
			isDecimal := (runes[j] == '.' || runes[j] == ',') && j+1 < len(runes) &&
				unicode.IsDigit(runes[j-1]) && unicode.IsDigit(runes[j+1])
			if isDecimal {
				j++
				continue
			}
			break
		}
		word, plain := normalizeWord(string(runes[i:j]))
		tokens = append(tokens, token{raw: string(runes[i:j]), word: word, plain: plain, brk: brk, star: star, bracket: bracket})
		brk, star, bracket = false, false, false
		i = j
	}
	return tokens
}

func endsEntry(tokens []token, star, bracket bool) bool {
	if len(tokens) == 0 || star || bracket {
		return true
	}
	last := tokens[len(tokens)-1].word
	return unicode.IsDigit([]rune(last)[0])
}

func joinWords(tokens []token) string {
	words := make([]string, len(tokens))
	for i, t := range tokens {
		words[i] = t.word
	}
	return strings.Join(words, " ")
}

func joinPlain(tokens []token) string {
	words := make([]string, len(tokens))
	for i, t := range tokens {
		words[i] = t.plain
	}
	return strings.Join(words, " ")
}

func joinRaw(tokens []token) string {
	words := make([]string, len(tokens))
	for i, t := range tokens {
		words[i] = t.raw
	}
	return strings.Join(words, " ")
}

func plainOf(text string) string {
	return joinPlain(tokenize(text))
}

func cleanName(name string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(name), ". ")
	runes := []rune(trimmed)
	end := len(runes)
	for end > 0 && unicode.IsDigit(runes[end-1]) {
		end--
	}
	if end < len(runes) && end > 0 && runes[end-1] == ')' {
		trimmed = string(runes[:end])
	}
	return trimmed
}

func editDistance(a, b []rune, limit int) int {
	if diff := len(a) - len(b); diff > limit || -diff > limit {
		return limit + 1
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		best := cur[0]
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			best = min(best, cur[j])
		}
		if best > limit {
			return limit + 1
		}
		prev = cur
	}
	return prev[len(b)]
}
