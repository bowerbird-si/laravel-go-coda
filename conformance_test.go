package coda_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bowerbird-si/laravel-go-coda"
)

type fixtureInput struct {
	ID    string
	Fn    string
	File  string
	Lines []string
}

type fixtureOutput struct {
	ID  string
	Out json.RawMessage
}

func loadCases[T any](t *testing.T, name string) []T {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	var document struct{ Cases []T }
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	return document.Cases
}

func TestStatementFixtures(t *testing.T) { checkFixtures(t, "statements") }
func TestRecordFixtures(t *testing.T)    { checkFixtures(t, "raw_lines") }
func TestErrorFixtures(t *testing.T)     { checkFixtures(t, "errors") }

func TestQAFixtures(t *testing.T) { checkFixtures(t, "qa_edge_cases") }

func checkFixtures(t *testing.T, group string) {
	t.Helper()
	path := group + ".json"
	cases := loadCases[fixtureInput](t, filepath.Join("testdata/cases", path))
	fixtures := loadCases[fixtureOutput](t, filepath.Join("testdata/conformance", path))
	if len(cases) != len(fixtures) {
		t.Fatalf("%d inputs, %d oracle outputs", len(cases), len(fixtures))
	}
	expected := make(map[string]json.RawMessage)
	for _, fixture := range fixtures {
		expected[fixture.ID] = fixture.Out
	}
	for _, input := range cases {
		t.Run(input.ID, func(t *testing.T) {
			assertFixture(t, input, expected[input.ID])
		})
		delete(expected, input.ID)
	}
	if len(expected) != 0 {
		t.Fatalf("unused oracle outputs: %d", len(expected))
	}
}

type fields map[string]any

