package unit

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/starkbank/ecdsa-go/v3/ellipticcurve/ecdsa"
	"github.com/starkbank/ecdsa-go/v3/ellipticcurve/privatekey"
	"github.com/starkbank/ecdsa-go/v3/ellipticcurve/signature"
	Error "github.com/starkinfra/core-go/starkcore/error"
	"github.com/starkinfra/core-go/starkcore/key"
	"github.com/starkinfra/core-go/starkcore/user/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requestCap stops a response repeated with a cursor from making utils.Query spin forever.
const requestCap = 10

const baseUrl = "https://sandbox.api.starkinfra.com/v2/"

type fakeResponse struct {
	Status int
	Body   string
	Err    error
}

type recordedRequest struct {
	Method string
	Url    string
	Body   string
	Header http.Header
}

type fakeTransport struct {
	t         *testing.T
	responses []fakeResponse
	requests  []recordedRequest
}

func (f *fakeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body := ""
	if req.Body != nil {
		raw, _ := io.ReadAll(req.Body)
		body = string(raw)
	}
	f.requests = append(f.requests, recordedRequest{Method: req.Method, Url: req.URL.String(), Body: body, Header: req.Header.Clone()})
	if len(f.requests) > requestCap {
		f.t.Errorf("more than %d requests: %s %s", requestCap, req.Method, req.URL)
		return nil, errors.New("request cap exceeded")
	}
	// the last response repeats
	index := len(f.requests) - 1
	if index >= len(f.responses) {
		index = len(f.responses) - 1
	}
	response := f.responses[index]
	if response.Err != nil {
		return nil, response.Err
	}
	return &http.Response{
		StatusCode: response.Status,
		Body:       io.NopCloser(strings.NewReader(response.Body)),
		Header:     http.Header{},
		Request:    req,
	}, nil
}

// fakeApi replaces only the outgoing HTTP call: payload building, signing and decoding run for real.
func fakeApi(t *testing.T, responses ...fakeResponse) *fakeTransport {
	fake := &fakeTransport{t: t, responses: responses}
	original := http.DefaultTransport
	http.DefaultTransport = fake
	t.Cleanup(func() { http.DefaultTransport = original })
	return fake
}

func ok(body string) fakeResponse {
	return fakeResponse{Status: 200, Body: body}
}

func status(code int, body string) fakeResponse {
	return fakeResponse{Status: code, Body: body}
}

func networkFailure() fakeResponse {
	return fakeResponse{Err: errors.New("connection reset by peer")}
}

func exampleUser(t *testing.T) project.Project {
	privatePem, _ := key.Create("")
	return project.Project{Id: "5656565656565656", PrivateKey: privatePem, Environment: "sandbox"}
}

// fixture returns one operation of a generated fixture file, as the JSON the API would answer.
func fixture(t *testing.T, slug string, operation string) string {
	raw, err := os.ReadFile(filepath.Join("fixtures", slug+".json"))
	require.NoError(t, err)
	var operations map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &operations))
	content, found := operations[operation]
	require.True(t, found, "fixture %s has no %s", slug, operation)
	return string(content)
}

// assertSigned verifies Access-Signature over the message the Core signs: "<access id>:<access time>:<body>".
func assertSigned(t *testing.T, user project.Project, req recordedRequest) {
	assert.Equal(t, user.GetAcessId(), req.Header.Get("Access-Id"))
	message := fmt.Sprintf("%v:%v:%v", req.Header.Get("Access-Id"), req.Header.Get("Access-Time"), req.Body)
	publicKey := privatekey.FromPem(user.PrivateKey).PublicKey()
	sig := signature.FromBase64(req.Header.Get("Access-Signature"))
	assert.True(t, ecdsa.Verify(message, sig, &publicKey), "signature does not check out for %q", message)
}

type failureCase struct {
	name      string
	response  fakeResponse
	codes     []string
	skipQuery bool
}

