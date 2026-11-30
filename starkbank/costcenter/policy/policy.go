package policy

// CostCenter.Policy struct
//
// The CostCenter.Policy struct restricts the payments that can be requested in a CostCenter.
// An empty or missing slice means no restriction on that dimension.
// AllowedTaxIds, AllowedPixKeys and AllowedAccounts are evaluated together: a payment passes if it matches
// at least one of the restrictions it can be compared to. A payment that carries none of the restricted data,
// such as a utility payment, is not blocked by them, so use PaymentTypes to block those.
// The policy is checked when the request is created and again right before the payment is sent.
//
// Parameters (optional):
// - PaymentTypes [slice of strings, default nil]: allowed payment types. Options: "transfer", "boleto-payment", "utility-payment", "tax-payment", "darf-payment", "brcode-payment", "starkcode-payment", "transaction", "str-bacen-payment", "str-internal-request", "str-external-request", "str-institution-request" or "str-institution-reversal". ex: []string{"transfer", "brcode-payment"}
// - AllowedTaxIds [slice of strings, default nil]: up to 100 receiver CPFs or CNPJs, with or without punctuation. ex: []string{"20.018.183/0001-80"}
// - AllowedPixKeys [slice of strings, default nil]: up to 100 receiver Pix keys. ex: []string{"tony@starkbank.com"}
// - AllowedAccounts [slice of maps, default nil]: up to 100 receiver accounts, each with "bankCode", "branchCode", "accountNumber" and "taxId", all mandatory. ex: []map[string]interface{}{{"bankCode": "20018183", "branchCode": "0001", "accountNumber": "6341320293413440", "taxId": "20.018.183/0001-80"}}
type Policy struct {
	PaymentTypes    []string                 `json:",omitempty"`
	AllowedTaxIds   []string                 `json:",omitempty"`
	AllowedPixKeys  []string                 `json:",omitempty"`
	AllowedAccounts []map[string]interface{} `json:",omitempty"`
}
