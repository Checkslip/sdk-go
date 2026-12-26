# Changelog

All notable changes to this module are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the module uses
[semantic versioning](https://semver.org).

## [0.18.0](https://github.com/Checkslip/sdk-go/compare/v0.17.0...v0.18.0) (2026-12-26)


### Features

* a credit entry's reason can say EXPIRY_EXTENDED, when our team moves the expiry of credits to a later date ([09b940d](https://github.com/Checkslip/sdk-go/commit/09b940d75d8edf44f9bbc26fee4177b19a3d7289))

## [0.17.0](https://github.com/Checkslip/sdk-go/compare/v0.16.3...v0.17.0) (2026-12-26)


### Features

* PackageList.BuyerAddressRequired says whether individuals, not only companies, must give an address in the receipt details before a purchase ([6aebef4](https://github.com/Checkslip/sdk-go/commit/6aebef46971460a277d9d85940ad8be68ab6ce0b))


### Bug Fixes

* the quick start no longer panics when the receiver's account is nil; if you copied the old one, read AccountMasked and check it for nil ([b200c4b](https://github.com/Checkslip/sdk-go/commit/b200c4b8fdf7a6d6c2960f04b6956a7fa1af2611))

## [0.16.3](https://github.com/Checkslip/sdk-go/compare/v0.16.2...v0.16.3) (2026-12-21)


### Miscellaneous Chores

* release 0.16.3 to carry the Thai anchor line ([841a78e](https://github.com/Checkslip/sdk-go/commit/841a78ef1d96bda0d079db8ae68f475a91d71439))

## [0.16.2](https://github.com/Checkslip/sdk-go/compare/v0.16.1...v0.16.2) (2026-12-19)


### Bug Fixes

* export fields stay nil for a FAILED file ([f98a88e](https://github.com/Checkslip/sdk-go/commit/f98a88e7f4b01df90354aa2f923d9f9a6c5af788))

## [0.16.1](https://github.com/Checkslip/sdk-go/compare/v0.16.0...v0.16.1) (2026-12-19)


### Bug Fixes

* **audit:** give the export states one wording in each language ([55cd0fb](https://github.com/Checkslip/sdk-go/commit/55cd0fb95ab21a75e0731205b1c0586e7db757d4))
* **audit:** the document's words for every evidence export field ([192a9a3](https://github.com/Checkslip/sdk-go/commit/192a9a3bc574b1745644fe1bd811eb7b678f9cad))

## [0.16.0](https://github.com/Checkslip/sdk-go/compare/v0.15.0...v0.16.0) (2026-12-19)


### Features

* **audit:** send the step-up proof with an evidence export ([da47558](https://github.com/Checkslip/sdk-go/commit/da47558f76b9f2f794a2c080b30198155314e788))
* **slips:** say where a truncated export stops ([966e96c](https://github.com/Checkslip/sdk-go/commit/966e96caf38815d914da17624c51858ea1306177))


### Bug Fixes

* **audit:** an export carries one stream, not two, and the field now names the value you pass (AUDIT_EVENTS) ([7ea5f86](https://github.com/Checkslip/sdk-go/commit/7ea5f8650cf8f77fda9938e6e1504f03f705f9cf), [aae5875](https://github.com/Checkslip/sdk-go/commit/aae5875247f46f88edf4949f8ae5f79f7264747e))
* **audit:** say which thing gets confirmed ([ddf630c](https://github.com/Checkslip/sdk-go/commit/ddf630c824eadbb9d1e279878daa6f664322fe07))
* **audit:** the export range is 31 days counting both ends ([183ff00](https://github.com/Checkslip/sdk-go/commit/183ff0083bcd4682ee66ddf8a33e4866e097003c))

## [0.15.0](https://github.com/Checkslip/sdk-go/compare/v0.14.1...v0.15.0) (2026-12-19)


### ⚠ BREAKING CHANGES

* **billing:** Order.Discount.Percent is now *int, not int. Code that reads it must check for nil, which is what a fixed-amount discount code sends.

### Bug Fixes

* **billing:** a fixed-amount discount code sends no percent ([c813ed1](https://github.com/Checkslip/sdk-go/commit/c813ed153515b298371e55269341233679cb1219))

## [0.14.1](https://github.com/Checkslip/sdk-go/compare/v0.14.0...v0.14.1) (2026-12-19)


### Bug Fixes

* say that a credit refusal is not kept for the idempotency key ([d10dc4e](https://github.com/Checkslip/sdk-go/commit/d10dc4e640268a9192580f229ac6baf29e88a361))

## [0.14.0](https://github.com/Checkslip/sdk-go/compare/v0.13.0...v0.14.0) (2026-12-19)


### Features

* read recommended_code on the package list ([f9f3e70](https://github.com/Checkslip/sdk-go/commit/f9f3e7043ba3e06b04946d697b065f14a5d6e2c3))

## [0.13.0](https://github.com/Checkslip/sdk-go/compare/v0.12.0...v0.13.0) (2026-12-03)


### Features

* read the supported wallets from the banks list ([252485a](https://github.com/Checkslip/sdk-go/commit/252485a21d2f2d65f188b565434075cf7f32a7b0))


### Bug Fixes

* say the name is nil per script, not per slip ([cb75ce1](https://github.com/Checkslip/sdk-go/commit/cb75ce11f3e688867d6605e3d0e9e54b980c922e))


### Documentation

* when `Kind` is `WALLET`, `AccountMasked` is the wallet's phone number with digits hidden, for example 087-xxx-7711, not an account number, so do not label it to your users as one

## [0.12.0](https://github.com/Checkslip/sdk-go/compare/v0.11.1...v0.12.0) (2026-12-03)


### Features

* read the English description of a webhook event type ([27c09d8](https://github.com/Checkslip/sdk-go/commit/27c09d8d9e090a289bf23518a219d5c51e4d8b93))


### Bug Fixes

* say how far the names in a FOUND row go ([77c6e83](https://github.com/Checkslip/sdk-go/commit/77c6e83c31b36fe44fca5e50b693a24632fe3170))

## [0.11.1](https://github.com/Checkslip/sdk-go/compare/v0.11.0...v0.11.1) (2026-12-03)


### Bug Fixes

* do not tell a Thai reader the transfer will show up later ([66580ee](https://github.com/Checkslip/sdk-go/commit/66580ee322f3614e8b14cbc54d31459d7409ecb1))
* finish a Thai sentence that had been only half changed ([49bccdb](https://github.com/Checkslip/sdk-go/commit/49bccdbad6f3797de155a90151e0a5e3b6b2631c))
* give the lookup one Thai name, and both reasons for a 503 ([ad1a8bb](https://github.com/Checkslip/sdk-go/commit/ad1a8bb5e9620c160e4328b26ef84ca4e804a7a8))
* name both reasons a lookup can answer 503 ([84329dd](https://github.com/Checkslip/sdk-go/commit/84329dd1ab72f1408cdc4957a488922da3ef70f6))
* use the API's own Thai word for a lookup in the Thai docs ([765513e](https://github.com/Checkslip/sdk-go/commit/765513e0c617c6759694788332fc3ff96763b29a))
* OutcomeUnavailable doc names the source, matching rust and php ([402c3ee](https://github.com/Checkslip/sdk-go/commit/402c3ee81bfda9dfb606bc19956ac801cf53cfbe))
* say an unknown outcome is not a payment, and name the source ([584b756](https://github.com/Checkslip/sdk-go/commit/584b756eba834fd4d08178cc8938b4f09bdcfdb8))
* say both outcome sets are open, and why one is wider ([dee7b7b](https://github.com/Checkslip/sdk-go/commit/dee7b7b57120eae72f13fa79a909c8166cbe3744))
* say that kind is always sent ([947ce91](https://github.com/Checkslip/sdk-go/commit/947ce91ad061dab4e1e9308bd3763513efd03b45))
* say the source in the docs, and finish the 503 reason list ([1474643](https://github.com/Checkslip/sdk-go/commit/1474643939557bc019eb9c5f8a80ba64af585749))
* say the source in the file an assistant answers from ([eeaf686](https://github.com/Checkslip/sdk-go/commit/eeaf68696e5d67ea82146df4b38ce2c1b1c22db9))
* say the source wherever a wallet can answer, in both languages ([e0eaa99](https://github.com/Checkslip/sdk-go/commit/e0eaa9963d37a2af317b913a3e4b9637953bc223))
* scope the NOT_SEEN wording to a bank slip ([6ef407a](https://github.com/Checkslip/sdk-go/commit/6ef407a8d96d81851fc01f9d62b6c3f2ea11ee4f))
* send each README to the docs in its own language ([1cd85f7](https://github.com/Checkslip/sdk-go/commit/1cd85f7067aa4c193a3dbd2bf35f40206e1b4603))

## [0.11.0](https://github.com/Checkslip/sdk-go/compare/v0.10.1...v0.11.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* `Party.Bank` is now a `*Bank`.

  The API sends `bank` as null when `kind` is `WALLET`. A value field turned
  that null into an empty `Bank`, which no code could tell apart from a bank
  whose code really did come back empty, so a wallet slip arrived as a bank
  with no code. `Receiver.Bank`, which describes the same thing, was already a
  pointer.

  Reading the field still compiles, because Go follows the pointer for you.
  Building a `Party` yourself, or assigning to `Bank`, does not: take the
  address, or leave the field out.

  Code that reads `Bank.Code` without checking `kind` used to get an empty
  string and now panics. Check `kind`, or check `Bank` against nil, before you
  read anything inside it, and read `Wallet` instead when `kind` is `WALLET`.

### Features

* carry every promised field, and let a null bank be nil ([1c014d9](https://github.com/Checkslip/sdk-go/commit/1c014d9a468b272bc61ae2655a2e6e7796cd5aa4))


### Bug Fixes

* put Order's comment back, and quiet the example's linter ([00dba4e](https://github.com/Checkslip/sdk-go/commit/00dba4e379fa77954eefe563bf23325137fe0d3a))
* say what account and account_masked hold on a wallet slip ([e4b0963](https://github.com/Checkslip/sdk-go/commit/e4b0963da567b2bb3fe2282c21084d7cdfaa260d))

## [0.10.1](https://github.com/Checkslip/sdk-go/compare/v0.10.0...v0.10.1) (2026-12-02)


### Bug Fixes

* say what Account holds on a wallet slip ([d956fc9](https://github.com/Checkslip/sdk-go/commit/d956fc9a3ea39c7fbf46cfe8dfe70b0d313eba2e))

## [0.10.0](https://github.com/Checkslip/sdk-go/compare/v0.9.2...v0.10.0) (2026-12-02)


### Features

* accept wallet slips ([c82fee2](https://github.com/Checkslip/sdk-go/commit/c82fee2b382cc5642aa968b06cc1cf3ddc820516))

## [0.9.2](https://github.com/Checkslip/sdk-go/compare/v0.9.1...v0.9.2) (2026-12-01)


### Miscellaneous Chores

* release 0.9.2 for the NOT_FOUND wording ([7e9426c](https://github.com/Checkslip/sdk-go/commit/7e9426c841c00a7ce0e91b721825fcb2f38374a1))

## [0.9.1](https://github.com/Checkslip/sdk-go/compare/v0.9.0...v0.9.1) (2026-11-20)


### Bug Fixes

* let a delivery's request_id be null ([6f9655d](https://github.com/Checkslip/sdk-go/commit/6f9655de13b46028028663d6d7d3710b8eaed1e9))

## [0.9.0](https://github.com/Checkslip/sdk-go/compare/v0.8.0...v0.9.0) (2026-11-20)


### Features

* carry the credit lots and the other fields the API already sends ([68702bb](https://github.com/Checkslip/sdk-go/commit/68702bb458d326730c1f02b553c43ba1d4992a24))

## [0.8.0](https://github.com/Checkslip/sdk-go/compare/v0.7.2...v0.8.0) (2026-11-20)


### Features

* read the reason a lookup has no definite answer ([836c238](https://github.com/Checkslip/sdk-go/commit/836c2382955a806e4349acd9015e1a09c7bb5deb))

## [0.7.2](https://github.com/Checkslip/sdk-go/compare/v0.7.1...v0.7.2) (2026-11-17)


### Documentation

Wording only; no code or behaviour changed in this release.

* `OutcomeFound` is documented as the transfer being found in the banking
  system, which is how a lookup is answered. This is the doc you read while
  writing a `switch` on `Outcome`, and it is what pkg.go.dev serves.
* Why it matters: a lookup is answered through the banking system's sources,
  so naming the bank that sent the money as the one acting reads as though
  Checkslip contacts that bank itself. That bank is still named where it
  belongs, as the holder of the record.

## [0.7.1](https://github.com/Checkslip/sdk-go/compare/v0.7.0...v0.7.1) (2026-11-17)


### Documentation

Wording only; no code or behaviour changed in this release.

* Every sentence that says where a lookup is answered now says "the banking
  system", because that is how a transfer is read: through the banking
  system's sources, not over a direct line to the bank that sent the money.
  That bank is still named, but only as the holder of the record. Corrected in
  README, CONTRIBUTING and the godoc on pkg.go.dev.
* The sender and receiver names and the last 4 account digits were promised
  without conditions. Those fields can be `null`, and a receiver that is not a
  bank account has no bank or account at all, so the docs now say "as far as
  the bank shows them". Code that compares a name should allow for a missing
  one.

## [0.7.0](https://github.com/Checkslip/sdk-go/compare/v0.6.1...v0.7.0) (2026-11-14)


### Features

* Order.VAT, Package.PriceTotal and the two other VAT fields ([b37b466](https://github.com/Checkslip/sdk-go/commit/b37b46678c7b41ace6919e4e221ffb7d0723534b))


### Bug Fixes

* **docs:** the webhook docs stop describing the cancelled recheck ([d52a0a5](https://github.com/Checkslip/sdk-go/commit/d52a0a566401558d56cf78f8c399287b334a101f))

## [0.6.1](https://github.com/Checkslip/sdk-go/compare/v0.6.0...v0.6.1) (2026-11-14)


### Bug Fixes

* **docs:** PENDING is not returned; you get a 503 UNAVAILABLE error ([4ad3c2b](https://github.com/Checkslip/sdk-go/commit/4ad3c2b7a3365e97527156eeac6b5fbcdb38375b))
* RetryAfter on a lookup is deprecated and always zero ([2650a8f](https://github.com/Checkslip/sdk-go/commit/2650a8f934984529d8f2d1bc292c804bf833174f))

## [0.6.0](https://github.com/Checkslip/sdk-go/compare/v0.5.0...v0.6.0) (2026-11-12)


### Features

* a credit entry's reason can say ACCOUNT_RESTORED ([b1c4b92](https://github.com/Checkslip/sdk-go/commit/b1c4b92bc74ecb5522a2937c6efbd6bde41a9b08))

## [0.5.0](https://github.com/Checkslip/sdk-go/compare/v0.4.0...v0.5.0) (2026-11-11)


### Features

* disabled_reason can say STAFF ([f4bc23a](https://github.com/Checkslip/sdk-go/commit/f4bc23a35e19aa9a1af2a37e67aa2cf0b07f7073))

## [0.4.0](https://github.com/Checkslip/sdk-go/compare/v0.3.1...v0.4.0) (2026-11-10)


### ⚠ BREAKING CHANGES

* ListSlipsParams.FreeReason and SlipExportRequest.FreeReason are []CustomerFreeReason, the nine reasons a customer can receive, instead of []FreeReason. PENDING, NO_CREDIT and HOLD_EXPIRED are not among them, so code that passes one of those constants no longer compiles. The reason a lookup reports back is unchanged: still FreeReason, including a value this version does not know. Counts still take the filter and still ignore it, so nothing changes there.
* UsageCounts no longer has FreeNoCredit or FreeHoldExpired (free_no_credit and free_hold_expired in the API response). Both had been returning 0 on every account before this release, and the API has now removed them from UsageCounts. Code that reads either one no longer compiles, so delete those reads. A lookup that was not charged, with no reason given, counts in FreeOther.

### Features

* the free_reason filter takes the reasons a customer receives ([cb690eb](https://github.com/Checkslip/sdk-go/commit/cb690ebc3ba5e7a7e967991cf6488d5f819cf458))
* UsageCounts no longer has FreeNoCredit or FreeHoldExpired ([785a18a](https://github.com/Checkslip/sdk-go/commit/785a18a5f92ffd7d3207b80af79fecb94503da2c))

## [0.3.1](https://github.com/Checkslip/sdk-go/compare/v0.3.0...v0.3.1) (2026-11-10)


### Bug Fixes

* **docs:** say what an exhaustive match really needs ([f4e120c](https://github.com/Checkslip/sdk-go/commit/f4e120ce164d62e6d50585e00db436f22bf666d7))

## [0.3.0](https://github.com/Checkslip/sdk-go/compare/v0.2.0...v0.3.0) (2026-11-09)


### ⚠ BREAKING CHANGES

* **audit:** the four request filters take a list instead of a single value. A call that passed one value now passes a list of one.

### Features

* **audit:** take several values per request filter ([14db03a](https://github.com/Checkslip/sdk-go/commit/14db03a54bd1a8ce51b3a8d9332b8429068834a9))

## [0.2.0](https://github.com/Checkslip/sdk-go/compare/v0.1.1...v0.2.0) (2026-11-09)


### ⚠ BREAKING CHANGES

* **usage:** free_no_credit and free_hold_expired are deprecated and will disappear. The API no longer counts either reason, so both are always 0 and both fields will be removed from the response. They are optional from this version, so code that reads them has to handle them being absent. The counts they used to carry are in free_other.

### Features

* **usage:** add free_other and retire two free counts ([e20f717](https://github.com/Checkslip/sdk-go/commit/e20f717b9c9c2a55de8376aff56b52d0fb1d20cb))


### Bug Fixes

* **ci:** read the version constant past its trailing comment ([eb28255](https://github.com/Checkslip/sdk-go/commit/eb28255798632d349b56aaff3bd890ec9d7de2e0))

## [0.1.1](https://github.com/Checkslip/sdk-go/compare/v0.1.0...v0.1.1) (2026-11-09)


### Bug Fixes

* **ci:** bump the version constant and stop CI cancelling itself ([2c6ab80](https://github.com/Checkslip/sdk-go/commit/2c6ab80093bc7485237fbc0f227a57df56d44825))
* **ci:** call publish from the release job ([91cab7c](https://github.com/Checkslip/sdk-go/commit/91cab7c1ef17daa9724490113a47a9c47626ecad))
* **ci:** check the release pull request before it is merged ([09968c9](https://github.com/Checkslip/sdk-go/commit/09968c9c4b30f94910c3e0b8dbce8538b94269a3))
* **ci:** give the artifact step the tag it uses ([3259247](https://github.com/Checkslip/sdk-go/commit/3259247a930446275a0e475548e4c639a099d3fe))
* **ci:** publish through the release workflow, never directly ([f075042](https://github.com/Checkslip/sdk-go/commit/f075042c54d9b119b37589a53e6b4ecb7c0abcfa))
* **ci:** stop the publish job waiting for itself ([d3c2461](https://github.com/Checkslip/sdk-go/commit/d3c2461fd881fb37e5b1436b1e62a3acc28c4b2d))

## 0.1.0 (2026-11-09)


### ⚠ BREAKING CHANGES

* **audit:** drop checkpoints, chain checks and signing keys
* **api:** nest services to match the shared surface

### Features

* add the Checkslip API client with typed models ([93b0bd6](https://github.com/Checkslip/sdk-go/commit/93b0bd645be671f8b6a83ec13e74a618e9f2f909))
* **audit:** drop checkpoints, chain checks and signing keys ([d5a77e6](https://github.com/Checkslip/sdk-go/commit/d5a77e63a6b6eb743661e0266987582dd9f03129))


### Bug Fixes

* **ci:** let release-please cut 0.1.0 as the first release ([6a5e378](https://github.com/Checkslip/sdk-go/commit/6a5e37898a976a37a32caf0cd20091830ed5d06e))
* **ci:** use the new module path when warming the proxy ([aabb842](https://github.com/Checkslip/sdk-go/commit/aabb842377040485a289d959c41dcf34f5ef21b0))
* **lint:** repair doc comments and formatting ([765ff46](https://github.com/Checkslip/sdk-go/commit/765ff46528e09637981e18898a88aad31dfc219e))
* **slips:** hide fields being withdrawn from the API ([4d930b9](https://github.com/Checkslip/sdk-go/commit/4d930b9ecf1c48bf6ce9230daf6aad4b04985bc7))


### Miscellaneous Chores

* cut the first release as 0.1.0 ([cb7347e](https://github.com/Checkslip/sdk-go/commit/cb7347eb6562109742f63d01cd04a659fd75c7c3))


### Code Refactoring

* **api:** nest services to match the shared surface ([ed592c6](https://github.com/Checkslip/sdk-go/commit/ed592c6da540ec014b4e61fa9a983c13e4b19841))

## [Unreleased]

## [0.1.0] - 2026-11-09

First release.

### Added

- `NewClient` with `WithBaseURL`, `WithHTTPClient`, `WithTimeout`, `WithMaxRetries` and `WithUserAgent`.
- Per-call options `WithIdempotencyKey` and `WithHeader`.
- Slip lookups with `Slips.Lookup`, from QR text or from an image, lookup history (`Get`, `List`, `ListAll`, `Counts`) and CSV exports under `Slips.Exports`.
- Billing (balance, billing details, ledger, orders, packages, receipts), usage, supported banks.
- Webhook endpoints and deliveries, and `WebhookVerifier` for Standard Webhooks v1 signatures, including the two-secret window after a rotation.
- Audit activity, request records and evidence files.
- `*Error` with the RFC 9457 problem fields, plus `IsRateLimited`, `IsNoCredit`, `HasCode` and other helpers.
- Retries with exponential backoff and jitter: 429 after `Retry-After`; 5xx and network failures only for idempotent requests or requests with an `Idempotency-Key`. Lookups always carry a key.
- `Iter` for walking every page, with `Iter.All` for range loops on Go 1.23 or later.

[Unreleased]: https://github.com/Checkslip/sdk-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/Checkslip/sdk-go/releases/tag/v0.1.0
