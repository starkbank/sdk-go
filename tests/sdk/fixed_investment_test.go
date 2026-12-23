package sdk

import (
	"github.com/starkbank/sdk-go/starkbank"
	FixedInvestment "github.com/starkbank/sdk-go/starkbank/fixedinvestment"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestFixedInvestmentCreate(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	investments, err := FixedInvestment.Create([]FixedInvestment.FixedInvestment{Utils.NewFixedInvestment(100000)}, nil)
	if Utils.ReportErrors(t, err) {
		return
	}
	var ids []string
	for _, investment := range investments {
		ids = append(ids, investment.Id)
	}
	defer Utils.WithdrawAll(t, ids)

	assert.Len(t, investments, 1)
	for _, investment := range investments {
		assert.NotEmpty(t, investment.Id)
		assert.Equal(t, 100000, investment.NominalAmount)
		assert.Contains(t, []string{"processing", "active"}, investment.Status)
		assert.NotNil(t, investment.Due)
		assert.NotNil(t, investment.StartDate)
		assert.NotNil(t, investment.Created)
	}
}

func TestFixedInvestmentCreateBelowMinimum(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	_, err := FixedInvestment.Create([]FixedInvestment.FixedInvestment{Utils.NewFixedInvestment(99999)}, nil)

	assert.True(t, Utils.IsInputError(err), "expected an API input error, got %v", err.Errors)
}

func TestFixedInvestmentQueryAfterAndBefore(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	before := time.Now()
	after := before.AddDate(0, 0, -30)
	Utils.RetryRead(t, func() Error.StarkErrors {
		params := map[string]interface{}{
			"limit":  10,
			"after":  after.Format("2006-01-02"),
			"before": before.Format("2006-01-02"),
		}
		investments, err := Utils.QueryFixedInvestments(params)
		if err.Errors != nil {
			return err
		}
		for _, investment := range investments {
			if !assert.NotNil(t, investment.Created) {
				continue
			}
			assert.False(t, investment.Created.Before(after.AddDate(0, 0, -1)))
			assert.False(t, investment.Created.After(before.AddDate(0, 0, 2)))
		}
		return err
	})
}

func TestFixedInvestmentQueryStatusList(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	status := []string{"active", "voided"}
	Utils.RetryRead(t, func() Error.StarkErrors {
		investments, err := Utils.QueryFixedInvestments(map[string]interface{}{"limit": 10, "status": status})
		if err.Errors != nil {
			return err
		}
		for _, investment := range investments {
			assert.Contains(t, status, investment.Status)
		}
		return err
	})
}

func TestFixedInvestmentPage(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	Utils.RetryRead(t, func() Error.StarkErrors {
		params := map[string]interface{}{"limit": 2}
		ids := map[string]bool{}
		for i := 0; i < 2; i++ {
			investments, cursor, err := FixedInvestment.Page(params, nil)
			if err.Errors != nil {
				return err
			}
			for _, investment := range investments {
				assert.False(t, ids[investment.Id], "repeated id %s", investment.Id)
				ids[investment.Id] = true
			}
			if cursor == "" {
				break
			}
			params["cursor"] = cursor
		}
		assert.NotEmpty(t, ids)
		return Error.StarkErrors{}
	})
}

func TestFixedInvestmentGet(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	Utils.RetryRead(t, func() Error.StarkErrors {
		// the sample comes from Page so that a failure surfaces here instead of ending an empty stream
		listed, _, err := FixedInvestment.Page(map[string]interface{}{"limit": 1}, nil)
		if err.Errors != nil {
			return err
		}
		count := 0
		for _, sample := range listed {
			investment, err := FixedInvestment.Get(sample.Id, nil)
			if err.Errors != nil {
				return err
			}
			assert.Equal(t, sample.Id, investment.Id)
			assert.NotNil(t, investment.Updated)
			assert.NotNil(t, investment.StartDate)
			count++
		}
		assert.Greater(t, count, 0)
		return Error.StarkErrors{}
	})
}

func TestFixedInvestmentGetInvalidId(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	Utils.RetryRead(t, func() Error.StarkErrors {
		// the error is returned when it is a timeout, so RetryRead can rerun; an assertion would end the test instead
		_, err := FixedInvestment.Get("123", nil)
		if Utils.IsTimeout(err) {
			return err
		}
		assert.True(t, Utils.IsInputError(err), "expected an API input error, got %v", err.Errors)
		return Error.StarkErrors{}
	})
}

func TestFixedInvestmentPatchPartial(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	investment, ok := Utils.CreateActiveFixedInvestment(t, 200000)
	if !ok {
		return
	}
	defer Utils.WithdrawAll(t, []string{investment.Id})
	patched, err := FixedInvestment.Patch([]map[string]interface{}{Utils.Withdrawal(investment.Id, 100000)}, nil)
	if Utils.ReportErrors(t, err) {
		return
	}

	assert.Len(t, patched, 1)
	for _, item := range patched {
		assert.Equal(t, investment.Id, item.Id)
		assert.Equal(t, 100000, item.Amount)
		assert.Equal(t, "active", item.Status)
	}
}

func TestFixedInvestmentPatchFull(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	investment, ok := Utils.CreateActiveFixedInvestment(t, 100000)
	if !ok {
		return
	}
	patched, err := FixedInvestment.Patch([]map[string]interface{}{Utils.Withdrawal(investment.Id, 0)}, nil)
	if Utils.ReportErrors(t, err) {
		return
	}

	assert.Len(t, patched, 1)
	assert.Equal(t, investment.Id, patched[0].Id)
	Utils.WaitForFixedInvestmentStatus(t, investment.Id, "voided")
}

func TestFixedInvestmentPatchFullMultiple(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	created, err := FixedInvestment.Create(
		[]FixedInvestment.FixedInvestment{Utils.NewFixedInvestment(100000), Utils.NewFixedInvestment(100000)},
		nil,
	)
	if Utils.ReportErrors(t, err) {
		return
	}
	assert.Len(t, created, 2)
	for _, investment := range created {
		t.Logf("created investment %s", investment.Id)
	}

	var withdrawals []map[string]interface{}
	ids := map[string]bool{}
	for _, investment := range created {
		ids[investment.Id] = true
		if _, ok := Utils.WaitForFixedInvestmentStatus(t, investment.Id, "active"); !ok {
			return
		}
		withdrawals = append(withdrawals, Utils.Withdrawal(investment.Id, 0))
	}

	patched, err := FixedInvestment.Patch(withdrawals, nil)
	if Utils.ReportErrors(t, err) {
		return
	}

	patchedIds := map[string]bool{}
	for _, investment := range patched {
		patchedIds[investment.Id] = true
	}
	assert.Equal(t, ids, patchedIds)
	for id := range ids {
		Utils.WaitForFixedInvestmentStatus(t, id, "voided")
	}
}

func TestFixedInvestmentPatchRemainingBelowMinimum(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	investment, ok := Utils.CreateActiveFixedInvestment(t, 100000)
	if !ok {
		return
	}
	defer Utils.WithdrawAll(t, []string{investment.Id})

	_, err := FixedInvestment.Patch([]map[string]interface{}{Utils.Withdrawal(investment.Id, 50000)}, nil)

	assert.True(t, Utils.IsInputError(err), "expected an API input error, got %v", err.Errors)
	assertFixedInvestmentAmount(t, investment.Id, investment.Amount)
}

func TestFixedInvestmentPatchWithdrawnBelowMinimum(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	investment, ok := Utils.CreateActiveFixedInvestment(t, 200000)
	if !ok {
		return
	}
	defer Utils.WithdrawAll(t, []string{investment.Id})

	_, err := FixedInvestment.Patch([]map[string]interface{}{Utils.Withdrawal(investment.Id, investment.Amount-50000)}, nil)

	assert.True(t, Utils.IsInputError(err), "expected an API input error, got %v", err.Errors)
	assertFixedInvestmentAmount(t, investment.Id, investment.Amount)
}

func TestFixedInvestmentPatchInvalidId(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	_, err := FixedInvestment.Patch([]map[string]interface{}{Utils.Withdrawal("123", 0)}, nil)

	assert.True(t, Utils.IsInputError(err), "expected an API input error, got %v", err.Errors)
}

func assertFixedInvestmentAmount(t *testing.T, id string, amount int) {
	// a read after a write test: repeating it cannot duplicate the write, so it may retry on a connect timeout
	Utils.RetryRead(t, func() Error.StarkErrors {
		investment, err := FixedInvestment.Get(id, nil)
		if err.Errors != nil {
			return err
		}
		assert.Equal(t, amount, investment.Amount)
		return err
	})
}
