package sdk

import (
	"os"
	"testing"

	StrExternalRequest "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest"
	Example "github.com/starkinfra/sdk-go/tests/utils/generator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrExternalRequestQuery(t *testing.T) {
	requireStrSandbox(t)

	requests, errorChannel := StrExternalRequest.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, requests, errorChannel)

	for _, request := range got {
		assert.NotEmpty(t, request.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrExternalRequestPage(t *testing.T) {
	requireStrSandbox(t)

	requests, _, err := StrExternalRequest.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(requests) <= 2)
}

func TestStrExternalRequestGet(t *testing.T) {
	requireStrSandbox(t)
	requests, _, err := StrExternalRequest.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(requests) == 0 {
		t.Skip("no external request in the sandbox")
	}

	request, err := StrExternalRequest.Get(requests[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, requests[0].Id, request.Id)
}

func TestStrExternalRequestCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	bankCode := os.Getenv("SANDBOX_BANK_CODE")
	if bankCode == "" {
		t.Skip("set SANDBOX_BANK_CODE to the bank code of your own participant")
	}

	requests, err := StrExternalRequest.Create(Example.StrExternalRequest(bankCode), nil)

	requireNoStarkErrors(t, err)
	require.Len(t, requests, 1)
	assert.Equal(t, "created", requests[0].Status)
}
