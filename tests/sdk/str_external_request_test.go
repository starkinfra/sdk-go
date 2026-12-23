package sdk

import (
	"fmt"
	"os"
	"testing"
	"time"

	StrExternalRequest "github.com/starkinfra/sdk-go/starkinfra/strexternalrequest"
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

	requests, err := StrExternalRequest.Create([]StrExternalRequest.StrExternalRequest{{
		Amount:        100,
		ExternalId:    fmt.Sprintf("str-external-request-test-%d", time.Now().UnixNano()),
		BankCode:      bankCode,
		AccountNumber: "12345-6",
		BranchCode:    "0001",
		AccountType:   "checking",
		Name:          "Stark Bank S.A.",
		TaxId:         "20.018.183/0001-80",
		Description:   "Treasury withdrawal",
		Tags:          []string{"treasury"},
	}}, nil)

	requireNoStarkErrors(t, err)
	require.Len(t, requests, 1)
	assert.Equal(t, "created", requests[0].Status)
}
