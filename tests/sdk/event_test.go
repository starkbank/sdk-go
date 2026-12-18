package sdk

import (
	"github.com/starkbank/sdk-go/starkbank"
	Event "github.com/starkbank/sdk-go/starkbank/event"
	Attempt "github.com/starkbank/sdk-go/starkbank/event/attempt"
	Utils "github.com/starkbank/sdk-go/tests/utils"
	"github.com/stretchr/testify/assert"
	"math/rand"
	"testing"
)

func TestEventGet(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	limit := 10
	var params = map[string]interface{}{}
	params["limit"] = limit
	
	var eventList []Event.Event

	events, errorChannel := Event.Query(params, nil)
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case event, ok := <-events:
			if !ok {
				break loop
			}
			eventList = append(eventList, event)
		}
	}

	event, err := Event.Get(eventList[rand.Intn(len(eventList))].Id, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}
	assert.NotNil(t, event)
}

func TestEventQuery(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	limit := 10
	var params = map[string]interface{}{}
	params["isDelivered"] = true
	params["limit"] = limit

	var eventList []Event.Event

	events, errorChannel := Event.Query(params, nil)
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case event, ok := <-events:
			if !ok {
				break loop
			}
			eventList = append(eventList, event)
		}
	}

	assert.Equal(t, limit, len(eventList))
}

func TestEventPage(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	var ids []string
	var params = map[string]interface{}{}
	params["limit"] = 4

	events, cursor, err := Event.Page(params, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}

	for _, event := range events {
		ids = append(ids, event.Id)
		assert.NotNil(t, event.Id)
		assert.NotNil(t, cursor)
	}
	assert.Len(t, ids, 4)
}

func TestEventDelete(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	limit := 10
	var params = map[string]interface{}{}
	params["limit"] = limit
	
	var eventList []Event.Event

	events, errorChannel := Event.Query(params, nil)
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case event, ok := <-events:
			if !ok {
				break loop
			}
			eventList = append(eventList, event)
		}
	}

	event, err := Event.Delete(eventList[rand.Intn(len(eventList))].Id, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}
	assert.NotNil(t, event.Id)
}

func TestEventUpdate(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	limit := 10
	var params = map[string]interface{}{}
	params["limit"] = limit
	
	var eventList []Event.Event

	events, errorChannel := Event.Query(params, nil)
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case event, ok := <-events:
			if !ok {
				break loop
			}
			eventList = append(eventList, event)
		}
	}

	patchData := map[string]interface{}{}
	patchData["isDelivered"] = true

	event, err := Event.Update(eventList[rand.Intn(len(eventList))].Id, patchData, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}

	assert.Equal(t, event.IsDelivered, true)
}

func TestEventAttemptQuery(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	limit := 10
	var params = map[string]interface{}{}
	params["limit"] = limit

	var attemptList []Attempt.Attempt

	attempts, errorChannel := Attempt.Query(params, nil)
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case attempt, ok := <-attempts:
			if !ok {
				break loop
			}
			attemptList = append(attemptList, attempt)
		}
	}

	assert.Equal(t, limit, len(attemptList))
}

func TestEventAttemptGet(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	limit := 10
	var params = map[string]interface{}{}
	params["limit"] = limit
	
	var attemptList []Attempt.Attempt

	attempts, errorChannel := Attempt.Query(params, nil)
	loop:
	for {
		select {
		case err := <-errorChannel:
			if err.Errors != nil {
				for _, e := range err.Errors {
					t.Errorf("code: %s, message: %s", e.Code, e.Message)
				}
			}
		case attempt, ok := <-attempts:
			if !ok {
				break loop
			}
			attemptList = append(attemptList, attempt)
		}
	}

	attempt, err := Attempt.Get(attemptList[rand.Intn(len(attemptList))].Id, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}

	assert.NotNil(t, attempt.Id)
}

func TestEventAttemptPage(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	var ids []string
	var params = map[string]interface{}{}
	params["limit"] = 4

	attempts, cursor, err := Attempt.Page(params, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}

	for _, attempt := range attempts {
		ids = append(ids, attempt.Id)
		assert.NotNil(t, attempt.Id)
		assert.NotNil(t, cursor)
	}
	assert.Len(t, ids, 4)
}

func TestEventRightParse(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	content := "{\"event\": {\"attempt\": 0, \"created\": \"2026-12-18T19:51:53.538191+00:00\", \"delivered\": null, \"deliveredTo\": [], \"dependencyId\": null, \"id\": \"4674945324417024\", \"log\": {\"authentication\": \"\", \"created\": \"2026-12-18T19:50:20.462731+00:00\", \"errors\": [], \"id\": \"5865910508191744\", \"invoice\": {\"amount\": 12591, \"brcode\": \"00020101021226890014br.gov.bcb.pix2567brcode-h.sandbox.starkinfra.com/v2/7162a22bb40142a8a2b7f96a889e0b735204000053039865802BR5925Empresa Mock 20018183 Ltd6009Sao Paulo62070503***6304D97C\", \"created\": \"2026-12-18T19:50:20.457191+00:00\", \"descriptions\": [], \"discountAmount\": 0, \"discounts\": [], \"displayDescription\": \"\", \"due\": \"2026-12-20T19:50:20.073155+00:00\", \"expiration\": 1, \"fee\": 0, \"fine\": 0.0, \"fineAmount\": 0, \"id\": \"4740010601349120\", \"interest\": 0.0, \"interestAmount\": 0, \"link\": \"https://starkv2.sandbox.starkbank.com/invoicelink/7162a22bb40142a8a2b7f96a889e0b73\", \"metadata\": {}, \"name\": \"Sim\", \"nominalAmount\": 12591, \"pdf\": \"https://sandbox.api.starkbank.com/v2/invoice/7162a22bb40142a8a2b7f96a889e0b73.pdf\", \"reversalDisplayDescription\": \"\", \"rules\": [], \"splits\": [], \"status\": \"created\", \"tags\": [], \"taxId\": \"883.444.530-97\", \"transactionIds\": [], \"updated\": \"2026-12-18T19:50:24.635742+00:00\"}, \"type\": \"created\"}, \"nextAttemptTime\": \"2026-12-18T19:51:53.538191+00:00\", \"subscription\": \"invoice\", \"workspaceId\": \"6341320293482496\"}}"
	validSignature := "MEUCIEswQEcczGFzK6GUYodbxPnI9/7NhTWNImlCzxw40b5TAiEA+6Qhkcd1JhSHMAaCSIdPRL6sUb7V1gu/Y1pwKzMus5A="

	parsed, err := Event.Parse(content, validSignature, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}
	assert.NotNil(t, parsed)
}

