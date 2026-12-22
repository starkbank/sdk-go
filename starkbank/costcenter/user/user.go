package user

// CostCenter.User struct
//
// The CostCenter.User struct grants a member, project or other entity access to a CostCenter.
//
// Parameters (required):
// - Id [string]: unique id of the entity receiving access. ex: "5656565656565656"
// - Type [string]: entity type. Options: "member", "project", "organization", "box" or "system"
// - Permissions [slice of strings]: permissions granted to the entity. Options: "view" (see the cost center and its requests), "request" (create payment requests) and "schedule" (schedule approved requests in the Web Banking). ex: []string{"view", "request"}
//
// Attributes (return-only):
// - Name [string]: entity name. ex: "Tony Stark"
// - Email [string]: entity email. ex: "tony@starkbank.com"
// - PictureUrl [string]: entity profile picture URL
// - Status [string]: entity status. ex: "active"
type User struct {
	Id          string   `json:",omitempty"`
	Type        string   `json:",omitempty"`
	Permissions []string `json:",omitempty"`
	Name        string   `json:",omitempty"`
	Email       string   `json:",omitempty"`
	PictureUrl  string   `json:",omitempty"`
	Status      string   `json:",omitempty"`
}
