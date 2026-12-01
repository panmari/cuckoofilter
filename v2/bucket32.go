package cuckoo

import (
	"encoding/binary"
	"math/bits"
)

type fingerprint32 uint32

// bucket32 packs 4 fingerprints into two words of two 32-bit lanes each. A
// zero lane is empty.
type bucket32 [2]uint64

const (
	bucket32Bytes = 16
	maxFP32       = 1<<32 - 1
)

func (b *bucket32) insert(fp fingerprint32) bool {
	for w := range b {
		if i := findZeros32(b[w]); i != 0 {
			b[w] |= uint64(fp) << (bits.Len64(i) - 32)
			return true
		}
	}
	return false
}

func (b *bucket32) delete(fp fingerprint32) bool {
	for w := range b {
		if i := findValue32(b[w], fp); i != 0 {
			b[w] &^= maxFP32 << (bits.Len64(i) - 32)
			return true
		}
	}
	return false
}

func (b *bucket32) swap(i uint64, fp fingerprint32) fingerprint32 {
	w, s := i>>1, (i&1)*32
	p := b[w] >> s & maxFP32
	b[w] = b[w]&^(maxFP32<<s) | uint64(fp)<<s
	return fingerprint32(p)
}

func (b bucket32) probe(fp fingerprint32) uint64 {
	return findValue32(b[0], fp) | findValue32(b[1], fp)
}

func (b bucket32) nullsCount() int {
	return bits.OnesCount64(findZeros32(b[0])) + bits.OnesCount64(findZeros32(b[1]))
}

func (b bucket32) appendLE(dst []byte) []byte {
	dst = binary.LittleEndian.AppendUint64(dst, b[0])
	return binary.LittleEndian.AppendUint64(dst, b[1])
}

func loadBucket32(src []byte) bucket32 {
	return bucket32{binary.LittleEndian.Uint64(src), binary.LittleEndian.Uint64(src[8:])}
}

// SEE: https://graphics.stanford.edu/~seander/bithacks.html#ZeroInWord
func findZeros32(v uint64) uint64 {
	return ^((((v & 0x7FFFFFFF7FFFFFFF) + 0x7FFFFFFF7FFFFFFF) | v) | 0x7FFFFFFF7FFFFFFF)
}

func findValue32(x uint64, n fingerprint32) uint64 {
	return findZeros32(x ^ (0x0000000100000001 * uint64(n)))
}
