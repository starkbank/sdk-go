package utils

import (
	"fmt"
	FixedInvestment "github.com/starkbank/sdk-go/starkbank/fixedinvestment"
	FixedInvestmentLog "github.com/starkbank/sdk-go/starkbank/fixedinvestment/log"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"strings"
	"testing"
	"time"
)

const MaxPolls = 24
const PollInterval = 5 * time.Second
const MaxReadAttempts = 3

var timeoutMarkers = []string{"Client.Timeout exceeded", "i/o timeout", "TLS handshake timeout"}
var finalStatuses = map[string]bool{"failed": true, "voided": true}

func NewFixedInvestment(amount int) FixedInvestment.FixedInvestment {
	return FixedInvestment.FixedInvestment{
		Amount: amount,
		Type:   "deposit",
		Tags:   []string{"go-sdk", "test"},
	}
}

func Withdrawal(id string, remainingAmount int) map[string]interface{} {
	return map[string]interface{}{"id": id, "amount": remainingAmount}
}

func Failure(code string, message string) Error.StarkErrors {
	return Error.StarkErrors{Errors: []Error.StarkError{{Code: code, Message: message}}}
}

func ReportErrors(t *testing.T, err Error.StarkErrors) bool {
	for _, e := range err.Errors {
		t.Errorf("code: %s, message: %s", e.Code, e.Message)
	}
	return err.Errors != nil
}

func IsInputError(err Error.StarkErrors) bool {
	// codes the core builds itself mean the API never answered: timeout, 500 or a body that is not an error list
	if err.Errors == nil {
		return false
	}
	for _, e := range err.Errors {
		if e.Code == "unknownError" || e.Code == "internalServerError" {
			return false
		}
	}
	return true
}

func IsTimeout(err Error.StarkErrors) bool {
	// core-go makes every call with an http.Client whose Timeout is starkbank.Timeout (15s) and turns any transport
	// failure into an "unknownError" carrying the net/http text. That deadline fires before the dialer's own 30s one,
	// so a connection that never opens and a server that never answers both end as "context deadline exceeded
	// (Client.Timeout exceeded ...)": the text cannot tell them apart, and "dial tcp ...: i/o timeout" or
	// "TLS handshake timeout" only show when the transport gives up first. Retrying either is safe because the
	// fixture only reruns reads; refused connections, DNS failures, 400 and 500 are not retried
	for _, e := range err.Errors {
		if e.Code != "unknownError" {
			continue
		}
		for _, marker := range timeoutMarkers {
			if strings.Contains(e.Message, marker) {
				return true
			}
		}
	}
	return false
}

func RetryRead(t *testing.T, read func() Error.StarkErrors) {
	// read-only tests have no side effects, so a timeout only means running them again; the read returns the API
	// error instead of asserting on it, so a timeout reaches this loop instead of failing the test.
	// Tests that create or patch never go through here, since repeating them could duplicate a write
	for attempt := 1; ; attempt++ {
		err := read()
		if err.Errors == nil {
			return
		}
		if attempt >= MaxReadAttempts || !IsTimeout(err) {
			ReportErrors(t, err)
			return
		}
		t.Logf("sandbox timeout, retrying (attempt %d of %d)", attempt, MaxReadAttempts)
	}
}

func WaitForStatus(
	id string,
	status string,
	fetch func(id string) (FixedInvestment.FixedInvestment, Error.StarkErrors),
	pollInterval time.Duration,
) (FixedInvestment.FixedInvestment, Error.StarkErrors) {
	// investments change status asynchronously, ~25s in sandbox for both "active" and "voided"; the limit counts
	// polls instead of wall-clock time so that one stalled connection does not use up the whole wait
	var investment FixedInvestment.FixedInvestment
	for poll := 0; poll < MaxPolls; poll++ {
		fetched, err := fetch(id)
		if err.Errors != nil && !IsTimeout(err) {
			return investment, err
		}
		if err.Errors == nil && fetched.Status == status {
			return fetched, err
		}
		if err.Errors == nil && finalStatuses[fetched.Status] {
			return investment, Failure(
				"unexpectedStatus",
				fmt.Sprintf("investment %s ended %s instead of %s", id, fetched.Status, status),
			)
		}
		time.Sleep(pollInterval)
	}
	return investment, Failure(
		"pollLimit",
		fmt.Sprintf("investment %s did not reach %s in %d polls", id, status, MaxPolls),
	)
}

