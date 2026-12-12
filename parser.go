package coda

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// Limits bounds each parse. The PHP parsers have no equivalent configurable limits.
type Limits struct {
	MaxBytes   uint64
	MaxRecords uint64
}

// DefaultLimits returns the default 16 MiB and 100,000 non-empty record budgets.
func DefaultLimits() Limits { return Limits{MaxBytes: 16 << 20, MaxRecords: 100_000} }

// Parser reads the simple or raw PHP CODA view. A zero Parser uses DefaultLimits
// and is safe to reuse concurrently.
type Parser struct {
	limits *Limits
}

// NewParser configures both parser views. Zero limits are allowed.
func NewParser(limits Limits) Parser { return Parser{limits: &limits} }

// Limits returns the budgets for this parser.
func (p Parser) Limits() Limits {
	if p.limits == nil {
		return DefaultLimits()
	}
	return *p.limits
}

// ParseFile is PHP Parser::parseFile for a Latin-1 file at a trusted local path.
func (p Parser) ParseFile(path string) ([]Statement, error) {
	return p.statements(func(i *input) error { return i.file(path) })
}

// ParseRawFile is the PHP raw file parser at a trusted local path.
func (p Parser) ParseRawFile(path string) ([]Record, error) {
	return p.raw(func(i *input) error { return i.file(path) })
}

// ParseBytes is the PHP simple file parser for in-memory Latin-1 data.
func (p Parser) ParseBytes(data []byte) ([]Statement, error) {
	if uint64(len(data)) > p.Limits().MaxBytes {
		return nil, ErrInputTooLarge
	}
	return p.ParseReader(bytes.NewReader(data))
}

// ParseRawBytes is the PHP raw file parser for in-memory Latin-1 data.
func (p Parser) ParseRawBytes(data []byte) ([]Record, error) {
	if uint64(len(data)) > p.Limits().MaxBytes {
		return nil, ErrInputTooLarge
	}
	return p.ParseRawReader(bytes.NewReader(data))
}

// ParseReader streams a Latin-1 input, as in the PHP simple file parser.
func (p Parser) ParseReader(r io.Reader) ([]Statement, error) {
	return p.statements(func(i *input) error { return i.reader(r) })
}

// ParseRawReader streams a Latin-1 input, as in the PHP raw file parser.
func (p Parser) ParseRawReader(r io.Reader) ([]Record, error) {
	return p.raw(func(i *input) error { return i.reader(r) })
}

// ParseString is the PHP simple line parser over newline-delimited UTF-8.
func (p Parser) ParseString(text string) ([]Statement, error) {
	return p.statements(func(i *input) error { return i.text(text) })
}

// ParseRawString is the PHP raw line parser over newline-delimited UTF-8.
func (p Parser) ParseRawString(text string) ([]Record, error) {
	return p.raw(func(i *input) error { return i.text(text) })
}

// ParseLines is the PHP simple line parser over UTF-8 records without terminators.
func (p Parser) ParseLines(lines []string) ([]Statement, error) {
	return p.statements(func(i *input) error { return i.lines(lines) })
}

// ParseRawLines is the PHP raw line parser over UTF-8 records without terminators.
func (p Parser) ParseRawLines(lines []string) ([]Record, error) {
	return p.raw(func(i *input) error { return i.lines(lines) })
}

type feed func(*input) error

func (p Parser) statements(read feed) ([]Statement, error) {
	var output statementStream
	if err := p.parse(read, output.add); err != nil {
		return nil, err
	}
	output.close()
	return output.statements, nil
}

func (p Parser) raw(read feed) ([]Record, error) {
	var records []Record
	if err := p.parse(read, func(record Record) { records = append(records, record) }); err != nil {
		return nil, err
	}
	return records, nil
}

func (p Parser) parse(read feed, emit func(Record)) error {
	i := input{limits: p.Limits(), emit: emit}
	if err := read(&i); err != nil {
		return err
	}
	if i.records == 0 {
		return ErrEmpty
	}
	return nil
}

