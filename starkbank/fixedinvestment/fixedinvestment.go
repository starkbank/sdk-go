package fixedinvestment

import (
	"encoding/json"
	"github.com/starkbank/sdk-go/starkbank/fixedinvestment/position"
	"github.com/starkbank/sdk-go/starkbank/utils"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
	"time"
)

//	FixedInvestment struct
//
//	A FixedInvestment applies your account balance in a digital fixed income product indexed to the CDI.
//	When you initialize a FixedInvestment, the entity will not be automatically
//	created in the Stark Bank API. The 'Create' function sends the structs
//	to the Stark Bank API and returns the slice of created structs.
//	Investments can be created at any time, but they only start to yield on the same day when created
//	on a business day from 10 AM to 5 PM, Brasília time (GMT-3). Investments created outside this window
//	start to yield on the next business day. The minimum amount to be invested is 100000 (= R$ 1,000.00),
//	and a partial withdrawal must leave at least 100000 (= R$ 1,000.00) in the investment.
//
//	Parameters (required):
//	- Amount [int]: Amount available in the investment in cents. It changes with the yield, the taxes and every withdrawal. ex: 101360 (= R$ 1,013.60)
//	- Type [string]: Investment type. Options: "deposit" (uses the account balance)
//
//	Parameters (optional):
//	- Due [time.Time, default nil]: Due datetime of the investment. If not informed, it is set by Stark Bank. ex: time.Date(2027, 11, 13, 9, 30, 0, 0, time.UTC)
//	- Tags [slice of strings, default nil]: Slice of strings for reference when searching for investments. ex: []string{"reserve", "monthly"}
//
//	Attributes (return-only):
//	- Id [string]: Unique id returned when the FixedInvestment is created. ex: "5656565656565656"
//	- NominalAmount [int]: Amount originally invested in cents. It does not change after withdrawals. ex: 100000 (= R$ 1,000.00)
//	- YieldAmount [int]: Gross yield of the investment in cents. ex: 1754 (= R$ 17.54)
//	- Tax [int]: Total amount of taxes in cents, the sum of the amounts in Taxes. ex: 394 (= R$ 3.94)
//	- Taxes [slice of fixedinvestment.Tax structs]: Slice of taxes with type and amount. ex: []Tax{{Type: "ir", Amount: 394}}
//	- StartDate [time.Time]: Date the investment starts to yield. ex: time.Date(2025, 2, 13, 0, 0, 0, 0, time.UTC)
//	- Interest [float64]: Percentage of the index paid by the investment. ex: 100 (= 100% of the CDI)
//	- InterestType [string]: Index the investment yields over. ex: "cdi"
//	- Status [string]: Current FixedInvestment status. ex: "processing", "active", "failed" or "voided"
//	- Transactions [slice of maps]: Ledger transactions linked to the investment. The first one is the deposit into the investment, and each following one is a withdrawal. ex: []map[string]interface{}{{"id": "5656565656565656"}}
//	- Created [time.Time]: Creation datetime for the FixedInvestment. ex: time.Date(2020, 3, 10, 10, 30, 10, 0, time.UTC)
//	- Updated [time.Time]: Latest update datetime for the FixedInvestment. ex: time.Date(2020, 3, 10, 10, 30, 10, 0, time.UTC)

type FixedInvestment struct {
	Id            string                   `json:",omitempty"`
	Amount        int                      `json:",omitempty"`
	Type          string                   `json:",omitempty"`
	Due           *time.Time               `json:",omitempty"`
	Tags          []string                 `json:",omitempty"`
	NominalAmount int                      `json:",omitempty"`
	YieldAmount   int                      `json:",omitempty"`
	Tax           int                      `json:",omitempty"`
	Taxes         []Tax                    `json:",omitempty"`
	StartDate     *time.Time               `json:",omitempty"`
	Interest      float64                  `json:",omitempty"`
	InterestType  string                   `json:",omitempty"`
	Status        string                   `json:",omitempty"`
	Transactions  []map[string]interface{} `json:",omitempty"`
	Created       *time.Time               `json:",omitempty"`
	Updated       *time.Time               `json:",omitempty"`
}

//	FixedInvestment.Tax struct
//
//	A tax charged over a FixedInvestment.
//
//	Attributes (return-only):
//	- Type [string]: Tax type. ex: "ir"
//	- Amount [int]: Tax amount in cents. ex: 394 (= R$ 3.94)

type Tax struct {
	Type   string `json:",omitempty"`
	Amount int    `json:",omitempty"`
}

var resource = map[string]string{"name": "FixedInvestment"}

func (investment *FixedInvestment) UnmarshalJSON(data []byte) error {
	//	The API sends startDate as a date only ("2025-02-13"), which time.Time cannot read, so it is parsed here
	//	and every other field keeps the default decoding
	type fields FixedInvestment
	decoded := struct {
		*fields
		StartDate string `json:"startDate"`
	}{fields: (*fields)(investment)}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if decoded.StartDate == "" {
		return nil
	}
	startDate, err := time.Parse("2006-01-02", decoded.StartDate)
	if err != nil {
		return err
	}
	investment.StartDate = &startDate
	return nil
}

func Create(investments []FixedInvestment, user user.User) ([]FixedInvestment, Error.StarkErrors) {
	//	Create FixedInvestments
	//
	//	Send a slice of FixedInvestment structs for creation in the Stark Bank API
	//
	//	Parameters (required):
	//	- investments [slice of FixedInvestment structs]: Slice of FixedInvestment structs to be created in the API
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- Slice of FixedInvestment structs with updated attributes
	create, err := utils.Multi(resource, investments, nil, user)
	if err.Errors != nil {
		return investments, err
	}
	var created []FixedInvestment
	unmarshalError := json.Unmarshal(create, &created)
	if unmarshalError != nil {
		return investments, Error.UnknownError(unmarshalError.Error())
	}
	return created, err
}

