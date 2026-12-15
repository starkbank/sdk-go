package boletocustomer

import (
	"encoding/json"
	"github.com/starkbank/sdk-go/starkbank/utils"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
)

const path = "boleto/customer"
const maxLimit = 100

//	BoletoCustomer struct
//
//	The payer of your boletos. A BoletoCustomer is created with the first boleto issued to a tax ID
//	and updated with the name and address of the next boletos issued to it.
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the customer. ex: "5656565656565656"
//	- Name [string]: Customer full name. ex: "Anthony Edward Stark"
//	- TaxId [string]: Customer CPF (11 digits) or CNPJ (14 digits). ex: "20.018.183/0001-80"
//	- Email [string]: Customer email, empty if unknown. ex: "tony@starkindustries.com"
//	- Phone [string]: Customer phone, empty if unknown. ex: "+5511999999999"
//	- Tags [slice of strings]: Slice of strings for tagging. ex: []string{"Edward", "Stark"}
//	- Address [map[string]string]: Customer address with the keys streetLine1, streetLine2, district, city, zipCode and stateCode
//	- ChargeCount [map[string]int]: Number of boletos of this customer. Keys: "pending" and "overdue". ex: map[string]int{"pending": 2, "overdue": 1}
type BoletoCustomer struct {
	Id          string            `json:",omitempty"`
	Name        string            `json:",omitempty"`
	TaxId       string            `json:",omitempty"`
	Email       string            `json:",omitempty"`
	Phone       string            `json:",omitempty"`
	Tags        []string          `json:",omitempty"`
	Address     map[string]string `json:",omitempty"`
	ChargeCount map[string]int    `json:",omitempty"`
}

type customerPage struct {
	Cursor    *string
	Customers []BoletoCustomer
}

func Get(id string, user user.User) (BoletoCustomer, Error.StarkErrors) {
	//	Retrieve a specific BoletoCustomer by its id
	//
	//	Receive a single BoletoCustomer struct from the Stark Bank API by its id
	//
	//	Parameters (required):
	//	- id [string]: Struct unique id. ex: "5656565656565656"
	//
	//  Parameters (optional)
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- BoletoCustomer struct that corresponds to the given id
	var content struct{ Customer BoletoCustomer }
	response, err := utils.GetRaw(path+"/"+id, nil, user, "", true)
	if err.Errors != nil {
		return BoletoCustomer{}, err
	}
	unmarshalError := json.Unmarshal(response.Content, &content)
	if unmarshalError != nil {
		return BoletoCustomer{}, Error.UnknownError(unmarshalError.Error())
	}
	return content.Customer, err
}

func Query(params map[string]interface{}, user user.User) (chan BoletoCustomer, chan Error.StarkErrors) {
	//	Retrieve BoletoCustomer structs
	//
	//	Receive a channel of BoletoCustomer structs from the Stark Bank API
	//
	//	Parameters (optional):
	//  - params [map[string]interface{}, default nil]: map of parameters for the query
	//		- limit [int, default nil]: Maximum number of structs to be retrieved. Unlimited if nil. ex: 35
	//		- taxId [string, default nil]: Filter for customers with a specific tax ID. ex: "20.018.183/0001-80"
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"John", "Paul"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- Channel of BoletoCustomer structs with updated attributes
	customers := make(chan BoletoCustomer)
	customersError := make(chan Error.StarkErrors)
	go func() {
		defer close(customers)
		defer close(customersError)
		remaining, hasLimit := params["limit"].(int)
		pageParams := copyParams(params)
		for {
			pageParams["limit"] = maxLimit
			if hasLimit && remaining < maxLimit {
				pageParams["limit"] = remaining
			}
			page, cursor, err := Page(pageParams, user)
			if err.Errors != nil {
				customersError <- err
				return
			}
			for _, customer := range page {
				customers <- customer
			}
			remaining -= len(page)
			if cursor == "" || len(page) == 0 || (hasLimit && remaining <= 0) {
				return
			}
			pageParams["cursor"] = cursor
		}
	}()
	return customers, customersError
}

func Page(params map[string]interface{}, user user.User) ([]BoletoCustomer, string, Error.StarkErrors) {
	//	Retrieve paged BoletoCustomer structs
	//
	//	Receive a slice of up to 100 BoletoCustomer structs from the Stark Bank API and the cursor to the next page.
	//	Use this function instead of query if you want to manually page your requests.
	//
	//	Parameters (optional):
	//  - params [map[string]interface{}, default nil]: map of parameters for the query
	//		- cursor [string, default nil]: Cursor returned on the previous page function call
	//		- limit [int, default 100]: Maximum number of structs to be retrieved. It must be an int between 1 and 100. ex: 50
	//		- taxId [string, default nil]: Filter for customers with a specific tax ID. ex: "20.018.183/0001-80"
	//		- tags [slice of strings, default nil]: Tags to filter retrieved structs. ex: []string{"John", "Paul"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- Slice of BoletoCustomer structs with updated attributes
	//	- Cursor to retrieve the next page of BoletoCustomer structs
	var content customerPage
	response, err := utils.GetRaw(path, copyParams(params), user, "", true)
	if err.Errors != nil {
		return nil, "", err
	}
	unmarshalError := json.Unmarshal(response.Content, &content)
	if unmarshalError != nil {
		return nil, "", Error.UnknownError(unmarshalError.Error())
	}
	if content.Cursor == nil {
		return content.Customers, "", err
	}
	return content.Customers, *content.Cursor, err
}

// copyParams keeps only the filters the route accepts: status breaks it when combined with taxId or tags.
func copyParams(params map[string]interface{}) map[string]interface{} {
	query := map[string]interface{}{}
	for _, key := range []string{"cursor", "limit", "taxId", "tags"} {
		if value, ok := params[key]; ok {
			query[key] = value
		}
	}
	return query
}
