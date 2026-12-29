# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)
and this project adheres to the following versioning pattern:

Given a version number MAJOR.MINOR.PATCH, increment:

- MAJOR version when the **API** version is incremented. This may include backwards incompatible changes;
- MINOR version when **breaking changes** are introduced OR **new functionalities** are added in a backwards compatible manner;
- PATCH version when backwards compatible bug **fixes** are implemented.


## [Unreleased]
### Added
- StrTedRequest and StrTedReversal resources, with their Log sub-resources
- StrInternalRequest, StrExternalRequest, StrInstitutionRequest, StrInstitutionReversal and StrJudicialRequest resources, with their Log sub-resources
- StrBacenPayment and StrBacenPaymentRequest resources, with their Log sub-resources
- StrBalance and StrNotification resources
- StrStatement resource, with the Csv and Chunk downloads
- StrInternalRequestScheduler and BacenUserPermissionHolmes resources, with their Log sub-resources
- StrInstitution resource
- STR subscriptions in Event.ParseLog(), which resolve the Log of the 17 STR subscriptions into the Log struct of their resource
### Changed
- Event.ParseLog() now returns the Log struct, instead of the raw map, for the STR subscriptions; Event.Page, which parses every event, now types them too and, when an STR log does not decode, returns an error with no events and no cursor, as it already does for the other typed subscriptions; Event.Query and Event.Get keep every log raw

## [1.6.0] - 2026-12-18
### Changed
- starkcore to v1.5.0, which uses github.com/starkbank/ecdsa-go/v3 v3.0.0 (P-256 and P-384 support, hedged RFC 6979 nonces and low-S signatures; secp256k1 keys keep working as before)
- GetPrivateKey in user.User now returns *privatekey.PrivateKey from github.com/starkbank/ecdsa-go/v3; code that handles it with ecdsa-go/v2 types must import /v3

## [1.5.0] - 2026-12-15
### Added
- PublicKey resource with Query and Page functions
### Changed
- starkcore to v1.4.0, which verifies signatures against every Stark public key the API lists (up to 10), not only the newest

## [1.4.0] - 2026-12-01
### Added
- TemplateReplacements parameter to CreditNote, as a creditnote.TemplateReplacements type
- IssuingCard.UpdateMulti function, to update several cards in one request (PATCH /v2/issuing-card)
- holderName, holderTaxId and holderExternalId to the IssuingCard.Update patch data, to assign a holder to a pending card
### Changed
- HolderName, HolderTaxId and HolderExternalId are documented as optional in IssuingCard, so a physical card can be created without a holder

## [1.3.0] - 2026-11-12
### Added
- DisputeId attribute to PixRequest resource
- PixSubscriptionBacenId utility to generate Pix subscription bacenIds
- PixKeyHolmes.Log sub-resource
- PixKeyHolmes Get function
- PixPullSubscription.parse method
- CreditSigner.resendToken method
- Pdf and Payment methods to CreditNote resource
- Update method to IssuingPurchase resource
- BusinessAccountRequest resource
- IndividualAccountRequest resource
- IndividualAccountRequestLog resource
- IndividualAccountAttachment resource
- IndividualAccountAttachmentLog resource
- IssuingTokenActivation resource
- Due attribute to BrcodePreview resource
- Description attribute to BrcodePreview resource
- Expiration and NominalInterest attributes to CreditNote resource
- WalletAccountScore and WalletDeviceScore attributes to IssuingToken resource
- BacenId attribute to PixChargeback resource
- BacenId attribute to PixClaim resource
- BacenId attribute to PixInfraction resource
- Description attribute to PixReversal resource
### Changed
- Expiration, Fine and Interest types in CreditNote.Invoice resource, from int and float64 to *int and *float64: an explicit 0 was dropped before reaching the API, which applied its non-zero default instead
- PullRetryLimit type in PixPullSubscription resource, from int to *int: an explicit 0 was dropped before reaching the API, which requires the field
- MerchantCategoryNumber type in IssuingPurchase resource, from int to string: the API returns a string
- NominalAmount and Amount parameters to conditionally required to CreditNotePreview sub-resource
### Fixed
- PixPullSubscription log parsing when the subscription carries an empty date
- PullRetryLimit type in PixPullSubscription resource, an explicit 0 was dropped before reaching the API, which requires the field
- PullRetryLimit documentation in PixPullSubscription resource, which now lists the accepted values 0 and 3
- Errors documentation for PixPullSubscription.Log and PixPullRequest.Log, the API returns a slice of {code, message} maps, not strings
- Query() channels reusing one struct instance across items, so a field absent from one item kept the previous item's value, across every resource with a Query() method
- IssuingCard and Webhook Get/Query/Page/Update/Delete sharing one package-level struct instance instead of one scoped to each call
- Event.ParseLog leaving Log as a raw map for credit-holmes, issuing-holder and pix-internal-transaction-report events, instead of the CreditHolmes, IssuingHolder and PixInternalTransactionReport Log structs
- Webhook documentation, which now lists the issuing-token and business-identity subscriptions
- BacenId, EndToEndId and ReturnId datetime generated in UTC instead of the machine timezone
### Removed
- IndividualDocument resource and its Log: no API route serves them

