package checkslip

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const contractTestQR = "00330006000001010306902126302105340875102TH9104F86F"

// These tests guard the surface the four Checkslip SDKs share.
// They exist so the four SDKs cannot drift apart again.

// canonicalNames is every resource.method from the table, spelled the Go way:
// 39 API operations, 9 ListAll iterators and the local Webhooks.Verify, plus
// Banks.Wallets, which is a second reading of one of those operations rather
// than a fortieth: GET /api/banks answers with the banks and the wallets, and
// each method hands back one of the two lists.
// Audit checkpoints, chain checks and signing keys left the customer API on
// 9 Nov 2026 (audit contract 0.8.0), so they are not here.
var canonicalNames = []string{
	"Slips.Lookup", "Slips.Get", "Slips.List", "Slips.ListAll", "Slips.Counts",
	"Slips.Exports.Create", "Slips.Exports.Get", "Slips.Exports.DownloadPart",
	"Banks.List", "Banks.Wallets",
	"Billing.Balance.Get",
	"Billing.Info.Get", "Billing.Info.Update",
	"Billing.Packages.List",
	"Billing.Ledger.List", "Billing.Ledger.ListAll",
	"Billing.Orders.List", "Billing.Orders.ListAll", "Billing.Orders.Get", "Billing.Orders.Sync",
	"Billing.Receipts.List", "Billing.Receipts.ListAll", "Billing.Receipts.Get",
	"Usage.Get",
	"Audit.Events.List", "Audit.Events.ListAll", "Audit.Events.Get",
	"Audit.Requests.List", "Audit.Requests.ListAll", "Audit.Requests.Get",
	"Audit.Exports.List", "Audit.Exports.ListAll", "Audit.Exports.Create",
	"Audit.Exports.Get", "Audit.Exports.Download",
	"Webhooks.Endpoints.List", "Webhooks.Endpoints.ListAll", "Webhooks.Endpoints.Create",
	"Webhooks.Endpoints.Get", "Webhooks.Endpoints.Update", "Webhooks.Endpoints.Delete",
	"Webhooks.Endpoints.Recover", "Webhooks.Endpoints.RotateSecret", "Webhooks.Endpoints.SendTest",
	"Webhooks.Deliveries.List", "Webhooks.Deliveries.ListAll", "Webhooks.Deliveries.Get",
	"Webhooks.Deliveries.Redeliver",
	"Webhooks.EventTypes.List",
	"Webhooks.Verify",
}

// walkServices collects every exported method reachable from the client's
// service fields, as a dotted path.
func walkServices(t *testing.T) []string {
	t.Helper()
	c := NewClient(testKey)
	var found []string
	pkg := reflect.TypeOf(Client{}).PkgPath()

	var walk func(v reflect.Value, prefix string, depth int)
	walk = func(v reflect.Value, prefix string, depth int) {
		if depth > 3 || !v.IsValid() || v.IsZero() {
			return
		}
		rt := v.Type()
		for i := 0; i < rt.NumMethod(); i++ {
			found = append(found, prefix+rt.Method(i).Name)
		}
		elem := rt
		if elem.Kind() == reflect.Pointer {
			elem = elem.Elem()
		}
		if elem.Kind() != reflect.Struct {
			return
		}
		sv := v
		if sv.Kind() == reflect.Pointer {
			sv = sv.Elem()
		}
		for i := 0; i < elem.NumField(); i++ {
			f := elem.Field(i)
			if f.PkgPath != "" || f.Type.Kind() != reflect.Pointer {
				continue // unexported, such as the client itself
			}
			if f.Type.Elem().PkgPath() != pkg || !strings.HasSuffix(f.Type.Elem().Name(), "Service") {
				continue
			}
			walk(sv.Field(i), prefix+f.Name+".", depth+1)
		}
	}

	cv := reflect.ValueOf(c).Elem()
	ct := cv.Type()
	for i := 0; i < ct.NumField(); i++ {
		f := ct.Field(i)
		if f.PkgPath != "" || f.Type.Kind() != reflect.Pointer {
			continue
		}
		if !strings.HasSuffix(f.Type.Elem().Name(), "Service") {
			continue
		}
		walk(cv.Field(i), f.Name+".", 1)
	}
	return found
}

