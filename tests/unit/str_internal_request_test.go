package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrInternalRequest "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest"
	StrInternalRequestLog "github.com/starkinfra/sdk-go/starkinfra/strinternalrequest/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const internalRequestFixture = "str-internal-request"

// expectedInternalRequest is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedInternalRequest(status string, bacenId string, endToEndId string, updated time.Time) StrInternalRequest.StrInternalRequest {
	created := tedCreated
	return StrInternalRequest.StrInternalRequest{
		Amount:              1000000,
		ExternalId:          "my-internal-1",
		BankCode:            "20018183",
		SenderAccountType:   "settlement",
		ReceiverAccountType: "instant",
		EndToEndId:          endToEndId,
		Description:         "Fund instant account",
		Tags:                []string{},
		Id:                  "4786893418053632",
		Status:              status,
		BacenId:             bacenId,
		Flow:                "out",
		Created:             &created,
		Updated:             &updated,
	}
}

func settledInternalRequest() StrInternalRequest.StrInternalRequest {
	return expectedInternalRequest("success", "20018183202201010000003", "STR20220101000000003", tedUpdated)
}

func newInternalRequest() StrInternalRequest.StrInternalRequest {
	return StrInternalRequest.StrInternalRequest{
		Amount:              1000000,
		ExternalId:          "my-internal-1",
		SenderAccountType:   "settlement",
		ReceiverAccountType: "instant",
		Description:         "Fund instant account",
		Tags:                []string{"treasury"},
	}
}

func TestStrInternalRequestCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, internalRequestFixture, "POST /v2/str-internal-request")))

	created, err := StrInternalRequest.Create([]StrInternalRequest.StrInternalRequest{newInternalRequest()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-internal-request", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"requests": [{
		"amount": 1000000,
		"externalId": "my-internal-1",
		"senderAccountType": "settlement",
		"receiverAccountType": "instant",
		"description": "Fund instant account",
		"tags": ["treasury"]
	}]}`, fake.requests[0].Body)
	assert.Equal(t, []StrInternalRequest.StrInternalRequest{expectedInternalRequest("created", "", "", tedCreated)}, created)
}

func TestStrInternalRequestCreateSendsTwoRequestsInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	second := newInternalRequest()
	second.ExternalId = "my-internal-2"

	_, err := StrInternalRequest.Create([]StrInternalRequest.StrInternalRequest{newInternalRequest(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"externalId"`))
	assert.Contains(t, fake.requests[0].Body, `"externalId":"my-internal-2"`)
}

func TestStrInternalRequestCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, internalRequestFixture, "GET /v2/str-internal-request/:id")),
		ok(`{"requests": []}`),
	)
	user := exampleUser(t)
	read, err := StrInternalRequest.Get("4786893418053632", user)
	require.Nil(t, err.Errors)

	_, err = StrInternalRequest.Create([]StrInternalRequest.StrInternalRequest{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the empty tags are dropped by omitempty and
	// created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{"requests": [{
		"amount": 1000000,
		"bacenId": "20018183202201010000003",
		"bankCode": "20018183",
		"created": "2022-01-01",
		"description": "Fund instant account",
		"endToEndId": "STR20220101000000003",
		"externalId": "my-internal-1",
		"flow": "out",
		"id": "4786893418053632",
		"receiverAccountType": "instant",
		"senderAccountType": "settlement",
		"status": "success",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestStrInternalRequestCreateRewritesRfc3339TextAndDropsZeroValues(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	entity := StrInternalRequest.StrInternalRequest{
		ExternalId:        "2022-01-01T00:00:00Z",
		Description:       "2022-01-01T10:30:00-03:00",
		SenderAccountType: "settlement",
	}

	_, err := StrInternalRequest.Create([]StrInternalRequest.StrInternalRequest{entity}, exampleUser(t))

	require.Nil(t, err.Errors)
	// amount 0 is not sent (omitempty); midnight becomes the date; any other time keeps the local clock and gets a literal +00:00
	assert.JSONEq(t, `{"requests": [{
		"externalId": "2022-01-01",
		"description": "2022-01-01T10:30:00.000000+00:00",
		"senderAccountType": "settlement"
	}]}`, fake.requests[0].Body)
}

func TestStrInternalRequestCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrInternalRequest.Create([]StrInternalRequest.StrInternalRequest{newInternalRequest()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrInternalRequestCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrInternalRequest.Create([]StrInternalRequest.StrInternalRequest{newInternalRequest()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestStrInternalRequestGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, internalRequestFixture, "GET /v2/str-internal-request/:id")))

	got, err := StrInternalRequest.Get("4786893418053632", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-internal-request/4786893418053632", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, settledInternalRequest(), got)
}

func TestStrInternalRequestGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrInternalRequest.Get("4786893418053632", user)
		assert.Equal(t, StrInternalRequest.StrInternalRequest{}, got)
		return codesOf(err)
	})
}

func TestStrInternalRequestPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, internalRequestFixture, "GET /v2/str-internal-request")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrInternalRequest.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "success"},
		"ids":         []string{"4786893418053632", "5718398139318272"},
		"endToEndIds": []string{"STR20220101000000001", "STR20220101000000002"},
		"externalIds": []string{"my-internal-1", "my-internal-2"},
		"tags":        []string{"treasury", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-internal-request?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=STR20220101000000001%2CSTR20220101000000002&externalIds=my-internal-1%2Cmy-internal-2"+
		"&ids=4786893418053632%2C5718398139318272&limit=2&status=created%2Csuccess&tags=treasury%2Cother",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrInternalRequest.StrInternalRequest{settledInternalRequest()}, got)
}

func TestStrInternalRequestPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "requests": []}`))

	got, cursor, err := StrInternalRequest.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrInternalRequestPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrInternalRequest.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrInternalRequestQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, internalRequestFixture, "GET /v2/str-internal-request")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrInternalRequest.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-internal-request?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-internal-request?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrInternalRequest.StrInternalRequest{settledInternalRequest(), settledInternalRequest()}, got)
}

func TestStrInternalRequestQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, internalRequestFixture, "GET /v2/str-internal-request")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrInternalRequest.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"success"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-internal-request?limit=1&status=success", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrInternalRequestQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInternalRequest.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedInternalRequestLog() StrInternalRequestLog.Log {
	return StrInternalRequestLog.Log{
		Id:      "5718398139318272",
		Request: settledInternalRequest(),
		Type:    "success",
		Errors:  []interface{}{},
		Created: &tedUpdated,
	}
}

func TestStrInternalRequestLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, internalRequestFixture, "GET /v2/str-internal-request/log/:id")))

	got, err := StrInternalRequestLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-internal-request/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedInternalRequestLog(), got)
}

func TestStrInternalRequestLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrInternalRequestLog.Get("5718398139318272", user)
		assert.Equal(t, StrInternalRequestLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrInternalRequestLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, internalRequestFixture, "GET /v2/str-internal-request/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrInternalRequestLog.Page(map[string]interface{}{
		"cursor":     "c0",
		"limit":      2,
		"after":      "2022-01-01",
		"before":     "2022-01-02",
		"types":      []string{"sent", "success"},
		"requestIds": []string{"4786893418053632", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-internal-request/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&requestIds=4786893418053632%2C5718398139318272&types=sent%2Csuccess", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrInternalRequestLog.Log{expectedInternalRequestLog()}, got)
}

func TestStrInternalRequestLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrInternalRequestLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrInternalRequestLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, internalRequestFixture, "GET /v2/str-internal-request/log")))

	got, failures := drain(StrInternalRequestLog.Query(map[string]interface{}{"requestIds": []string{"4786893418053632"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-internal-request/log?requestIds=4786893418053632", fake.requests[0].Url)
	assert.Equal(t, []StrInternalRequestLog.Log{expectedInternalRequestLog()}, got)
}

func TestStrInternalRequestLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInternalRequestLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrInternalRequestQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "requests": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrInternalRequest.StrInternalRequest, chan Error.StarkErrors) {
			return StrInternalRequest.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrInternalRequestLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "sent"}]}`,
		func(user project.Project) (chan StrInternalRequestLog.Log, chan Error.StarkErrors) {
			return StrInternalRequestLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "sent", got[0].Type)
}
