package cuckoo

import (
	"fmt"
	"math/rand"
	"testing"
)

// benchmarkKeys matches the root package: lengths in [16, 256] averaging ~80 bytes.
func benchmarkKeys(size int) [][]byte {
	rng := rand.New(rand.NewSource(int64(size)))
	keys := make([][]byte, size)
	for i := range keys {
		n := min(16+int(rng.ExpFloat64()*65.5), 256)
		keys[i] = make([]byte, n)
		for j := range keys[i] {
			keys[i][j] = byte('!' + rng.Intn('~'-'!'+1))
		}
	}
	return keys
}

const benchSize = 1_000_000

func BenchmarkInsert(b *testing.B) {
	keys := benchmarkKeys(benchSize * 9 / 10)
	for _, v := range variants {
		b.Run(fmt.Sprint(v.width), func(b *testing.B) {
			f := v.new(benchSize)
			for i := 0; i < b.N; {
				b.StopTimer()
				f.Reset()
				b.StartTimer()
				for _, k := range keys {
					f.Insert(k)
				}
				i += len(keys)
			}
		})
	}
}

func BenchmarkLookup(b *testing.B) {
	keys := benchmarkKeys(benchSize * 9 / 10)
	n := len(keys) / 2
	lk := append(benchmarkKeys(n), keys[:n]...)
	rand.New(rand.NewSource(42)).Shuffle(len(lk), func(i, j int) { lk[i], lk[j] = lk[j], lk[i] })
	for _, v := range variants {
		b.Run(fmt.Sprint(v.width), func(b *testing.B) {
			f := v.new(benchSize)
			for _, k := range keys {
				f.Insert(k)
			}
			b.ResetTimer()
			for i := 0; i < b.N; {
				for _, k := range lk {
					f.Lookup(k)
				}
				i += len(lk)
			}
		})
	}
}
