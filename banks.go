package checkslip

import "context"

// BanksService lists the banks whose transfers can be looked up.
type BanksService struct{ c *Client }

// SupportedBank is a bank whose transfers can be looked up.
type SupportedBank struct {
	Code    string `json:"code"`
	BOTCode string `json:"bot_code"`
	NameTH  string `json:"name_th"`
	NameEN  string `json:"name_en"`
	// SupportedSince is the day lookups for this bank started.
	SupportedSince Date `json:"supported_since"`
	// LandingPage reports whether checkslip.com has a page for this bank.
	LandingPage bool `json:"landing_page"`
	// LookbackDays is how many days back a transfer can be looked up.
	// Older slips get CodeTooOld.
	LookbackDays int `json:"lookback_days"`
}

// SupportedWallet is a wallet whose transfers can be looked up.
type SupportedWallet struct {
	Code   string `json:"code"`
	NameTH string `json:"name_th"`
	NameEN string `json:"name_en"`
	// SupportedSince is the day lookups for this wallet started.
	SupportedSince Date `json:"supported_since"`
	// LookbackDays is how many days back a transfer can be looked up. It is
	// nil when that has not been measured for this wallet, which is not the
	// same as zero days.
	LookbackDays *int `json:"lookback_days"`
}

// List returns the supported banks. It needs no API key.
//
// The response also carries the wallets we can look up; read them with
// Wallets.
func (s *BanksService) List(ctx context.Context, opts ...RequestOption) ([]SupportedBank, error) {
	var out struct {
		Items []SupportedBank `json:"items"`
	}
	req := getReq("/api/banks", nil, opts)
	req.noAuth = true
	if _, err := s.c.doJSON(ctx, req, &out); err != nil {
		return nil, err
	}
	return out.Items, nil
}

// Wallets returns the wallets whose transfers we can look up, listed apart
// from the banks. It needs no API key.
//
// For a wallet, only a transfer from one wallet to another is looked up; a
// wallet slip of any other kind answers INVALID_QR.
//
// An empty list means no wallet can be looked up.
func (s *BanksService) Wallets(ctx context.Context, opts ...RequestOption) ([]SupportedWallet, error) {
	// The field is optional in the contract, and a missing one decodes to an
	// empty slice on purpose rather than to an error: this SDK ships only
	// after the deploy that added the field, so to a customer "absent" and
	// "none" are the same answer. Do not turn this into an error or a
	// pointer. If the field ever becomes conditional — per package, say —
	// then "An empty list means no wallet can be looked up" on Wallets stops
	// being true and has to change with it.
	var out struct {
		Wallets []SupportedWallet `json:"wallets"`
	}
	req := getReq("/api/banks", nil, opts)
	req.noAuth = true
	if _, err := s.c.doJSON(ctx, req, &out); err != nil {
		return nil, err
	}
	return out.Wallets, nil
}
