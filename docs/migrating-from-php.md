# Migrating from PHP

| PHP | Go |
| --- | --- |
| `Parser::parseFile($path)` | `parser.ParseFile(path)` |
| Simple parser over a list of lines | `parser.ParseLines(lines)` |
| Raw parser over a file | `parser.ParseRawFile(path)` |
| Raw parser over a list of lines | `parser.ParseRawLines(lines)` |
| `$statement->getDate()->format('Y-m-d')` | `statement.Date.String()` |
| `$statement->getTransactions()` | `statement.Transactions` |
| `$statement->getNewBalance()` | `statement.NewBalance.Units()` |
| `$transaction->getAccount()->getName()` | `transaction.Account.Name` |
| `$transaction->getAmount()` | `transaction.Amount.Units()` |

`Amount.Milliunits()` returns the exact signed amount in thousandths. Use
`Amount.Units()` for the equivalent of PHP's floating-point amount.
`Date.String()` formats the date as `YYYY-MM-DD`.

Impossible calendar dates return `ErrDate`. PHP's `DateTime` can normalize
the same input to a different date. Missing headers or closing balances use
`0001-01-01` for the corresponding date.

The [input limits and typed errors](getting-started.md#handle-failures) apply
to the raw and statement views.
