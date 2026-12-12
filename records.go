package coda

import (
	"strings"
	"time"
)

const recordWidth = 128

type columns struct {
	line   uint64
	values [recordWidth]rune
	err    error
}

func (c *columns) text(start, end int) string {
	return string(c.values[start:end])
}

func trimField(s string) string { return strings.Trim(s, " \t\r\n\x00\x0b") }

func (c *columns) trim(start, end int) string { return trimField(c.text(start, end)) }

func (c *columns) fragment(start, end int) string {
	raw := c.text(start, end)
	middle := strings.Trim(raw, " ")
	if middle == "" {
		return ""
	}
	if raw[0] == ' ' {
		middle = " " + middle
	}
	if raw[len(raw)-1] == ' ' {
		middle += " "
	}
	return middle
}

func (c *columns) fail(cause error, name string) {
	if c.err == nil {
		c.err = &ParseError{cause: cause, line: c.line, field: name}
	}
}

// All numeric slices have a schema width of at most 15 digits.
func (c *columns) integer(start, end int, name string) int64 {
	var result int64
	for _, r := range c.values[start:end] {
		if r < '0' || r > '9' {
			c.fail(ErrField, name)
			return 0
		}
		result = result*10 + int64(r-'0')
	}
	return result
}

func (c *columns) date(start int, name string) Date {
	field := c.integer(start, start+6, name)
	day, month, year := int(field/10_000), time.Month(field/100%100), 2000+int(field%100)
	date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if gotYear, gotMonth, gotDay := date.Date(); gotYear != year || gotMonth != month || gotDay != day {
		c.fail(ErrDate, name)
	}
	return Date{utc: date}
}

func (c *columns) signed(start int, name string) Amount {
	debit := c.integer(start, start+1, name) == 1
	amount := Amount(c.integer(start+1, start+16, name))
	if debit {
		return -amount
	}
	return amount
}

func (c *columns) sequence() Sequence {
	return Sequence{
		Number: uint16(c.integer(2, 6, "continuous sequence")),
		Detail: uint16(c.integer(6, 10, "detail sequence")),
	}
}

func (c *columns) code(start int) TransactionCode {
	c.integer(start, start+8, "transaction code")
	return TransactionCode{
		Type:      c.text(start, start+1),
		Family:    c.text(start+1, start+3),
		Operation: c.text(start+3, start+5),
		Category:  c.text(start+5, start+8),
	}
}

func (c *columns) communication(start, end int, family string) Communication {
	if c.values[start] != '1' {
		return Communication{Text: c.fragment(start+1, end)}
	}
	payload := start + 4
	message := &Structured{
		Type:    c.text(start+1, payload),
		Payload: c.text(payload, end),
	}
	switch message.Type {
	case "101", "102":
		message.Reference = c.text(payload, payload+12)
	case "105":
		if end-payload >= 57 {
			message.Reference = c.text(payload+45, payload+57)
		}
	case "127":
		if family == "05" {
			message.SEPADirectDebit = &DirectDebit{
				SettlementDate:             c.date(payload, "settlement date"),
				DirectDebitType:            uint8(c.integer(payload+6, payload+7, "direct debit type")),
				Scheme:                     uint8(c.integer(payload+7, payload+8, "direct debit scheme")),
				PaidReason:                 uint8(c.integer(payload+8, payload+9, "direct debit reason")),
				CreditorIdentificationCode: c.trim(payload+9, payload+44),
				MandateReference:           c.trim(payload+44, end),
			}
		}
	}
	return Communication{Structured: message}
}

func (c *columns) header() Header {
	return Header{
		CreationDate: c.date(5, "creation date"), BankID: c.trim(11, 14),
		ApplicationCode: c.trim(14, 16), IsDuplicate: c.values[16] == 'D',
		FileReference: c.trim(24, 34), AccountName: c.trim(34, 60), BIC: c.trim(60, 71),
		CompanyID: c.trim(71, 82), ExternalApplicationCode: c.trim(83, 88),
		TransactionReference: c.trim(88, 104), RelatedReference: c.trim(104, 120),
		Version: c.text(127, 128),
	}
}