func Get(id string, user user.User) (FixedInvestment, Error.StarkErrors) {
	//	Retrieve a specific FixedInvestment
	//
	//	Receive a single FixedInvestment struct previously created in the Stark Bank API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5656565656565656"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- FixedInvestment struct with updated attributes
	var investment FixedInvestment
	get, err := utils.Get(resource, id, nil, user)
	if err.Errors != nil {
		return investment, err
	}
	unmarshalError := json.Unmarshal(get, &investment)
	if unmarshalError != nil {
		return investment, Error.UnknownError(unmarshalError.Error())
	}
	return investment, err
}

func Query(params map[string]interface{}, user user.User) (chan FixedInvestment, chan Error.StarkErrors) {
	//	Retrieve FixedInvestment structs
	//
	//	Receive a channel of FixedInvestment structs previously created in the Stark Bank API
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: Map of parameters for the query
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-11-10"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-11-10"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. ex: []string{"active", "voided"}
	//		- sort [string, default "-created"]: Sort order considered in response. Valid options are "created" or "-created".
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- Channel of FixedInvestment structs with updated attributes
	investments := make(chan FixedInvestment)
	investmentsError := make(chan Error.StarkErrors)
	query, errorChannel := utils.Query(resource, params, user)
	go func() {
		for content := range query {
			var investment FixedInvestment
			contentByte, _ := json.Marshal(content)
			err := json.Unmarshal(contentByte, &investment)
			if err != nil {
				investmentsError <- Error.UnknownError(err.Error())
				continue
			}
			investments <- investment
		}
		for err := range errorChannel {
			investmentsError <- err
		}
		close(investments)
		close(investmentsError)
	}()
	return investments, investmentsError
}

func Page(params map[string]interface{}, user user.User) ([]FixedInvestment, string, Error.StarkErrors) {
	//	Retrieve paged FixedInvestment structs
	//
	//	Receive a slice of up to 100 FixedInvestment structs previously created in the Stark Bank API and the cursor to the next page.
	//	Use this function instead of query if you want to manually page your requests.
	//
	//	Parameters (optional):
	//	- params [map[string]interface{}, default nil]: Map of parameters for the query
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. It must be an int between 1 and 100. ex: 50
	//		- after [string, default nil]: Date filter for structs created only after specified date. ex: "2022-11-10"
	//		- before [string, default nil]: Date filter for structs created only before specified date. ex: "2022-11-10"
	//		- status [slice of strings, default nil]: Filter for status of retrieved structs. ex: []string{"active", "voided"}
	//		- sort [string, default "-created"]: Sort order considered in response. Valid options are "created" or "-created".
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- Slice of FixedInvestment structs with updated attributes
	//	- Cursor to retrieve the next page of FixedInvestment structs
	page, cursor, err := utils.Page(resource, params, user)
	if err.Errors != nil {
		return nil, "", err
	}
	var investments []FixedInvestment
	unmarshalError := json.Unmarshal(page, &investments)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	return investments, cursor, err
}

func Patch(investments []map[string]interface{}, user user.User) ([]FixedInvestment, Error.StarkErrors) {
	//	Withdraw from FixedInvestments
	//
	//	Withdraw from one or more FixedInvestments by setting the amount that remains in each of them.
	//	The difference is withdrawn. The investment stays active while the withdrawal is processed,
	//	and a full withdrawal makes it voided.
	//
	//	Parameters (required):
	//	- investments [slice of maps]: Slice of withdrawals, each with the investment "id" and the "amount" in cents that remains in it. Send 0 to withdraw everything. For a partial withdrawal, at least 100000 (= R$ 1,000.00) must remain. ex: []map[string]interface{}{{"id": "5656565656565656", "amount": 500000}}
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- Slice of FixedInvestment structs with updated attributes
	patch, err := utils.PatchMulti(resource, investments, nil, user)
	if err.Errors != nil {
		return nil, err
	}
	var patched []FixedInvestment
	unmarshalError := json.Unmarshal(patch, &patched)
	if unmarshalError != nil {
		return nil, Error.UnknownError(unmarshalError.Error())
	}
	return patched, err
}

func Position(params map[string]interface{}, user user.User) (position.Position, Error.StarkErrors) {
	//	Retrieve the FixedInvestment position
	//
	//	Receive the consolidated position of your FixedInvestments between two dates
	//
	//	Parameters (required):
	//	- params [map[string]interface{}]: Map of parameters for the query
	//		- after [string]: Start date of the position. ex: "2026-11-26"
	//		- before [string]: End date of the position. ex: "2027-11-26"
	//
	//	Parameters (optional):
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- FixedInvestment.Position struct with the consolidated amounts of the period
	var result position.Position
	after, afterIsString := params["after"].(string)
	before, beforeIsString := params["before"].(string)
	if !afterIsString || !beforeIsString || after == "" || before == "" {
		return result, Error.StarkErrors{Errors: []Error.StarkError{{
			Code:    "inputError",
			Message: "Position requires both after and before dates, as strings like \"2026-11-26\"",
		}}}
	}
	query := map[string]interface{}{"after": after, "before": before}
	raw, err := utils.GetRaw("fixed-investment/position", query, user, "", true)
	if err.Errors != nil {
		return result, err
	}
	var data struct {
		Response *position.Position
	}
	unmarshalError := json.Unmarshal(raw.Content, &data)
	if unmarshalError != nil {
		return result, Error.UnknownError(unmarshalError.Error())
	}
	if data.Response == nil {
		return result, Error.UnknownError("position response missing from the API answer")
	}
	return *data.Response, err
}
