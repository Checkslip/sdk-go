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

	// The only step that writes. Everything it creates is deleted in the
	// same step, including when a check in the middle fails: an endpoint
	// left behind on a real account would keep receiving deliveries.
	//
	// It needs a key that may write webhooks. With a read-only key the API
	// refuses the create and the step says so instead of failing, so one
	// file works with either key.
	step("webhook endpoint lifecycle (webhook:write)", func() (string, error) {
		url := fmt.Sprintf("https://example.com/checkslip-sdk-smoke/%d", time.Now().UnixNano())
		created, err := client.Webhooks.Endpoints.Create(ctx, &checkslip.CreateEndpointParams{
			URL:         url,
			Description: "checkslip SDK smoke test, deleted in the same run",
			// Only a type the API reports as subscribable is accepted
			// here. EventType also holds "webhook.test", which the API
			// refuses in this field with UNKNOWN_EVENT_TYPE: it is a
			// type the API sends, not one you can subscribe to.
			EventTypes: []checkslip.EventType{checkslip.EventSlipChecked},
		})
		if err != nil {
			var apiErr *checkslip.Error
			if errors.As(err, &apiErr) {
				switch apiErr.Code {
				case checkslip.CodeForbidden:
					return "skipped: this key cannot write webhooks", nil
				case checkslip.CodeEndpointLimitReached:
					return "skipped: the account is at its endpoint limit, so nothing was created", nil
				}
			}
			return "", err
		}

		var done []string
		// The happy path deletes below, so that the delete itself is
		// checked. This is the safety net for a check that fails before
		// then: it must not report a leftover when there is none, so it
		// does nothing once the delete has succeeded, and it treats "no
		// such endpoint" as already gone.
		//
		// The error is printed rather than returned: it must not replace
		// the failure that led here, and it has to be said out loud
		// because it leaves something behind on a real account.
		deleted := false
		defer func() {
			if deleted {
				return
			}
			err := client.Webhooks.Endpoints.Delete(ctx, created.ID)
			if err == nil {
				return
			}
			var apiErr *checkslip.Error
			if errors.As(err, &apiErr) && apiErr.Code == checkslip.CodeEndpointNotFound {
				return
			}
			fmt.Printf("      LEFT BEHIND: delete %s failed: %v\n", created.ID, err)
		}()

		if created.URL != url {
			return "", fmt.Errorf("url came back as %q", created.URL)
		}
		// Whether the secret arrived is worth checking. The value itself is
		// never printed.
		if created.Secret == "" {
			return "", errors.New("create returned no secret")
		}
		done = append(done, "created "+created.ID)

		fetched, err := client.Webhooks.Endpoints.Get(ctx, created.ID)
		if err != nil {
			return "", fmt.Errorf("get after create: %w", err)
		}
		if fetched.URL != url {
			return "", fmt.Errorf("get returned %q", fetched.URL)
		}
		if !fetched.Enabled {
			return "", errors.New("a new endpoint should be enabled")
		}
		hintBefore := fetched.SecretHint

		note := "checkslip SDK smoke test, updated then deleted"
		updated, err := client.Webhooks.Endpoints.Update(ctx, created.ID, &checkslip.UpdateEndpointParams{
			Description: &note,
		})
		if err != nil {
			return "", fmt.Errorf("update: %w", err)
		}
		if updated.Description == nil || *updated.Description != note {
			return "", errors.New("update did not return the new description")
		}
		done = append(done, "updated")

		rotation, err := client.Webhooks.Endpoints.RotateSecret(ctx, created.ID)
		if err != nil {
			return "", fmt.Errorf("rotate: %w", err)
		}
		if rotation.PreviousSecretExpiresAt.IsZero() {
			return "", errors.New("rotation did not say when the old secret stops signing")
		}
		afterRotation, err := client.Webhooks.Endpoints.Get(ctx, created.ID)
		if err != nil {
			return "", fmt.Errorf("get after rotate: %w", err)
		}
		if afterRotation.SecretHint == hintBefore {
			return "", errors.New("the secret hint did not change, so the secret may not have")
		}
		done = append(done, "secret rotated")

		delivery, err := client.Webhooks.Endpoints.SendTest(ctx, created.ID)
		if err != nil {
			return "", fmt.Errorf("send test: %w", err)
		}
		done = append(done, "test delivery "+delivery.ID)

		if err := client.Webhooks.Endpoints.Delete(ctx, created.ID); err != nil {
			return "", fmt.Errorf("delete: %w", err)
		}
		deleted = true
		done = append(done, "deleted")
		if _, err := client.Webhooks.Endpoints.Get(ctx, created.ID); err == nil {
			return "", errors.New("the endpoint is still readable after delete")
		}
		done = append(done, "gone")

		return strings.Join(done, ", "), nil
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
