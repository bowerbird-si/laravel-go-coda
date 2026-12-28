# laravel-go-coda

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-coda/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-coda/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-coda) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-coda/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2030%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Independent Go implementation of the behaviour of [`codelicious/php-coda-parser`](https://github.com/wimverstuyf/php-coda-parser) for parsing Belgian CODA bank statement files.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** alpha.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-coda
```

```go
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
```

CI runs the checked example in [example_test.go](example_test.go).

## PHP parity

<!-- kit:parity -->
Follows [codelicious/php-coda-parser](https://github.com/wimverstuyf/php-coda-parser) 2.8 (commit `63036848ab2e`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 25 | 24 | 1 | 0 | 30 | 2026-12-12 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-coda/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Strict calendar dates (`value.date`).** Impossible dates such as 31 February return
  `coda.ErrDate`. PHP's `DateTime` can roll them over to another calendar date.
  The strict rule also rejects the Febelfin `000000` unknown value-date marker.

## Provenance

This package is an independent implementation of the behaviour of
[codelicious/php-coda-parser](https://github.com/wimverstuyf/php-coda-parser), which is licensed under GPL-2.0. It was written from
public specifications and from the observed behaviour of the PHP package, and contains no code from it.
The parity fixtures are outputs recorded by running the PHP package.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-coda/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-coda` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
15 tests · 30 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-coda`](https://github.com/bowerbird-si/laravel-rust-coda): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Follows the behaviour of [codelicious/php-coda-parser](https://github.com/wimverstuyf/php-coda-parser); see [Provenance](#provenance).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
