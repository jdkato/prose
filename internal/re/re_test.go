package re_test

import (
	"slices"
	"testing"

	"github.com/jdkato/prose/v3/internal/re"
)

// The one-letter Unicode class forms (\pL, \pN, \PL) failed to compile on the
// regexp2 fork prose used to depend on. They are valid in regexp/syntax, so
// callers reasonably expect them to work.
//
// See https://github.com/dlclark/regexp2/issues/65.
func TestUnicodeClassShorthand(t *testing.T) {
	cases := []struct {
		pattern string
		input   string
		want    bool
	}{
		{`\pL+`, "abc", true},
		{`\pN+`, "123", true},
		{`\PL+`, "123", true},
		{`\p{Greek}+`, "αβγ", true},
		{`\p{Han}+`, "漢字", true},
		{`\p{Cyrillic}+`, "привет", true},
		{`\pL+`, "123", false},
	}

	for _, c := range cases {
		r, err := re.Compile(c.pattern)
		if err != nil {
			t.Errorf("Compile(%q): %v", c.pattern, err)
			continue
		}
		if got := r.MatchString(c.input); got != c.want {
			t.Errorf("%q against %q: got %v, want %v", c.pattern, c.input, got, c.want)
		}
	}
}

// Lookarounds and backreferences are why prose uses regexp2 rather than the
// standard library for caller-supplied patterns.
func TestBeyondRE2Syntax(t *testing.T) {
	for _, pattern := range []string{`(?=foo)\w+`, `(?<=foo)bar`, `(\w)\1`} {
		if _, err := re.Compile(pattern); err != nil {
			t.Errorf("Compile(%q): %v", pattern, err)
		}
	}
}

// Bounds are in bytes, whatever the text before and inside a match holds.
func TestFindAllStringIndex(t *testing.T) {
	r := re.MustCompile(`[\p{L}]+`)
	for _, s := range []string{"", "&", "a b", "€5 Über größe & 🎉 done", "bad \xff byte é x"} {
		var got []string
		for _, loc := range r.FindAllStringIndex(s, -1) {
			got = append(got, s[loc[0]:loc[1]])
		}
		if want := r.FindAllString(s, -1); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", s, got, want)
		}
	}
	if got := r.FindAllStringIndex("a b c", 2); len(got) != 2 {
		t.Errorf("got %d matches, want 2", len(got))
	}
	if got := r.FindAllStringIndex("a", 0); got != nil {
		t.Errorf("got %v, want none", got)
	}
}
