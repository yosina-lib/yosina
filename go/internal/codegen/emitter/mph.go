package emitter

import (
	"bytes"
	"sort"

	"github.com/alecthomas/mph"
)

// mphSeed is the fixed RNG seed used when building perfect hash tables, so
// that the generated data.bin files are byte-for-byte reproducible.
const mphSeed int64 = 0x596f73696e61 // "Yosina"

type mphEntry struct {
	key   []byte
	value []byte
}

// deterministicMPHBuilder wraps mph.CHDBuilder so that the built table does
// not depend on the order entries were added in (which is often Go's random
// map iteration order) or on the wall clock (mph seeds its RNG with the
// current time unless told otherwise).
type deterministicMPHBuilder struct {
	entries []mphEntry
}

func newMPHBuilder() *deterministicMPHBuilder {
	return &deterministicMPHBuilder{}
}

// Add records a key/value pair. Both slices are copied, so callers may reuse
// their buffers.
func (b *deterministicMPHBuilder) Add(key []byte, value []byte) {
	b.entries = append(b.entries, mphEntry{
		key:   bytes.Clone(key),
		value: bytes.Clone(value),
	})
}

// Build sorts the entries by key and builds the table with a fixed seed.
func (b *deterministicMPHBuilder) Build() (*mph.CHD, error) {
	sort.Slice(b.entries, func(i, j int) bool {
		return bytes.Compare(b.entries[i].key, b.entries[j].key) < 0
	})
	mb := mph.Builder()
	mb.Seed(mphSeed)
	for _, e := range b.entries {
		mb.Add(e.key, e.value)
	}
	return mb.Build()
}
