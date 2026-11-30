package eligible

// CostCenter.Eligible struct
//
// The CostCenter.Eligible struct identifies an entity allowed to approve the payment requests that activate a CostCenter.Rule.
//
// Parameters (required):
// - Id [string]: unique id of the entity allowed to approve. ex: "5656565656565656"
// - Type [string]: entity type. Options: "member", "project", "organization", "box" or "system"
//
// Attributes (return-only):
// - Name [string]: entity name. ex: "Tony Stark"
// - Email [string]: entity email. ex: "tony@starkbank.com"
// - PictureUrl [string]: entity profile picture URL
// - Status [string]: entity status. ex: "active"
type Eligible struct {
	Id         string `json:",omitempty"`
	Type       string `json:",omitempty"`
	Name       string `json:",omitempty"`
	Email      string `json:",omitempty"`
	PictureUrl string `json:",omitempty"`
	Status     string `json:",omitempty"`
}
