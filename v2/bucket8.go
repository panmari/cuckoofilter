package cuckoo

import (
	"encoding/binary"
	"math/bits"
)

type fingerprint8 uint8

// bucket8 packs 4 fingerprints into 8-bit lanes. A zero lane is empty.
type bucket8 uint32

const (
	bucket8Bytes = 4
	maxFP8       = 1<<8 - 1
)

func (b *bucket8) insert(fp fingerprint8) bool {
	if i := findZeros8(uint32(*b)); i != 0 {
		*b |= bucket8(fp) << (bits.Len32(i) - 8)
		return true
	}
	return false
}

func (b *bucket8) delete(fp fingerprint8) bool {
	if i := findValue8(uint32(*b), fp); i != 0 {
		*b &^= maxFP8 << (bits.Len32(i) - 8)
		return true
	}
	return false
}

func (b *bucket8) swap(i uint64, fp fingerprint8) fingerprint8 {
	s := i * 8
	p := *b >> s & maxFP8
	*b = *b&^(maxFP8<<s) | bucket8(fp)<<s
	return fingerprint8(p)
}

func (b bucket8) probe(fp fingerprint8) uint32 {
	return findValue8(uint32(b), fp)
}

func (b bucket8) nullsCount() int {
	return bits.OnesCount32(findZeros8(uint32(b)))
}

func (b bucket8) appendLE(dst []byte) []byte {
	return binary.LittleEndian.AppendUint32(dst, uint32(b))
}

func loadBucket8(src []byte) bucket8 {
	return bucket8(binary.LittleEndian.Uint32(src))
}

// SEE: https://graphics.stanford.edu/~seander/bithacks.html#ZeroInWord
func findZeros8(v uint32) uint32 {
	return ^((((v & 0x7F7F7F7F) + 0x7F7F7F7F) | v) | 0x7F7F7F7F)
}

func findValue8(x uint32, n fingerprint8) uint32 {
	return findZeros8(x ^ (0x01010101 * uint32(n)))
}