func TestNamingParity(t *testing.T) {
	if len(canonicalNames) != 50 {
		t.Fatalf("canonical list has %d names, want 50", len(canonicalNames))
	}
	found := walkServices(t)
	if len(found) == 0 {
		t.Fatal("walked no methods at all; the parity check would pass vacuously")
	}
	have := map[string]bool{}
	for _, n := range found {
		have[n] = true
	}
	for _, want := range canonicalNames {
		if !have[want] {
			t.Errorf("missing canonical method %s", want)
		}
	}
	want := map[string]bool{}
	for _, n := range canonicalNames {
		want[n] = true
	}
	var extra []string
	for _, n := range found {
		if !want[n] {
			extra = append(extra, n)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("methods not in the table: %v", extra)
	}
}

// TestUnmodelledFieldsTolerated: a response may carry fields the SDK does not
// model, including ones that left the customer API. Decoding must not depend
// on the exact set, and the result must be the same either way.
func TestUnmodelledFieldsTolerated(t *testing.T) {
	const slip = `"slip":{"trans_ref":"630210534087","transferred_at":"2026-10-29T10:33:30+07:00","amount":{"satang":5000,"currency":"THB"},"sender":{"bank":{"code":"KKP","bot_code":"069","name_th":null,"name_en":null},"name_th":null,"name_en":null,"account":null},"receiver":{"kind":"BANK_ACCOUNT","bank":null,"name_th":null,"name_en":null,"account":null}}`
	withExtras := `{"request_id":"r1","outcome":"FOUND","checked_at":"2026-10-29T10:41:02+07:00","trace_id":"t1","recorded_by":"gw","chain":{},"build":"2026.11.9",` + slip + `}`
	without := `{"request_id":"r1","outcome":"FOUND","checked_at":"2026-10-29T10:41:02+07:00",` + slip + `}`

	var a, b SlipCheck
	if err := json.Unmarshal([]byte(withExtras), &a); err != nil {
		t.Fatalf("a payload with unmodelled fields must still decode: %v", err)
	}
	if err := json.Unmarshal([]byte(without), &b); err != nil {
		t.Fatalf("the same payload without them must decode: %v", err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("unmodelled fields changed the decoded model:\n with: %+v\n without: %+v", a, b)
	}

	// The webhook payload no longer marks checked_elsewhere required, but it
	// must still decode whether or not it is there.
	withCE := `{"request_id":"r1","outcome":"FOUND","checked_at":"2026-10-29T10:41:02+07:00","channel":"API","client_reference":"o-1","checked_elsewhere":true,"resolved_after_pending":false}`
	withoutCE := `{"request_id":"r1","outcome":"FOUND","checked_at":"2026-10-29T10:41:02+07:00","channel":"API","client_reference":"o-1","resolved_after_pending":false}`
	var c, d SlipCheckedData
	if err := json.Unmarshal([]byte(withCE), &c); err != nil {
		t.Fatalf("webhook payload with checked_elsewhere must decode: %v", err)
	}
	if err := json.Unmarshal([]byte(withoutCE), &d); err != nil {
		t.Fatalf("webhook payload without checked_elsewhere must decode: %v", err)
	}
}

// Fields that left the Checkslip API must not appear on the models, so a
// caller never builds on something the API no longer sends.
func TestWithdrawnFieldsStayOut(t *testing.T) {
	for _, rt := range []reflect.Type{reflect.TypeOf(SlipCheck{}), reflect.TypeOf(SlipCheckRecord{})} {
		for _, name := range []string{"LatencyMs", "UpstreamMs", "CheckedElsewhere"} {
			if _, ok := rt.FieldByName(name); ok {
				t.Errorf("%s still exposes %s", rt.Name(), name)
			}
		}
	}
	for _, c := range []ExportColumn{"latency_ms", "upstream_ms", "checked_elsewhere"} {
		if strings.Contains(exportColumnSource(t), string(c)) {
			t.Errorf("ExportColumn still offers %s", c)
		}
	}
}

// exportColumnSource reads enums.go so the check covers the declared constants
// rather than a hand-kept list.
func exportColumnSource(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("enums.go")
	if err != nil {
		t.Fatal(err)
	}
	i := strings.Index(string(src), "// Export columns.")
	if i < 0 {
		t.Fatal("could not find the export column block")
	}
	j := strings.Index(string(src)[i:], "\n)")
	return string(src)[i : i+j]
}

// TestContractFieldsArePresent: latency_ms is required on ApiRequestRecord in
// the contract, so the SDK must carry it.
func TestContractFieldsArePresent(t *testing.T) {
	var r APIRequestRecord
	if err := json.Unmarshal([]byte(`{"request_id":"rq1","received_at":"2026-11-01T00:00:00Z","latency_ms":42,"channel":"API","method":"POST","route":"/api/slips/lookup","http_status":200}`), &r); err != nil {
		t.Fatal(err)
	}
	if r.LatencyMs != 42 {
		t.Errorf("latency_ms = %d, want 42", r.LatencyMs)
	}
}

func TestEnvelopeUnwrapping(t *testing.T) {
	t.Run("bare items unwrap to a slice", func(t *testing.T) {
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, 200, `{"items":[{"code":"KKP","bot_code":"069","name_th":"a","name_en":"b","supported_since":"2026-01-01","landing_page":true,"lookback_days":90}]}`)
		})
		banks, err := c.Banks.List(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(banks) != 1 || banks[0].Code != "KKP" {
			t.Errorf("got %+v", banks)
		}
	})

	t.Run("event types unwrap", func(t *testing.T) {
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, 200, `{"items":[{"type":"slip.checked","description":"d","description_en":"d","subscribable":true}]}`)
		})
		ets, err := c.Webhooks.EventTypes.List(context.Background())
		if err != nil || len(ets) != 1 {
			t.Fatalf("event types %+v err %v", ets, err)
		}
	})

	t.Run("the package list keeps its envelope", func(t *testing.T) {
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, 200, `{"items":[],"prices_include_vat":true,"checkout_open":false}`)
		})
		pkgs, err := c.Billing.Packages.List(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !pkgs.PricesIncludeVAT || pkgs.CheckoutOpen {
			t.Errorf("envelope fields lost: %+v", pkgs)
		}
	})
}

