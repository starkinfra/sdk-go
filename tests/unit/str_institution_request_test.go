package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrInstitutionRequest "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest"
	StrInstitutionRequestLog "github.com/starkinfra/sdk-go/starkinfra/strinstitutionrequest/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const institutionRequestFixture = "str-institution-request"

// expectedInstitutionRequest is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedInstitutionRequest(status string, bacenId string, endToEndId string, updated time.Time) StrInstitutionRequest.StrInstitutionRequest {
	created := tedCreated
	return StrInstitutionRequest.StrInstitutionRequest{
		Amount:           2500000,
		ExternalId:       "my-institution-1",
		BankCode:         "20018183",
		Reason:           "settlementCorrection",
		ReconciliationId: "adj-0001",
		ReceiverBankCode: "60701190",
		EndToEndId:       endToEndId,
		Description:      "Settlement adjustment",
		Tags:             []string{},
		Id:               "5436617009618944",
		Status:           status,
		SenderBankCode:   "20018183",
		BacenId:          bacenId,
		Flow:             "out",
		Created:          &created,
		Updated:          &updated,
	}
}

func settledInstitutionRequest() StrInstitutionRequest.StrInstitutionRequest {
	return expectedInstitutionRequest("success", "20018183202201010000005", "STR20220101000000005", tedUpdated)
}

func newInstitutionRequest() StrInstitutionRequest.StrInstitutionRequest {
	return StrInstitutionRequest.StrInstitutionRequest{
		Amount:           2500000,
		ExternalId:       "my-institution-1",
		BankCode:         "341",
		Reason:           "settlementCorrection",
		ReconciliationId: "adj-0001",
		Description:      "Settlement adjustment",
		Tags:             []string{"settlement"},
	}
}

func TestStrInstitutionRequestCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, institutionRequestFixture, "POST /v2/str-institution-request")))

	created, err := StrInstitutionRequest.Create([]StrInstitutionRequest.StrInstitutionRequest{newInstitutionRequest()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution-request", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"requests": [{
		"amount": 2500000,
		"externalId": "my-institution-1",
		"bankCode": "341",
		"reason": "settlementCorrection",
		"reconciliationId": "adj-0001",
		"description": "Settlement adjustment",
		"tags": ["settlement"]
	}]}`, fake.requests[0].Body)
	assert.Equal(t, []StrInstitutionRequest.StrInstitutionRequest{expectedInstitutionRequest("created", "", "", tedCreated)}, created)
}

func TestStrInstitutionRequestCreateSendsTwoRequestsInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	second := newInstitutionRequest()
	second.ExternalId = "my-institution-2"

	_, err := StrInstitutionRequest.Create([]StrInstitutionRequest.StrInstitutionRequest{newInstitutionRequest(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"externalId"`))
	assert.Contains(t, fake.requests[0].Body, `"externalId":"my-institution-2"`)
}

func TestStrInstitutionRequestCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, institutionRequestFixture, "GET /v2/str-institution-request/:id")),
		ok(`{"requests": []}`),
	)
	user := exampleUser(t)
	read, err := StrInstitutionRequest.Get("5436617009618944", user)
	require.Nil(t, err.Errors)

	_, err = StrInstitutionRequest.Create([]StrInstitutionRequest.StrInstitutionRequest{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the empty tags are dropped by omitempty and
	// created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{"requests": [{
		"amount": 2500000,
		"bacenId": "20018183202201010000005",
		"bankCode": "20018183",
		"created": "2022-01-01",
		"description": "Settlement adjustment",
		"endToEndId": "STR20220101000000005",
		"externalId": "my-institution-1",
		"flow": "out",
		"id": "5436617009618944",
		"reason": "settlementCorrection",
		"receiverBankCode": "60701190",
		"reconciliationId": "adj-0001",
		"senderBankCode": "20018183",
		"status": "success",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestStrInstitutionRequestCreateRewritesRfc3339TextAndDropsZeroValues(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	entity := StrInstitutionRequest.StrInstitutionRequest{
		ExternalId:  "2022-01-01T00:00:00Z",
		Description: "2022-01-01T10:30:00-03:00",
		Reason:      "settlementCorrection",
	}

	_, err := StrInstitutionRequest.Create([]StrInstitutionRequest.StrInstitutionRequest{entity}, exampleUser(t))

	require.Nil(t, err.Errors)
	// amount 0 is not sent (omitempty); midnight becomes the date; any other time keeps the local clock and gets a literal +00:00
	assert.JSONEq(t, `{"requests": [{
		"externalId": "2022-01-01",
		"description": "2022-01-01T10:30:00.000000+00:00",
		"reason": "settlementCorrection"
	}]}`, fake.requests[0].Body)
}

func TestStrInstitutionRequestCreateFailuresAreNotInputErrors(t *testing.T) {
	cases := []struct {
		name     string
		response fakeResponse
		code     string
	}{
		{"500", status(500, "boom"), "internalServerError"},
		{"network failure", networkFailure(), "unknownError"},
		{"502", status(502, "bad gateway"), "unknownError"},
		{"503", status(503, "unavailable"), "unknownError"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := fakeApi(t, tc.response)

			created, err := StrInstitutionRequest.Create([]StrInstitutionRequest.StrInstitutionRequest{newInstitutionRequest()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrInstitutionRequestCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrInstitutionRequest.Create([]StrInstitutionRequest.StrInstitutionRequest{newInstitutionRequest()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestStrInstitutionRequestGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, institutionRequestFixture, "GET /v2/str-institution-request/:id")))

	got, err := StrInstitutionRequest.Get("5436617009618944", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution-request/5436617009618944", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, settledInstitutionRequest(), got)
}

func TestStrInstitutionRequestGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrInstitutionRequest.Get("5436617009618944", user)
		assert.Equal(t, StrInstitutionRequest.StrInstitutionRequest{}, got)
		return codesOf(err)
	})
}

func TestStrInstitutionRequestPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, institutionRequestFixture, "GET /v2/str-institution-request")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrInstitutionRequest.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "success"},
		"ids":         []string{"5436617009618944", "5718398139318272"},
		"endToEndIds": []string{"STR20220101000000001", "STR20220101000000002"},
		"externalIds": []string{"my-institution-1", "my-institution-2"},
		"tags":        []string{"settlement", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution-request?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=STR20220101000000001%2CSTR20220101000000002&externalIds=my-institution-1%2Cmy-institution-2"+
		"&ids=5436617009618944%2C5718398139318272&limit=2&status=created%2Csuccess&tags=settlement%2Cother",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrInstitutionRequest.StrInstitutionRequest{settledInstitutionRequest()}, got)
}

func TestStrInstitutionRequestPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "requests": []}`))

	got, cursor, err := StrInstitutionRequest.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrInstitutionRequestPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrInstitutionRequest.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrInstitutionRequestQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, institutionRequestFixture, "GET /v2/str-institution-request")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrInstitutionRequest.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-institution-request?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-institution-request?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrInstitutionRequest.StrInstitutionRequest{settledInstitutionRequest(), settledInstitutionRequest()}, got)
}

func TestStrInstitutionRequestQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, institutionRequestFixture, "GET /v2/str-institution-request")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrInstitutionRequest.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"success"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-institution-request?limit=1&status=success", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrInstitutionRequestQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInstitutionRequest.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedInstitutionRequestLog() StrInstitutionRequestLog.Log {
	return StrInstitutionRequestLog.Log{
		Id:      "5718398139318272",
		Request: settledInstitutionRequest(),
		Type:    "success",
		Errors:  []interface{}{},
		Created: &tedUpdated,
	}
}

func TestStrInstitutionRequestLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, institutionRequestFixture, "GET /v2/str-institution-request/log/:id")))

	got, err := StrInstitutionRequestLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution-request/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedInstitutionRequestLog(), got)
}

func TestStrInstitutionRequestLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrInstitutionRequestLog.Get("5718398139318272", user)
		assert.Equal(t, StrInstitutionRequestLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrInstitutionRequestLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, institutionRequestFixture, "GET /v2/str-institution-request/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrInstitutionRequestLog.Page(map[string]interface{}{
		"cursor":     "c0",
		"limit":      2,
		"after":      "2022-01-01",
		"before":     "2022-01-02",
		"types":      []string{"sent", "success"},
		"requestIds": []string{"5436617009618944", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-institution-request/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&requestIds=5436617009618944%2C5718398139318272&types=sent%2Csuccess", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrInstitutionRequestLog.Log{expectedInstitutionRequestLog()}, got)
}

func TestStrInstitutionRequestLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrInstitutionRequestLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrInstitutionRequestLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, institutionRequestFixture, "GET /v2/str-institution-request/log")))

	got, failures := drain(StrInstitutionRequestLog.Query(map[string]interface{}{"requestIds": []string{"5436617009618944"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-institution-request/log?requestIds=5436617009618944", fake.requests[0].Url)
	assert.Equal(t, []StrInstitutionRequestLog.Log{expectedInstitutionRequestLog()}, got)
}

func TestStrInstitutionRequestLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInstitutionRequestLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrInstitutionRequestQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "requests": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrInstitutionRequest.StrInstitutionRequest, chan Error.StarkErrors) {
			return StrInstitutionRequest.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrInstitutionRequestLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "sent"}]}`,
		func(user project.Project) (chan StrInstitutionRequestLog.Log, chan Error.StarkErrors) {
			return StrInstitutionRequestLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "sent", got[0].Type)
}
