package checkslip

// The API may add enum values over time. Every enum here is a string type, so
// an unknown value still decodes. Treat one as the safe side of whatever the
// enum decides, not as a value you recognise: "handle it like a default case"
// is what this said before, and a default case that falls through to the
// success path is how an unknown outcome gets taken for a payment.

// Outcome is the result of one slip lookup.
//
// The set is open: the API can add a value here later. Treat a value your code
// does not know as not FOUND; it does not say the transfer happened. Test for
// OutcomeFound, because a test written against OutcomeNotFound lets a new
// value count as a payment.
//
//	if check.Outcome == checkslip.OutcomeFound {
//		// the source showed the transfer
//	}
type Outcome string

// Outcomes. Lookup returns FOUND, NOT_FOUND or DUPLICATE; the other
// values appear in the lookup history and in webhooks for lookups the API
// answered with an error.
const (
	// OutcomeFound means the transfer was found at the source. This is
	// the only outcome that uses a credit.
	OutcomeFound Outcome = "FOUND"
	// OutcomeNotFound means no transfer matching this slip at the time of the lookup.
	// Whether to accept the payment is your decision.
	OutcomeNotFound Outcome = "NOT_FOUND"
	// OutcomeDuplicate means this account already looked this transfer up
	// and found it; DuplicateOf points at the check that first found it.
	OutcomeDuplicate Outcome = "DUPLICATE"
	// OutcomePending is not in use yet. A lookup is answered in one call, so
	// when the source does not show the transfer, or does not give a usable
	// answer, the API answers with a 503 UNAVAILABLE error and does not look
	// again.
	//
	// The value stays in the type, so existing code still compiles.
	OutcomePending Outcome = "PENDING"
	// OutcomeUnavailable means there is no definite answer from the source
	// right now. No credit is used.
	OutcomeUnavailable Outcome = "UNAVAILABLE"
	// OutcomeInvalidQR means the QR text could not be read as a slip QR.
	OutcomeInvalidQR Outcome = "INVALID_QR"
	// OutcomeInvalidFile means the image could not be read.
	OutcomeInvalidFile Outcome = "INVALID_FILE"
	// OutcomeQRTampered means the QR text failed its integrity check.
	OutcomeQRTampered Outcome = "QR_TAMPERED"
	// OutcomeTooOld means the transfer is older than the bank lets us look
	// back (see SupportedBank.LookbackDays).
	OutcomeTooOld Outcome = "TOO_OLD"
)

// FreeReason says why a lookup used no credit.
//
// A customer receives NOT_FOUND, DUPLICATE, UNAVAILABLE, INVALID_QR,
// INVALID_FILE, QR_TAMPERED, TOO_OLD, SYSTEM_ERROR or OTHER. Any other value
// of this type is never sent to you, so an exhaustive match needs a
// catch-all.
type FreeReason string

// Free reasons.
const (
	FreeReasonNotFound  FreeReason = "NOT_FOUND"
	FreeReasonDuplicate FreeReason = "DUPLICATE"
	// FreeReasonPending is never sent: a lookup is answered in one call, so
	// no lookup is PENDING.
	FreeReasonPending     FreeReason = "PENDING"
	FreeReasonUnavailable FreeReason = "UNAVAILABLE"
	FreeReasonInvalidQR   FreeReason = "INVALID_QR"
	FreeReasonInvalidFile FreeReason = "INVALID_FILE"
	FreeReasonQRTampered  FreeReason = "QR_TAMPERED"
	FreeReasonTooOld      FreeReason = "TOO_OLD"
	// FreeReasonNoCredit and FreeReasonHoldExpired are no longer sent. The
	// API sends FreeReasonOther in their place.
	FreeReasonNoCredit    FreeReason = "NO_CREDIT"
	FreeReasonHoldExpired FreeReason = "HOLD_EXPIRED"
	FreeReasonSystemError FreeReason = "SYSTEM_ERROR"
	// FreeReasonOther means the lookup was not charged and no reason was
	// given.
	FreeReasonOther FreeReason = "OTHER"
)

// CustomerFreeReason is a reason a customer can filter by.
//
// These are the nine reasons the API accepts in a free_reason filter, which
// are the ones a customer can receive. FreeReason, the type the API sends
// back, stays wider: it has to carry a value this version does not know.
//
// The filter on SlipsService.Counts is not this type and is not narrowed,
// because counts ignore it: the API answers which filters it applied in
// SlipCounts.FiltersApplied and lists the rest in FiltersIgnored, where
// free_reason appears. Leave it alone rather than making the two look alike.
type CustomerFreeReason string

