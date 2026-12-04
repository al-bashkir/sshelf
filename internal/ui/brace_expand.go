package ui

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// maxExpandedHosts caps brace expansion, so a typo like web{1..99999}
// cannot freeze the app.
const maxExpandedHosts = 1000

var errTooManyHosts = fmt.Errorf("more than %d hosts", maxExpandedHosts)

// expandHosts splits typed text into hosts and expands bash-style braces in
// each, as the shell does for xpanes: web{1..3}, web{a,c}, web{08..10}.
func expandHosts(text string) ([]string, error) {
	var hosts []string
	for _, word := range strings.Fields(text) {
		words, err := expandBraces(word)
		if err != nil {
			return nil, err
		}
		hosts = append(hosts, words...)
		if len(hosts) > maxExpandedHosts {
			return nil, errTooManyHosts
		}
	}
	return hosts, nil
}

// expandBraces expands the first brace group of s, then the rest of each
// result. A brace that is not a group stays as typed, like in bash.
func expandBraces(s string) ([]string, error) {
	for i := range len(s) {
		if s[i] != '{' {
			continue
		}
		alts, end, err := braceGroup(s, i)
		if err != nil {
			return nil, err
		}
		if alts == nil {
			continue
		}
		var out []string
		for _, alt := range alts {
			words, err := expandBraces(s[:i] + alt + s[end+1:])
			if err != nil {
				return nil, err
			}
			out = append(out, words...)
			if len(out) > maxExpandedHosts {
				return nil, errTooManyHosts
			}
		}
		return out, nil
	}
	return []string{s}, nil
}

// braceGroup reads the group that opens at s[open]: its alternatives and the
// index of its closing brace. Alternatives are nil when the brace has no
// match, or holds no top-level comma and no range.
func braceGroup(s string, open int) ([]string, int, error) {
	depth, start := 0, open+1
	var alts []string
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case ',':
			if depth == 1 {
				alts = append(alts, s[start:i])
				start = i + 1
			}
		case '}':
			if depth--; depth > 0 {
				continue
			}
			if alts == nil {
				seq, err := braceRange(s[start:i])
				return seq, i, err
			}
			return append(alts, s[start:i]), i, nil
		}
	}
	return nil, 0, nil
}

// braceRange expands a range body: 1..4, 4..1, 08..10 (zero-padded) or
// a..c. It returns nil when body is not a range.
func braceRange(body string) ([]string, error) {
	lo, hi, _ := strings.Cut(body, "..")
	first, last, format := rangeEnds(lo, hi)
	if format == "" {
		return nil, nil
	}
	step := int64(1)
	if first > last {
		step = -1
	}
	if (last-first)*step >= maxExpandedHosts {
		return nil, errTooManyHosts
	}
	var out []string
	for n := first; n != last+step; n += step {
		out = append(out, fmt.Sprintf(format, n))
	}
	return out, nil
}

// rangeEnds reads the ends of a range: two numbers or two letters. format
// is empty when they are neither.
func rangeEnds(lo, hi string) (first, last int64, format string) {
	// 32-bit ends keep last-first from overflowing.
	a, errA := strconv.ParseInt(lo, 10, 32)
	b, errB := strconv.ParseInt(hi, 10, 32)
	switch {
	case errA == nil && errB == nil && (zeroPadded(lo) || zeroPadded(hi)):
		return a, b, fmt.Sprintf("%%0%dd", max(len(lo), len(hi)))
	case errA == nil && errB == nil:
		return a, b, "%d"
	case isLetter(lo) && isLetter(hi):
		return int64(lo[0]), int64(hi[0]), "%c"
	}
	return 0, 0, ""
}

func zeroPadded(s string) bool { return len(s) > 1 && s[0] == '0' }

func isLetter(s string) bool { return len(s) == 1 && unicode.IsLetter(rune(s[0])) }
