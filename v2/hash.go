package cuckoo

import "github.com/zeebo/xxh3"

// Fingerprints are taken from the high bits of the key hash and indices from
// the low bits. Zero is reserved for empty slots.

func indexAndFingerprint8(data []byte, mask uint) (uint, fingerprint8) {
	h := xxh3.Hash(data)
	return uint(h) & mask, fingerprint8(h>>(64-8)%maxFP8 + 1)
}

// indexAndFingerprint16 excludes maxFP16 from the fingerprint range, a quirk
// kept for compatibility with v1 encoded filters.
func indexAndFingerprint16(data []byte, mask uint) (uint, fingerprint16) {
	h := xxh3.Hash(data)
	return uint(h) & mask, fingerprint16(h>>(64-16)%(maxFP16-1) + 1)
}

func indexAndFingerprint32(data []byte, mask uint) (uint, fingerprint32) {
	h := xxh3.Hash(data)
	return uint(h) & mask, fingerprint32(h>>(64-32)%maxFP32 + 1)
}

func altIndex8(fp fingerprint8, i, mask uint) uint {
	return (i ^ uint(mix64(uint64(fp)))) & mask
}

func altIndex16(fp fingerprint16, i, mask uint) uint {
	return (i ^ altHash16(fp)) & mask
}

func altIndex32(fp fingerprint32, i, mask uint) uint {
	return (i ^ uint(mix64(uint64(fp)))) & mask
}

// altHash16 is xxh3.Hash of fp as 2 little-endian bytes, specialized for that
// input length. It must match xxh3 exactly or previously encoded filters break.
func altHash16(fp fingerprint16) uint {
	const (
		key32_000 = 0xbe4ba423
		key32_004 = 0x396cfeb8
		prime64_2 = 14029467366897019727
		prime64_3 = 1609587929392839161
	)
	x := uint64(fp)*(1<<24+1)>>8 + 2<<8
	x ^= key32_000 ^ key32_004
	x ^= x >> 33
	x *= prime64_2
	x ^= x >> 29
	x *= prime64_3
	x ^= x >> 32
	return uint(x)
}

// mix64 is the murmur3 finalizer.
func mix64(x uint64) uint64 {
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	x *= 0xc4ceb9fe1a85ec53
	x ^= x >> 33
	return x
}
