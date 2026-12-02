// Command smoke exercises this SDK against the real API.
//
// It is here because an SDK that compiles and whose tests pass against
// recorded fixtures can still fail the first time it meets prod: a header the
// API rejects, a field the document describes but the deploy does not send, an
// error shape the typed error does not match. The unit suite cannot see any of
// that, by design — it must not need the network.
//
// It reads the key from a file and never prints it. Run it with
//
//	CHECKSLIP_SMOKE_KEY_FILE=/path/to/key go run ./examples/smoke
//
// A lookup that finds a transfer costs one credit, so the image step runs only
// when an image is given. The rest are reads and cost nothing.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	checkslip "github.com/Checkslip/sdk-go"
)

var failed int

func step(name string, fn func() (string, error)) {
	note, err := fn()
	if err != nil {
		failed++
		fmt.Printf("FAIL  %s: %v\n", name, err)
		return
	}
	fmt.Printf("PASS  %s: %s\n", name, note)
}

func main() {
	// os.Exit does not run deferred calls, so the work lives in run() and the
	// only exit is here, after run() has returned and its defers have run.
	os.Exit(run())
}

func run() int {
	path := os.Getenv("CHECKSLIP_SMOKE_KEY_FILE")
	if path == "" {
		fmt.Println("set CHECKSLIP_SMOKE_KEY_FILE to the file holding the key")
		return 2
	}
	// The path is the operator's own environment variable, which is the whole
	// point: the key is read from a file so it never appears in a command line
	// or in this program's output.
	raw, err := os.ReadFile(path) //nolint:gosec // operator-supplied path
	if err != nil {
		fmt.Printf("cannot read the key file: %v\n", err)
		return 2
	}
	// Only ever the trimmed contents, straight into the client. Never printed,
	// never put in an environment variable a child process would inherit.
	client := checkslip.NewClient(strings.TrimSpace(string(raw)))
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	step("banks", func() (string, error) {
		banks, err := client.Banks.List(ctx)
		if err != nil {
			return "", err
		}
		if len(banks) == 0 {
			return "", errors.New("the list is empty")
		}
		return fmt.Sprintf("%d banks, first %s", len(banks), banks[0].Code), nil
	})

	// A QR payload the API cannot read. It is refused before any bank is
	// asked, so it costs nothing, and it is the cheapest way to see whether
	// the typed error survives a real response.
	step("invalid qr is a typed error", func() (string, error) {
		_, err := client.Slips.Lookup(ctx, &checkslip.LookupParams{QR: "not-a-qr-payload"})
		var apiErr *checkslip.Error
		if !errors.As(err, &apiErr) {
			return "", fmt.Errorf("wanted a *checkslip.Error, got %T: %w", err, err)
		}
		if apiErr.Code != checkslip.CodeInvalidQR {
			return "", fmt.Errorf("wanted %s, got %s", checkslip.CodeInvalidQR, apiErr.Code)
		}
		return fmt.Sprintf("code %s, status %d", apiErr.Code, apiErr.StatusCode), nil
	})

	step("history page (slip:read)", func() (string, error) {
		page, err := client.Slips.List(ctx, &checkslip.ListSlipsParams{
			ListOptions: checkslip.ListOptions{Limit: 2},
		})
		if err != nil {
			return "", err
		}
		note := fmt.Sprintf("%d rows", len(page.Items))
		if len(page.Items) > 0 {
			// The document gives every row a `code`, and this SDK has no
			// field for it yet, so there is nothing to print. Decoding does
			// not fail: an unknown key is ignored. That is exactly why a
			// missing field has to be measured against the document rather
			// than waited for as an error.
			note += fmt.Sprintf(", first request %s", page.Items[0].RequestID)
		}
		return note, nil
	})

	step("credit balance (billing:read)", func() (string, error) {
		balance, err := client.Billing.Balance.Get(ctx)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d credits left", balance.Credits), nil
	})

	step("audit events (audit:read)", func() (string, error) {
		page, err := client.Audit.Events.List(ctx, &checkslip.ListAuditEventsParams{
			ListOptions: checkslip.ListOptions{Limit: 1},
		})
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d rows", len(page.Items)), nil
	})

	step("webhook endpoints (webhook:read)", func() (string, error) {
		page, err := client.Webhooks.Endpoints.List(ctx, &checkslip.ListOptions{Limit: 5})
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d endpoints", len(page.Items)), nil
	})

	step("event types (webhook:read)", func() (string, error) {
		types, err := client.Webhooks.EventTypes.List(ctx)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d event types", len(types)), nil
	})

	if image := os.Getenv("CHECKSLIP_SMOKE_IMAGE"); image != "" {
		step("wallet slip image (1 credit)", func() (string, error) {
			f, err := os.Open(image) //nolint:gosec // operator-supplied path
			if err != nil {
				return "", err
			}
			defer f.Close()
			check, err := client.Slips.Lookup(ctx, &checkslip.LookupParams{
				Image:    f,
				Filename: "slip.jpg",
			})
			if err != nil {
				return "", err
			}
			// No check.Code here: this SDK does not carry the document's
			// `code` yet. That gap is why this file exists.
			note := fmt.Sprintf("outcome %s, request %s", check.Outcome, check.RequestID)
			if check.Slip != nil {
				note += fmt.Sprintf(", kind %q, summary %v",
					check.Slip.Kind, check.Slip.IsSummary())
			}
			return note, nil
		})
	} else {
		fmt.Println("SKIP  wallet slip image: set CHECKSLIP_SMOKE_IMAGE to run it")
	}

	fmt.Println()
	if failed > 0 {
		fmt.Printf("go: %d step(s) failed\n", failed)
		return 1
	}
	fmt.Println("go: ALL PASS")
	return 0
}
