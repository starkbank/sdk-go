package sdk

import (
	"github.com/starkbank/sdk-go/starkbank"
	FixedInvestmentLog "github.com/starkbank/sdk-go/starkbank/fixedinvestment/log"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestFixedInvestmentLogQueryByInvestmentIds(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	Utils.RetryRead(t, func() Error.StarkErrors {
		// the ids come from Page so that a failure surfaces here instead of ending an empty stream
		sample, _, err := FixedInvestmentLog.Page(map[string]interface{}{"limit": 10}, nil)
		if err.Errors != nil {
			return err
		}
		var investmentIds []string
		known := map[string]bool{}
		for _, log := range sample {
			if known[log.Investment.Id] {
				continue
			}
			known[log.Investment.Id] = true
			investmentIds = append(investmentIds, log.Investment.Id)
		}
		if !assert.NotEmpty(t, investmentIds) {
			return err
		}

		logs, err := Utils.QueryFixedInvestmentLogs(map[string]interface{}{"limit": 50, "investmentIds": investmentIds})
		if err.Errors != nil {
			return err
		}
		assert.NotEmpty(t, logs)
		for _, log := range logs {
			assert.True(t, known[log.Investment.Id], "log %s belongs to investment %s", log.Id, log.Investment.Id)
			assert.NotNil(t, log.Created)
		}
		return err
	})
}

func TestFixedInvestmentLogWithdrawnAmounts(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	Utils.RetryRead(t, func() Error.StarkErrors {
		logs, _, err := FixedInvestmentLog.Page(map[string]interface{}{"limit": 100}, nil)
		if err.Errors != nil {
			return err
		}
		for _, log := range logs {
			if log.Type != "withdrawn" {
				continue
			}
			taxes := 0
			for _, tax := range log.Taxes {
				taxes += tax.Amount
			}
			assert.NotEmpty(t, log.TransactionId)
			assert.Equal(t, log.WithdrawnInvestedAmount+log.YieldAmount-taxes, log.TransactionAmount)
			return err
		}
		t.Skip("no withdrawn FixedInvestment log in the first 100 logs")
		return err
	})
}

func TestFixedInvestmentLogPage(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	Utils.RetryRead(t, func() Error.StarkErrors {
		params := map[string]interface{}{"limit": 2}
		ids := map[string]bool{}
		for i := 0; i < 2; i++ {
			logs, cursor, err := FixedInvestmentLog.Page(params, nil)
			if err.Errors != nil {
				return err
			}
			for _, log := range logs {
				assert.False(t, ids[log.Id], "repeated id %s", log.Id)
				ids[log.Id] = true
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

func TestFixedInvestmentLogGet(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	Utils.RetryRead(t, func() Error.StarkErrors {
		// the sample comes from Page so that a failure surfaces here instead of ending an empty stream
		listed, _, err := FixedInvestmentLog.Page(map[string]interface{}{"limit": 1}, nil)
		if err.Errors != nil {
			return err
		}
		count := 0
		for _, sample := range listed {
			log, err := FixedInvestmentLog.Get(sample.Id, nil)
			if err.Errors != nil {
				return err
			}
			assert.Equal(t, sample.Id, log.Id)
			assert.NotEmpty(t, log.Investment.Id)
			count++
		}
		assert.Greater(t, count, 0)
		return Error.StarkErrors{}
	})
}

func TestFixedInvestmentLogGetInvalidId(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	Utils.RetryRead(t, func() Error.StarkErrors {
		// the error is returned when it is a timeout, so RetryRead can rerun; an assertion would end the test instead
		_, err := FixedInvestmentLog.Get("123", nil)
		if Utils.IsTimeout(err) {
			return err
		}
		assert.True(t, Utils.IsInputError(err), "expected an API input error, got %v", err.Errors)
		return Error.StarkErrors{}
	})
}
