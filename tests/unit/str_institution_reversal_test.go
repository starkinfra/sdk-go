package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrInstitutionReversal "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal"
	StrInstitutionReversalLog "github.com/starkinfra/sdk-go/starkinfra/strinstitutionreversal/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const institutionReversalFixture = "str-institution-reversal"

// expectedInstitutionReversal is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedInstitutionReversal(status string, bacenId string, returnId string, updated time.Time) StrInstitutionReversal.StrInstitutionReversal {
	created := tedCreated
	return StrInstitutionReversal.StrInstitutionReversal{
		Amount:           1000000,
		ExternalId:       "my-institution-reversal-1",
		BankCode:         "20018183",
		Reason:           "duplicatedAmount",
		ReceiverBankCode: "60746948",
		EndToEndId:       "STR20220101000000011",
		Description:      "Duplicated transfer",
		Tags:             []string{},
		Id:               "4876913460117504",
		Status:           status,
		SenderBankCode:   "20018183",
		BacenId:          bacenId,
		ReturnId:         returnId,
		Flow:             "out",
		Created:          &created,
		Updated:          &updated,
	}
}

func settledInstitutionReversal() StrInstitutionReversal.StrInstitutionReversal {
	return expectedInstitutionReversal("success", "20018183202201010000011", "STR20220101000000012", tedUpdated)
}

func newInstitutionReversal() StrInstitutionReversal.StrInstitutionReversal {
	return StrInstitutionReversal.StrInstitutionReversal{
		Amount:      1000000,
		ExternalId:  "my-institution-reversal-1",
		EndToEndId:  "STR20220101000000011",
		Reason:      "duplicatedAmount",
		Description: "Duplicated transfer",
		Tags:        []string{"reversals"},
	}
}

func TestStrInstitutionReversalCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, institutionReversalFixture, "POST /v2/str-institution-reversal")))

	created, err := StrInstitutionReversal.Create([]StrInstitutionReversal.StrInstitutionReversal{newInstitutionReversal()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution-reversal", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"reversals": [{
		"amount": 1000000,
		"externalId": "my-institution-reversal-1",
		"endToEndId": "STR20220101000000011",
		"reason": "duplicatedAmount",
		"description": "Duplicated transfer",
		"tags": ["reversals"]
	}]}`, fake.requests[0].Body)
	assert.Equal(t, []StrInstitutionReversal.StrInstitutionReversal{expectedInstitutionReversal("created", "", "", tedCreated)}, created)
}

func TestStrInstitutionReversalCreateSendsTwoRequestsInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"reversals": []}`))
	second := newInstitutionReversal()
	second.ExternalId = "my-institution-reversal-2"

	_, err := StrInstitutionReversal.Create([]StrInstitutionReversal.StrInstitutionReversal{newInstitutionReversal(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"externalId"`))
	assert.Contains(t, fake.requests[0].Body, `"externalId":"my-institution-reversal-2"`)
}

func TestStrInstitutionReversalCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, institutionReversalFixture, "GET /v2/str-institution-reversal/:id")),
		ok(`{"reversals": []}`),
	)
	user := exampleUser(t)
	read, err := StrInstitutionReversal.Get("4876913460117504", user)
	require.Nil(t, err.Errors)

	_, err = StrInstitutionReversal.Create([]StrInstitutionReversal.StrInstitutionReversal{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the empty tags are dropped by omitempty and
	// created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{"reversals": [{
		"amount": 1000000,
		"bacenId": "20018183202201010000011",
		"bankCode": "20018183",
		"created": "2022-01-01",
		"description": "Duplicated transfer",
		"endToEndId": "STR20220101000000011",
		"externalId": "my-institution-reversal-1",
		"flow": "out",
		"id": "4876913460117504",
		"reason": "duplicatedAmount",
		"receiverBankCode": "60746948",
		"returnId": "STR20220101000000012",
		"senderBankCode": "20018183",
		"status": "success",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestStrInstitutionReversalCreateRewritesRfc3339TextAndDropsZeroValues(t *testing.T) {
	fake := fakeApi(t, ok(`{"reversals": []}`))
	entity := StrInstitutionReversal.StrInstitutionReversal{
		ExternalId:  "2022-01-01T00:00:00Z",
		Description: "2022-01-01T10:30:00-03:00",
		Reason:      "duplicatedAmount",
	}

	_, err := StrInstitutionReversal.Create([]StrInstitutionReversal.StrInstitutionReversal{entity}, exampleUser(t))

	require.Nil(t, err.Errors)
	// amount 0 is not sent (omitempty); midnight becomes the date; any other time keeps the local clock and gets a literal +00:00
	assert.JSONEq(t, `{"reversals": [{
		"externalId": "2022-01-01",
		"description": "2022-01-01T10:30:00.000000+00:00",
		"reason": "duplicatedAmount"
	}]}`, fake.requests[0].Body)
}

func TestStrInstitutionReversalCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrInstitutionReversal.Create([]StrInstitutionReversal.StrInstitutionReversal{newInstitutionReversal()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrInstitutionReversalCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrInstitutionReversal.Create([]StrInstitutionReversal.StrInstitutionReversal{newInstitutionReversal()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestStrInstitutionReversalGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, institutionReversalFixture, "GET /v2/str-institution-reversal/:id")))

	got, err := StrInstitutionReversal.Get("4876913460117504", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution-reversal/4876913460117504", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, settledInstitutionReversal(), got)
}

func TestStrInstitutionReversalGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrInstitutionReversal.Get("4876913460117504", user)
		assert.Equal(t, StrInstitutionReversal.StrInstitutionReversal{}, got)
		return codesOf(err)
	})
}

func TestStrInstitutionReversalPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, institutionReversalFixture, "GET /v2/str-institution-reversal")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrInstitutionReversal.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "success"},
		"ids":         []string{"4876913460117504", "6052271184347136"},
		"endToEndIds": []string{"STR20220101000000001", "STR20220101000000002"},
		"externalIds": []string{"my-institution-reversal-1", "my-institution-reversal-2"},
		"tags":        []string{"reversals", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution-reversal?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=STR20220101000000001%2CSTR20220101000000002&externalIds=my-institution-reversal-1%2Cmy-institution-reversal-2"+
		"&ids=4876913460117504%2C6052271184347136&limit=2&status=created%2Csuccess&tags=reversals%2Cother",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrInstitutionReversal.StrInstitutionReversal{settledInstitutionReversal()}, got)
}

func TestStrInstitutionReversalPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "reversals": []}`))

	got, cursor, err := StrInstitutionReversal.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrInstitutionReversalPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrInstitutionReversal.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrInstitutionReversalQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, institutionReversalFixture, "GET /v2/str-institution-reversal")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrInstitutionReversal.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-institution-reversal?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-institution-reversal?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrInstitutionReversal.StrInstitutionReversal{settledInstitutionReversal(), settledInstitutionReversal()}, got)
}

func TestStrInstitutionReversalQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, institutionReversalFixture, "GET /v2/str-institution-reversal")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrInstitutionReversal.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"success"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-institution-reversal?limit=1&status=success", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrInstitutionReversalQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInstitutionReversal.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedInstitutionReversalLog() StrInstitutionReversalLog.Log {
	return StrInstitutionReversalLog.Log{
		Id:       "6052271184347136",
		Reversal: settledInstitutionReversal(),
		Type:     "success",
		Errors:   []interface{}{},
		Created:  &tedUpdated,
	}
}

func TestStrInstitutionReversalLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, institutionReversalFixture, "GET /v2/str-institution-reversal/log/:id")))

	got, err := StrInstitutionReversalLog.Get("6052271184347136", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution-reversal/log/6052271184347136", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedInstitutionReversalLog(), got)
}

func TestStrInstitutionReversalLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrInstitutionReversalLog.Get("6052271184347136", user)
		assert.Equal(t, StrInstitutionReversalLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrInstitutionReversalLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, institutionReversalFixture, "GET /v2/str-institution-reversal/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrInstitutionReversalLog.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"types":       []string{"sent", "success"},
		"reversalIds": []string{"4876913460117504", "6052271184347136"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-institution-reversal/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&reversalIds=4876913460117504%2C6052271184347136&types=sent%2Csuccess", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrInstitutionReversalLog.Log{expectedInstitutionReversalLog()}, got)
}

func TestStrInstitutionReversalLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrInstitutionReversalLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrInstitutionReversalLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, institutionReversalFixture, "GET /v2/str-institution-reversal/log")))

	got, failures := drain(StrInstitutionReversalLog.Query(map[string]interface{}{"reversalIds": []string{"4876913460117504"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-institution-reversal/log?reversalIds=4876913460117504", fake.requests[0].Url)
	assert.Equal(t, []StrInstitutionReversalLog.Log{expectedInstitutionReversalLog()}, got)
}

func TestStrInstitutionReversalLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInstitutionReversalLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrInstitutionReversalQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "reversals": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrInstitutionReversal.StrInstitutionReversal, chan Error.StarkErrors) {
			return StrInstitutionReversal.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrInstitutionReversalLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "sent"}]}`,
		func(user project.Project) (chan StrInstitutionReversalLog.Log, chan Error.StarkErrors) {
			return StrInstitutionReversalLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "sent", got[0].Type)
}
