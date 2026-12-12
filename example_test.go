package coda_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-coda"
)

func ExampleParser_ParseRawString() {
	// A synthetic record 9 with a credit total of 500 thousandths.
	line := fmt.Sprintf("9%21s%015d%015d%76s", "", 0, 500, "")
	var parser coda.Parser
	records, err := parser.ParseRawString(line)
	if err != nil {
		fmt.Println(err)
		return
	}
	totals := records[0].(coda.Trailer)
	fmt.Println(totals.Credit.Milliunits())
	// Output: 500
}