func assertFixture(t *testing.T, input fixtureInput, fixture json.RawMessage) {
	t.Helper()
	var want fields
	if err := json.Unmarshal(fixture, &want); err != nil {
		t.Fatal(err)
	}
	var parser coda.Parser
	var statements []coda.Statement
	var records []coda.Record
	var err error
	switch input.Fn {
	case "parse_file":
		statements, err = parser.ParseFile(filepath.Join("testdata/cases", input.File))
	case "parse_lines":
		statements, err = parser.ParseLines(input.Lines)
	case "raw_parse_file":
		records, err = parser.ParseRawFile(filepath.Join("testdata/cases", input.File))
	case "raw_parse_lines":
		records, err = parser.ParseRawLines(input.Lines)
	default:
		t.Fatalf("unknown fixture parser %q", input.Fn)
	}
	if field, cause := fixtureError(input.ID); cause != nil {
		if !errors.Is(err, cause) {
			t.Fatalf("got %v, want %v", err, cause)
		}
		if field != "" {
			var detail *coda.ParseError
			if !errors.As(err, &detail) || detail.Field() != field || detail.Line() != 1 {
				t.Fatalf("got %v, want %s at line 1", err, field)
			}
		}
		if input.ID == "edge-rollover-date-php" {
			statements, _ := want["statements"].([]any)
			if len(statements) != 1 || statements[0].(map[string]any)["date"] != "2026-03-03" {
				t.Fatal("PHP rollover evidence changed")
			}
		} else if want["ok"] != false {
			t.Fatal("expected an oracle failure")
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	actual := fields{"ok": true}
	if records != nil {
		decoded := make([]fields, len(records))
		for i, record := range records {
			decoded[i] = recordFields(t, record)
		}
		actual["lines"] = decoded
	} else {
		decoded := make([]fields, len(statements))
		for i, statement := range statements {
			decoded[i] = statementFields(statement)
		}
		actual["statements"] = decoded
	}
	encoded, err := json.Marshal(actual)
	if err != nil {
		t.Fatal(err)
	}
	var got fields
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("synthetic output mismatch\ngot:  %s\nwant: %s", encoded, fixture)
	}
}

func fixtureError(id string) (string, error) {
	switch id {
	case "edge-rollover-date-php":
		return "creation date", coda.ErrDate
	case "error-empty-lines", "error-only-blank-lines", "error-raw-empty-lines":
		return "", coda.ErrEmpty
	case "error-line-too-short", "error-line-too-long":
		return "", coda.ErrLineLength
	case "error-unknown-record-type", "error-raw-unknown-record":
		return "", coda.ErrRecordType
	case "error-non-digit-date":
		return "creation date", coda.ErrField
	case "error-non-digit-amount":
		return "opening balance", coda.ErrField
	case "error-non-digit-txcode":
		return "transaction code", coda.ErrField
	default:
		return "", nil
	}
}

func sepaFields(d *coda.DirectDebit) fields {
	if d == nil {
		return nil
	}
	return fields{
		"settlement_date": d.SettlementDate.String(), "type": d.DirectDebitType, "scheme": d.Scheme,
		"paid_reason": d.PaidReason, "creditor_identification_code": d.CreditorIdentificationCode,
		"mandate_reference": d.MandateReference,
	}
}

func statementFields(s coda.Statement) fields {
	a := s.Account
	transactions := make([]fields, len(s.Transactions))
	for index, t := range s.Transactions {
		code, account := t.TransactionCode, t.Account
		transactions[index] = fields{
			"account":            fields{"name": account.Name, "bic": account.BIC, "number": account.Number, "currency_code": account.CurrencyCode},
			"statement_sequence": t.StatementSequence, "transaction_sequence": t.TransactionSequence,
			"transaction_sequence_detail": t.TransactionSequenceDetail, "transaction_date": t.TransactionDate.String(),
			"valuta_date": t.ValutaDate.String(), "amount": t.Amount.Units(), "message": t.Message,
			"structured_message": t.StructuredMessage, "client_reference": t.ClientReference,
			"transaction_code":  fields{"type": code.Type, "family": code.Family, "operation": code.Operation, "category": code.Category},
			"sepa_direct_debit": sepaFields(t.SEPADirectDebit),
		}
	}
	return fields{
		"date": s.Date.String(), "new_date": s.NewDate.String(), "sequence_number": s.SequenceNumber,
		"initial_balance": s.InitialBalance.Units(), "new_balance": s.NewBalance.Units(),
		"informational_message": s.InformationalMessage, "transactions": transactions,
		"account": fields{
			"name": a.Name, "bic": a.BIC, "company_identification_number": a.CompanyIdentificationNumber,
			"number": a.Number, "currency_code": a.CurrencyCode, "country_code": a.CountryCode, "description": a.Description,
		},
	}
}

func recordFields(t *testing.T, record coda.Record) fields {
	t.Helper()
	switch r := record.(type) {
	case coda.Header:
		return fields{
			"type": 0, "creation_date": r.CreationDate.String(), "bank_id": r.BankID, "is_duplicate": r.IsDuplicate,
			"application_code": r.ApplicationCode, "file_reference": r.FileReference, "account_name": r.AccountName,
			"account_bic": r.BIC, "company_id": r.CompanyID, "external_app_code": r.ExternalApplicationCode,
			"transaction_reference": r.TransactionReference, "related_reference": r.RelatedReference, "version_code": r.Version,
		}
	case coda.OpeningBalance:
		return fields{
			"type": 10, "paper_statement_seq": r.PaperSequence, "statement_seq": r.StatementSequence, "account_type": r.Structure,
			"is_iban": r.IsIBAN, "account_number": r.Number, "currency": r.Currency, "country": r.Country, "account_name": r.Holder,
			"account_description": r.Description, "balance": r.Amount.Units(), "date": r.Date.String(),
		}
	case coda.Movement:
		result := fields{
			"type": 21, "seq": r.Sequence.Number, "detail": r.Sequence.Detail, "bank_reference": r.BankReference,
			"amount": r.Amount.Units(), "valuta_date": r.ValueDate.String(), "transaction_date": r.BookingDate.String(),
			"statement_seq": r.StatementSequence, "globalization_code": r.Globalization,
		}
		addCommunication(result, r.Communication)
		return result
	case coda.MovementContinuation:
		return fields{
			"type": 22, "seq": r.Sequence.Number, "detail": r.Sequence.Detail, "message": r.Message,
			"client_reference": r.ClientReference, "other_bic": r.BIC, "category_purpose": r.CategoryPurpose,
			"purpose": r.Purpose, "iso_reason_return_code": r.ReturnReason,
		}
	case coda.MovementCounterparty:
		return fields{
			"type": 23, "seq": r.Sequence.Number, "detail": r.Sequence.Detail, "other_account_full": r.AccountAndCurrency,
			"other_name": r.Name, "message": r.Message,
		}
	case coda.Information:
		result := fields{"type": 31, "seq": r.Sequence.Number, "detail": r.Sequence.Detail, "bank_reference": r.BankReference}
		addCommunication(result, r.Communication)
		if structured := r.Communication.Structured; structured != nil && structured.SEPADirectDebit != nil {
			result["sepa_direct_debit"] = sepaFields(structured.SEPADirectDebit)
		}
		return result
	case coda.InformationContinuation:
		return fields{"type": 32, "seq": r.Sequence.Number, "detail": r.Sequence.Detail, "message": r.Text}
	case coda.InformationEnd:
		return fields{"type": 33, "seq": r.Sequence.Number, "detail": r.Sequence.Detail, "message": r.Text}
	case coda.FreeCommunication:
		return fields{"type": 40, "seq": r.Sequence.Number, "detail": r.Sequence.Detail, "content": r.Text}
	case coda.ClosingBalance:
		return fields{"type": 80, "statement_seq": r.StatementSequence, "account_full": r.AccountAndCurrency, "balance": r.Amount.Units(), "date": r.Date.String()}
	case coda.Trailer:
		return fields{"type": 90, "debet_amount": r.Debit.Units(), "credit_amount": r.Credit.Units()}
	default:
		t.Fatalf("unhandled raw record %T", r)
		return nil
	}
}

func addCommunication(result fields, communication coda.Communication) {
	result["message"], result["structured_type"], result["structured_message"] = nil, nil, nil
	if structured := communication.Structured; structured != nil {
		result["structured_type"], result["structured_message"] = structured.Type, structured.Reference
	} else {
		result["message"] = communication.Text
	}
}
