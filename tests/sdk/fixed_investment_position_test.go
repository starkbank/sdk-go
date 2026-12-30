package sdk

import (
	"github.com/starkbank/sdk-go/starkbank"
	FixedInvestment "github.com/starkbank/sdk-go/starkbank/fixedinvestment"
	Position "github.com/starkbank/sdk-go/starkbank/fixedinvestment/position"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func assertFixedInvestmentPosition(t *testing.T, after string, before string) {
	Utils.RetryRead(t, func() Error.StarkErrors {
		position, err := FixedInvestment.Position(map[string]interface{}{"after": after, "before": before}, nil)
		if err.Errors != nil {
			return err
		}
		amounts := []int{
			position.InitialNominalAmount,
			position.DepositedAmount,
			position.WithdrawnAmount,
			position.YieldAmount,
			position.FinalNominalAmount,
			position.IrPreview,
			position.RegressiveAndFeePreview,
		}
		for _, amount := range amounts {
			assert.GreaterOrEqual(t, amount, 0)
		}
		t.Logf("%+v", position)
		return err
	})
}

func TestFixedInvestmentPosition(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	now := time.Now()
	assertFixedInvestmentPosition(t, now.AddDate(0, 0, -30).Format("2006-01-02"), now.Format("2006-01-02"))
}

func TestFixedInvestmentPositionWithYearWindow(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	now := time.Now()
	assertFixedInvestmentPosition(t, now.AddDate(-1, 0, 0).Format("2006-01-02"), now.Format("2006-01-02"))
}

func TestFixedInvestmentPositionRequiresDates(t *testing.T) {

	// every case fails before any request, so no user and no network are needed
	cases := []map[string]interface{}{
		nil,
		{},
		{"after": "2026-11-01"},
		{"before": "2026-11-30"},
		{"after": "", "before": "2026-11-30"},
		{"after": "2026-11-01", "before": ""},
		{"after": time.Now(), "before": "2026-11-30"},
	}
	for _, params := range cases {
		position, err := FixedInvestment.Position(params, nil)
		assert.NotNil(t, err.Errors, "params %v", params)
		assert.Equal(t, Position.Position{}, position)
	}
}