func TestAcceptedIsNotAnError(t *testing.T) {
	t.Run("a 202 PENDING body parses, though the API no longer sends one", func(t *testing.T) {
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, 202, `{"request_id":"r1","outcome":"PENDING","checked_at":"2026-10-29T10:41:02+07:00","slip":null}`)
		})
		res, err := c.Slips.Lookup(context.Background(), &LookupParams{QR: contractTestQR})
		if err != nil {
			t.Fatalf("202 must not be an error: %v", err)
		}
		if res.Outcome != OutcomePending {
			t.Errorf("outcome %q, want PENDING", res.Outcome)
		}
	})

	t.Run("204 on a delete returns no error", func(t *testing.T) {
		c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
		if err := c.Webhooks.Endpoints.Delete(context.Background(), "ep_1"); err != nil {
			t.Fatalf("204 must not be an error: %v", err)
		}
	})
}

func TestLookupNeedsExactlyOneInput(t *testing.T) {
	c := NewClient(testKey)
	ctx := context.Background()
	if _, err := c.Slips.Lookup(ctx, &LookupParams{}); err == nil {
		t.Error("neither QR nor Image should be rejected")
	}
	if _, err := c.Slips.Lookup(ctx, &LookupParams{QR: contractTestQR, Image: strings.NewReader("x")}); err == nil {
		t.Error("both QR and Image should be rejected")
	}
}

