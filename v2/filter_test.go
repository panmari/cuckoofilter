package cuckoo

import (
	"bytes"
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

type variant struct {
	width    int
	new      func(int) Filter
	unpadded func(int) Filter
	maxFPR   float64
}

var variants = []variant{
	{8, func(n int) Filter { return NewFilter8(n) }, func(n int) Filter { return NewFilter8Unpadded(n) }, 0.04},
	{16, func(n int) Filter { return NewFilter16(n) }, func(n int) Filter { return NewFilter16Unpadded(n) }, 2e-4},
	{32, func(n int) Filter { return NewFilter32(n) }, func(n int) Filter { return NewFilter32Unpadded(n) }, 2e-6},
}

func forEachVariant(t *testing.T, fn func(t *testing.T, v variant)) {
	for _, v := range variants {
		t.Run(fmt.Sprint(v.width), func(t *testing.T) {
			fn(t, v)
		})
	}
}

func randomKeys(seed int64, n int) [][]byte {
	rng := rand.New(rand.NewSource(seed))
	keys := make([][]byte, n)
	for i := range keys {
		keys[i] = make([]byte, 16)
		rng.Read(keys[i])
	}
	return keys
}

func TestInsertLookupDelete(t *testing.T) {
	forEachVariant(t, func(t *testing.T, v variant) {
		f := v.new(8)
		for _, w := range []string{"one", "two", "three"} {
			if !f.Insert([]byte(w)) {
				t.Fatalf("Insert(%q) failed", w)
			}
		}
		for _, tc := range []struct {
			word string
			want bool
		}{{"one", true}, {"two", true}, {"three", true}, {"four", false}, {"five", false}} {
			if got := f.Lookup([]byte(tc.word)); got != tc.want {
				t.Errorf("Lookup(%q) = %v, want %v", tc.word, got, tc.want)
			}
			if got := f.Delete([]byte(tc.word)); got != tc.want {
				t.Errorf("Delete(%q) = %v, want %v", tc.word, got, tc.want)
			}
		}
		if f.Count() != 0 || f.LoadFactor() != 0 {
			t.Errorf("after deleting all: Count() = %d, LoadFactor() = %f", f.Count(), f.LoadFactor())
		}
	})
}

func TestDeleteMultipleSame(t *testing.T) {
	forEachVariant(t, func(t *testing.T, v variant) {
		f := v.new(4)
		item := []byte("some_item")
		// Only bucketSize copies are guaranteed to fit: both indices may coincide.
		for i := 0; i < bucketSize; i++ {
			if !f.Insert(item) {
				t.Fatal("Insert failed")
			}
		}
		for want := bucketSize - 1; want >= 0; want-- {
			if !f.Delete(item) || f.Count() != want {
				t.Fatalf("Delete: Count() = %d, want %d", f.Count(), want)
			}
		}
		if f.Delete(item) {
			t.Error("Delete succeeded on empty filter")
		}
	})
}

func TestNoFalseNegatives(t *testing.T) {
	forEachVariant(t, func(t *testing.T, v variant) {
		const n = 100000
		f := v.new(n)
		keys := randomKeys(1, n)
		for _, k := range keys {
			if !f.Insert(k) {
				t.Fatal("Insert failed")
			}
		}
		for _, k := range keys {
			if !f.Lookup(k) {
				t.Fatalf("false negative for %x", k)
			}
		}
		f.Reset()
		if f.Count() != 0 || f.Lookup(keys[0]) {
			t.Error("Reset did not empty the filter")
		}
	})
}

func TestFalsePositiveRate(t *testing.T) {
	forEachVariant(t, func(t *testing.T, v variant) {
		const n = 100000
		f := v.new(n)
		for _, k := range randomKeys(1, n) {
			f.Insert(k)
		}
		const probes = 1000000
		fp := 0
		for _, k := range randomKeys(2, probes) {
			if f.Lookup(k) {
				fp++
			}
		}
		if rate := float64(fp) / probes; rate > v.maxFPR {
			t.Errorf("false positive rate %g, want <= %g", rate, v.maxFPR)
		}
	})
}

func TestHighLoad(t *testing.T) {
	forEachVariant(t, func(t *testing.T, v variant) {
		f := v.unpadded(1 << 16)
		for _, k := range randomKeys(1, 1<<16) {
			if !f.Insert(k) {
				break
			}
		}
		if lf := f.LoadFactor(); lf < 0.9 {
			t.Errorf("first insert failure at load factor %f, want >= 0.9", lf)
		}
	})
}

func TestEncodeDecode(t *testing.T) {
	forEachVariant(t, func(t *testing.T, v variant) {
		f := v.new(1000)
		for _, k := range randomKeys(1, 1100) {
			f.Insert(k)
		}
		enc, err := f.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(enc)
		if err != nil {
			t.Fatal(err)
		}
		if reflect.TypeOf(got) != reflect.TypeOf(f) {
			t.Fatalf("Decode returned %T, want %T", got, f)
		}
		if !reflect.DeepEqual(got, f) {
			t.Error("decoded filter differs from original")
		}
		prefix := []byte("prefix")
		app, _ := got.AppendBinary(prefix)
		if !bytes.Equal(app[len(prefix):], enc) {
			t.Error("AppendBinary differs from MarshalBinary")
		}
	})
}

func TestDecodeErrors(t *testing.T) {
	valid, _ := NewFilter16(16).MarshalBinary()
	mutate := func(fn func([]byte) []byte) []byte {
		return fn(bytes.Clone(valid))
	}
	for name, data := range map[string][]byte{
		"empty":       nil,
		"short":       valid[:3],
		"magic":       mutate(func(b []byte) []byte { b[0] = 'X'; return b }),
		"version":     mutate(func(b []byte) []byte { b[2] = 2; return b }),
		"width":       mutate(func(b []byte) []byte { b[3] = 64; return b }),
		"truncated":   valid[:len(valid)-1],
		"trailing":    append(bytes.Clone(valid), 0),
		"no buckets":  valid[:headerSize+8],
		"not pow2":    append(bytes.Clone(valid[:headerSize]), make([]byte, 3*bucket16Bytes+8)...),
		"v1 encoding": NewFilter16(16).AppendV1(nil),
	} {
		t.Run(name, func(t *testing.T) {
			f, err := Decode(data)
			if err == nil {
				t.Errorf("Decode succeeded with %T", f)
			}
		})
	}

	if err := new(Filter8).UnmarshalBinary(valid); err == nil {
		t.Error("Filter8.UnmarshalBinary accepted a Filter16 encoding")
	}
}

func TestV1RoundTrip(t *testing.T) {
	f := NewFilter16(1000)
	for _, k := range randomKeys(1, 900) {
		f.Insert(k)
	}
	enc := f.AppendV1(nil)
	got, err := DecodeV1(enc)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, f) {
		t.Error("DecodeV1 differs from original")
	}
	if _, err := DecodeV1(enc[:7]); err == nil {
		t.Error("DecodeV1 accepted short input")
	}
	if _, err := DecodeV1(make([]byte, 3*bucket16Bytes+8)); err == nil {
		t.Error("DecodeV1 accepted non power of 2 bucket count")
	}
}
