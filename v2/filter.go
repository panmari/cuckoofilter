package cuckoo

import (
	"encoding"
	"errors"
	"fmt"
	"math/bits"
)

const (
	bucketSize        = 4
	maxCuckooKickouts = 500

	headerSize    = 4
	formatVersion = 1
)

// Filter is the interface implemented by [Filter8], [Filter16] and [Filter32].
//
// Insert may fail when the filter is close to full, after which lookups may
// return false negatives and deletes are not guaranteed to work. Size filters
// so that this does not happen.
type Filter interface {
	Insert(data []byte) bool
	Lookup(data []byte) bool
	Delete(data []byte) bool
	Reset()
	Count() int
	LoadFactor() float64
	AppendBinary(b []byte) ([]byte, error)
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler
}

var (
	_ Filter = (*Filter8)(nil)
	_ Filter = (*Filter16)(nil)
	_ Filter = (*Filter32)(nil)
)

// Decode returns a filter of whichever width data was encoded with.
func Decode(data []byte) (Filter, error) {
	if len(data) < headerSize {
		return nil, errInvalidHeader
	}
	var f Filter
	switch data[3] {
	case 8:
		f = new(Filter8)
	case 16:
		f = new(Filter16)
	case 32:
		f = new(Filter32)
	default:
		return nil, fmt.Errorf("cuckoo: unsupported fingerprint width %d", data[3])
	}
	if err := f.UnmarshalBinary(data); err != nil {
		return nil, err
	}
	return f, nil
}

var errInvalidHeader = errors.New("cuckoo: invalid header")

func appendHeader(b []byte, width byte) []byte {
	return append(b, 'C', 'K', formatVersion, width)
}

// decodeHeader validates data and returns its payload (buckets followed by
// rng state) and bucket count.
func decodeHeader(data []byte, width byte, bucketBytes int) ([]byte, int, error) {
	if len(data) < headerSize || data[0] != 'C' || data[1] != 'K' {
		return nil, 0, errInvalidHeader
	}
	if data[2] != formatVersion {
		return nil, 0, fmt.Errorf("cuckoo: unsupported format version %d", data[2])
	}
	if data[3] != width {
		return nil, 0, fmt.Errorf("cuckoo: fingerprint width is %d, want %d", data[3], width)
	}
	payload := data[headerSize:]
	n := (len(payload) - 8) / bucketBytes
	if n < 1 || len(payload) != n*bucketBytes+8 {
		return nil, 0, fmt.Errorf("cuckoo: invalid payload length %d", len(payload))
	}
	if !isPow2(n) {
		return nil, 0, fmt.Errorf("cuckoo: bucket count must be a power of 2, got %d", n)
	}
	return payload, n, nil
}

// paddedCapacity grows capacity so the filter stays below 96% load.
func paddedCapacity(capacity int) int {
	c := uint(max(capacity, 0))
	padded := getNextPow2(uint64(c/bucketSize)) * bucketSize
	if float64(c)/float64(padded) > 0.96 {
		padded <<= 1
	}
	return int(padded)
}

func numBuckets(capacity int) uint {
	n := getNextPow2(uint64(max(capacity, 0) / bucketSize))
	if n == 0 {
		n = 1
	}
	return n
}

func getNextPow2(n uint64) uint {
	return uint(1 << bits.Len64(n-1))
}

func isPow2(n int) bool {
	return getNextPow2(uint64(n)) == uint(n)
}