// TestUsageCountsDecodeWithOrWithoutTheDroppedFields covers both shapes: the
// API has dropped free_no_credit and free_hold_expired, so UsageCounts no
// longer carries them, but the client and the API are deployed separately and
// an answer that still sends them has to decode without failing.
func TestUsageCountsDecodeWithOrWithoutTheDroppedFields(t *testing.T) {
	const before = `{"checks":12,"charged":7,"free_not_found":1,"free_duplicate":0,"free_unavailable":0,` +
		`"free_invalid_qr":0,"free_invalid_file":0,"free_qr_tampered":0,"free_too_old":0,` +
		`"free_no_credit":3,"free_hold_expired":2,"free_system_error":0}`
	const after = `{"start":"2026-11-01","checks":12,"charged":7,"free_not_found":1,"free_duplicate":0,` +
		`"free_unavailable":0,"free_invalid_qr":0,"free_invalid_file":0,"free_qr_tampered":0,` +
		`"free_too_old":0,"free_system_error":0,"free_other":5}`

	var old UsageCounts
	if err := json.Unmarshal([]byte(before), &old); err != nil {
		t.Fatalf("the shape with the deprecated fields must decode: %v", err)
	}
	if old.FreeOther != 0 {
		t.Errorf("FreeOther = %d, want 0 against a server that does not send it", old.FreeOther)
	}

	// A bucket embeds UsageCounts, so the absent field is tested there too.
	var bucket UsageBucket
	if err := json.Unmarshal([]byte(after), &bucket); err != nil {
		t.Fatalf("the shape without the deprecated fields must decode: %v", err)
	}
	if bucket.FreeOther != 5 {
		t.Errorf("FreeOther = %d, want 5", bucket.FreeOther)
	}
	if FreeReasonOther != "OTHER" {
		t.Errorf("FreeReasonOther = %q, want OTHER", FreeReasonOther)
	}
}

// A webhook endpoint the Checkslip team turned off decodes to DisabledStaff,
// and a reason this version has no constant for still reaches the caller as
// the raw string, which is what DisabledReason's doc promises.
func TestEndpointDisabledReasonStaffAndUnknown(t *testing.T) {
	const tmpl = `{"id":"ep_1","url":"https://shop.test/hooks","description":null,` +
		`"event_types":["slip.checked"],"enabled":false,"disabled_reason":%q,` +
		`"secret_hint":"…a1b2","created_at":"2026-11-01T00:00:00Z",` +
		`"updated_at":"2026-11-01T00:00:00Z"}`

	for _, tc := range []struct {
		sent string
		want DisabledReason
	}{
		{"STAFF", DisabledStaff},
		{"SOMETHING_ADDED_LATER", DisabledReason("SOMETHING_ADDED_LATER")},
	} {
		var e Endpoint
		if err := json.Unmarshal([]byte(fmt.Sprintf(tmpl, tc.sent)), &e); err != nil {
			t.Fatalf("disabled_reason %q must decode: %v", tc.sent, err)
		}
		if e.DisabledReason != tc.want {
			t.Errorf("disabled_reason %q decoded to %q, want %q", tc.sent, e.DisabledReason, tc.want)
		}
	}

	if DisabledStaff != "STAFF" {
		t.Errorf("DisabledStaff = %q, want STAFF", DisabledStaff)
	}
	if CodeEndpointDisabledByStaff != "ENDPOINT_DISABLED_BY_STAFF" {
		t.Errorf("CodeEndpointDisabledByStaff = %q, want ENDPOINT_DISABLED_BY_STAFF", CodeEndpointDisabledByStaff)
	}
}

// A ledger entry written when staff restore an account decodes to
// CreditAccountRestored, and a reason this version has no constant for still
// reaches the caller as the raw string. The billing contract calls CreditReason
// an open set, so a value added later must not become a decode error.
func TestCreditReasonAccountRestoredAndUnknown(t *testing.T) {
	const tmpl = `{"id":"0193a1f0-0000-7000-8000-000000000001","delta":50,` +
		`"balance_after":50,"expires_at_after":null,"reason":%q,` +
		`"free_reason":null,"ref_type":"STAFF","ref_id":null,` +
		`"created_at":"2026-11-12T00:00:00Z"}`

	for _, tc := range []struct {
		sent string
		want CreditReason
	}{
		{"ACCOUNT_RESTORED", CreditAccountRestored},
		{"EXPIRY_EXTENDED", CreditExpiryExtended},
		{"SOMETHING_ADDED_LATER", CreditReason("SOMETHING_ADDED_LATER")},
	} {
		var e CreditEntry
		if err := json.Unmarshal([]byte(fmt.Sprintf(tmpl, tc.sent)), &e); err != nil {
			t.Fatalf("reason %q must decode: %v", tc.sent, err)
		}
		if e.Reason != tc.want {
			t.Errorf("reason %q decoded to %q, want %q", tc.sent, e.Reason, tc.want)
		}
	}

	if CreditAccountRestored != "ACCOUNT_RESTORED" {
		t.Errorf("CreditAccountRestored = %q, want ACCOUNT_RESTORED", CreditAccountRestored)
	}
}

