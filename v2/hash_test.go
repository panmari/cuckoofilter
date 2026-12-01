package cuckoo

import (
	"encoding/binary"
	"testing"

	"github.com/zeebo/xxh3"
)

func TestAltIndexInvolution(t *testing.T) {
	const mask = 1<<20 - 1
	data := []byte("seif")
	i8, fp8 := indexAndFingerprint8(data, mask)
	i16, fp16 := indexAndFingerprint16(data, mask)
	i32, fp32 := indexAndFingerprint32(data, mask)
	for _, tc := range []struct {
		name string
		i    uint
		alt  func(uint) uint
	}{
		{"8", i8, func(i uint) uint { return altIndex8(fp8, i, mask) }},
		{"16", i16, func(i uint) uint { return altIndex16(fp16, i, mask) }},
		{"32", i32, func(i uint) uint { return altIndex32(fp32, i, mask) }},
	} {
		if got := tc.alt(tc.alt(tc.i)); got != tc.i {
			t.Errorf("%s: alt(alt(%d)) = %d", tc.name, tc.i, got)
		}
	}
}

func TestAltHash16MatchesXXH3(t *testing.T) {
	b := make([]byte, 2)
	for i := 0; i <= maxFP16; i++ {
		binary.LittleEndian.PutUint16(b, uint16(i))
		if want, got := uint(xxh3.Hash(b)), altHash16(fingerprint16(i)); got != want {
			t.Fatalf("altHash16(%d) = %x, want %x", i, got, want)
		}
	}
}
