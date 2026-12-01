package cuckoo

import "testing"

func fuzzSeed(f Filter) []byte {
	for i := byte(1); i < 10; i++ {
		f.Insert([]byte{i})
	}
	b, _ := f.MarshalBinary()
	return b
}

func FuzzDecode(f *testing.F) {
	f.Add(fuzzSeed(NewFilter8(10)))
	f.Add(fuzzSeed(NewFilter16(10)))
	f.Add(fuzzSeed(NewFilter32(10)))
	f.Fuzz(func(t *testing.T, data []byte) {
		cf, err := Decode(data)
		if err != nil {
			return
		}
		exerciseDecoded(t, cf)
	})
}

func FuzzDecodeV1(f *testing.F) {
	cf := NewFilter16(10)
	fuzzSeed(cf)
	f.Add(cf.AppendV1(nil))
	f.Fuzz(func(t *testing.T, data []byte) {
		cf, err := DecodeV1(data)
		if err != nil {
			return
		}
		exerciseDecoded(t, cf)
	})
}

func exerciseDecoded(t *testing.T, cf Filter) {
	cf.Lookup([]byte("hello"))
	if cf.Insert([]byte("world")) && !cf.Delete([]byte("world")) {
		t.Error("failed to delete inserted item")
	}
	if lf := cf.LoadFactor(); lf < 0 || lf > 1 {
		t.Errorf("LoadFactor() = %f", lf)
	}
}
