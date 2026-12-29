package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	BacenUserPermissionHolmes "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes"
	BacenUserPermissionHolmesLog "github.com/starkinfra/sdk-go/starkinfra/bacenuserpermissionholmes/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const holmesFixture = "bacen-user-permission-holmes"

const holmesUrl = baseUrl + "bacen-user-permission-holmes"

// expectedHolmes is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedHolmes(status string, result string, permissions []map[string]interface{}, updated time.Time) BacenUserPermissionHolmes.BacenUserPermissionHolmes {
	created := tedCreated
	return BacenUserPermissionHolmes.BacenUserPermissionHolmes{
		TaxId:       "012.345.678-90",
		Tags:        []string{},
		Id:          "5203062548709376",
		BankCode:    "20018183",
		Status:      status,
		Result:      result,
		Permissions: permissions,
		Created:     &created,
		Updated:     &updated,
	}
}

func solvedHolmes() BacenUserPermissionHolmes.BacenUserPermissionHolmes {
	return expectedHolmes("solved", "found", []map[string]interface{}{
		{"type": "account", "result": "allowed"},
		{"type": "representative", "result": "notAllowed"},
	}, tedUpdated)
}

func newHolmes() BacenUserPermissionHolmes.BacenUserPermissionHolmes {
	return BacenUserPermissionHolmes.BacenUserPermissionHolmes{
		TaxId: "012.345.678-90",
		Tags:  []string{"permission-holmes-test-1"},
	}
}

func TestBacenUserPermissionHolmesCreateSendsTheEnvelopeAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, holmesFixture, "POST /v2/bacen-user-permission-holmes")))

	created, err := BacenUserPermissionHolmes.Create([]BacenUserPermissionHolmes.BacenUserPermissionHolmes{newHolmes()}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, holmesUrl, fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.JSONEq(t, `{"holmes": [{"taxId": "012.345.678-90", "tags": ["permission-holmes-test-1"]}]}`, fake.requests[0].Body)
	assert.Equal(t, []BacenUserPermissionHolmes.BacenUserPermissionHolmes{
		expectedHolmes("created", "", []map[string]interface{}{}, tedCreated),
	}, created)
}

func TestBacenUserPermissionHolmesCreateSendsTwoQueriesInOneEnvelope(t *testing.T) {
	fake := fakeApi(t, ok(`{"holmes": []}`))
	second := newHolmes()
	second.TaxId = "012.345.678-91"

	_, err := BacenUserPermissionHolmes.Create([]BacenUserPermissionHolmes.BacenUserPermissionHolmes{newHolmes(), second}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 2, strings.Count(fake.requests[0].Body, `"taxId"`))
	assert.Contains(t, fake.requests[0].Body, `"taxId":"012.345.678-91"`)
}

func TestBacenUserPermissionHolmesCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes/:id")),
		ok(`{"holmes": []}`),
	)
	user := exampleUser(t)
	read, err := BacenUserPermissionHolmes.Get("5203062548709376", user)
	require.Nil(t, err.Errors)

	_, err = BacenUserPermissionHolmes.Create([]BacenUserPermissionHolmes.BacenUserPermissionHolmes{read}, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the empty tags are dropped by omitempty, created (midnight)
	// is rewritten to the date alone and the keys of the nested permissions stay as they are
	assert.JSONEq(t, `{"holmes": [{
		"bankCode": "20018183",
		"created": "2022-01-01",
		"id": "5203062548709376",
		"permissions": [{"result": "allowed", "type": "account"}, {"result": "notAllowed", "type": "representative"}],
		"result": "found",
		"status": "solved",
		"taxId": "012.345.678-90",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}]}`, fake.requests[1].Body)
}

func TestBacenUserPermissionHolmesCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := BacenUserPermissionHolmes.Create([]BacenUserPermissionHolmes.BacenUserPermissionHolmes{newHolmes()}, exampleUser(t))

			assert.Nil(t, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestBacenUserPermissionHolmesCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := BacenUserPermissionHolmes.Create([]BacenUserPermissionHolmes.BacenUserPermissionHolmes{newHolmes()}, user)
		assert.Nil(t, created)
		return codesOf(err)
	})
}

func TestBacenUserPermissionHolmesGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes/:id")))

	got, err := BacenUserPermissionHolmes.Get("5203062548709376", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, holmesUrl+"/5203062548709376", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, solvedHolmes(), got)
	assert.NotEqual(t, got.Created, got.Updated)
}

func TestBacenUserPermissionHolmesGetParsesTheTagsTheFixtureLeavesEmpty(t *testing.T) {
	body := fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes/:id")
	filled := strings.Replace(body, `"tags": []`, `"tags": ["onboarding-check-0001", "other"]`, 1)
	require.NotEqual(t, body, filled)
	fakeApi(t, ok(filled))

	got, err := BacenUserPermissionHolmes.Get("5203062548709376", exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, []string{"onboarding-check-0001", "other"}, got.Tags)
}