// TestWalletSlipDecodesWithoutABank: a wallet transfer has no bank, so the API
// sends sender.bank as null. Kind says which field to read, and Bank is a
// pointer, so the null arrives as nil and cannot be mistaken for a bank whose
// fields are empty.
func TestWalletSlipDecodesWithoutABank(t *testing.T) {
	const body = `{"request_id":"r1","outcome":"FOUND","checked_at":"2026-10-29T10:41:02+07:00","slip":{` +
		`"trans_ref":"630210534087","transferred_at":"2026-10-29T10:33:00+07:00","transferred_at_precision":"MINUTE",` +
		`"amount":{"satang":5000,"currency":"THB"},"sender_note":"ค่าอาหาร",` +
		`"sender":{"kind":"WALLET","bank":null,"wallet":{"code":"TRUEMONEY","name_th":null,"name_en":"TrueMoney Wallet"},` +
		`"name_th":null,"name_en":null,"account":"7711","account_masked":"087-xxx-7711"},` +
		`"receiver":{"kind":"BANK_ACCOUNT","bank":{"code":"GSB","bot_code":"030","name_th":null,"name_en":null},` +
		`"name_th":null,"name_en":null,"account":null}}}`

	var c SlipCheck
	if err := json.Unmarshal([]byte(body), &c); err != nil {
		t.Fatalf("a wallet slip must decode: %v", err)
	}
	s := c.Slip
	if s == nil || s.Sender == nil {
		t.Fatal("the full slip must be there on FOUND")
	}
	if s.Sender.Kind != PartyKindWallet {
		t.Errorf("Kind = %q, want WALLET", s.Sender.Kind)
	}
	// This is the assertion that changed with the pointer. It used to read
	// Bank.Code and expect "", which passed for a null bank and equally for a
	// bank the API sent with an empty code — the two were the same value.
	if s.Sender.Bank != nil {
		t.Errorf("a wallet has no bank, so Bank must be nil; got %+v", s.Sender.Bank)
	}
	if s.Sender.Wallet == nil || s.Sender.Wallet.Code != "TRUEMONEY" {
		t.Errorf("Wallet = %+v, want code TRUEMONEY", s.Sender.Wallet)
	}
	if s.Sender.AccountMasked == nil || *s.Sender.AccountMasked != "087-xxx-7711" {
		t.Errorf("AccountMasked = %v, want the wallet's phone number", s.Sender.AccountMasked)
	}
	if s.SenderNote == nil || *s.SenderNote != "ค่าอาหาร" {
		t.Errorf("SenderNote = %v, want the payer's message", s.SenderNote)
	}
	if s.TransferredAtPrecision != TimePrecisionMinute {
		t.Errorf("TransferredAtPrecision = %q, want MINUTE", s.TransferredAtPrecision)
	}
}

