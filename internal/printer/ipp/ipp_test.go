package ipp

import (
	"testing"
)

// The answer comes from a local program, but a damaged one must not crash us.
func FuzzDecode(f *testing.F) {
	f.Add([]byte{2, 0, 0, 0, 0, 0, 0, 1, 4, 0x21, 0, 1, 'a', 0, 4, 0, 0, 0, 5, 3})
	f.Add([]byte{2, 0, 0, 0, 0, 0, 0, 1, 4, 0x34, 0, 1, 'c', 0, 0, 0x4a, 0, 0, 0, 1, 'x', 0x21, 0, 0, 0, 4, 0, 0, 0, 7, 0x37, 0, 0, 0, 0, 3})
	f.Fuzz(func(_ *testing.T, b []byte) { _, _ = decode(b) })
}

func TestDecodeCollection(t *testing.T) {
	g, err := decode([]byte{2, 0, 0, 0, 0, 0, 0, 1, 4, 0x34, 0, 1, 'c', 0, 0, 0x4a, 0, 0, 0, 1, 'x', 0x21, 0, 0, 0, 4, 0, 0, 0, 7, 0x37, 0, 0, 0, 0, 3})
	if err != nil || g[0]["c"][0].(Group).Int("x") != 7 {
		t.Fatalf("%v %v", g, err)
	}
}
