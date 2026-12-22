package sdk

import (
	Transaction "github.com/starkbank/sdk-go/starkbank/transaction"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	"testing"
)

func TestApiClientTransactionPage(t *testing.T) {

	if Utils.ExampleApiClient.Id == "" || Utils.ExampleApiClient.PrivateKey == "" {
		t.Skip("SANDBOX_API_CLIENT_ID or SANDBOX_API_CLIENT_PRIVATE_KEY not set")
	}

	var params = map[string]interface{}{}
	params["limit"] = 1

	_, _, err := Transaction.Page(params, Utils.ExampleApiClient)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}
}
