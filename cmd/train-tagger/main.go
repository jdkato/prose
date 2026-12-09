// Command train-tagger trains a part-of-speech model for prose from CoNLL-U
// treebanks, such as those of Universal Dependencies.
//
// Usage:
//
//	go run ./cmd/train-tagger -lang de -train de_gsd-ud-train.conllu \
//	    -dev de_gsd-ud-dev.conllu -test de_gsd-ud-test.conllu \
//	    -source "UD German-GSD r2.15" -license "CC BY-SA 4.0" \
//	    -out tag/lang/de/de.bin
//
// Several training files may be given, separated by commas. The model is
// evaluated on the dev and test files, through the same tagger that will read
// it in production, so the reported accuracy is what a user gets.
//
// With -eval and no -train, an existing model is evaluated instead.
//
// -join-hyphens reads "well-known" as one token where the treebank splits it,
// for a tokenizer that keeps hyphens, as prose's does.
//
// -closed names closed-class tags, comma-separated, such as "DT,PDT,CC". The words the training
// data gives each are stored in the model, and the tagger gives those tags to
// no other word.
//
// -split-ranges keeps a multiword token's words ("Elena" and "'s") wherever
// prose's tokenizer splits its surface form the same way, so the model learns
// the clitics it will be handed.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/jdkato/prose/v3/internal/conllu"
	"github.com/jdkato/prose/v3/internal/flat"
	"github.com/jdkato/prose/v3/internal/perceptron"
	"github.com/jdkato/prose/v3/tag"
	"github.com/jdkato/prose/v3/tokenize"
)

func main() {
	var (
		lang     = flag.String("lang", "", "BCP 47 language tag the model is for (required)")
		train    = flag.String("train", "", "comma-separated CoNLL-U training files")
		dev      = flag.String("dev", "", "comma-separated CoNLL-U development files, for reporting")
		test     = flag.String("test", "", "comma-separated CoNLL-U test files, for reporting")
		out      = flag.String("out", "", "where to write the model")
		eval     = flag.String("eval", "", "an existing model to evaluate instead of training")
		source   = flag.String("source", "", "description of the training data, stored in the model")
		license  = flag.String("license", "", "license of the training data, stored in the model")
		iters    = flag.Int("iter", 5, "training passes")
		prune    = flag.Float64("prune", 0.5, "drop averaged weights below this magnitude")
		minCount = flag.Int("min-count", 2, "drop features seen fewer times than this")
		minFreq  = flag.Int("min-freq", 20, "give a word its tag outright once it is seen this often with one tag")
		seed     = flag.Int64("seed", 1, "shuffle seed")
		template = flag.Int("template", int(perceptron.TemplateRunes), "feature template")
		xpos     = flag.Bool("xpos", false, "train on the language-specific XPOS column rather than UPOS")
		hyphens  = flag.Bool("join-hyphens", false, "read a hyphenated span written without spaces as one token")
		ranges   = flag.Bool("split-ranges", false, "keep a multiword token's words where prose's tokenizer splits it the same way")
		closed   = flag.String("closed", "", "comma-separated closed-class tags, given only to the words training gives them")
	)
	flag.Parse()

	if *lang == "" {
		fatal("-lang is required")
	}

	opt := conllu.Options{JoinHyphens: *hyphens}
	if *ranges {
		tok := tokenize.New()
		opt.Split = func(form string) []string {
			toks := tok.Tokenize(form)
			out := make([]string, len(toks))
			for i, t := range toks {
				out[i] = t.Text
			}
			return out
		}
	}
	col := conllu.UPOS
	if *xpos {
		col = conllu.XPOS
	}

	var tagger *tag.Tagger
	var size int

	switch {
	case *eval != "":
		data, err := os.ReadFile(*eval)
		if err != nil {
			fatal(err)
		}
		tagger, err = tag.FromBytes(data)
		if err != nil {
			fatal(err)
		}
		size = len(data)

	case *train != "":
		sents := read(*train, col, opt)
		fmt.Fprintf(os.Stderr, "training on %d sentences, %d tokens\n", len(sents), tokens(sents))

		tagset := tag.Universal
		if *xpos {
			tagset = tag.Penn
		}

		started := time.Now()
		src, stats, err := perceptron.Train(toPerceptron(sents), perceptron.Options{
			Template:   perceptron.Template(*template),
			Iterations: *iters,
			Seed:       *seed,
			Prune:      *prune,
			MinCount:   *minCount,
			MinFreq:    *minFreq,
			Fixed:      fixedFor(tagset),
			Progress: func(pass int, acc float64) {
				fmt.Fprintf(os.Stderr, "  pass %d: %.2f%% on training data\n", pass, acc*100)
			},
		})
		if err != nil {
			fatal(err)
		}
		if c := closedWords(sents, strings.FieldsFunc(*closed, func(r rune) bool { return r == ',' })); c != "" {
			src.Meta[flat.MetaClosed] = c
		}
		src.Meta[flat.MetaLanguage] = *lang
		src.Meta[flat.MetaTagset] = tagset
		if *source != "" {
			src.Meta[flat.MetaSource] = *source
		}
		if *license != "" {
			src.Meta[flat.MetaLicense] = *license
		}

		data, err := flat.Marshal(*src)
		if err != nil {
			fatal(err)
		}
		size = len(data)
		fmt.Fprintf(os.Stderr, "trained in %s: %d classes, %d features, %d weights, %d fixed words, %.1f MB\n",
			time.Since(started).Round(time.Second), stats.Classes, stats.Features, stats.Pairs, stats.TagMap,
			float64(size)/1e6)

		if *out != "" {
			if err := os.WriteFile(*out, data, 0o644); err != nil { //nolint:gosec // a model file is public data
				fatal(err)
			}
		}

		// Evaluate through the production reader, not the trainer's own
		// weights: that proves the file round-trips.
		tagger, err = tag.FromBytes(data)
		if err != nil {
			fatal(err)
		}

	default:
		fatal("give -train to train a model or -eval to evaluate one")
	}

	fmt.Printf("lang=%s tagset=%s size=%d\n", tagger.Language(), tagger.Tagset(), size)
	for _, set := range []struct{ name, files string }{{"dev", *dev}, {"test", *test}} {
		if set.files == "" {
			continue
		}
		sents := read(set.files, col, opt)
		right, total := accuracy(tagger, sents)
		fmt.Printf("%s: %.2f%% (%d/%d tokens)\n", set.name, 100*float64(right)/float64(total), right, total)
	}
}

