package sdk

import (
	"os"
	"testing"

	StrJudicialRequest "github.com/starkinfra/sdk-go/starkinfra/strjudicialrequest"
	Example "github.com/starkinfra/sdk-go/tests/utils/generator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStrJudicialRequestQuery(t *testing.T) {
	requireStrSandbox(t)

	requests, errorChannel := StrJudicialRequest.Query(map[string]interface{}{"limit": 5}, nil)

	got := drainStr(t, requests, errorChannel)

	for _, request := range got {
		assert.NotEmpty(t, request.Id)
	}
	assert.True(t, len(got) <= 5)
}

func TestStrJudicialRequestPage(t *testing.T) {
	requireStrSandbox(t)

	requests, _, err := StrJudicialRequest.Page(map[string]interface{}{"limit": 2}, nil)

	requireNoStarkErrors(t, err)
	assert.True(t, len(requests) <= 2)
}

func TestStrJudicialRequestGet(t *testing.T) {
	requireStrSandbox(t)
	requests, _, err := StrJudicialRequest.Page(map[string]interface{}{"limit": 1}, nil)
	requireNoStarkErrors(t, err)
	if len(requests) == 0 {
		t.Skip("no judicial request in the sandbox")
	}

	request, err := StrJudicialRequest.Get(requests[0].Id, nil)

	requireNoStarkErrors(t, err)
	assert.Equal(t, requests[0].Id, request.Id)
}

func TestStrJudicialRequestCreate(t *testing.T) {
	requireStrSandboxWrites(t)
	bankCode := os.Getenv("SANDBOX_BANK_CODE")
	if bankCode == "" {
		t.Skip("set SANDBOX_BANK_CODE to the bank code of your own participant")
	}

	requests, err := StrJudicialRequest.Create(Example.StrJudicialRequest(bankCode), nil)

	requireNoStarkErrors(t, err)
	require.Len(t, requests, 1)
	assert.Equal(t, "created", requests[0].Status)
}
