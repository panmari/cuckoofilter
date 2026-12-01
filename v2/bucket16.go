package cuckoo

import (
	"encoding/binary"
	"math/bits"
)

type fingerprint16 uint16

// bucket16 packs 4 fingerprints into 16-bit lanes. A zero lane is empty.
type bucket16 uint64

const (
	bucket16Bytes = 8
	maxFP16       = 1<<16 - 1
)

// insert allows inserting the same fingerprint multiple times.
func (b *bucket16) insert(fp fingerprint16) bool {
	if i := findZeros16(uint64(*b)); i != 0 {
		*b |= bucket16(fp) << (bits.Len64(i) - 16)
		return true
	}
	return false
}

func (b *bucket16) delete(fp fingerprint16) bool {
	if i := findValue16(uint64(*b), fp); i != 0 {
		*b &^= maxFP16 << (bits.Len64(i) - 16)
		return true
	}
	return false
}

func (b *bucket16) swap(i uint64, fp fingerprint16) fingerprint16 {
	s := i * 16
	p := *b >> s & maxFP16
	*b = *b&^(maxFP16<<s) | bucket16(fp)<<s
	return fingerprint16(p)
}

func (b bucket16) probe(fp fingerprint16) uint64 {
	return findValue16(uint64(b), fp)
}

func (b bucket16) nullsCount() int {
	return bits.OnesCount64(findZeros16(uint64(b)))
}

func (b bucket16) appendLE(dst []byte) []byte {
	return binary.LittleEndian.AppendUint64(dst, uint64(b))
}

func loadBucket16(src []byte) bucket16 {
	return bucket16(binary.LittleEndian.Uint64(src))
}

// SEE: https://graphics.stanford.edu/~seander/bithacks.html#ZeroInWord
func findZeros16(v uint64) uint64 {
	return ^((((v & 0x7FFF7FFF7FFF7FFF) + 0x7FFF7FFF7FFF7FFF) | v) | 0x7FFF7FFF7FFF7FFF)
}

func findValue16(x uint64, n fingerprint16) uint64 {
	return findZeros16(x ^ (0x0001000100010001 * uint64(n)))
}
