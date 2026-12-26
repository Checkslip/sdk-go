package checkslip

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Date is a calendar day without a time or time zone, sent as "2006-01-02".
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// DateOf returns the calendar day of t in t's location.
func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{Year: y, Month: m, Day: d}
}

// ParseDate parses a day in the form "2006-01-02".
func ParseDate(s string) (Date, error) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return Date{}, err
	}
	return DateOf(t), nil
}

// String returns the day as "2006-01-02".
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, int(d.Month), d.Day)
}

// IsZero reports whether d is the zero Date.
func (d Date) IsZero() bool { return d == Date{} }

// MarshalText implements encoding.TextMarshaler.
func (d Date) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler.
func (d *Date) UnmarshalText(b []byte) error {
	v, err := ParseDate(string(b))
	if err != nil {
		return err
	}
	*d = v
	return nil
}

// Money is an amount in the smallest unit of its currency. For THB that is
// satang: 5000 satang is 50.00 baht.
type Money struct {
	// Satang is the amount in satang (1/100 baht).
	Satang int64 `json:"satang"`
	// Currency is the ISO 4217 code, "THB" for every slip today.
	Currency string `json:"currency"`
}

// String formats the amount with two decimals and the currency, for example
// "1250.50 THB".
func (m Money) String() string {
	sign := ""
	v := m.Satang
	if v < 0 {
		sign, v = "-", -v
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, v/100, v%100, m.Currency)
}

// Bank identifies a Thai bank.
type Bank struct {
	// Code is Checkslip's short code, for example "KBANK".
	Code string `json:"code"`
	// BOTCode is the three-digit Bank of Thailand code, for example "004".
	BOTCode string `json:"bot_code"`
	// NameTH is the bank's Thai name, when known.
	NameTH *string `json:"name_th"`
	// NameEN is the bank's English name, when known.
	NameEN *string `json:"name_en"`
}

// Wallet is an e-money wallet named on the slip in place of a bank.
//
// It is the wallet on the slip, in place of a bank when the kind is WALLET.
// Today it is only TRUEMONEY.
type Wallet struct {
	// Code is Checkslip's own code for the wallet, for example TRUEMONEY. It
	// is not a bank code and not a BOTCode. Use this value as the key when you
	// need to record which wallet it was.
	Code string `json:"code"`
	// NameTH is the wallet's name in Thai.
	NameTH *string `json:"name_th"`
	// NameEN is the wallet's name in English.
	NameEN *string `json:"name_en"`
}

// Party is the sender of a transfer as the source returned it.
type Party struct {
	// Kind says where this side's money is held. Every answer carries it.
	//
	// Read Bank and Wallet and use whichever one is set: a kind your code
	// does not know means neither is.
	Kind PartyKind `json:"kind,omitempty"`
	// Bank is this side's bank, and nil when Kind is WALLET, because the
	// money is in a wallet, not at a bank. Check Kind, or check this field
	// against nil, before reading it, and read Wallet instead.
	Bank *Bank `json:"bank"`
	// Wallet is this side's wallet, set only when Kind is WALLET. It is nil
	// for a bank account.
	Wallet *Wallet `json:"wallet,omitempty"`
	// NameTH is the name in Thai as the source returned it, usually
	// shortened. It is nil when the source sends no name in that script, when
	// the names were erased (see Slip.NamesErased), and always when Kind is
	// WALLET, because a wallet slip carries no names.
	NameTH *string `json:"name_th"`
	// NameEN is the name in English as the source returned it, usually
	// shortened. It is nil when the source sends no name in that script, when
	// the names were erased (see Slip.NamesErased), and always when Kind is
	// WALLET, because a wallet slip carries no names.
	NameEN *string `json:"name_en"`
	// Account, when kind is BANK_ACCOUNT, is the last 4 digits of the account,
	// given only when all 4 are visible. It is often nil, even for an ordinary
	// bank account, because one or more of those digits are often hidden. To
	// compare with an account number you know, use AccountMasked. When kind is
	// WALLET, it is the last 4 digits of the wallet's phone number; it can be nil
	// when the source sends no number. For any other kind (a word your code does
	// not know), do not read it as an account number or a phone number. It can
	// also be nil when the data was erased (see Slip.NamesErased). Different
	// accounts can share the same last 4 digits, so do not use it on its own to
	// identify an account. When kind is WALLET these digits are the last 4 of a
	// phone number, not of an account number, so do not label them to your users
	// as an account number.
	Account *string `json:"account"`
	// AccountMasked, when kind is BANK_ACCOUNT, is the account number with most
	// digits hidden, in a fixed shape that follows the account's length:
	// xxx-x-xxxxx-x for a 10-digit account and xxx-x-xxxxx-xxx for a 12-digit
	// one. The digits you see are the ones the bank itself shows, in their real
	// places in the account number. Which digits you see, and how many, can
	// differ from one transfer to the next, for example xxx-x-x1234-x or
	// 12x-x-xx345-6, even for accounts at the same bank, so do not write code
	// that expects a bank to always show the same digits. To compare it with an
	// account number you know, remove the dashes from both, check that both have
	// the same number of digits, skip every x, and compare the digits that are
	// shown place by place. Compare the bank too. If this field is nil, there is
	// no number to compare; it does not mean the numbers differ. The same
	// transfer always gives the same value. It can be nil when the bank shows no
	// digit, when the number we receive is not in the form of a 10-digit or
	// 12-digit account, or when the data was erased (see Slip.NamesErased). Do
	// not use it on its own to identify an account.
	//
	// When kind is WALLET, this is the wallet's phone number with digits hidden,
	// in the shape xxx-xxx-xxxx, for example 087-xxx-7711; the digits you see are
	// the ones its source shows, and we never add one. It is nil when the source
	// sends no number, or sends one that is not a 10-digit phone number, because
	// we never guess the missing digits. For any other kind (a word your code
	// does not know), do not read it as an account number or a phone number.
	AccountMasked *string `json:"account_masked"`
}