func WaitForFixedInvestmentStatus(t *testing.T, id string, status string) (FixedInvestment.FixedInvestment, bool) {
	investment, err := WaitForStatus(id, status, getFixedInvestment, PollInterval)
	return investment, !ReportErrors(t, err)
}

func CreateActiveFixedInvestment(t *testing.T, amount int) (FixedInvestment.FixedInvestment, bool) {
	created, err := FixedInvestment.Create([]FixedInvestment.FixedInvestment{NewFixedInvestment(amount)}, nil)
	if ReportErrors(t, err) {
		return FixedInvestment.FixedInvestment{}, false
	}
	if len(created) != 1 {
		t.Errorf("expected 1 created investment, got %d", len(created))
		return FixedInvestment.FixedInvestment{}, false
	}
	t.Logf("created investment %s", created[0].Id)
	return WaitForFixedInvestmentStatus(t, created[0].Id, "active")
}

func WithdrawAll(t *testing.T, ids []string) {
	var withdrawals []map[string]interface{}
	for _, id := range ids {
		if _, ok := WaitForFixedInvestmentStatus(t, id, "active"); !ok {
			return
		}
		if ReportErrors(t, waitForWithdrawals(id)) {
			return
		}
		withdrawals = append(withdrawals, Withdrawal(id, 0))
	}
	if ReportErrors(t, patchFixedInvestments(withdrawals)) {
		return
	}
	t.Logf("withdrew everything from investments %v", ids)
}

func waitForWithdrawals(id string) Error.StarkErrors {
	for poll := 0; poll < MaxPolls; poll++ {
		pending, err := hasPendingWithdrawal(id)
		if err.Errors != nil && !IsTimeout(err) {
			return err
		}
		if err.Errors == nil && !pending {
			return Error.StarkErrors{}
		}
		time.Sleep(PollInterval)
	}
	return Failure(
		"pollLimit",
		fmt.Sprintf("investment %s still had a pending withdrawal after %d polls", id, MaxPolls),
	)
}

func hasPendingWithdrawal(id string) (bool, Error.StarkErrors) {
	// a withdrawal keeps the investment "active" while it is processed, and the API rejects a new withdrawal with
	// invalidRequest until it ends, so a pending one is a "withdrawing" log not yet matched by a "withdrawn" log;
	// logs are listed through Page so that a failure is returned instead of ending an empty stream
	params := map[string]interface{}{"investmentIds": []string{id}}
	pending := 0
	for {
		logs, cursor, err := FixedInvestmentLog.Page(params, nil)
		if err.Errors != nil {
			return false, err
		}
		for _, log := range logs {
			if log.Type == "withdrawing" {
				pending++
			}
			if log.Type == "withdrawn" {
				pending--
			}
		}
		if cursor == "" {
			return pending > 0, Error.StarkErrors{}
		}
		params["cursor"] = cursor
	}
}

func patchFixedInvestments(withdrawals []map[string]interface{}) Error.StarkErrors {
	_, err := FixedInvestment.Patch(withdrawals, nil)
	return err
}

func getFixedInvestment(id string) (FixedInvestment.FixedInvestment, Error.StarkErrors) {
	return FixedInvestment.Get(id, nil)
}

func QueryFixedInvestments(params map[string]interface{}) ([]FixedInvestment.FixedInvestment, Error.StarkErrors) {
	// the stream reports failures through its error channel, so they are collected and returned like Page does
	var investmentList []FixedInvestment.FixedInvestment
	var failure Error.StarkErrors
	investments, errorChannel := FixedInvestment.Query(params, nil)
	for investments != nil {
		select {
		case err, ok := <-errorChannel:
			if !ok {
				errorChannel = nil
				continue
			}
			failure.Errors = append(failure.Errors, err.Errors...)
		case investment, ok := <-investments:
			if !ok {
				investments = nil
				continue
			}
			investmentList = append(investmentList, investment)
		}
	}
	return investmentList, failure
}

func QueryFixedInvestmentLogs(params map[string]interface{}) ([]FixedInvestmentLog.Log, Error.StarkErrors) {
	var logList []FixedInvestmentLog.Log
	var failure Error.StarkErrors
	logs, errorChannel := FixedInvestmentLog.Query(params, nil)
	for logs != nil {
		select {
		case err, ok := <-errorChannel:
			if !ok {
				errorChannel = nil
				continue
			}
			failure.Errors = append(failure.Errors, err.Errors...)
		case log, ok := <-logs:
			if !ok {
				logs = nil
				continue
			}
			logList = append(logList, log)
		}
	}
	return logList, failure
}
