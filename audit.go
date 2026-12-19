package checkslip

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"
)

// AuditService reads the account's request records and activity, and builds
// evidence files of them for an auditor, a bank or a court. It needs an API
// key with audit:read; evidence files also need audit:export.
type AuditService struct {
	c *Client
	// Events is account activity, such as API keys created or members removed.
	Events *AuditEventsService
	// Requests is the log of requests this account sent.
	Requests *AuditRequestsService
	// Exports builds evidence files for an auditor, a bank or a court.
	Exports *AuditExportsService
}

// AuditEventsService reads account activity.
type AuditEventsService struct{ c *Client }

// AuditRequestsService reads the account's request log.
type AuditRequestsService struct{ c *Client }

// AuditExportsService builds and downloads evidence files.
type AuditExportsService struct{ c *Client }

// Fingerprint identifies the slip a request carried without storing it.
type Fingerprint struct {
	QRSHA256 string `json:"qr_sha256,omitempty"`
	TransRef string `json:"trans_ref,omitempty"`
}

// APIRequestRecord is the record of one request this account sent.
// Records hold no names, phone numbers, emails or full account numbers.
type APIRequestRecord struct {
	RequestID  string    `json:"request_id"`
	ReceivedAt time.Time `json:"received_at"`
	// LatencyMs is how long this request took, from receiving it to
	// answering it.
	LatencyMs int `json:"latency_ms"`
	// Channel may be nil.
	Channel    *Channel `json:"channel"`
	Method     string   `json:"method"`
	Route      string   `json:"route"`
	HTTPStatus int      `json:"http_status"`
	APIKeyID   *string  `json:"api_key_id,omitempty"`
	UserID     *string  `json:"user_id,omitempty"`
	// ClientIPPrefix is the caller's network (/24 or /48).
	ClientIPPrefix string `json:"client_ip_prefix,omitempty"`
	// ClientIPHMAC is a keyed hash of the full address, to match requests
	// from the same machine.
	ClientIPHMAC string       `json:"client_ip_hmac,omitempty"`
	UserAgent    string       `json:"user_agent,omitempty"`
	OutcomeCode  string       `json:"outcome_code,omitempty"`
	Fingerprint  *Fingerprint `json:"fingerprint,omitempty"`
}

// AuditActor is who performed an audited action.
type AuditActor struct {
	Type           ActorType `json:"type"`
	ID             *string   `json:"id,omitempty"`
	OnBehalfOfUser *string   `json:"on_behalf_of_user_id,omitempty"`
}

// AuditTarget is what an audited action was done to.
type AuditTarget struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

// AuditEventRecord is one action on the account, such as an API key created
// or a member removed.
type AuditEventRecord struct {
	EventID    string        `json:"event_id"`
	Category   AuditCategory `json:"category"`
	Outcome    AuditOutcome  `json:"outcome"`
	OccurredAt time.Time     `json:"occurred_at"`
	// RequestID is the API request that caused this event, if any.
	RequestID *string     `json:"request_id,omitempty"`
	Actor     AuditActor  `json:"actor"`
	Channel   Channel     `json:"channel"`
	Action    string      `json:"action"`
	Target    AuditTarget `json:"target"`
	// Before and After are the values before and after the change, as raw
	// JSON objects.
	Before        map[string]any `json:"before,omitempty"`
	After         map[string]any `json:"after,omitempty"`
	Reason        *string        `json:"reason,omitempty"`
	UndoOfEventID *string        `json:"undo_of_event_id,omitempty"`
}

// ListAuditEventsParams filters the account activity. Without From and To
// the API returns the last 24 hours; one call covers at most 31 days.
type ListAuditEventsParams struct {
	ListOptions
	From, To time.Time
	// Action is a full action name, or a group ending in ".*" such as
	// "api_key.*".
	Action     string
	ActorType  ActorType
	ActorID    string
	Channel    Channel
	TargetType string
	TargetID   string
}