func TestBacenUserPermissionHolmesCreateParsesTheAnswerTheFixtureLeavesEmpty(t *testing.T) {
	body := fixture(t, holmesFixture, "POST /v2/bacen-user-permission-holmes")
	filled := strings.Replace(body, `"permissions": []`, `"permissions": [{"type": "account", "result": "allowed"}]`, 1)
	filled = strings.Replace(filled, `"result": ""`, `"result": "notFound"`, 1)
	filled = strings.Replace(filled, `"tags": []`, `"tags": ["onboarding-check-0001"]`, 1)
	require.NotEqual(t, body, filled)
	fakeApi(t, ok(filled))

	created, err := BacenUserPermissionHolmes.Create([]BacenUserPermissionHolmes.BacenUserPermissionHolmes{newHolmes()}, exampleUser(t))

	require.Nil(t, err.Errors)
	require.Len(t, created, 1)
	assert.Equal(t, "notFound", created[0].Result)
	assert.Equal(t, []map[string]interface{}{{"type": "account", "result": "allowed"}}, created[0].Permissions)
	assert.Equal(t, []string{"onboarding-check-0001"}, created[0].Tags)
}

func TestBacenUserPermissionHolmesGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := BacenUserPermissionHolmes.Get("5203062548709376", user)
		assert.Equal(t, BacenUserPermissionHolmes.BacenUserPermissionHolmes{}, got)
		return codesOf(err)
	})
}

func TestBacenUserPermissionHolmesPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := BacenUserPermissionHolmes.Page(map[string]interface{}{
		"cursor": "c0",
		"limit":  2,
		"after":  "2022-01-01",
		"before": "2022-01-02",
		"status": []string{"created", "solved"},
		"ids":    []string{"5203062548709376", "5718398139318272"},
		"tags":   []string{"onboarding-check-0001", "other"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, holmesUrl+"?after=2022-01-01&before=2022-01-02&cursor=c0&ids=5203062548709376%2C5718398139318272"+
		"&limit=2&status=created%2Csolved&tags=onboarding-check-0001%2Cother", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []BacenUserPermissionHolmes.BacenUserPermissionHolmes{solvedHolmes()}, got)
}

func TestBacenUserPermissionHolmesPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "holmes": []}`))

	got, cursor, err := BacenUserPermissionHolmes.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestBacenUserPermissionHolmesPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := BacenUserPermissionHolmes.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestBacenUserPermissionHolmesQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(BacenUserPermissionHolmes.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, holmesUrl+"?", fake.requests[0].Url)
	assert.Equal(t, holmesUrl+"?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []BacenUserPermissionHolmes.BacenUserPermissionHolmes{solvedHolmes(), solvedHolmes()}, got)
}

func TestBacenUserPermissionHolmesQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(BacenUserPermissionHolmes.Query(map[string]interface{}{
		"limit": 1,
		"tags":  []string{"onboarding-check-0001"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, holmesUrl+"?limit=1&tags=onboarding-check-0001", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestBacenUserPermissionHolmesQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(BacenUserPermissionHolmes.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestBacenUserPermissionHolmesQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "holmes": [{"id": "1", "tags": "x"}, {"id": "2", "tags": ["a"]}]}`,
		func(user project.Project) (chan BacenUserPermissionHolmes.BacenUserPermissionHolmes, chan Error.StarkErrors) {
			return BacenUserPermissionHolmes.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, []string{"a"}, got[0].Tags)
}

func expectedHolmesLog() BacenUserPermissionHolmesLog.Log {
	return BacenUserPermissionHolmesLog.Log{
		Id:      "5718398139318272",
		Holmes:  solvedHolmes(),
		Type:    "solved",
		Errors:  []interface{}{},
		Created: &tedUpdated,
	}
}

func TestBacenUserPermissionHolmesLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes/log/:id")))

	got, err := BacenUserPermissionHolmesLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, holmesUrl+"/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedHolmesLog(), got)
}

func TestBacenUserPermissionHolmesLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := BacenUserPermissionHolmesLog.Get("5718398139318272", user)
		assert.Equal(t, BacenUserPermissionHolmesLog.Log{}, got)
		return codesOf(err)
	})
}

func TestBacenUserPermissionHolmesLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := BacenUserPermissionHolmesLog.Page(map[string]interface{}{
		"cursor":    "c0",
		"limit":     2,
		"after":     "2022-01-01",
		"before":    "2022-01-02",
		"types":     []string{"solving", "solved"},
		"holmesIds": []string{"5203062548709376", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, holmesUrl+"/log?after=2022-01-01&before=2022-01-02&cursor=c0&holmesIds=5203062548709376%2C5718398139318272"+
		"&limit=2&types=solving%2Csolved", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []BacenUserPermissionHolmesLog.Log{expectedHolmesLog()}, got)
}

func TestBacenUserPermissionHolmesLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := BacenUserPermissionHolmesLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestBacenUserPermissionHolmesLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, holmesFixture, "GET /v2/bacen-user-permission-holmes/log")))

	got, failures := drain(BacenUserPermissionHolmesLog.Query(map[string]interface{}{"holmesIds": []string{"5203062548709376"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, holmesUrl+"/log?holmesIds=5203062548709376", fake.requests[0].Url)
	assert.Equal(t, []BacenUserPermissionHolmesLog.Log{expectedHolmesLog()}, got)
}

func TestBacenUserPermissionHolmesLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(BacenUserPermissionHolmesLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestBacenUserPermissionHolmesLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "solving"}]}`,
		func(user project.Project) (chan BacenUserPermissionHolmesLog.Log, chan Error.StarkErrors) {
			return BacenUserPermissionHolmesLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "solving", got[0].Type)
}
