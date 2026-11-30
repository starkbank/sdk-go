package rule

import "github.com/starkbank/sdk-go/starkbank/costcenter/eligible"

// CostCenter.Rule struct
//
// The CostCenter.Rule struct defines the approvals a payment request needs before it is paid.
// A rule is activated when the request amount is greater than or equal to its AmountTrigger, and every
// activated rule must collect ApprovalsRequired approvals from its eligibles.
// At least one rule of the CostCenter must have AmountTrigger=1, two rules cannot have the same set of
// eligibles, and ApprovalsRequired cannot be greater than the number of eligibles.
//
// Parameters (required):
// - Name [string]: rule name. ex: "Default"
// - AmountTrigger [int]: minimum request amount, in cents, that activates the rule. Must be at least 1. ex: 1 (= R$ 0.01)
// - ApprovalsRequired [int]: number of approvals the request needs from the eligibles. ex: 1
// - Eligibles [slice of CostCenter.Eligible structs]: entities allowed to approve. ex: []eligible.Eligible{{Id: "5656565656565656", Type: "member"}}
type Rule struct {
	Name              string              `json:",omitempty"`
	AmountTrigger     int                 `json:",omitempty"`
	ApprovalsRequired int                 `json:",omitempty"`
	Eligibles         []eligible.Eligible `json:",omitempty"`
}