## [1.2.0] - 2026-07-03
### Fixed
- BacenId method
### Added
- reason attribute to PixRequest resource
- IssuingBillingInvoice resource
- IssuingBillingTransaction resource
- IssuingTokenDesign resource
- IssuingTokenRequest sub-resource
- IssuingToken resource
- IssuingToken Log sub-resource
- New attributes to issiuing resources
- Ledger resource
- LedgerTransaction resource
- New attributes to payments resources
- rules and debtorWorkspaceId parameters to CreditNote resource
- PixFraudLog resource
- PixKeyHolmes resource
- PixInternalTransactionReport resource
- PixDispute resource
- new attributes to PixChargeback resource
- Amount and DisputeId attributes to PixInfraction resource
- IssuingStockRule resource
- BusinessIdentity and BusinessAttachment resources
### Changed
- PixUser.Statistics attribute from list of strings to list of PixUser.Statistics sub-resources
- PixBalance.Get to accept a params map, enabling the before filter
- OperatorEmail and OperatorPhone to required parameters of PixInfraction resource

## [1.1.0] - 2026-05-18
### Added
- PixPullSubscription and PixPullRequest resources
- Subscription attribute to BrcodePreview
- Deprecated create pix infraction

## [1.0.0] - 2025-11-25
### Changed
- Query methods to return an error channel
- Parse methods to return an error
### Removed
- panics from the code

## [0.4.0] - 2025-09-23
### Added
- Priority parameter to PixRequest resource
- InstallmentCount to IssuingPurchase resource
- Installment to IssuingPurchase.Log resource

## [0.3.0] - 2025-03-20
### Added
- operatorEmail and operatorPhone parameters to PixInfraction resource

## [0.2.0] - 2024-07-16
### Changed
- core version
### Added
- request methods

## [0.1.3] - 2023-12-20
### Added
- PixUser resource
- PixFraud resource
- method, fraudType and fraudId parameters to PixInfraction resource
### Changed
- global objects variables
- type parameter to PixInfraction resource
- senderTaxId and receiverTaxId parameters to DynamicBrcode resource

## [0.1.2] - 2023-09-14
### Changed
- core version

## [0.1.1] - 2023-06-26
### Changed
- bacen_id, end_to_end_id and return_id methods to utils package

## [0.1.0] - 2023-06-13
### Added
- IssuingEmbossingKit resource
- payerId and endToEndId parameter to BrcodePreview resource
- cashierBankCode and description parameter to StaticBrcode resource
### Changed
- nominalAmount and amount parameter to conditionally required to CreditNote resource
### Removed
- cardDesignId and envelopeDesignId attributes to IssuingEmbossingRequest resource

## [0.0.1] - 2023-03-27
### Added
- Full Stark Infra API v2 compatibility