func read(files string, col conllu.Column, opt conllu.Options) []conllu.Sentence {
	var all []conllu.Sentence
	for _, path := range strings.Split(files, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		sents, err := conllu.ReadFile(path, col, opt)
		if err != nil {
			fatal(err)
		}
		all = append(all, sents...)
	}
	if len(all) == 0 {
		fatal("no sentences in " + files)
	}
	return all
}

func tokens(sents []conllu.Sentence) int {
	n := 0
	for _, s := range sents {
		n += len(s.Words)
	}
	return n
}

// closedWords lists, for each tag in tags, the lower-cased words the training
// data gives it, in the flat.MetaClosed form.
func closedWords(sents []conllu.Sentence, tags []string) string {
	words := map[string]map[string]bool{}
	for _, t := range tags {
		words[t] = map[string]bool{}
	}
	for _, s := range sents {
		for i, t := range s.Tags {
			if set, ok := words[t]; ok {
				set[strings.ToLower(s.Words[i])] = true
			}
		}
	}

	groups := make([]string, 0, len(tags))
	for _, t := range tags {
		list := make([]string, 0, len(words[t]))
		for w := range words[t] {
			if !strings.ContainsAny(w, " ;") {
				list = append(list, w)
			}
		}
		sort.Strings(list)
		groups = append(groups, t+" "+strings.Join(list, " "))
	}
	return strings.Join(groups, ";")
}

func toPerceptron(sents []conllu.Sentence) []perceptron.Sentence {
	out := make([]perceptron.Sentence, len(sents))
	for i, s := range sents {
		out[i] = perceptron.Sentence{Words: s.Words, Tags: s.Tags}
	}
	return out
}

// fixedFor mirrors the tagger's own short-circuits, so training sees the tag
// sequence tagging will.
func fixedFor(tagset string) func(string) (string, bool) {
	data, err := flat.Marshal(flat.Source{
		Weights: map[string]map[string]float64{"bias": {"X": 0}},
		Classes: []string{"X"},
		Meta:    map[string]string{flat.MetaTagset: tagset},
	})
	if err != nil {
		fatal(err)
	}
	probe, err := tag.FromBytes(data)
	if err != nil {
		fatal(err)
	}
	return func(word string) (string, bool) {
		toks := probe.Tag([]string{word})
		if toks[0].Tag == "X" {
			return "", false
		}
		return toks[0].Tag, true
	}
}

func accuracy(t *tag.Tagger, sents []conllu.Sentence) (right, total int) {
	for _, s := range sents {
		toks := t.Tag(s.Words)
		for i, tok := range toks {
			if tok.Tag == s.Tags[i] {
				right++
			}
			total++
		}
	}
	return right, total
}

func fatal(v any) {
	fmt.Fprintln(os.Stderr, "train-tagger:", v)
	os.Exit(1)
}
