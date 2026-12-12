# laravel-go-coda

Independent Go implementation of the behaviour of [`codelicious/php-coda-parser`](https://github.com/wimverstuyf/php-coda-parser) for parsing Belgian CODA bank statements.

Read complete statements with accounts, exact milliunit amounts and grouped
transactions, or inspect all 11 record types in file order. The core handles
Latin-1 files without the framework. The Laravel for Go adapter handles
multipart uploads.

| If you want to… | Read |
| --- | --- |
| Install the package or parse a Laravel upload | [Getting started](getting-started.md) |
| Find the Go equivalent of a PHP call | [Migrating from PHP](migrating-from-php.md) |

The independent implementation follows the record layout in the
[Febelfin CODA 2.6 standard](https://febelfin.be/media/pages/publicaties/2021/gecodeerde-berichtgeving-coda/ed86acf67d-1694763197/standard-coda-2.6-en.pdf).
The [parity matrix](../parity.toml) links the tests and recorded PHP outputs.

Community package, not affiliated with Laravel.
