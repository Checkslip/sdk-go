package checkslip

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// route is one expected call to the fake API.
type route struct {
	method, path string
	status       int
	body         string
	check        func(t *testing.T, r *http.Request, body []byte)
}

func routes(t *testing.T, rs ...route) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for _, rt := range rs {
			if r.Method == rt.method && r.URL.EscapedPath() == rt.path {
				b, _ := io.ReadAll(r.Body)
				if rt.check != nil {
					rt.check(t, r, b)
				}
				if rt.status == http.StatusNoContent {
					w.WriteHeader(rt.status)
					return
				}
				writeJSON(w, rt.status, rt.body)
				return
			}
		}
		t.Errorf("unexpected %s %s", r.Method, r.URL.EscapedPath())
		writeProblem(w, 404, "NOT_FOUND")
	}
}

func wantKey(t *testing.T, r *http.Request, _ []byte) {
	t.Helper()
	if r.Header.Get("Idempotency-Key") == "" {
		t.Errorf("%s %s sent no Idempotency-Key", r.Method, r.URL.Path)
	}
}

func TestBillingUsageBanks(t *testing.T) {
	c, _ := newTestClient(t, routes(t,
		route{method: "GET", path: "/api/billing/balance", status: 200,
			body: `{"account_id":"a","credits":120,"low":true,"threshold":150,"credits_per_year":1800,"expires_at":null,"updated_at":"2026-11-01T00:00:00Z","last_entry_id":null,"next_expires_at":"2027-02-01T00:00:00Z","lots":[{"id":"lot-1","kind":"CAMPAIGN","campaign_id":"c-1","campaign_name":{"th":"โปรเปิดตัว","en":"Launch offer"},"credits_left":20,"granted":50,"expires_at":"2027-02-01T00:00:00Z","usable":true,"usable_today":5},{"id":"lot-2","kind":"PAID","campaign_id":null,"campaign_name":null,"credits_left":100,"granted":null,"expires_at":"2027-11-01T00:00:00Z","usable":true,"usable_today":null}]}`},
		route{method: "PUT", path: "/api/billing/billing-info", status: 200, body: `{"buyer_type":"COMPANY","name":"ACME","tax_id":"0105555555555"}`,
			check: func(t *testing.T, r *http.Request, b []byte) {
				if !strings.Contains(string(b), `"tax_id":"0105555555555"`) {
					t.Errorf("body %s", b)
				}
			}},
		route{method: "GET", path: "/api/billing/ledger", status: 200,
			body: `{"items":[{"id":"e1","delta":-1,"balance_after":119,"reason":"SLIP_CHARGE","lot_id":"lot-2","created_at":"2026-11-01T00:00:00Z"}],"next_cursor":null}`,
			check: func(t *testing.T, r *http.Request, _ []byte) {
				if r.URL.Query().Get("reason") != "PURCHASE,EXPIRE" {
					t.Errorf("reason %q", r.URL.Query().Get("reason"))
				}
			}},
		route{method: "GET", path: "/api/billing/orders/o1", status: 200, body: `{"id":"o1","code":"ORD-7K2M9-4PQR8","status":"PAID","package_code":"P1","package_name_th":"x","credits":100,"amount":{"satang":19900,"currency":"THB"},"vat":{"satang":1302,"currency":"THB"},"created_at":"2026-11-01T00:00:00Z"}`},
		route{method: "POST", path: "/api/billing/orders/o1/sync", status: 200, body: `{"id":"o1","status":"PAID","package_code":"P1","package_name_th":"x","credits":100,"amount":{"satang":19900,"currency":"THB"},"created_at":"2026-11-01T00:00:00Z"}`},
		route{method: "GET", path: "/api/billing/packages", status: 200, body: `{"checkout_open":true,"prices_include_vat":true,"vat_rate_bp":700,"buyer_address_required":true,"recommended_code":"P1","items":[{"code":"P1","credits":100,"price":{"satang":19900,"currency":"THB"},"price_total":{"satang":21293,"currency":"THB"},"price_per_credit":{"satang":199,"currency":"THB"},"price_per_credit_baht":"1.990"}]}`},
		route{method: "GET", path: "/api/billing/receipts/rc1", status: 200, body: `{"id":"rc1","receipt_no":"RC-202611-0001","seller":{"name":"S"},"vat":{"rate_bp":700,"base":{"satang":100,"currency":"THB"},"amount":{"satang":7,"currency":"THB"}},"lines":[{"description":"d","quantity":1,"amount":{"satang":107,"currency":"THB"}}],"total":{"satang":107,"currency":"THB"},"payment_method":"CARD"}`},
		route{method: "GET", path: "/api/usage", status: 200,
			body: `{"interval":"DAY","as_of":"2026-11-02T00:00:00Z","from":"2026-11-01","to":"2026-11-02","timezone":"Asia/Bangkok","buckets":[{"start":"2026-11-01","checks":5,"charged":3,"free_not_found":2}],"totals":{"checks":5,"charged":3}}`,
			check: func(t *testing.T, r *http.Request, _ []byte) {
				q := r.URL.Query()
				if q.Get("from") != "2026-11-01" || q.Get("to") != "2026-11-02" || q.Get("interval") != "DAY" {
					t.Errorf("usage query %v", q)
				}
			}},
		route{method: "GET", path: "/api/banks", status: 200, body: `{"items":[{"code":"KBANK","bot_code":"004","name_th":"กสิกรไทย","name_en":"Kasikornbank","supported_since":"2026-10-01","landing_page":true,"lookback_days":30}]}`},
	))
	ctx := context.Background()

	b, err := c.Billing.Balance.Get(ctx)
	// Basis stays empty: the live answer has carried no threshold_basis since
	// billing 0.48.0 (9 Nov 2026).
	if err != nil || b.Credits != 120 || !b.Low || b.ExpiresAt != nil || b.Basis != "" {
		t.Fatalf("balance %+v %v", b, err)
	}
	// The lots behind that total: a campaign lot that expires first, then the
	// paid one. Credits is their sum, and NextExpiresAt is the first expiry.
	if b.CreditsPerYear == nil || *b.CreditsPerYear != 1800 {
		t.Errorf("credits_per_year = %v", b.CreditsPerYear)
	}
	if len(b.Lots) != 2 {
		t.Fatalf("lots = %+v", b.Lots)
	}
	first := b.Lots[0]
	if first.Kind != LotKindCampaign || first.CreditsLeft != 20 || first.Granted == nil || *first.Granted != 50 {
		t.Errorf("first lot = %+v", first)
	}
	if first.CampaignName == nil || first.CampaignName.EN != "Launch offer" || first.CampaignName.TH != "โปรเปิดตัว" {
		t.Errorf("campaign name = %+v", first.CampaignName)
	}
	if first.UsableToday == nil || *first.UsableToday != 5 || !first.Usable {
		t.Errorf("campaign lot usability = %+v", first)
	}
	// The paid lot has no campaign and no daily number, and nil is not zero:
	// a caller can tell "no limit" from "nothing left today".
	paid := b.Lots[1]
	if paid.Kind != LotKindPaid || paid.CampaignID != nil || paid.CampaignName != nil || paid.Granted != nil || paid.UsableToday != nil {
		t.Errorf("paid lot = %+v", paid)
	}
	// The soonest expiry of the two lots, which is the campaign one.
	if b.NextExpiresAt == nil || !b.NextExpiresAt.Equal(first.ExpiresAt) {
		t.Errorf("next_expires_at = %v, want the first lot's %v", b.NextExpiresAt, first.ExpiresAt)
	}
	info, err := c.Billing.Info.Update(ctx, &BillingInfo{BuyerType: BuyerCompany, Name: "ACME", TaxID: "0105555555555"})
	if err != nil || info.Name != "ACME" {
		t.Fatalf("info %+v %v", info, err)
	}
	led, err := c.Billing.Ledger.List(ctx, &LedgerParams{Reason: []CreditReason{CreditPurchase, CreditExpire}})
	if err != nil || len(led.Items) != 1 || led.Items[0].Delta != -1 {
		t.Fatalf("ledger %+v %v", led, err)
	}
	// Which lot the credit came out of, so a reader can match an entry to a
	// lot in the balance.
	if led.Items[0].LotID == nil || *led.Items[0].LotID != "lot-2" {
		t.Errorf("lot_id = %v", led.Items[0].LotID)
	}
	o, err := c.Billing.Orders.Get(ctx, "o1")
	if err != nil || o.Amount.String() != "199.00 THB" {
		t.Fatalf("order %+v %v", o, err)
	}
	// The code a customer sees and can quote, rather than the uuid.
	if o.Code != "ORD-7K2M9-4PQR8" {
		t.Errorf("order code = %q", o.Code)
	}
	// VAT sits inside Amount. The fixture's 13.02 is the VAT within 199.00,
	// not on top of it, which is what the field's doc comment promises.
	if o.VAT == nil || o.VAT.String() != "13.02 THB" {
		t.Errorf("order vat = %v, want 13.02 THB", o.VAT)
	}
	// An order without VAT leaves the field nil rather than zero, so a
	// caller can tell "no VAT" from "zero VAT".
	var noVAT Order
	if err := json.Unmarshal([]byte(`{"id":"o2","status":"PAID","package_code":"P1","package_name_th":"x","credits":1,"amount":{"satang":100,"currency":"THB"},"created_at":"2026-11-01T00:00:00Z"}`), &noVAT); err != nil {
		t.Fatal(err)
	}
	if noVAT.VAT != nil {
		t.Errorf("order without vat = %v, want nil", noVAT.VAT)
	}
	if _, err := c.Billing.Orders.Sync(ctx, "o1"); err != nil {
		t.Fatal(err)
	}
	pk, err := c.Billing.Packages.List(ctx)
	if err != nil || !pk.CheckoutOpen || pk.Items[0].Credits != 100 {
		t.Fatalf("packages %+v %v", pk, err)
	}
	// The VAT fields are read, not derived: a reader who multiplies or adds
	// instead of reading them is the mistake these fields exist to prevent.
	if !pk.BuyerAddressRequired {
		t.Error("buyer_address_required = false, want true")
	}
	if pk.VATRateBP != 700 {
		t.Errorf("vat_rate_bp = %d, want 700", pk.VATRateBP)
	}
	if got := pk.Items[0].PriceTotal.Satang; got != 21293 {
		t.Errorf("price_total = %d satang, want 21293", got)
	}
	// The recommended code names one of the packages in the same response, so
	// a caller can match it without a second request.
	if pk.RecommendedCode == nil || *pk.RecommendedCode != "P1" {
		t.Errorf("recommended_code = %v, want \"P1\"", pk.RecommendedCode)
	}
	if got := pk.Items[0].PricePerCreditBaht; got != "1.990" {
		t.Errorf("price_per_credit_baht = %q, want \"1.990\"", got)
	}
	rc, err := c.Billing.Receipts.Get(ctx, "rc1")
	if err != nil || rc.VAT.RateBP != 700 || rc.PaymentMethod != PaymentCard {
		t.Fatalf("receipt %+v %v", rc, err)
	}
	u, err := c.Usage.Get(ctx, &UsageParams{Interval: UsageDay, From: Date{2026, time.November, 1}, To: Date{2026, time.November, 2}})
	if err != nil || u.Buckets[0].Start.String() != "2026-11-01" || u.Buckets[0].FreeNotFound != 2 || u.Totals.Charged != 3 {
		t.Fatalf("usage %+v %v", u, err)
	}
	banks, err := c.Banks.List(ctx)
	if err != nil || len(banks) != 1 || banks[0].LookbackDays != 30 || banks[0].SupportedSince != (Date{2026, time.October, 1}) {
		t.Fatalf("banks %+v %v", banks, err)
	}
}

