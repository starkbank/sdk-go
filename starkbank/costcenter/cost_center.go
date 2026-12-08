package costcenter

import (
	"encoding/json"
	"github.com/starkbank/sdk-go/starkbank/costcenter/policy"
	"github.com/starkbank/sdk-go/starkbank/costcenter/rule"
	CostCenterUser "github.com/starkbank/sdk-go/starkbank/costcenter/user"
	"github.com/starkbank/sdk-go/starkbank/utils"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"time"
)

// CostCenter struct
//
// CostCenters group the PaymentRequests of your Workspace. Each cost center defines who can view and create
// requests in it, the approval rules every request must satisfy before it is paid, and an optional policy
// restricting which payment types and receivers are allowed.
// Approving, denying and scheduling payment requests is done exclusively in the Web Banking, so every payment
// goes through a manual check before it is sent.
//
// Parameters (required):
// - Name [string]: cost center name, unique in the Workspace. Must start with "#" and have only lowercase letters and numbers, with words separated by "-" or "_". ex: "#marketing"
// - Users [slice of CostCenter.User structs]: entities with access to the cost center and their permissions. ex: []CostCenterUser.User{{Id: "5656565656565656", Type: "member", Permissions: []string{"view", "request"}}}
// - Rules [slice of CostCenter.Rule structs]: approval rules. At least one rule must have AmountTrigger=1. ex: []rule.Rule{{Name: "Default", AmountTrigger: 1, ApprovalsRequired: 1, Eligibles: []eligible.Eligible{{Id: "5656565656565656", Type: "member"}}}}
// - SelfApproval [*bool]: whether the entity that created a payment request can also approve it. When false, make sure each rule has enough other eligibles. ex: &selfApproval
//
// Parameters (optional):
// - Policy [*CostCenter.Policy struct, default nil]: restrictions on the payment types and receivers allowed in the cost center. ex: &policy.Policy{PaymentTypes: []string{"transfer"}}
//
// Attributes (return-only):
// - Id [string]: unique id returned when the cost center is created. ex: "5656565656565656"
// - EmailBoxes [slice of maps]: email boxes bound to the cost center. Only returned when "emailBoxes" is passed in the expand parameter, and on create and update responses.
// - BadgeCount [int]: number of payment requests in the cost center awaiting an action from the user making the call. ex: 0
// - Created [time.Time]: creation datetime for the cost center. ex: time.Date(2020, 3, 10, 10, 30, 10, 0, time.UTC),
// - Updated [time.Time]: latest update datetime for the cost center. ex: time.Date(2020, 3, 10, 10, 30, 10, 0, time.UTC),
type CostCenter struct {
	Name         string                   `json:",omitempty"`
	Users        []CostCenterUser.User    `json:",omitempty"`
	Rules        []rule.Rule              `json:",omitempty"`
	SelfApproval *bool                    `json:",omitempty"`
	Policy       *policy.Policy           `json:",omitempty"`
	Id           string                   `json:",omitempty"`
	EmailBoxes   []map[string]interface{} `json:",omitempty"`
	BadgeCount   int                      `json:",omitempty"`
	Created      *time.Time               `json:",omitempty"`
	Updated      *time.Time               `json:",omitempty"`
}

var resource = map[string]string{"name": "CostCenter"}

func Create(costCenter CostCenter, user user.User) (CostCenter, Error.StarkErrors) {
	//	Create CostCenter
	//
	//	Send a single CostCenter for creation in the Stark Bank API
	//
	//	Parameters (required):
	//	- costCenter [CostCenter struct]: CostCenter struct to be created in the API
	//		Parameters (required):
	//		- Name [string]: cost center name, unique in the Workspace. Must start with "#" and have only lowercase letters and numbers, with words separated by "-" or "_". ex: "#marketing"
	//		- Users [slice of CostCenter.User structs]: entities with access to the cost center and their permissions.
	//		- Rules [slice of CostCenter.Rule structs]: approval rules. At least one rule must have AmountTrigger=1.
	//		- SelfApproval [*bool]: whether the entity that created a payment request can also approve it.
	//		Parameters (optional):
	//		- Policy [*CostCenter.Policy struct, default nil]: restrictions on the payment types and receivers allowed in the cost center.
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- CostCenter struct with updated attributes
	var created CostCenter
	create, err := utils.Single(resource, costCenter, user)
	unmarshalError := json.Unmarshal(create, &created)
	if unmarshalError != nil {
		return created, err
	}
	return created, err
}

func Get(id string, expand map[string]interface{}, user user.User) (CostCenter, Error.StarkErrors) {
	//	Retrieve a specific CostCenter by its id
	//
	//	Receive a single CostCenter struct previously created in the Stark Bank API by its id
	//
	//	Parameters (required):
	//	- id [string]: struct unique id. ex: "5656565656565656"
	//
	//	Parameters (optional):
	//	- expand [map[string]interface{}, default nil]: fields to expand information. Options: "emailBoxes". ex: map[string]interface{}{"expand": []string{"emailBoxes"}}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- CostCenter struct with updated attributes
	var costCenter CostCenter
	get, err := utils.Get(resource, id, expand, user)
	unmarshalError := json.Unmarshal(get, &costCenter)
	if unmarshalError != nil {
		return costCenter, err
	}
	return costCenter, err
}

