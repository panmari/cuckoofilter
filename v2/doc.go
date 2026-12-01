/*
Package cuckoo provides Cuckoo Filters, a Bloom filter replacement for approximated set-membership queries.

Filters come in three fingerprint widths that trade memory for false positive rate:

	Filter8   1 byte per entry,  false positive rate ~3%
	Filter16  2 bytes per entry, false positive rate ~1e-4
	Filter32  4 bytes per entry, false positive rate ~2e-9

All of them implement [Filter]. Filter16 is the filter of the original
github.com/livekit/cuckoofilter package, which is now implemented on top of
this one; [DecodeV1] and [Filter16.AppendV1] read and write that package's
encoding.

"Cuckoo Filter: Better Than Bloom" by Bin Fan, Dave Andersen and Michael Kaminsky
(https://www.cs.cmu.edu/~dga/papers/cuckoo-conext2014.pdf)
*/
package cuckoo

//go:generate go run ./internal/gen