func TestWebhookEndpointsAndDeliveries(t *testing.T) {
	const ep = `{"id":"ep_1","url":"https://shop.test/hooks","description":null,"event_types":["slip.checked"],"enabled":true,"disabled_reason":null,"secret_hint":"…a1b2","created_at":"2026-11-01T00:00:00Z","updated_at":"2026-11-01T00:00:00Z"}`
	const dl = `{"id":"dl_1","message_id":"msg_1","request_id":null,"endpoint_id":"ep_1","event_type":"webhook.test","status":"PENDING","attempt_count":0,"next_attempt_at":"2026-11-01T00:00:00Z","last_attempt_at":null,"last_http_status":null,"created_at":"2026-11-01T00:00:00Z"}`
	c, _ := newTestClient(t, routes(t,
		route{method: "POST", path: "/api/webhooks/endpoints", status: 201,
			body: strings.TrimSuffix(ep, "}") + `,"secret":"whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"}`},
		route{method: "GET", path: "/api/webhooks/endpoints", status: 200, body: `{"items":[` + ep + `],"next_cursor":null}`},
		route{method: "PATCH", path: "/api/webhooks/endpoints/ep_1", status: 200, body: ep,
			check: func(t *testing.T, r *http.Request, b []byte) {
				if r.Header.Get("Content-Type") != "application/merge-patch+json" {
					t.Errorf("Content-Type %q", r.Header.Get("Content-Type"))
				}
				var m map[string]any
				_ = json.Unmarshal(b, &m)
				if v, ok := m["description"]; !ok || v != nil {
					t.Errorf("description not cleared: %s", b)
				}
				if m["enabled"] != false || len(m) != 2 {
					t.Errorf("patch body %s", b)
				}
			}},
		route{method: "DELETE", path: "/api/webhooks/endpoints/ep_1", status: 204},
		route{method: "POST", path: "/api/webhooks/endpoints/ep_1/recover", status: 202,
			body: `{"endpoint_id":"ep_1","since":"2026-11-01T00:00:00Z","until":"2026-11-02T00:00:00Z"}`,
			check: func(t *testing.T, r *http.Request, b []byte) {
				wantKey(t, r, b)
				if strings.Contains(string(b), "until") {
					t.Errorf("zero Until sent: %s", b)
				}
			}},
		route{method: "POST", path: "/api/webhooks/endpoints/ep_1/secret/rotate", status: 200,
			body: `{"secret":"whsec_x","previous_secret_expires_at":"2026-11-02T00:00:00Z"}`, check: wantKey},
		route{method: "POST", path: "/api/webhooks/endpoints/ep_1/test", status: 202, body: dl, check: wantKey},
		route{method: "GET", path: "/api/webhooks/deliveries/dl_1", status: 200,
			body: strings.TrimSuffix(dl, "}") + `,"payload":{"type":"webhook.test","timestamp":"2026-11-01T00:00:00Z","data":{"endpoint_id":"ep_1"}},"payload_expires_at":"2026-12-01T00:00:00Z","attempts":[{"attempt_no":1,"attempted_at":"2026-11-01T00:00:01Z","outcome":"HTTP_ERROR","http_status":500,"duration_ms":120,"response_excerpt":"oops"}]}`},
		route{method: "POST", path: "/api/webhooks/deliveries/dl_1/redeliver", status: 202, body: dl, check: wantKey},
		route{method: "GET", path: "/api/webhooks/deliveries", status: 200, body: `{"items":[` + dl + `],"next_cursor":null}`,
			check: func(t *testing.T, r *http.Request, _ []byte) {
				if r.URL.Query().Get("status") != "FAILED" || r.URL.Query().Get("endpoint_id") != "ep_1" {
					t.Errorf("deliveries query %v", r.URL.Query())
				}
			}},
		route{method: "GET", path: "/api/webhooks/event-types", status: 200, body: `{"items":[{"type":"slip.checked","description":"d","description_en":"d","subscribable":true}]}`},
	))
	ctx := context.Background()

	created, err := c.Webhooks.Endpoints.Create(ctx, &CreateEndpointParams{URL: "https://shop.test/hooks", EventTypes: []EventType{EventSlipChecked}})
	if err != nil || created.Secret == "" || created.ID != "ep_1" || created.DisabledReason != "" {
		t.Fatalf("create %+v %v", created, err)
	}
	if _, err := NewWebhookVerifier(created.Secret); err != nil {
		t.Fatalf("created secret unusable: %v", err)
	}
	all := c.Webhooks.Endpoints.ListAll(ctx, nil)
	n := 0
	for all.Next() {
		n++
	}
	if all.Err() != nil || n != 1 {
		t.Fatalf("list n=%d err=%v", n, all.Err())
	}
	off := false
	if _, err := c.Webhooks.Endpoints.Update(ctx, "ep_1", &UpdateEndpointParams{Enabled: &off, ClearDescription: true}); err != nil {
		t.Fatal(err)
	}
	if err := c.Webhooks.Endpoints.Delete(ctx, "ep_1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Webhooks.Endpoints.Recover(ctx, "ep_1", &RecoverParams{Since: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	rot, err := c.Webhooks.Endpoints.RotateSecret(ctx, "ep_1")
	if err != nil || rot.Secret != "whsec_x" {
		t.Fatalf("rotate %+v %v", rot, err)
	}
	if _, err := c.Webhooks.Endpoints.SendTest(ctx, "ep_1"); err != nil {
		t.Fatal(err)
	}
	d, err := c.Webhooks.Deliveries.Get(ctx, "dl_1")
	if err != nil || len(d.Attempts) != 1 || *d.Attempts[0].HTTPStatus != 500 {
		t.Fatalf("delivery %+v %v", d, err)
	}
	ev, err := ParseWebhookEvent(d.Payload)
	if err != nil || ev.Type != EventWebhookTest {
		t.Fatalf("payload %v %v", ev, err)
	}
	if _, err := c.Webhooks.Deliveries.Redeliver(ctx, "dl_1"); err != nil {
		t.Fatal(err)
	}
	page, err := c.Webhooks.Deliveries.List(ctx, &ListDeliveriesParams{EndpointID: "ep_1", Status: DeliveryFailed})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("deliveries %+v %v", page, err)
	}
	// A test message has no lookup behind it, so request_id is null and the
	// field is nil rather than an empty string: the doc comment tells the
	// reader not to call GET with it, and nil is what makes that checkable
	// (checkslip/webhook h-mwp6pbmg810).
	if page.Items[0].RequestID != nil {
		t.Errorf("webhook.test delivery request_id = %v, want nil", page.Items[0].RequestID)
	}
	types, err := c.Webhooks.EventTypes.List(ctx)
	if err != nil || len(types) != 1 || !types[0].Subscribable {
		t.Fatalf("types %+v %v", types, err)
	}
}

