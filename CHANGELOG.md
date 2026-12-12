# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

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
