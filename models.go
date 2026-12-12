package coda

import (
	"fmt"
	"time"
)

// Amount is a PHP CODA amount stored exactly in thousandths of the currency unit.
type Amount int64

// Milliunits returns the original integer number of thousandths.
func (a Amount) Milliunits() int64 { return int64(a) }

// Units returns the amount in currency units, equivalent to PHP's float.
func (a Amount) Units() float64 { return float64(a) / 1000 }

// Date is the calendar date portion of a PHP CODA DateTime. Its zero value is 0001-01-01.
type Date struct{ utc time.Time }

// String formats the date as YYYY-MM-DD.
func (d Date) String() string { return d.utc.Format(time.DateOnly) }

// Time returns the date at midnight UTC.
func (d Date) Time() time.Time { return d.utc }

// Statement is the assembled view of a CODA statement from the PHP simple parser.
type Statement struct {
	Date                 Date
	Account              Account
	SequenceNumber       string
	InitialBalance       Amount
	NewBalance           Amount
	NewDate              Date
	InformationalMessage string
	Transactions         []Transaction
}

// Account is the statement holder as represented by the PHP simple parser.
type Account struct {
	Name                        string
	BIC                         string
	CompanyIdentificationNumber string
	Number                      string
	CurrencyCode                string
	CountryCode                 string
	Description                 string
}

// Transaction is a movement assembled by the PHP simple parser.
type Transaction struct {
	Account                   Counterparty
	StatementSequence         uint16
	TransactionSequence       uint16
	TransactionSequenceDetail uint16
	TransactionDate           Date
	ValutaDate                Date
	Amount                    Amount
	Message                   string
	StructuredMessage         string
	SEPADirectDebit           *DirectDebit
	TransactionCode           TransactionCode
	ClientReference           string
}

// Counterparty is the other party's account in the PHP simple transaction.
type Counterparty struct {
	Name         string
	BIC          string
	Number       string
	CurrencyCode string
}

// DirectDebit is the PHP structured communication type 127 for family 05.
type DirectDebit struct {
	SettlementDate             Date
	DirectDebitType            uint8
	Scheme                     uint8
	PaidReason                 uint8
	CreditorIdentificationCode string
	MandateReference           string
}

// TransactionCode is the four-part PHP CODA transaction code, including leading zeroes.
type TransactionCode struct {
	Type      string
	Family    string
	Operation string
	Category  string
}

func (c TransactionCode) collective() bool { return c.Operation == "07" }
func (c TransactionCode) detail() bool {
	switch c.Type {
	case "5", "6", "7":
		return true
	default:
		return false
	}
}

// Sequence holds the continuous and detail numbers from a CODA article.
type Sequence struct {
	Number uint16
	Detail uint16
}

// Communication is the free text or structured data of a PHP movement or information record.
type Communication struct {
	Text       string
	Structured *Structured
}

// Structured is a structured communication and its extracted PHP reference.
type Structured struct {
	Type            string
	Payload         string
	Reference       string
	SEPADirectDebit *DirectDebit
}

// Record is a raw CODA record, corresponding to the elements from the PHP line parser.
type Record interface {
	codaRecord()
}

// Header is CODA record 0, the file identification.
type Header struct {
	CreationDate            Date
	BankID                  string
	ApplicationCode         string
	IsDuplicate             bool
	FileReference           string
	AccountName             string
	BIC                     string
	CompanyID               string
	ExternalApplicationCode string
	TransactionReference    string
	RelatedReference        string
	Version                 string
}

// OpeningBalance is CODA record 1.
type OpeningBalance struct {
	Structure         string
	StatementSequence uint16
	Number            string
	Currency          string
	Country           string
	IsIBAN            bool
	Amount            Amount
	Date              Date
	Holder            string
	Description       string
	PaperSequence     uint16
}

// Movement is CODA record 2.1.
type Movement struct {
	Sequence          Sequence
	BankReference     string
	Amount            Amount
	ValueDate         Date
	Code              TransactionCode
	Communication     Communication
	BookingDate       Date
	StatementSequence uint16
	Globalization     uint8
}

// MovementContinuation is CODA record 2.2.
type MovementContinuation struct {
	Sequence        Sequence
	Message         string
	ClientReference string
	BIC             string
	ReturnType      string
	ReturnReason    string
	CategoryPurpose string
	Purpose         string
}

// MovementCounterparty is CODA record 2.3.
type MovementCounterparty struct {
	Sequence           Sequence
	AccountAndCurrency string
	Name               string
	Message            string
}

// Information is CODA record 3.1.
type Information struct {
	Sequence      Sequence
	BankReference string
	Code          TransactionCode
	Communication Communication
}

// InformationContinuation is CODA record 3.2.
type InformationContinuation struct {
	Sequence Sequence
	Text     string
}

