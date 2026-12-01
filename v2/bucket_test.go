package cuckoo

import (
	"math/rand"
	"slices"
	"testing"
)

type fingerprint interface {
	fingerprint8 | fingerprint16 | fingerprint32
}

type bucketPtr[F fingerprint, B any] interface {
	*B
	insert(F) bool
	delete(F) bool
	swap(uint64, F) F
	nullsCount() int
}

func TestBucket(t *testing.T) {
	t.Run("8", func(t *testing.T) {
		testBucket[fingerprint8, bucket8](t, maxFP8, func(b bucket8, fp fingerprint8) bool { return b.probe(fp) != 0 })
	})
	t.Run("16", func(t *testing.T) {
		testBucket[fingerprint16, bucket16](t, maxFP16, func(b bucket16, fp fingerprint16) bool { return b.probe(fp) != 0 })
	})
	t.Run("32", func(t *testing.T) {
		testBucket[fingerprint32, bucket32](t, maxFP32, func(b bucket32, fp fingerprint32) bool { return b.probe(fp) != 0 })
	})
}

// testBucket checks a bucket against a multiset model under random
// operations, biased toward extreme fingerprints that stress the SWAR masks.
func testBucket[F fingerprint, B any, P bucketPtr[F, B]](t *testing.T, maxFP F, contains func(B, F) bool) {
	rng := rand.New(rand.NewSource(1))
	randFP := func() F {
		switch rng.Intn(4) {
		case 0:
			return maxFP
		case 1:
			return F(1 + rng.Intn(3))
		case 2:
			return maxFP>>1 + F(rng.Intn(3))
		}
		return F(1 + rng.Uint64()%uint64(maxFP))
	}

	var b B
	var model []F
	for op := 0; op < 200000; op++ {
		fp := randFP()
		switch rng.Intn(3) {
		case 0:
			want := len(model) < bucketSize
			if got := P(&b).insert(fp); got != want {
				t.Fatalf("insert(%d) = %v, want %v, model %v", fp, got, want, model)
			}
			if want {
				model = append(model, fp)
			}
		case 1:
			i := slices.Index(model, fp)
			if got := P(&b).delete(fp); got != (i >= 0) {
				t.Fatalf("delete(%d) = %v, model %v", fp, got, model)
			}
			if i >= 0 {
				model = slices.Delete(model, i, i+1)
			}
		case 2:
			if got, want := contains(b, fp), slices.Contains(model, fp); got != want {
				t.Fatalf("contains(%d) = %v, want %v, model %v", fp, got, want, model)
			}
		}
		if got, want := P(&b).nullsCount(), bucketSize-len(model); got != want {
			t.Fatalf("nullsCount() = %d, want %d, model %v", got, want, model)
		}
	}

	var full B
	for j := F(0); j < bucketSize; j++ {
		P(&full).insert(maxFP - j)
	}
	for j := uint64(0); j < bucketSize; j++ {
		b := full
		prev := P(&b).swap(j, 1)
		if !contains(b, 1) || contains(b, prev) {
			t.Fatalf("swap(%d) left wrong contents", j)
		}
		if P(&b).swap(j, prev) != 1 || any(b) != any(full) {
			t.Fatalf("swap(%d) did not restore slot", j)
		}
	}
}
