package unit

import (
	"fmt"
	"strings"
	"testing"

	"github.com/starkinfra/core-go/starkcore/user/project"
	StrInstitution "github.com/starkinfra/sdk-go/starkinfra/strinstitution"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const institutionFixture = "str-institution"

const institutionItem = `{"code": "341", "fullName": "ITA\u00da UNIBANCO S.A.", "ispb": "60701190", "name": "ITA\u00da UNIBANCO S.A."}`

func TestStrInstitutionQueryParsesEveryAttribute(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, institutionFixture, "GET /v2/str-institution")))

	got, failures := drain(StrInstitution.Query(nil, user))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, "GET", fake.requests[0].Method)
	assert.Equal(t, baseUrl+"str-institution", fake.requests[0].Url)
	assert.Equal(t, "", fake.requests[0].Body)
	assertSigned(t, user, fake.requests[0])
	assert.Equal(t, []StrInstitution.StrInstitution{
		{Code: "341", Ispb: "60701190", Name: "ITA\u00da UNIBANCO S.A.", FullName: "ITA\u00da UNIBANCO S.A."},
	}, got)
}

func TestStrInstitutionQueryKeepsAnEmptyCode(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "institutions": [{"code": "", "fullName": "Example Payments", "ispb": "11111111", "name": "Example"}]}`))

	got, failures := drain(StrInstitution.Query(nil, exampleUser(t)))

	assert.Empty(t, failures)
	assert.Equal(t, []StrInstitution.StrInstitution{
		{Code: "", Ispb: "11111111", Name: "Example", FullName: "Example Payments"},
	}, got)
}

func TestStrInstitutionQuerySendsTheWholeLimitInOneRequest(t *testing.T) {
	const total = 10000
	items := make([]string, total)
	for i := range items {
		items[i] = strings.Replace(institutionItem, "60701190", fmt.Sprintf("%08d", i), 1)
	}
	// The cursor is not followed: the fake repeats this answer, so a second request would be recorded.
	body := `{"cursor": "next-cursor", "institutions": [` + strings.Join(items, ",") + `]}`
	fake := fakeApi(t, ok(body))

	got, failures := drain(StrInstitution.Query(map[string]interface{}{"limit": total}, exampleUser(t)))

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-institution?limit=10000", fake.requests[0].Url)
	require.Len(t, got, total)
	assert.Equal(t, "00000000", got[0].Ispb)
	assert.Equal(t, "00009999", got[total-1].Ispb)
}

func TestStrInstitutionQueryDoesNotFollowTheCursor(t *testing.T) {
	fake := fakeApi(t, ok(`{"cursor": "next-cursor", "institutions": [`+institutionItem+`]}`))

	got, failures := drain(StrInstitution.Query(nil, exampleUser(t)))

	assert.Empty(t, failures)
	assert.Len(t, got, 1)
	assert.Len(t, fake.requests, 1)
}

func TestStrInstitutionQuerySendsEveryFilter(t *testing.T) {
	user := exampleUser(t)
	fake := fakeApi(t, ok(fixture(t, institutionFixture, "GET /v2/str-institution")))

	got, failures := drain(StrInstitution.Query(map[string]interface{}{
		"limit":  10,
		"codes":  []string{"341", "237"},
		"ispbs":  []string{"60701190", "60746948"},
		"search": "itau",
	}, user))

	assert.Empty(t, failures)
	assert.Len(t, got, 1)
	require.Len(t, fake.requests, 1)
	assert.Equal(
		t,
		baseUrl+"str-institution?codes=341%2C237&ispbs=60701190%2C60746948&limit=10&search=itau",
		fake.requests[0].Url,
	)
	assertSigned(t, user, fake.requests[0])
}

func TestStrInstitutionQueryFailures(t *testing.T) {
	assertFailures(t, false, func(t *testing.T, user project.Project) []string {
		got, failures := drain(StrInstitution.Query(nil, user))
		assert.Empty(t, got)
		require.Len(t, failures, 1)
		return codesOf(failures[0])
	})
}

func TestStrInstitutionQueryFailuresArriveThroughTheReadmeSelectLoop(t *testing.T) {
	for name, response := range map[string]fakeResponse{"500": status(500, "boom"), "network": networkFailure()} {
		t.Run(name, func(t *testing.T) {
			fakeApi(t, response)
			institutions, errorChannel := StrInstitution.Query(nil, exampleUser(t))
			var codes []string
			count := 0
		loop:
			for {
				select {
				case err := <-errorChannel:
					for _, e := range err.Errors {
						codes = append(codes, e.Code)
					}
				case _, ok := <-institutions:
					if !ok {
						break loop
					}
					count++
				}
			}
			assert.Zero(t, count)
			require.Len(t, codes, 1)
			assert.NotEqual(t, "inputError", codes[0])
		})
	}
}

func TestStrInstitutionQueryAnEmptyListIsASuccessWithNoItems(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "institutions": []}`))

	got, failures := drain(StrInstitution.Query(nil, exampleUser(t)))

	assert.Empty(t, got)
	assert.Empty(t, failures)
}

func TestStrInstitutionQueryReportsAPageThatDoesNotDecode(t *testing.T) {
	fakeApi(t, ok(`{"cursor": null, "institutions": [{"code": 341}]}`))

	got, failures := drain(StrInstitution.Query(nil, exampleUser(t)))

	assert.Empty(t, got)
	require.Len(t, failures, 1)
	assert.Equal(t, []string{"unknownError"}, codesOf(failures[0]))
}

func TestStrInstitutionQueryReportsAMissingEnvelope(t *testing.T) {
	for name, body := range map[string]string{
		"absent": `{"cursor": null}`,
		"null":   `{"cursor": null, "institutions": null}`,
	} {
		t.Run(name, func(t *testing.T) {
			fakeApi(t, ok(body))

			got, failures := drain(StrInstitution.Query(nil, exampleUser(t)))

			assert.Empty(t, got)
			require.Len(t, failures, 1)
			assert.Equal(t, []string{"unknownError"}, codesOf(failures[0]))
		})
	}
}

func TestStrInstitutionIsReadOnlyAndQueryOnly(t *testing.T) {
	dir := "../../starkinfra/strinstitution"
	assertNoTopLevelFunctions(t, dir, "Page", "Get", "Create")
	assertNoLogDirectory(t, dir)
}

func TestStrInstitutionQueryDoesNotReadTheParamsAfterReturning(t *testing.T) {
	fake := fakeApi(t, ok(fixture(t, institutionFixture, "GET /v2/str-institution")))
	params := map[string]interface{}{"limit": 10}

	institutions, errs := StrInstitution.Query(params, exampleUser(t))
	params["codes"] = []string{"999"}
	_, failures := drain(institutions, errs)

	assert.Empty(t, failures)
	require.Len(t, fake.requests, 1)
	assert.Equal(t, baseUrl+"str-institution?limit=10", fake.requests[0].Url)
}

func TestStrInstitutionQueryLeavesTheCallersMapUntouched(t *testing.T) {
	fakeApi(t, ok(fixture(t, institutionFixture, "GET /v2/str-institution")))
	// "search" takes a string; a bool is used only because the Core's UrlEncode rewrites bool values in the map it encodes.
	params := map[string]interface{}{"search": true}

	_, failures := drain(StrInstitution.Query(params, exampleUser(t)))

	assert.Empty(t, failures)
	assert.Equal(t, map[string]interface{}{"search": true}, params)
}
