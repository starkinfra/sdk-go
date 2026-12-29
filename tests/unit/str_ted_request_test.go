package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrTedRequest "github.com/starkinfra/sdk-go/starkinfra/strtedrequest"
	StrTedRequestLog "github.com/starkinfra/sdk-go/starkinfra/strtedrequest/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const tedRequestFixture = "str-ted-request"

// parsed the way the SDK parses them, so both sides carry the same location value
var (
	tedCreated = mustParseTime("2022-01-01T00:00:00.000000+00:00")
	tedUpdated = mustParseTime("2022-01-01T00:00:02.000000+00:00")
)

// expectedTedRequest is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedTedRequest(status string, bacenId string, endToEndId string, updated time.Time) StrTedRequest.StrTedRequest {
	created := tedCreated
	return StrTedRequest.StrTedRequest{
		Amount:                150000,
		ExternalId:            "my-ted-1",
		SenderAccountNumber:   "765438",
		SenderBranchCode:      "1234",
		SenderAccountType:     "checking",
		SenderName:            "Jamie Lannister",
		SenderTaxId:           "012.345.678-90",
		ReceiverBankCode:      "60701190",
		ReceiverAccountNumber: "123456",
		ReceiverBranchCode:    "0001",
		ReceiverAccountType:   "checking",
		ReceiverName:          "Arya Stark",
		ReceiverTaxId:         "123.456.789-09",
		Description:           "Invoice 1234",
		Tags:                  []string{"invoice-1234"},
		Id:                    "5155165527080960",
		Status:                status,
		SenderBankCode:        "20018183",
		BacenId:               bacenId,
		EndToEndId:            endToEndId,
		Flow:                  "out",
		BankCode:              "20018183",
		Metadata:              map[string]interface{}{},
		Created:               &created,
		Updated:               &updated,
	}
}

func settledTedRequest() StrTedRequest.StrTedRequest {
	return expectedTedRequest("success", "20018183202201010000001", "STR20220101000000001", tedUpdated)
}

func newTedRequest() StrTedRequest.StrTedRequest {
	return StrTedRequest.StrTedRequest{
		Amount:                150000,
		ExternalId:            "my-ted-1",
		SenderAccountNumber:   "76543-8",
		SenderBranchCode:      "1234",
		SenderAccountType:     "checking",
		SenderName:            "Jamie Lannister",
		SenderTaxId:           "012.345.678-90",
		ReceiverBankCode:      "341",
		ReceiverAccountNumber: "12345-6",
		ReceiverBranchCode:    "0001",
		ReceiverAccountType:   "checking",
		ReceiverName:          "Arya Stark",
		ReceiverTaxId:         "123.456.789-09",
		Description:           "Invoice 1234",
		Tags:                  []string{"invoice-1234"},
	}
}

func TestStrTedRequestCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, tedRequestFixture, "POST /v2/str-ted-request")))

	created, err := StrTedRequest.Create([]StrTedRequest.StrTedRequest{newTedRequest()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-ted-request", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"requests": [{
		"amount": 150000,
		"externalId": "my-ted-1",
		"senderAccountNumber": "76543-8",
		"senderBranchCode": "1234",
		"senderAccountType": "checking",
		"senderName": "Jamie Lannister",
		"senderTaxId": "012.345.678-90",
		"receiverBankCode": "341",
		"receiverAccountNumber": "12345-6",
		"receiverBranchCode": "0001",
		"receiverAccountType": "checking",
		"receiverName": "Arya Stark",
		"receiverTaxId": "123.456.789-09",
		"description": "Invoice 1234",
		"tags": ["invoice-1234"]
	}]}`, fake.requests[0].Body)
	assert.Equal(t, []StrTedRequest.StrTedRequest{expectedTedRequest("created", "", "", tedCreated)}, created)
}

func TestStrTedRequestCreateSendsTwoRequestsInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	second := newTedRequest()
	second.ExternalId = "my-ted-2"

	_, err := StrTedRequest.Create([]StrTedRequest.StrTedRequest{newTedRequest(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"externalId"`))
	assert.Contains(t, fake.requests[0].Body, `"externalId":"my-ted-2"`)
}

func TestStrTedRequestCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, tedRequestFixture, "GET /v2/str-ted-request/:id")),
		ok(`{"requests": []}`),
	)
	user := exampleUser(t)
	read, err := StrTedRequest.Get("5155165527080960", user)
	require.Nil(t, err.Errors)

	_, err = StrTedRequest.Create([]StrTedRequest.StrTedRequest{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the zero metadata is dropped by omitempty and
	// created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{"requests": [{
		"amount": 150000,
		"bacenId": "20018183202201010000001",
		"bankCode": "20018183",
		"created": "2022-01-01",
		"description": "Invoice 1234",
		"endToEndId": "STR20220101000000001",
		"externalId": "my-ted-1",
		"flow": "out",
		"id": "5155165527080960",
		"receiverAccountNumber": "123456",
		"receiverAccountType": "checking",
		"receiverBankCode": "60701190",
		"receiverBranchCode": "0001",
		"receiverName": "Arya Stark",
		"receiverTaxId": "123.456.789-09",
		"senderAccountNumber": "765438",
		"senderAccountType": "checking",
		"senderBankCode": "20018183",
		"senderBranchCode": "1234",
		"senderName": "Jamie Lannister",
		"senderTaxId": "012.345.678-90",
		"status": "success",
		"tags": ["invoice-1234"],
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestStrTedRequestCreateRewritesRfc3339TextAndDropsZeroValues(t *testing.T) {
	fake := fakeApi(t, ok(`{"requests": []}`))
	entity := StrTedRequest.StrTedRequest{
		ExternalId:  "2022-01-01T00:00:00Z",
		Description: "2022-01-01T10:30:00-03:00",
		SenderName:  "Jamie Lannister",
	}

	_, err := StrTedRequest.Create([]StrTedRequest.StrTedRequest{entity}, exampleUser(t))

	require.Nil(t, err.Errors)
	// amount 0 is not sent (omitempty); midnight becomes the date; any other time keeps the local clock and gets a literal +00:00
	assert.JSONEq(t, `{"requests": [{
		"externalId": "2022-01-01",
		"description": "2022-01-01T10:30:00.000000+00:00",
		"senderName": "Jamie Lannister"
	}]}`, fake.requests[0].Body)
}

func TestStrTedRequestCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrTedRequest.Create([]StrTedRequest.StrTedRequest{newTedRequest()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrTedRequestCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrTedRequest.Create([]StrTedRequest.StrTedRequest{newTedRequest()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestStrTedRequestGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, tedRequestFixture, "GET /v2/str-ted-request/:id")))

	got, err := StrTedRequest.Get("5155165527080960", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-ted-request/5155165527080960", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, settledTedRequest(), got)
}

func TestStrTedRequestGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrTedRequest.Get("5155165527080960", user)
		assert.Equal(t, StrTedRequest.StrTedRequest{}, got)
		return codesOf(err)
	})
}

func TestStrTedRequestPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, tedRequestFixture, "GET /v2/str-ted-request")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrTedRequest.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "success"},
		"ids":         []string{"5155165527080960", "5718398139318272"},
		"endToEndIds": []string{"STR20220101000000001", "STR20220101000000002"},
		"externalIds": []string{"my-ted-1", "my-ted-2"},
		"tags":        []string{"invoice-1234", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-ted-request?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=STR20220101000000001%2CSTR20220101000000002&externalIds=my-ted-1%2Cmy-ted-2"+
		"&ids=5155165527080960%2C5718398139318272&limit=2&status=created%2Csuccess&tags=invoice-1234%2Cother",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrTedRequest.StrTedRequest{settledTedRequest()}, got)
}

func TestStrTedRequestPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "requests": []}`))

	got, cursor, err := StrTedRequest.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrTedRequestPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrTedRequest.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrTedRequestQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, tedRequestFixture, "GET /v2/str-ted-request")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrTedRequest.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-ted-request?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-ted-request?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrTedRequest.StrTedRequest{settledTedRequest(), settledTedRequest()}, got)
}

func TestStrTedRequestQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, tedRequestFixture, "GET /v2/str-ted-request")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrTedRequest.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"success"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-ted-request?limit=1&status=success", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrTedRequestQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrTedRequest.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedTedRequestLog() StrTedRequestLog.Log {
	return StrTedRequestLog.Log{
		Id:      "5718398139318272",
		Request: settledTedRequest(),
		Type:    "success",
		Errors:  []interface{}{},
		Created: &tedUpdated,
	}
}

func TestStrTedRequestLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, tedRequestFixture, "GET /v2/str-ted-request/log/:id")))

	got, err := StrTedRequestLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-ted-request/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedTedRequestLog(), got)
}

func TestStrTedRequestLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrTedRequestLog.Get("5718398139318272", user)
		assert.Equal(t, StrTedRequestLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrTedRequestLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, tedRequestFixture, "GET /v2/str-ted-request/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrTedRequestLog.Page(map[string]interface{}{
		"cursor":     "c0",
		"limit":      2,
		"after":      "2022-01-01",
		"before":     "2022-01-02",
		"types":      []string{"sent", "success"},
		"requestIds": []string{"5155165527080960", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-ted-request/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&requestIds=5155165527080960%2C5718398139318272&types=sent%2Csuccess", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrTedRequestLog.Log{expectedTedRequestLog()}, got)
}

func TestStrTedRequestLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrTedRequestLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrTedRequestLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, tedRequestFixture, "GET /v2/str-ted-request/log")))

	got, failures := drain(StrTedRequestLog.Query(map[string]interface{}{"requestIds": []string{"5155165527080960"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-ted-request/log?requestIds=5155165527080960", fake.requests[0].Url)
	assert.Equal(t, []StrTedRequestLog.Log{expectedTedRequestLog()}, got)
}

func TestStrTedRequestLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrTedRequestLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrTedRequestQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "requests": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrTedRequest.StrTedRequest, chan Error.StarkErrors) {
			return StrTedRequest.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrTedRequestLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "sent"}]}`,
		func(user project.Project) (chan StrTedRequestLog.Log, chan Error.StarkErrors) {
			return StrTedRequestLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "sent", got[0].Type)
}
