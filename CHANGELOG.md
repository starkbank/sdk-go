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
- CostCenter resource with Create, Get, Query, Page, Update and Delete functions, and CostCenter.User, CostCenter.Rule, CostCenter.Eligible and CostCenter.Policy structs
- FixedInvestment resource with create, get, query, page, patch and position functions, FixedInvestment Log sub-resource and Position


## [1.9.0] - 2026-12-18
### Changed
- starkcore to v1.5.0, which uses starkbank-ecdsa v3.0.0 (P-256 and P-384 support, hedged RFC 6979 nonces and low-S signatures)

## [1.8.0] - 2026-12-15
### Breakchange
- Invoice.Amount and DynamicBrcode.Amount changed from `int` to `*int`, so an amount of 0 (any value accepted) reaches the API instead of being dropped by omitempty. Code that assigns an int literal or compares/calculates with the field stops compiling; code that formats it with `%d` or compares it with assert.Equal still compiles but now sees the pointer instead of the value
  - Before: `Invoice.Invoice{Amount: 100}` and `invoice.Amount + 1`
  - After: `amount := 100`, `Invoice.Invoice{Amount: &amount}` and `*invoice.Amount + 1` (check for nil before dereferencing)
- PaymentRequest with type darf-payment now parses Payment as a DarfPayment struct instead of map[string]interface{}, as it already does for the other payment types; date-only strings in competence, due and scheduled are accepted. Code that type-asserts the map for darf-payment stops working
  - Before: `request.Payment.(map[string]interface{})["description"]`
  - After: `request.Payment.(DarfPayment.DarfPayment).Description`
### Added
- BoletoCustomer resource
- BoletoLink resource
### Fixed
- VerifiedTransfer.AccountType is now documented as return-only: the API rejects it as input (invalidJson) and only returns it in the response
- PaymentRequest.Query no longer emits an item after reporting its parse error
- field bleed between items in Split, SplitReceiver and SplitProfile Query, where the unmarshal target was reused across the loop
- SplitProfile.Delay is now a pointer, so delay 0 reaches the API instead of being dropped by omitempty
- Split.Amount and InvoicePullSubscription.PullRetryLimit are now pointers, so a value of 0 reaches the API instead of being dropped by omitempty
- field bleed between items in every other resource's Query(), where the unmarshal target was declared once and reused across the loop instead of per iteration
### Added
- VerifiedAccount resource, with its Log sub-resource
- VerifiedTransfer resource
- SplitReceiver and SplitProfile resources, each with their Log sub-resource
- Split resource, with its Log sub-resource
- Pdf method to DepositLog resource
- PublicKey resource with Query and Page functions
### Changed
- starkcore to v1.4.0, which verifies signatures against every Stark public key the API lists (up to 10), not only the newest
- MerchantCard.Log, MerchantInstallment.Log and MerchantPurchase.Log doc comments now describe Errors as the API sends it (a slice of {code, message} dictionaries); Split.Log, SplitReceiver.Log and SplitProfile.Log doc comments now note the API does not currently return errors for those events
- docstrings across Invoice, InvoicePullSubscription, Transfer, Boleto, BoletoPayment, BoletoHolmes, MerchantPurchase, MerchantCard, MerchantInstallment, MerchantSession, BrcodePayment, DynamicBrcode, Webhook, Event, Workspace, DictKey, DarfPayment, PaymentRequest, TaxPayment and UtilityPayment resources to carry the business rules the API reference states

## [1.7.0] - 2026-10-13
### Deprecated
- MerchantSession.PostPurchase function, since card data must be sent directly from the front-end to the Stark Bank API

## [1.6.0] - 2026-03-24
### Added
- HolderId and SoftDescriptor attributes to MerchantSession and MerchantPurchase

## [1.5.0] - 2026-01-13
### Added
- parse to Transfer Rule
- parse to Invoice Rule
### Fixed
- empty due string on invoice-pull-subscription resource

## [1.4.0] - 2025-11-24
### Added
- update method to deposit resource

## [1.3.0] - 2025-11-06
### Added
- merchantPurchase, merchantSession, merchantCard and merchantInstallment resources

## [1.2.0] - 2025-10-20
### Changed
- The create method from the Transaction resource is now deprecated

## [1.1.0] - 2025-10-16
### Added
- InvoicePullSubscription and InvoicePullRequest resources

## [1.0.0] - 2025-10-02
### Changed
- query methods to return an error channel
### Removed
- panics from code

## [0.6.0] - 2025-03-17
### Added
- Rules parameter on DynamicBrcode resource
- DisplayDescription parameter on DynamicBrcode resource

## [0.5.0] - 2024-07-16
### Changed
- core version
### Added
- request methods

## [0.4.4] - 2024-05-29
### Added
- displayDescription parameter to transfer, invoice and deposit resources

## [0.4.3] - 2024-05-27
### Changed
- core version

## [0.4.2] - 2023-12-15
### Changed
- Global objects variables

## [0.4.1] - 2023-09-18
### Removed 
- AccountCreated, Created and Owned attributes to DictKey resource
- AccountNumber and BranchCode attributes to PaymentPreview resource
### Changed
- AccountNumber and BranchCode docstring attributes to DictKey resource
### Fixed
- AccountType docstring attribute to DictKey resource

## [0.3.1] - 2023-09-14
### Changed
- core version

## [0.3.0] - 2023-05-31
### Added
- CorporateBalance resource
- CorporateCard resource
- CorporateHolder resource
- CorporateInvoice resource
- CorporatePurchase resource
- CorporateRule resource
- CorporateTransaction resource
- CorporateWithdrawal resource
- CardMethod sub-resource
- MerchantCategory sub-resource
- MerchantCountry sub-resource
- rules attribute to Invoice resource
- Invoice.Rule sub-resource

## [0.2.0] - 2023-03-22
### Changed
- metadata Transfer attribute from struct to map

## [0.1.0] - 2023-03-17
### Added
- metadata attribute to Transfer resource

## [0.0.1] - 2023-01-26
### Added
- Full Stark Bank API v2 compatibility
