package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrBacenPayment "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment"
	StrBacenPaymentLog "github.com/starkinfra/sdk-go/starkinfra/strbacenpayment/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const bacenPaymentFixture = "str-bacen-payment"

// expectedBacenPayment is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedBacenPayment(status string, bacenId string, endToEndId string, updated time.Time) StrBacenPayment.StrBacenPayment {
	created := tedCreated
	return StrBacenPayment.StrBacenPayment{
		Amount:             12050,
		OriginalEndToEndId: "SLB20220101000000007",
		ExternalId:         "my-bacen-payment-1",
		Description:        "STR fee",
		Tags:               []string{},
		Id:                 "6755684520968192",
		BacenId:            bacenId,
		EndToEndId:         endToEndId,
		Status:             status,
		Created:            &created,
		Updated:            &updated,
	}
}

func settledBacenPayment() StrBacenPayment.StrBacenPayment {
	return expectedBacenPayment("success", "20018183202201010000008", "STR20220101000000008", tedUpdated)
}

func newBacenPayment() StrBacenPayment.StrBacenPayment {
	return StrBacenPayment.StrBacenPayment{
		Amount:             12050,
		OriginalEndToEndId: "SLB20220101000000007",
		ExternalId:         "my-bacen-payment-1",
		Description:        "STR fee",
		Tags:               []string{"fees"},
	}
}

func TestStrBacenPaymentCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, bacenPaymentFixture, "POST /v2/str-bacen-payment")))

	created, err := StrBacenPayment.Create([]StrBacenPayment.StrBacenPayment{newBacenPayment()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-bacen-payment", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"payments": [{
		"amount": 12050,
		"originalEndToEndId": "SLB20220101000000007",
		"externalId": "my-bacen-payment-1",
		"description": "STR fee",
		"tags": ["fees"]
	}]}`, fake.requests[0].Body)
	assert.Equal(t, []StrBacenPayment.StrBacenPayment{expectedBacenPayment("created", "", "", tedCreated)}, created)
}

func TestStrBacenPaymentCreateSendsTwoPaymentsInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"payments": []}`))
	second := newBacenPayment()
	second.ExternalId = "my-bacen-payment-2"

	_, err := StrBacenPayment.Create([]StrBacenPayment.StrBacenPayment{newBacenPayment(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"externalId"`))
	assert.Contains(t, fake.requests[0].Body, `"externalId":"my-bacen-payment-2"`)
}

func TestStrBacenPaymentCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, bacenPaymentFixture, "GET /v2/str-bacen-payment/:id")),
		ok(`{"payments": []}`),
	)
	user := exampleUser(t)
	read, err := StrBacenPayment.Get("6755684520968192", user)
	require.Nil(t, err.Errors)

	_, err = StrBacenPayment.Create([]StrBacenPayment.StrBacenPayment{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the empty tags are dropped by omitempty and
	// created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{"payments": [{
		"amount": 12050,
		"bacenId": "20018183202201010000008",
		"created": "2022-01-01",
		"description": "STR fee",
		"endToEndId": "STR20220101000000008",
		"externalId": "my-bacen-payment-1",
		"id": "6755684520968192",
		"originalEndToEndId": "SLB20220101000000007",
		"status": "success",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestStrBacenPaymentCreateRewritesRfc3339TextAndDropsZeroValues(t *testing.T) {
	fake := fakeApi(t, ok(`{"payments": []}`))
	entity := StrBacenPayment.StrBacenPayment{
		ExternalId:         "2022-01-01T00:00:00Z",
		Description:        "2022-01-01T10:30:00-03:00",
		OriginalEndToEndId: "2022-01-01T00:00:00Z",
	}

	_, err := StrBacenPayment.Create([]StrBacenPayment.StrBacenPayment{entity}, exampleUser(t))

	require.Nil(t, err.Errors)
	// amount 0 is not sent (omitempty); midnight becomes the date; any other time keeps the local clock and gets a literal +00:00
	assert.JSONEq(t, `{"payments": [{
		"externalId": "2022-01-01",
		"description": "2022-01-01T10:30:00.000000+00:00",
		"originalEndToEndId": "2022-01-01"
	}]}`, fake.requests[0].Body)
}

func TestStrBacenPaymentCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrBacenPayment.Create([]StrBacenPayment.StrBacenPayment{newBacenPayment()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrBacenPaymentCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrBacenPayment.Create([]StrBacenPayment.StrBacenPayment{newBacenPayment()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestStrBacenPaymentGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, bacenPaymentFixture, "GET /v2/str-bacen-payment/:id")))

	got, err := StrBacenPayment.Get("6755684520968192", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-bacen-payment/6755684520968192", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, settledBacenPayment(), got)
}

func TestStrBacenPaymentGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrBacenPayment.Get("6755684520968192", user)
		assert.Equal(t, StrBacenPayment.StrBacenPayment{}, got)
		return codesOf(err)
	})
}

func TestStrBacenPaymentPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, bacenPaymentFixture, "GET /v2/str-bacen-payment")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrBacenPayment.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "success"},
		"ids":         []string{"6755684520968192", "5718398139318272"},
		"endToEndIds": []string{"STR20220101000000008", "STR20220101000000009"},
		"externalIds": []string{"my-bacen-payment-1", "my-bacen-payment-2"},
		"tags":        []string{"fees", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-bacen-payment?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=STR20220101000000008%2CSTR20220101000000009&externalIds=my-bacen-payment-1%2Cmy-bacen-payment-2"+
		"&ids=6755684520968192%2C5718398139318272&limit=2&status=created%2Csuccess&tags=fees%2Cother",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrBacenPayment.StrBacenPayment{settledBacenPayment()}, got)
}

func TestStrBacenPaymentPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "payments": []}`))

	got, cursor, err := StrBacenPayment.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrBacenPaymentPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrBacenPayment.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrBacenPaymentQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, bacenPaymentFixture, "GET /v2/str-bacen-payment")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrBacenPayment.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-bacen-payment?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-bacen-payment?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrBacenPayment.StrBacenPayment{settledBacenPayment(), settledBacenPayment()}, got)
}

func TestStrBacenPaymentQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, bacenPaymentFixture, "GET /v2/str-bacen-payment")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrBacenPayment.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"success"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-bacen-payment?limit=1&status=success", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrBacenPaymentQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrBacenPayment.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedBacenPaymentLog() StrBacenPaymentLog.Log {
	return StrBacenPaymentLog.Log{
		Id:      "5718398139318272",
		Payment: settledBacenPayment(),
		Type:    "success",
		Errors:  []interface{}{},
		Created: &tedUpdated,
	}
}

func TestStrBacenPaymentLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, bacenPaymentFixture, "GET /v2/str-bacen-payment/log/:id")))

	got, err := StrBacenPaymentLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-bacen-payment/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedBacenPaymentLog(), got)
}

func TestStrBacenPaymentLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrBacenPaymentLog.Get("5718398139318272", user)
		assert.Equal(t, StrBacenPaymentLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrBacenPaymentLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, bacenPaymentFixture, "GET /v2/str-bacen-payment/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrBacenPaymentLog.Page(map[string]interface{}{
		"cursor":     "c0",
		"limit":      2,
		"after":      "2022-01-01",
		"before":     "2022-01-02",
		"types":      []string{"sent", "success"},
		"paymentIds": []string{"6755684520968192", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-bacen-payment/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&paymentIds=6755684520968192%2C5718398139318272&types=sent%2Csuccess", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrBacenPaymentLog.Log{expectedBacenPaymentLog()}, got)
}

func TestStrBacenPaymentLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrBacenPaymentLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrBacenPaymentLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, bacenPaymentFixture, "GET /v2/str-bacen-payment/log")))

	got, failures := drain(StrBacenPaymentLog.Query(map[string]interface{}{"paymentIds": []string{"6755684520968192"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-bacen-payment/log?paymentIds=6755684520968192", fake.requests[0].Url)
	assert.Equal(t, []StrBacenPaymentLog.Log{expectedBacenPaymentLog()}, got)
}

func TestStrBacenPaymentLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrBacenPaymentLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrBacenPaymentQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "payments": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrBacenPayment.StrBacenPayment, chan Error.StarkErrors) {
			return StrBacenPayment.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrBacenPaymentLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "sent"}]}`,
		func(user project.Project) (chan StrBacenPaymentLog.Log, chan Error.StarkErrors) {
			return StrBacenPaymentLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "sent", got[0].Type)
}
