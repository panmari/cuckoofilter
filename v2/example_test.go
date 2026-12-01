package cuckoo_test

import (
	"fmt"

	cuckoo "github.com/livekit/cuckoofilter/v2"
)

func Example() {
	cf := cuckoo.NewFilter32(1000)

	cf.Insert([]byte("pizza"))
	cf.Insert([]byte("tacos"))
	cf.Insert([]byte("tacos")) // Re-insertion is possible.

	fmt.Println(cf.Lookup([]byte("pizza")))
	fmt.Println(cf.Lookup([]byte("missing")))
	fmt.Println(cf.Count())
	// Output:
	// true
	// false
	// 3
}

func ExampleDecode() {
	cf := cuckoo.NewFilter8(1000)
	cf.Insert([]byte("pizza"))

	data, _ := cf.MarshalBinary()
	decoded, _ := cuckoo.Decode(data)

	fmt.Printf("%T\n", decoded)
	fmt.Println(decoded.Lookup([]byte("pizza")))
	// Output:
	// *cuckoo.Filter8
	// true
}
