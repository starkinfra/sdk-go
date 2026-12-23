package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrJudicialRequest "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest"
	StrJudicialRequestLog "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const judicialRequestFixture = "str-judicial-request"

// expectedJudicialRequest is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedJudicialRequest(status string, bacenId string, endToEndId string, updated time.Time) StrJudicialRequest.StrJudicialRequest {
	created := tedCreated
	return StrJudicialRequest.StrJudicialRequest{
		Amount:              3200000,
		ExternalId:          "my-judicial-1",
		BankCode:            "20018183",
		ReconciliationId:    "0001234567890",
		SenderName:          "Jamie Lannister",
		SenderTaxId:         "012.345.678-90",
		SenderAccountNumber: "765438",
		SenderBranchCode:    "1234",
		SenderAccountType:   "checking",
		ReceiverBankCode:    "00000000",
		EndToEndId:          endToEndId,
		Description:         "Court order 0001234",
		Tags:                []string{},
		Id:                  "4520103478542336",
		Status:              status,
		SenderBankCode:      "20018183",
		BacenId:             bacenId,
		Flow:                "out",
		Created:             &created,
		Updated:             &updated,
	}
}

func settledJudicialRequest() StrJudicialRequest.StrJudicialRequest {
	return expectedJudicialRequest("success", "20018183202201010000006", "STR20220101000000006", tedUpdated)
}

func newJudicialRequest() StrJudicialRequest.StrJudicialRequest {
	return StrJudicialRequest.StrJudicialRequest{
		Amount:              3200000,
		ExternalId:          "my-judicial-1",
		ReconciliationId:    "0001234567890",
		SenderName:          "Jamie Lannister",
		SenderTaxId:         "012.345.678-90",
		ReceiverBankCode:    "00000000",
		SenderAccountNumber: "76543-8",
		SenderBranchCode:    "1234",
		SenderAccountType:   "checking",
		Description:         "Court order 0001234",
		Tags:                []string{"court-order"},
	}
}

func TestStrJudicialRequestCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, judicialRequestFixture, "POST /v2/str-judicial-request")))

	created, err := StrJudicialRequest.Create([]StrJudicialRequest.StrJudicialRequest{newJudicialRequest()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-judicial-request", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"requests": [{
		"amount": 3200000,
		"externalId": "my-judicial-1",
		"reconciliationId": "0001234567890",
		"senderName": "Jamie Lannister",
		"senderTaxId": "012.345.678-90",
		"receiverBankCode": "00000000",
		"senderAccountNumber": "76543-8",
		"senderBranchCode": "1234",
		"senderAccountType": "checking",
		"description": "Court order 0001234",
		"tags": ["court-order"]
	}]}`, fake.requests[0].Body)
	assert.Equal(t, []StrJudicialRequest.StrJudicialRequest{expectedJudicialRequest("created", "", "", tedCreated)}, created)
}

func TestStrJudicialRequestCreateSendsTwoRequestsInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	second := newJudicialRequest()
	second.ExternalId = "my-judicial-2"

	_, err := StrJudicialRequest.Create([]StrJudicialRequest.StrJudicialRequest{newJudicialRequest(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"externalId"`))
	assert.Contains(t, fake.requests[0].Body, `"externalId":"my-judicial-2"`)
}

func TestStrJudicialRequestCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, judicialRequestFixture, "GET /v2/str-judicial-request/:id")),
		ok(`{"requests": []}`),
	)
	user := exampleUser(t)
	read, err := StrJudicialRequest.Get("4520103478542336", user)
	require.Nil(t, err.Errors)

	_, err = StrJudicialRequest.Create([]StrJudicialRequest.StrJudicialRequest{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the empty tags are dropped by omitempty and
	// created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{"requests": [{
		"amount": 3200000,
		"bacenId": "20018183202201010000006",
		"bankCode": "20018183",
		"created": "2022-01-01",
		"description": "Court order 0001234",
		"endToEndId": "STR20220101000000006",
		"externalId": "my-judicial-1",
		"flow": "out",
		"id": "4520103478542336",
		"receiverBankCode": "00000000",
		"reconciliationId": "0001234567890",
		"senderAccountNumber": "765438",
		"senderAccountType": "checking",
		"senderBankCode": "20018183",
		"senderBranchCode": "1234",
		"senderName": "Jamie Lannister",
		"senderTaxId": "012.345.678-90",
		"status": "success",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestStrJudicialRequestCreateRewritesRfc3339TextAndDropsZeroValues(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	entity := StrJudicialRequest.StrJudicialRequest{
		ExternalId:  "2022-01-01T00:00:00Z",
		Description: "2022-01-01T10:30:00-03:00",
		SenderName:  "Jamie Lannister",
	}

	_, err := StrJudicialRequest.Create([]StrJudicialRequest.StrJudicialRequest{entity}, exampleUser(t))

	require.Nil(t, err.Errors)
	// amount 0 is not sent (omitempty); midnight becomes the date; any other time keeps the local clock and gets a literal +00:00
	assert.JSONEq(t, `{"requests": [{
		"externalId": "2022-01-01",
		"description": "2022-01-01T10:30:00.000000+00:00",
		"senderName": "Jamie Lannister"
	}]}`, fake.requests[0].Body)
}

func TestStrJudicialRequestCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrJudicialRequest.Create([]StrJudicialRequest.StrJudicialRequest{newJudicialRequest()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrJudicialRequestCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrJudicialRequest.Create([]StrJudicialRequest.StrJudicialRequest{newJudicialRequest()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestStrJudicialRequestGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, judicialRequestFixture, "GET /v2/str-judicial-request/:id")))

	got, err := StrJudicialRequest.Get("4520103478542336", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-judicial-request/4520103478542336", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, settledJudicialRequest(), got)
}

func TestStrJudicialRequestGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrJudicialRequest.Get("4520103478542336", user)
		assert.Equal(t, StrJudicialRequest.StrJudicialRequest{}, got)
		return codesOf(err)
	})
}

func TestStrJudicialRequestPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, judicialRequestFixture, "GET /v2/str-judicial-request")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrJudicialRequest.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "success"},
		"ids":         []string{"4520103478542336", "5718398139318272"},
		"endToEndIds": []string{"STR20220101000000001", "STR20220101000000002"},
		"externalIds": []string{"my-judicial-1", "my-judicial-2"},
		"tags":        []string{"court-order", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-judicial-request?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=STR20220101000000001%2CSTR20220101000000002&externalIds=my-judicial-1%2Cmy-judicial-2"+
		"&ids=4520103478542336%2C5718398139318272&limit=2&status=created%2Csuccess&tags=court-order%2Cother",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrJudicialRequest.StrJudicialRequest{settledJudicialRequest()}, got)
}

func TestStrJudicialRequestPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "requests": []}`))

	got, cursor, err := StrJudicialRequest.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrJudicialRequestPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrJudicialRequest.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrJudicialRequestQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, judicialRequestFixture, "GET /v2/str-judicial-request")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrJudicialRequest.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-judicial-request?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-judicial-request?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrJudicialRequest.StrJudicialRequest{settledJudicialRequest(), settledJudicialRequest()}, got)
}

func TestStrJudicialRequestQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, judicialRequestFixture, "GET /v2/str-judicial-request")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrJudicialRequest.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"success"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-judicial-request?limit=1&status=success", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrJudicialRequestQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrJudicialRequest.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedJudicialRequestLog() StrJudicialRequestLog.Log {
	return StrJudicialRequestLog.Log{
		Id:      "5718398139318272",
		Request: settledJudicialRequest(),
		Type:    "success",
		Errors:  []interface{}{},
		Created: &tedUpdated,
	}
}

func TestStrJudicialRequestLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, judicialRequestFixture, "GET /v2/str-judicial-request/log/:id")))

	got, err := StrJudicialRequestLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-judicial-request/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedJudicialRequestLog(), got)
}

func TestStrJudicialRequestLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrJudicialRequestLog.Get("5718398139318272", user)
		assert.Equal(t, StrJudicialRequestLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrJudicialRequestLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, judicialRequestFixture, "GET /v2/str-judicial-request/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrJudicialRequestLog.Page(map[string]interface{}{
		"cursor":     "c0",
		"limit":      2,
		"after":      "2022-01-01",
		"before":     "2022-01-02",
		"types":      []string{"sent", "success"},
		"requestIds": []string{"4520103478542336", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-judicial-request/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&requestIds=4520103478542336%2C5718398139318272&types=sent%2Csuccess", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrJudicialRequestLog.Log{expectedJudicialRequestLog()}, got)
}

func TestStrJudicialRequestLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrJudicialRequestLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrJudicialRequestLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, judicialRequestFixture, "GET /v2/str-judicial-request/log")))

	got, failures := drain(StrJudicialRequestLog.Query(map[string]interface{}{"requestIds": []string{"4520103478542336"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-judicial-request/log?requestIds=4520103478542336", fake.requests[0].Url)
	assert.Equal(t, []StrJudicialRequestLog.Log{expectedJudicialRequestLog()}, got)
}

func TestStrJudicialRequestLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrJudicialRequestLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrJudicialRequestQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "requests": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrJudicialRequest.StrJudicialRequest, chan Error.StarkErrors) {
			return StrJudicialRequest.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrJudicialRequestLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "sent"}]}`,
		func(user project.Project) (chan StrJudicialRequestLog.Log, chan Error.StarkErrors) {
			return StrJudicialRequestLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "sent", got[0].Type)
}
