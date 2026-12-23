package unit

import (
	"testing"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrBalance "github.com/starkinfra/sdk-go/starkinfra/strbalance"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const balanceFixture = "str-balance"

func TestStrBalanceQueryParsesEveryBalanceInASingleRequest(t *testing.T) {
	user := exampleUser(t)
	// The fake repeats the last response, so a second request would show as a second item set and a second recorded request.
	fake := fakeApi(t, ok(fixture(t, balanceFixture, "GET /v2/str-balance")))

	got, failures := drain(StrBalance.Query(user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-balance?", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	updated := tedCreated
	assert.Equal(t, []StrBalance.StrBalance{
		{Id: "9901000000000001", Amount: 200003838226, Type: "settlement", Currency: "BRL", Updated: &updated},
		{Id: "9901000000000002", Amount: 4512900000, Type: "electronic", Currency: "BRL", Updated: &updated},
	}, got)
}

func TestStrBalanceQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrBalance.Query(user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrBalanceQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"balances": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrBalance.StrBalance, chan Error.StarkErrors) {
			return StrBalance.Query(user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrBalanceIsReadOnlyAndQueryOnly(t *testing.T) {
	dir := "../../starkinfra/strbalance"
	assertNoTopLevelFunctions(t, dir, "Create", "Get", "Page")
	assertNoLogDirectory(t, dir)
}
