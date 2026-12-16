package sdk

import (
	"github.com/starkbank/sdk-go/starkbank"
	CostCenter "github.com/starkbank/sdk-go/starkbank/costcenter"
	"github.com/starkbank/sdk-go/starkbank/costcenter/eligible"
	"github.com/starkbank/sdk-go/starkbank/costcenter/policy"
	"github.com/starkbank/sdk-go/starkbank/costcenter/rule"
	CostCenterUser "github.com/starkbank/sdk-go/starkbank/costcenter/user"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	Example "github.com/starkbank/sdk-go/tests/utils/examples"
	"github.com/stretchr/testify/assert"
	"testing"
)

// createCostCenter creates a center and registers its deletion, so failures do not leave leftovers.
func createCostCenter(t *testing.T, costCenter CostCenter.CostCenter) CostCenter.CostCenter {
	created, err := CostCenter.Create(costCenter, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
		t.FailNow()
	}
	t.Cleanup(func() { _, _ = CostCenter.Delete(created.Id, nil) })
	return created
}

func TestCostCenterCreateGetDelete(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	example := Example.CostCenter()
	created := createCostCenter(t, example)
	assert.NotEmpty(t, created.Id)
	assert.Equal(t, example.Name, created.Name)

	expand := map[string]interface{}{"expand": []string{"emailBoxes"}}
	center, err := CostCenter.Get(created.Id, expand, nil)
	assert.Nil(t, err.Errors)
	assert.Equal(t, created.Id, center.Id)
	assert.NotNil(t, center.EmailBoxes)
	assert.Equal(t, 1, len(center.Users))
	assert.Equal(t, 1, len(center.Rules))
	assert.Equal(t, 1, len(center.Rules[0].Eligibles))
	assert.False(t, *center.SelfApproval)

	deleted, err := CostCenter.Delete(created.Id, nil)
	assert.Nil(t, err.Errors)
	assert.Equal(t, created.Id, deleted.Id)

	_, err = CostCenter.Get(created.Id, nil, nil)
	assert.NotNil(t, err.Errors)
	assert.Equal(t, "invalidCostCenter", err.Errors[0].Code)
}

func TestCostCenterCreateWithPolicy(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	example := Example.CostCenter()
	example.Policy = &policy.Policy{
		PaymentTypes:  []string{"transfer", "brcode-payment"},
		AllowedTaxIds: []string{"20018183000180"},
	}
	created := createCostCenter(t, example)
	assert.Equal(t, []string{"transfer", "brcode-payment"}, created.Policy.PaymentTypes)
	assert.Equal(t, []string{"20.018.183/0001-80"}, created.Policy.AllowedTaxIds)
}

func TestCostCenterUpdate(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	example := Example.CostCenter()
	example.Policy = &policy.Policy{
		PaymentTypes:  []string{"transfer"},
		AllowedTaxIds: []string{"20018183000180"},
	}
	created := createCostCenter(t, example)

	newName := created.Name + "-v2"
	updated, err := CostCenter.Update(created.Id, map[string]interface{}{"name": newName, "selfApproval": true}, nil)
	assert.Nil(t, err.Errors)
	assert.Equal(t, newName, updated.Name)
	assert.True(t, *updated.SelfApproval)
	assert.Equal(t, 1, len(updated.Users))

	patch := map[string]interface{}{"policy": policy.Policy{PaymentTypes: []string{"transfer", "boleto-payment"}}}
	updated, err = CostCenter.Update(created.Id, patch, nil)
	assert.Nil(t, err.Errors)
	assert.Equal(t, []string{"transfer", "boleto-payment"}, updated.Policy.PaymentTypes)
	assert.Empty(t, updated.Policy.AllowedTaxIds)

	// an empty policy struct removes all restrictions
	patch = map[string]interface{}{"policy": policy.Policy{}}
	updated, err = CostCenter.Update(created.Id, patch, nil)
	assert.Nil(t, err.Errors)
	assert.Empty(t, updated.Policy.PaymentTypes)
	assert.Empty(t, updated.Policy.AllowedTaxIds)

	// users and rules replace the whole list
	entityId := Utils.ExampleProject.Id
	patch = map[string]interface{}{
		"users": []CostCenterUser.User{{Id: entityId, Type: "project", Permissions: []string{"view"}}},
		"rules": []rule.Rule{{
			Name:              "Replaced",
			AmountTrigger:     1,
			ApprovalsRequired: 1,
			Eligibles:         []eligible.Eligible{{Id: entityId, Type: "project"}},
		}},
	}
	updated, err = CostCenter.Update(created.Id, patch, nil)
	assert.Nil(t, err.Errors)
	assert.Equal(t, []string{"view"}, updated.Users[0].Permissions)
	assert.Equal(t, "Replaced", updated.Rules[0].Name)
}