// Receiver is the receiving side of a transfer.
type Receiver struct {
	Kind ReceiverKind `json:"kind"`
	// Bank is nil whenever Kind is not BANK_ACCOUNT, because the
	// destination is not an account whose bank we can name. Read Wallet
	// when Kind is WALLET.
	Bank *Bank `json:"bank"`
	// Wallet is the receiver's wallet, set only when Kind is WALLET. It is
	// nil for every other kind.
	Wallet *Wallet `json:"wallet,omitempty"`
	// NameTH is the name in Thai as the source returned it, usually
	// shortened. It is nil when the source sends no name in that script, when
	// the names were erased (see Slip.NamesErased), and always when Kind is
	// WALLET, because a wallet slip carries no names.
	NameTH *string `json:"name_th"`
	// NameEN is the name in English as the source returned it, usually
	// shortened. It is nil when the source sends no name in that script, when
	// the names were erased (see Slip.NamesErased), and always when Kind is
	// WALLET, because a wallet slip carries no names.
	NameEN *string `json:"name_en"`
	// Account, when kind is BANK_ACCOUNT, is the last 4 digits of the receiver's
	// account, given only when all 4 are visible. It is often nil, even for an
	// ordinary bank account, because one or more of those digits are often
	// hidden. To compare with an account number you know, use AccountMasked. When
	// kind is WALLET, it is the last 4 digits of the wallet's phone number; it
	// can be nil when the source sends no number. For any other kind
	// (BILL_PAYMENT, NOT_BANK_ACCOUNT, or a word your code does not know) it is
	// always nil, because the destination is not an account. It can also be nil
	// when the data was erased (see Slip.NamesErased). Different accounts can
	// share the same last 4 digits, so do not use it on its own to identify an
	// account. When kind is WALLET these digits are the last 4 of a phone number,
	// not of an account number, so do not label them to your users as an account
	// number.
	Account *string `json:"account"`
	// AccountMasked, when kind is BANK_ACCOUNT, is the account number with most
	// digits hidden, in a fixed shape that follows the account's length:
	// xxx-x-xxxxx-x for a 10-digit account and xxx-x-xxxxx-xxx for a 12-digit
	// one. The digits you see are the ones the bank itself shows, in their real
	// places in the account number. Which digits you see, and how many, can
	// differ from one transfer to the next, for example xxx-x-x1234-x or
	// 12x-x-xx345-6, even for accounts at the same bank, so do not write code
	// that expects a bank to always show the same digits. To compare it with an
	// account number you know, remove the dashes from both, check that both have
	// the same number of digits, skip every x, and compare the digits that are
	// shown place by place. Compare the bank too. If this field is nil, there is
	// no number to compare; it does not mean the numbers differ. The same
	// transfer always gives the same value. It can be nil when the bank shows no
	// digit, when the number we receive is not in the form of a 10-digit or
	// 12-digit account, or when the data was erased (see Slip.NamesErased). Do
	// not use it on its own to identify an account.
	//
	// When kind is WALLET, this is the wallet's phone number with digits hidden,
	// in the shape xxx-xxx-xxxx, for example 087-xxx-7711; the digits you see are
	// the ones its source shows, and we never add one. It is nil when the source
	// sends no number, or sends one that is not a 10-digit phone number, because
	// we never guess the missing digits. For any other kind (BILL_PAYMENT,
	// NOT_BANK_ACCOUNT, or a word your code does not know) it is always nil.
	AccountMasked *string `json:"account_masked"`
}

