package unit

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/user/project"
	StrBacenPaymentRequest "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest"
	StrBacenPaymentRequestLog "github.com/starkinfra/sdk-go/starkinfra/strbacenpaymentrequest/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const bacenPaymentRequestFixture = "str-bacen-payment-request"

// openBacenPaymentRequest is the entity of the fixture, written by hand, so a field the struct drops fails the comparison.
func openBacenPaymentRequest() StrBacenPaymentRequest.StrBacenPaymentRequest {
	created := tedCreated
	updated := tedCreated
	due := mustParseTime("2022-01-10T23:59:59.999999+00:00")
	return StrBacenPaymentRequest.StrBacenPaymentRequest{
		Id:          "5981626624917504",
		Amount:      12050,
		BacenId:     "20018183202201010000007",
		EndToEndId:  "SLB20220101000000007",
		Due:         &due,
		Description: "STR fee",
		Reason:      "financialStrFee",
		BankCode:    "20018183",
		TaxId:       "20.018.183/0001-80",
		Status:      "created",
		Created:     &created,
		Updated:     &updated,
	}
}

func TestStrBacenPaymentRequestGetSendsTheIdAndParsesTheResponse(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, bacenPaymentRequestFixture, "GET /v2/str-bacen-payment-request/:id")))

	got, err := StrBacenPaymentRequest.Get("5981626624917504", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-bacen-payment-request/5981626624917504", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, openBacenPaymentRequest(), got)
}

func TestStrBacenPaymentRequestGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrBacenPaymentRequest.Get("5981626624917504", user)
		assert.Equal(t, StrBacenPaymentRequest.StrBacenPaymentRequest{}, got)
		return codesOf(err)
	})
}

func TestStrBacenPaymentRequestPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, bacenPaymentRequestFixture, "GET /v2/str-bacen-payment-request")
	withCursor := strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)
	require.NotEqual(t, body, withCursor)
	fake := fakeApi(t, ok(withCursor))

	got, cursor, err := StrBacenPaymentRequest.Page(map[string]interface{}{
		"cursor":      "c0",
		"limit":       2,
		"after":       "2022-01-01",
		"before":      "2022-01-02",
		"status":      []string{"created", "canceled"},
		"ids":         []string{"5981626624917504", "5718398139318272"},
		"endToEndIds": []string{"SLB20220101000000007", "SLB20220101000000008"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-bacen-payment-request?after=2022-01-01&before=2022-01-02&cursor=c0"+
		"&endToEndIds=SLB20220101000000007%2CSLB20220101000000008"+
		"&ids=5981626624917504%2C5718398139318272&limit=2&status=created%2Ccanceled",
		fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrBacenPaymentRequest.StrBacenPaymentRequest{openBacenPaymentRequest()}, got)
}

func TestStrBacenPaymentRequestPageAcceptsAnEmptyPage(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "requests": []}`))

	got, cursor, err := StrBacenPaymentRequest.Page(nil, exampleUser(t))

	assert.Nil(t, err.Errors)
	assert.Equal(t, "", cursor)
	assert.Empty(t, got)
}

func TestStrBacenPaymentRequestPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrBacenPaymentRequest.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrBacenPaymentRequestQueryFollowsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, bacenPaymentRequestFixture, "GET /v2/str-bacen-payment-request")
	fake := fakeApi(
		t,
		ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)),
		ok(body),
	)

	got, failures := drain(StrBacenPaymentRequest.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 2)
	assert.Equal(t, baseUrl+"str-bacen-payment-request?", fake.requests[0].Url)
	assert.Equal(t, baseUrl+"str-bacen-payment-request?cursor=c1", fake.requests[1].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrBacenPaymentRequest.StrBacenPaymentRequest{openBacenPaymentRequest(), openBacenPaymentRequest()}, got)
}

func TestStrBacenPaymentRequestQueryStopsAtTheLimit(t *testing.T) {
	body := fixture(t, bacenPaymentRequestFixture, "GET /v2/str-bacen-payment-request")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "c1"`, 1)))

	got, failures := drain(StrBacenPaymentRequest.Query(map[string]interface{}{
		"limit":  1,
		"status": []string{"canceled"},
	}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-bacen-payment-request?limit=1&status=canceled", fake.requests[0].Url)
	assert.Len(t, got, 1)
}

func TestStrBacenPaymentRequestQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrBacenPaymentRequest.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func expectedBacenPaymentRequestLog() StrBacenPaymentRequestLog.Log {
	return StrBacenPaymentRequestLog.Log{
		Id:      "5718398139318272",
		Request: openBacenPaymentRequest(),
		Type:    "created",
		Errors:  []interface{}{},
		Created: &tedUpdated,
	}
}

func TestStrBacenPaymentRequestLogGetSendsTheIdAndParsesTheSnapshot(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, bacenPaymentRequestFixture, "GET /v2/str-bacen-payment-request/log/:id")))

	got, err := StrBacenPaymentRequestLog.Get("5718398139318272", user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-bacen-payment-request/log/5718398139318272", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, expectedBacenPaymentRequestLog(), got)
}

func TestStrBacenPaymentRequestLogGetFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, err := StrBacenPaymentRequestLog.Get("5718398139318272", user)
		assert.Equal(t, StrBacenPaymentRequestLog.Log{}, got)
		return codesOf(err)
	})
}

func TestStrBacenPaymentRequestLogPageSendsTheFiltersAndReturnsTheCursor(t *testing.T) {
	user := exampleUser(t)
	body := fixture(t, bacenPaymentRequestFixture, "GET /v2/str-bacen-payment-request/log")
	fake := fakeApi(t, ok(strings.Replace(body, `"cursor": null`, `"cursor": "next-cursor"`, 1)))

	got, cursor, err := StrBacenPaymentRequestLog.Page(map[string]interface{}{
		"cursor":     "c0",
		"limit":      2,
		"after":      "2022-01-01",
		"before":     "2022-01-02",
		"types":      []string{"created", "canceled"},
		"requestIds": []string{"5981626624917504", "5718398139318272"},
	}, user)

	require.Nil(t, err.Errors)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-bacen-payment-request/log?after=2022-01-01&before=2022-01-02&cursor=c0&limit=2"+
		"&requestIds=5981626624917504%2C5718398139318272&types=created%2Ccanceled", fake.requests[0].Url)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, "next-cursor", cursor)
	assert.Equal(t, []StrBacenPaymentRequestLog.Log{expectedBacenPaymentRequestLog()}, got)
}

func TestStrBacenPaymentRequestLogPageFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, cursor, err := StrBacenPaymentRequestLog.Page(nil, user)
		assert.Nil(t, got)
		assert.Equal(t, "", cursor)
		return codesOf(err)
	})
}

func TestStrBacenPaymentRequestLogQueryParsesTheLogs(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, bacenPaymentRequestFixture, "GET /v2/str-bacen-payment-request/log")))

	got, failures := drain(StrBacenPaymentRequestLog.Query(map[string]interface{}{"requestIds": []string{"5981626624917504"}}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-bacen-payment-request/log?requestIds=5981626624917504", fake.requests[0].Url)
	assert.Equal(t, []StrBacenPaymentRequestLog.Log{expectedBacenPaymentRequestLog()}, got)
}

func TestStrBacenPaymentRequestLogQueryFailures(t *testing.T) {
	assertFailures(t, true, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrBacenPaymentRequestLog.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrBacenPaymentRequestQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "requests": [{"id": "1", "amount": "x"}, {"id": "2", "amount": 5}]}`,
		func(user project.Project) (chan StrBacenPaymentRequest.StrBacenPaymentRequest, chan Error.StarkErrors) {
			return StrBacenPaymentRequest.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, 5, got[0].Amount)
}

func TestStrBacenPaymentRequestLogQueryReportsAnItemThatDoesNotDecode(t *testing.T) {
	got := queryKeepsDecodableItems(
		t,
		`{"cursor": null, "logs": [{"id": "1", "created": "x"}, {"id": "2", "type": "canceled"}]}`,
		func(user project.Project) (chan StrBacenPaymentRequestLog.Log, chan Error.StarkErrors) {
			return StrBacenPaymentRequestLog.Query(nil, user)
		},
	)

	assert.Equal(t, "2", got[0].Id)
	assert.Equal(t, "canceled", got[0].Type)
}

// The fixture has null in the optional fields, so this serves one entity with all of them set.
func TestStrBacenPaymentRequestGetParsesTheOptionalFields(t *testing.T) {
	body := fixture(t, bacenPaymentRequestFixture, "GET /v2/str-bacen-payment-request/:id")
	for key, value := range map[string]string{
		"referenceId":    "SLB20220101000000001",
		"referenceTaxId": "11.222.333/0001-44",
		"accountNumber":  "76543-8",
		"accountType":    "checking",
		"branchCode":     "1234",
	} {
		withValue := strings.Replace(body, `"`+key+`": null`, `"`+key+`": "`+value+`"`, 1)
		require.NotEqual(t, body, withValue, key)
		body = withValue
	}
	fakeApi(t, ok(body))

	got, err := StrBacenPaymentRequest.Get("5981626624917504", exampleUser(t))

	require.Nil(t, err.Errors)
	assert.Equal(t, "SLB20220101000000001", got.ReferenceId)
	assert.Equal(t, "11.222.333/0001-44", got.ReferenceTaxId)
	assert.Equal(t, "76543-8", got.AccountNumber)
	assert.Equal(t, "checking", got.AccountType)
	assert.Equal(t, "1234", got.BranchCode)
}

// Go cannot check at run time that a package exports no Create, so the test reads the package source.
func TestStrBacenPaymentRequestIsReadOnly(t *testing.T) {
	dir := "../../starkinfra/strbacenpaymentrequest"
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	parsed := 0
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".go" {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, entry.Name()), nil, 0)
		require.NoError(t, err)
		parsed++
		for _, decl := range file.Decls {
			fn, isFunc := decl.(*ast.FuncDecl)
			if !isFunc {
				continue
			}
			assert.False(t, fn.Recv == nil && fn.Name.Name == "Create", "%s declares func Create", entry.Name())
		}
	}
	require.NotZero(t, parsed)
}
