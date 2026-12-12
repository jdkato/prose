//go:build prose_nomodel

package tag_test

import (
	"errors"
	"os"
	"testing"

	"github.com/jdkato/prose/v3/strcase"
	"github.com/jdkato/prose/v3/tag"
)

func TestNoModel(t *testing.T) {
	if _, err := tag.New(); !errors.Is(err, tag.ErrNoModel) {
		t.Fatalf("New() error = %v, want ErrNoModel", err)
	}

	data, err := os.ReadFile("aptagmodel/en.bin")
	if err != nil {
		t.Fatal(err)
	}
	tg, err := tag.FromBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := tg.Tag([]string{"A", "fast", "linter"}); len(got) != 3 {
		t.Fatalf("got %d tokens, want 3", len(got))
	}

	tag.SetEnglish(data)
	t.Cleanup(func() { tag.SetEnglish(nil) })
	if _, err = tag.New(); err != nil {
		t.Fatalf("New() after SetEnglish: %v", err)
	}
	if got := strcase.NewTitleConverter(strcase.APStyle).Convert("a guide for the linter"); got != "A Guide for the Linter" {
		t.Errorf("title case with a supplied model = %q", got)
	}
}