// TestAWalletReceiverDecodesWithoutABank uses the document's own found_wallet
// example: a wallet sent to a wallet, so the receiver carries kind WALLET and
// no bank either. ReceiverKind gained WALLET in the same release.
func TestAWalletReceiverDecodesWithoutABank(t *testing.T) {
	const body = `{"request_id":"r1","code":"CHK-7K3M9-QX2HX","outcome":"FOUND",` +
		`"checked_at":"2026-12-02T18:20:11+07:00","slip":{` +
		`"trans_ref":"50058987249089","transferred_at":"2026-10-03T11:52:00+07:00",` +
		`"transferred_at_precision":"MINUTE","amount":{"satang":100,"currency":"THB"},` +
		`"sender":{"kind":"WALLET","bank":null,"wallet":{"code":"TRUEMONEY","name_th":"ทรูมันนี่ วอลเล็ท","name_en":"TrueMoney Wallet"},` +
		`"name_th":null,"name_en":null,"account":"7711","account_masked":"087-xxx-7711"},` +
		`"receiver":{"kind":"WALLET","bank":null,"wallet":{"code":"TRUEMONEY","name_th":"ทรูมันนี่ วอลเล็ท","name_en":"TrueMoney Wallet"},` +
		`"name_th":null,"name_en":null,"account":"9754","account_masked":"097-xxx-9754"},` +
		`"sender_note":"ค่าอาหาร"}}`

	var c SlipCheck
	if err := json.Unmarshal([]byte(body), &c); err != nil {
		t.Fatalf("a wallet-to-wallet slip must decode: %v", err)
	}
	s := c.Slip
	if s == nil || s.Receiver == nil {
		t.Fatal("the full slip must be there on FOUND")
	}
	r := s.Receiver
	if r.Kind != ReceiverWallet {
		t.Errorf("Kind = %q, want WALLET", r.Kind)
	}
	if r.Bank != nil {
		t.Errorf("a wallet receiver has no bank; got %+v", r.Bank)
	}
	if r.Wallet == nil || r.Wallet.Code != "TRUEMONEY" {
		t.Errorf("Wallet = %+v, want code TRUEMONEY", r.Wallet)
	}
	if r.AccountMasked == nil || *r.AccountMasked != "097-xxx-9754" {
		t.Errorf("AccountMasked = %v, want the wallet's phone number", r.AccountMasked)
	}
	// Both sides are wallets here, so neither carries a name.
	if r.NameTH != nil || r.NameEN != nil {
		t.Errorf("names = %v / %v, want both nil", r.NameTH, r.NameEN)
	}
}

// TestWalletSummaryDecodesWithoutASenderBank: the history row of a wallet
// lookup. This is reachable before any wallet lookup succeeds.
func TestWalletSummaryDecodesWithoutASenderBank(t *testing.T) {
	const body = `{"request_id":"r1","outcome":"DUPLICATE","checked_at":"2026-10-29T10:41:02+07:00","slip":{` +
		`"trans_ref":"630210534087","kind":"WALLET","sender_bank":null,` +
		`"sender_wallet":{"code":"TRUEMONEY","name_th":null,"name_en":"TrueMoney Wallet"}}}`

	var c SlipCheck
	if err := json.Unmarshal([]byte(body), &c); err != nil {
		t.Fatalf("a wallet summary must decode: %v", err)
	}
	if c.Slip == nil || !c.Slip.IsSummary() {
		t.Fatal("want a summary")
	}
	if c.Slip.Kind != PartyKindWallet {
		t.Errorf("Kind = %q, want WALLET", c.Slip.Kind)
	}
	if c.Slip.SenderBank != nil {
		t.Errorf("a wallet summary has no sender bank; got %+v", c.Slip.SenderBank)
	}
	if c.Slip.SenderWallet == nil || c.Slip.SenderWallet.Code != "TRUEMONEY" {
		t.Errorf("SenderWallet = %+v, want code TRUEMONEY", c.Slip.SenderWallet)
	}
}