func Query(params map[string]interface{}, user user.User) (chan CostCenter, chan Error.StarkErrors) {
	//	Retrieve CostCenters
	//
	//	Receive a channel of CostCenter structs previously created in the Stark Bank API
	//	When searching, matches may be spread across pages, so leave limit unset to read every page.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query
	//		- limit [int, default nil]: maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- ids [slice of strings, default nil]: slice of ids to filter retrieved structs. ex: []string{"5656565656565656", "4545454545454545"}
	//		- search [string, default nil]: search cost centers by name. ex: "#marketing"
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- Channel of CostCenter structs with updated attributes
	costCenters := make(chan CostCenter)
	costCentersError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var costCenter CostCenter
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &costCenter)
			if err != nil {
				costCentersError <- Error.UnknownError(err.Error())
				continue
			}
			costCenters <- costCenter
		}
		for err := range errorChannel {
			costCentersError <- err
		}
		close(costCenters)
		close(costCentersError)
	}()
	return costCenters, costCentersError
}

func Page(params map[string]interface{}, user user.User) ([]CostCenter, string, Error.StarkErrors) {
	//	Retrieve paged CostCenters
	//
	//	Receive a slice of up to 100 CostCenter structs previously created in the Stark Bank API and the cursor to the next page.
	//	Use this function instead of query if you want to manually page your requests.
	//	When searching, matches may be spread across pages, so keep following the cursor until it is empty.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: map of parameters for the query
	//		- cursor [string, default nil]: cursor returned on the previous page function call
	//		- limit [int, default 100]: maximum number of structs to be retrieved. It must be an int between 1 and 100. ex: 50
	//		- ids [slice of strings, default nil]: slice of ids to filter retrieved structs. ex: []string{"5656565656565656", "4545454545454545"}
	//		- search [string, default nil]: search cost centers by name. ex: "#marketing"
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- Slice of CostCenter structs with updated attributes
	//	- cursor to retrieve the next page of CostCenter structs
	var costCenters []CostCenter
	page, cursor, err := utils.Page(resource, params, user)
	unmarshalError := json.Unmarshal(page, &costCenters)
	if unmarshalError != nil {
		return costCenters, cursor, err
	}
	return costCenters, cursor, err
}

func Update(id string, patchData map[string]interface{}, user user.User) (CostCenter, Error.StarkErrors) {
	//	Update CostCenter entity
	//
	//	Update a CostCenter by passing its id. At least one parameter must be informed, and the ones left out are kept unchanged.
	//	Users and rules replace the whole list, so send every user or rule the cost center must keep.
	//	A partial policy clears the restrictions it leaves out. To remove all restrictions, send an empty policy.Policy{} struct; nil is ignored.
	//
	//	Parameters (required):
	//	- id [string]: CostCenter id. ex: "5656565656565656"
	//	- patchData [map[string]interface{}]: map containing the attributes to be updated. Allowed parameters: "name", "users", "rules", "selfApproval" and "policy". ex: map[string]interface{}{"name": "#marketing-latam"}
	//		Parameters (optional):
	//		- name [string, default nil]: new cost center name, following the same format as on creation. ex: "#marketing-latam"
	//		- users [slice of CostCenter.User structs or maps, default nil]: new list of entities with access to the cost center.
	//		- rules [slice of CostCenter.Rule structs or maps, default nil]: new list of approval rules, following the same constraints as on creation.
	//		- selfApproval [bool, default nil]: whether the entity that created a payment request can also approve it. ex: true
	//		- policy [CostCenter.Policy struct or map, default nil]: new policy. ex: policy.Policy{PaymentTypes: []string{"transfer", "boleto-payment"}}
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- target CostCenter with updated attributes
	var costCenter CostCenter
	update, err := utils.Patch(resource, id, patchData, user)
	unmarshalError := json.Unmarshal(update, &costCenter)
	if unmarshalError != nil {
		return costCenter, err
	}
	return costCenter, err
}

func Delete(id string, user user.User) (CostCenter, Error.StarkErrors) {
	//	Delete a CostCenter entity
	//
	//	Delete a CostCenter previously created in the Stark Bank API. This action cannot be undone.
	//	Payment requests still pending in the cost center are not canceled, so resolve them before deleting it.
	//
	//	Parameters (required):
	//	- id [string]: CostCenter unique id. ex: "5656565656565656"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- deleted CostCenter struct
	var costCenter CostCenter
	deleted, err := utils.Delete(resource, id, user)
	unmarshalError := json.Unmarshal(deleted, &costCenter)
	if unmarshalError != nil {
		return costCenter, err
	}
	return costCenter, err
}
