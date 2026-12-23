package unit

import (
	"strings"
	"testing"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrNotification "github.com/starkinfra/sdk-go/starkinfra/strnotification"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const notificationFixture = "str-notification"

// openNotification is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func openNotification() StrNotification.StrNotification {
	created := tedCreated
	updated := tedCreated
	return StrNotification.StrNotification{
		Id:            "4644337115725824",
		BankCode:      "20018183",
		Type:          "strOpen",
		Description:   "STR session opened",
		Metadata:      map[string]interface{}{},
		ReferenceDate: "2022-01-01",
		Created:       &created,
		Updated:       &updated,
	}
}

func TestStrNotificationGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, notificationFixture, "GET /v2/str-notification/:id")))

	got, err := StrNotification.Get("4644337115725824", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-notification/4644337115725824", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, openNotification(), got)
}

// The fixture serves the same instant for created and updated, so this one serves a later updated to tell them apart.
func TestStrNotificationGetKeepsCreatedAndUpdatedApart(t *testing.T) {
	body := fixture(t, notificationFixture, "GET /v2/str-notification/:id")
	later := strings.Replace(body, `"updated": "2022-01-01T00:00:00.000000+00:00"`, `"updated": "2022-01-01T00:00:02.000000+00:00"`, 1)
	require.NotEqual(t, body, later)
	fakeApi(t, ok(later))

	got, err := StrNotification.Get("4644337115725824", exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, &tedCreated, got.Created)
	assert.Equal(t, &tedUpdated, got.Updated)
}

func TestStrNotificationGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrNotification.Get("4644337115725824", user)
		assert.Equal(t, StrNotification.StrNotification{}, got)
		return codesOf(err)
	})
}

func TestStrNotificationPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, notificationFixture, "GET /v2/str-notification")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrNotification.Page(map[string]interface{}{
		"cursor":        "c0",
		"limit":         2,
		"after":         "2022-01-01",
		"before":        "2022-01-02",
		"ids":           []string{"4644337115725824", "5981626624917504"},
		"referenceDate": "2022-01-01",
		"types":         []string{"strOpen", "strBalance"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-notification?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&ids=4644337115725824%2C5981626624917504&limit=2&referenceDate=2022-01-01&types=strOpen%2CstrBalance",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrNotification.StrNotification{openNotification()}, got)
}

func TestStrNotificationPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "notifications": []}`))

	got, cursor, err := StrNotification.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrNotificationPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrNotification.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrNotificationQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, notificationFixture, "GET /v2/str-notification")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrNotification.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-notification?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-notification?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrNotification.StrNotification{openNotification(), openNotification()}, got)
}

func TestStrNotificationQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, notificationFixture, "GET /v2/str-notification")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrNotification.Query(map[string]interface{}{
		"limit":         1,
		"referenceDate": "2022-01-01",
		"types":         []string{"strOpen", "strClose"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-notification?limit=1&referenceDate=2022-01-01&types=strOpen%2CstrClose", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrNotificationQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrNotification.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrNotificationQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "notifications": [{"id": "1", "created": "x"}, {"id": "2", "type": "strClose"}]}`,
		func(user project.Project) (chan StrNotification.StrNotification, chan Error.StarkErrors) {
			return StrNotification.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "strClose", got[0].Type)
}

// The fixture has {} in metadata, so this serves a published balance, as a strBalance notification carries it.
func TestStrNotificationGetParsesANestedMetadata(t *testing.T) {
	body := fixture(t, notificationFixture, "GET /v2/str-notification/:id")
	withMetadata := strings.Replace(body, `"metadata": {}`, `"metadata": {"balance": {"amount": 1234, "type": "settlement"}, "published": true}`, 1)
	require.NotEqual(t, body, withMetadata)
	fakeApi(t, ok(withMetadata))

	got, err := StrNotification.Get("4644337115725824", exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, map[string]interface{}{
		"balance":   map[string]interface{}{"amount": float64(1234), "type": "settlement"},
		"published": true,
	}, got.Metadata)
}

func TestStrNotificationIsReadOnly(t *testing.T) {
	dir := "../../starkinfra/strnotification"
	assertNoTopLevelFunctions(t, dir, "Create")
	assertNoLogDirectory(t, dir)
}
