// Command silver-sentences reads prose, a paragraph per line, and writes its
// sentences as prose tokenizes them: a JSON array of words per line. A model
// that tags them, word for word, makes training data the tagger will read the
// same way; see tag/lang/silver.
//
//	go run ./cmd/silver-sentences < paragraphs.txt > sentences.jsonl
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"github.com/jdkato/prose/v3"
)

// Sentences outside these lengths are fragments or lists run together.
const minWords, maxWords = 4, 80

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<20)
	out := bufio.NewWriter(os.Stdout)
	enc := json.NewEncoder(out)

	for in.Scan() {
		doc, err := prose.NewDocument(in.Text(), prose.WithTagging(false), prose.WithExtraction(false))
		if err != nil {
			continue
		}
		for _, s := range doc.Sentences() {
			sent, serr := prose.NewDocument(s.Text,
				prose.WithTagging(false), prose.WithExtraction(false), prose.WithSegmentation(false))
			if serr != nil {
				continue
			}
			var words []string
			for _, t := range sent.Tokens() {
				words = append(words, t.Text)
			}
			if len(words) >= minWords && len(words) <= maxWords {
				_ = enc.Encode(words)
			}
		}
	}
	if err := in.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "silver-sentences:", err)
		os.Exit(1)
	}
	if err := out.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "silver-sentences:", err)
		os.Exit(1)
	}
}