// List returns one page of account activity, newest first.
func (s *AuditEventsService) List(ctx context.Context, params *ListAuditEventsParams, opts ...RequestOption) (*Page[AuditEventRecord], error) {
	q := query{}
	if params != nil {
		q.page(params.ListOptions)
		q.time("from", params.From)
		q.time("to", params.To)
		q.str("action", params.Action)
		q.str("actor_type", string(params.ActorType))
		q.str("actor_id", params.ActorID)
		q.str("channel", string(params.Channel))
		q.str("target_type", params.TargetType)
		q.str("target_id", params.TargetID)
	}
	var out Page[AuditEventRecord]
	if _, err := s.c.doJSON(ctx, getReq("/api/audit/events", q.values(), opts), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll walks every activity record that matches params.
func (s *AuditEventsService) ListAll(ctx context.Context, params *ListAuditEventsParams, opts ...RequestOption) *Iter[AuditEventRecord] {
	p := ListAuditEventsParams{}
	if params != nil {
		p = *params
	}
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[AuditEventRecord], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// Get returns one activity record.
func (s *AuditEventsService) Get(ctx context.Context, eventID string, opts ...RequestOption) (*AuditEventRecord, error) {
	if eventID == "" {
		return nil, errors.New("checkslip: event ID is required")
	}
	var out AuditEventRecord
	if _, err := s.c.doJSON(ctx, getReq("/api/audit/events/"+pathEscape(eventID), nil, opts), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRequestsParams filters the request records. Without From and To the
// API returns the last 24 hours; one call covers at most 31 days.
type ListRequestsParams struct {
	ListOptions
	From, To time.Time
	// HTTPStatus, OutcomeCode, Route and Channel each accept one or more
	// values, and a record matches when it matches any one of them. The API
	// allows at most 20 statuses, codes or routes, and at most 5 channels.
	HTTPStatus  []int
	OutcomeCode []string
	Route       []string
	Channel     []Channel
	APIKeyID    string
	// TransRef or QRSHA256 find whether a slip was sent before.
	TransRef string
	QRSHA256 string
}

// List returns one page of the requests this account sent, newest
// first.
func (s *AuditRequestsService) List(ctx context.Context, params *ListRequestsParams, opts ...RequestOption) (*Page[APIRequestRecord], error) {
	q := query{}
	if params != nil {
		q.page(params.ListOptions)
		q.time("from", params.From)
		q.time("to", params.To)
		multiInt(q, "http_status", params.HTTPStatus)
		multi(q, "outcome_code", params.OutcomeCode)
		multi(q, "route", params.Route)
		multi(q, "channel", params.Channel)
		q.str("api_key_id", params.APIKeyID)
		q.str("trans_ref", params.TransRef)
		q.str("qr_sha256", params.QRSHA256)
	}
	var out Page[APIRequestRecord]
	if _, err := s.c.doJSON(ctx, getReq("/api/audit/requests", q.values(), opts), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll walks every request record that matches params.
func (s *AuditRequestsService) ListAll(ctx context.Context, params *ListRequestsParams, opts ...RequestOption) *Iter[APIRequestRecord] {
	p := ListRequestsParams{}
	if params != nil {
		p = *params
	}
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[APIRequestRecord], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// Get returns one request record.
func (s *AuditRequestsService) Get(ctx context.Context, requestID string, opts ...RequestOption) (*APIRequestRecord, error) {
	if requestID == "" {
		return nil, errors.New("checkslip: request ID is required")
	}
	var out APIRequestRecord
	if _, err := s.c.doJSON(ctx, getReq("/api/audit/requests/"+pathEscape(requestID), nil, opts), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateEvidenceExportParams is the input of AuditService.CreateExport.
type CreateEvidenceExportParams struct {
	// FromDay is the first UTC day of the range, included. It must be a
	// closed day.
	FromDay Date `json:"from_day"`
	// ToDay is the last UTC day of the range, included. It must be a closed
	// day and not before FromDay. A range is at most 31 days, counting both
	// FromDay and ToDay; for a longer period, request several files.
	ToDay Date `json:"to_day"`
	// Streams is what the file holds. Today the only choice is the account
	// activity (AUDIT_EVENTS); you may leave it out.
	Streams []Stream `json:"streams,omitempty"`
	// StepUpProof is sent only when the request comes through the Checkslip
	// assistant: the proof you get after confirming your password (action
	// AUDIT_EXPORT). Other requests do not need it, and it is ignored there.
	//
	// A proof works once and only for AUDIT_EXPORT: sending the same proof
	// again, or a proof made for another action, answers 403
	// STEP_UP_REQUIRED, and you confirm your password again.
	StepUpProof *string `json:"step_up_proof,omitempty"`
}

// ExportCreator is who asked for an evidence file.
type ExportCreator struct {
	Type ActorType `json:"type"`
	// ID is who asked, as an opaque string: compare it as text, never parse
	// it. For ActorUser it is the user id. For ActorAPIKey it is the API key
	// id as the web app shows it. For other types it is nil or an opaque id.
	ID *string `json:"id,omitempty"`
}

// ExportManifest describes a READY evidence file.
type ExportManifest struct {
	// Format is the version of the file layout. A new value means the lines
	// of the file changed shape.
	Format string `json:"format"`
	// RecordCount is the number of records in the file: the lines before the
	// manifest line.
	RecordCount int64 `json:"record_count"`
	// SHA256 is the SHA-256 of every file byte before the manifest line, to
	// check that a download is whole and unchanged. The same value comes in
	// the Repr-Digest header of the download.
	SHA256 string `json:"sha256"`
	// SizeBytes is the size in bytes of the file before the manifest line
	// (the same bytes the SHA256 covers).
	SizeBytes int64 `json:"size_bytes"`
}

// EvidenceExport is an evidence file of the account.
type EvidenceExport struct {
	ExportID string `json:"export_id"`
	// State is how far the file has got:
	//
	//   - QUEUED = waiting its turn.
	//   - RUNNING = being built.
	//   - READY = ready to download.
	//   - FAILED = could not be built; request a new file with a new
	//     Idempotency-Key.
	//   - EXPIRED = the file was deleted after ExpiresAt; the manifest still
	//     shows, the file can no longer be downloaded.
	State ExportState `json:"status"`
	// FromDay is the first UTC day of the requested range, included.
	FromDay Date `json:"from_day"`
	// ToDay is the last UTC day of the requested range, included.
	ToDay Date `json:"to_day"`
	// Streams is what the file holds. Today the only choice is the account
	// activity (AUDIT_EVENTS).
	Streams []Stream `json:"streams"`
	// CreatedAt is when the file was requested.
	CreatedAt time.Time      `json:"created_at"`
	CreatedBy *ExportCreator `json:"created_by,omitempty"`
	// ReadyAt is when the file was finished. It is nil until the file is
	// READY, and stays nil for a FAILED file.
	ReadyAt *time.Time `json:"ready_at,omitempty"`
	// ExpiresAt: the file is deleted after this time, while the manifest
	// stays; download it before then. It is nil until the file is READY, and
	// stays nil for a FAILED file.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// Manifest is a summary of the file (record count, sha256 and size) to
	// check that a download is whole. It is nil until the file is READY, and
	// stays nil for a FAILED file.
	Manifest *ExportManifest `json:"manifest,omitempty"`
}

// Create starts building an evidence file. It returns at once with
// State QUEUED; poll GetExport until it is READY or FAILED. The call always
// carries an Idempotency-Key, so a retry returns the same file.
//
// Only closed days can be exported: not today, and yesterday only from 10
// minutes after midnight UTC, so schedule a nightly job after 00:10 UTC.
func (s *AuditExportsService) Create(ctx context.Context, params *CreateEvidenceExportParams, opts ...RequestOption) (*EvidenceExport, error) {
	if params == nil || params.FromDay.IsZero() || params.ToDay.IsZero() {
		return nil, errors.New("checkslip: CreateEvidenceExportParams.FromDay and ToDay are required")
	}
	body, err := jsonBody(params)
	if err != nil {
		return nil, err
	}
	var out EvidenceExport
	if _, err := s.c.doJSON(ctx, &request{
		method: http.MethodPost, path: "/api/audit/exports",
		body: body, ctype: "application/json", keyMode: keyAuto, opts: opts,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns one page of evidence files, newest first.
func (s *AuditExportsService) List(ctx context.Context, params *ListOptions, opts ...RequestOption) (*Page[EvidenceExport], error) {
	q := query{}
	if params != nil {
		q.page(*params)
	}
	var out Page[EvidenceExport]
	if _, err := s.c.doJSON(ctx, getReq("/api/audit/exports", q.values(), opts), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListAll walks every evidence file.
func (s *AuditExportsService) ListAll(ctx context.Context, params *ListOptions, opts ...RequestOption) *Iter[EvidenceExport] {
	p := ListOptions{}
	if params != nil {
		p = *params
	}
	return newIter(ctx, p.Cursor, func(ctx context.Context, cursor string) (*Page[EvidenceExport], error) {
		p.Cursor = cursor
		return s.List(ctx, &p, opts...)
	})
}

// Get returns the state of one evidence file.
func (s *AuditExportsService) Get(ctx context.Context, exportID string, opts ...RequestOption) (*EvidenceExport, error) {
	if exportID == "" {
		return nil, errors.New("checkslip: export ID is required")
	}
	var out EvidenceExport
	if _, err := s.c.doJSON(ctx, getReq("/api/audit/exports/"+pathEscape(exportID), nil, opts), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EvidenceFile is a downloaded evidence file. Read it as NDJSON, one record
// per line; the last line is the manifest. Close it when done.
type EvidenceFile struct {
	io.ReadCloser
	// ReprDigest is the Repr-Digest header, the file's SHA-256.
	ReprDigest string
	// Size is the Content-Length, or -1 when unknown.
	Size int64
}

// Download downloads a READY evidence file. Before it is READY the API
// answers 409; after ExpiresAt it answers 410. Every download is written to
// the account activity.
func (s *AuditExportsService) Download(ctx context.Context, exportID string, opts ...RequestOption) (*EvidenceFile, error) {
	if exportID == "" {
		return nil, errors.New("checkslip: export ID is required")
	}
	resp, _, err := s.c.do(ctx, &request{ //nolint:bodyclose // the caller closes the EvidenceFile
		method: http.MethodGet, path: "/api/audit/exports/" + pathEscape(exportID) + "/file",
		accept: "application/x-ndjson", idempotent: true, stream: true, opts: opts,
	})
	if err != nil {
		return nil, err
	}
	size := int64(-1)
	if n, perr := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64); perr == nil {
		size = n
	}
	return &EvidenceFile{ReadCloser: resp.Body, ReprDigest: resp.Header.Get("Repr-Digest"), Size: size}, nil
}
