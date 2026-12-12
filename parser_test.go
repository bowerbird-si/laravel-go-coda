package coda_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-coda"
)

func movement(detail, code, communication string) string {
	return fmt.Sprintf("210001%sBANKREF000000000000010000000000000750290224%s%-54s290224001 000",
		detail, code, communication)
}

func information(detail, code, communication string) string {
	return fmt.Sprintf("310001%sBANKREF00000000000001%s%-74s%15s", detail, code, communication, "")
}

func trailer() string {
	return fmt.Sprintf("9%21s%015d%015d%76s", "", 0, 500, "")
}

func TestIncomingCodeSplitsAgainstOpeningDetail(t *testing.T) {
	var parser coda.Parser
	statements, err := parser.ParseLines([]string{
		movement("0000", "00107000", "XSTART"),
		fmt.Sprintf("2200010001%-118s", " CONTINUED"),
		movement("0001", "00101000", "0JOINED"),
		information("0001", "50101000", "0"),
		movement("0001", "50101000", "0DETAIL"),
		information("0002", "00107000", "0"),
		movement("0002", "00101000", "0COLLECTIVE"),
	})
	if err != nil {
		t.Fatal(err)
	}
	var messages []string
	for _, txn := range statements[0].Transactions {
		messages = append(messages, txn.Message)
	}
	if want := []string{"START  CONTINUED JOINED", "DETAIL", "COLLECTIVE"}; !reflect.DeepEqual(messages, want) {
		t.Fatalf("got %q, want %q", messages, want)
	}
}

func TestStructuredCommunicationByRecord(t *testing.T) {
	var parser coda.Parser
	debit := fmt.Sprintf("1127290224120%-35sMANDATE-PLACEHOLDER", "BE00ZZZ0000000000")
	lines := []string{
		movement("0000", "00503000", "1105SYNTHETIC"),
		information("0000", "00101000", debit),
		information("0000", "00503000", debit),
	}
	records, err := parser.ParseRawLines(lines)
	if err != nil {
		t.Fatal(err)
	}
	short := records[0].(coda.Movement).Communication.Structured
	if short == nil || short.Type != "105" || short.Reference != "" || !strings.HasPrefix(short.Payload, "SYNTHETIC") {
		t.Fatal("short type 105 should preserve its payload and leave the reference empty")
	}
	if records[1].(coda.Information).Communication.Structured.SEPADirectDebit != nil {
		t.Fatal("information record inherited the movement's family")
	}
	details := records[2].(coda.Information).Communication.Structured.SEPADirectDebit
	if details == nil || details.MandateReference != "MANDATE-PLACEHOLDER" {
		t.Fatal("information record lost its own SEPA metadata")
	}
	statements, err := parser.ParseLines(lines)
	if err != nil {
		t.Fatal(err)
	}
	if txn := statements[0].Transactions[0]; txn.SEPADirectDebit != nil || txn.ValutaDate.String() != "2024-02-29" {
		t.Fatal("unexpected transaction SEPA metadata or leap date")
	}
}

func TestReaderAndLineBudgets(t *testing.T) {
	line := trailer()
	p := coda.NewParser(coda.Limits{MaxBytes: 130, MaxRecords: 1})
	got, err := p.ParseRawReader(strings.NewReader(line + "\r\n"))
	if err != nil || len(got) != 1 || got[0].(coda.Trailer).Credit.Milliunits() != 500 {
		t.Fatalf("valid exact-sized CRLF input: %v", err)
	}
	if _, err := p.ParseReader(strings.NewReader(line + "\r\n\n")); !errors.Is(err, coda.ErrInputTooLarge) {
		t.Fatalf("byte limit: %v", err)
	}
	p = coda.NewParser(coda.Limits{MaxBytes: 1024, MaxRecords: 1})
	_, err = p.ParseRawLines([]string{"", line, "", line})
	var detail *coda.ParseError
	if !errors.Is(err, coda.ErrTooManyRecords) || !errors.As(err, &detail) || detail.Line() != 4 {
		t.Fatalf("physical line number at record limit: %v", err)
	}
	zero := coda.NewParser(coda.Limits{})
	for _, err := range []error{
		func() error { _, err := zero.ParseLines([]string{"", ""}); return err }(),
		func() error { _, err := zero.ParseRawLines([]string{"", ""}); return err }(),
	} {
		if !errors.Is(err, coda.ErrTooManyLines) || !errors.As(err, &detail) || detail.Line() != 2 {
			t.Fatalf("physical line cap: %v", err)
		}
	}
}

