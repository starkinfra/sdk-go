package unit

import (
	"strings"
	"testing"
	"time"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrStatement "github.com/starkinfra/sdk-go/starkinfra/strstatement"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const statementFixture = "str-statement"

// The fixture window is a whole movement date: 00:00:00 to 23:59:59 UTC.
func fixtureWindow() (*time.Time, *time.Time) {
	after := mustParseTime("2022-01-01T00:00:00+00:00")
	before := mustParseTime("2022-01-01T23:59:59+00:00")
	return &after, &before
}

// expectedStatement is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func expectedStatement(status string, initialBalance int, finalBalance int, transactionCount int, chunkCount int, updated time.Time) StrStatement.StrStatement {
	after, before := fixtureWindow()
	created := tedCreated
	return StrStatement.StrStatement{
		Type:             "settlement",
		After:            after,
		Before:           before,
		Id:               "9902000000000001",
		Status:           status,
		InitialBalance:   initialBalance,
		FinalBalance:     finalBalance,
		TransactionCount: transactionCount,
		ChunkCount:       chunkCount,
		Created:          &created,
		Updated:          &updated,
	}
}

func filledStatement() StrStatement.StrStatement {
	return expectedStatement("success", 199998765432, 200003838226, 1428, 3, tedUpdated)
}

func newStatement(after time.Time, before time.Time) StrStatement.StrStatement {
	return StrStatement.StrStatement{Type: "settlement", After: &after, Before: &before}
}

func TestStrStatementCreateSendsTheWindowAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, statementFixture, "POST /v2/str-statement")))

	created, err := StrStatement.Create(newStatement(
		time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 1, 1, 23, 59, 59, 0, time.UTC),
	), user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "POST", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-statement", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	// midnight goes as the bare date; the other time keeps its clock and gets a literal +00:00
	assert.Equal(t, `{"after":"2022-01-01","before":"2022-01-01T23:59:59.000000+00:00","type":"settlement"}`, fake.requests[0].Body)
	assert.Equal(t, expectedStatement("created", 0, 0, 0, 0, tedCreated), created)
}

// The Core does not convert to UTC: a value in another zone goes with its own wall clock and +00:00.
func TestStrStatementCreateSendsAValueInAnotherZoneUnconverted(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, statementFixture, "POST /v2/str-statement")))
	brt := time.FixedZone("BRT", -3*3600)

	_, err := StrStatement.Create(newStatement(
		time.Date(2022, 1, 1, 21, 0, 0, 0, brt),
		time.Date(2022, 1, 1, 23, 59, 59, 0, brt),
	), exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, `{"after":"2022-01-01T21:00:00.000000+00:00","before":"2022-01-01T23:59:59.000000+00:00","type":"settlement"}`, fake.requests[0].Body)
}

// The SDK checks nothing: a window the API refuses (two dates, inverted, in the future) goes out as given.
func TestStrStatementCreateLeavesTheWindowRulesToTheApi(t *testing.T) {
	fake := fakeApi(t, status(400, `{"errors": [{"code": "invalidWindow", "message": "bad"}]}`))

	created, err := StrStatement.Create(newStatement(
		time.Date(2999, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
	), exampleUser(t))

	assert.Equal(t, StrStatement.StrStatement{}, created)
	assert.Equal(t, []string{"invalidWindow"}, codesOf(err))
	require.Len(t, fake.requests, 1)
	assert.Equal(t, `{"after":"2999-01-02","before":"2022-01-01","type":"settlement"}`, fake.requests[0].Body)
}

func TestStrStatementCreateSendsWhatItReceivesWithTheCoreChanges(t *testing.T) {
	fake := fakeApi(
		t,
		ok(fixture(t, statementFixture, "GET /v2/str-statement/:id")),
		ok(fixture(t, statementFixture, "POST /v2/str-statement")),
	)
	user := exampleUser(t)
	read, err := StrStatement.Get("9902000000000001", user)
	require.Nil(t, err.Errors)

	_, err = StrStatement.Create(read, user)

	require.Nil(t, err.Errors)
	// return-only fields go along when they are not zero; midnight values are rewritten to the date alone
	assert.JSONEq(t, `{
		"after": "2022-01-01",
		"before": "2022-01-01T23:59:59.000000+00:00",
		"chunkCount": 3,
		"created": "2022-01-01",
		"finalBalance": 200003838226,
		"id": "9902000000000001",
		"initialBalance": 199998765432,
		"status": "success",
		"transactionCount": 1428,
		"type": "settlement",
		"updated": "2022-01-01T00:00:02.000000+00:00"
	}`, fake.requests[1].Body)
}

func TestStrStatementCreateFailuresAreNotInputErrors(t *testing.T) {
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

			created, err := StrStatement.Create(newStatement(time.Time{}, time.Time{}), exampleUser(t))

			assert.Equal(t, StrStatement.StrStatement{}, created)
			assert.Equal(t, []string{tc.code}, codesOf(err))
			assert.Len(t, fake.requests, 1)
		})
	}
}

func TestStrStatementCreateFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		created, err := StrStatement.Create(newStatement(time.Time{}, time.Time{}), user)
		assert.Equal(t, StrStatement.StrStatement{}, created)
		return codesOf(err)
	})
}

func TestStrStatementGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, statementFixture, "GET /v2/str-statement/:id")))

	got, err := StrStatement.Get("9902000000000001", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-statement/9902000000000001", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, filledStatement(), got)
}

// A statement that is not filled yet has null balances, which read 0 in Go.
func TestStrStatementGetReadsNullBalancesAsZero(t *testing.T) {
	body := fixture(t, statementFixture, "GET /v2/str-statement/:id")
	unfilled := strings.Replace(strings.Replace(body, `"finalBalance": 200003838226`, `"finalBalance": null`, 1), `"initialBalance": 199998765432`, `"initialBalance": null`, 1)
	require.NotEqual(t, body, unfilled)
	fakeApi(t, ok(unfilled))

	got, err := StrStatement.Get("9902000000000001", exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, 0, got.InitialBalance)
	assert.Equal(t, 0, got.FinalBalance)
	assert.Equal(t, 3, got.ChunkCount)
}

func TestStrStatementGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrStatement.Get("9902000000000001", user)
		assert.Equal(t, StrStatement.StrStatement{}, got)
		return codesOf(err)
	})
}

func TestStrStatementPageSendsTheCursorAndLimit(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, statementFixture, "GET /v2/str-statement")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrStatement.Page(map[string]interface{}{"cursor": "c0", "limit": 2}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-statement?cursor=c0&limit=2", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrStatement.StrStatement{filledStatement()}, got)
}

func TestStrStatementPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "statements": []}`))

	got, cursor, err := StrStatement.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrStatementPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrStatement.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrStatementQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, statementFixture, "GET /v2/str-statement")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrStatement.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-statement?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-statement?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrStatement.StrStatement{filledStatement(), filledStatement()}, got)
}

func TestStrStatementQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, statementFixture, "GET /v2/str-statement")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrStatement.Query(map[string]interface{}{"limit": 1}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-statement?limit=1", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrStatementQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrStatement.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrStatementQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "statements": [{"id": "1", "created": "x"}, {"id": "2", "type": "settlement"}]}`,
		func(user project.Project) (chan StrStatement.StrStatement, chan Error.StarkErrors) {
			return StrStatement.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "settlement", got[0].Type)
}

func TestStrStatementCsvSendsTheIdAndReturnsTheBytesUntouched(t *testing.T) {
	user := exampleUser(t)
	// gzip magic plus bytes that are not valid UTF-8 or JSON
	gzipped := "\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\xff\xfe\x01\x00\x80"
	fake := fakeApi(t, ok(gzipped))

	got, err := StrStatement.Csv("9902000000000001", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-statement/9902000000000001/csv", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []byte(gzipped), got)
}

func TestStrStatementCsvReturnsPlainTextAsReceived(t *testing.T) {
	text := "id,amount\r\n1,100\r\n"
	fakeApi(t, ok(text))

	got, err := StrStatement.Csv("9902000000000001", exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, []byte(text), got)
}

func TestStrStatementCsvFailures(t *testing.T) {
	assertDownloadFailures(t, func(t *testing.T, user project.Project) []string {
		got, err := StrStatement.Csv("9902000000000001", user)
		assert.Nil(t, got)
		return codesOf(err)
	})
}

func TestStrStatementChunkSendsTheNumberAndReturnsTheBytesUntouched(t *testing.T) {
	user := exampleUser(t)
	gzipped := "\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\xff\xfe\x01\x00\x80"
	fake := fakeApi(t, ok(gzipped))

	got, err := StrStatement.Chunk("9902000000000001", 3, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-statement/9902000000000001/chunk/3", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []byte(gzipped), got)
}

func TestStrStatementChunkReturnsPlainTextAsReceived(t *testing.T) {
	text := "id,amount\r\n1,100\r\n"
	fake := fakeApi(t, ok(text))

	got, err := StrStatement.Chunk("9902000000000001", 1, exampleUser(t))

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-statement/9902000000000001/chunk/1", fake.requests[0].Url)
	assert.Equal(t, []byte(text), got)
}

func TestStrStatementChunkFailures(t *testing.T) {
	assertDownloadFailures(t, func(t *testing.T, user project.Project) []string {
		got, err := StrStatement.Chunk("9902000000000001", 1, user)
		assert.Nil(t, got)
		return codesOf(err)
	})
}

func TestStrStatementDownloadsReturnEmptyBytesOnAnEmptyBody(t *testing.T) {
	fakeApi(t, ok(""))

	csv, csvErr := StrStatement.Csv("9902000000000001", exampleUser(t))
	chunk, chunkErr := StrStatement.Chunk("9902000000000001", 1, exampleUser(t))

	assert.Nil(t, csvErr.Errors)
	assert.Nil(t, chunkErr.Errors)
	assert.NotNil(t, csv)
	assert.Empty(t, csv)
	assert.NotNil(t, chunk)
	assert.Empty(t, chunk)
}

func TestStrStatementHasNoLog(t *testing.T) {
	assertNoLogDirectory(t, "../../starkinfra/strstatement")
}