// hiddenFields left the Checkslip API. The published OpenAPI document is the arbiter
// of what the SDK exposes, so this is what it dropped. latency_ms, upstream_ms and checked_elsewhere are still in
// the contract and the SDK carries them, so they are deliberately absent here.
//
// assurance is the one that never arrived rather than left: customer routes
// answer an audit event from an allow-list, so actor.assurance has never been
// part of an answer a customer can read. AuditActor is reached through
// AuditEventRecord.Actor, which the walk below recurses into.
var hiddenFields = []string{
	"recorded_by", "chain", "trace_id", "build", "source_domain",
	"redactions", "causation_id", "assurance",
}

func TestNoHiddenFields(t *testing.T) {
	types := []any{
		SlipCheck{}, SlipCheckRecord{}, Slip{}, SlipCheckedData{}, SlipExport{}, SlipExportParams{},
		APIRequestRecord{}, AuditEventRecord{}, EvidenceExport{}, ExportManifest{},
		Balance{}, CreditEntry{}, Order{}, Receipt{}, Usage{}, SupportedBank{},
		Endpoint{}, EndpointWithSecret{}, Delivery{}, DeliveryDetail{}, WebhookEvent{},
		ListSlipsParams{}, ListRequestsParams{}, ListAuditEventsParams{},
		LookupParams{}, ExportManifest{},
	}
	seen := map[reflect.Type]bool{}
	var walk func(rt reflect.Type, path string)
	walk = func(rt reflect.Type, path string) {
		for rt.Kind() == reflect.Pointer || rt.Kind() == reflect.Slice || rt.Kind() == reflect.Map {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct || seen[rt] || rt.PkgPath() != reflect.TypeOf(Slip{}).PkgPath() {
			return
		}
		seen[rt] = true
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			name := strings.Split(f.Tag.Get("json"), ",")[0]
			for _, h := range hiddenFields {
				if name == h || strings.EqualFold(f.Name, strings.ReplaceAll(h, "_", "")) {
					t.Errorf("%s.%s exposes %s", path, f.Name, h)
				}
			}
			walk(f.Type, path+"."+f.Name)
		}
	}
	for _, v := range types {
		rt := reflect.TypeOf(v)
		walk(rt, rt.Name())
	}
	// Strings too: enum values, query keys and JSON tags in the source.
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range hiddenFields {
			if strings.Contains(string(src), `"`+h+`"`) || strings.Contains(string(src), `json:"`+h) {
				t.Errorf("%s mentions hidden field %q", f, h)
			}
		}
	}
}