func TestCostCenterUpdateEmpty(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	created := createCostCenter(t, Example.CostCenter())

	_, err := CostCenter.Update(created.Id, map[string]interface{}{}, nil)
	assert.NotNil(t, err.Errors)
	assert.Equal(t, "invalidJson", err.Errors[0].Code)
}

func TestCostCenterCreateInvalidName(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	example := Example.CostCenter()
	example.Name = "Invalid Name"
	unexpected, err := CostCenter.Create(example, nil)
	if err.Errors == nil {
		_, _ = CostCenter.Delete(unexpected.Id, nil)
	}
	assert.NotNil(t, err.Errors)
	assert.Equal(t, "invalidName", err.Errors[0].Code)
}

func TestCostCenterCreateDuplicateName(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	example := Example.CostCenter()
	created := createCostCenter(t, example)

	duplicate := Example.CostCenter()
	duplicate.Name = created.Name
	_, err := CostCenter.Create(duplicate, nil)
	assert.NotNil(t, err.Errors)
	codes := []string{}
	for _, e := range err.Errors {
		codes = append(codes, e.Code)
	}
	assert.Contains(t, codes, "invalidCostCenter")
}

func TestCostCenterQueryByIds(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	first := createCostCenter(t, Example.CostCenter())
	second := createCostCenter(t, Example.CostCenter())

	params := map[string]interface{}{"ids": []string{first.Id, second.Id}}
	centers, errorChannel := CostCenter.Query(params, nil)
	found := map[string]bool{}
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case center, ok := <-centers:
			if !ok {
				break loop
			}
			found[center.Id] = true
		}
	}
	assert.Equal(t, map[string]bool{first.Id: true, second.Id: true}, found)
}

func TestCostCenterQueryLimit(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	createCostCenter(t, Example.CostCenter())
	createCostCenter(t, Example.CostCenter())

	params := map[string]interface{}{"limit": 2}
	centers, errorChannel := CostCenter.Query(params, nil)
	count := 0
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case _, ok := <-centers:
			if !ok {
				break loop
			}
			count++
		}
	}
	assert.Equal(t, 2, count)
}

func TestCostCenterQuerySearch(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	created := createCostCenter(t, Example.CostCenter())

	params := map[string]interface{}{"search": created.Name}
	centers, errorChannel := CostCenter.Query(params, nil)
	found := false
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case center, ok := <-centers:
			if !ok {
				break loop
			}
			found = found || center.Id == created.Id
		}
	}
	assert.True(t, found)
}

func TestCostCenterPage(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	for i := 0; i < 3; i++ {
		createCostCenter(t, Example.CostCenter())
	}

	first, cursor, err := CostCenter.Page(map[string]interface{}{"limit": 2}, nil)
	assert.Nil(t, err.Errors)
	assert.Equal(t, 2, len(first))
	assert.NotEmpty(t, cursor)

	ids := map[string]bool{}
	for _, center := range first {
		ids[center.Id] = true
	}
	second, _, err := CostCenter.Page(map[string]interface{}{"limit": 2, "cursor": cursor}, nil)
	assert.Nil(t, err.Errors)
	for _, center := range second {
		assert.False(t, ids[center.Id])
		ids[center.Id] = true
	}
	assert.GreaterOrEqual(t, len(ids), 3)
}
