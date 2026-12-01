package tag

import "testing"

// The closed-class lists hold words, so only a word of letters is checked
// against them; a token with punctuation in it is left to the model.
func TestAllLetters(t *testing.T) {
	for word, want := range map[string]bool{
		"write": true, "Straße": true, "'It": false, "It--it": false, "co-op": false, "": false,
	} {
		if got := allLetters(word); got != want {
			t.Errorf("allLetters(%q) = %v, want %v", word, got, want)
		}
	}
}

func TestParseClosed(t *testing.T) {
	got := parseClosed("PDT all such;XX nope;DT", []string{"NN", "PDT", "DT"})
	if len(got) != 1 || !got[1]["all"] || !got[1]["such"] || got[1]["write"] {
		t.Errorf("parseClosed = %v, want PDT (class 1) with all and such", got)
	}
	if parseClosed("", []string{"NN"}) != nil {
		t.Error("an empty list should parse to nil")
	}
}

// A word written like a name in code is a proper noun, whatever it ends in.
func TestIsCamelCase(t *testing.T) {
	for word, want := range map[string]bool{
		"QString": true, "QSettings": true, "QTimer": true, "getString": true,
		"iPhone": false, "eBooks": false, "McCarthy": true, "HttpClient": true, "OAuth": true,
		"URLs": false, "APIs": false, "CCed": false, "DMing": false, "IPv6": false,
		"String": false, "string": false, "NASA": false, "Q-String": false, "x86": false,
	} {
		if got := isCamelCase(word); got != want {
			t.Errorf("isCamelCase(%q) = %v, want %v", word, got, want)
		}
	}
}

func TestCamelCaseIsProperNoun(t *testing.T) {
	tagger, err := New()
	if err != nil {
		t.Fatal(err)
	}
	words := []string{"Standard", "types", "such", "as", "QSize", ",", "QColor", "and", "QString", "can", "all", "be", "stored", "."}
	for _, tok := range tagger.Tag(words) {
		if (tok.Text == "QSize" || tok.Text == "QColor" || tok.Text == "QString") && tok.Tag != "NNP" {
			t.Errorf("%s/%s, want NNP", tok.Text, tok.Tag)
		}
	}
	for _, tok := range tagger.Tag([]string{"The", "thread", "is", "emitting", "signals", "."}) {
		if tok.Text == "emitting" && tok.Tag != "VBG" {
			t.Errorf("emitting/%s, want VBG", tok.Tag)
		}
	}
}