func TestEventWrongParse(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	content := "{\"event\": {\"attempt\": 0, \"created\": \"2026-12-18T19:51:53.538191+00:00\", \"delivered\": null, \"deliveredTo\": [], \"dependencyId\": null, \"id\": \"4674945324417024\", \"log\": {\"authentication\": \"\", \"created\": \"2026-12-18T19:50:20.462731+00:00\", \"errors\": [], \"id\": \"5865910508191744\", \"invoice\": {\"amount\": 12591, \"brcode\": \"00020101021226890014br.gov.bcb.pix2567brcode-h.sandbox.starkinfra.com/v2/7162a22bb40142a8a2b7f96a889e0b735204000053039865802BR5925Empresa Mock 20018183 Ltd6009Sao Paulo62070503***6304D97C\", \"created\": \"2026-12-18T19:50:20.457191+00:00\", \"descriptions\": [], \"discountAmount\": 0, \"discounts\": [], \"displayDescription\": \"\", \"due\": \"2026-12-20T19:50:20.073155+00:00\", \"expiration\": 1, \"fee\": 0, \"fine\": 0.0, \"fineAmount\": 0, \"id\": \"4740010601349120\", \"interest\": 0.0, \"interestAmount\": 0, \"link\": \"https://starkv2.sandbox.starkbank.com/invoicelink/7162a22bb40142a8a2b7f96a889e0b73\", \"metadata\": {}, \"name\": \"Sim\", \"nominalAmount\": 12591, \"pdf\": \"https://sandbox.api.starkbank.com/v2/invoice/7162a22bb40142a8a2b7f96a889e0b73.pdf\", \"reversalDisplayDescription\": \"\", \"rules\": [], \"splits\": [], \"status\": \"created\", \"tags\": [], \"taxId\": \"883.444.530-97\", \"transactionIds\": [], \"updated\": \"2026-12-18T19:50:24.635742+00:00\"}, \"type\": \"created\"}, \"nextAttemptTime\": \"2026-12-18T19:51:53.538191+00:00\", \"subscription\": \"invoice\", \"workspaceId\": \"6341320293482496\"}}"
	invalidSignature := "MEUCIQDOpo1j+V40DNZK2URL2786UQK/8mDXon9ayEd8U0/l7AIgYXtIZJBTs8zCRR3vmted6Ehz/qfw1GRut/eYyvf1yOk="

	_, err := Event.Parse(content, invalidSignature, nil)
	if err.Errors == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestEventMalFormedParse(t *testing.T) {

	starkbank.User = Utils.ExampleProject

	content := "{\"event\": {\"attempt\": 0, \"created\": \"2026-12-18T19:51:53.538191+00:00\", \"delivered\": null, \"deliveredTo\": [], \"dependencyId\": null, \"id\": \"4674945324417024\", \"log\": {\"authentication\": \"\", \"created\": \"2026-12-18T19:50:20.462731+00:00\", \"errors\": [], \"id\": \"5865910508191744\", \"invoice\": {\"amount\": 12591, \"brcode\": \"00020101021226890014br.gov.bcb.pix2567brcode-h.sandbox.starkinfra.com/v2/7162a22bb40142a8a2b7f96a889e0b735204000053039865802BR5925Empresa Mock 20018183 Ltd6009Sao Paulo62070503***6304D97C\", \"created\": \"2026-12-18T19:50:20.457191+00:00\", \"descriptions\": [], \"discountAmount\": 0, \"discounts\": [], \"displayDescription\": \"\", \"due\": \"2026-12-20T19:50:20.073155+00:00\", \"expiration\": 1, \"fee\": 0, \"fine\": 0.0, \"fineAmount\": 0, \"id\": \"4740010601349120\", \"interest\": 0.0, \"interestAmount\": 0, \"link\": \"https://starkv2.sandbox.starkbank.com/invoicelink/7162a22bb40142a8a2b7f96a889e0b73\", \"metadata\": {}, \"name\": \"Sim\", \"nominalAmount\": 12591, \"pdf\": \"https://sandbox.api.starkbank.com/v2/invoice/7162a22bb40142a8a2b7f96a889e0b73.pdf\", \"reversalDisplayDescription\": \"\", \"rules\": [], \"splits\": [], \"status\": \"created\", \"tags\": [], \"taxId\": \"883.444.530-97\", \"transactionIds\": [], \"updated\": \"2026-12-18T19:50:24.635742+00:00\"}, \"type\": \"created\"}, \"nextAttemptTime\": \"2026-12-18T19:51:53.538191+00:00\", \"subscription\": \"invoice\", \"workspaceId\": \"6341320293482496\"}}"
	malformedSignature := "something is definitely wrong"

	_, err := Event.Parse(content, malformedSignature, nil)
	if err.Errors == nil {
		t.Errorf("expected error, got nil")
	}
}
