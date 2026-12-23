package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrExternalRequest "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest"
	StrExternalRequestLog "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const externalRequestFixture = "str-external-request"

// expectedExternalRequest is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedExternalRequest(status string, bacenId string, endToEndId string, updated time.Time) StrExternalRequest.StrExternalRequest {
	created := tedCreated
	return StrExternalRequest.StrExternalRequest{
		Amount:           500000,
		ExternalId:       "my-external-1",
		BankCode:         "20018183",
		AccountNumber:    "123456",
		BranchCode:       "0001",
		AccountType:      "checking",
		Name:             "Stark Bank S.A.",
		TaxId:            "20.018.183/0001-80",
		ReceiverBankCode: "60701190",
		EndToEndId:       endToEndId,
		Description:      "Treasury withdrawal",
		Tags:             []string{},
		Id:               "6613931466260480",
		Status:           status,
		SenderBankCode:   "20018183",
		BacenId:          bacenId,
		Flow:             "out",
		Created:          &created,
		Updated:          &updated,
	}
}

func settledExternalRequest() StrExternalRequest.StrExternalRequest {
	return expectedExternalRequest("success", "20018183202201010000004", "STR20220101000000004", tedUpdated)
}

func newExternalRequest() StrExternalRequest.StrExternalRequest {
	return StrExternalRequest.StrExternalRequest{
		Amount:        500000,
		ExternalId:    "my-external-1",
		BankCode:      "341",
		AccountNumber: "12345-6",
		BranchCode:    "0001",
		AccountType:   "checking",
		Name:          "Stark Bank S.A.",
		TaxId:         "20.018.183/0001-80",
		Description:   "Treasury withdrawal",
		Tags:          []string{"treasury"},
	}
}

func TestStrExternalRequestCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, externalRequestFixture, "POST /v2/str-external-request")))

	created, err := StrExternalRequest.Create([]StrExternalRequest.StrExternalRequest{newExternalRequest()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-external-request", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"requests": [{
		"amount": 500000,
		"externalId": "my-external-1",
		"bankCode": "341",
		"accountNumber": "12345-6",
		"branchCode": "0001",
		"accountType": "checking",
		"name": "Stark Bank S.A.",
		"taxId": "20.018.183/0001-80",
		"description": "Treasury withdrawal",
		"tags": ["treasury"]
	}]}`, fake.requests[0].Body)
	assert.Equal(t, []StrExternalRequest.StrExternalRequest{expectedExternalRequest("created", "", "", tedCreated)}, created)
}

func TestStrExternalRequestCreateSendsTwoRequestsInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	second := newExternalRequest()
	second.ExternalId = "my-external-2"

	_, err := StrExternalRequest.Create([]StrExternalRequest.StrExternalRequest{newExternalRequest(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"externalId"`))
	assert.Contains(t, fake.requests[0].Body, `"externalId":"my-external-2"`)
}

func TestStrExternalRequestCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, externalRequestFixture, "GET /v2/str-external-request/:id")),
		ok(`{"requests": []}`),
	)
	user := exampleUser(t)
	read, err := StrExternalRequest.Get("6613931466260480", user)
	require.Nil(t, err.Errors)

	_, err = StrExternalRequest.Create([]StrExternalRequest.StrExternalRequest{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the empty tags are dropped by omitempty and
	// created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{"requests": [{
		"accountNumber": "123456",
		"accountType": "checking",
		"amount": 500000,
		"bacenId": "20018183202201010000004",
		"bankCode": "20018183",
		"branchCode": "0001",
		"created": "2022-01-01",
		"description": "Treasury withdrawal",
		"endToEndId": "STR20220101000000004",
		"externalId": "my-external-1",
		"flow": "out",
		"id": "6613931466260480",
		"name": "Stark Bank S.A.",
		"receiverBankCode": "60701190",
		"senderBankCode": "20018183",
		"status": "success",
		"taxId": "20.018.183/0001-80",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestStrExternalRequestCreateRewritesRfc3339TextAndDropsZeroValues(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	entity := StrExternalRequest.StrExternalRequest{
		ExternalId:  "2022-01-01T00:00:00Z",
		Description: "2022-01-01T10:30:00-03:00",
		Name:        "Stark Bank S.A.",
	}

	_, err := StrExternalRequest.Create([]StrExternalRequest.StrExternalRequest{entity}, exampleUser(t))

	require.Nil(t, err.Errors)
	// amount 0 is not sent (omitempty); midnight becomes the date; any other time keeps the local clock and gets a literal +00:00
	assert.JSONEq(t, `{"requests": [{
		"externalId": "2022-01-01",
		"description": "2022-01-01T10:30:00.000000+00:00",
		"name": "Stark Bank S.A."
	}]}`, fake.requests[0].Body)
}

func TestStrExternalRequestCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrExternalRequest.Create([]StrExternalRequest.StrExternalRequest{newExternalRequest()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrExternalRequestCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrExternalRequest.Create([]StrExternalRequest.StrExternalRequest{newExternalRequest()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestStrExternalRequestGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, externalRequestFixture, "GET /v2/str-external-request/:id")))

	got, err := StrExternalRequest.Get("6613931466260480", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-external-request/6613931466260480", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, settledExternalRequest(), got)
}

func TestStrExternalRequestGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrExternalRequest.Get("6613931466260480", user)
		assert.Equal(t, StrExternalRequest.StrExternalRequest{}, got)
		return codesOf(err)
	})
}

func TestStrExternalRequestPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, externalRequestFixture, "GET /v2/str-external-request")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrExternalRequest.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "success"},
		"ids":         []string{"6613931466260480", "5718398139318272"},
		"endToEndIds": []string{"STR20220101000000001", "STR20220101000000002"},
		"externalIds": []string{"my-external-1", "my-external-2"},
		"tags":        []string{"treasury", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-external-request?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=STR20220101000000001%2CSTR20220101000000002&externalIds=my-external-1%2Cmy-external-2"+
		"&ids=6613931466260480%2C5718398139318272&limit=2&status=created%2Csuccess&tags=treasury%2Cother",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrExternalRequest.StrExternalRequest{settledExternalRequest()}, got)
}

func TestStrExternalRequestPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "requests": []}`))

	got, cursor, err := StrExternalRequest.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrExternalRequestPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrExternalRequest.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrExternalRequestQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, externalRequestFixture, "GET /v2/str-external-request")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrExternalRequest.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-external-request?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-external-request?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrExternalRequest.StrExternalRequest{settledExternalRequest(), settledExternalRequest()}, got)
}

func TestStrExternalRequestQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, externalRequestFixture, "GET /v2/str-external-request")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrExternalRequest.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"success"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-external-request?limit=1&status=success", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrExternalRequestQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrExternalRequest.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedExternalRequestLog() StrExternalRequestLog.Log {
	return StrExternalRequestLog.Log{
		Id:      "5718398139318272",
		Request: settledExternalRequest(),
		Type:    "success",
		Errors:  []interface{}{},
		Created: &tedUpdated,
	}
}

func TestStrExternalRequestLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, externalRequestFixture, "GET /v2/str-external-request/log/:id")))

	got, err := StrExternalRequestLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-external-request/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedExternalRequestLog(), got)
}

func TestStrExternalRequestLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrExternalRequestLog.Get("5718398139318272", user)
		assert.Equal(t, StrExternalRequestLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrExternalRequestLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, externalRequestFixture, "GET /v2/str-external-request/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrExternalRequestLog.Page(map[string]interface{}{
		"cursor":     "c0",
		"limit":      2,
		"after":      "2022-01-01",
		"before":     "2022-01-02",
		"types":      []string{"sent", "success"},
		"requestIds": []string{"6613931466260480", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-external-request/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&requestIds=6613931466260480%2C5718398139318272&types=sent%2Csuccess", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrExternalRequestLog.Log{expectedExternalRequestLog()}, got)
}

func TestStrExternalRequestLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrExternalRequestLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrExternalRequestLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, externalRequestFixture, "GET /v2/str-external-request/log")))

	got, failures := drain(StrExternalRequestLog.Query(map[string]interface{}{"requestIds": []string{"6613931466260480"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-external-request/log?requestIds=6613931466260480", fake.requests[0].Url)
	assert.Equal(t, []StrExternalRequestLog.Log{expectedExternalRequestLog()}, got)
}

func TestStrExternalRequestLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrExternalRequestLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrExternalRequestQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "requests": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrExternalRequest.StrExternalRequest, chan Error.StarkErrors) {
			return StrExternalRequest.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrExternalRequestLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "sent"}]}`,
		func(user project.Project) (chan StrExternalRequestLog.Log, chan Error.StarkErrors) {
			return StrExternalRequestLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "sent", got[0].Type)
}
