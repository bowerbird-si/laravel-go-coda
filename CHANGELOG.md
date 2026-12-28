# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-coda v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-coda@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-coda v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-coda v0.1.1
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-coda@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-coda v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.1] - 2026-12-12

### Changed

- Describe the package as an independent implementation of the upstream PHP behaviour.
- Adopt package kit v0.3.21.
- Replay four shared PHP fixtures covering communication indicators, detail grouping, record 3.1 SEPA family, and short type 105 payloads.

### Deprecated

- Use the module tag to identify the installed version. The legacy `coda.Version` constant retains its original value.

## [0.1.0] - 2026-12-12

### Added

- Parse Belgian CODA statements and all 11 raw record types in a framework-free Go package.
- Keep transaction amounts and balances in exact thousandths and assemble structured and free communications.
- Register a configured importer for Laravel for Go v0.3.0 multipart uploads.

### Security

- Bound encoded input bytes, non-empty records, and physical line items.
- Reject impossible calendar dates with a typed error.
- Omit statement contents from parser errors and direct diagnostic formatting.
