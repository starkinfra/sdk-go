package sdk

import (
	"os"
	"testing"

	StrTedRequest "github.com/starkinfra/sdk-go/starkinfra/strtedrequest"
	Example "github.com/starkinfra/sdk-go/tests/utils/generator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrTedRequestQuery(t *testing.T) {
	requireStrSandbox(t)

	requests, errorChannel := StrTedRequest.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, requests, errorChannel)

	for _, request := range got {
		assert.NotEmpty(t, request.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrTedRequestPage(t *testing.T) {
	requireStrSandbox(t)

	requests, _, err := StrTedRequest.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(requests) <= 2)
}

func TestStrTedRequestGet(t *testing.T) {
	requireStrSandbox(t)
	requests, _, err := StrTedRequest.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(requests) == 0 {
		t.Skip("no TED request in the sandbox")
	}

	request, err := StrTedRequest.Get(requests[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, requests[0].Id, request.Id)
}

func TestStrTedRequestCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	bankCode := os.Getenv("SANDBOX_BANK_CODE")
	if bankCode == "" {
		t.Skip("set SANDBOX_BANK_CODE to the bank code the sandbox TED is sent to")
	}

	requests, err := StrTedRequest.Create(Example.StrTedRequest(bankCode), nil)

	requireNoStarkErrors(t, err)
	require.Len(t, requests, 1)
	assert.Equal(t, "created", requests[0].Status)
}
