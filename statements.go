package coda

import (
	"strconv"
	"strings"
)

type statementStream struct {
	statements []Statement
	current    *statementAssembly
}

func (s *statementStream) add(record Record) {
	if _, starts := record.(Header); starts {
		s.close()
	}
	if s.current == nil {
		s.current = &statementAssembly{statement: Statement{
			SequenceNumber: "0", Transactions: []Transaction{},
		}}
	}
	s.current.add(record)
}

func (s *statementStream) close() {
	if s.current == nil {
		return
	}
	s.statements = append(s.statements, s.current.finish())
	s.current = nil
}

type statementAssembly struct {
	statement   Statement
	hasOpening  bool
	hasClosing  bool
	information strings.Builder
	active      *transactionAssembly
	pending     *completedMovement
}

func (s *statementAssembly) add(record Record) {
	switch r := record.(type) {
	case Header:
		s.statement.Date = r.CreationDate
		s.statement.Account.BIC = r.BIC
		s.statement.Account.CompanyIdentificationNumber = r.CompanyID
	case OpeningBalance:
		if !s.hasOpening {
			account := &s.statement.Account
			account.Name, account.Number = r.Holder, r.Number
			account.CurrencyCode, account.CountryCode = r.Currency, r.Country
			account.Description = r.Description
			s.statement.SequenceNumber = strconv.FormatUint(uint64(r.StatementSequence), 10)
			s.statement.InitialBalance = r.Amount
			s.hasOpening = true
		}
	case ClosingBalance:
		if !s.hasClosing {
			s.statement.NewBalance, s.statement.NewDate = r.Amount, r.Date
			s.hasClosing = true
		}
	case FreeCommunication:
		if text := trimField(r.Text); text != "" {
			if s.information.Len() > 0 {
				s.information.WriteByte(' ')
			}
			s.information.WriteString(text)
		}
	case Movement:
		t := s.group(r.Sequence, r.Code.collective() || r.Code.detail())
		t.movement(r)
	case MovementContinuation:
		s.group(r.Sequence, false).continuation(r)
	case MovementCounterparty:
		s.group(r.Sequence, false).counterparty(r)
	case Information:
		s.group(r.Sequence, r.Code.collective()).information(r)
	case InformationContinuation:
		s.group(r.Sequence, false).infoText.WriteString(r.Text)
	case InformationEnd:
		s.group(r.Sequence, false).infoText.WriteString(r.Text)
	}
}

func (s *statementAssembly) group(seq Sequence, splitDetail bool) *transactionAssembly {
	if s.active != nil && (seq.Number != s.active.first.Number || splitDetail && seq.Detail != s.active.first.Detail) {
		s.flushGroup()
	}
	if s.active == nil {
		s.active = &transactionAssembly{first: seq}
	}
	return s.active
}

func (s *statementAssembly) flushGroup() {
	if s.active == nil {
		return
	}
	next := s.active.finish()
	s.active = nil
	if next == nil {
		return
	}
	if s.pending != nil && !s.pending.suppressedBy(next) {
		s.statement.Transactions = append(s.statement.Transactions, s.pending.transaction)
	}
	s.pending = next
}

func (s *statementAssembly) finish() Statement {
	s.flushGroup()
	if s.pending != nil {
		s.statement.Transactions = append(s.statement.Transactions, s.pending.transaction)
	}
	s.statement.InformationalMessage = s.information.String()
	return s.statement
}

type completedMovement struct {
	transaction   Transaction
	globalization uint8
}

func (s *completedMovement) suppressedBy(next *completedMovement) bool {
	currentCode, nextCode := s.transaction.TransactionCode, next.transaction.TransactionCode
	return s.globalization > next.globalization &&
		(currentCode.collective() || currentCode.Type == "1" || currentCode.Type == "2") &&
		(nextCode.collective() || nextCode.detail())
}

type transactionAssembly struct {
	first           Sequence
	movementText    strings.Builder
	infoText        strings.Builder
	infoReference   string
	gotInfo         bool
	gotContinuation bool
	gotCounterparty bool
	hasMovement     bool
	value           completedMovement
}

func (t *transactionAssembly) movement(record Movement) {
	t.movementText.WriteString(record.Communication.Text)
	if t.hasMovement {
		return
	}
	t.hasMovement = true
	t.value.globalization = record.Globalization
	value := &t.value.transaction
	value.StatementSequence = record.StatementSequence
	value.TransactionSequence = record.Sequence.Number
	value.TransactionSequenceDetail = record.Sequence.Detail
	value.TransactionDate, value.ValutaDate = record.BookingDate, record.ValueDate
	value.Amount, value.TransactionCode = record.Amount, record.Code
	if structured := record.Communication.Structured; structured != nil {
		value.StructuredMessage = structured.Reference
		value.SEPADirectDebit = structured.SEPADirectDebit
	}
}

func (t *transactionAssembly) continuation(record MovementContinuation) {
	t.movementText.WriteString(record.Message)
	if !t.gotContinuation {
		t.gotContinuation = true
		t.value.transaction.Account.BIC = record.BIC
		t.value.transaction.ClientReference = record.ClientReference
	}
}

func (t *transactionAssembly) counterparty(record MovementCounterparty) {
	t.movementText.WriteString(record.Message)
	if t.gotCounterparty {
		return
	}
	t.gotCounterparty = true
	account := &t.value.transaction.Account
	account.Name = record.Name
	number := record.AccountAndCurrency
	if split := strings.LastIndexByte(number, ' '); split >= 0 {
		account.CurrencyCode = trimField(number[split+1:])
		number = number[:split]
	}
	account.Number = trimField(number)
}

func (t *transactionAssembly) information(record Information) {
	t.infoText.WriteString(record.Communication.Text)
	if !t.gotInfo {
		t.gotInfo = true
		if structured := record.Communication.Structured; structured != nil {
			t.infoReference = structured.Reference
		}
	}
}

func (t *transactionAssembly) finish() *completedMovement {
	if !t.hasMovement {
		return nil
	}
	value := &t.value.transaction
	if value.StructuredMessage == "" {
		value.StructuredMessage = t.infoReference
	}
	text := t.movementText.String()
	if text == "" {
		text = t.infoText.String()
		if value.ClientReference != "" {
			text = value.ClientReference + " " + text
		}
	}
	value.Message = trimField(text)
	return &t.value
}
