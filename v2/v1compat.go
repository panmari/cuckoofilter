package cuckoo

import "fmt"

// DecodeV1 decodes a filter encoded by Filter.Encode in
// github.com/livekit/cuckoofilter.
func DecodeV1(data []byte) (*Filter16, error) {
	n := (len(data) - 8) / bucket16Bytes
	if n < 1 {
		return nil, fmt.Errorf("bytes can not be smaller than %d, size in bytes is %d", bucket16Bytes, len(data))
	}
	if !isPow2(n) {
		return nil, fmt.Errorf("numBuckets must to be a power of 2, got %d", n)
	}
	f := new(Filter16)
	f.decodePayload(data, n)
	return f, nil
}

// AppendV1 appends the encoding used by Filter.Encode in
// github.com/livekit/cuckoofilter.
func (f *Filter16) AppendV1(b []byte) []byte {
	return f.appendPayload(b)
}
