package sdk

import (
	"github.com/starkbank/sdk-go/starkbank"
	Customer "github.com/starkbank/sdk-go/starkbank/boletocustomer"
	Link "github.com/starkbank/sdk-go/starkbank/boletolink"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	"github.com/stretchr/testify/assert"
	"regexp"
	"strings"
	"testing"
)

func exampleCustomerId(t *testing.T) string {
	var params = map[string]interface{}{}
	params["limit"] = 1

	customers, _, err := Customer.Page(params, nil)
	if err.Errors != nil || len(customers) == 0 {
		t.Errorf("could not page a customer")
		return ""
	}
	return customers[0].Id
}

func TestBoletoLinkCreate(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	customerId := exampleCustomerId(t)
	if customerId == "" {
		return
	}

	link, err := Link.Create(customerId, nil, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
		return
	}
	assert.Regexp(t, regexp.MustCompile("^[0-9a-f]{32}$"), link.Id)
	assert.True(t, strings.HasSuffix(link.Url, "/boletolink/"+link.Id))
}

func TestBoletoLinkCreateTwice(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	customerId := exampleCustomerId(t)
	if customerId == "" {
		return
	}

	first, errFirst := Link.Create(customerId, nil, nil)
	second, errSecond := Link.Create(customerId, nil, nil)
	if errFirst.Errors != nil || errSecond.Errors != nil {
		t.Errorf("could not create the links")
		return
	}
	assert.Equal(t, first.Id, second.Id)
	assert.True(t, first.Url == second.Url)
}

func TestBoletoLinkCreateInvalidCustomer(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	_, err := Link.Create("0", nil, nil)
	if err.Errors == nil {
		t.Errorf("expected invalidCustomer")
		return
	}
	assert.Equal(t, "invalidCustomer", err.Errors[0].Code)
}

func TestBoletoLinkCreateInvalidEmail(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	customerId := exampleCustomerId(t)
	if customerId == "" {
		return
	}

	_, err := Link.Create(customerId, []string{"not-an-email"}, nil)
	if err.Errors == nil {
		t.Errorf("expected invalidEmail")
		return
	}
	assert.Equal(t, "invalidEmail", err.Errors[0].Code)
}
