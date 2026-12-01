// Command gen writes filter_gen.go, one concrete filter type per fingerprint
// width. Generics would route bucket calls through a dictionary and block
// inlining on the hot path.
package main

import (
	"bytes"
	_ "embed"
	"go/format"
	"log"
	"os"
	"text/template"
)

//go:embed filter.go.tmpl
var tmpl string

var widths = []int{8, 16, 32}

func main() {
	var buf bytes.Buffer
	if err := template.Must(template.New("filter").Parse(tmpl)).Execute(&buf, widths); err != nil {
		log.Fatal(err)
	}
	src, err := format.Source(buf.Bytes())
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("filter_gen.go", src, 0o644); err != nil {
		log.Fatal(err)
	}
}