func TestEncodingAndPrivateErrors(t *testing.T) {
	var p coda.Parser
	if _, err := p.ParseString(string([]byte{0xff})); !errors.Is(err, coda.ErrEncoding) {
		t.Fatalf("UTF-8 error: %v", err)
	}
	line := movement("0000", "00101000", "0CAFÉ")
	statements, err := p.ParseString(line)
	if err != nil || statements[0].Transactions[0].Message != "CAFÉ" {
		t.Fatalf("UTF-8 movement: %v", err)
	}
	for _, format := range []string{"%v", "%#v", "%+v"} {
		if strings.Contains(fmt.Sprintf(format, statements[0]), "CAFÉ") {
			t.Fatal("direct model formatting exposed movement text")
		}
	}
	_, err = p.ParseReader(errorReader{})
	if !errors.Is(err, coda.ErrIO) || strings.Contains(fmt.Sprintf("%+v %#v", err, err), "PRIVATE") {
		t.Fatalf("I/O error was not redacted: %v", err)
	}
	measured := &repeatedReader{}
	if _, err := p.ParseReader(measured); !errors.Is(err, coda.ErrLineLength) || measured.read > 256 {
		t.Fatalf("unframed record must fail within the fixed read buffer: bytes=%d error=%v", measured.read, err)
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, errors.New("PRIVATE") }

type repeatedReader struct{ read int }

func (r *repeatedReader) Read(data []byte) (int, error) {
	for n := range data {
		data[n] = 'x'
	}
	r.read += len(data)
	return len(data), nil
}

func FuzzLine(f *testing.F) {
	f.Add([]byte(trailer()))
	f.Add([]byte(movement("0000", "00101000", "0CAFÉ")))
	f.Add([]byte("21"))
	f.Fuzz(func(t *testing.T, data []byte) {
		p := coda.NewParser(coda.Limits{MaxBytes: 1024, MaxRecords: 1})
		_, _ = p.ParseRawBytes(data)
		_, _ = p.ParseRawLines([]string{string(data)})
	})
}

func FuzzFile(f *testing.F) {
	for _, name := range []string{"basic-single-statement", "globalization-and-collective", "structured-messages", "latin1-encoding"} {
		data, err := os.ReadFile("testdata/cases/coda/" + name + ".cod")
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Add([]byte(movement("0000", "00101000", "0CAFÉ") + "\r\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		p := coda.NewParser(coda.Limits{MaxBytes: 32 << 10, MaxRecords: 200})
		// Exercise short reads as well as a buffered byte slice.
		streamed, streamErr := p.ParseReader(&oneByteReader{bytes.NewReader(data)})
		if uint64(len(data)) <= p.Limits().MaxBytes {
			buffered, bufferErr := p.ParseBytes(data)
			if !reflect.DeepEqual(streamed, buffered) || !reflect.DeepEqual(streamErr, bufferErr) {
				t.Fatal("the reader and byte slice produced different results")
			}
		}
		_, _ = p.ParseString(string(data))
	})
}

type oneByteReader struct{ io.Reader }

func (r *oneByteReader) Read(p []byte) (int, error) {
	return r.Reader.Read(p[:min(1, len(p))])
}

func TestReaderDiscardsOutputsAfterReadFailure(t *testing.T) {
	var parser coda.Parser
	terminal := errors.Join(io.EOF, errors.New("PRIVATE"))
	failed := func() io.Reader {
		return io.MultiReader(strings.NewReader(trailer()+"\n"), terminalReader{terminal})
	}
	statements, err := parser.ParseReader(failed())
	if !errors.Is(err, coda.ErrIO) || statements != nil {
		t.Fatalf("failed stream returned statements: %v, %v", statements, err)
	}
	records, err := parser.ParseRawReader(failed())
	if !errors.Is(err, coda.ErrIO) || records != nil {
		t.Fatalf("failed stream returned records: %v, %v", records, err)
	}
}

type terminalReader struct{ err error }

func (r terminalReader) Read([]byte) (int, error) { return 0, r.err }

func TestFinancialModelsRedactJSONLogs(t *testing.T) {
	var parser coda.Parser
	line := movement("0000", "00101000", "0PRIVATE-MESSAGE")
	statements, err := parser.ParseString(line)
	if err != nil {
		t.Fatal(err)
	}
	records, err := parser.ParseRawString(line)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	slog.New(slog.NewJSONHandler(&output, nil)).Info("decoded",
		"statement", statements[0], "record", records[0], "statements", statements, "records", records)
	log := output.String()
	if strings.Contains(log, "PRIVATE-MESSAGE") || strings.Contains(log, "BANKREF") ||
		strings.Count(log, "[CODA data redacted]") != 4 {
		t.Fatal("JSON logging must redact statement data, including result slices")
	}
}

func TestUnknownValueDateUsesStrictDatePolicy(t *testing.T) {
	var parser coda.Parser
	line := movement("0000", "00101000", "0")
	line = line[:47] + "000000" + line[53:]
	_, err := parser.ParseRawString(line)
	var detail *coda.ParseError
	if !errors.Is(err, coda.ErrDate) || !errors.As(err, &detail) || detail.Field() != "value date" {
		t.Fatalf("the strict policy rejects the unknown value-date marker: %v", err)
	}
}
