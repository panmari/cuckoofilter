package cuckoo

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"testing"
)

// v1GoldenHash must equal goldenHash in the root package: Filter16 encoded with
// AppendV1 is the v1 filter.
const v1GoldenHash = "03cacb3758df8c768f324a50368195a4c1030f655320aa71df752d992f1ed224"

// Hashes of the v2 encoding, produced when v2 was introduced. A mismatch means
// previously encoded filters will no longer decode or look up correctly.
var goldenHashes = map[int]string{
	8:  "4940fbb4697aeb9272d602f5561700b909bc27d5762b327d109a12929bcb9d0f",
	16: "1552b50e2338b5f613f07c07def729f160b7fa8da2db449e27c6ff265c86ed57",
	32: "55241f404b63752fe9ad34964748dd6f3acdd2c731c455d04d135f6d71fead05",
}

// goldenRun mirrors the harness in the root golden_test.go.
func goldenRun(newFilter func(int) Filter, encode func(Filter) []byte) string {
	h := sha256.New()
	rng := rand.New(rand.NewSource(1))
	key := func() []byte {
		b := make([]byte, 16+rng.Intn(240))
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		return b
	}
	result := func(ok bool) {
		if ok {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}

	for _, size := range []int{8, 1000, 100000} {
		f := newFilter(size)
		var keys [][]byte
		// Overfill to exercise kickouts and failed inserts.
		for i := 0; i < size*11/10; i++ {
			k := key()
			keys = append(keys, k)
			result(f.Insert(k))
		}
		for i := 0; i < len(keys); i += 3 {
			result(f.Delete(keys[i]))
		}
		for i := 0; i < 20000; i++ {
			k := key()
			if i%2 == 0 {
				k = keys[rng.Intn(len(keys))]
			}
			result(f.Lookup(k))
		}
		h.Write(encode(f))
		h.Write(binary.LittleEndian.AppendUint64(nil, uint64(f.Count())))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func TestGoldenV1(t *testing.T) {
	got := goldenRun(
		func(n int) Filter { return NewFilter16(n) },
		func(f Filter) []byte { return f.(*Filter16).AppendV1(nil) },
	)
	if got != v1GoldenHash {
		t.Errorf("golden hash = %s, want %s", got, v1GoldenHash)
	}
}

func TestGolden(t *testing.T) {
	forEachVariant(t, func(t *testing.T, v variant) {
		got := goldenRun(v.new, func(f Filter) []byte {
			b, _ := f.MarshalBinary()
			return b
		})
		if want := goldenHashes[v.width]; got != want {
			t.Errorf("golden hash = %s, want %s", got, want)
		}
	})
}