// A delivery for a real lookup carries that lookup's id, which is what a
// reader passes to GET /api/slips/{request_id}.
func TestDeliveryCarriesTheLookupID(t *testing.T) {
	c, _ := newTestClient(t, routes(t,
		route{method: "GET", path: "/api/webhooks/deliveries/dl_2", status: 200,
			body: `{"id":"dl_2","message_id":"msg_2","request_id":"0192d4e0-7c1a-7b3e-9f00-1a2b3c4d5e6f","endpoint_id":"ep_1","event_type":"slip.checked","status":"DELIVERED","attempt_count":1,"next_attempt_at":null,"last_attempt_at":"2026-11-01T00:00:05Z","last_http_status":200,"created_at":"2026-11-01T00:00:00Z","payload":"{}","payload_expires_at":null,"attempts":[]}`},
	))

	d, err := c.Webhooks.Deliveries.Get(context.Background(), "dl_2")
	if err != nil {
		t.Fatal(err)
	}
	if d.RequestID == nil || *d.RequestID != "0192d4e0-7c1a-7b3e-9f00-1a2b3c4d5e6f" {
		t.Errorf("request_id = %v", d.RequestID)
	}
}

// The wallets the banks list carries, in both shapes the SDK can meet: the
// field present, and the field absent. Absent is not hypothetical — the route
// answered without it until the deploy that added it, and a self-hosted
// service can be older than the library for a long time. It has to read as no
// wallets rather than as an error, and nil is go's empty list.
func TestBanksWallets(t *testing.T) {
	c, _ := newTestClient(t, routes(t,
		route{method: "GET", path: "/api/banks", status: 200,
			body: `{"items":[{"code":"KBANK","bot_code":"004","name_th":"กสิกรไทย","name_en":"Kasikornbank","supported_since":"2026-10-01","landing_page":true,"lookback_days":30}],"wallets":[{"code":"TRUEMONEY","name_th":"ทรูมันนี่ วอลเล็ท","name_en":"TrueMoney Wallet","supported_since":"2026-12-02","lookback_days":null}]}`},
	))
	ctx := context.Background()

	wallets, err := c.Banks.Wallets(ctx)
	if err != nil || len(wallets) != 1 {
		t.Fatalf("wallets %+v %v", wallets, err)
	}
	w := wallets[0]
	if w.Code != "TRUEMONEY" || w.NameEN != "TrueMoney Wallet" {
		t.Errorf("wallet %+v", w)
	}
	if w.SupportedSince != (Date{2026, time.December, 2}) {
		t.Errorf("supported_since %v", w.SupportedSince)
	}
	// null means nobody has measured it, which is not zero days.
	if w.LookbackDays != nil {
		t.Errorf("lookback_days = %v, want nil", *w.LookbackDays)
	}
	// The same answer still hands back the banks only.
	banks, err := c.Banks.List(ctx)
	if err != nil || len(banks) != 1 || banks[0].Code != "KBANK" {
		t.Fatalf("banks %+v %v", banks, err)
	}
}