// TestAnswerWithoutTheWalletFieldsStillDecodes: every field added for wallets
// is optional here, although the document calls them required, because an
// answer from before they existed never carries them.
func TestAnswerWithoutTheWalletFieldsStillDecodes(t *testing.T) {
	const body = `{"request_id":"r1","outcome":"FOUND","checked_at":"2026-10-29T10:41:02+07:00","slip":{` +
		`"trans_ref":"630210534087","transferred_at":"2026-10-29T10:33:30+07:00",` +
		`"amount":{"satang":5000,"currency":"THB"},` +
		`"sender":{"bank":{"code":"KKP","bot_code":"069","name_th":null,"name_en":null},"name_th":null,"name_en":null,"account":null},` +
		`"receiver":{"kind":"BANK_ACCOUNT","bank":null,"name_th":null,"name_en":null,"account":null}}}`

	var c SlipCheck
	if err := json.Unmarshal([]byte(body), &c); err != nil {
		t.Fatalf("an older answer must still decode: %v", err)
	}
	s := c.Slip
	if s.Sender.Kind != "" {
		t.Errorf("Kind = %q, want empty on an older answer", s.Sender.Kind)
	}
	if s.Sender.Wallet != nil || s.SenderNote != nil || s.TransferredAtPrecision != "" {
		t.Error("the wallet fields must be absent, not invented")
	}
	if s.Sender.Bank.Code != "KKP" {
		t.Errorf("a bank slip still has its bank; got %q", s.Sender.Bank.Code)
	}
}

// A discount code that takes a fixed amount off carries no percent
// (contracts/billing 0.82.0, live 2026-12-19). Percent is a pointer so that
// case decodes to nil rather than to the zero value: reporting "0% off" on a
// money field is worse than reporting nothing at all. Code is set for a code
// and absent for a campaign discount.
func TestAFixedAmountDiscountCodeDecodesWithoutAPercent(t *testing.T) {
	const campaign = `{"id":"3f1c0f6e-4a2b-4c7d-8e9f-0a1b2c3d4e5f",` +
		`"percent":10,"amount":{"satang":10000,"currency":"THB"}}`
	const fixedAmountCode = `{"id":"3f1c0f6e-4a2b-4c7d-8e9f-0a1b2c3d4e5f",` +
		`"code":"EXAMPLE200","amount":{"satang":20000,"currency":"THB"}}`

	var withPercent Discount
	if err := json.Unmarshal([]byte(campaign), &withPercent); err != nil {
		t.Fatalf("a campaign discount must decode: %v", err)
	}
	if withPercent.Percent == nil {
		t.Fatal("Percent = nil, want 10: a campaign discount sends a percent")
	}
	if *withPercent.Percent != 10 {
		t.Errorf("Percent = %d, want 10", *withPercent.Percent)
	}
	if withPercent.Code != nil {
		t.Errorf("Code = %q, want absent for a campaign discount", *withPercent.Code)
	}

	var code Discount
	if err := json.Unmarshal([]byte(fixedAmountCode), &code); err != nil {
		t.Fatalf("a fixed-amount discount code must decode without a percent: %v", err)
	}
	// The whole point of the pointer: absent must not read as 0% off.
	if code.Percent != nil {
		t.Errorf("Percent = %d, want absent when the code takes a fixed amount off", *code.Percent)
	}
	if code.Code == nil || *code.Code != "EXAMPLE200" {
		t.Errorf("Code = %v, want EXAMPLE200", code.Code)
	}
	if code.Amount.Satang != 20000 {
		t.Errorf("Amount.Satang = %d, want 20000", code.Amount.Satang)
	}
}

// The response may leave lot_id out, and an entry can have a lot while its
// delta is 0: an expiry extension names the lot whose expiry moved.
func TestCreditEntryLotID(t *testing.T) {
	const tmpl = `{"id":"0193a1f0-0000-7000-8000-000000000001","delta":0,"balance_after":50,` +
		`"reason":"EXPIRY_EXTENDED","created_at":"2026-12-28T00:00:00Z"%s}`
	for name, tc := range map[string]struct{ field, want string }{
		"absent": {"", ""},
		"null":   {`,"lot_id":null`, ""},
		"value":  {`,"lot_id":"lot-1"`, "lot-1"},
	} {
		var e CreditEntry
		if err := json.Unmarshal([]byte(fmt.Sprintf(tmpl, tc.field)), &e); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := ""
		if e.LotID != nil {
			got = *e.LotID
		}
		if got != tc.want || (e.LotID == nil) != (tc.want == "") {
			t.Errorf("%s: LotID = %v, want %q", name, e.LotID, tc.want)
		}
	}
}
