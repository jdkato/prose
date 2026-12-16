package tag

import (
	"strings"
	"testing"
)

// A word the training data only ever saw as a noun is a verb where only a
// verb fits, and a noun everywhere else.
func TestCommandsAreVerbs(t *testing.T) {
	tagger, err := New()
	if err != nil {
		t.Skip(err)
	}
	cases := []struct {
		text string
		word int
		want string
	}{
		{"Label the valve .", 0, "VB"},
		{"Service the pump .", 0, "VB"},
		{"Close the door .", 0, "VB"},
		{"Then oil the pump .", 1, "VB"},
		{"Do not label the valve .", 2, "VB"},
		{"You can label the valve .", 2, "VB"},
		{"The label the operator reads is red .", 1, "NN"},
		{"Appendix A lists the parts .", 0, "NN"},
		{"Half the time is lost .", 0, "PDT"},
		{"Ivan the Great ruled .", 0, "NNP"},
		{"Read the label on the valve .", 2, "NN"},
	}
	for _, c := range cases {
		got := tagger.Tag(strings.Fields(c.text))[c.word].Tag
		if got != c.want {
			t.Errorf("%q: word %d is %s, want %s", c.text, c.word, got, c.want)
		}
	}
}