// Reasons a customer can filter by.
const (
	CustomerFreeReasonNotFound    CustomerFreeReason = "NOT_FOUND"
	CustomerFreeReasonDuplicate   CustomerFreeReason = "DUPLICATE"
	CustomerFreeReasonUnavailable CustomerFreeReason = "UNAVAILABLE"
	CustomerFreeReasonInvalidQR   CustomerFreeReason = "INVALID_QR"
	CustomerFreeReasonInvalidFile CustomerFreeReason = "INVALID_FILE"
	CustomerFreeReasonQRTampered  CustomerFreeReason = "QR_TAMPERED"
	CustomerFreeReasonTooOld      CustomerFreeReason = "TOO_OLD"
	CustomerFreeReasonSystemError CustomerFreeReason = "SYSTEM_ERROR"
	CustomerFreeReasonOther       CustomerFreeReason = "OTHER"
)

// ChargedFilter selects lookups by whether they used a credit.
type ChargedFilter string

// Charged filters for ListSlipsParams.Charged.
const (
	ChargedYes       ChargedFilter = "true"
	ChargedNo        ChargedFilter = "false"
	ChargedUnsettled ChargedFilter = "unsettled"
)

// ReceiverKind says what kind of account received a transfer.
type ReceiverKind string

// Receiver kinds.
const (
	ReceiverBankAccount    ReceiverKind = "BANK_ACCOUNT"
	ReceiverBillPayment    ReceiverKind = "BILL_PAYMENT"
	ReceiverNotBankAccount ReceiverKind = "NOT_BANK_ACCOUNT"
	ReceiverWallet         ReceiverKind = "WALLET"
)

// Channel is where a request or action came from.
type Channel string

// Channels.
const (
	ChannelAPI       Channel = "API"
	ChannelDashboard Channel = "DASHBOARD"
	ChannelAssistant Channel = "ASSISTANT"
	ChannelStaff     Channel = "STAFF"
	ChannelSystem    Channel = "SYSTEM"
)

// ActorType is who performed an action in the audit log.
type ActorType string

// Actor types.
const (
	ActorUser      ActorType = "USER"
	ActorAPIKey    ActorType = "API_KEY"
	ActorAssistant ActorType = "ASSISTANT"
	ActorStaff     ActorType = "STAFF"
	ActorSystem    ActorType = "SYSTEM"
)

// EventType is the type of a webhook message.
type EventType string

// Webhook event types.
const (
	// EventSlipChecked is sent when a lookup finishes, whatever the outcome,
	// including NOT_FOUND and DUPLICATE.
	EventSlipChecked EventType = "slip.checked"
	// EventWebhookTest is sent by WebhookEndpointsService.SendTest.
	EventWebhookTest EventType = "webhook.test"
)

// DeliveryStatus is the state of one webhook delivery.
type DeliveryStatus string

// Delivery statuses.
const (
	DeliveryPending   DeliveryStatus = "PENDING"
	DeliveryRetrying  DeliveryStatus = "RETRYING"
	DeliverySucceeded DeliveryStatus = "SUCCEEDED"
	// DeliveryFailed means 8 attempts over about 27.5 hours got no 2xx, or
	// your endpoint answered 410 Gone.
	DeliveryFailed    DeliveryStatus = "FAILED"
	DeliveryCancelled DeliveryStatus = "CANCELLED"
)

// AttemptOutcome is the result of one HTTP attempt of a webhook delivery.
type AttemptOutcome string

// Attempt outcomes.
const (
	AttemptSuccess             AttemptOutcome = "SUCCESS"
	AttemptHTTPError           AttemptOutcome = "HTTP_ERROR"
	AttemptTimeout             AttemptOutcome = "TIMEOUT"
	AttemptConnectError        AttemptOutcome = "CONNECT_ERROR"
	AttemptTLSError            AttemptOutcome = "TLS_ERROR"
	AttemptRedirectNotFollowed AttemptOutcome = "REDIRECT_NOT_FOLLOWED"
	AttemptDestinationBlocked  AttemptOutcome = "DESTINATION_BLOCKED"
)

// AttemptTrigger says what started a webhook attempt.
type AttemptTrigger string

// Attempt triggers.
const (
	TriggerSchedule  AttemptTrigger = "SCHEDULE"
	TriggerRedeliver AttemptTrigger = "REDELIVER"
	TriggerRecover   AttemptTrigger = "RECOVER"
)

// DisabledReason says why a webhook endpoint is off.
//
// MANUAL means you turned it off, GONE that your system answered 410, and
// FAILING that every send failed for 5 days in a row. STAFF means the
// Checkslip team turned it off, and you cannot turn it back on yourself, so
// open a case in the web app. The API can add a reason later, and an unknown
// one reaches you as the raw string, so an exhaustive match needs a catch-all.
type DisabledReason string