// failureCases maps every way a call can fail to the codes the Core gives it. Only a 400 whose body has
// the API's codes is a refusal; the last three would look like a success if the SDK ignored the decoding.
var failureCases = []failureCase{
	{name: "400 with API codes", response: status(400, `{"errors": [{"code": "invalidAccountNumber", "message": "bad"}, {"code": "repeatedExternalId", "message": "dup"}]}`), codes: []string{"invalidAccountNumber", "repeatedExternalId"}},
	{name: "400 not JSON", response: status(400, "<html>Bad Request</html>"), codes: []string{"inputError"}},
	{name: "500", response: status(500, "boom"), codes: []string{"internalServerError"}},
	{name: "network failure", response: networkFailure(), codes: []string{"unknownError"}},
	{name: "401", response: status(401, "{}"), codes: []string{"unknownError"}},
	{name: "403", response: status(403, "{}"), codes: []string{"unknownError"}},
	{name: "404", response: status(404, "{}"), codes: []string{"unknownError"}},
	{name: "429", response: status(429, "{}"), codes: []string{"unknownError"}},
	{name: "502", response: status(502, "bad gateway"), codes: []string{"unknownError"}},
	{name: "503", response: status(503, "unavailable"), codes: []string{"unknownError"}},
	{name: "400 with empty errors", response: status(400, `{"errors": []}`), codes: []string{"unknownError"}},
	{name: "200 not JSON", response: ok("<html>ok</html>"), codes: []string{"unknownError"}},
	{name: "200 without the envelope", response: ok(`{"message": "done"}`), codes: []string{"unknownError"}, skipQuery: true},
	{name: "200 with a wrong envelope", response: ok(`{"message": "done", "requests": "x", "request": "x", "payments": "x", "payment": "x", "reversals": "x", "reversal": "x", "logs": "x", "log": "x", "balances": "x", "notifications": "x", "notification": "x", "statements": "x", "statement": "x", "schedulers": "x", "scheduler": "x", "holmes": "x"}`), codes: []string{"unknownError"}},
}

// assertFailures runs call against each failure case and checks the codes it returns.
func assertFailures(t *testing.T, isQuery bool, call func(t *testing.T, user project.Project) []string) {
	for _, tc := range failureCases {
		if isQuery && tc.skipQuery {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			fakeApi(t, tc.response)
			assert.Equal(t, tc.codes, call(t, exampleUser(t)))
		})
	}
}

// downloadFailureCaseCount is the failure cases that apply to a download: the 14 of the table minus the three 200s,
// plus the 400 bodies {} and {"errors": null}, which leave no error entry to report.
const downloadFailureCaseCount = 13

// assertDownloadFailures runs call against the failure cases of a download. It returns any 200 body as received, so the
// 200 cases do not apply; a non-200 answer without error entries must still come back as unknownError.
func assertDownloadFailures(t *testing.T, call func(t *testing.T, user project.Project) []string) {
	cases := append([]failureCase{
		{name: "400 with an empty object", response: status(400, `{}`), codes: []string{"unknownError"}},
		{name: "400 with null errors", response: status(400, `{"errors": null}`), codes: []string{"unknownError"}},
	}, failureCases...)
	ran := 0
	for _, tc := range cases {
		if tc.response.Err == nil && tc.response.Status == 200 {
			continue
		}
		ran++
		t.Run(tc.name, func(t *testing.T) {
			fakeApi(t, tc.response)
			assert.Equal(t, tc.codes, call(t, exampleUser(t)))
		})
	}
	require.Equal(t, downloadFailureCaseCount, ran)
}

func codesOf(err Error.StarkErrors) []string {
	var codes []string
	for _, e := range err.Errors {
		codes = append(codes, e.Code)
	}
	return codes
}

// drain reads a Query's two channels until both are closed.
func drain[T any](items chan T, errs chan Error.StarkErrors) ([]T, []Error.StarkErrors) {
	var got []T
	var failures []Error.StarkErrors
	for items != nil || errs != nil {
		select {
		case item, open := <-items:
			if !open {
				items = nil
				continue
			}
			got = append(got, item)
		case err, open := <-errs:
			if !open {
				errs = nil
				continue
			}
			failures = append(failures, err)
		}
	}
	return got, failures
}

func mustParseTime(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return parsed
}

// queryKeepsDecodableItems answers a page whose first item cannot be decoded and returns what Query delivered:
// exactly one unknownError must come out, and the decodable item must still arrive.
func queryKeepsDecodableItems[T any](t *testing.T, body string, query func(user project.Project) (chan T, chan Error.StarkErrors)) []T {
	fakeApi(t, ok(body))

	got, failures := drain(query(exampleUser(t)))

	require.Len(t, failures, 1)
	assert.Equal(t, []string{"unknownError"}, codesOf(failures[0]))
	require.Len(t, got, 1)
	return got
}

// assertNoTopLevelFunctions reads the package source, because Go cannot check at run time that a package exports no Create.
func assertNoTopLevelFunctions(t *testing.T, dir string, forbidden ...string) {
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
			if !isFunc || fn.Recv != nil {
				continue
			}
			for _, name := range forbidden {
				assert.NotEqual(t, name, fn.Name.Name, "%s declares func %s", entry.Name(), name)
			}
		}
	}
	require.NotZero(t, parsed)
}

func assertNoLogDirectory(t *testing.T, dir string) {
	_, err := os.Stat(filepath.Join(dir, "log"))
	assert.True(t, os.IsNotExist(err), "%s has a log subdirectory", dir)
}