func TestBanksWalletsFieldAbsent(t *testing.T) {
	c, _ := newTestClient(t, routes(t,
		route{method: "GET", path: "/api/banks", status: 200,
			body: `{"items":[{"code":"KBANK","bot_code":"004","name_th":"กสิกรไทย","name_en":"Kasikornbank","supported_since":"2026-10-01","landing_page":true,"lookback_days":30}]}`},
	))
	wallets, err := c.Banks.Wallets(context.Background())
	if err != nil {
		t.Fatalf("a banks answer without the wallets field must not be an error: %v", err)
	}
	if len(wallets) != 0 {
		t.Errorf("wallets = %+v, want none", wallets)
	}
}

func TestPackagesRecommendedCodeIsNilWhenNoPackageIsMarked(t *testing.T) {
	// null has two causes the document treats the same: no code is set, or the
	// code set is not on sale. Either way no package is labelled.
	c, _ := newTestClient(t, routes(t,
		route{method: "GET", path: "/api/billing/packages", status: 200,
			body: `{"checkout_open":true,"prices_include_vat":true,"vat_rate_bp":700,"buyer_address_required":true,"recommended_code":null,"items":[]}`},
	))
	pk, err := c.Billing.Packages.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if pk.RecommendedCode != nil {
		t.Errorf("recommended_code = %q, want nil", *pk.RecommendedCode)
	}
}

