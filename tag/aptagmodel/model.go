//go:build !prose_nomodel

package aptagmodel

import _ "embed"

// English is the built-in English model, in prose's flat tagger format.
//
// It is read-only. Callers must not modify it: prose/v3/tag slices feature
// strings directly out of these bytes rather than copying them.
//
//go:embed en.bin
var English []byte
