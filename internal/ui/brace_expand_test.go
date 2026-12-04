package ui

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestExpandHosts(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"a  user@b", []string{"a", "user@b"}},
		{"example0{1..4}.prod.com", []string{
			"example01.prod.com", "example02.prod.com", "example03.prod.com", "example04.prod.com"}},
		{"example0{1,4,6}.prod.com", []string{
			"example01.prod.com", "example04.prod.com", "example06.prod.com"}},
		{"root@web{1..2} db", []string{"root@web1", "root@web2", "db"}},
		{"n{3..1}", []string{"n3", "n2", "n1"}},
		{"n{08..10}", []string{"n08", "n09", "n10"}},
		{"n{8..010}", []string{"n008", "n009", "n010"}},
		{"n{0..10}", hostRange("n", 0, 10)}, // a lone 0 is not padding
		{"n{a..c}", []string{"na", "nb", "nc"}},
		{"{a,b}{1,2}", []string{"a1", "a2", "b1", "b2"}},
		{"x{a,b{1..2}}y", []string{"xay", "xb1y", "xb2y"}},
		{"x{a,}", []string{"xa", "x"}},
		// Not a brace group: no match, no comma, no range. Bash keeps these.
		{"x{a}y {} x{ x} [::1]:22", []string{"x{a}y", "{}", "x{", "x}", "[::1]:22"}},
		{"x{1..a} x{1..2..3}", []string{"x{1..a}", "x{1..2..3}"}},
		{"{x{a,b}}", []string{"{xa}", "{xb}"}},
		{"n{1..1000}", hostRange("n", 1, 1000)},
	}
	for _, c := range cases {
		got, err := expandHosts(c.text)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("expandHosts(%q) = %q, %v; want %q", c.text, got, err, c.want)
		}
	}
}

func TestExpandHostsRefusesTooManyHosts(t *testing.T) {
	for _, text := range []string{
		"n{1..1001}",
		"n{-2147483648..2147483647}",
		"n{1..40}{1..40}",
		"{a,b}{1..2000}",
		"{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}{a,b}",
		strings.Repeat("n{1..500} ", 3),
	} {
		if got, err := expandHosts(text); err == nil {
			t.Errorf("expandHosts(%q) = %d hosts, want an error", text, len(got))
		}
	}
}

// hostRange returns prefix+from .. prefix+to.
func hostRange(prefix string, from, to int) []string {
	var out []string
	for n := from; n <= to; n++ {
		out = append(out, prefix+strconv.Itoa(n))
	}
	return out
}