type input struct {
	limits  Limits
	emit    func(Record)
	line    uint64
	records uint64
}

func (i *input) nextLine() {
	if i.line < ^uint64(0) {
		i.line++
	}
}

func (i *input) reserveRecord() error {
	if i.records >= i.limits.MaxRecords {
		return &ParseError{cause: ErrTooManyRecords, line: i.line}
	}
	i.records++
	return nil
}

func (i *input) accept(c *columns) error {
	record, err := c.record()
	if err != nil {
		return err
	}
	i.emit(record)
	return nil
}

func (i *input) latin1(data []byte) error {
	i.nextLine()
	if len(data) == 0 {
		return nil
	}
	if err := i.reserveRecord(); err != nil {
		return err
	}
	if len(data) != recordWidth {
		return &ParseError{cause: ErrLineLength, line: i.line}
	}
	c := columns{line: i.line}
	for n, b := range data {
		c.values[n] = rune(b)
	}
	return i.accept(&c)
}

func (i *input) utf8(text string) error {
	i.nextLine()
	if text == "" {
		return nil
	}
	if err := i.reserveRecord(); err != nil {
		return err
	}
	if !utf8.ValidString(text) {
		return &ParseError{cause: ErrEncoding, line: i.line}
	}
	c := columns{line: i.line}
	size := 0
	for _, r := range text {
		if size == len(c.values) {
			return &ParseError{cause: ErrLineLength, line: i.line}
		}
		c.values[size] = r
		size++
	}
	if size != len(c.values) {
		return &ParseError{cause: ErrLineLength, line: i.line}
	}
	return i.accept(&c)
}

func (i *input) text(text string) error {
	if uint64(len(text)) > i.limits.MaxBytes {
		return ErrInputTooLarge
	}
	for text != "" {
		line, rest, found := strings.Cut(text, "\n")
		if found {
			line = strings.TrimSuffix(line, "\r")
		}
		if err := i.utf8(line); err != nil {
			return err
		}
		text = rest
	}
	return nil
}

func (i *input) lines(lines []string) error {
	remaining := i.limits.MaxBytes
	// A slice item costs no byte or record budget if it is empty. Cap physical
	// items by the number the byte budget could separate with LF delimiters.
	for index, line := range lines {
		if uint64(index) > i.limits.MaxBytes {
			i.nextLine()
			return &ParseError{cause: ErrTooManyLines, line: i.line}
		}
		if uint64(len(line)) > remaining {
			return ErrInputTooLarge
		}
		remaining -= uint64(len(line))
		if err := i.utf8(line); err != nil {
			return err
		}
	}
	return nil
}

func (i *input) file(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return ErrIO
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return ErrIO
	}
	if info.Size() > 0 && uint64(info.Size()) > i.limits.MaxBytes {
		return ErrInputTooLarge
	}
	return i.reader(file)
}

func (i *input) reader(input io.Reader) error {
	if input == nil {
		return ErrIO
	}
	reader := bufio.NewReaderSize(input, 256)
	remaining := i.limits.MaxBytes
	// One constant-size buffer, with room for an optional CR before LF.
	var data [recordWidth + 1]byte
	var length int
	for {
		b, err := reader.ReadByte()
		if errors.Is(err, io.EOF) {
			return i.latin1(data[:length])
		}
		if err != nil {
			return ErrIO
		}
		if remaining == 0 {
			return ErrInputTooLarge
		}
		remaining--
		switch {
		case b == '\n':
			if length > 0 && data[length-1] == '\r' {
				length--
			}
			if err := i.latin1(data[:length]); err != nil {
				return err
			}
			length = 0
		case length == len(data):
			i.nextLine()
			if err := i.reserveRecord(); err != nil {
				return err
			}
			return &ParseError{cause: ErrLineLength, line: i.line}
		default:
			data[length] = b
			length++
		}
	}
}
