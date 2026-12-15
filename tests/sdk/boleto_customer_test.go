package sdk

import (
	"github.com/starkbank/sdk-go/starkbank"
	Boleto "github.com/starkbank/sdk-go/starkbank/boleto"
	Customer "github.com/starkbank/sdk-go/starkbank/boletocustomer"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	Example "github.com/starkbank/sdk-go/tests/utils/examples"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestBoletoCustomerQuery(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	boletos, errCreate := Boleto.Create(Example.Boleto()[:1], nil)
	if errCreate.Errors != nil {
		for _, e := range errCreate.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
		return
	}

	var params = map[string]interface{}{}
	params["taxId"] = boletos[0].TaxId
	params["limit"] = 10

	var customers []Customer.BoletoCustomer
	stream, errorChannel := Customer.Query(params, nil)
loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case customer, ok := <-stream:
			if !ok {
				break loop
			}
			customers = append(customers, customer)
		}
	}

	assert.Len(t, customers, 1)
	if len(customers) != 1 {
		return
	}
	assert.True(t, customers[0].TaxId == boletos[0].TaxId)
	assert.NotEmpty(t, customers[0].Id)
}

func TestBoletoCustomerPage(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	var params = map[string]interface{}{}
	params["limit"] = 2

	first, cursor, err := Customer.Page(params, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
		return
	}
	assert.NotEmpty(t, cursor)

	params["cursor"] = cursor
	second, _, err := Customer.Page(params, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
		return
	}

	ids := map[string]bool{}
	for _, customer := range append(first, second...) {
		assert.False(t, ids[customer.Id])
		ids[customer.Id] = true
	}
	assert.Len(t, ids, len(first)+len(second))
}

func TestBoletoCustomerGet(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	var params = map[string]interface{}{}
	params["limit"] = 1

	customers, _, errPage := Customer.Page(params, nil)
	if errPage.Errors != nil || len(customers) == 0 {
		t.Errorf("could not page a customer")
		return
	}

	customer, err := Customer.Get(customers[0].Id, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
		return
	}
	assert.Equal(t, customers[0].Id, customer.Id)
	assert.True(t, customers[0].Name == customer.Name)
	assert.True(t, customers[0].TaxId == customer.TaxId)
}

func TestBoletoCustomerGetInvalid(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	_, err := Customer.Get("0", nil)
	if err.Errors == nil {
		t.Errorf("expected invalidCustomer")
		return
	}
	assert.Equal(t, "invalidCustomer", err.Errors[0].Code)
}
