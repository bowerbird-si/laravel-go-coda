package coda

import (
	"errors"
	"fmt"
)

var (
	// ErrIO means the parser could not read the input. File paths and underlying messages are omitted.
	ErrIO = errors.New("could not read CODA input")
	// ErrEmpty means the input contains no non-empty records.
	ErrEmpty = errors.New("CODA input contains no records")
	// ErrInputTooLarge means the encoded byte limit was exceeded.
	ErrInputTooLarge = errors.New("CODA input exceeds the byte limit")
	// ErrTooManyRecords means the non-empty record limit was exceeded.
	ErrTooManyRecords = errors.New("CODA input exceeds the record limit")
	// ErrTooManyLines means the supplied line slice exceeds its physical item limit.
	ErrTooManyLines = errors.New("CODA input exceeds the line limit")
	// ErrEncoding means a Go string contains invalid UTF-8.
	ErrEncoding = errors.New("invalid CODA text encoding")
	// ErrLineLength means a non-empty record does not have 128 characters.
	ErrLineLength = errors.New("invalid CODA record length")
	// ErrRecordType means a record code is unrecognized.
	ErrRecordType = errors.New("unknown CODA record type")
	// ErrField means a numeric field contains a non-digit or is out of range.
	ErrField = errors.New("invalid CODA field")
	// ErrDate means a date field represents an impossible calendar date.
	ErrDate = errors.New("invalid CODA date")
)

// ParseError locates a CODA invalid-value or invalid-record error. Use errors.Is
// with the sentinel error and errors.As to obtain the line or field.
type ParseError struct {
	cause error
	line  uint64
	field string
}

// Line returns the one-based input line number.
func (e *ParseError) Line() uint64 { return e.line }

// Field returns the name of the affected schema field, if any.
func (e *ParseError) Field() string { return e.field }

func (e *ParseError) Error() string {
	if e.field == "" {
		return fmt.Sprintf("%s at line %d", e.cause, e.line)
	}
	return fmt.Sprintf("%s %s at line %d", e.cause, e.field, e.line)
}

// Unwrap returns a parser sentinel for use with errors.Is.
func (e *ParseError) Unwrap() error { return e.cause }
