package cuckoo

import (
	cuckoo2 "github.com/livekit/cuckoofilter/v2"
)

// Filter is a probabilistic counter.
type Filter struct {
	f cuckoo2.Filter16
}

// NewFilter returns a new cuckoofilter suitable for the given number of elements.
// When inserting more elements, insertion speed will drop significantly and insertions might fail altogether.
// A capacity of 1000000 is a normal default, which allocates
// about ~2MB on 64-bit machines.
func NewFilter(numElements uint) *Filter {
	return &Filter{f: *cuckoo2.NewFilter16(int(numElements))}
}

func NewFilterWithoutPadding(numElements uint) *Filter {
	return &Filter{f: *cuckoo2.NewFilter16Unpadded(int(numElements))}
}

// Lookup returns true if data is in the filter.
func (cf *Filter) Lookup(data []byte) bool {
	return cf.f.Lookup(data)
}

// Reset removes all items from the filter, setting count to 0.
func (cf *Filter) Reset() {
	cf.f.Reset()
}

// Insert data into the filter. Returns false if insertion failed. In the resulting state, the filter
// * Might return false negatives
// * Deletes are not guaranteed to work
// To increase success rate of inserts, create a larger filter.
func (cf *Filter) Insert(data []byte) bool {
	return cf.f.Insert(data)
}

// Delete data from the filter. Returns true if the data was found and deleted.
func (cf *Filter) Delete(data []byte) bool {
	return cf.f.Delete(data)
}

// Count returns the number of items in the filter.
func (cf *Filter) Count() uint {
	return uint(cf.f.Count())
}

// LoadFactor returns the fraction slots that are occupied.
func (cf *Filter) LoadFactor() float64 {
	return cf.f.LoadFactor()
}

// Encode returns a byte slice representing a Cuckoofilter.
func (cf *Filter) Encode() []byte {
	return cf.f.AppendV1(nil)
}

// Decode returns a Cuckoofilter from a byte slice created using Encode.
func Decode(data []byte) (*Filter, error) {
	f, err := cuckoo2.DecodeV1(data)
	if err != nil {
		return nil, err
	}
	return &Filter{f: *f}, nil
}