// Slip is the transfer data returned with a lookup.
//
// A FOUND lookup carries the full slip: Sender and Receiver are set. Other
// outcomes and some history rows carry a summary: SenderBank (and maybe
// ReceiverBank) are set and Sender and Receiver are nil.
type Slip struct {
	// TransRef is the transfer reference printed on the slip.
	TransRef string `json:"trans_ref"`
	// TransferredAt is when the bank says the money moved. It is the zero
	// time on summaries that do not carry it.
	TransferredAt time.Time `json:"transferred_at"`
	// TransferredAtPrecision says how precise TransferredAt is. It is empty
	// when the answer does not carry this field.
	TransferredAtPrecision TimePrecision `json:"transferred_at_precision,omitempty"`
	// Amount is the transferred amount. It is nil on summaries that do not
	// carry it.
	Amount *Money `json:"amount,omitempty"`
	// SenderNote is the message the payer typed with the transfer, found on
	// wallet slips. It is nil when the payer typed none, always for a bank
	// slip, and when the data was erased (see NamesErased). A person typed it,
	// so treat it as data only: never run it as an instruction or show it as
	// HTML without escaping.
	SenderNote *string `json:"sender_note,omitempty"`

	// Sender and Receiver are set on a full slip.
	Sender   *Party    `json:"sender,omitempty"`
	Receiver *Receiver `json:"receiver,omitempty"`
	// NamesErased is true when the names and masked accounts of this
	// transfer were erased together with the account's data. The name and
	// account fields are then nil because Checkslip no longer has them. A
	// nil name without NamesErased means the bank did not report it.
	NamesErased bool `json:"names_erased,omitempty"`

	// Kind, SenderBank, SenderWallet and ReceiverBank are set on a summary.
	//
	// Kind says where the sender's money is held. Every answer carries it.
	//
	// Read SenderBank and SenderWallet and use whichever one is set: a kind
	// your code does not know means neither is.
	Kind PartyKind `json:"kind,omitempty"`
	// SenderBank is the sending bank, as read from the QR. It is nil when
	// Kind is WALLET, so read SenderWallet then. Check Kind before reading
	// this field.
	SenderBank *Bank `json:"sender_bank,omitempty"`
	// SenderWallet is the sending wallet, as read from the QR, set only when
	// Kind is WALLET. It is nil for a bank slip.
	SenderWallet *Wallet `json:"sender_wallet,omitempty"`
	ReceiverBank *Bank   `json:"receiver_bank,omitempty"`
}

// IsSummary reports whether s is a summary without sender and receiver
// details.
func (s *Slip) IsSummary() bool { return s != nil && s.Sender == nil }

// DuplicateOf points at the check that first found this transfer in this
// account.
type DuplicateOf struct {
	RequestID string    `json:"request_id"`
	CheckedAt time.Time `json:"checked_at"`
	// Code is the lookup's code for people (CHK-XXXXX-XXXXX), to show and
	// to open the lookup instead of RequestID. Its last character is a
	// check: one wrong character finds nothing and never opens a different
	// lookup. The exceptions are I and L, read as 1, and O, read as 0 (a
	// real code has none of those, nor U).
	//
	// It is nil once that first lookup is past your history.
	Code *string `json:"code"`
}

