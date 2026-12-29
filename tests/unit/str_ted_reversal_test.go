package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrTedReversal "github.com/starkinfra/sdk-go/starkinfra/strtedreversal"
	StrTedReversalLog "github.com/starkinfra/sdk-go/starkinfra/strtedreversal/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const tedReversalFixture = "str-ted-reversal"

// expectedTedReversal is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedTedReversal(status string, bacenId string, returnId string, updated time.Time) StrTedReversal.StrTedReversal {
	created := tedCreated
	return StrTedReversal.StrTedReversal{
		Amount:           150000,
		ExternalId:       "my-reversal-1",
		EndToEndId:       "STR20220101000000009",
		Reason:           "invalidAccount",
		Description:      "Wrong account",
		Tags:             []string{},
		Id:               "6280549418565632",
		Status:           status,
		SenderBankCode:   "20018183",
		ReceiverBankCode: "60701190",
		BacenId:          bacenId,
		ReturnId:         returnId,
		Flow:             "out",
		BankCode:         "20018183",
		Created:          &created,
		Updated:          &updated,
	}
}

func settledTedReversal() StrTedReversal.StrTedReversal {
	return expectedTedReversal("success", "20018183202201010000002", "STR20220101000000002", tedUpdated)
}

func newTedReversal() StrTedReversal.StrTedReversal {
	return StrTedReversal.StrTedReversal{
		Amount:      150000,
		ExternalId:  "my-reversal-1",
		EndToEndId:  "STR20220101000000009",
		Reason:      "invalidAccount",
		Description: "Wrong account",
		Tags:        []string{"reversals"},
	}
}

func TestStrTedReversalCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, tedReversalFixture, "POST /v2/str-ted-reversal")))

	created, err := StrTedReversal.Create([]StrTedReversal.StrTedReversal{newTedReversal()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-ted-reversal", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"reversals": [{
		"amount": 150000,
		"externalId": "my-reversal-1",
		"endToEndId": "STR20220101000000009",
		"reason": "invalidAccount",
		"description": "Wrong account",
		"tags": ["reversals"]
	}]}`, fake.requests[0].Body)
	assert.Equal(t, []StrTedReversal.StrTedReversal{expectedTedReversal("created", "", "", tedCreated)}, created)
}

func TestStrTedReversalCreateSendsTwoRequestsInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"reversals": []}`))
	second := newTedReversal()
	second.ExternalId = "my-reversal-2"

	_, err := StrTedReversal.Create([]StrTedReversal.StrTedReversal{newTedReversal(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"externalId"`))
	assert.Contains(t, fake.requests[0].Body, `"externalId":"my-reversal-2"`)
}

func TestStrTedReversalCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, tedReversalFixture, "GET /v2/str-ted-reversal/:id")),
		ok(`{"reversals": []}`),
	)
	user := exampleUser(t)
	read, err := StrTedReversal.Get("6280549418565632", user)
	require.Nil(t, err.Errors)

	_, err = StrTedReversal.Create([]StrTedReversal.StrTedReversal{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the empty tags are dropped by omitempty and
	// created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{"reversals": [{
		"amount": 150000,
		"bacenId": "20018183202201010000002",
		"bankCode": "20018183",
		"created": "2022-01-01",
		"description": "Wrong account",
		"endToEndId": "STR20220101000000009",
		"externalId": "my-reversal-1",
		"flow": "out",
		"id": "6280549418565632",
		"reason": "invalidAccount",
		"receiverBankCode": "60701190",
		"returnId": "STR20220101000000002",
		"senderBankCode": "20018183",
		"status": "success",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestStrTedReversalCreateRewritesRfc3339TextAndDropsZeroValues(t *testing.T) {
	fake := fakeApi(t, ok(`{"reversals": []}`))
	entity := StrTedReversal.StrTedReversal{
		ExternalId:  "2022-01-01T00:00:00Z",
		Description: "2022-01-01T10:30:00-03:00",
		Reason:      "invalidAccount",
	}

	_, err := StrTedReversal.Create([]StrTedReversal.StrTedReversal{entity}, exampleUser(t))

	require.Nil(t, err.Errors)
	// amount 0 is not sent (omitempty); midnight becomes the date; any other time keeps the local clock and gets a literal +00:00
	assert.JSONEq(t, `{"reversals": [{
		"externalId": "2022-01-01",
		"description": "2022-01-01T10:30:00.000000+00:00",
		"reason": "invalidAccount"
	}]}`, fake.requests[0].Body)
}

func TestStrTedReversalCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrTedReversal.Create([]StrTedReversal.StrTedReversal{newTedReversal()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrTedReversalCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrTedReversal.Create([]StrTedReversal.StrTedReversal{newTedReversal()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestStrTedReversalGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, tedReversalFixture, "GET /v2/str-ted-reversal/:id")))

	got, err := StrTedReversal.Get("6280549418565632", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-ted-reversal/6280549418565632", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, settledTedReversal(), got)
}

func TestStrTedReversalGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrTedReversal.Get("6280549418565632", user)
		assert.Equal(t, StrTedReversal.StrTedReversal{}, got)
		return codesOf(err)
	})
}

func TestStrTedReversalPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, tedReversalFixture, "GET /v2/str-ted-reversal")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrTedReversal.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "success"},
		"ids":         []string{"6280549418565632", "5718398139318272"},
		"endToEndIds": []string{"STR20220101000000001", "STR20220101000000002"},
		"externalIds": []string{"my-reversal-1", "my-reversal-2"},
		"tags":        []string{"reversals", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-ted-reversal?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=STR20220101000000001%2CSTR20220101000000002&externalIds=my-reversal-1%2Cmy-reversal-2"+
		"&ids=6280549418565632%2C5718398139318272&limit=2&status=created%2Csuccess&tags=reversals%2Cother",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrTedReversal.StrTedReversal{settledTedReversal()}, got)
}

func TestStrTedReversalPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "reversals": []}`))

	got, cursor, err := StrTedReversal.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrTedReversalPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrTedReversal.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrTedReversalQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, tedReversalFixture, "GET /v2/str-ted-reversal")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrTedReversal.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-ted-reversal?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-ted-reversal?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrTedReversal.StrTedReversal{settledTedReversal(), settledTedReversal()}, got)
}

func TestStrTedReversalQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, tedReversalFixture, "GET /v2/str-ted-reversal")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrTedReversal.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"success"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-ted-reversal?limit=1&status=success", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrTedReversalQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrTedReversal.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedTedReversalLog() StrTedReversalLog.Log {
	return StrTedReversalLog.Log{
		Id:       "5718398139318272",
		Reversal: settledTedReversal(),
		Type:     "success",
		Errors:   []interface{}{},
		Created:  &tedUpdated,
	}
}

func TestStrTedReversalLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, tedReversalFixture, "GET /v2/str-ted-reversal/log/:id")))

	got, err := StrTedReversalLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-ted-reversal/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedTedReversalLog(), got)
}

func TestStrTedReversalLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrTedReversalLog.Get("5718398139318272", user)
		assert.Equal(t, StrTedReversalLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrTedReversalLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, tedReversalFixture, "GET /v2/str-ted-reversal/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrTedReversalLog.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"types":       []string{"sent", "success"},
		"reversalIds": []string{"6280549418565632", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-ted-reversal/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&reversalIds=6280549418565632%2C5718398139318272&types=sent%2Csuccess", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrTedReversalLog.Log{expectedTedReversalLog()}, got)
}

func TestStrTedReversalLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrTedReversalLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrTedReversalLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, tedReversalFixture, "GET /v2/str-ted-reversal/log")))

	got, failures := drain(StrTedReversalLog.Query(map[string]interface{}{"reversalIds": []string{"6280549418565632"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-ted-reversal/log?reversalIds=6280549418565632", fake.requests[0].Url)
	assert.Equal(t, []StrTedReversalLog.Log{expectedTedReversalLog()}, got)
}

func TestStrTedReversalLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrTedReversalLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrTedReversalQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "reversals": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrTedReversal.StrTedReversal, chan Error.StarkErrors) {
			return StrTedReversal.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrTedReversalLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "sent"}]}`,
		func(user project.Project) (chan StrTedReversalLog.Log, chan Error.StarkErrors) {
			return StrTedReversalLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "sent", got[0].Type)
}