// A step-up proof reaches the wire. The Checkslip assistant confirms a
// password before it asks for an export and sends the proof with the request,
// so the field has to be sent when it is set and left out when it is not:
// a key present as null would look like a failed confirmation.
func TestEvidenceExportSendsTheStepUpProof(t *testing.T) {
	const ready = `{"export_id":"exp_1","status":"QUEUED","from_day":"2026-12-01","to_day":"2026-12-02",` +
		`"streams":["AUDIT_EVENTS"],"created_at":"2026-12-03T00:00:00Z","created_by":{"type":"USER"}}`
	proof := "proof-token"
	for _, tc := range []struct {
		name  string
		proof *string
		want  bool
	}{
		{"set", &proof, true},
		{"not set", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent map[string]any
			c, _ := newTestClient(t, routes(t, route{
				method: "POST", path: "/api/audit/exports", status: 202, body: ready,
				check: func(t *testing.T, _ *http.Request, b []byte) {
					t.Helper()
					if err := json.Unmarshal(b, &sent); err != nil {
						t.Fatal(err)
					}
				},
			}))
			_, err := c.Audit.Exports.Create(context.Background(), &CreateEvidenceExportParams{
				FromDay:     Date{Year: 2026, Month: 12, Day: 1},
				ToDay:       Date{Year: 2026, Month: 12, Day: 2},
				StepUpProof: tc.proof,
			})
			if err != nil {
				t.Fatal(err)
			}
			got, ok := sent["step_up_proof"]
			if tc.want {
				if !ok || got != proof {
					t.Errorf("step_up_proof = %v (present %v), want %q", got, ok, proof)
				}
			} else if ok {
				t.Errorf("step_up_proof was sent as %v when it was not set", got)
			}
		})
	}
}

func TestPackageListBuyerAddressRequired(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		want        bool
	}{
		{"absent", "", false},
		{"false", `"buyer_address_required":false,`, false},
		{"true", `"buyer_address_required":true,`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got PackageList
			body := `{"checkout_open":true,` + tc.field + `"items":[]}`
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatal(err)
			}
			if got.BuyerAddressRequired != tc.want {
				t.Errorf("BuyerAddressRequired = %v, want %v", got.BuyerAddressRequired, tc.want)
			}
		})
	}
}