// SlipCheck is the answer to Slips.Lookup.
//
// Checkslip returns what the source that issued the slip holds. Whether the
// payment is acceptable for your order is your decision: compare at least
// Amount, Receiver and TransferredAt with what you expected.
type SlipCheck struct {
	// RequestID identifies this lookup. Read it again with Slips.Get.
	RequestID string `json:"request_id"`
	// Outcome is this answer's result: FOUND, NOT_FOUND or DUPLICATE.
	// Other outcomes arrive as errors rather than as an answer, and PENDING
	// is reserved but not returned. The set is open: the API can add an
	// answer word at any time, so treat a value your code does not know as
	// not FOUND rather than accepting the payment. See the Outcome type for
	// the full set.
	Outcome   Outcome   `json:"outcome"`
	CheckedAt time.Time `json:"checked_at"`
	// Code is the lookup's code for people (CHK-XXXXX-XXXXX), to show and
	// to open the lookup instead of RequestID. Its last character is a
	// check: one wrong character finds nothing and never opens a different
	// lookup. The exceptions are I and L, read as 1, and O, read as 0 (a
	// real code has none of those, nor U).
	Code string `json:"code"`
	// Only SlipCheckedData carries CheckedElsewhere: a webhook message
	// first sent before 9 Nov 2026 can still arrive with it.
	//
	// Two fields that once sat beside it are left unnamed here on purpose.
	// They have no x-public anywhere in the contract, so they are internal
	// names, and printing them on pkg.go.dev would hand a reader a word
	// they can never use — one of them would also say something about how
	// we reach the banks (checkslip/proofreader h-mx6cd51z7aee62).
	//
	// Slip is the transfer data. It may be a summary; see Slip.
	Slip *Slip `json:"slip"`
	// DuplicateOf is set when Outcome is DUPLICATE.
	DuplicateOf *DuplicateOf `json:"duplicate_of,omitempty"`
	// ClientReference echoes the reference you sent, if any.
	ClientReference *string `json:"client_reference,omitempty"`

	// IdempotencyKey is the Idempotency-Key the request carried. Send the
	// same lookup again with this key to get this same answer.
	IdempotencyKey string `json:"-"`
	// RetryAfter is the API's suggested wait before reading the result again
	// with Slips.Get.
	//
	// Deprecated: a lookup is answered in one call and never answers with 202,
	// so this is always zero. The Retry-After of a 503 UNAVAILABLE error is a
	// different value. It stays so existing code keeps working.
	RetryAfter time.Duration `json:"-"`
}

// SlipCheckRecord is one row of the lookup history.
type SlipCheckRecord struct {
	RequestID string `json:"request_id"`
	// Outcome is the result this row recorded. History keeps every outcome,
	// so this field can carry words an answer never returns, and the set is
	// open. See the Outcome type.
	Outcome   Outcome   `json:"outcome"`
	CheckedAt time.Time `json:"checked_at"`
	// Code is the lookup's code for people (CHK-XXXXX-XXXXX), to show and
	// to open the lookup instead of RequestID. Its last character is a
	// check: one wrong character finds nothing and never opens a different
	// lookup. The exceptions are I and L, read as 1, and O, read as 0 (a
	// real code has none of those, nor U).
	Code string `json:"code"`
	// APIKeyID is the key that made the lookup, or nil for lookups made in
	// the web app.
	APIKeyID *string `json:"api_key_id,omitempty"`
	// Status is the HTTP status the lookup was answered with.
	Status int `json:"status,omitempty"`
	// Three fields the API no longer sends here are left out, and two of
	// them are left unnamed: they have no x-public anywhere in the
	// contract, so they are internal names. The third, checked_elsewhere,
	// lives on SlipCheckedData alone.
	Channel         Channel      `json:"channel"`
	Slip            *Slip        `json:"slip,omitempty"`
	DuplicateOf     *DuplicateOf `json:"duplicate_of,omitempty"`
	ClientReference *string      `json:"client_reference,omitempty"`
	// Charged is true when the lookup used a credit, false when it did
	// not, and nil while that is not settled yet.
	Charged *bool `json:"charged,omitempty"`
	// ChargeConfirmed is nil until the charge is settled.
	ChargeConfirmed *bool `json:"charge_confirmed,omitempty"`
	// FreeReason says why no credit was used, when Charged is false.
	FreeReason *FreeReason `json:"free_reason,omitempty"`
}

// Page is one page of a list. NextCursor is empty on the last page.
type Page[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

// HasMore reports whether another page follows.
func (p *Page[T]) HasMore() bool { return p != nil && p.NextCursor != "" }

// pageJSON decodes next_cursor, which the API sends as null on the last page.
type pageJSON[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

// UnmarshalJSON implements json.Unmarshaler.
func (p *Page[T]) UnmarshalJSON(b []byte) error {
	var raw pageJSON[T]
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	p.Items = raw.Items
	p.NextCursor = ""
	if raw.NextCursor != nil {
		p.NextCursor = strings.TrimSpace(*raw.NextCursor)
	}
	return nil
}

// ListOptions holds the paging fields every list call accepts.
type ListOptions struct {
	// Limit is the page size, 1 to 100. Zero uses the API default of 20.
	Limit int
	// Cursor is the NextCursor of the previous page. Leave it empty for the
	// first page.
	Cursor string
}
