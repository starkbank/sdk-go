package boletolink

import (
	"encoding/json"
	"github.com/starkbank/sdk-go/starkbank/utils"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/user"
)

const path = "boleto-link"

//	BoletoLink struct
//
//	Link to the page where a payer sees every boleto issued to them.
//	The link never expires and cannot be revoked: send it only to the payer.
//	Creating a link again for the same customer returns the same Id and Url.
//
//	Attributes (return-only):
//	- Id [string]: Unique id of the link, 32 lowercase hex characters. ex: "0123456789abcdef0123456789abcdef"
//	- Url [string]: Payer page URL. ex: "https://boleto.starkbank.com/boletolink/0123456789abcdef0123456789abcdef"
type BoletoLink struct {
	Id  string `json:",omitempty"`
	Url string `json:",omitempty"`
}

func Create(customerId string, emails []string, user user.User) (BoletoLink, Error.StarkErrors) {
	//	Create a BoletoLink
	//
	//	Create the link of a BoletoCustomer in the Stark Bank API and, if emails are given, send it to each of them.
	//	Each call with emails sends the link again.
	//
	//	Parameters (required):
	//	- customerId [string]: Id of the BoletoCustomer. ex: "5656565656565656"
	//
	//	Parameters (optional):
	//	- emails [slice of strings, default nil]: Payer emails to receive the link. Any invalid email fails the whole call. ex: []string{"tony@starkindustries.com"}
	//	- user [Organization/Project struct, default nil]: Organization or Project struct. Not necessary if starkbank.User was set before function call
	//
	//	Return:
	//	- BoletoLink struct with its Id and Url
	var content struct{ Sharedlink BoletoLink }
	response, err := utils.PostRaw(path, buildBody(customerId, emails), user, nil, "", true)
	if err.Errors != nil {
		return BoletoLink{}, err
	}
	unmarshalError := json.Unmarshal(response.Content, &content)
	if unmarshalError != nil {
		return BoletoLink{}, Error.UnknownError(unmarshalError.Error())
	}
	return content.Sharedlink, err
}

// buildBody leaves "emails" out when empty: the API rejects null and [].
func buildBody(customerId string, emails []string) map[string]interface{} {
	body := map[string]interface{}{"customerId": customerId}
	if len(emails) > 0 {
		body["emails"] = emails
	}
	return body
}
