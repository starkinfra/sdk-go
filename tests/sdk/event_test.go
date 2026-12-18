package sdk

import (
	"github.com/starkinfra/sdk-go/starkinfra"
	Event "github.com/starkinfra/sdk-go/starkinfra/event"
	Attempt "github.com/starkinfra/sdk-go/starkinfra/event/attempt"
	"github.com/starkinfra/sdk-go/tests/utils"
	"github.com/stretchr/testify/assert"
	"math/rand"
	"testing"
)

func TestEventQueryAndGet(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	limit := 10
	var paramsQuery = map[string]interface{}{}
	paramsQuery["limit"] = limit

	var eventList []Event.Event

	events, errorChannel := Event.Query(paramsQuery, nil)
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

	for _, event := range eventList {
		getEvent, err := Event.Get(event.Id, nil)
		if err.Errors != nil {
			for _, e := range err.Errors {
				t.Errorf("code: %s, message: %s", e.Code, e.Message)
			}
		}
		assert.NotNil(t, getEvent.Id)
	}
	assert.Equal(t, limit, len(eventList))
}

func TestEventQuery(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	limit := 10
	var params = map[string]interface{}{}
	params["limit"] = limit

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
			assert.NotNil(t, event.Id)
		}
	}
}

func TestEventPage(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	var params = map[string]interface{}{}
	params["limit"] = 2
	params["isDelivered"] = false

	events, _, err := Event.Page(params, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}

	for _, event := range events {
		assert.NotNil(t, event.Id)
	}
}

func TestEventDelete(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	limit := 10
	var paramsQuery = map[string]interface{}{}
	paramsQuery["limit"] = limit
	
	var eventList []Event.Event

	events, errorChannel := Event.Query(paramsQuery, nil)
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

	starkinfra.User = utils.ExampleProject

	limit := 10
	var paramsQuery = map[string]interface{}{}
	paramsQuery["limit"] = limit
	
	var eventList []Event.Event

	events, errorChannel := Event.Query(paramsQuery, nil)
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

	event, err := Event.Update(eventList[0].Id, true, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}

	assert.NotNil(t, event.Id)
}

func TestEventAttemptQuery(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	limit := 10
	var params = map[string]interface{}{}
	params["limit"] = limit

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
			assert.NotNil(t, attempt.Id)
		}
	}
}

func TestEventAttemptQueryAndGet(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	limit := 10
	var paramsQuery = map[string]interface{}{}
	paramsQuery["limit"] = limit
	
	var attemptList []Attempt.Attempt

	attempts, errorChannel := Attempt.Query(paramsQuery, nil)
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

	for _, attempt := range attemptList {
		getAttempt, err := Attempt.Get(attempt.Id, nil)
		if err.Errors != nil {
			for _, e := range err.Errors {
				t.Errorf("code: %s, message: %s", e.Code, e.Message)
			}
		}
		assert.NotNil(t, getAttempt.Id)
	}
	assert.Equal(t, limit, len(attemptList))
}

func TestEventAttemptPage(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	var params = map[string]interface{}{}
	params["limit"] = 2

	attempts, _, err := Attempt.Page(params, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}

	for _, attempt := range attempts {
		assert.NotNil(t, attempt.Id)
	}
}

func TestEventParse(t *testing.T) {

	starkinfra.User = utils.ExampleProject

	content := "{\"event\": {\"attempt\": 0, \"created\": \"2026-12-18T19:57:40.294792+00:00\", \"delivered\": null, \"deliveredTo\": [], \"dependencyId\": null, \"id\": \"5228530168758272\", \"log\": {\"created\": \"2026-12-18T19:57:38.282416+00:00\", \"errors\": [], \"id\": \"6633057161314304\", \"request\": {\"amount\": 10000, \"cashAmount\": 100, \"cashierBankCode\": \"32160637\", \"cashierType\": \"merchant\", \"created\": \"2026-12-18T19:57:38.247288+00:00\", \"description\": \"A Lannister always pays his debts\", \"disputeId\": \"\", \"endToEndId\": \"E321606372025121822467iUGqgo0011\", \"externalId\": \"\", \"fee\": 0, \"flow\": \"in\", \"id\": \"4963650352709632\", \"initiatorTaxId\": \"\", \"method\": \"manual\", \"priority\": \"high\", \"reason\": null, \"receiverAccountNumber\": \"00000\", \"receiverAccountType\": \"checking\", \"receiverBankCode\": \"32160637\", \"receiverBranchCode\": \"0001\", \"receiverKeyId\": \"\", \"receiverName\": \"Arya Stark\", \"receiverTaxId\": \"012.345.678-90\", \"reconciliationId\": \"\", \"requested\": \"\", \"senderAccountNumber\": \"00000\", \"senderAccountType\": \"checking\", \"senderBankCode\": \"32160637\", \"senderBranchCode\": \"0000\", \"senderName\": \"jamie Lannister\", \"senderTaxId\": \"114.126.049-23\", \"status\": \"processing\", \"tags\": [], \"updated\": \"2026-12-18T19:57:38.282444+00:00\"}, \"type\": \"processing\"}, \"nextAttemptTime\": \"2026-12-18T19:57:40.294792+00:00\", \"subscription\": \"pix-request.in\", \"workspaceId\": \"4828094443552768\"}}"
	signature := "MEQCIDtq/CWQ2krbcfXEGtUBxRFXYav7BrfirVKh7QXTQaHkAiByxS/LmHyLFHBDsmbFz+v6qbIZYgSAcCkrU4I/WYZ36g=="
	parsed, err := Event.Parse(content, signature, nil)
	if err.Errors != nil {
		for _, e := range err.Errors {
			t.Errorf("code: %s, message: %s", e.Code, e.Message)
		}
	}
	assert.NotNil(t, parsed)
}
