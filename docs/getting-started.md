# Getting started

Install the Go module to parse a CODA file or import an uploaded statement.

```sh
go get github.com/bowerbird-si/laravel-go-coda@main
```

The [quick start](https://github.com/bowerbird-si/laravel-go-coda#quick-start)
reads a synthetic trailer. For a statement file, call
`(coda.Parser{}).ParseFile(path)` with a trusted local path. Use the same
parser instance for multiple requests by keeping its configuration immutable.
The root package depends only on the Go standard library.

## Read a Laravel upload

Add the adapter package to the application. Its zero value uses the default
16 MiB and 100,000 non-empty-record limits. To configure both budgets, use
`laravelcoda.New`.

```go
opts := laravel.Options{
	Packages: []laravel.Package{
		laravelcoda.New(laravelcoda.Config{
			Limits: coda.Limits{MaxBytes: 4 << 20, MaxRecords: 25_000},
		}),
	},
}
```

In a handler, pass the validated `*web.Upload` to
`laravelcoda.From(r).ParseUpload(upload)` for statements or call
`ParseRawUpload(upload)` for individual records. Use the importer within the
request lifetime. Laravel owns the temporary file. Apply the application's
upload validation and request limits to the route.

## Input methods

| Input | Statements | Raw records |
| --- | --- | --- |
| Trusted path to a Latin-1 file | `ParseFile` | `ParseRawFile` |
| Latin-1 bytes | `ParseBytes` | `ParseRawBytes` |
| Latin-1 stream | `ParseReader` | `ParseRawReader` |
| Newline-delimited UTF-8 | `ParseString` | `ParseRawString` |
| UTF-8 records without terminators | `ParseLines` | `ParseRawLines` |

Files accept LF and CRLF. Each non-empty record must contain exactly 128
characters. File and text limits count actual encoded bytes, including supplied
line endings. A line slice counts only the bytes in the supplied strings and
accepts at most the byte budget plus one item, including empty items.

## Handle failures

Use `errors.Is` to match error kinds. Use `errors.As` with `*coda.ParseError`
to obtain a physical line number and, when available, the schema field name.

- `ErrInputTooLarge`, `ErrTooManyRecords` and `ErrTooManyLines` report resource limits.
- `ErrEmpty`, `ErrLineLength` and `ErrRecordType` report record framing problems.
- `ErrEncoding` reports invalid UTF-8 in the string and line methods.
- `ErrField` indicates a malformed numeric field. `ErrDate` indicates an impossible date.
- `ErrIO` omits the underlying I/O message and file path.

Parser errors omit statement contents. A model passed directly to `fmt` with
`%v`, `%+v` or `%#v` produces a redacted summary. The financial models also
encode as a redacted string in `encoding/json` and JSON `slog` output. When
exporting data intentionally, select the fields you need explicitly. Pass the
formatted summary as a string to text loggers that inspect containing structs.

Pass a framework-owned upload or statement bytes when the filename comes from
a request.
