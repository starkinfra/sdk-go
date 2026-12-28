package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrInternalRequestScheduler "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler"
	StrInternalRequestSchedulerLog "github.com/starkinfra/sdk-go/starkinfra/strinternalrequestscheduler/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const schedulerFixture = "str-internal-request-scheduler"

const schedulerUrl = baseUrl + "str-internal-request-scheduler"

// expectedScheduler is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedScheduler(status string, settlementPercentage string, updated time.Time) StrInternalRequestScheduler.StrInternalRequestScheduler {
	created := tedCreated
	return StrInternalRequestScheduler.StrInternalRequestScheduler{
		SettlementPercentage: settlementPercentage,
		SettlementAmount:     0,
		ElectronicPercentage: "",
		ElectronicAmount:     1000000,
		Id:                   "5629499534213120",
		BankCode:             "20018183",
		Status:               status,
		Created:              &created,
		Updated:              &updated,
	}
}

func activeScheduler() StrInternalRequestScheduler.StrInternalRequestScheduler {
	return expectedScheduler("active", "80", tedUpdated)
}

func TestStrInternalRequestSchedulerCreateSendsTheStructAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, schedulerFixture, "POST /v2/str-internal-request-scheduler")))

	created, err := StrInternalRequestScheduler.Create(StrInternalRequestScheduler.StrInternalRequestScheduler{
		SettlementPercentage: "80",
		ElectronicAmount:     1000000,
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, schedulerUrl, fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, `{"electronicAmount":1000000,"settlementPercentage":"80"}`, fake.requests[0].Body)
	assert.Equal(t, expectedScheduler("created", "80", tedCreated), created)
}

func TestStrInternalRequestSchedulerCreateDropsTheZeroSide(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, schedulerFixture, "POST /v2/str-internal-request-scheduler")))

	_, err := StrInternalRequestScheduler.Create(StrInternalRequestScheduler.StrInternalRequestScheduler{
		SettlementPercentage: "80",
		SettlementAmount:     0,
		ElectronicPercentage: "",
		ElectronicAmount:     1000000,
	}, exampleUser(t))

	require.Nil(t, err.Errors)
	assert.JSONEq(t, `{"settlementPercentage": "80", "electronicAmount": 1000000}`, fake.requests[0].Body)
}

func TestStrInternalRequestSchedulerCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler/:id")),
		ok(fixture(t, schedulerFixture, "POST /v2/str-internal-request-scheduler")),
	)
	user := exampleUser(t)
	read, err := StrInternalRequestScheduler.Get("5629499534213120", user)
	require.Nil(t, err.Errors)

	_, err = StrInternalRequestScheduler.Create(read, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; the "" and the 0 of the unused sides are dropped by omitempty
	// and created (midnight) is rewritten to the date alone
	assert.JSONEq(t, `{
		"bankCode": "20018183",
		"created": "2022-01-01",
		"electronicAmount": 1000000,
		"id": "5629499534213120",
		"settlementPercentage": "80",
		"status": "active",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}`, fake.requests[1].Body)
}

func TestStrInternalRequestSchedulerCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrInternalRequestScheduler.Create(StrInternalRequestScheduler.StrInternalRequestScheduler{SettlementPercentage: "80"}, exampleUser(t))

			assert.Equal(t, StrInternalRequestScheduler.StrInternalRequestScheduler{}, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrInternalRequestSchedulerCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrInternalRequestScheduler.Create(StrInternalRequestScheduler.StrInternalRequestScheduler{SettlementPercentage: "80"}, user)
		assert.Equal(t, StrInternalRequestScheduler.StrInternalRequestScheduler{}, created)
		return codesOf(err)
	})
}

func TestStrInternalRequestSchedulerGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler/:id")))

	got, err := StrInternalRequestScheduler.Get("5629499534213120", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, schedulerUrl+"/5629499534213120", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, activeScheduler(), got)
	assert.NotEqual(t, got.Created, got.Updated)
}

func TestStrInternalRequestSchedulerGetParsesTheSidesTheFixtureLeavesEmpty(t *testing.T) {
	body := fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler/:id")
	filled := strings.Replace(body, `"settlementAmount": 0`, `"settlementAmount": 700000`, 1)
	filled = strings.Replace(filled, `"electronicPercentage": ""`, `"electronicPercentage": "50"`, 1)
	require.NotEqual(t, body, filled)
	fakeApi(t, ok(filled))

	got, err := StrInternalRequestScheduler.Get("5629499534213120", exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 700000, got.SettlementAmount)
	assert.Equal(t, "50", got.ElectronicPercentage)
	assert.Equal(t, "80", got.SettlementPercentage)
	assert.Equal(t, 1000000, got.ElectronicAmount)
}

func TestStrInternalRequestSchedulerGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrInternalRequestScheduler.Get("5629499534213120", user)
		assert.Equal(t, StrInternalRequestScheduler.StrInternalRequestScheduler{}, got)
		return codesOf(err)
	})
}

func TestStrInternalRequestSchedulerPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrInternalRequestScheduler.Page(map[string]interface{}{
		"cursor": "c0",
		"limit":  2,
		"after":  "2022-01-01",
		"before": "2022-01-02",
		"status": []string{"created", "active"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, schedulerUrl+"?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2&status=created%2Cactive", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrInternalRequestScheduler.StrInternalRequestScheduler{activeScheduler()}, got)
}

func TestStrInternalRequestSchedulerPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "schedulers": []}`))

	got, cursor, err := StrInternalRequestScheduler.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrInternalRequestSchedulerPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrInternalRequestScheduler.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrInternalRequestSchedulerQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrInternalRequestScheduler.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, schedulerUrl+"?", fake.requests[0].Url)
	assert.Equal(t, schedulerUrl+"?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrInternalRequestScheduler.StrInternalRequestScheduler{activeScheduler(), activeScheduler()}, got)
}

func TestStrInternalRequestSchedulerQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrInternalRequestScheduler.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"active"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, schedulerUrl+"?limit=1&status=active", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrInternalRequestSchedulerQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInternalRequestScheduler.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrInternalRequestSchedulerQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "schedulers": [{"id": "1", "settlementAmount": "x"}, {"id": "2", "settlementAmount": 5}]}`,
		func(user project.Project) (chan StrInternalRequestScheduler.StrInternalRequestScheduler, chan Error.StarkErrors) {
			return StrInternalRequestScheduler.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].SettlementAmount)
}

func TestStrInternalRequestSchedulerUpdateSendsTheMapAsReceived(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, schedulerFixture, "PATCH /v2/str-internal-request-scheduler/:id")))

	updated, err := StrInternalRequestScheduler.Update("5000000000000001", map[string]interface{}{
		"settlementPercentage": "50",
		"electronicAmount":     1000000,
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "PATCH", fake.requests[0].Method)
	assert.Equal(t, schedulerUrl+"/5000000000000001", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, `{"electronicAmount":1000000,"settlementPercentage":"50"}`, fake.requests[0].Body)
	assert.Equal(t, expectedScheduler("active", "50", tedUpdated), updated)
}

func TestStrInternalRequestSchedulerUpdateSendsEmptyAndZeroValuesAndDropsNil(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, schedulerFixture, "PATCH /v2/str-internal-request-scheduler/:id")))

	_, err := StrInternalRequestScheduler.Update("5000000000000001", map[string]interface{}{
		"settlementPercentage": "",
		"settlementAmount":     0,
		"electronicPercentage": nil,
		"electronic_amount":    7,
	}, exampleUser(t))

	require.Nil(t, err.Errors)
	// the Core keeps "" and 0, drops nil and turns every key into lowerCamel
	assert.Equal(t, `{"electronicAmount":7,"settlementAmount":0,"settlementPercentage":""}`, fake.requests[0].Body)
}

func TestStrInternalRequestSchedulerUpdateSendsAnEmptyMapAsAnEmptyObject(t *testing.T) {
	for name, patchData := range map[string]map[string]interface{}{"empty": {}, "nil": nil} {
		t.Run(name, func(t *testing.T) {
			fake := fakeApi(t, ok(fixture(t, schedulerFixture, "PATCH /v2/str-internal-request-scheduler/:id")))

			_, err := StrInternalRequestScheduler.Update("5000000000000001", patchData, exampleUser(t))

			require.Nil(t, err.Errors)
			assert.Equal(t, "{}", fake.requests[0].Body)
		})
	}
}

func TestStrInternalRequestSchedulerUpdateFailuresAreNotInputErrors(t *testing.T) {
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

			updated, err := StrInternalRequestScheduler.Update("5000000000000001", map[string]interface{}{"settlementPercentage": "50"}, exampleUser(t))

			assert.Equal(t, StrInternalRequestScheduler.StrInternalRequestScheduler{}, updated)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrInternalRequestSchedulerUpdateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		updated, err := StrInternalRequestScheduler.Update("5000000000000001", map[string]interface{}{"settlementPercentage": "50"}, user)
		assert.Equal(t, StrInternalRequestScheduler.StrInternalRequestScheduler{}, updated)
		return codesOf(err)
	})
}

func expectedSchedulerLog() StrInternalRequestSchedulerLog.Log {
	return StrInternalRequestSchedulerLog.Log{
		Id:        "5718398139318272",
		Scheduler: activeScheduler(),
		Type:      "active",
		Errors:    []interface{}{},
		Created:   &tedUpdated,
	}
}

func TestStrInternalRequestSchedulerLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler/log/:id")))

	got, err := StrInternalRequestSchedulerLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, schedulerUrl+"/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedSchedulerLog(), got)
}

func TestStrInternalRequestSchedulerLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrInternalRequestSchedulerLog.Get("5718398139318272", user)
		assert.Equal(t, StrInternalRequestSchedulerLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrInternalRequestSchedulerLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrInternalRequestSchedulerLog.Page(map[string]interface{}{
		"cursor":       "c0",
		"limit":        2,
		"after":        "2022-01-01",
		"before":       "2022-01-02",
		"types":        []string{"updating", "active"},
		"schedulerIds": []string{"5629499534213120", "6755684520968192"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, schedulerUrl+"/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&schedulerIds=5629499534213120%2C6755684520968192&types=updating%2Cactive", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrInternalRequestSchedulerLog.Log{expectedSchedulerLog()}, got)
}

func TestStrInternalRequestSchedulerLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrInternalRequestSchedulerLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrInternalRequestSchedulerLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, schedulerFixture, "GET /v2/str-internal-request-scheduler/log")))

	got, failures := drain(StrInternalRequestSchedulerLog.Query(map[string]interface{}{"schedulerIds": []string{"5629499534213120"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, schedulerUrl+"/log?schedulerIds=5629499534213120", fake.requests[0].Url)
	assert.Equal(t, []StrInternalRequestSchedulerLog.Log{expectedSchedulerLog()}, got)
}

func TestStrInternalRequestSchedulerLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInternalRequestSchedulerLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrInternalRequestSchedulerLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "updating"}]}`,
		func(user project.Project) (chan StrInternalRequestSchedulerLog.Log, chan Error.StarkErrors) {
			return StrInternalRequestSchedulerLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "updating", got[0].Type)
}