// Disabled reasons.
const (
	// DisabledManual means someone set enabled to false.
	DisabledManual DisabledReason = "MANUAL"
	// DisabledGone means the endpoint answered 410 Gone.
	DisabledGone DisabledReason = "GONE"
	// DisabledFailing means every delivery failed for 5 days in a row.
	DisabledFailing DisabledReason = "FAILING"
	// DisabledStaff means the Checkslip team turned it off.
	DisabledStaff DisabledReason = "STAFF"
)

// OrderStatus is the state of a credit order.
type OrderStatus string

// Order statuses.
const (
	OrderPending   OrderStatus = "PENDING"
	OrderPaid      OrderStatus = "PAID"
	OrderCancelled OrderStatus = "CANCELLED"
	OrderFlagged   OrderStatus = "FLAGGED"
)

// PaymentMethod is how an order was paid.
type PaymentMethod string

// Payment methods.
const (
	PaymentCard      PaymentMethod = "CARD"
	PaymentPromptPay PaymentMethod = "PROMPTPAY"
)

// CreditReason says why the credit balance changed.
type CreditReason string

// Credit reasons.
const (
	CreditTesterGrant     CreditReason = "TESTER_GRANT"
	CreditPurchase        CreditReason = "PURCHASE"
	CreditSlipCharge      CreditReason = "SLIP_CHARGE"
	CreditSlipFree        CreditReason = "SLIP_FREE"
	CreditExpire          CreditReason = "EXPIRE"
	CreditStaffAdjust     CreditReason = "STAFF_ADJUST"
	CreditAccountDeleted  CreditReason = "ACCOUNT_DELETED"
	CreditAccountRestored CreditReason = "ACCOUNT_RESTORED"
	CreditDevGrant        CreditReason = "DEV_GRANT"
	CreditCampaignGrant   CreditReason = "CAMPAIGN_GRANT"
	CreditCampaignExpire  CreditReason = "CAMPAIGN_EXPIRE"
	CreditCampaignReclaim CreditReason = "CAMPAIGN_RECLAIM"
	// CreditExpiryExtended says our team moved the expiry of credits that did
	// not come from a campaign to a later date. The number of credits did not
	// change: Delta is 0. ExpiresAtAfter is the latest expiry among the
	// account's remaining credits after the change.
	CreditExpiryExtended CreditReason = "EXPIRY_EXTENDED"
)

// LotKind is the kind of a credit lot. New kinds may be added: show an
// unknown kind as credits with their expiry.
type LotKind string

// Lot kinds.
const (
	// LotKindPaid holds every credit that did not come from a campaign
	// (bought, trial, adjusted by our team) as one lot per account; a
	// purchase sets its expiry to at least one year from the payment and
	// never shortens it.
	LotKindPaid LotKind = "PAID"
	// LotKindCampaign holds credits a campaign gave, which expire on that
	// campaign's own date and are not moved by a purchase.
	LotKindCampaign LotKind = "CAMPAIGN"
)

// ThresholdBasis says how Balance.Threshold was computed.
type ThresholdBasis string

// Threshold bases.
const (
	ThresholdAvg7Days          ThresholdBasis = "AVG_7_DAYS"
	ThresholdFallback10Percent ThresholdBasis = "FALLBACK_10_PERCENT"
	ThresholdNone              ThresholdBasis = "NONE"
)

// BuyerType says whether the buyer on a receipt is a person or a company.
type BuyerType string

// Buyer types.
const (
	BuyerPerson  BuyerType = "PERSON"
	BuyerCompany BuyerType = "COMPANY"
)

// UsageInterval is the bucket size of a usage report.
type UsageInterval string

// Usage intervals.
const (
	UsageDay   UsageInterval = "DAY"
	UsageMonth UsageInterval = "MONTH"
)

// CountBucket is the bucket size of SlipsService.Counts.
type CountBucket string

// Count buckets.
const (
	BucketMinute         CountBucket = "MINUTE"
	BucketFiveMinutes    CountBucket = "FIVE_MINUTE"
	BucketFifteenMinutes CountBucket = "FIFTEEN_MINUTE"
	BucketHour           CountBucket = "HOUR"
	BucketThreeHours     CountBucket = "THREE_HOUR"
	BucketSixHours       CountBucket = "SIX_HOUR"
	BucketTwelveHours    CountBucket = "TWELVE_HOUR"
	BucketDay            CountBucket = "DAY"
)

// ExportState is the state of a lookup history export or an evidence file.
type ExportState string

// Export states.
const (
	ExportQueued  ExportState = "QUEUED"
	ExportRunning ExportState = "RUNNING"
	ExportReady   ExportState = "READY"
	ExportFailed  ExportState = "FAILED"
	ExportExpired ExportState = "EXPIRED"
)

// ExportMode says whether a lookup history export came back at once or runs
// as a background job.
type ExportMode string

// Export modes.
const (
	ExportDirect ExportMode = "DIRECT"
	ExportJob    ExportMode = "JOB"
)