// InformationEnd is CODA record 3.3.
type InformationEnd struct {
	Sequence Sequence
	Text     string
}

// FreeCommunication is CODA record 4.
type FreeCommunication struct {
	Sequence Sequence
	Text     string
}

// ClosingBalance is CODA record 8.
type ClosingBalance struct {
	StatementSequence  uint16
	AccountAndCurrency string
	Amount             Amount
	Date               Date
}

// Trailer is CODA record 9.
type Trailer struct {
	Debit  Amount
	Credit Amount
}

func (Header) codaRecord()                  {}
func (OpeningBalance) codaRecord()          {}
func (Movement) codaRecord()                {}
func (MovementContinuation) codaRecord()    {}
func (MovementCounterparty) codaRecord()    {}
func (Information) codaRecord()             {}
func (InformationContinuation) codaRecord() {}
func (InformationEnd) codaRecord()          {}
func (FreeCommunication) codaRecord()       {}
func (ClosingBalance) codaRecord()          {}
func (Trailer) codaRecord()                 {}

// Format methods redact model values passed directly to fmt with ordinary
// value verbs. Reflection-based inspection can still read the model fields.

// Format writes a redacted Amount for fmt logging.
func (Amount) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Amount{…}"))
}

// Format writes a redacted Statement for fmt logging.
func (Statement) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Statement{…}"))
}

// Format writes a redacted Account for fmt logging.
func (Account) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Account{…}"))
}

// Format writes a redacted Transaction for fmt logging.
func (Transaction) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Transaction{…}"))
}

// Format writes a redacted Counterparty for fmt logging.
func (Counterparty) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Counterparty{…}"))
}

// Format writes a redacted DirectDebit for fmt logging.
func (DirectDebit) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.DirectDebit{…}"))
}

// Format writes a redacted TransactionCode for fmt logging.
func (TransactionCode) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.TransactionCode{…}"))
}

// Format writes a redacted Sequence for fmt logging.
func (Sequence) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Sequence{…}"))
}

// Format writes a redacted Communication for fmt logging.
func (Communication) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Communication{…}"))
}

// Format writes a redacted Structured for fmt logging.
func (Structured) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Structured{…}"))
}

// Format writes a redacted Header for fmt logging.
func (Header) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Header{…}"))
}

// Format writes a redacted OpeningBalance for fmt logging.
func (OpeningBalance) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.OpeningBalance{…}"))
}

// Format writes a redacted Movement for fmt logging.
func (Movement) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Movement{…}"))
}

// Format writes a redacted MovementContinuation for fmt logging.
func (MovementContinuation) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.MovementContinuation{…}"))
}

// Format writes a redacted MovementCounterparty for fmt logging.
func (MovementCounterparty) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.MovementCounterparty{…}"))
}

// Format writes a redacted Information for fmt logging.
func (Information) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Information{…}"))
}

// Format writes a redacted InformationContinuation for fmt logging.
func (InformationContinuation) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.InformationContinuation{…}"))
}

// Format writes a redacted InformationEnd for fmt logging.
func (InformationEnd) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.InformationEnd{…}"))
}

// Format writes a redacted FreeCommunication for fmt logging.
func (FreeCommunication) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.FreeCommunication{…}"))
}

// Format writes a redacted ClosingBalance for fmt logging.
func (ClosingBalance) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.ClosingBalance{…}"))
}

// Format writes a redacted Trailer for fmt logging.
func (Trailer) Format(s fmt.State, _ rune) {
	_, _ = s.Write([]byte("coda.Trailer{…}"))
}

// redactedJSON is also used by slog's JSON handler when it encodes models or
// slices of models. Explicit exports should select the fields they need.
func redactedJSON() ([]byte, error) { return []byte(`"[CODA data redacted]"`), nil }

// MarshalJSON encodes a redacted Amount.
func (Amount) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Statement.
func (Statement) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Account.
func (Account) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Transaction.
func (Transaction) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Counterparty.
func (Counterparty) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted DirectDebit.
func (DirectDebit) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted TransactionCode.
func (TransactionCode) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Sequence.
func (Sequence) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Communication.
func (Communication) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Structured.
func (Structured) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Header.
func (Header) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted OpeningBalance.
func (OpeningBalance) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Movement.
func (Movement) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted MovementContinuation.
func (MovementContinuation) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted MovementCounterparty.
func (MovementCounterparty) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Information.
func (Information) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted InformationContinuation.
func (InformationContinuation) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted InformationEnd.
func (InformationEnd) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted FreeCommunication.
func (FreeCommunication) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted ClosingBalance.
func (ClosingBalance) MarshalJSON() ([]byte, error) { return redactedJSON() }

// MarshalJSON encodes a redacted Trailer.
func (Trailer) MarshalJSON() ([]byte, error) { return redactedJSON() }