func (c *columns) opening() OpeningBalance {
	record := OpeningBalance{
		Structure:         c.text(1, 2),
		StatementSequence: uint16(c.integer(2, 5, "statement sequence")),
		Amount:            c.signed(42, "opening balance"),
		Date:              c.date(58, "opening balance date"),
		Holder:            c.trim(64, 90), Description: c.trim(90, 125),
		PaperSequence: uint16(c.integer(125, 128, "paper statement sequence")),
	}
	switch record.Structure {
	case "0":
		record.Number, record.Currency, record.Country = c.text(5, 17), c.trim(18, 21), c.trim(22, 24)
	case "1":
		record.Number, record.Currency = c.text(5, 39), c.trim(39, 42)
	case "2":
		record.Number, record.Currency, record.Country, record.IsIBAN = c.text(5, 36), c.trim(39, 42), "BE", true
	case "3":
		record.Number, record.Currency, record.IsIBAN = c.text(5, 39), c.trim(39, 42), true
	}
	return record
}

func (c *columns) movement() Movement {
	record := Movement{
		Sequence: c.sequence(), BankReference: c.trim(10, 31),
		Amount: c.signed(31, "movement amount"), ValueDate: c.date(47, "value date"),
		Code: c.code(53), BookingDate: c.date(115, "booking date"),
		StatementSequence: uint16(c.integer(121, 124, "statement sequence")),
	}
	record.Communication = c.communication(61, 115, record.Code.Family)
	if r := c.values[124]; r >= '0' && r <= '9' {
		record.Globalization = uint8(r - '0')
	}
	return record
}

func (c *columns) movementContinuation() MovementContinuation {
	return MovementContinuation{
		Sequence: c.sequence(), Message: c.fragment(10, 63), ClientReference: c.trim(63, 98),
		BIC: c.trim(98, 109), ReturnType: c.text(112, 113), ReturnReason: c.trim(113, 117),
		CategoryPurpose: c.trim(117, 121), Purpose: c.trim(121, 125),
	}
}

func (c *columns) information() Information {
	code := c.code(31)
	return Information{
		Sequence: c.sequence(), BankReference: c.trim(10, 31),
		Code: code, Communication: c.communication(39, 113, code.Family),
	}
}

func (c *columns) record() (Record, error) {
	var record Record
	switch c.values[0] {
	case '0':
		record = c.header()
	case '1':
		record = c.opening()
	case '2':
		switch c.values[1] {
		case '1':
			record = c.movement()
		case '2':
			record = c.movementContinuation()
		case '3':
			record = MovementCounterparty{
				Sequence: c.sequence(), AccountAndCurrency: c.trim(10, 47),
				Name: c.trim(47, 82), Message: c.fragment(82, 125),
			}
		}
	case '3':
		switch c.values[1] {
		case '1':
			record = c.information()
		case '2':
			record = InformationContinuation{Sequence: c.sequence(), Text: c.fragment(10, 115)}
		case '3':
			record = InformationEnd{Sequence: c.sequence(), Text: c.fragment(10, 100)}
		}
	case '4':
		record = FreeCommunication{Sequence: c.sequence(), Text: c.fragment(32, 112)}
	case '8':
		record = ClosingBalance{
			StatementSequence:  uint16(c.integer(1, 4, "statement sequence")),
			AccountAndCurrency: c.trim(4, 41),
			Amount:             c.signed(41, "closing balance"), Date: c.date(57, "closing balance date"),
		}
	case '9':
		record = Trailer{Debit: Amount(c.integer(22, 37, "total debit")), Credit: Amount(c.integer(37, 52, "total credit"))}
	}
	if record == nil {
		c.fail(ErrRecordType, "")
	}
	if c.err != nil {
		return nil, c.err
	}
	return record, nil
}