// ExportColumn is one column of a lookup history CSV.
//
// latency_ms, upstream_ms and checked_elsewhere are deliberately absent:
// they left the Checkslip API, so they are not offered
// as export columns.
type ExportColumn string

// Export columns.
const (
	ColumnRequestID               ExportColumn = "request_id"
	ColumnOutcome                 ExportColumn = "outcome"
	ColumnStatus                  ExportColumn = "status"
	ColumnCheckedAt               ExportColumn = "checked_at"
	ColumnChannel                 ExportColumn = "channel"
	ColumnAPIKeyID                ExportColumn = "api_key_id"
	ColumnClientReference         ExportColumn = "client_reference"
	ColumnDuplicateOfRequestID    ExportColumn = "duplicate_of.request_id"
	ColumnChargeConfirmed         ExportColumn = "charge_confirmed"
	ColumnCharged                 ExportColumn = "charged"
	ColumnFreeReason              ExportColumn = "free_reason"
	ColumnSlipTransRef            ExportColumn = "slip.trans_ref"
	ColumnSlipTransferredAt       ExportColumn = "slip.transferred_at"
	ColumnSlipAmountSatang        ExportColumn = "slip.amount.satang"
	ColumnSlipAmountCurrency      ExportColumn = "slip.amount.currency"
	ColumnSlipSenderBankCode      ExportColumn = "slip.sender.bank.code"
	ColumnSlipSenderBankBOTCode   ExportColumn = "slip.sender.bank.bot_code"
	ColumnSlipSenderNameTH        ExportColumn = "slip.sender.name_th"
	ColumnSlipSenderNameEN        ExportColumn = "slip.sender.name_en"
	ColumnSlipSenderAccount       ExportColumn = "slip.sender.account"
	ColumnSlipReceiverBankCode    ExportColumn = "slip.receiver.bank.code"
	ColumnSlipReceiverBankBOTCode ExportColumn = "slip.receiver.bank.bot_code"
	ColumnSlipReceiverNameTH      ExportColumn = "slip.receiver.name_th"
	ColumnSlipReceiverNameEN      ExportColumn = "slip.receiver.name_en"
	ColumnSlipReceiverAccount     ExportColumn = "slip.receiver.account"
)

// Stream is a record stream of an evidence export. An export takes only
// StreamAuditEvents.
type Stream string

// Streams.
const (
	// StreamAPIRequests holds one record per API request. An evidence export
	// does not take it, and asking for it fails.
	//
	// Deprecated: the API accepts only AUDIT_EVENTS; removed in the next
	// breaking release.
	StreamAPIRequests Stream = "API_REQUESTS"
	// StreamAuditEvents holds one record per action on the account. It is the
	// only stream an evidence export takes.
	StreamAuditEvents Stream = "AUDIT_EVENTS"
)

// AuditCategory groups audit events.
type AuditCategory string

// Audit categories.
const (
	AuditMoney         AuditCategory = "MONEY"
	AuditAccess        AuditCategory = "ACCESS"
	AuditDataChange    AuditCategory = "DATA_CHANGE"
	AuditSensitiveRead AuditCategory = "SENSITIVE_READ"
	AuditSecurity      AuditCategory = "SECURITY"
)

// AuditOutcome is how an audited action ended.
type AuditOutcome string

// Audit outcomes.
const (
	AuditSuccess AuditOutcome = "SUCCESS"
	AuditFailure AuditOutcome = "FAILURE"
	AuditDenied  AuditOutcome = "DENIED"
)

// PartyKind says where one side's money is held.
//
// BANK_ACCOUNT is a bank account, WALLET a wallet. For WALLET, Bank is the
// zero value, Wallet is set, the names are nil, Account is the last 4 digits
// of the wallet's phone number, and AccountMasked is that number partly
// masked. We may add new words: when your code meets one it does not know, do
// not assume Bank or Wallet is set.
type PartyKind string

// Where one side's money is held.
const (
	// PartyKindBankAccount means a bank account, so Bank is set.
	PartyKindBankAccount PartyKind = "BANK_ACCOUNT"
	// PartyKindWallet means a wallet, so Bank is the zero value and Wallet
	// is set.
	PartyKindWallet PartyKind = "WALLET"
)

// TimePrecision says how precise Slip.TransferredAt is.
//
// SECOND is to the second, MINUTE to the minute only. For MINUTE the source
// gives no seconds, so we write :00; do not compare the seconds, compare to
// the minute. We may add new words: treat one you do not know as MINUTE.
type TimePrecision string

// How precise Slip.TransferredAt is.
const (
	// TimePrecisionSecond is to the second.
	TimePrecisionSecond TimePrecision = "SECOND"
	// TimePrecisionMinute is to the minute.
	TimePrecisionMinute TimePrecision = "MINUTE"
)
