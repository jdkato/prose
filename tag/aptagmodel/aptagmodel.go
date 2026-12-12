// Package aptagmodel holds the embedded English averaged-perceptron model.
//
// It is a data leaf on purpose: it exports bytes and imports nothing. Keeping
// it dependency-free means a consumer that never tags text never links the
// model in, and the ~3 MB stays out of their binary entirely. Enforced by
// TestTaggerDoesNotLinkForeignModels in the parent package.
//
// Building with the prose_nomodel tag leaves the model out, for a consumer
// that loads it at run time; English is then empty.
//
// The bytes are in the flat format defined by prose's internal/flat package,
// which prose/v3/tag knows how to read.
package aptagmodel
